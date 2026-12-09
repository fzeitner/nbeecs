package obs

import (
	"github.com/fzeitner/nbeecs/globals"

	"github.com/mlange-42/ark/ecs"
)

// NbeecsNurseRatios is the nbeecs counterpart of [NurseRatios]: a row observer for
// nurse bee ratios and stats, especially also simple metrics from the BeePop and
// HoPoMo models, plus the nurse bee workload, protein factor and mean nurse intake.
//
// To be used with the nbeecs model (model.DefaultNbeecs or model.DefaultNbeecsEtox).
type NbeecsNurseRatios struct {
	pop      *globals.PopulationStats
	stores   *globals.Stores
	foraging *globals.ForagingPeriod
	nstats   *globals.NursingStats
	nglobals *globals.NursingGlobals
	data     []float64
}

func (o *NbeecsNurseRatios) Initialize(w *ecs.World) {
	o.pop = ecs.GetResource[globals.PopulationStats](w)
	o.stores = ecs.GetResource[globals.Stores](w)
	o.foraging = ecs.GetResource[globals.ForagingPeriod](w)
	o.nstats = ecs.GetResource[globals.NursingStats](w)
	o.nglobals = ecs.GetResource[globals.NursingGlobals](w)
	o.data = make([]float64, len(o.Header()))
}
func (o *NbeecsNurseRatios) Update(w *ecs.World) {}
func (o *NbeecsNurseRatios) Header() []string {
	return []string{"DailyForagingPeriod", "HoneyEnergyStore", "PollenStore_g", "TotalEggs", "TotalLarvae", "TotalPupae", "TotalIHbees", "TotalForagers", "TotalPop", "AllLarvae", "WorkerAdults", "BeePopNurseNeed", "HoPoMoMaxNurses", "TotalNurses",
		"NurseWorkLoad", "ProteinFactorNurses", "NurseMeanPollenIntake", "NurseMeanHoneyIntake"}
}
func (o *NbeecsNurseRatios) Values(w *ecs.World) []float64 {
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

	o.data[13] = float64(o.nstats.TotalNurses)

	o.data[14] = o.nglobals.NurseWorkLoad
	o.data[15] = o.stores.ProteinFactorNurses
	o.data[16] = o.nstats.MeanPollenIntake
	o.data[17] = o.nstats.MeanHoneyIntake

	return o.data
}
