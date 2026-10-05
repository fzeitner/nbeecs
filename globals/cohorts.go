package globals

// Eggs manages age-structured populations of worker and drone eggs.
//
// The cohort approach divides the egg population into daily age groups,
// allowing for age-specific mortality and developmental tracking. Each index
// in the arrays represents eggs of that age (index 0 = newly laid eggs that day).
//
// Egg cohorts typically span 3 days before hatching into larvae, with
// mortality occurring at specific developmental stages based on colony conditions.
//
// Fields:
//   - Workers: Array of worker egg counts by age (index = days since laying)
//   - Drones: Array of drone egg counts by age (index = days since laying)
type Eggs struct {
	Workers []int // Worker eggs per day of age.
	Drones  []int // Drone eggs per day of age.
}

// Larvae manages age-structured populations of worker and drone larvae.
//
// Larval development typically spans 5 days for workers and 7 days for drones.
//
// Fields:
//   - Workers: Array of worker larva counts by age (index = days since hatching)
//   - Drones: Array of drone larva counts by age (index = days since hatching)
type Larvae struct {
	Workers []int // Worker larvae per day since hatching.
	Drones  []int // Drone larvae per day since hatching.
}

// Pupae manages age-structured populations of worker and drone pupae.
//
// Pupal cohorts track development through metamorphosis from larvae to adult bees.
// This period involves no feeding but significant physiological changes before
// emergence as adult bees.
// Pupal development typically spans 12 days for workers and 14-15 days for drones.
//
// Fields:
//   - Workers: Array of worker pupa counts by age (index = days since pupation)
//   - Drones: Array of drone pupa counts by age (index = days since pupation)
type Pupae struct {
	Workers []int // Worker pupae per day of since pupation.
	Drones  []int // Drone pupae per day of since pupation.
}

// InHive manages age-structured populations of in-hive adult bees.
//
// In-hive cohorts track drone and worker adults that have not yet become foragers.
//
// Fields:
//   - Workers: Array of in-hive worker counts by age (index = days since emergence)
//   - Drones: Array of in-hive drone counts by age (index = days since emergence)
type InHive struct {
	Workers []int // In-hive workers per day of age since emergence.
	Drones  []int // Drones per day of age since emergence.
}

// NewCohorts tracks newly emerged populations during the current time step.
//
// This temporary storage holds counts of bees that have just emerged from
// previous developmental stages during the current simulation day. It prevents
// double-counting in population statistics during the transition period and
// enables proper initialization of newly emerged bees.
//
// The counts are reset each day after initialization, ensuring proper
// accounting in population tracking systems.
//
// Fields:
//   - IHbees: Number of new in-hive adults (from pupae) this day
//   - Drones: Number of new drones (from pupae) this day
//   - Foragers: Number of new foragers created this day
type NewCohorts struct {
	IHbees   int // number of new IHbees this day as to not be counted by counting proc to more closely resemble netlogo code
	Drones   int // number of new Drones this day as to not be counted by counting proc to more closely resemble netlogo code
	Foragers int // number of new Foragers this day as to not be counted by counting proc to more closely resemble netlogo code
}
