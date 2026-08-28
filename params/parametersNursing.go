package params

// New estimates for consumption that became necessary to create nursebeecs; explained in detail in my master thesis.
type ConsumptionRework struct {
	HoneyAdultWorker  float64 // honey intake that each adult worker bee takes in (also the baseline for nurses) [mg/d]
	PollenAdultWorker float64 // pollen intake that each adult worker bee takes in (also the baseline for nurses) [mg/d]
	HoneyAdultDrone   float64 // daily intake needs for drones [mg/d]
	PollenAdultDrone  float64 // daily intake needs for drones [mg/d]

	MaxPollenNurse float64 // maximum of pollen that nurses can theoretically take in [mg/d]

	HoneyWorkerLarva  []float64 // reworked honey needs per larva per day; now differentiates between each larval stage [mg/d]
	PollenWorkerLarva []float64 // reworked pollen needs per larva per day; now differentiates between each larval stage [mg/d]
	HWLtotal          float64   // HoneyWorkerLarva_total --> total amount of honey necessary to rear one worker larva [mg/d]
	PWLtotal          float64   // PollenWorkerLarva_total --> total amount of pollen necessary to rear one worker larva [mg]
	PFPworker         float64   // PollenForPriming of HPG (hypopharyngeal glands) of workers, added on consumption over the first 4 days of adult life [mg/d]

	HoneyDroneLarva  []float64 // reworked honey needs per larva per day; now differentiates between each larval stage [%/d]
	PollenDroneLarva []float64 // reworked pollen needs per larva per day; now differentiates between each larval stage [%/d]
	HDLtotal         float64   // HoneyDroneLarva_total --> total amount of honey necessary to rear one drone larva [mg]
	PDLtotal         float64   // PollenDroneLarva_total --> total amount of pollen necessary to rear one drone larva [mg]
	PFPdrone         float64   // PollenForPriming sexual maturity in drones, added on baseline consumption over the first 9 days of adult life [mg]

	HoneyDirect  float64 // fraction of direct honey intake per larva from age 3 onwards [-]
	PollenDirect float64 // fraction of direct pollen intake per larvae from age 3 onwards [-]
}

// Switches and key parameters for Nbeecs that are not strictly consumption related. Controls the different options to simulate nurse bee behavior that were evaluated in my master thesis.
type NursingRework struct {
	NurseAgeCeiling        int       // baseline age until model assumes that workers will act as nurses
	BroodCannibalismChance []float64 // rates for brood to be cannibalized based on age (Schmickl & Crailsheim 2001,2002)
	MaxWLTH                float64   // maximum threshold of nurse workload above which ProteinFactorNurses is assumed to be affected and reduced.
	MinWLTH                float64   // minimum threshold of nurse workload below which ProteinFactorNurses is allowed to recover.

	NewNursingLogic bool // switch to turn on new nurse based brood care mechanism (i.e. killing of brood based on nursing capacity) and coupling of workload to PFN
	Winterbees      bool // switch to turn on winterbee mechanism at the start of the simulation.

	HPGEffectsPFN bool // switch to turn on reduced brood care capabilies from PPP induced reduced HPG activity
	HPGIntakeRed  bool // switch to turn on reduced maximum food intake capability as a PPP induced sublethal effect
}
