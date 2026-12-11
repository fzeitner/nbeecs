package globals

import (
	"math"

	"github.com/fzeitner/nbeecs/comp"

	"github.com/mlange-42/ark/ecs"
)

// PatchFactory provides helper functions for creating flower patch entities.
//
// This factory simplifies the creation of flower patches with all required components
// and proper initialization. Patches can be configured with constant, seasonal, or
// scripted resource dynamics, and coordinates are automatically generated if not provided.
//
// Factory features:
//   - Three patch types: Constant, Seasonal, Scripted resource dynamics
//   - Automatic coordinate generation in circular arrangement around colony
//   - Full component initialization for realistic patch simulation
//   - Validation to ensure exactly one patch type per patch
//
// Components added per patch:
//   - PatchProperties: Maximum resources, concentrations, detection probability
//   - Coords: Spatial coordinates for visualization
//   - PatchDistance: Colony distance for flight calculations
//   - Trip: Flight duration and energy costs
//   - HandlingTime: Resource gathering times
//   - Resource: Current available resources and efficiency
//   - Mortality: Flight mortality risks
//   - Dance: Communication parameters
//   - Visits: Daily visitation tracking
//   - Patch type: Exactly one of ConstantPatch, SeasonalPatch, ScriptedPatch
type PatchFactory struct {
	builder *ecs.Map9[
		comp.PatchProperties, comp.Coords,
		comp.PatchDistance, comp.Trip, comp.HandlingTime,
		comp.Resource, comp.Mortality, comp.Dance,
		comp.Visits]
	initMapper *ecs.Map2[comp.Coords, comp.PatchDistance]

	constantPatchMapper *ecs.Map1[comp.ConstantPatch]
	seasonalPatchMapper *ecs.Map1[comp.SeasonalPatch]
	scriptedPatchMapper *ecs.Map1[comp.ScriptedPatch]
}

// NewPatchFactory creates a new PatchFactory with required component builders.
//
// Initializes the internal ECS component mappers needed for creating patch entities
// with their full component set. The factory handles both the spatial patch components
// and the patch type configuration components.
//
// Returns: Initialized PatchFactory ready for patch creation
func NewPatchFactory(world *ecs.World) PatchFactory {
	return PatchFactory{
		builder: ecs.NewMap9[
			comp.PatchProperties, comp.Coords,
			comp.PatchDistance, comp.Trip, comp.HandlingTime,
			comp.Resource, comp.Mortality, comp.Dance,
			comp.Visits](world),

		initMapper: ecs.NewMap2[comp.Coords, comp.PatchDistance](world),

		constantPatchMapper: ecs.NewMap1[comp.ConstantPatch](world),
		seasonalPatchMapper: ecs.NewMap1[comp.SeasonalPatch](world),
		scriptedPatchMapper: ecs.NewMap1[comp.ScriptedPatch](world),
	}
}

// CreatePatches creates multiple flower patches from configuration array.
//
// Generates the specified number of patches with automatic coordinate placement
// in a circular arrangement around the colony unless explicit coordinates are provided.
// Each patch is created with the appropriate patch type component based on the
// configuration.
func (f *PatchFactory) CreatePatches(conf []comp.PatchConfig) {
	cnt := len(conf)
	ang := (2 * math.Pi) / float64(cnt)
	for i, p := range conf {
		var coords comp.Coords
		if p.Coords == nil {
			coords = comp.Coords{
				X: math.Sin(ang*float64(i)) * p.DistToColony,
				Y: math.Cos(ang*float64(i)) * p.DistToColony,
			}
		} else {
			coords = *p.Coords
		}
		f.createPatch(p, coords)
	}
}

// createPatch creates a single flower patch entity with proper initialization.
//
// This private method handles the low-level entity creation and component attachment
// for individual patches. It includes validation to ensure exactly one patch type
// component is added.
//
// Rules:
//   - Exactly one patch type: ConstantPatch, SeasonalPatch, or ScriptedPatch
//   - Multiple patch types cause panic to prevent invalid configurations
//   - Missing patch type causes panic to ensure complete initialization
func (f *PatchFactory) createPatch(conf comp.PatchConfig, coords comp.Coords) {
	e := f.builder.NewEntityFn(nil)

	co, dist := f.initMapper.Get(e)
	*co = coords
	dist.DistToColony = conf.DistToColony

	anyPatch := false

	if conf.ConstantPatch != nil {
		f.constantPatchMapper.Add(e, conf.ConstantPatch)
		anyPatch = true
	}

	if conf.SeasonalPatch != nil {
		if anyPatch {
			panic("each patch must have exactly one of ConstantPatch, SeasonalPatch or ScriptedPatch, has multiple")
		}
		f.seasonalPatchMapper.Add(e, conf.SeasonalPatch)
		anyPatch = true
	}

	if conf.ScriptedPatch != nil {
		if anyPatch {
			panic("each patch must have exactly one of ConstantPatch, SeasonalPatch or ScriptedPatch, has multiple")
		}
		f.scriptedPatchMapper.Add(e, conf.ScriptedPatch)
		anyPatch = true
	}

	if !anyPatch {
		panic("each patch must have exactly one of ConstantPatch, SeasonalPatch or ScriptedPatch, has none")
	}
}
