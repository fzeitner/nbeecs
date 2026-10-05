// ReplenishPatches manages flower patch resource regeneration and seasonality.
//
// This system implements three types of patch behavior for simulating realistic
// foraging environments with varying resource availability over time.
//
// Patch Types:
//   - Constant Patches: Fixed resource levels regardless of time
//   - Seasonal Patches: Resources vary based on seasonal phenology
//   - Scripted Patches: Custom resource curves (potentially through interpolation)
//
// Resource Dynamics:
//   - Nectar and pollen reset to maximum values each timestep
//   - Maximum values determined by patch type and configuration
//   - Visit counters reset to track fresh foraging activity
//   - Properties like detection probability and nectar concentration updated
//
// Seasonal Implementation:
//   - Season factors computed from day of year
//   - Seasonal multipliers apply to base resource values
//   - Supports season shift parameter for geographic adjustments
//   - Enables simulation of flowering phenology patterns
//
// Scripted Patch Support:
//   - Custom resource arrays provided in configuration
//   - Interpolation between defined values across the year
//   - Allows arbitrary resource patterns for experimental scenarios
//   - Supports script-based environmental coupling
//
// This system provides the temporal dimension to foraging simulations, enabling
// realistic seasonal resource availability and experimental control over environmental
// conditions affecting colony foraging success and resource accumulation.
package sys

import (
	"github.com/fzeitner/nbeecs/comp"
	"github.com/fzeitner/nbeecs/util"

	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
)

// ReplenishPatches resets and replenishes flower patches to their current maximum nectar and pollen.
type ReplenishPatches struct {
	time   *resource.Tick
	filter *ecs.Filter3[comp.PatchProperties, comp.Resource, comp.Visits]

	constantFilter *ecs.Filter2[comp.PatchProperties, comp.ConstantPatch]
	seasonalFilter *ecs.Filter2[comp.PatchProperties, comp.SeasonalPatch]
	scriptedFilter *ecs.Filter2[comp.PatchProperties, comp.ScriptedPatch]
}

func (s *ReplenishPatches) Initialize(w *ecs.World) {
	s.time = ecs.GetResource[resource.Tick](w)
	s.filter = s.filter.New(w)

	s.constantFilter = s.constantFilter.New(w)
	s.seasonalFilter = s.seasonalFilter.New(w)
	s.scriptedFilter = s.scriptedFilter.New(w)
}

func (s *ReplenishPatches) Update(w *ecs.World) {
	constQuery := s.constantFilter.Query()
	for constQuery.Next() {
		props, con := constQuery.Get()

		props.MaxNectar = con.Nectar
		props.MaxPollen = con.Pollen
		props.DetectionProbability = con.DetectionProbability
		props.NectarConcentration = con.NectarConcentration
	}

	seasonalQuery := s.seasonalFilter.Query()
	for seasonalQuery.Next() {
		props, seas := seasonalQuery.Get()

		day := (s.time.Tick + int64(seas.SeasonShift)) % 365
		season := util.Season(day)

		props.MaxNectar = seas.MaxNectar * season
		props.MaxPollen = seas.MaxPollen * season

		props.DetectionProbability = seas.DetectionProbability
		props.NectarConcentration = seas.NectarConcentration
	}

	day := s.time.Tick % 365
	scriptedQuery := s.scriptedFilter.Query()
	for scriptedQuery.Next() {
		props, scr := scriptedQuery.Get()

		props.MaxNectar = util.Interpolate(scr.Nectar, float64(day), scr.Interpolation)
		props.MaxPollen = util.Interpolate(scr.Pollen, float64(day), scr.Interpolation)

		props.DetectionProbability = util.Interpolate(scr.DetectionProbability, float64(day), scr.Interpolation)
		props.NectarConcentration = util.Interpolate(scr.NectarConcentration, float64(day), scr.Interpolation)
	}

	query := s.filter.Query()
	for query.Next() {
		conf, res, visits := query.Get()

		res.MaxNectar = conf.MaxNectar * 1000 * 1000
		res.MaxPollen = conf.MaxPollen * 1000

		res.Nectar = res.MaxNectar
		res.Pollen = res.MaxPollen

		visits.Nectar = 0
		visits.Pollen = 0
	}
}

func (s *ReplenishPatches) Finalize(w *ecs.World) {}
