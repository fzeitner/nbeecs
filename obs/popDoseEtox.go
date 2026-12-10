package obs

import (
	"github.com/fzeitner/nbeecs/globals"

	"github.com/mlange-42/ark/ecs"
)

// PopDoseEtox is a row observer for colony structure, mean oral doses and the
// amount of pesticide in the hive's food stores.
//
// It only uses resources present in both ecotoxicological model versions, so the
// same columns are written for beecs-ecotox (model.DefaultEtox) and nbeecs
// (model.DefaultNbeecsEtox). Used for the population/dose figures of the
// pesticide scenarios.
//
// In nbeecs, ETOX_Mean_Dose_IHbee_mug only covers non-nurse in-hive workers; the doses of nurses
// are tracked separately (MeanDoseNurses in [globals.PopulationStatsEtox]).
type PopDoseEtox struct {
	pop        *globals.PopulationStats
	popEtox    *globals.PopulationStatsEtox
	stores     *globals.Stores
	storesEtox *globals.StoragesEtox
	data       []float64
}

func (o *PopDoseEtox) Initialize(w *ecs.World) {
	o.pop = ecs.GetResource[globals.PopulationStats](w)
	o.popEtox = ecs.GetResource[globals.PopulationStatsEtox](w)
	o.stores = ecs.GetResource[globals.Stores](w)
	o.storesEtox = ecs.GetResource[globals.StoragesEtox](w)
	o.data = make([]float64, len(o.Header()))
}
func (o *PopDoseEtox) Update(w *ecs.World) {}
func (o *PopDoseEtox) Header() []string {
	return []string{"HoneyEnergyStore", "PollenStore_g", "TotalEggs", "TotalLarvae", "TotalPupae", "TotalIHbees", "TotalForagers", "TotalPop",
		"ETOX_Mean_Dose_Larvae_mug", "ETOX_Mean_Dose_IHbee_mug", "ETOX_Mean_Dose_Forager_mug", "PPPInHive_mug"}
}
func (o *PopDoseEtox) Values(w *ecs.World) []float64 {
	o.data[0] = o.stores.Honey
	o.data[1] = o.stores.Pollen

	o.data[2] = float64(o.pop.WorkerEggs)
	o.data[3] = float64(o.pop.WorkerLarvae)
	o.data[4] = float64(o.pop.WorkerPupae)
	o.data[5] = float64(o.pop.WorkersInHive)
	o.data[6] = float64(o.pop.WorkersForagers)
	o.data[7] = float64(o.pop.TotalPopulation)

	o.data[8] = o.popEtox.MeanDoseLarvae   // [µg]
	o.data[9] = o.popEtox.MeanDoseIHBees   // [µg]
	o.data[10] = o.popEtox.MeanDoseForager // [µg]

	o.data[11] = o.storesEtox.PPPTotal // PPP in honey and pollen stores [µg]

	return o.data
}
