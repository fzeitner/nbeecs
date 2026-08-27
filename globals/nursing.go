package globals

import "github.com/mlange-42/ark/ecs"

// introduce all the necessary globals to calculate and track nursing dynamics
type NursingGlobals struct {
	SufficientNurses  bool // Boolean indicating whether there were sufficient nurse bees to consume larval pollen last timestep.
	ReductionPossible bool // Boolean indicating whether a reduction in the nursing force is possible
	AbortNursing      bool // can only be turned true if there is a severe lack of nurses and makes all brood starve next day
	KillDrones        bool // can only be turned on once the amount of available nurses gets reduced below the minimum threshold (200 atm, based on Kama and Shpigler 2025); kills all adult drones that are still dependent on being fed

	NurseAgeMax   int     // current maximum age of nurse bees
	NurseWorkLoad float64 // key variable regulating nurse bee processes. Calculated from the amount of pollen nurse bees need to eat for the colony divided by the amount of pollen that can normally be eaten by the currently available nurses.

	Total_honey           float64 // amount of total honey to be taken in by nurses on top of their own intake this timestep [mg/d]
	Total_pollen          float64 // amount of total pollen to be taken in by nurses on top of their own intake this timestep [mg/d]
	CurrentMaxPollenNurse float64 // maximum intake of pollen at the current point in time; this can might be reduced during PPP exposure due to HPG effects

	WLHoney  float64 // amount of direct honey worker larvae take in this timestep [mg/d]
	WLPollen float64 // amount of direct pollen worker larvae take in this timestep [mg/d]
	DLHoney  float64 // amount of direct honey drone larvae take in this timestep [mg/d]
	DLPollen float64 // amount of direct pollen drone larvae take in this timestep [mg/d]

	WorkerPriming float64 // amount of pollen needed for young workers to prime their HPG this timestep [mg/d]

	WinterBees []ecs.Entity // saves all the current winterbees
	Reverted   []ecs.Entity // saves all the current reverted foragers

	SquadstoReduce int // amount of reverted forager squadrons that will be returned to normal forager squadrons next timestep
}

// track nursing related consumption and population stats; the ints below are also used for regulations in nursing subsystems
type NursingStats struct {
	MaxPollenIntake  float64 // current maximum of pollen intake per nurse
	MeanPollenIntake float64 // current mean pollen intake per nurse
	MaxHoneyIntake   float64 // current maximum of pollen intake per nurse
	MeanHoneyIntake  float64 // current mean pollen intake per nurse

	NL_ratio float64 // current nurse:larva ratio; probably only to be used as a analytical metric

	NonNurseIHbees int     // current amount of non-nursing IHbees --> very young or middle aged bees, that neither forage nor nurse
	IHbeeNurses    int     // current amount of IHbee nurses
	TotalNurses    int     // current total amount of nurses; includes reverted foragers and winterbees
	NurseFraction  float64 // current fraction of nurses from total adult worker population (IHbees + foragers)

	RevertedForagers int // current amount of reverted foragers
	WinterBees       int // current amount of winterbees
}
