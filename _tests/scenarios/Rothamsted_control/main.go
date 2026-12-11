// Scenario Rothamsted_control
//
// One year without pesticide exposure, Rothamsted 2009 weather:
// beecs vs. nbeecs.
//
// Run from inside this folder with `go run .`; raw output is written to ./out/.
// Aggregate with `python _tests/py/agg_beecs.py Rothamsted_control` and plot with
// `python _tests/py/manuscript_plots.py` (see the README in the repository root).
package main

import (
	"fmt"
	"time"

	"github.com/fzeitner/nbeecs/model"
	"github.com/fzeitner/nbeecs/obs"
	"github.com/fzeitner/nbeecs/params"

	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark-tools/reporter"
)

func main() {
	app := app.New()

	p := params.Default()
	pn := params.DefaultNbeecs()
	p.Termination.MaxTicks = 365

	p.ForagingPeriod = params.ForagingPeriod{
		Files:       []string{"foraging-period/rothamsted2009.txt"},
		Builtin:     true,
		RandomYears: false,
	}

	const nRuns = 100 // number of stochastic runs per model variant
	start := time.Now()

	// beecs (BEEHAVE-like colony model without nurse bees)
	for i := 0; i < nRuns; i++ {
		p.RandomSeed.Seed = i + 1 // fixed seed per run for reproducibility
		runBeecs(app, i, &p, "beecs")
	}
	fmt.Println("beecs:", time.Since(start))

	// nbeecs (nurse-bee-centred model)
	for i := 0; i < nRuns; i++ {
		p.RandomSeed.Seed = i + 1 // fixed seed per run for reproducibility
		runNbeecs(app, i, &p, &pn, "nbeecs")
	}
	fmt.Println("nbeecs:", time.Since(start))
}

// runBeecs runs the beecs model (no nurse bees) and writes one CSV file per run.
func runBeecs(app *app.App, idx int, params params.Params, name string) {
	app = model.Default(params, app)

	app.AddSystem(&reporter.CSV{
		Observer: &obs.NurseRatios{},
		File:     fmt.Sprintf("out/%s-%04d.csv", name, idx),
		Sep:      ";",
	})

	app.Run()
}

// runNbeecs runs the nbeecs model and writes one CSV file per run.
func runNbeecs(app *app.App, idx int, params params.Params, paramsNbeecs params.ParamsNbeecs, name string) {
	app = model.DefaultNbeecs(params, paramsNbeecs, app)

	app.AddSystem(&reporter.CSV{
		Observer: &obs.NbeecsNurseRatios{},
		File:     fmt.Sprintf("out/%s-%04d.csv", name, idx),
		Sep:      ";",
	})

	app.Run()
}
