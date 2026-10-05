// TransitionForagers converts in-hive bees reaching foraging age into forager squadrons.
//
// This system implements the age-based transition from in-hive duties to foraging activities.
// Bees that reach or exceed the Age of First Foraging (AFF) are converted into forager
// squadrons based on the configured squadron size (default = 100).
//
// Forager Organization:
//   - Foragers are organized into squadrons of [params.Foragers].SquadronSize bees
//   - Each squadron operates as a single entity in the foraging system
//   - Bees not forming complete squadrons remain in the in-hive array
//
// Calculation Method:
//   - Squadron counts are calculated per cohort rather than aggregating all foragers
//   - This mimics BEEHAVE behavior and affects outcomes when AFF changes between timesteps
//   - Prevents potential overestimation of squadron creation by 1 compared to aggregation method
//
// The system saves new squadrons in temporary storage for initialization in the foraging
// module, ensuring they don't appear in population counting statistics prematurely.
package sys

import (
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
)

// TransitionForagers transitions all in-hive bees of age equal or above [globals.AgeFirstForaging.Aff]
// to forager squadrons.
type TransitionForagers struct {
	time       *resource.Tick
	params     *params.Foragers
	factory    *globals.ForagerFactory
	inHive     *globals.InHive
	aff        *globals.AgeFirstForaging
	newCohorts *globals.NewCohorts
}

func (s *TransitionForagers) Initialize(w *ecs.World) {
	s.time = ecs.GetResource[resource.Tick](w)
	s.params = ecs.GetResource[params.Foragers](w)
	s.factory = ecs.GetResource[globals.ForagerFactory](w)
	s.inHive = ecs.GetResource[globals.InHive](w)
	s.aff = ecs.GetResource[globals.AgeFirstForaging](w)
	s.newCohorts = ecs.GetResource[globals.NewCohorts](w)
}

func (s *TransitionForagers) Update(w *ecs.World) {
	aff := s.aff.Aff
	squadrons := 0
	remainder := 0

	for i := aff; i < len(s.inHive.Workers); i++ {
		newForagers := s.inHive.Workers[i]
		s.inHive.Workers[i] = 0
		squadrons += newForagers / s.params.SquadronSize // in case aff gets lowered there are 2 IHbee-cohorts getting transformed to foragers.
		remainder += newForagers % s.params.SquadronSize // BEEHAVE calculates squadrons and remainder per cohort. This can make a difference compared to first adding newForagers from both cohorts.
	}

	s.inHive.Workers[aff-1] += remainder
	s.newCohorts.Foragers = squadrons // new foragers now get "saved" here until they get initialized later
}

func (s *TransitionForagers) Finalize(w *ecs.World) {}
