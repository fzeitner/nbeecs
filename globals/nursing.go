package globals

import "github.com/mlange-42/ark/ecs"

// NursingGlobals manages dynamic variables for nursing subsystem control and regulation.
//
// This structure tracks the state and operational parameters of the nursing workforce,
// enabling adaptive responses to colony conditions. Nursing activities are
// dynamically regulated based on resource availability, workforce capacity, and
// colony needs through these control variables.
//
// Key Concepts:
//   - Nurse Workload: Ratio of required pollen processing to nursing capacity
//   - Workforce Flexibility: Dynamic integration of winter bees and reverted foragers
//   - Consumption Allocation: Direct vs. nurse-mediated feeding distribution
//
// Control Mechanisms:
//   - AbortNursing: Triggers the death of all eggs and larvae when no nurses are left
//   - ReductionPossible: Allows the maximum nurse age to be reduced when nursing capacity exceeds demand
//   - KillDrones: Kills drones when nursing capacity drops critically; based on eviction of drones from hive during scarcity of resources
type NursingGlobals struct {
	SufficientNurses  bool // Boolean indicating whether there were sufficient nurse bees to consume larval pollen last timestep.
	ReductionPossible bool // Boolean indicating whether a reduction in the nursing force is possible
	AbortNursing      bool // set if no nurses are left at the consumption step; makes all eggs and larvae die next day (pupae are not affected)
	KillDrones        bool // can only be turned on once the amount of available nurses gets reduced below the minimum threshold (200 atm, based on Kama and Shpigler 2025); kills all adult drones that are still dependent on being fed

	NurseAgeMax        int     // current maximum age of nurse bees
	TotalNursesLastDay int     // total nurses at the previous day's consumption step (set by NurseConsumption/NurseConsumptionEtox, used by NurseRecruitment)
	NurseWorkLoad      float64 // key variable regulating nurse bee processes. Calculated from the amount of pollen nurse bees need to eat for the colony divided by the amount of pollen that can normally be eaten by the currently available nurses.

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

// NursingStats tracks nursing workforce composition and consumption metrics.
//
// This structure provides statistical monitoring of the nursing subsystem, tracking
// both consumption patterns and population structure for analysis and regulation.
// The statistics enable quantitative assessment of nursing efficiency, workforce
// utilization, and colony nutritional status.
//
// Statistical Categories:
//   - Consumption Metrics: Intake ranges for honey and pollen per nurse
//   - Population Structure: Distribution of nursing and non-nursing adult workers
//   - Workforce Composition: Mixed nursing from regular nurses, winter bees, and reverted foragers
//
// These statistics are used for:
//   - Adaptive parameter adjustment (e.g., nurse age ranges)
//   - Performance monitoring and model validation
//   - Visualization
//   - Subsystem coordination and regulation
type NursingStats struct {
	MaxPollenIntake  float64 // current maximum of pollen intake per nurse [mg/day]
	MeanPollenIntake float64 // current mean pollen intake per nurse [mg/day]
	MaxHoneyIntake   float64 // current maximum of honey intake per nurse [mg/day]
	MeanHoneyIntake  float64 // current mean honey intake per nurse [mg/day]

	//NL_ratio float64 // current nurse:larva ratio; only to be used as an observer metric

	NonNurseIHbees int     // current amount of non-nursing IHbees --> very young or middle aged bees, that neither forage nor nurse
	IHbeeNurses    int     // current amount of IHbee nurses
	TotalNurses    int     // current total amount of nurses; includes reverted foragers and winterbees
	NurseFraction  float64 // current fraction of nurses from total adult worker population (IHbees + foragers)

	RevertedForagers int // current amount of reverted foragers
	WinterBees       int // current amount of winterbees
}
