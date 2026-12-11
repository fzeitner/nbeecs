# Simulations, validation and analysis scripts

| Folder | Content |
|---|---|
| `scenarios/<scenario>/` | Simulation scenarios of the nbeecs article (see [`scenarios/README.md`](scenarios/README.md)) |
| `default/`, `defaultEtox/` | Validation of beecs / beecs-ecotox against BEEHAVE / BEEHAVEecotox (below) |
| `py/` | `agg_beecs.py` (aggregation of runs into quantiles), `manuscript_plots.py` (article figures), `agg_netlogo.py` and `plot_quantiles.py` (verification of the computer model against the NetLogo version) |
| `LarvalConsumptionFits/` | Jupyter notebook with the larval consumption fits (needs `scipy`, see `requirements.txt`) |

Workflow:

1. Run a scenario **from inside its folder**: `cd _tests/scenarios/<scenario> && go run .`
   Raw output goes to `./out/<name>-<run>.csv`.
2. Aggregate: `python _tests/py/agg_beecs.py [scenario ...]` (default: all scenarios).
   This writes `<name>.csv` into the scenario folder.
3. Plot: `python _tests/py/manuscript_plots.py [figure ...] [--format pdf|png|svg]` (default: all figures).
   The Python scripts can be run from any working directory.

See [`scenarios/README.md`](scenarios/README.md) for the scenario details, the figure → scenario → plot function table and notes on random seeds.

# Validation against BEEHAVE

Validation of the beecs implementation against the original [BEEHAVE](https://beehave-model.net) (above) and [BEEHAVE_ecotox](https://onlinelibrary.wiley.com/doi/full/10.1002/etc.5467) (below) models.

The plots below show simulation results for one year. Lines are medians of 100 simulations, areas are 5% and 95% quantiles. 

## Colony structure

![TotalEggs](https://github.com/user-attachments/assets/2a41dc7a-f592-45d8-9a3f-df9f60dd2b39)
![TotalLarvae](https://github.com/user-attachments/assets/7cfc20d0-c1f7-4825-950b-c5784481a2b9)
![TotalPupae](https://github.com/user-attachments/assets/66e1f177-ea1c-45b0-a2af-d10e4a49fe12)
![TotalIHBees](https://github.com/user-attachments/assets/7a9775a2-9c28-4fea-9aae-966ce7c69d69)
![TotalForagers](https://github.com/user-attachments/assets/71d61c41-531f-400a-9f09-6b6015a264d0)

## Honey and pollen stores

![HoneyEnergyStore](https://github.com/user-attachments/assets/0300e386-1a15-4609-b95c-94bc3cd7a2c5)
![PollenStore_g](https://github.com/user-attachments/assets/c486904f-d7b0-4359-b90c-77f044b62317)

# Validation against BEEHAVEecotox

The NetLogo model version that was used to create the simulation data can be found in the [beecs-ecotox](https://github.com/fzeitner/beecs-ecotox/tree/main/_tests/defaultEtox) project.

Plots against BEEHAVEecotox can also be found in the defaultEtox folder of this project.

## Colony structure

![TotalEggs](defaultEtox/TotalEggs.png)
![TotalLarvae](defaultEtox/TotalLarvae.png)
![TotalPupae](defaultEtox/TotalPupae.png)
![TotalIHBees](defaultEtox/TotalIHBees.png)
![TotalForagers](defaultEtox/TotalForagers.png)

## Mean oral doses 

![DoseLarvae](defaultEtox/ETOX_Mean_Dose_Larvae.png)
![DoseIHbees](defaultEtox/ETOX_Mean_Dose_IHBee.png)
![DoseForagers](defaultEtox/ETOX_Mean_Dose_Forager.png)