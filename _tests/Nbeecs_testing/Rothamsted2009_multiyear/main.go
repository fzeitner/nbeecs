package main

import (
	"fmt"
	"github.com/fzeitner/nbeecs/model"
	"github.com/fzeitner/nbeecs/obs"
	"github.com/fzeitner/nbeecs/params"
	"time"

	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark-tools/reporter"
)

func main() {
	app := app.New()

	p := params.Default()
	pe := params.DefaultEtox()
	pn := params.DefaultNbeecs()
	p.Termination.MaxTicks = 365 * 10

	p.Termination.WinterCritExtinction = true // let the hive die if below critical pop threshold
	p.Termination.CritColonySizeWinter = 4000

	pe.PPPApplication = params.PPPApplication{
		Application:               true,
		ForagerImmediateMortality: false, // Determines whether it is taken into account that foragers can die from exposure during a foraging trip which would reduce the amount of compound brought back to the hive.
		DegradationHoney:          false, // Determines whether the compound in the honey (within the hive) does degrade or not. This does impact the in-hive toxicity of the compound,
		ContactSum:                false,
		ContactExposureOneDay:     true,
		RealisticStoch:            false,
		ReworkedThermoETOX:        true,
		HSUfix:                    true,
		Nursebeefix:               true,

		PPPname:                "generic", // Identifier for the PPP used.
		PPPconcentrationNectar: 3,         //
		PPPconcentrationPollen: 0,         //
		PPPcontactExposure:     0,         // kg/ha;

		AppDay:         182,   // Day of the year in which application starts [d]. --> just assumed 01. of july as an example
		ExposurePeriod: 30,    // Duration of exposure happening (irrespective of DT50) [d].
		SpinupPhase:    2,     // Number of years before exposure starts (to stabilize colony; 0 = first year) [y].
		ExposurePhase:  8,     // Number of years in which exposure takes place [y].
		DT50:           1000., // Whole plant DT50 from residue studies [d].
		DT50honey:      60.,   // Honey DT50 [d]

		RUD: 21., // Residue per Unit Dose  [(ha*mg)/(kg*kg)]
	}

	pe.PPPToxicity = params.PPPToxicity{ // clothianidin oral slope was estimated based on LD10 and LD50 from Sgolastra et al. 2017
		// however, these parameters do not matter here at all, since the exposure is too low to cause any lethal effects
		ForagerOralLD50:  0.00168, // inspired by clothianidin
		ForagerOralSlope: 3.28,    // inspired by clothianidin
		HSuptake:         0.1,     //

		// ContactLD50 is backed by PPDB; Slope is not estimated yet and larval data is missing completely atm
		ForagerContactLD50:  0.044, // inspired by clothianidin
		ForagerContactSlope: 1,     // inspired by clothianidin

		// larval toxdata is missing as well
		LarvaeOralLD50:  1000, //
		LarvaeOralSlope: 1,    //

		NursebeesNectar: 0.05, // Factor describing the filter effect of nurse bees for nectar [ ], 1 = no filtering effect, 0 = everything gets filtered
		NursebeesPollen: 0.05, // Factor describing the filter effect of nurse bees for pollen [ ], 1 = no filtering effect, 0 = everything gets filtered

		HPGthreshold: 0.000727 / 12.78, // authors used 1 mug/L Clothianidin in 400 ml of Apiinvert; Apiinvert has a concentration of 72.7% (https://www.beefeed.com/en/apiinvert/) --> 1 l of Apiinvert should be equivalent to 1/0.727 = 1.376 kg
		// therefore 1 mug/L (w/v) should be equivalent to 0.727 mug/kg (w/w) in apiinvert; 0.727 mug/kg = 0.727 ng/g = 0.000727 mug/g; BEEHAVE needs values in weight per kJ, therefore we need to consider honey energy content of 12.78 kJ/g
		PFNexposed:   0.7, // experimental value to explore effects; equivalent to a fixed reduction of 30% in PFN -> at least 30% of larvae die on each day of exposure due to theoretical brood care deficiencies
		MaxPollenRed: 0.6, // experimental value to explore effects; equivalent to a fixed reduction of 40% in capacity for nurse bees to feed on pollen as a proxy for the hive -> leads to increases in workload and thus affects brood care
	}

	p.ForagingPeriod = params.ForagingPeriod{
		Files:       []string{"foraging-period/rothamsted2009.txt"},
		Builtin:     true,
		RandomYears: false,
	}

	start := time.Now()

	n_runs := 100

	run_beecs := false // switch to run normal and/or nbeecs
	if run_beecs {

		out := "out/nbeecs-%04d.csv"

		for i := 0; i < n_runs; i++ {
			run(app, i, &p, &pe, &pn, out)
		}
	}
	dur := time.Since(start)
	fmt.Println(dur)

	run_nbeecs := false // switch to run normal and/or nbeecs
	if run_nbeecs {

		pn.NursingRework.HPGEffectsPFN = true
		pn.NursingRework.HPGIntakeRed = false

		out := "out/nbeecsHG-%04d.csv"

		for i := 0; i < n_runs; i++ {
			run(app, i, &p, &pe, &pn, out)
		}
	}
	dur = time.Since(start)
	fmt.Println(dur)

	run_nbeecs2 := true // switch to run normal and/or nbeecs
	if run_nbeecs2 {

		pn.NursingRework.HPGEffectsPFN = false
		pn.NursingRework.HPGIntakeRed = true

		out := "out/nbeecsHGFood-%04d.csv"

		for i := 0; i < n_runs; i++ {
			run(app, i, &p, &pe, &pn, out)
		}
	}
	dur = time.Since(start)
	fmt.Println(dur)
}

func run(app *app.App, idx int, params params.Params, paramsEtox params.ParamsEtox, paramsNbeecs params.ParamsNbeecs, out string) {
	app = model.DefaultNbeecsEtox(params, paramsEtox, paramsNbeecs, app)

	app.AddSystem(&reporter.CSV{
		Observer: &obs.Debug{},
		File:     fmt.Sprintf(out, idx),
		Sep:      ";",
	})

	app.Run()
}
