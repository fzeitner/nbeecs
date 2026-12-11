package sys

import (
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"github.com/fzeitner/nbeecs/util"

	"github.com/mlange-42/ark/ecs"
)

// CalcAffNbeecs calculates the age of first foraging (AFF) in the nbeecs model version.
//
// The age of first foraging (AFF) determines when worker bees transition from
// in-hive duties to foraging. This system dynamically adjusts AFF based on:
//   - Food store levels (honey and pollen availability)
//   - Population structure (brood and forager ratios)
//   - Honey consumption (energy needs)
//
// The AFF is adjusted using the following thresholds and rules:
//   - Pollen stores below 50% of ideal: decrease AFF by 1 day
//   - Protein criterion: with [params.NursingRework].NewNursingLogic, empty pollen stores decrease
//     AFF by 1 day; otherwise ProteinFactorNurses below 1.0 decreases AFF by 1 day (BEEHAVE rule)
//   - Honey stores below 35 days of consumption: decrease AFF by 2 days
//   - Low forager-to-in-hive-worker ratio (< 0.3): decrease AFF by 1 day
//   - High brood ratio (> 10% of maximum brood): increase AFF by 2 days
//   - AFF more than 7 days below or above the base value: 1 day towards the base value
//
// The AFF change is limited to ±1 day per update and bounded by minimum/maximum
// parameters. This keeps the system consistent with the original AFF system ([CalcAff])
// while working with the nurse bee centred consumption systems.
type CalcAffNbeecs struct {
	affParams    *params.AgeFirstForaging
	energyParams *params.EnergyContent
	nurseParams  *params.Nursing
	consStats    *globals.ConsumptionStats
	stores       *globals.Stores
	pop          *globals.PopulationStats

	aff globals.AgeFirstForaging

	nparamsNew *params.NursingRework
	nstats     *globals.NursingStats
	nglobals   *globals.NursingGlobals
}

func (s *CalcAffNbeecs) Initialize(w *ecs.World) {
	s.affParams = ecs.GetResource[params.AgeFirstForaging](w)
	s.energyParams = ecs.GetResource[params.EnergyContent](w)
	s.nurseParams = ecs.GetResource[params.Nursing](w)
	s.consStats = ecs.GetResource[globals.ConsumptionStats](w)
	s.stores = ecs.GetResource[globals.Stores](w)
	s.pop = ecs.GetResource[globals.PopulationStats](w)

	s.aff = globals.AgeFirstForaging{
		Aff: s.affParams.Base,
	}
	ecs.AddResource(w, &s.aff)

	s.nparamsNew = ecs.GetResource[params.NursingRework](w)
	s.nstats = ecs.GetResource[globals.NursingStats](w)
	s.nglobals = ecs.GetResource[globals.NursingGlobals](w)
}

func (s *CalcAffNbeecs) Update(w *ecs.World) {
	pollenTH := 0.5
	proteinTH := 1.0
	honeyTH := 35.0 * (s.consStats.HoneyDaily / 1000) * s.energyParams.Honey
	broodTH := 0.1
	foragerToWorkerTH := 0.3

	aff := s.aff.Aff

	if s.stores.Pollen/s.stores.IdealPollen < pollenTH {
		aff--
	}
	if s.nparamsNew.NewNursingLogic {
		if s.stores.Pollen <= 0. { // introduced this second pollen criterion in case the new nurse bee centered logic is activated, which would lead to ambiguous results with PFN
			aff--
		}
	} else {
		if s.stores.ProteinFactorNurses < proteinTH {
			aff--
		}
	}
	if s.stores.Honey < honeyTH {
		aff -= 2
	}
	if s.pop.WorkersInHive > 0 &&
		float64(s.pop.WorkersForagers)/float64(s.pop.WorkersInHive) < foragerToWorkerTH {
		aff--
	}
	maxBrood := (float64(s.pop.WorkersInHive) + float64(s.pop.WorkersForagers)*s.nurseParams.ForagerNursingContribution) *
		s.nurseParams.MaxBroodNurseRatio
	if maxBrood > 0 && float64(s.pop.TotalBrood)/maxBrood > broodTH {
		aff += 2
	}

	if s.aff.Aff < s.affParams.Base-7 {
		aff++
	} else if s.aff.Aff > s.affParams.Base+7 {
		aff--
	}

	if aff < s.aff.Aff {
		aff = s.aff.Aff - 1
	} else if aff > s.aff.Aff {
		aff = s.aff.Aff + 1
	}
	//}
	s.aff.Aff = util.Clamp(aff, s.affParams.Min, s.affParams.Max)
}

func (s *CalcAffNbeecs) Finalize(w *ecs.World) {}
