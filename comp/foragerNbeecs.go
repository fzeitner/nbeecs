package comp

import "github.com/fzeitner/nbeecs/enum/activity"

type ActivityEtox struct {
	Current       activity.ForagerActivity // Current activity.
	PollenForager bool                     // Whether it is currently foraging for pollen.

	Winterbee bool // switch to have foragers act as winterbees --> they can forage and nurse at the same time.
	Reverted  bool // switch to have foragers counted as reverted foragers that can nurse again but do not forage. for now necessary for nursing
}
