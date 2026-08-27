package comp

import (
	"github.com/fzeitner/nbeecs/enum/activity"

	"github.com/mlange-42/ark/ecs"
)

// Milage component for forager squadrons.
type Milage struct {
	Today float32 // Milage today [km].
	Total float32 // Milage over total lifetime [km].
}

// Age component for forager squadrons.
type Age struct {
	DayOfBirth int // Date of birth for calculating the age from the current model tick.
}

// Activity component for forager squadrons.
type Activity struct {
	Current       activity.ForagerActivity // Current activity.
	PollenForager bool                     // Whether it is currently foraging for pollen.

	Winterbee bool // Whether it acts as a winterbee --> they can forage and nurse at the same time.
	Reverted  bool // Whether it has been reverted to act as a nurse bee.
}

// KnownPatch component for forager squadrons.
type KnownPatch struct {
	Nectar ecs.Entity // Known nectar patch.
	Pollen ecs.Entity // Known pollen patch.
}

// NectarLoad component for forager squadrons.
type NectarLoad struct {
	Energy float64 // Current nectar energy load per individual [kJ]
}
