# nbeecs

[![DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.25196649.svg)](https://doi.org/10.5281/zenodo.25196649)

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

- **Author and maintainer:** Felix Zeitner
- **Article:** reference the article here once it is published (ToDo)
- **Archived version (Zenodo):** v0.1.0: [10.5281/zenodo.25196650](https://doi.org/10.5281/zenodo.25196650)
- **Model description (ODD protocol):** include link to article SI (including ODD protocol) here (ToDo)

## Contents

| Path | Content |
|------|---------|
| `model/` | Model assembly: `Default` (beecs), `DefaultEtox` (beecs-ecotox), `DefaultNbeecs`, `DefaultNbeecsEtox` |
| `params/` | Parameters and their defaults (`default.go`, `defaultEtox.go`, `defaultNursing.go`) |
| `sys/` | Systems (submodels) |
| `comp/`, `globals/` | Components and global state |
| `obs/` | Observers that define the columns of the CSV output |
| `data/foraging-period/` | Daily foraging periods for Berlin 2000–2006 and Rothamsted 2009 (embedded in the binary) |
| `_tests/scenarios/<scenario>/main.go` | Simulation scenarios of the article (see [`_tests/scenarios/README.md`](_tests/scenarios/README.md)) |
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

## Reproducing the article figures

The simulations of the article are in `_tests/scenarios/`, one Go program per scenario.
All runs are seeded, so re-running them reproduces the results exactly. From the repository root:

```shell
cd _tests/scenarios/Berlin_control && go run . && cd ../../..   # simulate (repeat for each scenario)
python _tests/py/agg_beecs.py                                    # aggregate runs into quantiles
python _tests/py/manuscript_plots.py                             # create all figures (PDF)
```

See [`_tests/scenarios/README.md`](_tests/scenarios/README.md) for the scenarios, runtimes,
output files, which figure is created from which scenario, and notes on random seeds.

## Lineage

nbeecs is the third layer of a stack of Go models; each layer adds to the previous one.

| Layer | Adds | Based on (version used here) |
|---|---|---|
| [beecs](https://github.com/mlange-42/beecs) (Martin Lange) | Re-implementation of BEEHAVE's colony and foraging models (Becher et al. 2014) | commit [`28958a0`](https://github.com/mlange-42/beecs/commit/28958a04b21591a1afafdce2ffba38eb3d5fbd9e) |
| [beecs-ecotox](https://github.com/fzeitner/beecs-ecotox) (Felix Zeitner) | Ecotoxicological submodels of BEEHAVEecotox (Preuss et al. 2022): pesticide exposure at patches, uptake by foragers, in-hive fate in honey and pollen stores, oral and contact doses, dose-response mortality of larvae and adults | commit [`7819440`](https://github.com/fzeitner/beecs-ecotox/commit/7819440ba5807b6dddf676f13bb5ef6b488e751a) |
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
by Matthias Becher and co-workers. The ecotoxicological submodels of BEEHAVEecotox were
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

If you use nbeecs, please cite the accompanying article and the archived software version
on Zenodo. The citation metadata, including the Zenodo DOI, are in [CITATION.cff](CITATION.cff);
GitHub shows them under "Cite this repository" in the sidebar.
