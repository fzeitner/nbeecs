// Demonstrates how to write CSV output.
package main

import (
	"github.com/fzeitner/nbeecs/model"
	"github.com/fzeitner/nbeecs/obs"
	"github.com/fzeitner/nbeecs/params"
	"github.com/mlange-42/ark-tools/reporter"
)

func main() {
	// Get the default parameters.
	p := params.Default()

	// Create a model with the default sub-models.
	m := model.Default(&p, nil)

	// Add a CSV output system using observer [obs.WorkerCohorts].
	m.AddSystem(&reporter.CSV{
		Observer: &obs.WorkerCohorts{},
		File:     "out/worker-cohorts.csv",
	})

	// Add a CSV snapshot output system using observer [obs.ForagingStats].
	m.AddSystem(&reporter.SnapshotCSV{
		Observer:    &obs.ForagingStats{},
		FilePattern: "out/foraging-%04d.csv",
	})

	// Run the model.
	m.Run()
}
