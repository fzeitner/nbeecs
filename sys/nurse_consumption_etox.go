package sys

import (
	"math"

	"github.com/fzeitner/nbeecs/comp"
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"github.com/fzeitner/nbeecs/util"

	"github.com/mlange-42/ark/ecs"
)

// NurseConsumptionEtox regulates all in-hive consumption of honey and pollen
// when pesticide exposure modeling is enabled. It works like [NurseConsumption],
// but can additionally be used to experimentally simulate sublethal effects of
// PPP on the hypopharyngeal glands (HPG) of nurse bees.
//
// This system replaces the separate honey and pollen consumption systems
// used in the base model, providing more detailed modeling of:
//   - Age-specific larval nutritional requirements
//   - Nurse bee workload and capacity calculations
//   - Worker and drone priming (nutritional preparation for fully-developed adult life stage)
//   - ProteinFactorNurses (PFN) dynamics based on nurse workload (if [params.NursingRework].NewNursingLogic
//     is enabled; otherwise the original BEEHAVE logic is used)
//
// Order of most relevant processes:
//  1. Apply the HPG-induced reduction of the maximum pollen intake per nurse (if enabled)
//  2. Calculate nursing capacity and thermoregulation needs (as in base model)
//  3. Reset the consumption accumulators; calculate age-specific larval needs and drone priming
//  4. Calculate adult honey needs and remove honey from the stores
//  5. Calculate worker priming and adult pollen needs and remove pollen from the stores
//  6. Calculate nurse workload and sufficiency indicators
//  7. Check whether the nursing force can be reduced
//  8. Update ProteinFactorNurses (PFN)
//  9. Apply the HPG-induced PFN ceiling (if enabled)
//
// The system provides detailed statistics on nurse performance, resource
// distribution, and colony nutritional status supporting more realistic
// simulation of colony development under varying resource conditions.
//
// Experimental sublethal HPG effects are triggered only when the effect switch is activated before a run
// via the respective parameter setting [params.nurseParams] and when the PPP concentration of the
// youngest non-empty honey compartment in the previous step is at or above [params.PPPToxicity].HPGthreshold.
// The two mechanisms are mutually exclusive; the intake reduction takes priority:
//  1. HPG intake reduction ([params.NursingRework].HPGIntakeRed): the maximum pollen intake per nurse
//     is multiplied by MaxPollenRed, which reduces nursing capacity and raises nurse workload
//  2. PFN ceiling ([params.NursingRework].HPGEffectsPFN, only if HPGIntakeRed is off):
//     ProteinFactorNurses is capped at PFNexposed, which limits brood care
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
		s.nGlobals.Total_pollen = (pneedLarvae - s.nGlobals.WLPollen) // pollen processed by nurses: (1 - PollenDirect) for larvae from age 3 on, all of it for younger larvae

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
		s.nGlobals.Total_pollen += (pneedLarvae - s.nGlobals.DLPollen) // pollen processed by nurses: (1 - PollenDirect) for larvae from age 3 on, all of it for younger larvae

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
		TotalNurseCap_red := TotalNurseCap - float64(s.inHive.Workers[s.nGlobals.NurseAgeMax])*s.nGlobals.CurrentMaxPollenNurse
		if TotalNurseCap_red >= s.nGlobals.Total_pollen {
			s.nGlobals.ReductionPossible = true
		}
	} else if s.nGlobals.SufficientNurses && s.nStats.RevertedForagers != 0 {
		toReduce := TotalNurseCap - s.nGlobals.Total_pollen
		for i := 0; i <= s.nStats.RevertedForagers/100; i++ {
			if toReduce <= 0 {
				break
			} else {
				toReduce -= s.nGlobals.CurrentMaxPollenNurse * 100 // use the (possibly HPG-reduced) capacity per nurse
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

	// store today's nurse count for NurseRecruitment of the next day
	s.nGlobals.TotalNursesLastDay = s.nStats.TotalNurses
}

func (s *NurseConsumptionEtox) Finalize(w *ecs.World) {}

// calcNursingMetrics calculates nursing capacity
//
// Returns the total nursing capacity and maximum pollen per nurse for capacity calculations.
func (s *NurseConsumptionEtox) calcNursingMetrics(w *ecs.World) (nursingcap float64, maxpollenpernurse float64) {
	maxpollenpernurse = s.nGlobals.CurrentMaxPollenNurse
	nursingcap = float64(s.nStats.TotalNurses) * s.nGlobals.CurrentMaxPollenNurse

	return
}

// resetNGlobals resets the per-step consumption accumulators of [globals.NursingGlobals]
// (Total_honey, Total_pollen, WLHoney, WLPollen, DLHoney, DLPollen, WorkerPriming) to zero.
func (s *NurseConsumptionEtox) resetNGlobals(w *ecs.World) {
	s.nGlobals.Total_pollen = 0
	s.nGlobals.WLPollen = 0
	s.nGlobals.DLPollen = 0
	s.nGlobals.Total_honey = 0.
	s.nGlobals.WLHoney = 0
	s.nGlobals.DLHoney = 0
	s.nGlobals.WorkerPriming = 0.
}
