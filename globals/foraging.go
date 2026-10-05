package globals

// ForagingPeriodData manages multi-year daily foraging period schedules.
//
// This structure contains the complete foraging period calendar for multiple years,
// specifying the number of hours available for foraging each day. Foraging periods
// vary seasonally based on daylight hours, weather conditions, and other environmental
// factors that affect flight activity.
type ForagingPeriodData struct {
	// Foraging period per day [h].
	// First index: year, second index: day of year.
	Years [][]float64
	// The currently selected year.
	CurrentYear int
}

// ForagingPeriod tracks the current day's foraging time window.
//
// This resource is updated daily to reflect the available foraging time,
// which is used by foraging systems to determine how many foraging trips
// can be completed and when the day's foraging activities should end.
type ForagingPeriod struct {
	SecondsToday int // Today's foraging period [s].
}
