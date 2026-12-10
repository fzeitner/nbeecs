package globals

// StoragesEtox manages compartmentalized pesticide storage and exposure tracking.
//
// This structure implements the BEEHAVE_ecotox honey storage model with
// temporal compartmentalization. Honey is divided into 6 age classes representing
// nectar at different stages of processing and storage, from fresh nectar to capped honey.
// This enables realistic modeling of pesticide concentration changes over time.
//
// Honey Storage Model:
//   - Index 0: Today's uncapped fresh nectar
//   - Index 1-4: Processing and uncapped honey (2-5 days old)
//   - Index 5: Capped honey (oldest, long-term storage)
//
// This resource also tracks exposure metrics for debugging and monitoring, including
// thermoregulation energy allocation and pre-concentration measurements.
type StoragesEtox struct {
	PPPInHivePollenConc float64 // Concentration of PPP currently in stored pollen [mug/g].
	EtoxEnergyThermo    float64 // Energy needed for Thermoregulation of hive/brood made global for Etox_consumption purposes.

	EtoxHoneyEnergy        [6]float64 // Energy in the honey cells [kJ]. Slice from todays uncapped honey cells [0] to capped honey cells [5].
	EtoxHoneyConcentration [6]float64 // Average concentration of pesticide in the honey cells [µg/kJ]. Slice from todays uncapped honey cells [0] to capped honey cells [5].

	Pollenconcbeforeeating float64 // added for bugfixing
	Nectarconcbeforeeating float64 // added for bugfixing

	PPPpollenTotal float64 // total amount of PPP in pollen stores this timestep
	PPPhoneyTotal  float64 // total amount of PPP in honey stores this timestep
	PPPTotal       float64 // total amount of PPP in all stores this timestep

	// HoneyShortfall is the honey energy [kJ] that was withdrawn from the beecs honey store
	// during the current timestep but could not be taken from the etox honey compartments,
	// because these were already empty (i.e. the colony ran out of honey). It is removed
	// from the etox compartments at the end of the timestep (ShiftHoney), so that both
	// honey stores stay in sync after a starvation period.
	HoneyShortfall float64
}

// PPPFate tracks pesticide mass flow through the colony food web.
//
// This structure implements pesticide mass balance tracking, monitoring
// how plant protection products move through the colony from external sources to internal
// distribution and elimination pathways. Used for creating mass balance calculations
// and validating model consistency.
//
// The fates tracked include:
//   - External sources: Foraging from contaminated patches
//   - Storage pathways: Accumulation in honey and pollen stores
//   - Consumption pathways: Oral intake by different colony members
//   - Loss pathways: Forager mortality during collection flights
//
// This tracking enables detailed analysis of pesticide exposure dynamics and validation
// of environmental fate assessments.
type PPPFate struct {
	TotalPPPforaged      float64 // Total amount of PPP foraged by all foragers; used to create a mass balance
	PPPhoneyStores       float64 // Total amount of PPP that ends up in honey stores after being foraged
	PPPpollenStores      float64 // Total amount of PPP that ends up in pollen stores after being foraged
	PPPforagersImmediate float64 // amount of PPP taken in by foragers immediately while foraging
	ForagerDiedInFlight  float64 // amount of PPP "lost" by foragers dying midflight of bringing back a PPPload

	PPPforagersinHive float64 // amount of PPP taken in by foragers via normal in-hive oral uptake
	PPPforagersTotal  float64 // total amount of PPP taken in by foragers via all oral routes
	PPPIHbees         float64 // amount of PPP taken in by IHbees
	PPPNurses         float64 // amount of PPP taken in by nurse bees
	PPPlarvae         float64 // amount of PPP taken in by larvae
	PPPdrones         float64 // amount of PPP taken in by drones
	PPPdlarvae        float64 // amount of PPP taken in by drone larvae
}
