"""
Plots of the nbeecs article.

Each function creates one figure from aggregated scenario output (the
'<name>.csv' quantile files written by agg_beecs.py into the scenario folders
under _tests/scenarios/). Run the script to create the figures:

    python _tests/py/manuscript_plots.py                 # all figures
    python _tests/py/manuscript_plots.py popdose multiyear --format png

The script finds the scenario folders relative to its own location, so it can
be run from any working directory. Figures are written into the scenario folder
they belong to.

Functions
---------
- plot_popstructure: Colony population structure over time (beecs vs. nbeecs)
- plot_pop4panel: Nurse workload, protein factor and nurse food intake
- plot_NurseRatios: Nurse bee numbers compared to BeePop and HoPoMo estimates
- plot_popstructure_ETOX: Eight panels with colony structure, PPP in the stores and oral doses
- plot_popstructure_ETOX_6panel: Six-panel oral dose and colony strength comparison for two scenarios
- plot_multiyear: Multi-year colony dynamics with sublethal effects
"""
import argparse
from os import path

import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.ticker import FuncFormatter

def plot_popstructure(file1, file2, out_dir, format, appday, appdur):
    """
    Create population structure plots showing colony strength by caste.

    Generates a 4-panel figure showing total colony strength, foragers, in-hive bees,
    and larvae over time, comparing two simulation models.

    Parameters
    ----------
    file1 : str
        Path to CSV file with quantile statistics from first simulation model.
    file2 : str
        Path to CSV file with quantile statistics from second simulation model.
    out_dir : str
        Directory where the plot will be saved.
    format : str
        Output image format (e.g., 'png', 'svg', 'pdf').
    appday : int
        Day of pesticide application (0 for no application).
    appdur : int
        Duration of pesticide application in days.

    Notes
    -----
    - Each panel shows median with 90th percentile values
    - Models plotted in navy (BEEHAVE) and red (Nbeecs)
    - Application period shaded in gray if appday > 0
    - High resolution output (1200 dpi)
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')

    fig, axs = plt.subplots(nrows= 4, ncols=1, sharex=True,  figsize=(8, 5))

    metrics = ["TotalPop", "TotalForagers", "TotalIHbees", "TotalLarvae", ]
    lab1 = ["Colony Strength", "Foragers", "IHbees", "Larvae"]
    for j in range(len(axs)):
        for data, col, model in [
                    (data1, "navy", "BEEHAVE"),
                    (data2, "red", "Nbeecs"),
        ]:
            q10 = data[metrics[j] + "_Q05"]
            q90 = data[metrics[j] + "_Q95"]
            q50 = data[metrics[j] + "_Q50"]

            axs[j].plot(data.ticks, q50, c=col, label=model)
            axs[j].fill_between(data.ticks, q10, q90, color=col, alpha=0.1)
         

        axs[j].axvspan(appday, appday+appdur, alpha=0.3, color='black', label = 'Application')
        axs[j].set_ylabel(lab1[j])
        axs[j].set_ylim(0, None)      

    dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
    months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
    labels = months
    xticks = [0]
    for i in range(11):
        xticks.append(xticks[-1]+dayspermonth[i])

    axs[0].set_xlim(0,365)
    axs[0].set_xticks(xticks, labels, horizontalalignment = "left", fontsize="10")
    fig.tight_layout()

    plt.savefig(path.join(out_dir, 'PopStructure' + "." + format), dpi=1200, transparent=False)
    plt.close()

def plot_popstructure_ETOX(file1, file2, out_dir, format, appday, appdur):
    """
    Create population structure plots with pesticide exposure data.

    Generates an 8-panel figure showing colony dynamics alongside pesticide
    accumulation and oral doses for each cast. Uses side-by-side inset panels
    for dose measurements.

    Parameters
    ----------
    file1 : str
        Path to CSV file with quantile statistics from first simulation model.
    file2 : str
        Path to CSV file with quantile statistics from second simulation model.
    out_dir : str
        Directory where the plot will be saved.
    format : str
        Output image format (e.g., 'png', 'svg', 'pdf').
    appday : int
        Day of pesticide application (0 for no application).
    appdur : int
        Duration of pesticide application in days.

    Notes
    -----
    - Eight panels: 4 main population charts with 4 dose inset panels
    - Left panels show population metrics, right panels show oral doses
    - Dose inset panels show zoomed view of application period
    - Models plotted in navy (BEEHAVE) and red (Nbeecs)
    - Application period shown as shaded region
    - Dose panels show the month in which the application starts
    - PPP in-hive: PPP in honey and pollen stores (column PPPInHive_mug), shown in mg
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')
    
    fig = plt.figure(figsize=(8, 6))
    gs = fig.add_gridspec(ncols=2, nrows=4, width_ratios=[0.9, 0.15])
    axs = []
    row = 0
    for i in range(4):
        axs.append(fig.add_subplot(gs[row, 0]))
        axs.append(fig.add_subplot(gs[row, 1]))
        row +=1

    dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
    months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
    labels = months
    xticks = [0]
    for i in range(11):
        xticks.append(xticks[-1]+dayspermonth[i])

    metrics = ["TotalPop", "PPPInHive_mug", "TotalForagers", "ETOX_Mean_Dose_Forager_mug", "TotalIHbees", "ETOX_Mean_Dose_IHbee_mug", "TotalLarvae","ETOX_Mean_Dose_Larvae_mug" ]
    lab1 = ["Colony Strength", "PPP in-hive [mg]", "Foragers", "Oral Dose [ng]", "IHbees", "Oral Dose [ng]", "Larvae", "Oral Dose [ng]"]

    # Dose panels are scaled to the month in which the application starts
    # (dimethoate: August, fenoxycarb: July)
    months_full = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']
    month = int(np.searchsorted(xticks, appday, side="right") - 1)
    left = xticks[month]
    right = xticks[month + 1]
    lab = [months_full[month], ""]

    text = ["a1", "a2", "b1", "b2", "c1", "c2", "d1", "d2"]
    for j in range(len(axs)):
        for data, col, model in [
                    (data1, "navy", "BEEHAVE"),
                    (data2, "red", "Nbeecs"),
        ]:
            if j%2 == 0:
                factor = 1
            elif j == 1:
                factor = 0.001
            else:
                factor = 1000 # to convert mug in ng
            q10 = data[metrics[j] + "_Q05"] * factor
            q90 = data[metrics[j] + "_Q95"] * factor
            q50 = data[metrics[j] + "_Q50"] * factor

            axs[j].plot(data.ticks, q50, c=col, label=model)
            axs[j].fill_between(data.ticks, q10, q90, color=col, alpha=0.1)
         
        if j%2 == 0:
            axs[j].set_xlim(0,365)
            axs[j].axvspan(appday, appday+appdur, alpha=0.1, color='black', label = 'Application')
            axs[j].set_ylim(0, ) 
            axs[j].set_ylabel(lab1[j])
            axs[j].set_xticks(xticks, labels = "")
            axs[j].text(0.02, 0.85, text[j], weight = 'bold', transform=axs[j].transAxes)
        else:
            axs[j].axvspan(appday, appday + appdur,
                   alpha=0.1, color='black',
                   label='Application')
            axs[j].set_xlim([left,right])
            axs[j].set_ylim(0, ) 
            axs[j].set_ylabel(lab1[j])          
            axs[j].yaxis.tick_right()
            axs[j].yaxis.set_label_position("right")
            #axs[j].spines["left"].set_visible(False)
            axs[j].spines["right"].set_visible(True)
            #axs[j].patch.set_edgecolor('black')
            #axs[j].patch.set_linewidth(1.2)
            axs[j].tick_params(axis='y', which='both', direction='out', pad=2)
            axs[j].set_xticks([left, right], labels = "")
            axs[j].text(0.7, 0.85, text[int(j)], weight = 'bold', transform=axs[j].transAxes)

    axs[-2].set_xticks(xticks, labels, horizontalalignment = "left",)# fontsize="10")
    axs[-1].set_xticks([left, right], lab, horizontalalignment = "left")

    fig.tight_layout()

    plt.savefig(path.join(out_dir, 'PopDose' + "." + format), dpi=1200, transparent=False)
    plt.close()

def plot_popstructure_ETOX_6panel(file1, file2, file3, file4, out_dir, format, appday1, appdur1, appday2, appdur2):
    """
    Create a six-panel figure with oral doses and colony strength for two scenarios.

    Copy of plot_popstructure_ETOX, amended to a 3x2 grid of six panels of equal
    size. Row 1 shows the oral dose of in-hive bees, row 2 the oral dose of
    larvae, and row 3 the colony strength. Column 1 shows the dimethoate
    scenario (folder Berlin_dimethoate), column 2 the fenoxycarb scenario
    (folder Rothamsted_fenoxycarb), each combining beecs and nbeecs
    simulation outputs.

    Parameters
    ----------
    file1 : str
        Path to the aggregated beecs CSV file of the dimethoate scenario
        (folder Berlin_dimethoate).
    file2 : str
        Path to the aggregated nbeecs CSV file of the dimethoate scenario
        (folder Berlin_dimethoate).
    file3 : str
        Path to the aggregated beecs CSV file of the fenoxycarb scenario
        (folder Rothamsted_fenoxycarb).
    file4 : str
        Path to the aggregated nbeecs CSV file of the fenoxycarb scenario
        (folder Rothamsted_fenoxycarb).
    out_dir : str
        Directory where the plot will be saved.
    format : str
        Output image format (e.g., 'png', 'svg', 'pdf').
    appday1 : int
        Day of the dimethoate application (217, i.e. in August).
    appdur1 : int
        Duration of the dimethoate application in days.
    appday2 : int
        Day of the fenoxycarb application (189, i.e. in July).
    appdur2 : int
        Duration of the fenoxycarb application in days.

    Notes
    -----
    - Six panels of equal size in a 3x2 grid
    - Row 1: oral dose in-hive bees, row 2: oral dose larvae, row 3: colony strength
    - Column 1: dimethoate scenario, column 2: fenoxycarb scenario
    - Dose rows are x-scaled to the month of application only, which differs
      between the scenarios (dimethoate: August, fenoxycarb: July)
    - Dose row xlabels show the full month name (July/August) plus labeled
      day-of-month minor ticks (numbers)
    - Colony strength row covers one full year (365 days) with single-letter
      month ticks (J F M A M J J A S O N D) at reduced font size
    - Y-axis labels only in the first column; dose labels break after "Oral Dose"
    - Legend (beecs-ecotox in navy, nbeecs in red) shown in the upper right
      edge of the second-row (larvae dose) subplots
    - Models plotted in navy (BEEHAVE) and red (Nbeecs)
    - Doses converted from mug to ng
    - Application period shown as shaded region
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')
    data3 = pd.read_csv(file3, sep=r'\s*;\s*', engine='python')
    data4 = pd.read_csv(file4, sep=r'\s*;\s*', engine='python')

    fig, axs = plt.subplots(nrows=3, ncols=2, figsize=(6.3, 4.6), sharey="row", gridspec_kw={"height_ratios": [1, 1, 1.2]})
    for col in range(2):
        axs[0, col].sharex(axs[1, col])   # dose rows: days since application

    dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
    months_letter = list("JFMAMJJASOND")
    months_full = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']
    xticks = [0]
    for i in range(11):
        xticks.append(xticks[-1]+dayspermonth[i])

    # Dose column names differ slightly between the beecs and nbeecs CSV files
    # (with/without the "_mug" suffix); both are in mug, so the same conversion
    # applies. The available variant is resolved per file below.
    metrics = [["ETOX_Mean_Dose_IHbee_mug", "ETOX_Mean_Dose_IHBee"],
               ["ETOX_Mean_Dose_Larvae_mug", "ETOX_Mean_Dose_Larvae"],
               ["TotalPop"]]
    lab1 = ["Oral Dose\nIn-Hive bees [ng]", "Oral Dose\nLarvae [ng]", "Colony\nStrength"]
    factors = [1000, 1000, 1] # to convert mug in ng for the dose rows
    text = ["a1", "a2", "b1", "b2", "c1", "c2"]

    scenarios = [
        {"data1": data1, "data2": data2, "appday": appday1, "appdur": appdur1, "title": "Dimethoate\n(toxic to adults)"},
        {"data1": data3, "data2": data4, "appday": appday2, "appdur": appdur2, "title": "Fenoxycarb\n(toxic to larvae)"},
    ]

    for i, scenario in enumerate(scenarios):
        # Dose rows are scaled to the month of application only, which differs
        # between the scenarios (dimethoate: August, fenoxycarb: July)
        month = int(np.searchsorted(xticks, scenario["appday"], side="right") - 1)
        left = xticks[month]
        right = xticks[month + 1]
        lab = [months_full[month], ""]

        for j in range(3):
            ax = axs[j, i]
            for data, col, model in [
                        (scenario["data1"], "navy", "BEEHAVE"),
                        (scenario["data2"], "red", "Nbeecs"),
            ]:
                metric = next(m for m in metrics[j] if m + "_Q50" in data.columns)
                q10 = data[metric + "_Q05"] * factors[j]
                q90 = data[metric + "_Q95"] * factors[j]
                q50 = data[metric + "_Q50"] * factors[j]

                ax.plot(data.ticks, q50, c=col, label=model)
                ax.fill_between(data.ticks, q10, q90, color=col, alpha=0.1)

            ax.axvspan(scenario["appday"], scenario["appday"] + scenario["appdur"],
                       alpha=0.1, color='black', label='Application')
            ax.set_ylim(0, )
            if i == 0:
                ax.set_ylabel(lab1[j])
            else:
                ax.set_ylabel("")
            ax.text(0.02, 0.85, text[j*2 + i], weight = 'bold', transform=ax.transAxes)

            if j < 2:
                # dose rows: x-axis covers the month of application only,
                # with labeled day-of-month minor ticks (month label kept)
                ax.set_xlim(left, right)
                minor = list(range(left + 5, right, 5))
                ax.set_xticks(minor, minor=True)
                ax.set_xticklabels([str(d - left) for d in minor], minor=True)
                ax.tick_params(axis='x', which='minor', labelsize=6)
                ax.tick_params(axis='x', which='major', pad = 8)
                if j == 1 or j == 0:
                    ax.set_xticks([left, right], lab, horizontalalignment = "left")
                    #ax.set_xticklabels(lab,horizontalalignment = "left", labelpad = 5)

                else:
                    ax.set_xticks([left, right], labels = "")
            else:
                # colony strength row: full year
                ax.set_xlim(0, 365)
                ax.set_xticks(xticks, months_letter, horizontalalignment = "left", fontsize="8")

        axs[0, i].set_title(scenario["title"], weight='bold', fontsize= "10")
    for ax in axs[2]:
        ax.yaxis.set_major_formatter(FuncFormatter(lambda x, _: f"{x/1000:g}"))
    axs[2, 0].set_ylabel("Colony strength\n[× 1000]")
    fig.align_ylabels(axs[:, 0])
    fig.tight_layout()

    # legend in the upper right edge of the second-row (larvae dose) subplots
    handles, _ = axs[1, 0].get_legend_handles_labels()
    model_handles = handles[:2] # the two model lines (Application patch follows)
    axs[1, 0].legend(model_handles, ["beecs-ecotox", "nbeecs"],
                           loc='upper right', frameon=False, fontsize="8")

    plt.savefig(path.join(out_dir, 'PopDose_6panel' + "." + format), dpi=1200, transparent=False)
    plt.close()

def plot_NurseRatios(file1, file2, file3, file4, out_dir, format):
    """
    Create nurse bee ratio comparison plots.

    Generates a 2x2 panel figure comparing nurse bee population metrics from
    different simulation approaches and data sources. Shows three metrics:
    BeePop nurse requirements, HoPoMo maximum nurses, and actual simulation nurses.

    Parameters
    ----------
    file1 : str
        Path to CSV file from first scenario (model 1).
    file2 : str
        Path to CSV file from first scenario (model 2).
    file3 : str
        Path to CSV file from second scenario (model 1).
    file4 : str
        Path to CSV file from second scenario (model 2).
    out_dir : str
        Directory where the plot will be saved.
    format : str
        Output image format (e.g., 'png', 'svg', 'pdf').

    Notes
    -----
    - Panels A and B: First scenario (both models)
    - Panel C and D: Second scenario (both models)
    - Left column: Model 1 (BeePop), right column: Model 2 (Nbeecs)
    - Three metrics with different line styles: solid (BeePop), dashed (HoPoMo), dotted (Nbeecs nurses)
    - Global y-maximum for consistent scaling across panels
    - Panel labels: a, b, c, d
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')
    data3 = pd.read_csv(file3, sep=r'\s*;\s*', engine='python')
    data4 = pd.read_csv(file4, sep=r'\s*;\s*', engine='python')

    fig, axs = plt.subplots(nrows=2, ncols=2, sharex=True, figsize=(10, 7))

    # Define metrics and their display labels
    all_metrics = ["BeePopNurseNeed", "HoPoMoMaxNurses", "TotalNurses"]
    all_labels = ["BeePopNurses", "HoPoMoMaxNurses", "NbeecsNurses"]
    
    # Define linestyle and color (grayscale) mapping for each metric
    metric_linestyles = {
        "BeePopNurseNeed": "-",
        "HoPoMoMaxNurses": "--",
        "TotalNurses": ":"
    }
    
    metric_colors = {
        "BeePopNurseNeed": "black",
        "HoPoMoMaxNurses": "dimgray",
        "TotalNurses": "darkgray"
    }
    
    # Define the subplot configuration: (row, col, data, model_name, skip_last_metric, subplot_letter)
    subplot_config = [
        (0, 0, data1, "beecs", True, "a"),      # Fig A: file1, skip TotalNurses
        (0, 1, data2, "Nbeecs", False, "b"),    # Fig B: file2, include all metrics
        (1, 0, data3, "beecs", True, "c"),      # Fig C: file3, skip TotalNurses
        (1, 1, data4, "Nbeecs", False, "d"),    # Fig D: file4, include all metrics
    ]

    dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
    months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
    labels = months
    xticks = [0]
    for i in range(11):
        xticks.append(xticks[-1]+dayspermonth[i])

    # Add column titles
    axs[0, 0].set_title("based on beecs simulations", weight='bold')
    axs[0, 1].set_title("based on nbeecs simulations", weight='bold')

    # Calculate global y-max for consistent scaling
    global_ymax = 0
    for row, col, data, model_name, skip_last, letter in subplot_config:
        metrics_to_plot = all_metrics[:-1] if skip_last else all_metrics
        for metric in metrics_to_plot:
            q95 = data[metric + "_Q95"]
            local_max = max(q95)
            if local_max > global_ymax:
                global_ymax = local_max
    
    # Plot each figure
    legend_handles = []
    for row, col, data, model_name, skip_last, letter in subplot_config:
        ax = axs[row, col]
        
        # Determine which metrics to plot
        metrics_to_plot = all_metrics[:-1] if skip_last else all_metrics
        labels_to_plot = all_labels[:-1] if skip_last else all_labels
        
        # Plot each metric for this subplot
        for metric, label in zip(metrics_to_plot, labels_to_plot):
            color = metric_colors[metric]
            linestyle = metric_linestyles[metric]
            q10 = data[metric + "_Q05"]
            q90 = data[metric + "_Q95"]
            q50 = data[metric + "_Q50"]

            line = ax.plot(data.ticks, q50, c=color, linestyle=linestyle, label=label)[0]
            ax.fill_between(data.ticks, q10, q90, color=color, alpha=0.1)
            
            # Collect handles for legend (only from first subplot)
            if row == 0 and col == 1:
                legend_handles.append(line)
        
        # Add subplot letter label
        ax.text(0.03, 0.9, letter, weight='bold', transform=ax.transAxes)
        
        # Only show y-axis labels and ticks in first column
        if col == 0:
            ax.set_ylabel("Nurse bees [-]")
        else:
            ax.set_yticklabels([])
            ax.set_ylabel("")
        
        ax.set_ylim(0, global_ymax * 1.05)
    
    axs[0, 0].set_xlim(0, 365)
    axs[0, 0].set_xticks(xticks, labels, horizontalalignment="left", fontsize="10")
    
    # Add legend between rows of subplots with larger font size and less spacing
    fig.legend(legend_handles, [h.get_label() for h in legend_handles],
               loc='lower center', ncol=3, frameon=False, borderaxespad=0.,
               fontsize='medium')
    
    fig.tight_layout()
    fig.subplots_adjust(bottom=0.09)  # Reduce space for legend

    plt.savefig(path.join(out_dir, 'NurseRatios' + "." + format), dpi=300, transparent=False)
    plt.close()

def plot_pop4panel(file1, file2, out_dir, format, appday, appdur):
    """
    Create nurse consumption and workload plots.

    Generates a 2x2 panel figure showing nurse bee workload, protein factors,
    pollen intake, and honey intake, comparing two simulation models.

    Parameters
    ----------
    file1 : str
        Path to CSV file with quantile statistics from first simulation model.
    file2 : str
        Path to CSV file with quantile statistics from second simulation model.
    out_dir : str
        Directory where the plot will be saved.
    format : str
        Output image format (e.g., 'png', 'svg', 'pdf').
    appday : int
        Day of pesticide application (0 for no application).
    appdur : int
        Duration of pesticide application in days.

    Notes
    -----
    - Four panels: NurseWorkload, ProteinFactorNurses, Pollen intake, Honey intake
    - Reference lines at 1.0 and 1.5 for workload interpretation
    - Models plotted in navy (model 1) and red (model 2)
    - Application period shaded if appday > 0
    - Panel labels: a, b, c, d
    - Metrics missing from a file are skipped: beecs has no NurseWorkLoad, and its
      nurse intake columns are the static per-worker consumption rates of beecs
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')

    fig, axs = plt.subplots(nrows= 2, ncols=2, sharex=True,  figsize=(12, 5))

    metrics = ["NurseWorkLoad", "ProteinFactorNurses", "NurseMeanPollenIntake", "NurseMeanHoneyIntake" ]
    labels = ["NurseWorkload [-]", "ProteinFactorNurses [-]", "Nurse pollen intake [mg/bee]", "Nurse honey intake [mg/bee]" ]
    text = ["a", "b", "c", "d"]
    
    for i in range(2):
        for j in range(2):
            metric = metrics[i*2+j]
            for data, col, model in [
                (data1, "navy", "beecs"),
                (data2, "red", "Nbeecs"),
            ]:
                if metric + "_Q50" not in data.columns:
                    continue  # e.g. beecs has no NurseWorkLoad
                q10 = data[metrics[i*2+j] + "_Q05"]
                q90 = data[metrics[i*2+j] + "_Q95"]
                q50 = data[metrics[i*2+j] + "_Q50"]

                axs[i][j].plot(data.ticks, q50, c=col, label=model)
                axs[i][j].fill_between(data.ticks, q10, q90, color=col, alpha=0.1)

            ymax = max(data[metric + "_Q95"].max() for data in (data1, data2) if metric + "_Q95" in data.columns)
            axs[i][j].set_ylim(0, 1.05*ymax)
            axs[i][j].set_ylabel(labels[i*2+j],)# fontsize="12")
            if appday > 0:
                axs[i][j].axvspan(appday, appday+appdur, alpha=0.1, color='black', label = 'Application')
            if i+j == 0:
                axs[i][j].hlines(1, -1, 366, linestyle = "--", color = "black",)
                axs[i][j].hlines(1.5, -1, 366, linestyle = "--", color = "black",)
            axs[i][j].text(0.02, 0.87, text[2*i+j], fontsize=12, transform=axs[i][j].transAxes, va='top', weight = 'bold')
    
    dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
    months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
    labels = months
    xticks = [0]
    for i in range(11):
        xticks.append(xticks[-1]+dayspermonth[i])

    axs[0][0].set_xlim(0,365)
    axs[0][0].set_xticks(xticks, labels, horizontalalignment = "right", fontsize="10")

    fig.tight_layout()

    plt.savefig(path.join(out_dir, 'ConsumptionSubplots' + "." + format), dpi = 1200)
    plt.close()

def plot_multiyear(file1, file2, file3, out_dir, format, appday, appdur, multiyear):
    """
    Create multi-year colony dynamics comparison plots.

    Generates a single-panel figure showing colony strength and honey stores
    over multiple years for three different simulation scenarios or model variants.

    Parameters
    ----------
    file1 : str
        Path to CSV file with quantile statistics from first scenario.
    file2 : str
        Path to CSV file with quantile statistics from second scenario.
    file3 : str
        Path to CSV file with quantile statistics from third scenario.
    out_dir : str
        Directory where the plot will be saved.
    format : str
        Output image format (e.g., 'png', 'svg', 'pdf').
    appday : int
        Day of pesticide application (0 for no application).
    appdur : int
        Duration of pesticide application in days.
    multiyear : int
        Number of years to plot.

    Notes
    -----
    - Shows median total population with 90th precentile areas
    - Also shows honey energy stores as dashed lines
    - Three scenarios plotted: navy, red, and olive
    - X-axis shows years, with monthly tick marks for multi-year scenarios
    - Repeated applications shown for years 2 through multiyear
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')
    data3 = pd.read_csv(file3, sep=r'\s*;\s*', engine='python')

    fig, ax = plt.subplots(figsize=(12, 5))
    #lines = ['-', '--']
        
    #CB_color_cycle = ['#377eb8', '#ff7f00', '#4daf4a',
    #              '#f781bf', '#a65628', '#984ea3',
    #              "#505050", '#e41a1c', '#dede00']
    
    for data, col, model in [
        (data1, "navy", "Nbeecs"),
        (data2, "red", "PFNexp"),
        (data3, "olive", "MaxPolRed"),
    ]:
        q10 = data["TotalPop" + "_Q05"]
        q90 = data["TotalPop" + "_Q95"]
        q50 = data["TotalPop" + "_Q50"]

        ax.plot(data.ticks, q50, c=col, label=model)
        ax.fill_between(data.ticks, q10, q90, color=col, alpha=0.1)
        ax.plot(data.ticks, data["HoneyEnergyStore_Q50"], c = col, linestyle = "--" )


    ax.set_xlim(0,365*multiyear)
    ax.set_ylim(0, 1.05*max(max(data1["TotalPop" + "_Q95"]), max(data2["TotalPop" + "_Q95"]), max(data3["TotalPop" + "_Q95"])))
    ax.set_ylabel("Colony strength [-]", fontsize="10")
    ax.set_xlabel("Time [y]", fontsize="10")

    dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
    months = ['F', 'M', 'A', 'M', 'J', 'J', 'A', 'S', 'O', 'N', 'D', 'J']
    labels = months
    xticks = [0]
    for i in range(11):
        xticks.append(xticks[-1]+dayspermonth[i])

    if multiyear > 1:
        xticks = [dayspermonth[0]]
        for i in range(12*multiyear-1):
            xticks.append(xticks[-1]+dayspermonth[i%12])
        labels = multiyear * months
        if appday != 0:
            for i in range(365*2, 365*multiyear, 365):  # exposure starts in year 3 (SpinupPhase = 2)
                ax.axvspan(i+appday, i+appday+appdur, alpha=0.2, color='black', label = 'Application')


    alignment = 'left'

    ax.set_xticks(range(0, 365*multiyear, 365), labels= range(0,multiyear,1), size = 10, )
    ax.set_xticks(xticks, minor=True, )#labels = labels, horizontalalignment = alignment, size = 6)

    fig.tight_layout()

    plt.savefig(path.join(out_dir, 'Multiyear' + "." + format), dpi = 1200)
    plt.close()

SCENARIO_DIR = path.normpath(path.join(path.dirname(path.abspath(__file__)), "..", "scenarios"))

# Pesticide application (day of the year, duration in days) of the scenarios.
# Only used to shade the application period; must match the scenario's main.go.
APPLICATION = {
    "Berlin_dimethoate": (217, 9),
    "Rothamsted_fenoxycarb": (189, 8),
    "Rothamsted_multiyear": (182, 30),
}


def _csv(scenario, name):
    return path.join(SCENARIO_DIR, scenario, name + ".csv")


def _out(scenario):
    return path.join(SCENARIO_DIR, scenario)


def fig_popstructure(fmt):
    plot_popstructure(_csv("Berlin_control", "beecs"), _csv("Berlin_control", "nbeecs"),
                      _out("Berlin_control"), fmt, 0, 0)


def fig_pop4panel(fmt):
    plot_pop4panel(_csv("Berlin_control", "beecs"), _csv("Berlin_control", "nbeecs"),
                   _out("Berlin_control"), fmt, 0, 0)


def fig_nurseratios(fmt):
    plot_NurseRatios(_csv("Berlin_control", "beecs"), _csv("Berlin_control", "nbeecs"),
                     _csv("Rothamsted_control", "beecs"), _csv("Rothamsted_control", "nbeecs"),
                     _out("Berlin_control"), fmt)


def fig_popdose(fmt):
    for scenario in ["Berlin_dimethoate", "Rothamsted_fenoxycarb"]:
        appday, appdur = APPLICATION[scenario]
        plot_popstructure_ETOX(_csv(scenario, "beecs"), _csv(scenario, "nbeecs"),
                               _out(scenario), fmt, appday, appdur)


def fig_popdose_6panel(fmt):
    plot_popstructure_ETOX_6panel(
        _csv("Berlin_dimethoate", "beecs"), _csv("Berlin_dimethoate", "nbeecs"),
        _csv("Rothamsted_fenoxycarb", "beecs"), _csv("Rothamsted_fenoxycarb", "nbeecs"),
        _out("Berlin_dimethoate"), fmt,
        *APPLICATION["Berlin_dimethoate"], *APPLICATION["Rothamsted_fenoxycarb"])


def fig_multiyear(fmt):
    scenario = "Rothamsted_multiyear"
    appday, appdur = APPLICATION[scenario]
    plot_multiyear(_csv(scenario, "nbeecs"), _csv(scenario, "nbeecs_PFNexposed"),
                   _csv(scenario, "nbeecs_MaxPollenRed"), _out(scenario), fmt,
                   appday, appdur, 10)  # 10 = number of years shown

# add more figures here, if you wanted to create different plots. Just make sure that the necessary beecs/nbeecs.csv
# files with the necessary aggregated metrics are present in the scenario you intend to plot.
# You may also need to create new fig_... functions as seen above or adjust these to suit your needs.
FIGURES = { # template list for all plots that are to be created
    "popstructure": (fig_popstructure, "Berlin_control/PopStructure"),
    "pop4panel": (fig_pop4panel, "Berlin_control/ConsumptionSubplots"),
    "nurseratios": (fig_nurseratios, "Berlin_control/NurseRatios (+ Rothamsted_control)"),
    "popdose": (fig_popdose, "Berlin_dimethoate/PopDose, Rothamsted_fenoxycarb/PopDose"),
    "popdose_6panel": (fig_popdose_6panel, "Berlin_dimethoate/PopDose_6panel (+ Rothamsted_fenoxycarb)"),
    "multiyear": (fig_multiyear, "Rothamsted_multiyear/Multiyear"),
}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(
        description="Create the figures of the nbeecs article from aggregated scenario output.",
        epilog="Figures: " + "; ".join(f"{k} -> {v[1]}" for k, v in FIGURES.items()))
    parser.add_argument("figures", nargs="*", metavar="FIGURE",
                        help="figures to create (default: all): " + ", ".join(FIGURES))
    parser.add_argument("--format", default="pdf", choices=["pdf", "png", "svg"],
                        help="output format (default: pdf)")
    args = parser.parse_args()
    unknown = [f for f in args.figures if f not in FIGURES]
    if unknown:
        parser.error(f"unknown figure(s): {', '.join(unknown)}; choose from {', '.join(FIGURES)}")

    for name in args.figures or list(FIGURES):
        print(f"Creating {name} ({FIGURES[name][1]}, {args.format})")
        FIGURES[name][0](args.format)
