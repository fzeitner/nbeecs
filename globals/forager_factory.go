package globals

import (
	"math/rand/v2"

	"github.com/fzeitner/nbeecs/comp"
	"github.com/fzeitner/nbeecs/enum/activity"

	"github.com/mlange-42/ark/ecs"
)

// ForagerFactory provides helper functions for creating forager squadron entities.
//
// This simplifies the creation of forager squadrons with proper component
// initialization. Foragers are created as entities with multiple components including
// activity state, patch knowledge, age tracking, and load management.
//
// Factory operations:
//   - Create squadrons with specified birth dates and characteristics
//   - Generate initial forager populations for simulation startup
//   - Support winter bee and normal forager variants
//   - Handle batch creation for efficiency
//
// Note: Foragers created through this factory will need ETOX components added
// separately if pesticide exposure modeling is enabled.
type ForagerFactory struct {
	builder *ecs.Map5[comp.Activity, comp.KnownPatch, comp.Age, comp.Milage, comp.NectarLoad]
}

// NewForagerFactory creates a new ForagerFactory with the required component builder.
//
// Initializes the internal ECS component mapper needed for creating forager entities
// with their required components (Activity, KnownPatch, Age, Milage, NectarLoad).
func NewForagerFactory(world *ecs.World) ForagerFactory {
	return ForagerFactory{
		builder: ecs.NewMap5[comp.Activity, comp.KnownPatch, comp.Age, comp.Milage, comp.NectarLoad](world),
	}
}

// CreateSquadrons creates multiple forager squadrons with consistent characteristics.
//
// Generates the specified number of forager entities with identical birth dates
// and starting conditions, typically used for transitioning newly emerged adult
// in-hive bees into the foraging workforce.
//
// Parameters:
//   - count: Number of forager squadrons to create (each = 100 foragers)
//   - dayOfBirth: Model tick at which the bees (to be transitioned) were born
//   - Winterbee: If true, foragers can both forage and nurse simultaneously
func (f *ForagerFactory) CreateSquadrons(count int, dayOfBirth int, Winterbee bool) {
	f.builder.NewBatchFn(count, func(entity ecs.Entity, act *comp.Activity, _ *comp.KnownPatch, age *comp.Age, _ *comp.Milage, _ *comp.NectarLoad) {
		age.DayOfBirth = dayOfBirth
		act.Current = activity.Resting
		act.Winterbee = Winterbee
	})
}

// CreateInitialSquadrons creates initial forager populations with randomized characteristics.
//
// Generates a starting forager population for simulation initialization, with each
// squadron having random birth dates and flight distances within specified ranges.
// The randomization ensures that initial foragers have varied ages and experience.
//
// Parameters:
//   - count: Number of initial forager squadrons to create
//   - minDayOfBirth, maxDayOfBirth: Range of possible birth dates for initial foragers (default values from BEEHAVE)
//   - minMilage, maxMilage: Range of possible cumulative flight distances [km]
func (f *ForagerFactory) CreateInitialSquadrons(count int, minDayOfBirth, maxDayOfBirth int, minMilage, maxMilage float32, rnd rand.Source) {
	rng := rand.New(rnd)
	f.builder.NewBatchFn(count, func(entity ecs.Entity, act *comp.Activity, _ *comp.KnownPatch, age *comp.Age, milage *comp.Milage, _ *comp.NectarLoad) {
		age.DayOfBirth = rng.IntN(maxDayOfBirth-minDayOfBirth) + minDayOfBirth
		milage.Total = rng.Float32()*(maxMilage-minMilage) + minMilage
		act.Current = activity.Resting
	})
}
