package sys

import (
	"math"

	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"github.com/fzeitner/nbeecs/util"

	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
)

// EggLaying produces new worker and drone eggs,
// based on seasonal egg laying capacity and available nurse bees.
//
//  1. Calculate seasonal egg laying rate (ELR) based on time of year
//  2. If nursing limit is enabled, adjust ELR based on available nurse capacity
//  3. Ensure ELR doesn't exceed maximum eggs per day
//  4. Limit eggs available by brood cell capacity
//  5. Calculate drone eggs if within drone season
//  6. Allocate worker and drone eggs to the first cohort
//
// The system uses the seasonal function to account for the natural variation
// in egg laying throughout the year, with peak production in spring/summer
// and reduced or no laying in winter.
type EggLaying struct {
	time        *resource.Tick
	eggs        *globals.Eggs
	pop         *globals.PopulationStats
	nurseParams *params.Nursing
	workerDev   *params.WorkerDevelopment
}

func (s *EggLaying) Initialize(w *ecs.World) {
	s.time = ecs.GetResource[resource.Tick](w)
	s.eggs = ecs.GetResource[globals.Eggs](w)
	s.pop = ecs.GetResource[globals.PopulationStats](w)
	s.nurseParams = ecs.GetResource[params.Nursing](w)
	s.workerDev = ecs.GetResource[params.WorkerDevelopment](w)
}

func (s *EggLaying) Update(w *ecs.World) {
	elr := float64(s.nurseParams.MaxEggsPerDay) * util.Season(s.time.Tick)

	if s.nurseParams.EggNursingLimit {
		emergingAge := float64(s.workerDev.EggTime + s.workerDev.LarvaeTime + s.workerDev.PupaeTime)
		elrNurse := (float64(s.pop.WorkersInHive) + float64(s.pop.WorkersForagers)*s.nurseParams.ForagerNursingContribution) *
			s.nurseParams.MaxBroodNurseRatio / emergingAge

		if elrNurse < elr {
			elr = elrNurse
		}
	}
	if elr > float64(s.nurseParams.MaxEggsPerDay) {
		elr = float64(s.nurseParams.MaxEggsPerDay)
	}
	eggs := int(math.Round(elr))
	if s.pop.TotalBrood+eggs > s.nurseParams.MaxBroodCells {
		eggs = s.nurseParams.MaxBroodCells - s.pop.TotalBrood
	}

	droneEggs := 0
	dayOfYear := int(s.time.Tick % 365)
	if dayOfYear >= s.nurseParams.DroneEggLayingSeasonStart && dayOfYear <= s.nurseParams.DroneEggLayingSeasonEnd {
		droneEggs = int(math.Max(s.nurseParams.DroneEggsProportion*float64(eggs), 0))
	}
	eggs = util.MaxInt(eggs-droneEggs, 0)

	// TODO: queen age

	s.eggs.Workers[0] = eggs
	s.eggs.Drones[0] = droneEggs
}

func (s *EggLaying) Finalize(w *ecs.World) {}
