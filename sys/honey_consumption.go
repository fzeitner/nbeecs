package sys

import (
	"math"

	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark/ecs"
)

// HoneyConsumption calculates the daily honey consumption and removes it from stores.
// This system models the colony's daily energy needs, which are critical for survival.
//
// The system accounts for three major energy consumers:
//  1. Adult bee resting metabolism - baseline energy needs for all adult bees
//  2. Larval nutritional requirements - energy for growth and development
//  3. Thermoregulation costs - energy to maintain optimal brood temperature
//
// Thermoregulation Logic:
//   - Calculated as (nurse metabolics - resting metabolics) / MaxBroodNurseRatio; based on Rortais et al. (2005)
//   - Disabled when no adult workers are present (impossible to maintain brood temp)
//   - Represents the energy cost per brood unit for maintaining optimal temperature
//
// Energy Conversion:
//   - Consumption calculated in kJ, then converted to honey mass using energy density
//
// Parameters controlling honey dynamics:
//   - HoneyNeeds: Daily energy requirements for different bee categories
//   - WorkerDevelopment: Larval development timing for consumption calculations
//   - EnergyContent: Honey-to-energy conversion factors
//   - Stores: Store limits and targets
//
// This system only operates during default BEEHAVE or BEEHAVE_ecotox model runs and is not used in
// the nurse bee centred (nbeecs) model version.
type HoneyConsumption struct {
	needs        *params.HoneyNeeds
	workerDev    *params.WorkerDevelopment
	nurseParams  *params.Nursing
	energyParams *params.EnergyContent
	storesParams *params.Stores

	stores *globals.Stores
	pop    *globals.PopulationStats
	cons   *globals.ConsumptionStats
}

func (s *HoneyConsumption) Initialize(w *ecs.World) {
	s.needs = ecs.GetResource[params.HoneyNeeds](w)
	s.workerDev = ecs.GetResource[params.WorkerDevelopment](w)
	s.nurseParams = ecs.GetResource[params.Nursing](w)
	s.energyParams = ecs.GetResource[params.EnergyContent](w)
	s.storesParams = ecs.GetResource[params.Stores](w)

	s.stores = ecs.GetResource[globals.Stores](w)
	s.pop = ecs.GetResource[globals.PopulationStats](w)
	s.cons = ecs.GetResource[globals.ConsumptionStats](w)
}

func (s *HoneyConsumption) Update(w *ecs.World) {
	thermoRegBrood := (s.needs.WorkerNurse - s.needs.WorkerResting) / s.nurseParams.MaxBroodNurseRatio
	needLarva := s.needs.WorkerLarvaTotal / float64(s.workerDev.LarvaeTime)

	needAdult := float64(s.pop.WorkersInHive+s.pop.WorkersForagers)*s.needs.WorkerResting + float64(s.pop.DronesInHive)*s.needs.Drone
	needLarvae := float64(s.pop.WorkerLarvae)*needLarva + float64(s.pop.DroneLarvae)*s.needs.DroneLarva

	// to prevent bugs in the Etox_Storage_Consumption subsystem it is necessary to stop thermoregulation when there
	// are no living worker bees anymore. Calculating thermoregulation with no living workers is redundant anyways.
	if s.pop.WorkersInHive+s.pop.WorkersForagers == 0 {
		thermoRegBrood = 0 // no living adults means no thermoregulation is possible
	}

	consumption := needAdult + needLarvae + float64(s.pop.TotalBrood)*thermoRegBrood
	consumptionEnergy := 0.001 * consumption * s.energyParams.Honey

	s.stores.Honey = math.Max(s.stores.Honey-consumptionEnergy, 0)
	s.cons.HoneyDaily = consumption
}

func (s *HoneyConsumption) Finalize(w *ecs.World) {}
