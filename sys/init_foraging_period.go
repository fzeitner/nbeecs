package sys

import (
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/fzeitner/nbeecs/data"
	"github.com/fzeitner/nbeecs/globals"
	"github.com/fzeitner/nbeecs/params"
	"github.com/fzeitner/nbeecs/util"

	"github.com/mlange-42/ark/ecs"
)

// InitForagingPeriod loads and initializes daily foraging period data for the simulation.
//
// This system provides the foraging period information that determines when bees can
// forage on a day-to-day basis. Foraging periods help regulate colony resource collection
// based on seasonal conditions, weather patterns, or experimental constraints.
//
// Data Sources:
//   - Built-in data: Embedded foraging period data from the [data.ForagingPeriod] package
//   - Direct parameters: Arrays provided directly in configuration
//   - External files: Text files loaded from the working directory
//
// Data Format:
//   - Each year requires exactly 365 daily values
//   - Multiple years can be defined in a single file or parameter array
//   - Values represent daily foraging constraints or conditions
//
// Validation:
//   - All data sources must provide values in multiples of 365
//   - Invalid file formats or array lengths trigger errors
//   - Ensures consistent daily foraging period data for each simulation year
type InitForagingPeriod struct {
	periodData globals.ForagingPeriodData
}

func (s *InitForagingPeriod) Initialize(w *ecs.World) {
	s.periodData = globals.ForagingPeriodData{}
	ecs.AddResource(w, &s.periodData)

	periodParams := ecs.GetResource[params.ForagingPeriod](w)
	var fileSys fs.FS = data.ForagingPeriod
	if !periodParams.Builtin {
		wd := ecs.GetResource[params.WorkingDirectory](w).Path
		fileSys = os.DirFS(wd)
	}

	// fill from data provided directly
	for _, arr := range periodParams.Years {
		if len(arr)%365 != 0 {
			log.Fatal(fmt.Errorf("foraging period entries requires multiple of 365 values, parameters have %d", len(arr)))
		}
		years := len(arr) / 365
		for year := 0; year < years; year++ {
			s.periodData.Years = append(s.periodData.Years, arr[year*365:(year+1)*365])
		}
	}

	// fill from files
	for _, f := range periodParams.Files {
		arr, err := util.FloatArrayFromFile(fileSys, f)
		if err != nil {
			log.Fatal(fmt.Errorf("error reading foraging period file '%s': %s", f, err.Error()))
		}
		if len(arr)%365 != 0 {
			log.Fatal(fmt.Errorf("foraging period file requires multiple of 365 values, '%s' has %d", f, len(arr)))
		}
		years := len(arr) / 365
		for year := 0; year < years; year++ {
			s.periodData.Years = append(s.periodData.Years, arr[year*365:(year+1)*365])
		}
	}
}

func (s *InitForagingPeriod) Update(w *ecs.World) {}

func (s *InitForagingPeriod) Finalize(w *ecs.World) {}
