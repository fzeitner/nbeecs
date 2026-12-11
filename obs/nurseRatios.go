package obs

import (
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark/ecs"
)

// NurseRatios is a row observer for nurse bee ratios and stats,
// especially also simple metrics from the BeePop and HoPoMo models.
//
// Primarily meant for comparison of nurse bee numbers. To be used with the
// beecs model (model.Default); see [NbeecsNurseRatios] for the nbeecs counterpart.
//
// beecs has no explicit nurse bees, so NurseMeanPollenIntake and NurseMeanHoneyIntake
// report the static per-worker consumption rates of beecs (PollenNeeds.Worker and
// HoneyNeeds.WorkerResting [mg/d]), which apply to every adult worker. There is no
// NurseWorkLoad column, as beecs has no nurse workload.
type NurseRatios struct {
	pop         *globals.PopulationStats
	stores      *globals.Stores
	foraging    *globals.ForagingPeriod
	honeyNeeds  *params.HoneyNeeds
	pollenNeeds *params.PollenNeeds
	data        []float64
}

func (o *NurseRatios) Initialize(w *ecs.World) {
	o.pop = ecs.GetResource[globals.PopulationStats](w)
	o.stores = ecs.GetResource[globals.Stores](w)
	o.foraging = ecs.GetResource[globals.ForagingPeriod](w)
	o.honeyNeeds = ecs.GetResource[params.HoneyNeeds](w)
	o.pollenNeeds = ecs.GetResource[params.PollenNeeds](w)
	o.data = make([]float64, len(o.Header()))
}
func (o *NurseRatios) Update(w *ecs.World) {}
func (o *NurseRatios) Header() []string {
	return []string{"DailyForagingPeriod", "HoneyEnergyStore", "PollenStore_g", "TotalEggs", "TotalLarvae", "TotalPupae", "TotalIHbees", "TotalForagers", "TotalPop", "AllLarvae", "WorkerAdults", "BeePopNurseNeed", "HoPoMoMaxNurses",
		"ProteinFactorNurses", "NurseMeanPollenIntake", "NurseMeanHoneyIntake"}
}
func (o *NurseRatios) Values(w *ecs.World) []float64 {
	o.data[0] = float64(o.foraging.SecondsToday)
	o.data[1] = o.stores.Honey
	o.data[2] = o.stores.Pollen

	o.data[3] = float64(o.pop.WorkerEggs)
	o.data[4] = float64(o.pop.WorkerLarvae)
	o.data[5] = float64(o.pop.WorkerPupae)
	o.data[6] = float64(o.pop.WorkersInHive)
	o.data[7] = float64(o.pop.WorkersForagers)
	o.data[8] = float64(o.pop.TotalPopulation)

	o.data[9] = float64(o.pop.WorkerLarvae + o.pop.DroneLarvae)
	o.data[10] = float64(o.pop.WorkersForagers + o.pop.WorkersInHive)
	o.data[11] = float64(o.pop.WorkerLarvae+o.pop.DroneLarvae) / 2
	o.data[12] = float64(o.pop.WorkersForagers+o.pop.WorkersInHive) / 2

	o.data[13] = o.stores.ProteinFactorNurses
	o.data[14] = o.pollenNeeds.Worker
	o.data[15] = o.honeyNeeds.WorkerResting

	return o.data
}
