# nbeecs

**nbeecs** is an individual-based model of honeybee (*Apis mellifera*) colony dynamics,
written in [Go](https://go.dev). It extends [beecs](https://github.com/mlange-42/beecs) 
and [beecs-ecotox](https://github.com/fzeitner/beecs-ecotox); both are Go re-implementations of
the [BEEHAVE](https://beehave-model.net) (Becher et al. 2014) model and the 
[BEEHAVEecotox](https://onlinelibrary.wiley.com/doi/full/10.1002/etc.5467) (Preuss et al. 2022).
nbeecs adds a nurse-bee-centred representation of the colony: nurse bee recruitment, 
nurse-mediated food and pesticide flows, and nurse-centred brood care. The explicit simulation 
of the nurse bee subcaste also allows experimental simulations of sublethal effects 
from pesticide exposure on brood care.

The model uses the [Ark](https://github.com/mlange-42/ark) Entity Component System.

- **Authors:** Felix Zeitner
- **Article:** reference the article here once it is published (ToDo)
- **Archived version (Zenodo):** include badge/link to Zenodo here (ToDo)
- **Model description (ODD protocol):** include link to ODD protocol here (ToDo)

## Contents

| Path | Content |
|------|---------|
| `model/` | Model assembly: `Default` (beecs), `DefaultEtox` (beecs-ecotox), `DefaultNbeecs`, `DefaultNbeecsEtox` |
| `params/` | Parameters and their defaults (`default.go`, `defaultEtox.go`, `defaultNursing.go`) |
| `sys/` | Systems (submodels) |
| `comp/`, `globals/` | Components and global state |
| `obs/` | Observers that define the columns of the CSV output |
| `data/foraging-period/` | Daily foraging periods for Berlin 2000–2006 and Rothamsted 2009 (embedded in the binary) |
| `_tests/scenarios/<scenario>/main.go` | Simulation scenarios of the article |
| `_tests/default/`, `_tests/defaultEtox/` | Validation of beecs / beecs-ecotox against BEEHAVE / BEEHAVE_ecotox (see [`_tests/README.md`](_tests/README.md)) |
| `_tests/py/` | Python scripts for aggregation (`agg_beecs.py`) and plotting (`manuscript_plots.py`) |
| `_tests/LarvalConsumptionFits/` | Jupyter notebook with the fits of larval consumption |
| `_examples/` | Small usage examples (inherited from beecs) |

To explore the model, start with `model/default_nbeecs.go` and `params/defaultNursing.go`.

## Requirements

- **Go ≥ 1.24** 
- **Python 3** (tested with 3.11) with the packages in [`requirements.txt`](requirements.txt),
  only needed for aggregation and plotting:

  ```shell
  python -m pip install -r requirements.txt
  ```

The Go dependencies (`go.mod`/`go.sum`) are downloaded automatically on the first build.
If a `vendor/` directory is present, they are taken from there instead and no internet
access is needed.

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

The validation scenarios `_tests/default` and `_tests/defaultEtox` work the same way.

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

## Lineage

nbeecs is the third layer of a stack of Go models; each layer adds to the previous one.

| Layer | Adds | Based on (version used here) |
|---|---|---|
| [beecs](https://github.com/mlange-42/beecs) (Martin Lange) | Re-implementation of BEEHAVE's colony and foraging models (Becher et al. 2014) | commit [`28958a0`](https://github.com/mlange-42/beecs/commit/28958a04b21591a1afafdce2ffba38eb3d5fbd9e) (2026-04-07, three commits before v0.6.0) |
| [beecs-ecotox](https://github.com/fzeitner/beecs-ecotox) (Felix Zeitner) | Ecotoxicological submodels of BEEHAVEecotox (Preuss et al. 2022): pesticide exposure at patches, uptake by foragers, in-hive fate in honey and pollen stores, oral and contact doses, dose-response mortality of larvae and adults | commit [`7819440`](https://github.com/fzeitner/beecs-ecotox/commit/7819440ba5807b6dddf676f13bb5ef6b488e751a) (2026-04-09) |
| nbeecs (this repository) | Nurse-bee-centred colony model: nurse recruitment, brood care, nurse-mediated food and pesticide flows | – |

beecs-ecotox also introduced optional deviations from the NetLogo implementation of
BEEHAVEecotox (`params.PPPApplication`). The pesticide scenarios here switch on the
following three; the beecs-ecotox validation against NetLogo (`_tests/defaultEtox`) runs
with them switched off:

- `HSUfix`: the PPP fraction lost in the second honey-stomach uptake (`HSuptake`) when
  nectar is unloaded is added to the in-hive bees instead of dissipating.
- `Nursebeefix`: the PPP filtered out by BEEHAVEecotox's nurse bee factors is now added to
  the in-hive bees instead of dissipating.
- `ReworkedThermoETOX`: the honey consumed for thermoregulation is shared equally by all
  adult bees instead of being assigned to a single cohort or potentially forager squadron.

The git history of this repository contains the full history of both upstream projects.
Their own changes are documented in their changelogs
([beecs](https://github.com/mlange-42/beecs/blob/main/CHANGELOG.md),
[beecs-ecotox](https://github.com/fzeitner/beecs-ecotox/blob/main/CHANGELOG.md));
[CHANGELOG.md](CHANGELOG.md) only lists changes made in nbeecs.

## License

nbeecs is free software under the GNU General Public License v3 (see [LICENSE](LICENSE)).

nbeecs is derived from [beecs](https://github.com/mlange-42/beecs) (© Martin Lange, GPL v3)
and [beecs-ecotox](https://github.com/fzeitner/beecs-ecotox) (© Felix Zeitner, GPL v3).
See [NOTICE](NOTICE) for origins, data sources and third-party licenses.

## Acknowledgements and references

All the work to develop, parameterise and validate the original BEEHAVE model was done
by Matthias Becher and co-workers. The ecotoxicological submodels of BEEHAVE_ecotox were
developed by Thomas G. Preuss and co-workers. beecs was developed by Martin Lange.

- Becher, M.A., Grimm, V., Thorbek, P., Horn, J., Kennedy, P.J., Osborne, J.L. (2014).
  BEEHAVE: a systems model of honeybee colony dynamics and foraging to explore
  multifactorial causes of colony failure. *Journal of Applied Ecology* 51, 470–482.
  https://doi.org/10.1111/1365-2664.12222
- Preuss, T.G. et al. (2022). The BEEHAVEecotox model: integrating a mechanistic effect
  module into the honeybee colony model. *Environmental Toxicology and Chemistry* 41,
  2870–2882. https://doi.org/10.1002/etc.5467
- beecs: https://github.com/mlange-42/beecs
- beecs-ecotox: https://github.com/fzeitner/beecs-ecotox
- Weather / foraging period data: part of BEEHAVE/BEEHAVEecotox NetLogo files

## How to cite

If you use nbeecs, please cite the article and the archived software version.
See [CITATION.cff](CITATION.cff).

- Article: tbd
- Software: tbd TODO (2026). nbeecs (v0.1.0). Zenodo. https://doi.org/10.5281/zenodo.TODO

## Software availability

| | |
|---|---|
| Name of software | nbeecs |
| Developers | TODO(author) |
| Contact | TODO(author) |
| Year first available | 2026 |
| Programming language | Go (model), Python (aggregation and plotting) |
| Hardware / software requirements | Any OS supported by Go; Go ≥ 1.24; Python 3 with numpy, pandas, matplotlib, scipy |
| Program size | ~2.5 MB source (without raw simulation output) |
| License | GNU GPL v3 |
| Availability | Source code: https://github.com/fzeitner/nbeecs; archived version: https://doi.org/10.5281/zenodo.TODO |
