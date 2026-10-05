// NurseConsumptionEtox regulates all in-hive consumption of honey and pollen
// when pesticide exposure modeling is enabled. It functions identically to NurseConsumption to
// a large degree, but also integrates the potential to simulate sublethal effects on food intake/HPG.

// NurseConsumption manages all (non-foraging related) consumption functions for the model.
//
// This  system replaces the separate honey and pollen consumption systems
// used in the base model, providing more detailed modeling of:
// - Age-specific larval nutritional requirements
// - Nurse bee workload and capacity calculations
// - Worker and drone priming (nutritional preparation for fully-developed adult life stage)
// - ProteinFactorNurses (PFN) dynamics based on nurse workload
//
// Order of most relevant processes:
// 1. Reset and re-calculate nursing metrics and total capacities
// 2. Calculate thermoregulation needs (as in base model)
// 3. Calculate age-specific larval nutritional requirements
// 4. Handle priming of young adult workers and drones
// 5. Calculate adult nutritional needs
// 6. Apply consumption to stores
// 7. Calculate nurse workload and sufficiency indicators
// 8. Update ProteinFactorNurses (PFN) based on nurse workload
// 9. Calculate potential nurse force reduction
//
// The system provides detailed statistics on nurse performance, resource
// distribution, and colony nutritional status supporting more realistic
// simulation of colony development under varying resource conditions.
//
// This system manages the complex feeding relationships within the colony, including:
// - Worker and drone larval consumption (age-specific honey and pollen requirements)
// - Adult bee consumption (workers, drones, foragers)
// - Nurse bee feeding activities and workload calculation
// - Pollen provisioning to young adult workers and drones (priming)
// - Protein factor management for brood care capacity
// - Pesticide exposure effects on hypopharyngeal gland (HPG) activity and pollen intake
//
// This NurseConsumptionEtox system integrates toxicological effects through two main mechanisms:
// 1. HPG intake reduction: When nectar concentration exceeds threshold, nurses reduce pollen consumption
// 2. ProteinFactorNurses (PFN) modification: Pesticide exposure reduces the protein factor ceiling, limiting brood care capacity
package sys

import (
	"github.com/fzeitner/nbeecs/comp"
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"github.com/fzeitner/nbeecs/util"
	"math"

	"github.com/mlange-42/ark/ecs"
)

type NurseConsumptionEtox struct {
	honeyNeeds     *params.HoneyNeeds
	oldNurseParams *params.Nursing
	energyParams   *params.EnergyContent
	storeParams    *params.Stores

	newCons     *params.ConsumptionRework
	nurseParams *params.NursingRework
	toxic       *params.PPPToxicity
	larvae      *globals.Larvae
	inHive      *globals.InHive
	storesETOX  *globals.StoragesEtox

	nStats   *globals.NursingStats
	nGlobals *globals.NursingGlobals
	stores   *globals.Stores
	pop      *globals.PopulationStats
	cons     *globals.ConsumptionStats

	foragerfilter *ecs.Filter1[comp.Activity]
}

func (s *NurseConsumptionEtox) Initialize(w *ecs.World) {
	s.honeyNeeds = ecs.GetResource[params.HoneyNeeds](w)
	s.oldNurseParams = ecs.GetResource[params.Nursing](w)
	s.energyParams = ecs.GetResource[params.EnergyContent](w)
	s.storeParams = ecs.GetResource[params.Stores](w)

	s.newCons = ecs.GetResource[params.ConsumptionRework](w)
	s.nurseParams = ecs.GetResource[params.NursingRework](w)
	s.toxic = ecs.GetResource[params.PPPToxicity](w)
	s.larvae = ecs.GetResource[globals.Larvae](w)
	s.inHive = ecs.GetResource[globals.InHive](w)
	s.storesETOX = ecs.GetResource[globals.StoragesEtox](w)

	s.nStats = ecs.GetResource[globals.NursingStats](w)
	s.nGlobals = ecs.GetResource[globals.NursingGlobals](w)
	s.stores = ecs.GetResource[globals.Stores](w)
	s.pop = ecs.GetResource[globals.PopulationStats](w)
	s.cons = ecs.GetResource[globals.ConsumptionStats](w)

	s.foragerfilter = s.foragerfilter.New(w)
}

func (s *NurseConsumptionEtox) Update(w *ecs.World) {

	// reduce maximum pollen intake here if last there was a HPGthreshold exceeded last step
	if s.nurseParams.HPGIntakeRed {
		if s.storesETOX.Nectarconcbeforeeating >= s.toxic.HPGthreshold {
			s.nGlobals.CurrentMaxPollenNurse = s.newCons.MaxPollenNurse * s.toxic.MaxPollenRed
		} else {
			s.nGlobals.CurrentMaxPollenNurse = s.newCons.MaxPollenNurse
		}
	} else {
		s.nGlobals.CurrentMaxPollenNurse = s.newCons.MaxPollenNurse
	}

	// start by recalculating nursing metrics and total capacities
	TotalNurseCap, maxpollenpernurse := s.calcNursingMetrics(w)

	// and continue by calculating the total need of honey and pollen.
	// thermoRegBrood stays as an old process for now, this should probably be reworked eventually though (but not within the boundaries of this thesis)
	thermoRegBrood := (s.honeyNeeds.WorkerNurse - s.honeyNeeds.WorkerResting) / s.oldNurseParams.MaxBroodNurseRatio
	if s.pop.WorkersInHive+s.pop.WorkersForagers == 0 { // to prevent bugs; if there are no adults there cannot be honey used to warm brood; hive is dead anyways
		thermoRegBrood = 0
	}

	// initialize local and reset global variables
	s.resetNGlobals(w)
	hneedLarvae := 0.
	pneedLarvae := 0.
	DronePriming := 0.

	// larvae consumption first; gets halted if there are actually no nurses present (large scale death events)
	s.nGlobals.AbortNursing = false
	if s.nStats.TotalNurses == 0 { // means all nurses already died this timestep
		s.nGlobals.AbortNursing = true // stops all subsystems from calculating consumption of larvae
	} else {
		// larval honey and pollen consumption for worker larvae
		for i := 0; i < len(s.larvae.Workers); i++ {
			hneedLarvae += s.newCons.HoneyWorkerLarva[i] * float64(s.larvae.Workers[i])
			pneedLarvae += s.newCons.PollenWorkerLarva[i] * float64(s.larvae.Workers[i])
			if i > 2 {
				s.nGlobals.WLHoney += s.newCons.HoneyWorkerLarva[i] * float64(s.larvae.Workers[i]) * s.newCons.HoneyDirect    // assumes a fraction of honey gets taken in directly from age 3 onwards
				s.nGlobals.WLPollen += s.newCons.PollenWorkerLarva[i] * float64(s.larvae.Workers[i]) * s.newCons.PollenDirect // assumes a fraction of pollen gets taken in directly from age 3 onwards
			}
		}
		s.nGlobals.Total_honey = hneedLarvae - s.nGlobals.WLHoney     // other honey needs to be predigested by nurses
		s.nGlobals.Total_pollen = (pneedLarvae - s.nGlobals.WLPollen) // roughly 95% of pollen predigested by nurses

		// larval honey and pollen consumption for drone larvae
		hneedLarvae = 0.
		pneedLarvae = 0.
		for i := 0; i < len(s.larvae.Drones); i++ {
			hneedLarvae += s.newCons.HoneyDroneLarva[i] * float64(s.larvae.Drones[i])
			pneedLarvae += s.newCons.PollenDroneLarva[i] * float64(s.larvae.Drones[i])
			if i > 2 {
				s.nGlobals.DLHoney += s.newCons.HoneyDroneLarva[i] * float64(s.larvae.Drones[i]) * s.newCons.HoneyDirect    // assumes a fraction of honey gets taken in directly from age 3 onwards
				s.nGlobals.DLPollen += s.newCons.PollenDroneLarva[i] * float64(s.larvae.Drones[i]) * s.newCons.PollenDirect // assumes a fraction of pollen gets taken in directly from age 3 onwards
			}
		}
		s.nGlobals.Total_honey += (hneedLarvae - s.nGlobals.DLHoney)   // other honey needs to be predigested by nurses
		s.nGlobals.Total_pollen += (pneedLarvae - s.nGlobals.DLPollen) // assume 95% of pollen need gets predigested by nurses, technically only 4+ day old larvae any get pollen directly though, so maybe adjust later

		// increased needs of young adult drones
		for i := 0; i < 9; i++ {
			DronePriming += s.newCons.PFPdrone / 9 * float64(s.inHive.Drones[i])
		}
		s.nGlobals.Total_pollen += DronePriming // assume that young drones get fed by nurse bees as well, but not the biggest priority when nurtients are scarce --> maybe change
	}
	// adult honey consumption
	hneedAdult := float64(s.pop.WorkersInHive+s.pop.WorkersForagers)*s.newCons.HoneyAdultWorker + float64(s.pop.DronesInHive)*s.newCons.HoneyAdultDrone

	// calculate total honey consumption and reduce storages
	hconsumption := hneedAdult + s.nGlobals.Total_honey + s.nGlobals.WLHoney + s.nGlobals.DLHoney + float64(s.pop.TotalBrood)*thermoRegBrood
	consumptionEnergy := 0.001 * hconsumption * s.energyParams.Honey

	s.stores.Honey -= consumptionEnergy
	s.cons.HoneyDaily = hconsumption

	// calculate adult pollen consumption
	pneedAdult := float64(s.pop.WorkersInHive+s.pop.WorkersForagers)*s.newCons.PollenAdultWorker + float64(s.pop.DronesInHive)*s.newCons.PollenAdultDrone

	for i := 0; i < 4; i++ {
		s.nGlobals.WorkerPriming += s.newCons.PFPworker / 4 * float64(s.inHive.Workers[i]) // assume that young workers get fed by nurses as well. In times of high brood levels young adults do eat pollen themselves already though
	}
	s.nGlobals.Total_pollen += s.nGlobals.WorkerPriming

	// calculate total pollen consumption and reduce storages
	pconsumption := (pneedAdult + s.nGlobals.Total_pollen + s.nGlobals.WLPollen + s.nGlobals.DLPollen) / 1000.0
	s.cons.PollenDaily = pconsumption
	s.stores.Pollen = math.Max(s.stores.Pollen-pconsumption, 0)
	s.stores.IdealPollen = math.Max(pconsumption*float64(s.storeParams.IdealPollenStoreDays), s.storeParams.MinIdealPollenStore)

	// calculate NurseWorkLoad
	if TotalNurseCap != 0 {
		s.nGlobals.NurseWorkLoad = s.nGlobals.Total_pollen / TotalNurseCap
	} else {
		s.nGlobals.NurseWorkLoad = 0. //
	}

	// define if the model assumes nurse amount to be sufficient
	s.nGlobals.SufficientNurses = false // insufficient nurses; this makes young workers eat their own pollen and increaeses the nurse threshold next day
	if s.nGlobals.NurseWorkLoad < 1.0 && (s.nGlobals.NurseWorkLoad != 0. || float64(s.nStats.WinterBees)/float64(s.nStats.TotalNurses) >= 0.2) {
		s.nGlobals.SufficientNurses = true // we have sufficient nurses; this influences if nurses also eat pollen to prime young workers and does not increase nurse threshold next day
	} else {
		s.nGlobals.Total_pollen -= s.nGlobals.WorkerPriming
		if TotalNurseCap != 0. {
			s.nGlobals.NurseWorkLoad = s.nGlobals.Total_pollen / TotalNurseCap
		}
	}

	if s.nStats.TotalNurses != 0 && s.nGlobals.NurseWorkLoad != 0 {
		s.nStats.MeanPollenIntake = s.nGlobals.Total_pollen/float64(s.nStats.TotalNurses) + s.newCons.PollenAdultWorker
		s.nStats.MaxPollenIntake = maxpollenpernurse*s.nGlobals.NurseWorkLoad + s.newCons.PollenAdultWorker
		s.nStats.MeanHoneyIntake = s.nGlobals.Total_honey/float64(s.nStats.TotalNurses) + s.newCons.HoneyAdultWorker
		s.nStats.MaxHoneyIntake = (s.nStats.MaxPollenIntake-s.newCons.PollenAdultWorker)/s.nGlobals.Total_pollen*s.nGlobals.Total_honey + s.newCons.HoneyAdultWorker
	} else {
		s.nStats.MeanPollenIntake = s.newCons.PollenAdultWorker
		s.nStats.MaxPollenIntake = s.newCons.PollenAdultWorker
		s.nStats.MaxHoneyIntake = s.newCons.HoneyAdultWorker
		s.nStats.MeanHoneyIntake = s.newCons.HoneyAdultWorker
	}

	// is a reduction in the nursing force possible?
	s.nGlobals.SquadstoReduce = 0
	s.nGlobals.ReductionPossible = false

	foragernursefrac := 0.
	if s.nStats.TotalNurses > 0 {
		foragernursefrac = float64(s.nStats.WinterBees+s.nStats.RevertedForagers) / float64(s.nStats.TotalNurses)
	}
	if s.nGlobals.SufficientNurses && foragernursefrac <= 0.1 && s.nStats.RevertedForagers == 0 { // is a reduction in the nursing force possible?
		TotalNurseCap_red := TotalNurseCap - float64(s.inHive.Workers[s.nGlobals.NurseAgeMax])*s.newCons.MaxPollenNurse
		if TotalNurseCap_red >= s.nGlobals.Total_pollen {
			s.nGlobals.ReductionPossible = true
		}
	} else if s.nGlobals.SufficientNurses && s.nStats.RevertedForagers != 0 {
		toReduce := TotalNurseCap - s.nGlobals.Total_pollen
		for i := 0; i <= s.nStats.RevertedForagers/100; i++ {
			if toReduce <= 0 {
				break
			} else {
				toReduce -= s.newCons.MaxPollenNurse * 100
				s.nGlobals.SquadstoReduce++
			}
		}
	}

	// REWORKED: ProteinFactorNurses
	if s.nurseParams.NewNursingLogic {
		if s.stores.Pollen > 0 { // REWORKED to use NurseWorkload instead of overall colony size including foragers
			threshold := util.Clamp(s.nGlobals.NurseWorkLoad, s.nurseParams.MinWLTH, s.nurseParams.MaxWLTH)
			s.stores.ProteinFactorNurses = util.Clamp(s.stores.ProteinFactorNurses+(threshold-s.nGlobals.NurseWorkLoad)/s.storeParams.ProteinStoreNurse, 0.0, 1.0) // increase of reservoir dependent on workload as well
		} else if s.stores.Pollen <= 0 {
			workLoad := util.Clamp(s.nGlobals.NurseWorkLoad, 0.0, 5.0)
			s.stores.ProteinFactorNurses = util.Clamp(s.stores.ProteinFactorNurses-workLoad/s.storeParams.ProteinStoreNurse, 0.0, 1.0) // now uses NurseWorkLoad instead of old workLoad which was weirdly dependent on Foragers and thus overall colony size
		}
	} else { // old ProteinFactorNurses; dependent on total colony size
		if s.stores.Pollen > 0 {
			s.stores.ProteinFactorNurses = s.stores.ProteinFactorNurses + 1.0/s.storeParams.ProteinStoreNurse
		} else {
			maxBrood := (float64(s.pop.WorkersInHive) + float64(s.pop.WorkersForagers)*s.oldNurseParams.ForagerNursingContribution) *
				s.oldNurseParams.MaxBroodNurseRatio
			workLoad := 0.0
			if maxBrood > 0 {
				workLoad = float64(s.pop.TotalBrood) / maxBrood
			}
			s.stores.ProteinFactorNurses = s.stores.ProteinFactorNurses - workLoad/s.storeParams.ProteinStoreNurse
		}
		s.stores.ProteinFactorNurses = util.Clamp(s.stores.ProteinFactorNurses, 0.0, 1.0)
	}

	// effects on ProteinFactorNurses by reduced HPG-activity, logic based on Schott et al. 2021
	if s.nurseParams.HPGEffectsPFN && !s.nurseParams.HPGIntakeRed { // if HPG effects are turned on and intake reduction is not turned on, we reduce PFN based on nectar concentration in honey stores
		if s.storesETOX.Nectarconcbeforeeating >= s.toxic.HPGthreshold {
			s.stores.ProteinFactorNurses = util.Clamp(s.stores.ProteinFactorNurses, 0.0, s.toxic.PFNexposed) // if threshold is exceeded, PFN is reduced to a new ceiling
		} else {
			s.stores.ProteinFactorNurses = util.Clamp(s.stores.ProteinFactorNurses, 0.0, 1.0)
		}
	} else {
		s.stores.ProteinFactorNurses = util.Clamp(s.stores.ProteinFactorNurses, 0.0, 1.0)
	}

}

func (s *NurseConsumptionEtox) Finalize(w *ecs.World) {}

// calcNursingMetrics calculates detailed nursing capacity and statistics by
// identifying all nurse bees in the colony, including regular nurses,
// winter bees, and reverted foragers that assist with nursing.
//
// The system tracks:
// - Total nursing capacity (= pollen processing capability here)
// - Nurse population breakdown (in-hive, winter bees, reverted foragers)
// - Nurse-to-larvae ratios and other relative ratios/fractions
//
// Returns the total nursing capacity and maximum pollen per nurse for capacity calculations.
func (s *NurseConsumptionEtox) calcNursingMetrics(w *ecs.World) (nursingcap float64, maxpollenpernurse float64) {
	s.nStats.IHbeeNurses = 0
	s.nStats.WinterBees = 0
	s.nStats.RevertedForagers = 0
	maxpollenpernurse = 0.
	for i := 4; i <= s.nGlobals.NurseAgeMax; i++ {
		s.nStats.IHbeeNurses += s.inHive.Workers[i]
		nursingcap += float64(s.inHive.Workers[i]) * s.nGlobals.CurrentMaxPollenNurse
		maxpollenpernurse = s.nGlobals.CurrentMaxPollenNurse
	}

	// reset winterbees and reverted foragers and recalculate their numbers and add them to the nursing capacity
	s.nGlobals.WinterBees = s.nGlobals.WinterBees[:0]
	s.nGlobals.Reverted = s.nGlobals.Reverted[:0]
	query := s.foragerfilter.Query()
	for query.Next() {
		act := query.Get()
		if act.Winterbee {
			s.nStats.WinterBees += 100
			s.nGlobals.WinterBees = append(s.nGlobals.WinterBees, query.Entity())
		} else if act.Reverted {
			s.nStats.RevertedForagers += 100
			s.nGlobals.Reverted = append(s.nGlobals.Reverted, query.Entity())
		}
	}
	if s.nStats.WinterBees != 0 {
		maxpollenpernurse = s.nGlobals.CurrentMaxPollenNurse // winterbees always work at 100% for now
	}
	nursingcap += float64(s.nStats.RevertedForagers+s.nStats.WinterBees) * s.nGlobals.CurrentMaxPollenNurse
	s.nStats.TotalNurses = s.nStats.IHbeeNurses + s.nStats.RevertedForagers + s.nStats.WinterBees
	s.nStats.NurseFraction = (float64(s.nStats.TotalNurses) / float64(s.pop.WorkersInHive+s.pop.WorkersForagers))

	s.nStats.NonNurseIHbees = 0
	for i := 0; i < 4; i++ {
		s.nStats.NonNurseIHbees += s.inHive.Workers[i]
	}
	for i := s.nGlobals.NurseAgeMax + 1; i < len(s.inHive.Workers); i++ {
		s.nStats.NonNurseIHbees += s.inHive.Workers[i]
	}
	current_larvae := float64(s.pop.WorkerLarvae + s.pop.DroneLarvae)
	if current_larvae == 0. {
		current_larvae = 1.
	}
	s.nStats.NL_ratio = util.Clamp(float64(s.nStats.TotalNurses)/current_larvae, 0, 10) // bounds are only there to enable helpful visualizations later on

	return
}

// resetNGlobals resets all global nursing-related variables to zero for
// the current time step's consumption calculations.
func (s *NurseConsumptionEtox) resetNGlobals(w *ecs.World) {
	s.nGlobals.Total_pollen = 0
	s.nGlobals.WLPollen = 0
	s.nGlobals.DLPollen = 0
	s.nGlobals.Total_honey = 0.
	s.nGlobals.WLHoney = 0
	s.nGlobals.DLHoney = 0
	s.nGlobals.WorkerPriming = 0.
}
