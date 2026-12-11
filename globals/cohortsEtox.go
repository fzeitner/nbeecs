package globals

// LarvaeEtox tracks pesticide exposure for worker and drone larvae cohorts.
//
// The exposure routes include:
//   - Direct consumption of contaminated pollen by older larvae
//   - Nurse-mediated exposure through brood jelly for younger larvae
//   - Accounted nurse bee filtering effects (bypass factor)
type LarvaeEtox struct {
	WorkerCohortDose []float64 // Mean PPP oral dose per cohort [µg].
	DroneCohortDose  []float64 // Mean PPP oral dose per cohort [µg].
}

// InHiveEtox tracks pesticide exposure for in-hive worker and drone cohorts.
//
// This structure stores the mean oral pesticide dose accumulated by each
// in-hive adult cohort. Exposure primarily comes from consumption of contaminated
// honey and pollen within the colony, representing internal pesticide exposure.
//
// Exposure sources include:
//   - Honey consumption from contaminated honey stores
//   - Pollen consumption from contaminated pollen stores
//   - Thermoregulation-related honey consumption
type InHiveEtox struct {
	WorkerCohortDose []float64 // Mean PPP oral dose per cohort [µg].
	DroneCohortDose  []float64 // Mean PPP oral dose per cohort [µg].
}
