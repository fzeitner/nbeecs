package sys

import (
	"math"

	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"github.com/fzeitner/nbeecs/util"

	"github.com/mlange-42/ark/ecs"
)

// PollenConsumption manages the colony's protein needs and pollen consumption.
// This system is critical for brood rearing and adult bee nutrition.
//
// The system handles four key functions:
//  1. Calculates daily pollen requirements for adults and larvae
//  2. Deducts consumed pollen from stores
//  3. Updates the ideal pollen store level based on consumption
//  4. Manages the factor (ProteinFactorNurses, PFN) that affects brood quality and mortality
//
// This system only operates during default BEEHAVE or BEEHAVE_ecotox model runs and is not used in
// the nurse bee centred (nbeecs) model version.
type PollenConsumption struct {
	needs       *params.PollenNeeds
	storeParams *params.Stores
	nurseParams *params.Nursing
	workerDev   *params.WorkerDevelopment

	stores    *globals.Stores
	consStats *globals.ConsumptionStats
	pop       *globals.PopulationStats
}

func (s *PollenConsumption) Initialize(w *ecs.World) {
	s.needs = ecs.GetResource[params.PollenNeeds](w)
	s.storeParams = ecs.GetResource[params.Stores](w)
	s.nurseParams = ecs.GetResource[params.Nursing](w)
	s.workerDev = ecs.GetResource[params.WorkerDevelopment](w)

	s.stores = ecs.GetResource[globals.Stores](w)
	s.consStats = ecs.GetResource[globals.ConsumptionStats](w)
	s.pop = ecs.GetResource[globals.PopulationStats](w)
}

func (s *PollenConsumption) Update(w *ecs.World) {
	needLarva := s.needs.WorkerLarvaTotal / float64(s.workerDev.LarvaeTime)

	needAdult := float64(s.pop.WorkersInHive+s.pop.WorkersForagers)*s.needs.Worker + float64(s.pop.DronesInHive)*s.needs.Drone
	needLarvae := float64(s.pop.WorkerLarvae)*needLarva + float64(s.pop.DroneLarvae)*s.needs.DroneLarva

	consumption := (needAdult + needLarvae) / 1000.0
	s.stores.Pollen = math.Max(s.stores.Pollen-consumption, 0)
	s.consStats.PollenDaily = consumption

	s.stores.IdealPollen = math.Max(consumption*float64(s.storeParams.IdealPollenStoreDays), s.storeParams.MinIdealPollenStore)

	if s.stores.Pollen > 0 {
		s.stores.ProteinFactorNurses = s.stores.ProteinFactorNurses + 1.0/s.storeParams.ProteinStoreNurse
	} else {
		maxBrood := (float64(s.pop.WorkersInHive) + float64(s.pop.WorkersForagers)*s.nurseParams.ForagerNursingContribution) *
			s.nurseParams.MaxBroodNurseRatio
		workLoad := 0.0
		if maxBrood > 0 {
			workLoad = float64(s.pop.TotalBrood) / maxBrood
		}
		s.stores.ProteinFactorNurses = s.stores.ProteinFactorNurses - workLoad/s.storeParams.ProteinStoreNurse
	}
	s.stores.ProteinFactorNurses = util.Clamp(s.stores.ProteinFactorNurses, 0.0, 1.0)
}

// Finalize is called when the system is no longer needed.
func (s *PollenConsumption) Finalize(w *ecs.World) {}
