package comp

// PatchPropertiesEtox tracks pesticide contamination levels on flower patches.
//
// This component records the concentration of plant protection products (PPP) in both
// nectar and pollen resources, as well as contact exposure risks. PatchPropertiesEtox stores
// maximum/reference values and does not necessarily reflect the actual concentrations that foragers
// encounter during their visits, which should account for any temporal degradation or depletion.
//
// The three-dimensional exposure pathway includes:
//   - Oral exposure via contaminated nectar consumption
//   - Oral exposure via contaminated pollen collection and consumption
//   - Contact exposure during flower visitation and resource collection
type PatchPropertiesEtox struct {
	PPPconcentrationNectar float64 // PPP concentration in nectar [mug/kJ]
	PPPconcentrationPollen float64 // PPP concentration in pollen [mug/g]
	PPPcontactDose         float64 // PPP concentration for contact exposure on patch [mug/bee]
}

// ResourceEtox tracks dynamic pesticide concentrations for flower patch resources.
//
// This component maintains the current pesticide contamination levels for active
// resource patches. These concentrations are (typically) set during pesticide
// application events and may decline over time due to degradation processes.
//
// The three exposure pathways mirror those in PatchPropertiesEtox:
//   - Nectar pesticide content (oral pathway)
//   - Pollen pesticide content (oral pathway)
//   - Surface pesticide residues (contact pathway)
type ResourceEtox struct {
	PPPconcentrationNectar float64 // PPP concentration in nectar [mug/kJ]
	PPPconcentrationPollen float64 // PPP concentration in pollen [mug/g]
	PPPcontactDose         float64 // PPP concentration for contact exposure on patch [mug/bee]
}
