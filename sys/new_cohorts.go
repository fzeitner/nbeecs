// NewCohorts initializes new in-hive bee and drone cohorts each simulation tick.
//
// This system implements a timing sequence that replicates the behavior
// of the original BEEHAVE model. The process is decoupled from other systems to
// maintain consistency of the base model, particularly for brood care dynamics.
//
// Timing Sequence:
//  1. Age cohorts advance (older bees move to subsequent age brackets)
//  2. New IHbees and drones are calculated (transition from pupae to adult)
//  3. Broodcare systems execute (using aged cohorts but not yet counting new adults)
//  4. New cohorts are initialized in this system (making them available for counting)
//
// This decoupling ensures that brood care decisions are based on the colony state
// before new adults are counted, avoiding double-counting and maintaining behavioral
// fidelity with the reference implementation.
//
// The timing difference affects quantitative model results to a small, but noticable degree;
// especially for brood population dynamics, as brood care decisions would be made with
// different population counts if new adults were counted earlier.
package sys

import (
	"github.com/fzeitner/nbeecs/globals"

	"github.com/mlange-42/ark/ecs"
)

type NewCohorts struct {
	inHive     *globals.InHive
	newCohorts *globals.NewCohorts
}

func (s *NewCohorts) Initialize(w *ecs.World) {
	s.inHive = ecs.GetResource[globals.InHive](w)
	s.newCohorts = ecs.GetResource[globals.NewCohorts](w)
}

func (s *NewCohorts) Update(w *ecs.World) {
	s.inHive.Drones[0] = s.newCohorts.Drones
	s.inHive.Workers[0] = s.newCohorts.IHbees

	s.newCohorts.Drones = 0
	s.newCohorts.IHbees = 0
}

func (s *NewCohorts) Finalize(w *ecs.World) {}
