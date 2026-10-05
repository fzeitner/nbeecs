"""
Quantile Plot Generation for Simulation Results Comparison

This module provides functionality to generate comparative plots of quantile
statistics from two different simulation model outputs. It creates time series
plots showing median values with confidence intervals for each measured variable,
allowing visual comparison between two simulation approaches.

The module is useful for comparing output from different simulation implementations
or validating one implementation against another.
"""



from os import path

import matplotlib.pyplot as plt
import pandas as pd


def plot_quantiles(netlogo_file, beecs_file, out_dir, format):
    """
    Generate quantile comparison plots for all variables in simulation results.

    This function reads quantile statistics from two different simulation outputs
    and creates comparison plots for each measured variable. Each plot shows the
    median (Q50) with a shaded region representing the 90% confidence interval
    (Q5 to Q95).

    Parameters
    ----------
    netlogo_file : str
        Path to CSV file containing quantile statistics from the first simulation
        model (typically named after an alternative simulation framework).
    beecs_file : str
        Path to CSV file containing quantile statistics from the second simulation
        model (the primary simulation framework).
    out_dir : str
        Directory where generated plot images will be saved.
    format : str
        Image file format for the output plots (e.g., 'png', 'svg', 'pdf').
    """
    data_beehave = pd.read_csv(netlogo_file, delimiter=";")
    data_beecs = pd.read_csv(beecs_file, delimiter=";")

    columns = list(data_beehave.columns)[1:]
    columns = pd.unique(pd.Series(c[:-4] for c in columns))
    quantiles = [
        ("Q05", 5),
        ("Q10", 10),
        ("Q25", 25),
        ("Q50", 50),
        ("Q75", 75),
        ("Q90", 90),
        ("Q95", 95),
    ]

    for col in columns:
        plot_column(
            data_beehave,
            data_beecs,
            col,
            quantiles,
            path.join(out_dir, col + "." + format),
        )


def plot_column(data_beehave, data_beecs, column, quantiles, image_file):
    """
    Create a comparison plot for a single variable from two simulation models.

    This function generates a time series plot comparing the quantile statistics
    of a single variable from two different simulation outputs. The plot shows
    median values with 90% confidence intervals.

    Parameters
    ----------
    data_beehave : pandas.DataFrame
        DataFrame containing quantile statistics from the first simulation model.
    data_beecs : pandas.DataFrame
        DataFrame containing quantile statistics from the second simulation model.
    column : str
        Name of the variable to plot (without quantile suffix).
    quantiles : list of tuple
        List of (quantile_name, percentile) tuples defining available quantiles.
    image_file : str
        Path where the generated plot image will be saved.
    """
    median_col = quantiles[len(quantiles) // 2][0]

    fig, ax = plt.subplots(figsize=(10, 4))
    for data, col, model in [
        (data_beehave, "red", "BEEHAVE"),
        (data_beecs, "blue", "beecs"),
    ]:
        q50 = data[column + "_Q50"]
        q10 = data[column + "_Q05"]
        q90 = data[column + "_Q95"]

        ax.plot(data.ticks, q50, c=col, label=model)
        ax.fill_between(data.ticks, q10, q90, color=col, alpha=0.1)

    ax.set_title(column)
    ax.set_xlabel("time [d]", fontsize="12")
    ax.legend()
    fig.tight_layout()

    plt.savefig(image_file)
    plt.close()


if __name__ == "__main__":
    plot_quantiles(
        "_tests/defaultEtox/beehave.csv",
        "_tests/defaultEtox/beecs.csv",
        "_tests/defaultEtox",
        "png",
        #"svg",
    )
