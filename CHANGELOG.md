# Changelog

All notable changes to this project are documented in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and the project uses [Semantic Versioning](https://semver.org/).

nbeecs is based on [beecs-ecotox](https://github.com/fzeitner/beecs-ecotox)
[v0.6.0](https://github.com/fzeitner/beecs-ecotox/releases/tag/v0.6.0), which in turn is based on
[beecs](https://github.com/mlange-42/beecs) [v0.6.0](https://github.com/mlange-42/beecs/releases/tag/v0.6.0).
Changes in these projects are documented in their own changelogs
([beecs](https://github.com/mlange-42/beecs/blob/main/CHANGELOG.md),
[beecs-ecotox](https://github.com/fzeitner/beecs-ecotox/blob/main/CHANGELOG.md)).
This file only lists changes made in nbeecs.

## [0.1.0] - 2026-12-14

Based on beecs-ecotox [v0.6.0](https://github.com/fzeitner/beecs-ecotox/releases/tag/v0.6.0).
All entries below are relative to that release.

Version archived on Zenodo for submission of the research article:
[10.5281/zenodo.25196650](https://doi.org/10.5281/zenodo.25196650).

### Breaking changes

- The Go module path is `github.com/fzeitner/nbeecs` (beecs-ecotox: `github.com/mlange-42/beecs`).
- `globals.ForagerFactory.CreateSquadrons` takes a third argument, `winterbee bool`.

### Added

- Nurse-bee-centred model version (nbeecs) on top of beecs / beecs-ecotox:
  nurse bee recruitment, brood care and nurse-mediated food and pesticide flows.
  - Models `model.DefaultNbeecs` and `model.DefaultNbeecsEtox`, and `model.WithSystemsNbeecs` and
    `model.WithSystemsNbeecsEtox` for custom systems.
  - Parameters `params.ParamsNbeecs` and `params.DefaultNbeecs()`, with `NursingRework` and
    `ConsumptionRework`.
  - Systems `InitNbeecs`, `NurseRecruitment`, `NurseConsumption`, `NurseConsumptionEtox`,
    `Nursebroodcare`, `CalcAffNbeecs` (age at first foraging with a changed protein criterion),
    `CountPopulationNbeecs` and `EtoxStoragesNbeecs`.
  - Globals `NursingGlobals` and `NursingStats`.
- Oral dose calculation that covers all nurse-bee-centred changes to consumption
  when the ecotoxicological submodels are used.
- Sublethal effects of PPP on nurse bees (reduced hypopharyngeal gland activity): new
  `params.PPPToxicity` parameters `HPGthreshold`, `PFNexposed` and `MaxPollenRed`, switched on by
  `NursingRework.HPGEffectsPFN` and `NursingRework.HPGIntakeRed`.
- Winter bees: with `Nursing.Winterbees`, new foragers are marked as winter bees depending on their
  day of birth (`comp.Activity.Winterbee`); winter bees can forage and nurse at the same time.
  Foragers can be reverted to nurses (`comp.Activity.Reverted`); reverted foragers do not forage.
- Observers `NurseRatios`, `NbeecsNurseRatios`, `DebugNursing`, `DebugNursingEtox`,
  `PPPFateObs` (pesticide fate) and `PopDoseEtox` (`obs/`).
  - `PopDoseEtox` has identical columns for beecs-ecotox and nbeecs (population, mean oral doses,
    PPP in honey and pollen stores).
  - `NbeecsNurseRatios` reports nurse workload, protein factor and mean nurse intake;
    `NurseRatios` reports the protein factor and the static per-worker intake rates.
- Simulation scenarios used in the article (`_tests/scenarios/*/main.go`): `Berlin_control`,
  `Rothamsted_control`, `Berlin_dimethoate`, `Rothamsted_fenoxycarb`, `Rothamsted_multiyear`.
  Each scenario runs exactly the model variants needed for its figures.
- Python scripts to aggregate runs into quantiles (`_tests/py/agg_beecs.py`) and to
  plot the manuscript figures (`_tests/py/manuscript_plots.py`), both with a command
  line interface and independent of the working directory.
- Notebook with the larval consumption fits (`_tests/LarvalConsumptionFits/`).
- Archive metadata and documentation: `README.md`, `CITATION.cff`, `NOTICE`,
  `requirements.txt`, this changelog, and extended code documentation.

### Changed

- `Foraging` and `ForagingEtox` skip reverted foragers.
- `ForagingEtox` calculates `DecentHoney` once per day, after `calcForagingProb()`, as `Foraging`
  does (before: inside the pollen collection probability). New foragers get the etox
  components through a filter on entities without `comp.EtoxLoad`.
- `EtoxStorages`: `MeanDoseIHBees` now includes the nurse bee intake from the nurse bee factors,
  like `MeanDoseNurses`.
- `_tests/defaultEtox` runs beecs and beecs-ecotox separately and writes `out/beecs-*.csv` and
  `out/beecsEtox-*.csv`.
- Aggregation computes the quantiles with a vectorised pandas `groupby` (same results,
  about 25 times faster).
- After a colony death by empty honey stores (beecs-ecotox v0.6.0, `FixedTermination`), the
  remaining brood in nbeecs dies for lack of nurses.

### Removed

- The beecs-ecotox changelog (replaced by this file).
- The BEEHAVEecotox NetLogo model in `_tests/defaultEtox/`; it remains available in beecs-ecotox.
- Plot functions that are not used in the article.

### Fixed

- `EtoxStoragesNbeecs`: when a colony ran out of honey, flight costs and consumption were still
  withdrawn from the beecs honey store but could not be taken from the empty etox honey
  compartments. After the stores were refilled, both stores differed slightly and long
  simulations could stop with "Fatal error in honey store dose calculations" (about 3% of runs
  of the `nbeecs_PFNexposed` multi-year variant). The unmet amount is now recorded
  (`StoragesEtox.HoneyShortfall`) and removed from the etox compartments at the end of the day,
  so both stores stay in sync. `EtoxStorages` already contains the same fix in beecs-ecotox v0.6.0.
  Results of runs that never run out of honey are unaffected.
- `EtoxStoragesNbeecs` and `EtoxStorages`: `MeanDoseDrones` divided by the number of adult drones
  but only checked for drone larvae, so it could become NaN when there were drone larvae but no
  adult drones. It is now calculated whenever adult drones are present; this also means it now
  reports the actual mean dose (instead of 0) when there are adult drones but no drone larvae.
- `NurseRecruitment`: the minimum nurse threshold (max(50% of the previous day's nurses, 200))
  used the current nurse count instead of the previous day's, because the counting had been moved
  to `CountPopulationNbeecs`. The threshold was therefore effectively always 200 nurses. The nurse
  count is now stored at the end of `NurseConsumption`/`NurseConsumptionEtox`
  (`NursingGlobals.TotalNursesLastDay`), so losing half of the nurses or more within one day
  triggers the emergency recruitment again.
- Code documentation: corrected comments that did not match the code (nbeecs systems, globals and
  parameter units) and moved file header comments from the package documentation to their types.
