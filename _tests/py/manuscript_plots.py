"""
Plot Generation with various preset layouts

This script provides functions to create high-quality plots comparing simulation
outputs from different colony simulation models. It generates various visualization
types including population dynamics, pesticide exposure effects, colony structure,
and multi-year comparisons.

Functions
---------
- plot_PopDose: Population sizes with pesticide dose measurements
- plot_popstructure: Colony population structure over time
- plot_popstructure_ETOX: Population structure with pesticide exposure data
- plot_popstructure_ETOX_reversed: Alternative layout with pesticide data
- plot_ColonyStrengthRelative: Colony strength relative to untreated controls
- plot_NurseRatios: Nurse bee population dynamics and ratios
- plot_BEEHAVElikePopPlot: Population structure similar to original BEEHAVE plot format
- plot_BEEHAVElikePopPlot_Insetaxes: Population plots similar to original BEEHAVE plot with dose inset panels
- plot_popmosaic: Multi-panel nurse consumption and workload plots
- plot_multiyear: Multi-year colony dynamics comparison
"""
from os import path

import numpy as np
import pandas as pd
import matplotlib.pyplot as plt
from mpl_toolkits.axes_grid1.inset_locator import inset_axes
from matplotlib.patches import ConnectionPatch

def plot_PopDose(file1, file2, out_dir, format, appday, appdur):
    """
    Create population plots with pesticide dose measurements for comparison.

    Generates a 3-panel figure showing population dynamics of foragers, in-hive bees,
    and larvae alongside their mean pesticide oral doses. Comparison between two
    simulation models.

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
    - left panels show population counts with 90th percentile values
    - right panels show mean oral doses (dashed lines, converted to ng)
    - Models plotted in navy (BEEHAVE) and red (Nbeecs)
    - Application period shaded in gray
    - Time axis covers one full year (365 days) with month ticks
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')

    fig, axs = plt.subplots(nrows= 3, ncols=1, sharex=True,  figsize=(8, 8))

    metrics = [["TotalForagers", "ETOX_Mean_Dose_Forager_mug"], ["TotalIHbees", "ETOX_Mean_Dose_IHbee_mug"], ["TotalLarvae", "ETOX_Mean_Dose_Larvae_mug"]]
    lab1 = ["Foragers", "IHbees", "Larvae"]
    lab2 = ["Mean Oral Dose [ng/bee]", "Mean Oral Dose [ng/bee]", "Mean Oral Dose [ng/larva]"]
    for j in range(3):
        ax_right = axs[j].twinx()                     
        ax_right.grid(False)       

        for data, col, model in [
                    (data1, "navy", "BEEHAVE"),
                    (data2, "red", "Nbeecs"),
        ]:
            q10 = data[metrics[j][0] + "_Q05"]
            q90 = data[metrics[j][0] + "_Q95"]
            q50 = data[metrics[j][0] + "_Q50"]

            axs[j].plot(data.ticks, q50, c=col, label=model)
            axs[j].fill_between(data.ticks, q10, q90, color=col, alpha=0.1)

            dose_q50 = data[metrics[j][1] + "_Q50"] * 1000
            ax_right.plot(data.ticks, dose_q50,
                          linestyle="--", color=col,
                          label=f"{model} dose")
            

        axs[j].axvspan(appday, appday+appdur, alpha=0.3, color='black', label = 'Application')
        axs[j].set_ylabel(lab1[j])
        ax_right.set_ylabel(lab2[j])

    dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
    months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
    labels = months
    xticks = [0]
    for i in range(11):
        xticks.append(xticks[-1]+dayspermonth[i])

    axs[0].set_xlim(0,365)
    axs[0].set_xticks(xticks, labels, horizontalalignment = "left", fontsize="10")
    fig.tight_layout()

    plt.savefig(path.join(out_dir, 'plot1' + "." + format), dpi=300, transparent=False)
    plt.close()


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

    plt.savefig(path.join(out_dir, 'plot2' + "." + format), dpi=1200, transparent=False)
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

    metrics = ["TotalPop", "PPP in-hive", "TotalForagers", "ETOX_Mean_Dose_Forager_mug", "TotalIHbees", "ETOX_Mean_Dose_IHbee_mug", "TotalLarvae","ETOX_Mean_Dose_Larvae_mug" ]
    lab1 = ["Colony Strength", "PPP in-hive [mg]", "Foragers", "Oral Dose [ng]", "IHbees", "Oral Dose [ng]", "Larvae", "Oral Dose [ng]"]

    adj_scaling = False
    if out_dir == "Nbeecs_testing/Rothamsted2009_fenoxycarb":
        adj_scaling = True
    if adj_scaling:
        left = xticks[6]
        right = xticks[7]
        lab = ["July", ""]
    else:
        left = xticks[7]
        right = xticks[8]
        lab = ["August", ""]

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

def plot_popstructure_ETOX_reversed(file1, file2, out_dir, format, appday, appdur):
    """
    Create population structure plots with reversed layout of pesticide data.

    Similar to plot_popstructure_ETOX but with dose panels on the left side and
    population panels on the right. Alternative layout for manuscript figures.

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
    - Eight panels with dose measurements on left, population on right
    - Opposite layout to plot_popstructure_ETOX for manuscript variety
    - Same data visualization with alternative panel arrangement
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')
    
    fig = plt.figure(figsize=(8, 6))
    gs = fig.add_gridspec(ncols=2, nrows=4, width_ratios=[0.15, 0.9])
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

    metrics = ["PPP in-hive", "TotalPop",  "ETOX_Mean_Dose_Forager_mug", "TotalForagers", "ETOX_Mean_Dose_IHbee_mug", "TotalIHbees", "ETOX_Mean_Dose_Larvae_mug", "TotalLarvae",]
    lab1 = ["PPP in-hive [mg]", "Colony Strength",  "Oral Dose [ng]","Foragers",  "Oral Dose [ng]", "IHbees", "Oral Dose [ng]","Larvae"]

    adj_scaling = False
    if out_dir == "Nbeecs_testing/Rothamsted2009_fenoxycarb":
        adj_scaling = True
    if adj_scaling:
        left = xticks[6]
        right = xticks[7]
        lab = ["July", ""]
    else:
        left = xticks[7]
        right = xticks[8]
        lab = ["August", ""]

    text = ["a1", "a2", "b1", "b2", "c1", "c2", "d1", "d2"]
    for j in range(len(axs)):
        for data, col, model in [
                    (data1, "navy", "BEEHAVE"),
                    (data2, "red", "Nbeecs"),
        ]:
            if j%2 == 1:
                factor = 1
            elif j == 0:
                factor = 0.001
            else:
                factor = 1000 # to convert mug in ng
            q10 = data[metrics[j] + "_Q05"] * factor
            q90 = data[metrics[j] + "_Q95"] * factor
            q50 = data[metrics[j] + "_Q50"] * factor

            axs[j].plot(data.ticks, q50, c=col, label=model)
            axs[j].fill_between(data.ticks, q10, q90, color=col, alpha=0.1)
         
        if j%2 == 1:
            axs[j].set_xlim(0,365)
            axs[j].axvspan(appday, appday + appdur,alpha=0.1, color='black',label='Application')
            axs[j].set_ylim(0, ) 
            axs[j].set_xticks(xticks, labels = "")
            axs[j].set_ylabel(lab1[j])          
            axs[j].yaxis.tick_right()
            axs[j].yaxis.set_label_position("right")
            #axs[j].spines["left"].set_visible(False)
            axs[j].spines["right"].set_visible(True)
            #axs[j].patch.set_edgecolor('black')
            #axs[j].patch.set_linewidth(1.2)
            axs[j].tick_params(axis='y', which='both', direction='out', pad=2)
            axs[j].text(0.02, 0.85, text[int(j)], weight = 'bold', transform=axs[j].transAxes)
        else:
            axs[j].set_xlim([left,right])
            axs[j].set_xticks([left, right], labels = "")

            axs[j].axvspan(appday, appday+appdur, alpha=0.1, color='black', label = 'Application')
            axs[j].set_ylim(0, ) 
            axs[j].set_ylabel(lab1[j])
            axs[j].text(0.7, 0.85, text[j], weight = 'bold', transform=axs[j].transAxes)



    axs[-1].set_xticks(xticks, labels, horizontalalignment = "left",)# fontsize="10")
    axs[-2].set_xticks([left, right], lab, horizontalalignment = "left")

    fig.tight_layout()

    plt.savefig(path.join(out_dir, 'PopDose_reversed' + "." + format), dpi=1200, transparent=False)
    plt.close()

def plot_ColonyStrengthRelative(out_dir, format):
    """
    Create colony strength plots relative to untreated controls.

    Generates a 2-panel figure showing colony strength as percentage of control
    for different pesticide application scenarios, comparing two simulation models.

    Parameters
    ----------
    out_dir : str
        Directory where the plot will be saved.
    format : str
        Output image format (e.g., 'png', 'svg', 'pdf').

    Notes
    -----
    - Panel A: Dimethoate application scenario
    - Panel B: Fenoxycarb application scenario
    - Both panels show treated colony strength as percentage of control
    - Models plotted in navy (BEEHAVE) and red (Nbeecs)
    - Application period shaded in gray
    - Panel labels: A and B
    """
    fig, axs = plt.subplots(nrows= 1, ncols=2, sharey=True,  figsize=(8, 3))

    for i, scenario in enumerate(["default_dimethoate", "Rothamsted2009_fenoxycarb"]):
        if scenario == "default_dimethoate":
            ref = "default_etox"
            appday = 217
            appdur = 9
        else:
            ref = "Rothamsted2009_etox"
            appday = 189
            appdur = 8
        file1control = "Nbeecs_testing/" + ref + "/beecs.csv"
        file1appl = "Nbeecs_testing/" + scenario + "/beecs.csv"
        file2control = "Nbeecs_testing/" + ref + "/new.csv"
        file2appl = "Nbeecs_testing/" + scenario + "/new.csv"
        data1Control = pd.read_csv(file1control, sep=r'\s*;\s*', engine='python')
        data1Application = pd.read_csv(file1appl, sep=r'\s*;\s*', engine='python')
        data2Control = pd.read_csv(file2control, sep=r'\s*;\s*', engine='python')
        data2Application = pd.read_csv(file2appl, sep=r'\s*;\s*', engine='python')
        data1 = [data1Control, data1Application]
        data2 = [data2Control, data2Application]


        metrics = ["TotalPop", ]
        lab1 = "Colony Strength [%] of control"
        for data, col, model in [
                        (data1, "navy", "BEEHAVE"),
                        (data2, "red", "Nbeecs"),
        ]:
            q50 = data[1][metrics[0] + "_Q50"]/data[0][metrics[0] + "_Q50"] * 100

            axs[i].plot(data[0].ticks, q50, c=col, label=model)   

        axs[i].axvspan(appday, appday+appdur, alpha=0.3, color='black', label = 'Application')
        axs[0].set_ylabel(lab1)
        axs[i].set_ylim(0, None)

        dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
        months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
        labels = months
        xticks = [0]
        for j in range(11):
            xticks.append(xticks[-1]+dayspermonth[j])

        axs[i].set_xlim(0,365)
        axs[i].set_xticks(xticks, labels, horizontalalignment = "left", fontsize="10")
        text = "A"
        if scenario == "Rothamsted2009_fenoxycarb":
            text = "B"
        axs[i].text(0.9, 0.95, text, weight = 'bold', transform=axs[i].transAxes)

    fig.tight_layout()

    plt.savefig(path.join(out_dir, 'plot6' + "." + format), dpi=300, transparent=False)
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
    axs[0, 0].set_title("based on beecs data", weight='bold')
    axs[0, 1].set_title("based on Nbeecs data/simulations", weight='bold')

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

    plt.savefig(path.join(out_dir, 'NurseRatios1' + "." + format), dpi=300, transparent=False)
    plt.close()


def plot_BEEHAVElikePopPlot(file1, file2, out_dir, format, appday, appdur):
    """
    Create population plots similar to reference model format.

    Generates a 2-panel figure showing comprehensive population structure with
    caste-specific dynamics, comparing two simulation models in a layout similar
    to a reference simulation framework.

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
    - Upper panel: First model, lower panel: Second model
    - Seven castes shown: Adults, Foragers, IHbees, Pupae, Larvae, Eggs, Brood
    - Central legend area with horizontal layout
    - Application period shaded in gray
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')

    fig = plt.figure(figsize=(8, 6))
        
    gs = fig.add_gridspec(nrows=3, ncols=1,
                          height_ratios=[1, 0.1, 1],
                          )          

    ax_top    = fig.add_subplot(gs[0, 0])   
    ax_legend = fig.add_subplot(gs[1, 0])   
    ax_bot    = fig.add_subplot(gs[2, 0])   

    ax_legend.axis('off')


    CB_color_cycle = ["#174163", "#df7103", "#45AA41",
                  '#f781bf', "#81431e", '#984ea3',
                  "#000000", '#e41a1c', '#dede00']

    plot_cfg = [
        (data1, ax_top, "BEEHAVE"),
        (data2, ax_bot, "nbeecs")
    ]

    legend_handles = None
    legend_labels  = None

    ylim = 0.

    for data, ax, model in plot_cfg:
        h1 = ax.plot(data.ticks, data['TotalAdults_Q50'],
                     c=CB_color_cycle[6], label='Adults')[0]
        h2 = ax.plot(data.ticks, data['TotalForagers_Q50'],
                     c=CB_color_cycle[2], label='Foragers')[0]
        h3 = ax.plot(data.ticks, data['TotalIHbees_Q50'],
                     c=CB_color_cycle[1], label='IHbees')[0]
        h4 = ax.plot(data.ticks, data['TotalPupae_Q50'],
                     c=CB_color_cycle[4], label='Pupae')[0]
        h5 = ax.plot(data.ticks, data['TotalLarvae_Q50'],
                     c=CB_color_cycle[8], label='Larvae')[0]
        h6 = ax.plot(data.ticks, data['TotalEggs_Q50'],
                     c=CB_color_cycle[0], label='Eggs')[0]
        h7 = ax.plot(data.ticks, data['TotalBrood_Q50'],
                     c=CB_color_cycle[5], label='Brood')[0]

        if legend_handles is None:
            legend_handles = [h1, h2, h3, h4, h5, h6, h7]

        ax.text(0.03, 0.9, model, weight = 'bold', transform=ax.transAxes)

        ax.axvspan(appday, appday + appdur,
                   alpha=0.3, color='black',
                   label='Application')

        ylim = max(ylim, max(data['TotalAdults_Q50'])*1.05)
        #ax.set_ylabel("Individuals [-]", fontsize=12)
        ax.set_ylim(0, ylim)

    dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
    months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

    xticks = [0]
    for d in dayspermonth[:-1]:          
        xticks.append(xticks[-1] + d)
    
    ax_bot.set_xlim(0, 365)
    ax_bot.set_xticks(xticks, months,
                       horizontalalignment='left')
    
    ax_top.set_xlim(0, 365)
    ax_top.set_xticks(xticks, labels= ())
    
    legend_labels = [txt.get_label() for txt in legend_handles]
    fig.legend(legend_handles, legend_labels,
            loc='center',
            ncol=7,                     
            frameon=False,
            fontsize='small',
            borderaxespad=0.)
    
    fig.tight_layout(rect=[0, 0, 1, 1])
    plt.savefig(path.join(out_dir, 'plot3' + "." + format), dpi=1200, transparent=False)
    plt.close(fig)

def plot_BEEHAVElikePopPlot_Insetaxes(file1, file2, out_dir, format, appday, appdur):
    """
    Create population plots with inset dose panels.

    Similar to plot_BEEHAVElikePopPlot but adds inset panels showing pesticide
    oral dose measurements for foragers, in-hive bees, and larvae during the
    application period.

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
    - Two main panels showing population structure for each model
    - Inset panels in upper right corner show oral doses during application period
    - Dose panels aligned with main time axis using connection patches
    - Inset shows Forager, IHbee, and Larvae oral doses (ng)
    - Y-axis on inset positioned on right side
    - Adapted time window for different scenarios (July/August)
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')

    adj_scaling = False
    if out_dir == "Nbeecs_testing/Rothamsted2009_fenoxycarb":
        adj_scaling = True

    fig = plt.figure(figsize=(8, 6))
        
    gs = fig.add_gridspec(nrows=3, ncols=1,
                          height_ratios=[1, 0.05, 1],
                          )          

    ax_top    = fig.add_subplot(gs[0, 0])   
    ax_legend = fig.add_subplot(gs[1, 0])   
    ax_bot    = fig.add_subplot(gs[2, 0])   

    ax_legend.axis('off')

    dayspermonth = [31,28,31,30,31,30,31,31,30,31,30,31]
    months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
    xticks = [0]
    for d in dayspermonth[:-1]:          
        xticks.append(xticks[-1] + d)


    CB_color_cycle = ["#174163", "#df7103", "#45AA41",
                  '#f781bf', "#81431e", '#984ea3',
                  "#000000", '#e41a1c', '#dede00']

    plot_cfg = [
        (data1, ax_top, "BEEHAVE"),
        (data2, ax_bot, "nbeecs")
    ]

    legend_handles = None
    legend_labels  = None

    for data, ax, model in plot_cfg:
        h1 = ax.plot(data.ticks, data['TotalAdults_Q50'],
                     c=CB_color_cycle[6], label='Adults')[0]
        h2 = ax.plot(data.ticks, data['TotalForagers_Q50'],
                     c=CB_color_cycle[2], label='Foragers')[0]
        h3 = ax.plot(data.ticks, data['TotalIHbees_Q50'],
                     c=CB_color_cycle[1], label='IHbees')[0]
        h4 = ax.plot(data.ticks, data['TotalPupae_Q50'],
                     c=CB_color_cycle[4], label='Pupae')[0]
        h5 = ax.plot(data.ticks, data['TotalLarvae_Q50'],
                     c=CB_color_cycle[8], label='Larvae')[0]
        h6 = ax.plot(data.ticks, data['TotalEggs_Q50'],
                     c=CB_color_cycle[0], label='Eggs')[0]
        h7 = ax.plot(data.ticks, data['TotalBrood_Q50'],
                     c=CB_color_cycle[5], label='Brood')[0]
        
        ax.text(0.03, 0.9, model, weight = 'bold', transform=ax.transAxes)

        if legend_handles is None:
            legend_handles = [h1, h2, h3, h5, h4, h6, h7,]

        ax.axvspan(appday, appday + appdur,
                   alpha=0.3, color='black',
                   label='Application')

        ax.set_ylabel("Individuals [-]", fontsize=12)
        if adj_scaling:# and model == "nbeecs":
            ax.set_ylim(0, 30000)
        else:
            ax.set_ylim(0, None)



        inset = inset_axes(ax,
                           width="30%",   
                           height="40%",  
                           loc='upper right',
                           borderpad=0)   

        if adj_scaling:
            left = xticks[6]
            right = xticks[7]
        else:
            left = xticks[7]
            right = xticks[8]

        inset.set_xlim([left, right])
        #inset.set_xticks([xticks[7], xticks[8]], ["August", ""], horizontalalignment= "left")          
        inset.set_xticks([left, right], ["",""])

        for metric, col in [("ETOX_Mean_Dose_Forager_mug_Q50", CB_color_cycle[2]),
                            ("ETOX_Mean_Dose_IHbee_mug_Q50", CB_color_cycle[1]), 
                            ("ETOX_Mean_Dose_Larvae_mug_Q50", CB_color_cycle[8])]:

            inset.plot(data.ticks, data[metric]*1000,
                        color=col, linewidth=1., linestyle = "--",
                        label=metric.replace("_Q50", ""))
            
            inset.axvspan(appday, appday + appdur,
                   alpha=0.1, color='black',
                   label='Application')
            
        inset.set_ylim(0, ) 
        inset.set_ylabel("Oral Dose [ng]")          
        inset.yaxis.tick_right()
        inset.yaxis.set_label_position("right")
        inset.spines["left"].set_visible(False)
        inset.spines["right"].set_visible(True)
        inset.patch.set_edgecolor('black')
        inset.patch.set_linewidth(1.2)
        inset.tick_params(axis='y', which='both', direction='out', pad=2)

        conn_left = ConnectionPatch(
            xyA=(left, 0),               
            coordsA=inset.transData,
            xyB=(left, 0),               
            coordsB=ax.transData,
            linewidth=0.6,                 
            color='black',
            linestyle=':')

        conn_right = ConnectionPatch(
            xyA=(right, 0),
            coordsA=inset.transData,
            xyB=(right, 0),
            coordsB=ax.transData,
            linewidth=0.6,
            color='black',
            linestyle=':')

        fig.add_artist(conn_left)
        fig.add_artist(conn_right)


    ax_bot.set_xlim(0, 365)
    ax_bot.set_xticks(xticks, months,
                       horizontalalignment='left')
    
    ax_top.set_xlim(0, 365)
    ax_top.set_xticks(xticks, labels= ())
    
    legend_labels = [txt.get_label() for txt in legend_handles]
    fig.legend(legend_handles, legend_labels,
            loc='center',
            ncol=8,                     
            frameon=False,
            fontsize='small',
            borderaxespad=0.)
    
    fig.tight_layout(rect=[0, 0, 0.95, 1])
    plt.savefig(path.join(out_dir, 'plot4' + "." + format), dpi=300, transparent=False)
    plt.close(fig)

def plot_popmosaic(file1, file2, out_dir, format, appday, appdur):
    """
    Create nurse consumption and workload mosaic plots.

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
    """
    data1 = pd.read_csv(file1, sep=r'\s*;\s*', engine='python')
    data2 = pd.read_csv(file2, sep=r'\s*;\s*', engine='python')

    fig, axs = plt.subplots(nrows= 2, ncols=2, sharex=True,  figsize=(12, 5))

    metrics = ["NurseWorkLoad", "ProteinFactorNurses", "NurseMeanPollenIntake", "NurseMeanHoneyIntake" ]
    labels = ["NurseWorkload [-]", "ProteinFactorNurses [-]", "Nurse pollen intake [mg/bee]", "Nurse honey intake [mg/bee]" ]
    text = ["a", "b", "c", "d"]
    
    for i in range(2):
        for j in range(2):
            for data, col, model in [
                (data1, "navy", "beecs"),
                (data2, "red", "Nbeecs"),
            ]:
                q10 = data[metrics[i*2+j] + "_Q05"]
                q90 = data[metrics[i*2+j] + "_Q95"]
                q50 = data[metrics[i*2+j] + "_Q50"]

                axs[i][j].plot(data.ticks, q50, c=col, label=model)
                axs[i][j].fill_between(data.ticks, q10, q90, color=col, alpha=0.1)

            axs[i][j].set_ylim(0, 1.05*max(max(data1[metrics[i*2+j]+"_Q95"]), max(data2[metrics[i*2+j]+"_Q95"])))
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
            for i in range(365*2, 365*multiyear, 365):
                ax.axvspan(i+appday, i+appday+appdur, alpha=0.2, color='black', label = 'Application')


    alignment = 'left'

    ax.set_xticks(range(0, 365*multiyear, 365), labels= range(0,multiyear,1), size = 10, )
    ax.set_xticks(xticks, minor=True, )#labels = labels, horizontalalignment = alignment, size = 6)

    fig.tight_layout()

    plt.savefig(path.join(out_dir, 'plot5' + "." + format), dpi = 1200)
    plt.close()


if __name__ == "__main__":
    ### change test folder and day of application manually here, applicationday is only relevant for 
    ### adding a visual indicator in plots, does not change anything regarding the results
    appdays = {"default_Nbeecs" : 0,  # appday = 0 for no application
            "default_dimethoate": 217, 
            "Rothamsted2009_fenoxycarb": 189, 
            "Rothamsted2009_multiyear" : 189,
    }
    multiyear_app = {"default_Nbeecs" : 1,  
            "default_dimethoate": 1, 
            "Rothamsted2009_fenoxycarb": 1, 
            "Rothamsted2009_multiyear" : 5,
    }
    appdur = {"default_Nbeecs" : 0,  
            "default_dimethoate": 9, 
            "Rothamsted2009_fenoxycarb": 8, 
            "Rothamsted2009_multiyear" : 10,
    }

    testfolders = ["default", "default_dimethoate", "Rothamsted2009_fenoxycarb", "Rothamsted2009_multiyear"]

    folder = testfolders[0]
    fileformats = ["svg", "png", "pdf"]
    format = fileformats[-1]
    
    SublethalPlot = False

    if SublethalPlot:
        folder = testfolders[-1]
        plot_multiyear(
            "Nbeecs_testing/" + folder + "/nbeecs.csv",
            "Nbeecs_testing/" + folder + "/nbeecsHG.csv",
            "Nbeecs_testing/" + folder + "/nbeecsHGFood.csv",
            "Nbeecs_testing/" + folder ,
            format,
            appdays[folder],
            appdur[folder],
            multiyear_app[folder],
        )
    else:
        plot_NurseRatios(
                    "Nbeecs_testing/" + "default_beecs" + "/beecs.csv",
                    "Nbeecs_testing/" + "default_beecs" + "/old.csv",
                    "Nbeecs_testing/" + "Rothamsted2009_beecs" + "/beecs.csv",
                    "Nbeecs_testing/" + "Rothamsted2009_beecs" + "/old.csv",
                    "Nbeecs_testing/" + "default_beecs" ,
                    format,
                    )
        """
        plot_PopDose(
                    "Nbeecs_testing/" + folder + "/beecs.csv",
                    "Nbeecs_testing/" + folder + "/new.csv",
                    "Nbeecs_testing/" + folder ,
                    format,
                    appdays[folder],
                    appdur[folder],
        )
        plot_popstructure(
                    "Nbeecs_testing/" + folder + "/beecs.csv",
                    "Nbeecs_testing/" + folder + "/new.csv",
                    "Nbeecs_testing/" + folder ,
                    format,
                    appdays[folder],
                    appdur[folder],
        )
        
        plot_popstructure_ETOX(
                    "Nbeecs_testing/" + folder + "/beecs.csv",
                    "Nbeecs_testing/" + folder + "/new.csv",
                    "Nbeecs_testing/" + folder ,
                    format,
                    appdays[folder],
                    appdur[folder],
        )
        plot_popstructure_ETOX_reversed(
                    "Nbeecs_testing/" + folder + "/beecs.csv",
                    "Nbeecs_testing/" + folder + "/new.csv",
                    "Nbeecs_testing/" + folder ,
                    format,
                    appdays[folder],
                    appdur[folder],
        )
        plot_popmosaic(
                    "Nbeecs_testing/" + folder + "/beecs.csv",
                    "Nbeecs_testing/" + folder + "/new.csv",
                    "Nbeecs_testing/" + folder ,
                    format,
                    appdays[folder],
                    appdur[folder],
        )
        
        plot_BEEHAVElikePopPlot(
                    "Nbeecs_testing/" + folder + "/beecs.csv",
                    "Nbeecs_testing/" + folder + "/new.csv",
                    "Nbeecs_testing/" + folder ,
                    format,
                    appdays[folder],
                    appdur[folder],
        )
        
        plot_BEEHAVElikePopPlot_Insetaxes(
                    "Nbeecs_testing/" + folder + "/beecs.csv",
                    "Nbeecs_testing/" + folder + "/new.csv",
                    "Nbeecs_testing/" + folder ,
                    format,
                    appdays[folder],
                    appdur[folder],
        )
        if folder == "default_dimethoate":
            ref = "default_etox"
        else:
            ref = "Rothamsted2009_etox"
        plot_ColonyStrengthRelative(
                    "Nbeecs_testing/" + folder ,
                    format,
        )"""


