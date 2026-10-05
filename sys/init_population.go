package sys

import (
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
)

// InitPopulation creates initial forager squadrons,
// based on the settings in [params.InitialPopulation].
//
// The system operates only during initialization and does not perform any
// updates during the simulation loop.
type InitPopulation struct{}

func (s *InitPopulation) Initialize(w *ecs.World) {
	init := ecs.GetResource[params.InitialPopulation](w)
	params := ecs.GetResource[params.Foragers](w)
	factory := ecs.GetResource[globals.ForagerFactory](w)
	rand := ecs.GetResource[resource.Rand](w)

	squadrons := init.Count / params.SquadronSize
	factory.CreateInitialSquadrons(squadrons, -init.MaxAge, -init.MinAge, init.MinMilage, init.MaxMilage, rand)
}

func (s *InitPopulation) Update(w *ecs.World) {}

func (s *InitPopulation) Finalize(w *ecs.World) {}
