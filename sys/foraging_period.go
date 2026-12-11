package sys

import (
	"math/rand/v2"

	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
)

// CalcForagingPeriod calculates the daily foraging period for the simulation.
//
// This system manages the daily time window during which foraging activities can
// occur. The foraging period varies throughout the year based on seasonal data,
// reflecting natural variations in daylight hours and weather conditions that
// affect bee foraging behavior.
//
// The system supports both deterministic year sequences and random year selection
// to capture inter-annual variability in foraging conditions. The foraging period
// is expressed in seconds available for foraging each day.
type CalcForagingPeriod struct {
	time         *resource.Tick
	periodParams *params.ForagingPeriod
	periodData   *globals.ForagingPeriodData
	period       globals.ForagingPeriod

	rng *rand.Rand
}

func (s *CalcForagingPeriod) Initialize(w *ecs.World) {
	s.time = ecs.GetResource[resource.Tick](w)
	s.periodParams = ecs.GetResource[params.ForagingPeriod](w)
	s.periodData = ecs.GetResource[globals.ForagingPeriodData](w)

	s.period = globals.ForagingPeriod{}
	ecs.AddResource(w, &s.period)

	src := ecs.GetResource[resource.Rand](w)
	s.rng = rand.New(src)
}

func (s *CalcForagingPeriod) Update(w *ecs.World) {
	dayOfYear := int(s.time.Tick % 365)
	if dayOfYear == 0 {
		if s.periodParams.RandomYears {
			s.periodData.CurrentYear = s.rng.IntN(len(s.periodData.Years))
		} else {
			s.periodData.CurrentYear = int(s.time.Tick/365) % len(s.periodData.Years)
		}
	}
	year := s.periodData.Years[s.periodData.CurrentYear]
	s.period.SecondsToday = int(year[dayOfYear] * 3600)
}

func (s *CalcForagingPeriod) Finalize(w *ecs.World) {}
