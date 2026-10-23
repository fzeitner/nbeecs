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
	p.Termination.MaxTicks = 365

	start := time.Now()

	run_beecs := true // switch to run normal and/or nurse beecs
	if run_beecs {
		name := "beecs"
		for i := 0; i < 100; i++ {
			run(app, i, &p, name)
		}
	}
	dur := time.Since(start)
	fmt.Println(dur)

	run_nbeecs := true // switch to run normal and/or nurse beecs
	if run_nbeecs {

		pn := params.DefaultNbeecs()

		name := "nbeecs"
		for i := 0; i < 100; i++ {
			run_nbeecsmodel(app, i, &p, &pn, name)
		}
	}
	dur = time.Since(start)
	fmt.Println(dur)

	run_nbeecs2 := false // switch to run normal and/or nurse beecs
	if run_nbeecs2 {

		pn := params.DefaultNbeecs()
		name := "nnbeecs"
		for i := 0; i < 100; i++ {
			run_nbeecsmodel(app, i, &p, &pn, name)
		}
	}
	dur = time.Since(start)
	fmt.Println(dur)
}

func run(app *app.App, idx int, params params.Params, filename string) {
	app = model.Default(params, app)

	app.AddSystem(&reporter.CSV{
		Observer: &obs.NurseRatios{},
		File:     fmt.Sprintf("out/"+filename+"-%04d.csv", idx),
		Sep:      ";",
	})

	app.Run()
}

func run_nbeecsmodel(app *app.App, idx int, params params.Params, paramsNbeecs params.ParamsNbeecs, filename string) {
	app = model.DefaultNbeecs(params, paramsNbeecs, app)

	app.AddSystem(&reporter.CSV{
		Observer: &obs.NbeecsNurseRatios{},
		File:     fmt.Sprintf("out/"+filename+"-%04d.csv", idx),
		Sep:      ";",
	})

	app.Run()
}
