package comp

// EtoxLoad tracks pesticide content carried by forager squadrons.
//
// Records the amount of plant protection product (PPP) currently being carried
// by the forager squadron after collecting contaminated pollen or nectar from
// treated patches. This load contributes to the colony's internal pesticide burden.
type EtoxLoad struct {
	PPPLoad float64 // Current amount of PPP in the load [µg]
}

// PPPExpo tracks pesticide exposure and mortality risk for forager squadrons.
//
// Manages cumulative pesticide exposure through oral (consumption) and contact
// (body surface) pathways. Includes individual susceptibility parameters for
// dose-response mortality calculations.
//
// The component supports the BEEHAVE_ecotox dose-response framework with:
//   - Separate tracking of oral and contact exposure pathways
//   - Individual-level susceptibility through random survival coefficients
type PPPExpo struct {
	OralDose    float64 // Current daily oral dose of this squadron to PPP used in dose-respnse of BEEHAVE_ecotox [µg]
	ContactDose float64 // Current daily contact dose of this squadron to PPP used in dose-respnse of BEEHAVE_ecotox [µg]

	RdmSurvivalContact float64 // Survival chance or "resilience" of the squadron to PPP contact exposure
	RdmSurvivalOral    float64 // Survival chance or "resilience" of the squadron to PPP oral exposure
}
