// InitStore initializes colony storage resources based on initial configuration.
//
// This system sets up the resource storage structures that regulate colony
// energy and nutrition management. Proper store initialization is critical for
// simulating realistic colony resource dynamics and consumption behaviors.
// This system does not update, but only initializes relevant parameters once at the start.
//
// Storage Components:
//   - Honey: primary carbohydrate energy store with energy content conversion
//   - Pollen: protein resource for brood rearing and nutrition
//   - DecentHoney: threshold for adequate honey storage (BEEHAVE analogue)
//   - IdealPollen: optimal pollen storage target (BEEHAVE analogue)
//   - ProteinFactorNurses: protein availability metric for brood care
//
// Energy Conversion:
//   - Honey values are converted from mass to energy units
//   - Energy content per honey unit provided by [params.EnergyContent]
//   - Ensures consistent energy accounting across simulation systems
//
// Threshold Calculations:
//   - DecentHoney: calculated as population × per-capita requirement × energy content
//   - IdealPollen: initialized from configuration pollen parameter
//   - ProteinFactorNurses: starts at 1.0 (full protein availability)
//
// These storage levels directly affect foraging behavior, brood care decisions,
// consumption rates, and colony survival probabilities throughout the simulation.
package sys

import (
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark/ecs"
)

// InitStore initializes and adds [globals.Stores]
// according to the settings in [params.InitialStores].
type InitStore struct{}

func (s *InitStore) Initialize(w *ecs.World) {
	init := ecs.GetResource[params.InitialStores](w)
	initpop := ecs.GetResource[params.InitialPopulation](w)
	storeParams := ecs.GetResource[params.Stores](w)
	energyParams := ecs.GetResource[params.EnergyContent](w)

	stores := globals.Stores{
		Honey:  init.Honey * 1000.0 * energyParams.Honey,
		Pollen: init.Pollen,

		DecentHoney: float64(initpop.Count) * storeParams.DecentHoneyPerWorker * energyParams.Honey, // now gets initialized and updated exactly the same way as in BEEHAVE
		IdealPollen: init.Pollen,                                                                    // now gets initialized and updated exactly the same way as in BEEHAVE

		ProteinFactorNurses: 1.0,
	}

	ecs.AddResource(w, &stores)
}

func (s *InitStore) Update(w *ecs.World) {}

func (s *InitStore) Finalize(w *ecs.World) {}
