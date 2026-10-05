// Package comp defines entity components for ECS-based simulation.
//
// This package contains all component structures that are attached to entities
// in the simulation. Each component represents a specific aspect or capability
// of simulation entities (foragers, patches, etc.).
package comp

import (
	"github.com/fzeitner/nbeecs/enum/activity"

	"github.com/mlange-42/ark/ecs"
)

// Milage tracks flight distance statistics for forager squadrons.
//
// Records the distance flown each day and cumulatively over the forager's lifetime.
// Used for monitoring foraging activity, energy expenditure, and maximum daily
// flight limits.
type Milage struct {
	Today float32 // Milage today [km].
	Total float32 // Milage over total lifetime [km].
}

// Age tracks birth date information for forager squadrons.
//
// Records the simulation tick when the forager squadron was born originally (as IHbees), enabling
// age-based calculations for foraging decisions, winter bee determination,
// and age-specific behaviors.
type Age struct {
	DayOfBirth int // Date of birth for calculating the age from the current model tick.
}

// Activity represents the current state and behavior of forager squadrons.
//
// Manages forager activity states including resting, searching, collecting,
// dancing, and specialized behaviors.
//
// Fields:
//   - Current: The current foraging activity state (Resting, Searching, Recruited, etc.)
//   - PollenForager: Indicates whether the forager specializes in pollen collection
//   - Winterbee: Enables dual foraging and nursing capability for winter survival
//   - Reverted: Indicates forager has switched back to nurse bee role
type Activity struct {
	Current       activity.ForagerActivity // Current activity.
	PollenForager bool                     // Whether it is currently foraging for pollen.

	Winterbee bool // Whether it acts as a winterbee --> they can forage and nurse at the same time.
	Reverted  bool // Whether it has been reverted to act as a nurse bee.
}

// KnownPatch stores reference entities for patches the forager has discovered.
//
// Maintains entity references to nectar and pollen patches that the forager
// has successfully located and can return to without searching. Supports
// experience-based foraging efficiency.
type KnownPatch struct {
	Nectar ecs.Entity // Known nectar patch.
	Pollen ecs.Entity // Known pollen patch.
}

// NectarLoad tracks energy content of nectar currently carried by forager squadron.
//
// Represents the energy load per individual forager when returning from nectar
// collection flights. Used for energy balance calculations and consumption statistics.
type NectarLoad struct {
	Energy float64 // Current nectar energy load per individual [kJ]
}
