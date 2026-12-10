package sys

import (
	"math"
	"math/rand/v2"

	"github.com/fzeitner/nbeecs/comp"
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
)

// EtoxStoragesNbeecs manages the compartmentalized pesticide (PPP) honey stores and calculates
// oral doses for all colony members in the nurse bee centred (nbeecs) model version.
//
// It is the nbeecs counterpart of [EtoxStorages]. Differences to the BEEHAVE_ecotox version of this
// submodel are implemented strictly to ensure that the changes of the nurse bee centred consumption
// submodel ([NurseConsumptionEtox]) are reflected in the oral dose calculations.
//
// Honey Storage Model:
// Honey is tracked in 6 compartments (ages 0-4 days plus the capped store, index 5).
// Consumption draws from the youngest compartments first. At the end of each step, the day-4 honey
// is merged (concentration-weighted) into the capped store and the other compartments shift by one
// day. Concentrations only change through this merging and the optional first-order degradation (DT50).
//
// Exposure Calculation:
//   - Foragers: individual oral doses from their own honey and pollen consumption; winter bees and
//     reverted foragers (acting as nurses) are also counted as nurse doses
//   - Nurses (in-hive cohorts aged 4 to NurseAgeMax): own consumption plus the honey and pollen
//     they process for larvae and young adults
//   - Other in-hive workers: own consumption; workers younger than 4 days additionally eat their
//     priming pollen (PFPworker) themselves if nurses are insufficient
//   - Larvae: only the directly ingested fraction (HoneyDirect, PollenDirect) from larval age 3 on;
//     PPP in food processed by nurses is assigned to the nurses
//   - Drones: cohort-based doses from their own consumption
//
// Supported Features:
//   - Honey degradation following first-order kinetics (DT50)
//   - Thermoregulation energy allocation
//   - Supply/demand verification with error checking
//   - Randomized cohort processing order (except nurse cohorts, which are processed by age)
//   - PPP fate tracking through the colony food chain
//
// The nurse bee factors of BEEHAVE_ecotox (Nursebeefix) are not used in this version due to explicit
// simulation of nurse bees making the use of these factors redundant.
// Corresponding NetLogo process: TupdateInternalExposureNectar_ETOX (adapted for nbeecs).
type EtoxStoragesNbeecs struct {
	needs          *params.HoneyNeeds
	needsPollen    *params.PollenNeeds
	workerDev      *params.WorkerDevelopment
	oldNurseParams *params.Nursing
	energyParams   *params.EnergyContent
	storesParams   *params.Stores
	foragerParams  *params.Foragers
	etox           *params.PPPApplication
	toxic          *params.PPPToxicity
	newCons        *params.ConsumptionRework
	nursing        *params.NursingRework

	beecsStores *globals.Stores
	stores      *globals.StoragesEtox
	pppFate     *globals.PPPFate
	pop         *globals.PopulationStats
	etoxStats   *globals.PopulationStatsEtox
	inHive      *globals.InHive
	inHiveEtox  *globals.InHiveEtox
	Larvae      *globals.Larvae
	LarvaeEtox  *globals.LarvaeEtox
	cons        *globals.ConsumptionStats
	nglobals    *globals.NursingGlobals
	nstats      *globals.NursingStats

	foragerExpoMapper     *ecs.Map1[comp.PPPExpo]
	foragerActivityMapper *ecs.Map1[comp.Activity]
	foragerFilter         *ecs.Filter1[comp.Age]
	foragerShuffle        []ecs.Entity

	rng *rand.Rand
}

func (s *EtoxStoragesNbeecs) Initialize(w *ecs.World) {
	s.needs = ecs.GetResource[params.HoneyNeeds](w)
	s.needsPollen = ecs.GetResource[params.PollenNeeds](w)
	s.workerDev = ecs.GetResource[params.WorkerDevelopment](w)
	s.oldNurseParams = ecs.GetResource[params.Nursing](w)
	s.energyParams = ecs.GetResource[params.EnergyContent](w)
	s.storesParams = ecs.GetResource[params.Stores](w)
	s.foragerParams = ecs.GetResource[params.Foragers](w)
	s.etox = ecs.GetResource[params.PPPApplication](w)
	s.toxic = ecs.GetResource[params.PPPToxicity](w)
	s.newCons = ecs.GetResource[params.ConsumptionRework](w)
	s.nursing = ecs.GetResource[params.NursingRework](w)

	s.beecsStores = ecs.GetResource[globals.Stores](w)
	s.stores = ecs.GetResource[globals.StoragesEtox](w)
	s.pop = ecs.GetResource[globals.PopulationStats](w)
	s.etoxStats = ecs.GetResource[globals.PopulationStatsEtox](w)
	s.pppFate = ecs.GetResource[globals.PPPFate](w)
	s.inHive = ecs.GetResource[globals.InHive](w)
	s.inHiveEtox = ecs.GetResource[globals.InHiveEtox](w)
	s.Larvae = ecs.GetResource[globals.Larvae](w)
	s.LarvaeEtox = ecs.GetResource[globals.LarvaeEtox](w)
	s.cons = ecs.GetResource[globals.ConsumptionStats](w)
	s.nglobals = ecs.GetResource[globals.NursingGlobals](w)
	s.nstats = ecs.GetResource[globals.NursingStats](w)

	s.foragerExpoMapper = s.foragerExpoMapper.New(w)
	s.foragerActivityMapper = s.foragerActivityMapper.New(w)
	s.foragerFilter = s.foragerFilter.New(w)

	s.rng = rand.New(ecs.GetResource[resource.Rand](w))
}

func (s *EtoxStoragesNbeecs) Update(w *ecs.World) {
	// initiate necessary variables
	h := 0.  // for tracking honey in between cohorts
	p := 0.  // for tracking pollen in between cohorts
	c := 0   // for tracking the amount of individuals in the cohorts
	num := 0 // for tracking number of total individuals within one caste
	s.etoxStats.CumDoseNurses = 0.

	consumed_pollen := 0. // tracker for total amount of pollen consumed in this subsystem
	consumed_honey := 0.  // tracker for total amount of honey consumed in this subsystem

	// Thermoregulation energy budget
	thermoRegBrood := (s.needs.WorkerNurse - s.needs.WorkerResting) / s.oldNurseParams.MaxBroodNurseRatio
	workerbaselineneed := s.newCons.HoneyAdultWorker
	if s.etox.ReworkedThermoETOX {
		s.stores.EtoxEnergyThermo = float64(s.pop.TotalBrood) * thermoRegBrood / float64(s.pop.WorkersForagers+s.pop.WorkersInHive) // calculate how much honey each adult IHbee/forager would need to take in extra
		workerbaselineneed += s.stores.EtoxEnergyThermo
		s.stores.EtoxEnergyThermo = 0.
	} else {
		s.stores.EtoxEnergyThermo = float64(s.pop.TotalBrood) * thermoRegBrood * 0.001 * s.energyParams.Honey // or calculate the total necessary energy
	}

	// get values for some observing/debugging variables
	s.stores.Pollenconcbeforeeating = s.stores.PPPInHivePollenConc // used in debugging and as an observing metric

	s.stores.Nectarconcbeforeeating = 0 // used in debugging and as an observing metric
	for i := range s.stores.EtoxHoneyEnergy {
		if s.stores.EtoxHoneyEnergy[i] > 0 {
			s.stores.Nectarconcbeforeeating = s.stores.EtoxHoneyConcentration[i]
			break
		}
	}

	// forager oral intake from their own consumption (honey baseline from ConsumptionRework);
	// doses of winter bees and reverted foragers also count as nurse doses
	forquery := s.foragerFilter.Query()
	for forquery.Next() {
		s.foragerShuffle = append(s.foragerShuffle, forquery.Entity())
	}
	s.rng.Shuffle(len(s.foragerShuffle), func(i, j int) { s.foragerShuffle[i], s.foragerShuffle[j] = s.foragerShuffle[j], s.foragerShuffle[i] })

	for _, e := range s.foragerShuffle {
		ppp := s.foragerExpoMapper.Get(e)
		ppp.OralDose += s.stores.PPPInHivePollenConc * s.needsPollen.Worker * 0.001
		s.pppFate.PPPforagersinHive += s.stores.PPPInHivePollenConc * s.needsPollen.Worker * 0.001 * float64(s.foragerParams.SquadronSize)
		s.pppFate.PPPforagersTotal += s.stores.PPPInHivePollenConc * s.needsPollen.Worker * 0.001 * float64(s.foragerParams.SquadronSize)

		ETOX_Consumed := workerbaselineneed * 0.001 * s.energyParams.Honey * float64(s.foragerParams.SquadronSize)
		ETOX_Consumed += s.stores.EtoxEnergyThermo
		s.stores.EtoxEnergyThermo = 0.

		intake := s.FeedOnHoneyStores(w, ETOX_Consumed, float64(s.foragerParams.SquadronSize))
		ppp.OralDose += intake

		act := s.foragerActivityMapper.Get(e)
		if act.Winterbee || act.Reverted {
			s.etoxStats.CumDoseNurses += intake * float64(s.foragerParams.SquadronSize)
			s.etoxStats.CumDoseNurses += s.stores.PPPInHivePollenConc * s.newCons.PollenAdultWorker * 0.001 * float64(s.foragerParams.SquadronSize)
		}

		s.pppFate.PPPforagersinHive += intake * float64(s.foragerParams.SquadronSize)
		s.pppFate.PPPforagersTotal += intake * float64(s.foragerParams.SquadronSize)

		consumed_pollen += s.needsPollen.Worker * float64(s.foragerParams.SquadronSize)
		consumed_honey += ETOX_Consumed
	}
	s.foragerShuffle = s.foragerShuffle[:0]

	// new nurse bee centered calculation of oral exposure from consumption
	if s.nglobals.Total_pollen > 0 {
		// these for loops are only relevant to calculate the nursing activities of foragers (winter/reverted); their own needs were already calculated above
		for _, e := range s.nglobals.WinterBees {
			ppp := s.foragerExpoMapper.Get(e)
			ppp.OralDose += s.stores.PPPInHivePollenConc * s.nglobals.CurrentMaxPollenNurse * s.nglobals.NurseWorkLoad * 0.001 // should not matter because there is seldom a PPP application scenario in winter/early spring anyways

			pollentoeat := s.nglobals.CurrentMaxPollenNurse * s.nglobals.NurseWorkLoad * float64(s.foragerParams.SquadronSize)
			s.etoxStats.CumDoseNurses += pollentoeat * s.stores.PPPInHivePollenConc * 0.001

			honeytoeat := (s.nglobals.Total_honey * (pollentoeat / s.nglobals.Total_pollen)) // consumed honey is calculated via the fraction of total pollen that this squadron ate because NurseWorkLoad is only coupled to consumed pollen

			s.nglobals.Total_honey -= honeytoeat
			s.nglobals.Total_pollen -= pollentoeat

			ETOX_Consumed := honeytoeat * 0.001 * s.energyParams.Honey
			ppphoney := s.FeedOnHoneyStores(w, ETOX_Consumed, float64(s.foragerParams.SquadronSize))
			ppp.OralDose += ppphoney

			s.pppFate.PPPNurses += ppphoney * float64(s.foragerParams.SquadronSize)
			s.etoxStats.CumDoseNurses += ppphoney * float64(s.foragerParams.SquadronSize)

			consumed_pollen += pollentoeat
			consumed_honey += honeytoeat * 0.001 * s.energyParams.Honey
		}
		for _, e := range s.nglobals.Reverted { // and the reverted foragers here
			ppp := s.foragerExpoMapper.Get(e)
			ppp.OralDose += s.stores.PPPInHivePollenConc * s.nglobals.CurrentMaxPollenNurse * s.nglobals.NurseWorkLoad * 0.001

			pollentoeat := s.nglobals.CurrentMaxPollenNurse * s.nglobals.NurseWorkLoad * float64(s.foragerParams.SquadronSize)
			s.etoxStats.CumDoseNurses += pollentoeat * s.stores.PPPInHivePollenConc * 0.001

			honeytoeat := (s.nglobals.Total_honey * (pollentoeat / s.nglobals.Total_pollen)) // consumed honey is calculated via the fraction of total pollen that this squadron ate because NurseWorkLoad is only coupled to consumed pollen

			s.nglobals.Total_honey -= honeytoeat
			s.nglobals.Total_pollen -= pollentoeat

			ETOX_Consumed := honeytoeat * 0.001 * s.energyParams.Honey
			ppphoney := s.FeedOnHoneyStores(w, ETOX_Consumed, float64(s.foragerParams.SquadronSize))
			ppp.OralDose += ppphoney

			s.pppFate.PPPNurses += ppphoney * float64(s.foragerParams.SquadronSize)
			s.etoxStats.CumDoseNurses += ppphoney * float64(s.foragerParams.SquadronSize)

			consumed_pollen += pollentoeat
			consumed_honey += honeytoeat * 0.001 * s.energyParams.Honey
		}
	}

	// non-nurse inhive bees first
	ETOX_consumed := s.stores.EtoxEnergyThermo
	s.stores.EtoxEnergyThermo = 0.
	s.etoxStats.CumDoseIHBees, c, h, p, s.nstats.NonNurseIHbees = s.CalcDosePerCohortHPGWorkers(w, s.inHive.Workers, s.inHiveEtox.WorkerCohortDose, ETOX_consumed, workerbaselineneed, s.newCons.PollenAdultWorker, s.nglobals.SufficientNurses)
	consumed_honey += h
	consumed_pollen += p
	s.etoxStats.NumberIHbeeCohorts = c
	s.pppFate.PPPIHbees += s.etoxStats.CumDoseIHBees
	if s.nstats.NonNurseIHbees != 0 {
		ETOX_consumed = 0.
	}

	// nurse specific consumption here
	IHnurseIntake := 0.
	IHnurseIntake, _, h, p, s.nstats.IHbeeNurses = s.CalcDosePerCohortNursing(w, s.inHive.Workers, s.inHiveEtox.WorkerCohortDose, ETOX_consumed, workerbaselineneed, s.nglobals.Total_honey, s.nglobals.Total_pollen)
	consumed_honey += h
	consumed_pollen += p
	s.etoxStats.CumDoseNurses += IHnurseIntake
	s.pppFate.PPPNurses += IHnurseIntake

	s.etoxStats.MeanDoseIHBees = 0.
	s.etoxStats.MeanDoseNurses = 0.
	if s.nstats.TotalNurses > 0 {
		s.etoxStats.MeanDoseNurses = s.etoxStats.CumDoseNurses / float64(s.nstats.TotalNurses)
	}
	if s.nstats.NonNurseIHbees > 0 {
		s.etoxStats.MeanDoseIHBees = s.etoxStats.CumDoseIHBees / float64(s.nstats.NonNurseIHbees)
	}

	if !s.nglobals.AbortNursing { // no feeding anymore if there are no nurses
		// continue with worker larvae
		s.etoxStats.CumDoseLarvae, _, h, p, num = s.CalcDosePerCohortNursingWLarvae(w, s.Larvae.Workers, s.LarvaeEtox.WorkerCohortDose, s.nglobals.WLHoney, s.nglobals.WLPollen)
		if s.pop.WorkerLarvae > 0 {
			s.etoxStats.MeanDoseLarvae = s.etoxStats.CumDoseLarvae / float64(num)
		} else {
			s.etoxStats.MeanDoseLarvae = 0.
		}
		consumed_honey += h
		consumed_pollen += p
		s.pppFate.PPPlarvae += s.etoxStats.CumDoseLarvae

		// and drone larvae
		s.etoxStats.CumDoseDroneLarvae, _, h, p, num = s.CalcDosePerCohortNursingDLarvae(w, s.Larvae.Drones, s.LarvaeEtox.DroneCohortDose, s.nglobals.DLHoney, s.nglobals.DLPollen)
		if s.pop.DroneLarvae > 0 {
			s.etoxStats.MeanDoseDroneLarvae = s.etoxStats.CumDoseDroneLarvae / float64(num)
		} else {
			s.etoxStats.MeanDoseDroneLarvae = 0.
		}
		consumed_honey += h
		consumed_pollen += p
		s.pppFate.PPPdlarvae += s.etoxStats.CumDoseDroneLarvae
	}
	// and drones
	s.etoxStats.CumDoseDrones, _, h, p, num = s.CalcDosePerCohort(w, s.inHive.Drones, s.inHiveEtox.DroneCohortDose, 0, s.newCons.HoneyAdultDrone, s.newCons.PollenAdultDrone, float64(1), float64(1))
	if num > 0 { // guard on the adult drone count used as divisor
		s.etoxStats.MeanDoseDrones = s.etoxStats.CumDoseDrones / float64(num)
	} else {
		s.etoxStats.MeanDoseDrones = 0.
	}
	consumed_honey += h
	consumed_pollen += p
	s.pppFate.PPPdrones += s.etoxStats.CumDoseDrones

	if s.etox.DegradationHoney {
		s.DegradeHoney(w)
	}

	// checkpoint for bugfixing honey consumption in etox
	if math.Round(consumed_honey-(s.cons.HoneyDaily*0.001*s.energyParams.Honey)) != 0 || math.Round(consumed_pollen/1000.0-s.cons.PollenDaily) != 0 {
		panic("Fatal error in honey store dose calculations, model output will be wrong!")
	}

	s.ShiftHoney(w)

	s.stores.PPPpollenTotal = s.stores.PPPInHivePollenConc * s.beecsStores.Pollen
	s.stores.PPPhoneyTotal = s.calcPPPhoneytotal(w)
	s.stores.PPPTotal = s.stores.PPPpollenTotal + s.stores.PPPhoneyTotal
}

func (s *EtoxStoragesNbeecs) calcPPPhoneytotal(w *ecs.World) (totalPPP float64) {
	totalPPP = 0.
	for i := range s.stores.EtoxHoneyEnergy {
		totalPPP += s.stores.EtoxHoneyEnergy[i] * s.stores.EtoxHoneyConcentration[i]
	}
	return
}

func (s *EtoxStoragesNbeecs) CalcDosePerCohortNursing(w *ecs.World, coh []int, dose []float64, init_honeyenergy float64, ownHoneyNeed float64, total_honey float64, total_pollen float64) (CumDose float64, Ncohortcounter int, consumed float64, pconsumedtotal float64, num int) {
	// dose calculation for nurses dependent on their own intake and the honey/pollen they additionally eat to provide nutrient secretions to larvae and other young adults
	CumDose = 0.
	Ncohortcounter = 0
	consumed = 0.       // tracker for total honey consumed
	hconsumed := 0.     // tracker for honey consumed only for nursing other bees/larvae
	pconsumedtotal = 0. // tracker for total pollen consumed by nurses (nursing share plus their own need)

	for i := 4; i <= s.nglobals.NurseAgeMax; i++ {
		ETOX_PPPOralDose := 0.
		ETOX_Consumed_Honey := init_honeyenergy

		if coh[i] != 0 {
			Ncohortcounter++
			num += coh[i]
			init_honeyenergy = 0.

			pconsumed := s.nglobals.CurrentMaxPollenNurse * s.nglobals.NurseWorkLoad * float64(coh[i])
			ETOX_PPPOralDose += s.stores.PPPInHivePollenConc * 0.001 * (s.nglobals.CurrentMaxPollenNurse*s.nglobals.NurseWorkLoad + s.newCons.PollenAdultWorker) // intake from pollen
			pconsumedtotal += (pconsumed + s.newCons.PollenAdultWorker*float64(coh[i]))

			fraction_consumed := 0.
			if total_pollen != 0 {
				fraction_consumed = pconsumed / total_pollen
			}
			hconsumed += fraction_consumed * total_honey

			ETOX_Consumed_Honey += (fraction_consumed*total_honey + ownHoneyNeed*float64(coh[i])) * 0.001 * s.energyParams.Honey
			ETOX_PPPOralDose += s.FeedOnHoneyStores(w, ETOX_Consumed_Honey, float64(coh[i])) // calculates the exposition from consumption of stored honey
			consumed += ETOX_Consumed_Honey

			dose[i] = ETOX_PPPOralDose
			CumDose += ETOX_PPPOralDose * float64(coh[i])
		} else {
			dose[i] = 0
		}
	}
	total_pollen += s.newCons.PollenAdultWorker * float64(num)
	if math.Round(pconsumedtotal-total_pollen) != 0 || math.Round(hconsumed-total_honey) != 0 {
		panic("Fatal error in dose calculations, model output will be wrong!")
	}
	return
}

func (s *EtoxStoragesNbeecs) CalcDosePerCohortHPGWorkers(w *ecs.World, coh []int, dose []float64, init_honeyenergy float64, honey_need float64, pollen_need float64, SuffNurses bool) (CumDose float64, cohortcounter int, consumed float64, pconsumed float64, num int) {
	// dose calculation for all non-nurse in-hive worker cohorts (younger than 4 days or older than NurseAgeMax);
	// workers younger than 4 days additionally eat their priming pollen (PFPworker/4) themselves if nurses are insufficient
	CumDose = 0.
	cohortcounter = 0
	consumed = 0. // tracker for total honey consumed
	num = 0
	pconsumed = 0.

	order := s.rng.Perm(len(coh)) // randomize order to further emulate NetLogo ask function
	for _, i := range order {
		if i >= 4 && i <= s.nglobals.NurseAgeMax { // exclude nurses here
			continue
		}
		ETOX_PPPOralDose := 0.
		ETOX_Consumed_Honey := init_honeyenergy
		pollentoeat := pollen_need
		if coh[i] != 0 {
			num += coh[i]
			cohortcounter += 1
			init_honeyenergy = 0.

			ETOX_Consumed_Honey += honey_need * 0.001 * s.energyParams.Honey * float64(coh[i])
			ETOX_PPPOralDose += s.FeedOnHoneyStores(w, ETOX_Consumed_Honey, float64(coh[i])) // calculates the exposition from consumption of stored honey

			consumed += ETOX_Consumed_Honey

			if i < 4 && !SuffNurses {
				pollentoeat += s.newCons.PFPworker / 4
			}
			ETOX_PPPOralDose += s.stores.PPPInHivePollenConc * pollentoeat * 0.001 // intake from pollen
			pconsumed += pollentoeat * float64(coh[i])

			dose[i] = ETOX_PPPOralDose
			CumDose += ETOX_PPPOralDose * float64(coh[i])
		} else {
			dose[i] = 0
		}
	}
	return
}

func (s *EtoxStoragesNbeecs) CalcDosePerCohortNursingWLarvae(w *ecs.World, coh []int, dose []float64, honey float64, pollen float64) (CumDose float64, cohortcounter int, consumed float64, pconsumed float64, num int) {
	// dose calculation for worker larvae with nursing
	CumDose = 0.
	consumed = 0.
	pconsumed = 0.
	num = 0

	order := s.rng.Perm(len(coh)) // randomize order to further emulate NetLogo ask function
	for _, i := range order {
		ETOX_PPPOralDose := 0.
		ETOX_Consumed_Honey := 0.
		num += coh[i]

		if coh[i] != 0 {
			cohortcounter += 1
			if i > 2 {

				ETOX_Consumed_Honey += s.newCons.HoneyWorkerLarva[i] * float64(coh[i]) * s.newCons.HoneyDirect * 0.001 * s.energyParams.Honey
				ETOX_PPPOralDose += s.FeedOnHoneyStores(w, ETOX_Consumed_Honey, float64(coh[i])) // calculates the exposition from consumption of stored honey

				consumed += ETOX_Consumed_Honey
				pconsumed += s.newCons.PollenWorkerLarva[i] * s.newCons.PollenDirect * float64(coh[i])

				ETOX_PPPOralDose += s.stores.PPPInHivePollenConc * s.newCons.PollenWorkerLarva[i] * s.newCons.PollenDirect * 0.001 // intake from pollen

				dose[i] = ETOX_PPPOralDose
				CumDose += ETOX_PPPOralDose * float64(coh[i])
			} else {
				dose[i] = 0.
			}
		} else {
			dose[i] = 0.
		}

	}
	if math.Round((consumed/(0.001*s.energyParams.Honey))-honey) != 0 || math.Round(pconsumed-pollen) != 0 {
		panic("Fatal error in dose calculations, model output will be wrong!")
	}
	return
}

func (s *EtoxStoragesNbeecs) CalcDosePerCohortNursingDLarvae(w *ecs.World, coh []int, dose []float64, honey float64, pollen float64) (CumDose float64, cohortcounter int, consumed float64, pconsumed float64, num int) {
	// dose calculation for drone larvae with nursing
	CumDose = 0.
	consumed = 0.
	pconsumed = 0.
	num = 0

	order := s.rng.Perm(len(coh)) // randomize order to further emulate NetLogo ask function
	for _, i := range order {
		ETOX_PPPOralDose := 0.
		ETOX_Consumed_Honey := 0.
		num += coh[i]

		if coh[i] != 0 {
			cohortcounter += 1

			if i > 2 {
				ETOX_Consumed_Honey += s.newCons.HoneyDroneLarva[i] * float64(coh[i]) * s.newCons.HoneyDirect * 0.001 * s.energyParams.Honey
				ETOX_PPPOralDose += s.FeedOnHoneyStores(w, ETOX_Consumed_Honey, float64(coh[i])) // calculates the exposition from consumption of stored honey

				consumed += ETOX_Consumed_Honey
				pconsumed += s.newCons.PollenDroneLarva[i] * s.newCons.PollenDirect * float64(coh[i])

				ETOX_PPPOralDose += s.stores.PPPInHivePollenConc * s.newCons.PollenDroneLarva[i] * s.newCons.PollenDirect * 0.001 // intake from pollen

				dose[i] = ETOX_PPPOralDose
				CumDose += ETOX_PPPOralDose * float64(coh[i])
			} else {
				dose[i] = 0.
			}
		} else {
			dose[i] = 0.
		}
	}
	if math.Round((consumed/(0.001*s.energyParams.Honey))-honey) != 0 || math.Round(pconsumed-pollen) != 0 {
		panic("Fatal error in dose calculations, model output will be wrong!")
	}
	return
}

func (s *EtoxStoragesNbeecs) CalcDosePerCohort(w *ecs.World, coh []int, dose []float64, init_honeyenergy float64, honey_need float64, pollen_need float64, nursebeefactorHoney float64, nursebeefactorPollen float64) (CumDose float64, cohortcounter int, consumed float64, pconsumed float64, num int) {
	// this is the baseline version with the logic of the original BEEHAVE_ecotox function
	CumDose = 0.
	cohortcounter = 0
	consumed = 0.
	num = 0
	pconsumed = 0.

	order := s.rng.Perm(len(coh)) // randomize order to further emulate NetLogo ask function
	for _, i := range order {
		ETOX_PPPOralDose := 0.
		ETOX_Consumed_Honey := init_honeyenergy

		if coh[i] != 0 {
			init_honeyenergy = 0.
			cohortcounter++
			num += coh[i]

			ETOX_Consumed_Honey += honey_need * 0.001 * s.energyParams.Honey * float64(coh[i])
			ETOX_PPPOralDose += s.FeedOnHoneyStores(w, ETOX_Consumed_Honey, float64(coh[i])) // calculates the exposition from consumption of stored honey

			if s.etox.Nursebeefix {
				s.etoxStats.PPPNursebees += ETOX_PPPOralDose * (1 - nursebeefactorHoney) * float64(coh[i])
				s.etoxStats.PPPNursebees += s.stores.PPPInHivePollenConc * pollen_need * 0.001 * (1 - nursebeefactorPollen) * float64(coh[i])
			}
			ETOX_PPPOralDose = ETOX_PPPOralDose * nursebeefactorHoney
			ETOX_PPPOralDose += s.stores.PPPInHivePollenConc * pollen_need * 0.001 * nursebeefactorPollen // intake from pollen

			consumed += ETOX_Consumed_Honey
			pconsumed += pollen_need * float64(coh[i])

			dose[i] = ETOX_PPPOralDose
			CumDose += ETOX_PPPOralDose * float64(coh[i])
		} else {
			dose[i] = 0
		}
	}
	return
}

func (s *EtoxStoragesNbeecs) FeedOnHoneyStores(w *ecs.World, cons float64, number float64) (oralDose float64) {
	oralDose = 0.

	// deflated the FeedOnHoneyStores function by introducing a slice for the honey stores and their PPP concentrations
	// and simply iterating over this slice and breaking it in the process if consumption goal is reached.
	for i, _ := range s.stores.EtoxHoneyEnergy {
		if cons < s.stores.EtoxHoneyEnergy[i] {
			oralDose += cons * s.stores.EtoxHoneyConcentration[i] / number
			s.stores.EtoxHoneyEnergy[i] -= cons
			cons = 0
			break
		} else {
			oralDose += s.stores.EtoxHoneyEnergy[i] * s.stores.EtoxHoneyConcentration[i] / number
			cons -= s.stores.EtoxHoneyEnergy[i]
			s.stores.EtoxHoneyEnergy[i] = 0
		}
	}
	// all etox honey compartments are empty: remember the unmet consumption here, which was
	// withdrawn from the beecs honey store (see StoragesEtox.HoneyShortfall) although stores are empty.
	s.stores.HoneyShortfall += cons
	return
}

func (s *EtoxStoragesNbeecs) DegradeHoney(w *ecs.World) {
	// if this ever is to be turned on PPPfate oberver should be introduced here if someone wanted to create a mass balance again
	DT50honey := s.etox.DT50honey
	for i := range s.stores.EtoxHoneyEnergy {
		s.stores.EtoxHoneyConcentration[i] = s.stores.EtoxHoneyConcentration[i] * math.Exp(-math.Log(2)/DT50honey) // Dissappearance of the pesticide in the honey following a single first-order kinetic
	}
}

func (s *EtoxStoragesNbeecs) ShiftHoney(w *ecs.World) {
	// shift from the 4 day old honey stores to capped first and combine their PPP concentrations to make place for the other stores
	combinedHoney := s.stores.EtoxHoneyEnergy[4] + s.stores.EtoxHoneyEnergy[5]

	if combinedHoney > 0 {
		s.stores.EtoxHoneyConcentration[5] = (s.stores.EtoxHoneyEnergy[5]*s.stores.EtoxHoneyConcentration[5] +
			s.stores.EtoxHoneyEnergy[4]*s.stores.EtoxHoneyConcentration[4]) / combinedHoney
		s.stores.EtoxHoneyEnergy[5] = combinedHoney
	}

	// shift honey and concentration of all other stores by one day
	for i := 4; i > 0; i-- {
		s.stores.EtoxHoneyEnergy[i] = s.stores.EtoxHoneyEnergy[i-1]
		s.stores.EtoxHoneyConcentration[i] = s.stores.EtoxHoneyConcentration[i-1]
	}
	// reset the freshest stores to 0
	s.stores.EtoxHoneyEnergy[0] = 0
	s.stores.EtoxHoneyConcentration[0] = 0

	// Resync after a starvation period: if the etox honey compartments ran empty during this
	// timestep, the unmet consumption was still withdrawn from the beecs honey store (which may
	// have been refilled by foraging later on the same day). Remove it from the etox compartments
	// proportionally, which keeps their PPP concentrations unchanged.
	s.resyncHoneyShortfall()

	// if stores are < 0 this means all honey has been used up. In this case the colony dies from starvation,
	// as is the case in BEEHAVE.
	// The rest of this code is only to make sure no bugs occur from negative stores in this case.
	if s.beecsStores.Honey <= 0 || s.stores.EtoxHoneyConcentration[5] < 0 {
		s.beecsStores.Honey = 0
		for i := range s.stores.EtoxHoneyEnergy {
			s.stores.EtoxHoneyEnergy[i] = 0
			s.stores.EtoxHoneyConcentration[i] = 0
		}
	}

	// check for any large deviations between the stores to make sure the subsystem works as intended
	sumEtoxStores := 0.
	for _, val := range s.stores.EtoxHoneyEnergy {
		sumEtoxStores += val
	}
	// adjusted this panic to 0.1% acceptable deviation from the honey store in each timestep; 0.1% deemed acceptable due to possibility of floating point errors on many occasions
	if math.Round((sumEtoxStores))*1.001 < math.Round(s.beecsStores.Honey) ||
		math.Round((sumEtoxStores))*0.999 > math.Round(s.beecsStores.Honey) {
		panic("Fatal error in honey store dose calculations, model output will be wrong!") // should debug why this triggers sometimes on very long simulation runs through small differences once there is time
	}
}

// resyncHoneyShortfall removes the honey energy that could not be taken from the (empty)
// etox honey compartments during this timestep (StoragesEtox.HoneyShortfall) from the
// compartments, proportionally to their content, and resets the shortfall.
func (s *EtoxStoragesNbeecs) resyncHoneyShortfall() {
	shortfall := s.stores.HoneyShortfall
	s.stores.HoneyShortfall = 0
	if shortfall <= 0 {
		return
	}
	sum := 0.
	for _, val := range s.stores.EtoxHoneyEnergy {
		sum += val
	}
	if sum <= 0 {
		return
	}
	factor := math.Max(sum-shortfall, 0) / sum
	for i := range s.stores.EtoxHoneyEnergy {
		s.stores.EtoxHoneyEnergy[i] *= factor
	}
}

func (s *EtoxStoragesNbeecs) Finalize(w *ecs.World) {}
