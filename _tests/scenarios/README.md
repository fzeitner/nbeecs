# Article scenarios: simulation, aggregation and plotting

This folder contains the simulation scenarios of the nbeecs article, one Go program
(`<scenario>/main.go`) per scenario. Reproducing the figures takes three steps:

1. **Simulate:** run each scenario; raw output goes to `<scenario>/out/`.
2. **Aggregate:** `_tests/py/agg_beecs.py` combines the runs into quantiles (`<scenario>/<name>.csv`).
3. **Plot:** `_tests/py/manuscript_plots.py` creates the article figures from the aggregated files.

The aggregated CSV files are part of the repository, so step 3 also works without
re-running the simulations. Requirements (Go and the Python packages in
[`requirements.txt`](../../requirements.txt)) are listed in the [main README](../../README.md#requirements).
Unless stated otherwise, commands are run from the repository root.

## Running the simulations

Each scenario is a small Go program. **Run it from inside its folder**, because it
writes its raw output to `./out/` relative to the working directory:

```shell
cd _tests/scenarios/Berlin_control
go run .
```

Alternatively, you can navigate to the main.go files and debug/execute them using your preferred coding interface.

Each run writes one CSV file (semicolon-separated, one row per simulated day) to
`out/<name>-<run>.csv`, e.g. `out/beecs-0000.csv … out/beecs-0099.csv` and
`out/nbeecs-0000.csv …`.
You can freely adjust file names in the respective functions of the main.go files.

| Scenario (`_tests/scenarios/…`) | Weather | Duration / exposure | Run sets (100 runs each) | Observer | Runtime* |
|---|---|---|---|---|---|
| `Berlin_control` | Berlin 2000 | 1 year, no pesticide | `beecs`, `nbeecs` | `NurseRatios` / `NbeecsNurseRatios` | ~7 s |
| `Rothamsted_control` | Rothamsted 2009 | 1 year, no pesticide | `beecs`, `nbeecs` | `NurseRatios` / `NbeecsNurseRatios` | ~7 s |
| `Berlin_dimethoate` | Berlin 2000 | 1 year, dimethoate from day 217 for 9 d | `beecs` (beecs-ecotox), `nbeecs` | `PopDoseEtox` | ~7 s |
| `Rothamsted_fenoxycarb` | Rothamsted 2009 | 1 year, fenoxycarb from day 189 for 8 d | `beecs` (beecs-ecotox), `nbeecs` | `PopDoseEtox` | ~7 s |
| `Rothamsted_multiyear` | Rothamsted 2009 | 10 years, generic PPP in nectar from year 3, day 182 for 30 d | `nbeecs`, `nbeecs_PFNexposed`, `nbeecs_MaxPollenRed` | `DebugEtox` | ~1–3 min |

\*Measured on a 14-core Linux machine with Go 1.26; runs within a scenario are
sequential. The raw output of all scenarios is about 120 MB, but most of this can be cleared
regularly by deleting CSV files of single runs after aggregating these into CSV files with 
percentile values from all runs.

The validation scenarios `_tests/default` and `_tests/defaultEtox` work the same way (see [`_tests/README.md`](../README.md)).

## Aggregation

`_tests/py/agg_beecs.py` aggregates all runs of a set into quantiles
(Q05, Q10, Q25, Q50, Q75, Q90, Q95 per day). It finds all files `out/<name>-<number>.csv`
of a scenario and writes `<name>.csv` into the scenario folder, e.g.
`_tests/scenarios/Berlin_control/nbeecs.csv`.

```shell
python _tests/py/agg_beecs.py                      # all scenarios
python _tests/py/agg_beecs.py Berlin_dimethoate    # selected scenario(s)
python _tests/py/agg_beecs.py --help
```

The Python scripts locate the scenario folders relative to their own location,
so they can be run from any working directory.

## Plotting

`_tests/py/manuscript_plots.py` contains one function per figure and creates them
from the aggregated files. Figures are written into the scenario folder they belong to.

```shell
python _tests/py/manuscript_plots.py                            # all figures, PDF
python _tests/py/manuscript_plots.py popdose multiyear --format png
python _tests/py/manuscript_plots.py --help
```

### Figures → scenarios → plot function

| Figure in article | Name (CLI) | Scenario(s) | Aggregated input files | Plot function | Output file |
|---|---|---|---|---|---|
| Figure 2 | `popstructure` | `Berlin_control` | `beecs.csv`, `nbeecs.csv` | `plot_popstructure` | `Berlin_control/PopStructure.pdf` |
| Figure 3 | `pop4panel` | `Berlin_control` | `beecs.csv`, `nbeecs.csv` | `plot_pop4panel` | `Berlin_control/ConsumptionSubplots.pdf` |
| Figure 4 | `nurseratios` | `Berlin_control`, `Rothamsted_control` | `beecs.csv`, `nbeecs.csv` of both | `plot_NurseRatios` | `Berlin_control/NurseRatios.pdf` |
| Figure 5; 6 | `popdose` | `Berlin_dimethoate`; `Rothamsted_fenoxycarb` | `beecs.csv`, `nbeecs.csv` | `plot_popstructure_ETOX` (8 panels) | `PopDose.pdf` in each scenario folder |
| Figure 7 | `multiyear` | `Rothamsted_multiyear` | `nbeecs.csv`, `nbeecs_PFNexposed.csv`, `nbeecs_MaxPollenRed.csv` | `plot_multiyear` | `Rothamsted_multiyear/Multiyear.pdf` |
| Verification against NetLogo (SI5) | – | `_tests/defaultEtox` | `beecs.csv`, `beehave.csv` (from `agg_netlogo.py`) | `_tests/py/plot_quantiles.py` | `_tests/defaultEtox/*.png` |

## Random seeds and reproducibility

All stochasticity draws from one random number generator per run, seeded by
`params.RandomSeed.Seed`. A value `<= 0` (the default) means a random seed, so
repeated runs differ.

The article scenarios in `_tests/scenarios/` are seeded: run `i` (0-based) of every
model variant uses `p.RandomSeed.Seed = i + 1`, i.e. seeds 1 to 100. Re-running a
scenario therefore reproduces its raw output and the aggregated CSV files exactly,
and with them the data shown in the figures. Within a scenario, run `i` of each 
variant (e.g. beecs and nbeecs) starts from the same seed:

```go
for i := 0; i < nRuns; i++ {
    p.RandomSeed.Seed = i + 1 // fixed seed per run for reproducibility
    run(app, i, &p, name)
}
```
