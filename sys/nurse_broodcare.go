package sys

import (
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"github.com/fzeitner/nbeecs/util"
	"math"
	"math/rand/v2"

	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
	"gonum.org/v1/gonum/stat/distuv"
)

// Nursebroodcare regulates brood care when explicit nurse bee modeling is activated
// ([params.NursingRework].NewNursingLogic); otherwise it falls back to the original BEEHAVE brood care.
//
// This system implements brood care mechanisms that can be configured
// through different parameter sets, offering various intensities and mechanisms for
// managing colony brood populations based on nurse availability and resource conditions.
//
// Brood Care Strategies:
//   - BEEHAVE Mode: Simple maximum brood limits and protein starvation based on total colony size ("ForagerNursingContribution")
//   - Nurse bee Mode: Age-based cannibalism probabilities and relative intensity based on nurse bee workload
//   - Emergency Mode: Complete nursing cessation with total brood reduction (in case no nurse bees are present)
//
// Key Mechanisms:
//   - Cannibalism: Stochastic removal of younger brood based on age-specific probabilities
//   - Brood Reduction: Systematic removal to maintain population-capacity relationships
//   - Protein Starvation: Brood mortality triggered by lack of protein resources
//
// Scientific Basis:
//   - Age-specific cannibalism rates based on Schmickl & Crailsheim (2001)
//   - Relative cannibalism intensity calculations based on protein availability workload of nurse bees
//
// BEEHAVE Mode Process:
//  1. Calculate maximum brood from in-hive workers and foragers (weighted by ForagerNursingContribution),
//     multiplied by MaxBroodNurseRatio
//  2. Determine excess brood beyond capacity
//  3. Calculate protein-starved larvae as larvae × (1 − ProteinFactorNurses)
//  4. Kill the greater of excess or starved brood
//
// Nurse bee Mode Process:
//  1. Kill adult drones if required (KillDrones)
//  2. Calculate protein-starved larvae as larvae × (1 − ProteinFactorNurses)
//  3. Compute expected cannibalism from Schmickl & Crailsheim rates
//  4. Determine the relative cannibalism intensity needed to reach this target (capped at 1.5)
//  5. Execute stochastic cannibalism with modified probabilities
//  6. If cannibalism kills fewer larvae than starved, remove the remainder deterministically
//     from drone larvae, then worker larvae (youngest cohorts first)
//  7. If brood still exceeds the BEEHAVE brood capacity, remove eggs, then larvae, then pupae
//     (drones before workers, youngest cohorts first)
//
// Emergency Mode Process (AbortNursing: no nurses were left at the previous consumption step):
//  1. Kill adult drones if required (KillDrones)
//  2. Eliminate all non-pupal brood (eggs and larvae)
//  3. Reduce the remaining brood (pupae) to the BEEHAVE brood capacity; pupae only need thermoregulation
type Nursebroodcare struct {
	oldNurseParams *params.Nursing
	NurseParams    *params.NursingRework

	stores   *globals.Stores
	eggs     *globals.Eggs
	larvae   *globals.Larvae
	pupae    *globals.Pupae
	inHive   *globals.InHive
	nGlobals *globals.NursingGlobals
	pop      *globals.PopulationStats
	rng      *resource.Rand
}

func (s *Nursebroodcare) Initialize(w *ecs.World) {
	s.oldNurseParams = ecs.GetResource[params.Nursing](w)
	s.NurseParams = ecs.GetResource[params.NursingRework](w)

	s.stores = ecs.GetResource[globals.Stores](w)
	s.eggs = ecs.GetResource[globals.Eggs](w)
	s.larvae = ecs.GetResource[globals.Larvae](w)
	s.pupae = ecs.GetResource[globals.Pupae](w)
	s.inHive = ecs.GetResource[globals.InHive](w)
	s.nGlobals = ecs.GetResource[globals.NursingGlobals](w)

	s.pop = ecs.GetResource[globals.PopulationStats](w)
	s.rng = ecs.GetResource[resource.Rand](w)
}

func (s *Nursebroodcare) Update(w *ecs.World) {
	if !s.NurseParams.NewNursingLogic { // old broodcare
		maxBrood := (float64(s.pop.WorkersInHive) + float64(s.pop.WorkersForagers)*s.oldNurseParams.ForagerNursingContribution) *
			s.oldNurseParams.MaxBroodNurseRatio

		excessBrood := int(math.Ceil(float64(s.pop.TotalBrood) - maxBrood))
		lacksNurses := excessBrood > 0

		starved := int(math.Ceil((float64(s.pop.WorkerLarvae+s.pop.DroneLarvae) * (1.0 - s.stores.ProteinFactorNurses))))

		if starved > excessBrood {
			excessBrood = starved
		}
		s.killBrood(excessBrood, lacksNurses)

	} else { // new broodcare mechanisms
		if s.nGlobals.AbortNursing { // stop nursing completely and kill everything that needs active care aside from thermoregulation
			if s.nGlobals.KillDrones {
				s.killDrones()
			}
			nonPupaeBrood := s.pop.DroneEggs + s.pop.DroneLarvae + s.pop.WorkerEggs + s.pop.WorkerLarvae
			s.killBrood(nonPupaeBrood, true) // kill all larvae and eggs; capped pupae do not die, as they are not reliant on being fed, although they might still die via reduction of excess brood

			maxBrood := (float64(s.pop.WorkersInHive) + float64(s.pop.WorkersForagers)*s.oldNurseParams.ForagerNursingContribution) *
				s.oldNurseParams.MaxBroodNurseRatio

			excessBrood := util.MaxInt(int(math.Ceil(float64(s.pop.TotalBrood-nonPupaeBrood)-maxBrood)), 0)
			s.ReduceBroodCells(excessBrood)

		} else { // new default logic for nurse centered brood care
			if s.nGlobals.KillDrones {
				s.killDrones()
			}

			starved := int(math.Ceil((float64(s.pop.WorkerLarvae+s.pop.DroneLarvae) * (1.0 - s.stores.ProteinFactorNurses)))) // a lack of protein or a lack of "feeding nurses" that provide this protein results in cannibalism

			// calculate relative cannibalism intensity here
			expectedCannibalsm := 0.      // expected count of cannibalized brood; based on Schmickl&Crailsheim (2001) in times of no pollen income
			relativeCannibalismRate := 0. // relative cannibalism intensity that is necessary to reduce brood far enough based on mean cannibalism estimates and protein stores of nurses

			for i := 0; i < 4; i++ { // calculate the mean realistic amount of cannibalize brood (Schmickl&Crailsheim, 2001)
				expectedCannibalsm += s.NurseParams.BroodCannibalismChance[i] * float64(s.larvae.Drones[i]+s.larvae.Workers[i]) // assumes drone and worker larvae get treated indifferently
			}
			if expectedCannibalsm != 0 {
				relativeCannibalismRate = min(float64(starved)/expectedCannibalsm, 1.5) // calculate the relative cannibalism rate based on the starvation imposed by ProteinFactorNurses
				// capped to a maxium of 1.5 to avoid unrealistic rates in extreme scenarios
			}

			killed := s.Cannibalize(starved, relativeCannibalismRate)

			maxBrood := (float64(s.pop.WorkersInHive) + float64(s.pop.WorkersForagers)*s.oldNurseParams.ForagerNursingContribution) *
				s.oldNurseParams.MaxBroodNurseRatio

			excessBrood := util.MaxInt(int(math.Ceil(float64(s.pop.TotalBrood-killed)-maxBrood)), 0)
			s.ReduceBroodCells(excessBrood)
		}
	}
}

func (s *Nursebroodcare) Finalize(w *ecs.World) {}

func (s *Nursebroodcare) killDrones() {
	for i := 0; i < 9; i++ { // if the age of maturity for drones changes this should be changed too; this is overall rather crude and should not be kept forever
		s.inHive.Drones[i] = 0 // technically all drones rely on getting fed by nurses and get kicked out of the brood nest in times of resource scarcity, so this should be adjusted one day
	}
}

func (s *Nursebroodcare) Cannibalize(excess int, cann_rel float64) (killed int) {
	killed = 0
	if excess <= 0 && cann_rel == 0. {
		return
	}

	if excess, killed = reduceByCannibalism(s.larvae.Drones, s.larvae.Workers, excess, cann_rel, s.NurseParams.BroodCannibalismChance, s.rng); excess == 0 {
		return
	}

	// now this only happens when "normal" killing of brood through cannibalizing is not enough to regulate brood levels
	oldexc := excess
	if excess = s.reduceCohorts(s.larvae.Drones, excess); excess == 0 {
		killed += oldexc
		return
	}
	killed += (oldexc - excess)
	oldexc = excess
	if excess = s.reduceCohorts(s.larvae.Workers, excess); excess == 0 {
		killed += oldexc
		return
	}

	panic("still brood to kill - code should not be reachable")
}

func reduceByCannibalism(cohD []int, cohW []int, exc int, cannibalismMod float64, m []float64, rng rand.Source) (excess int, killed int) {
	// reduces drone and worker cohorts below age 4 stochastically with an observed relative cannibalism chance per age
	// that is based on Schmickl&Crailsheim (2001)
	excess = exc
	killed = 0
	for i := 0; i < 4; i++ {
		// drone larvae
		num := cohD[i]
		rng_poisson := distuv.Poisson{
			Src:    &util.RandWrapper{Src: rng},
			Lambda: m[i] * cannibalismMod * float64(num),
		}
		toDie := int(rng_poisson.Rand())
		excess -= util.MinInt(toDie, num)
		killed += util.MinInt(toDie, num)
		cohD[i] = util.MaxInt(0, num-toDie)

		// and worker larvae
		num = cohW[i]
		rng_poisson = distuv.Poisson{
			Src:    &util.RandWrapper{Src: rng},
			Lambda: m[i] * cannibalismMod * float64(num),
		}
		toDie = int(rng_poisson.Rand())
		excess -= util.MinInt(toDie, num)
		killed += util.MinInt(toDie, num)
		cohW[i] = util.MaxInt(0, num-toDie)
	}
	return util.MaxInt(0, excess), killed // if more got killed due to stochasticity we still return an excess of 0
}

func (s *Nursebroodcare) ReduceBroodCells(excess int) {
	// now starts with reducing eggs of drones and workers if there is a need to reduce
	// total brood capacity based on colony size
	if excess <= 0 {
		return
	}

	if excess = reduceCohortsByAge(s.eggs.Drones, s.eggs.Workers, excess); excess == 0 {
		return
	}

	if excess = reduceCohortsByAge(s.larvae.Drones, s.larvae.Workers, excess); excess == 0 {
		return
	}

	if excess = reduceCohortsByAge(s.pupae.Drones, s.pupae.Workers, excess); excess == 0 {
		return
	}
	panic("still brood to kill - code should not be reachable") // reactivate the other reductions if this gets triggered under normal circumstances, just to test for now
}

func reduceCohortsByAge(cohD []int, cohW []int, excess int) int {
	// first reduces drone cohorts with lowest age
	for i := range cohW {
		if cohD[i] >= excess {
			cohD[i] -= excess
			return 0
		}
		excess -= cohD[i]
		cohD[i] = 0
		// then reduces worker cohorts with the lowest age
		if cohW[i] >= excess {
			cohW[i] -= excess
			return 0
		}
		excess -= cohW[i]
		cohW[i] = 0
		// and then iterates over the next age
	}
	// if there still is an excess keep on reducing the rest of the drone cohorts
	// necessary here because drones take a bit longer to develope and thus have more cohorts
	if excess > 0 {
		for i := len(cohW); i < len(cohD); i++ {
			if cohD[i] >= excess {
				cohD[i] -= excess
				return 0
			}
			excess -= cohD[i]
			cohD[i] = 0
		}
	}
	return excess
}

// killBrood removes brood from the colony based on the following priority:
//  1. Drone eggs (only if nurse shortage)
//  2. Drone larvae
//  3. Worker eggs (only if nurse shortage)
//  4. Worker larvae
//  5. Drone pupae (only if nurse shortage)
//  6. Worker pupae (only if nurse shortage)
//
// This priority reflects the colony's tendency to prioritize worker production
// over drones when resources are limited.
func (s *Nursebroodcare) killBrood(excess int, lacksNurses bool) {
	if excess <= 0 {
		return
	}

	if lacksNurses {
		if excess = s.reduceCohorts(s.eggs.Drones, excess); excess == 0 {
			return
		}
	}
	if excess = s.reduceCohorts(s.larvae.Drones, excess); excess == 0 {
		return
	}

	if lacksNurses {
		if excess = s.reduceCohorts(s.eggs.Workers, excess); excess == 0 {
			return
		}
	}
	if excess = s.reduceCohorts(s.larvae.Workers, excess); excess == 0 {
		return
	}

	if lacksNurses {
		if excess = s.reduceCohorts(s.pupae.Drones, excess); excess == 0 {
			return
		}
		if excess = s.reduceCohorts(s.pupae.Workers, excess); excess == 0 {
			return
		}
	}

	panic("still brood to kill - code should not be reachable")
}

// reduceCohorts reduces a cohort array by removing bees starting from the youngest
// cohort (index 0). Returns the remaining excess to remove.
func (s *Nursebroodcare) reduceCohorts(coh []int, excess int) int {
	for i, v := range coh {
		if v >= excess {
			coh[i] -= excess
			return 0
		}
		coh[i] = 0
		excess -= v
	}
	return excess
}
