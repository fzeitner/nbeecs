package globals

// Stores manages colony food and protein resource levels.
//
// This structure tracks the current state of colony resources including honey and
// pollen stores, as well as dynamic thresholds for resource management. The stores
// represent the foundation of colony survival and population growth, influencing
// foraging behavior, brood care, and worker task allocation.
//
// Resource dynamics are driven by:
//   - Foraging collection from patch resources
//   - Colony consumption for maintenance and brood care
//   - Colony demographic structure and needs
//
// The thresholds (DecentHoney, IdealPollen) are dynamic and respond to colony
// conditions, influencing foraging motivation and resource prioritization.
type Stores struct {
	Honey  float64 // Stored honey [kJ].
	Pollen float64 // Stored pollen [g].

	DecentHoney float64 // Amount of honey currently considered decent [kJ].
	IdealPollen float64 // Amount of pollen currently considered ideal [g].

	ProteinFactorNurses float64 // Current protein store of nurse bees, as fraction of the maximum.
}
