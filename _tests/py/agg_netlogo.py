"""
Aggregation of individual simulation runs for BEEHAVE/NetLogo output formats

This aggregates simulation results from a single
CSV file containing multiple simulation runs into quantile statistics. It computes
quantiles (Q5, Q10, Q25, Q50, Q75, Q90, Q95) for each measured variable across all
runs at each time step.

The module is designed to work with CSV files exported from NetLogo/BEEHAVE/_ecotox 
format that includes multiple runs in a single file with a header section.
"""
import numpy as np
import pandas as pd


def agg_netlogo(file, out_file):
    """
    Aggregate simulation results from a single CSV file into quantile statistics.

    This function reads a CSV file containing multiple simulation runs and calculates
    quantile statistics (Q5, Q10, Q25, Q50, Q75, Q90, Q95) for each measured
    variable at each time step across all runs.

    Parameters
    ----------
    file : str
        Path to the input CSV file containing multiple simulation runs.
    out_file : str
        Path where the aggregated results will be saved as a CSV file.

    Notes
    -----
    - Input file must be a CSV file with comma delimiter (,)
    - Input file must have a 6-line header that will be skipped
    - The file must contain a column 'RAND_SEED' indicating the simulation run
    - The file must contain a column 'ticks' representing time steps
    - Data columns start from column index 7 (after 6 header lines and metadata columns)
    - Quantiles are calculated across all simulation runs at each time step

    Output Format
    ------------
    The output CSV file contains:
    - ticks: time step values
    - For each input variable: variable_Q05, variable_Q10, variable_Q25,
      variable_Q50, variable_Q75, variable_Q90, variable_Q95
    - Delimiter: semicolon (;)
    - No index column
    """
    data = pd.read_csv(file, delimiter=",", header=6)

    runs = pd.unique(data.RAND_SEED)
    runs.sort()
    ticks = pd.unique(data.ticks)
    ticks.sort()

    columns = list(data.columns)[7:]

    out = pd.DataFrame(data={"ticks": ticks}, index=ticks)

    for column in columns:
        cols = [
            column + "_Q05",
            column + "_Q10",
            column + "_Q25",
            column + "_Q50",
            column + "_Q75",
            column + "_Q90",
            column + "_Q95",
        ]
        for col in cols:
            out[col] = 0.
        for tick in ticks:
            values = data[column][data.ticks == tick]
            q = np.quantile(values, [0.05, 0.1, 0.25, 0.5, 0.75, 0.9, 0.95])
            out.loc[tick, cols] = q
        out = out.copy()      # to keep df from becoming highly fragmented/stop the pd warning

    out.to_csv(out_file, sep=";", index=False)


if __name__ == "__main__":
    agg_netlogo("_tests/defaultEtox/out/netlogo.csv", "_tests/defaultEtox/beehave.csv")
