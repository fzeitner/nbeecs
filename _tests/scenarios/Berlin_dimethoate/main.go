// Scenario Berlin_dimethoate
//
// One year, Berlin 2000 weather, dimethoate applied on day 217 (9 days of exposure):
// beecs-ecotox vs. nbeecs. Both use the same PPP settings (incl. ReworkedThermoETOX,
// HSUfix and Nursebeefix).
//
// Run from inside this folder with `go run .`; raw output is written to ./out/.
// Aggregate with `python _tests/py/agg_beecs.py Berlin_dimethoate` and plot with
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
	p.Termination.MaxTicks = 365

	pe := params.DefaultEtox()
	pe.PPPApplication = params.PPPApplication{
		Application:               true,
		ForagerImmediateMortality: false, // Determines whether it is taken into account that foragers can die from exposure during a foraging trip which would reduce the amount of compound brought back to the hive.
		DegradationHoney:          false, // Determines whether the compound in the honey (within the hive) does degrade or not. This does impact the in-hive toxicity of the compound,
		ContactSum:                false,
		ContactExposureOneDay:     true,
		ReworkedThermoETOX:        true,
		RealisticStoch:            false,
		HSUfix:                    true,
		Nursebeefix:               true,

		PPPname:                "dimethoate", // Identifier for the PPP used.
		PPPconcentrationNectar: 1320,
		PPPconcentrationPollen: 36200,
		PPPcontactExposure:     0.4, // contact exposure at patch

		AppDay:         217,   // Day of the year in which application starts [d].
		ExposurePeriod: 9,     // Duration of exposure happening (irrespective of DT50) [d].
		SpinupPhase:    0,     // Number of years before exposure starts (to stabilize colony; 0 = first year) [y].
		ExposurePhase:  3,     // Number of years in which exposure takes place [y].
		DT50:           1000., // Whole plant DT50 from residue studies [d].
		DT50honey:      60.,   // Honey DT50 [d]

		RUD: 21., // Residue per Unit Dose  [(ha*mg)/(kg*kg)]
	}

	pe.PPPToxicity = params.PPPToxicity{
		ForagerOralLD50:  0.127, // dimethoate
		ForagerOralSlope: 4.37,  // dimethoate
		HSuptake:         0.1,   //

		ForagerContactLD50:  0.169, // dimethoate
		ForagerContactSlope: 16.6,  // dimethoate

		LarvaeOralLD50:  0.24,  // dimethoate
		LarvaeOralSlope: 1.186, // dimethoate

		NursebeesNectar: 0.25, // Factor describing the filter effect of nurse bees for nectar [ ]
		NursebeesPollen: 1.,   // Factor describing the filter effect of nurse bees for pollen [ ]
	}
	pn := params.DefaultNbeecs()

	const nRuns = 100 // number of stochastic runs per model variant
	start := time.Now()

	// beecs-ecotox (BEEHAVE_ecotox-like model without nurse bees)
	for i := 0; i < nRuns; i++ {
		p.RandomSeed.Seed = i + 1 // fixed seed per run for reproducibility
		runBeecs(app, i, &p, &pe, "beecs")
	}
	fmt.Println("beecs:", time.Since(start))

	// nbeecs (nurse-bee-centred model)
	pn.NursingRework.NewNursingLogic = true
	for i := 0; i < nRuns; i++ {
		p.RandomSeed.Seed = i + 1 // fixed seed per run for reproducibility
		runNbeecs(app, i, &p, &pe, &pn, "nbeecs")
	}
	fmt.Println("nbeecs:", time.Since(start))
}

// runBeecs runs the beecs-ecotox model (no nurse bees) and writes one CSV file per run.
func runBeecs(app *app.App, idx int, params params.Params, paramsEtox params.ParamsEtox, name string) {
	app = model.DefaultEtox(params, paramsEtox, app)

	app.AddSystem(&reporter.CSV{
		Observer: &obs.PopDoseEtox{},
		File:     fmt.Sprintf("out/%s-%04d.csv", name, idx),
		Sep:      ";",
	})

	app.Run()
}

// runNbeecs runs the nbeecs model with ecotoxicological submodels and writes one CSV file per run.
func runNbeecs(app *app.App, idx int, params params.Params, paramsEtox params.ParamsEtox, paramsNbeecs params.ParamsNbeecs, name string) {
	app = model.DefaultNbeecsEtox(params, paramsEtox, paramsNbeecs, app)

	app.AddSystem(&reporter.CSV{
		Observer: &obs.PopDoseEtox{},
		File:     fmt.Sprintf("out/%s-%04d.csv", name, idx),
		Sep:      ";",
	})

	app.Run()
}
