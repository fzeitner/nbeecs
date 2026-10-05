// InitCohorts initializes and adds the resources
// [globals.Eggs], [globals.Larvae], [globals.Pupae] and [globals.InHive].
//
// This system sets up the core population tracking structures that manage bee
// populations through their developmental stages. Each resource is initialized
// with appropriately sized arrays based on development time parameters.
//
// Resource Initialization:
//   - [globals.Eggs]: Arrays sized for egg development periods (separate for workers and drones)
//   - [globals.Larvae]: Arrays sized for larval development periods (separate for workers and drones)
//   - [globals.Pupae]: Arrays sized for pupal development periods (separate for workers and drones)
//   - [globals.InHive]: Array sized for in-hive worker age distribution and drone maximum lifespan
//   - [globals.NewCohorts]: Temporary storage for bees transitioning between stages
//
// The arrays track population counts by age cohort within each developmental stage,
// enabling age-dependent mortality, transition, and behavioral modeling.
//
// The [globals.NewCohorts] resource serves as temporary storage for bees transitioning
// between developmental stages, enabling proper decoupling of cohort transitions from
// counting operations.

package sys

import (
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark/ecs"
)

// InitCohorts initializes and adds the resources
// [globals.Eggs], [globals.Larvae], [globals.Pupae] and [globals.InHive].
type InitCohorts struct {
	eggs       globals.Eggs
	larvae     globals.Larvae
	pupae      globals.Pupae
	inHive     globals.InHive
	newCohorts globals.NewCohorts
}

func (s *InitCohorts) Initialize(w *ecs.World) {
	aff := ecs.GetResource[params.AgeFirstForaging](w)

	workerDev := ecs.GetResource[params.WorkerDevelopment](w)
	droneDev := ecs.GetResource[params.DroneDevelopment](w)

	s.eggs = globals.Eggs{
		Workers: make([]int, workerDev.EggTime),
		Drones:  make([]int, droneDev.EggTime),
	}
	ecs.AddResource(w, &s.eggs)

	s.larvae = globals.Larvae{
		Workers: make([]int, workerDev.LarvaeTime),
		Drones:  make([]int, droneDev.LarvaeTime),
	}
	ecs.AddResource(w, &s.larvae)

	s.pupae = globals.Pupae{
		Workers: make([]int, workerDev.PupaeTime),
		Drones:  make([]int, droneDev.PupaeTime),
	}
	ecs.AddResource(w, &s.pupae)

	s.inHive = globals.InHive{
		Workers: make([]int, aff.Max+1),
		Drones:  make([]int, droneDev.MaxLifespan),
	}
	ecs.AddResource(w, &s.inHive)

	s.newCohorts = globals.NewCohorts{
		IHbees:   0,
		Drones:   0,
		Foragers: 0,
	}
	ecs.AddResource(w, &s.newCohorts)

}

func (s *InitCohorts) Update(w *ecs.World) {}

func (s *InitCohorts) Finalize(w *ecs.World) {}
