package sys

import (
	"math"

	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark/ecs"
)

// BroodCare calculates and applies brood mortality based on food or nursing shortage.
//
// This system implements colony-level brood management by removing excess or starving
// brood when colony resources are insufficient. Brood mortality occurs due to two
// primary factors:
//  1. Nurse shortage - when brood exceeds the nursing capacity of the colony
//  2. Food shortage - when inadequate pollen prevents proper larval feeding
//
// The mortality is applied in a priority order: drone eggs → drone larvae →
// worker eggs → worker larvae. Pupae and eggs are only affected by nurse shortage.
type BroodCare struct {
	nurseParams *params.Nursing

	pop    *globals.PopulationStats
	stores *globals.Stores

	eggs   *globals.Eggs
	larvae *globals.Larvae
	pupae  *globals.Pupae
}

func (s *BroodCare) Initialize(w *ecs.World) {
	s.nurseParams = ecs.GetResource[params.Nursing](w)

	s.pop = ecs.GetResource[globals.PopulationStats](w)
	s.stores = ecs.GetResource[globals.Stores](w)

	s.eggs = ecs.GetResource[globals.Eggs](w)
	s.larvae = ecs.GetResource[globals.Larvae](w)
	s.pupae = ecs.GetResource[globals.Pupae](w)
}

func (s *BroodCare) Update(w *ecs.World) {
	maxBrood := (float64(s.pop.WorkersInHive) + float64(s.pop.WorkersForagers)*s.nurseParams.ForagerNursingContribution) *
		s.nurseParams.MaxBroodNurseRatio

	excessBrood := int(math.Ceil(float64(s.pop.TotalBrood) - maxBrood))
	lacksNurses := excessBrood > 0

	starved := int(math.Ceil((float64(s.pop.WorkerLarvae+s.pop.DroneLarvae) * (1.0 - s.stores.ProteinFactorNurses))))

	if starved > excessBrood {
		excessBrood = starved
	}

	s.killBrood(excessBrood, lacksNurses)
}

func (s *BroodCare) Finalize(w *ecs.World) {}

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
func (s *BroodCare) killBrood(excess int, lacksNurses bool) {
	if excess <= 0 {
		return
	}

	if lacksNurses {
		if excess = reduceCohorts(s.eggs.Drones, excess); excess == 0 {
			return
		}
	}
	if excess = reduceCohorts(s.larvae.Drones, excess); excess == 0 {
		return
	}

	if lacksNurses {
		if excess = reduceCohorts(s.eggs.Workers, excess); excess == 0 {
			return
		}
	}
	if excess = reduceCohorts(s.larvae.Workers, excess); excess == 0 {
		return
	}

	if lacksNurses {
		if excess = reduceCohorts(s.pupae.Drones, excess); excess == 0 {
			return
		}
		if excess = reduceCohorts(s.pupae.Workers, excess); excess == 0 {
			return
		}
	}

	panic("still brood to kill - code should not be reachable")
}

// reduceCohorts reduces a cohort array by removing bees from the oldest cohorts
// first, simulating the removal of the most developed brood. Returns the remaining
// excess to remove.
func reduceCohorts(coh []int, excess int) int {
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
