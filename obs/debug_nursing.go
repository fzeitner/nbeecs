package obs

import (
	"github.com/fzeitner/nbeecs/globals"

	"github.com/mlange-42/ark/ecs"
)

// DebugNursing is a row observer for several colony structure variables.
//
// Primarily used for debugging Nursebeecs.
type DebugNursing struct {
	pop      *globals.PopulationStats
	stores   *globals.Stores
	foraging *globals.ForagingPeriod
	cons     *globals.ConsumptionStats
	nglobals *globals.NursingGlobals
	nstats   *globals.NursingStats
	aff      *globals.AgeFirstForaging

	data []float64
}

func (o *DebugNursing) Initialize(w *ecs.World) {
	o.pop = ecs.GetResource[globals.PopulationStats](w)
	o.stores = ecs.GetResource[globals.Stores](w)
	o.foraging = ecs.GetResource[globals.ForagingPeriod](w)
	o.cons = ecs.GetResource[globals.ConsumptionStats](w)
	o.nglobals = ecs.GetResource[globals.NursingGlobals](w)
	o.nstats = ecs.GetResource[globals.NursingStats](w)
	o.aff = ecs.GetResource[globals.AgeFirstForaging](w)

	o.data = make([]float64, len(o.Header()))
}
func (o *DebugNursing) Update(w *ecs.World) {}
func (o *DebugNursing) Header() []string {
	return []string{"Pollendaily", "HoneyDaily", "HoneyEnergyStore", "PollenStore_g", "TotalEggs", "TotalLarvae", "TotalPupae", "TotalIHbees", "TotalForagers", "NurseAgeMax", "Aff", "NurseWorkLoad", "ProteinFactorNurses", "TotalNurses", "NurseLarvaRatio", "FractionNurses", "NonNurseIHbees", "NurseMaxHoneyIntake", "NurseMaxPollenIntake", "Winterbees", "TotalPop", "IHbeeNurses", "NonWinterbees", "WorkerLarvaRatio"}
}
func (o *DebugNursing) Values(w *ecs.World) []float64 {
	o.data[0] = float64(o.cons.PollenDaily)
	o.data[1] = float64(o.cons.HoneyDaily)
	o.data[2] = o.stores.Honey
	o.data[3] = o.stores.Pollen

	o.data[4] = float64(o.pop.WorkerEggs)
	o.data[5] = float64(o.pop.WorkerLarvae)
	o.data[6] = float64(o.pop.WorkerPupae)
	o.data[7] = float64(o.pop.WorkersInHive)
	o.data[8] = float64(o.pop.WorkersForagers)

	o.data[9] = float64(o.nglobals.NurseAgeMax)
	o.data[10] = float64(o.aff.Aff)
	o.data[11] = float64(o.nglobals.NurseWorkLoad)
	o.data[12] = float64(o.stores.ProteinFactorNurses)

	o.data[13] = float64(o.nstats.TotalNurses)
	o.data[14] = o.nstats.NL_ratio
	o.data[15] = o.nstats.NurseFraction
	o.data[16] = float64(o.nstats.NonNurseIHbees)

	o.data[17] = o.nstats.MaxHoneyIntake
	o.data[18] = o.nstats.MaxPollenIntake

	o.data[19] = float64(o.nstats.WinterBees)
	o.data[20] = float64(o.pop.WorkerEggs + o.pop.WorkerLarvae + o.pop.WorkerPupae + o.pop.WorkersInHive + o.pop.WorkersForagers + o.pop.DroneEggs + o.pop.DroneLarvae + o.pop.DronePupae + o.pop.DronesInHive)

	o.data[21] = float64(o.nstats.IHbeeNurses)
	o.data[22] = float64(o.pop.WorkersForagers - o.nstats.WinterBees)

	larvae := float64(o.pop.WorkerLarvae)
	workerAdults := float64(o.pop.WorkersForagers + o.pop.WorkersInHive)
	if larvae == 0 {
		larvae = 1.
		workerAdults = 0.
	}
	workerLarvaRatio := workerAdults / larvae
	if workerLarvaRatio > 5. {
		workerLarvaRatio = 5.
	}
	o.data[23] = workerLarvaRatio

	return o.data
}
