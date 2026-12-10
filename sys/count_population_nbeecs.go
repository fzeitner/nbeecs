package sys

import (
	"github.com/fzeitner/nbeecs/comp"
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark/ecs"
)

// CountPopulationNbeecs counts the population per developmental stage and the nurse workforce.
// Results are written to [globals.PopulationStats], [globals.NursingStats] and the WinterBees
// and Reverted lists of [globals.NursingGlobals].
type CountPopulationNbeecs struct {
	params *params.Foragers

	eggs     *globals.Eggs
	larvae   *globals.Larvae
	pupae    *globals.Pupae
	inHive   *globals.InHive
	stats    *globals.PopulationStats
	nStats   *globals.NursingStats
	nGlobals *globals.NursingGlobals

	foragersFilter *ecs.Filter1[comp.Activity]
}

func (s *CountPopulationNbeecs) Initialize(w *ecs.World) {
	s.params = ecs.GetResource[params.Foragers](w)

	s.eggs = ecs.GetResource[globals.Eggs](w)
	s.larvae = ecs.GetResource[globals.Larvae](w)
	s.pupae = ecs.GetResource[globals.Pupae](w)
	s.inHive = ecs.GetResource[globals.InHive](w)
	s.stats = ecs.GetResource[globals.PopulationStats](w)
	s.nStats = ecs.GetResource[globals.NursingStats](w)
	s.nGlobals = ecs.GetResource[globals.NursingGlobals](w)

	s.foragersFilter = s.foragersFilter.New(w)

	s.count(w)
}

func (s *CountPopulationNbeecs) Update(w *ecs.World) {
	s.count(w)
}

func (s *CountPopulationNbeecs) Finalize(w *ecs.World) {}

// count performs the actual population counting, summarizing the colony
// population by developmental stage and calculating totals:
//
//   - Eggs, larvae, pupae are counted from cohort arrays
//   - In-hive bees are counted from cohort arrays
//   - Foragers are counted via entity query (multiplied by squadron size)
//   - Totals are calculated for brood, adults, and entire population
//   - Foragers that reverted to the nursing task are counted as in-hive bees
//   - In-hive bees and foragers still make up 100% of the adult worker population together
//   - Total nurses gives the amount of acting nurse bees and does not differentiate
//     whether these bees originally stem from in-hive or forager castes
//
// These counts are used throughout the simulation for behavioral decisions,
// resource allocation, and statistical analysis.
func (s *CountPopulationNbeecs) count(w *ecs.World) {
	s.stats.Reset()

	s.stats.WorkerEggs = countCohort(s.eggs.Workers)
	s.stats.WorkerLarvae = countCohort(s.larvae.Workers)
	s.stats.WorkerPupae = countCohort(s.pupae.Workers)
	s.stats.WorkersInHive = countCohort(s.inHive.Workers)

	s.stats.DroneEggs = countCohort(s.eggs.Drones)
	s.stats.DroneLarvae = countCohort(s.larvae.Drones)
	s.stats.DronePupae = countCohort(s.pupae.Drones)
	s.stats.DronesInHive = countCohort(s.inHive.Drones)

	s.stats.WorkersForagers = s.countForagers()
	s.stats.WorkersInHive += s.nStats.RevertedForagers

	s.countIHNurses()
	s.nStats.TotalNurses = s.nStats.IHbeeNurses + s.nStats.RevertedForagers + s.nStats.WinterBees
	s.nStats.NurseFraction = (float64(s.nStats.TotalNurses) / float64(s.stats.WorkersForagers+s.stats.WorkersInHive))

	s.stats.TotalBrood =
		s.stats.WorkerEggs + s.stats.WorkerLarvae + s.stats.WorkerPupae +
			s.stats.DroneEggs + s.stats.DroneLarvae + s.stats.DronePupae
	s.stats.TotalAdults = s.stats.WorkersInHive + s.stats.WorkersForagers + s.stats.DronesInHive
	s.stats.TotalPopulation = s.stats.TotalBrood + s.stats.TotalAdults
}

// countIHNurses calculates the number of in-hive bees acting as nurse bees
// and the number that theoretically works the other in-hive tasks and saves
// these numbers in globals.
func (s *CountPopulationNbeecs) countIHNurses() {
	s.nStats.NonNurseIHbees = 0
	s.nStats.IHbeeNurses = 0
	for i := 0; i < len(s.inHive.Workers); i++ {
		if i >= 4 && i <= s.nGlobals.NurseAgeMax {
			s.nStats.IHbeeNurses += s.inHive.Workers[i]
		} else {
			s.nStats.NonNurseIHbees += s.inHive.Workers[i]
		}
	}
}

// countForagers counts the total number of foragers and registers whether
// these foragers are winter bees or reverted to the nursing task.
// Reverted foragers are subtracted and counted as in-hive bees.
func (s *CountPopulationNbeecs) countForagers() int {
	query := s.foragersFilter.Query()
	sum := query.Count() * s.params.SquadronSize

	s.nGlobals.WinterBees = s.nGlobals.WinterBees[:0]
	s.nGlobals.Reverted = s.nGlobals.Reverted[:0]
	s.nStats.WinterBees = 0
	s.nStats.RevertedForagers = 0

	for query.Next() {
		act := query.Get()
		if act.Winterbee {
			s.nStats.WinterBees += s.params.SquadronSize
			s.nGlobals.WinterBees = append(s.nGlobals.WinterBees, query.Entity())
		} else if act.Reverted {
			s.nStats.RevertedForagers += s.params.SquadronSize
			s.nGlobals.Reverted = append(s.nGlobals.Reverted, query.Entity())
		}
	}
	sum -= s.nStats.RevertedForagers
	return sum
}
