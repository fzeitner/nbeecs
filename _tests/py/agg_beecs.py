"""
Aggregation of a variable number of beecs model runs based on CSV output files.

This script aggregates simulation results from multiple
CSV files into quantile statistics. The output folders of the simulation runs
are scanned for CSV files, which are grouped into aggregation sets based on
their names: all files named '<name>-<number>.csv' form one set, which is
aggregated into '<name>.csv' (same name, without the run number). For each
measured variable, quantiles (Q5, Q10, Q25, Q50, Q75, Q90, Q95) are computed
across all runs of a set. The single NetLogo export file 'netlogo.csv' is
excluded from aggregation.

The module is designed to work with CSV files exported from a version of beecs
that tracks various colony metrics over time.
"""
import glob
import re
from os import path

import numpy as np
import pandas as pd


def scan_agg_sets(out_dir):
    """
    Scan a folder for simulation run files and build aggregation sets.

    All CSV files in out_dir are located with glob. Run files must be named
    '<name>-<number>.csv', one file per simulation run (e.g.
    'beecs-0042.csv'). Files sharing the same '<name>' are grouped into one
    aggregation set, which is aggregated into '<name>.csv' (same name,
    without the run number).

    Parameters
    ----------
    out_dir : str
        Folder containing the run CSV files, e.g. "<folder>/Out".

    Returns
    -------
    dict
        Mapping of set name -> (sorted list of run files, name of the
        aggregated output file). Files without a trailing run number (e.g.
        already aggregated CSVs) and the NetLogo export 'netlogo.csv' are
        ignored.

    Notes
    -----
    - Sets are created for whatever run files are found; the number of files
      per set may differ between sets (e.g. for incomplete batches)
    - Run numbers are zero-padded by the simulation runs ('%04d'), so sorting
      the files alphabetically corresponds to sorting them by run number
    - The NetLogo export 'netlogo.csv' (a single file written by the model,
      without a run number) is explicitly excluded from aggregation
    """
    # Single file that must never be aggregated; excluded case-insensitively,
    # as it may appear in an Out folder during the model workflow.
    excluded = ("netlogo",)

    sets = {}
    for file in sorted(glob.glob(path.join(out_dir, "*.csv"))):
        stem = path.splitext(path.basename(file))[0]
        name = re.sub(r"[-_]?\d+$", "", stem)
        if name.casefold() in excluded:
            continue
        if not name or name == stem:
            # No trailing run number -> not a run file; ignore it
            continue
        files, _ = sets.setdefault(name, ([], name + ".csv"))
        files.append(file)
    return sets


def agg_beecs(files, out_file):
    """
    Aggregate simulation results from multiple CSV files into quantile statistics.

    This function reads the given CSV files, combines them across different
    simulation runs, and calculates quantile statistics (Q5, Q10, Q25, Q50,
    Q75, Q90, Q95) for each measured variable at each time step.

    Parameters
    ----------
    files : list of str
        Paths of the input CSV files, one file per simulation run, e.g. as
        returned by scan_agg_sets(). Files are aggregated in sorted order.
    out_file : str
        Path where the aggregated results will be saved as a CSV file.

    Raises
    ------
    ValueError
        If no input files are given, or if an input file does not contain
        the required 't' column.

    Notes
    -----
    - Input files must be CSV files with semicolon (;) delimiter
    - Input files must contain a column named 't' representing time steps
    - Runs are numbered consecutively (0, 1, ...) in sorted order of the files
    - The 't' column is renamed to 'ticks' in the output -> compatibility to NetLogo
    - A 'run' column is added to track which simulation run each row came from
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
    files = sorted(files)
    if not files:
        raise ValueError("No input files given")

    runs = []
    for idx, file in enumerate(files):
        run = pd.read_csv(file, delimiter=";")
        if "t" not in run.columns:
            raise ValueError(f"File '{file}' does not contain a 't' column")
        run = run.rename(columns={"t": "ticks"})
        run.insert(1, "run", idx)
        runs.append(run)

    data = pd.concat(runs)

    runs = pd.unique(data.run)
    runs.sort()
    ticks = pd.unique(data.ticks)
    ticks.sort()

    columns = list(data.columns)[2:]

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
    base_dir = "_tests/Nbeecs_testing"

    folders = [
        "default_dimethoate",
        "default_Nbeecs",
        "Rothamsted2009_fenoxycarb",
        "Rothamsted2009_multiyear",
        "Rothamsted2009",
    ]

    # Aggregation sets are discovered automatically: the Out folder of each
    # scenario is scanned for run files '<name>-<number>.csv'. All files with
    # the same '<name>' form one set, aggregated into '<name>.csv' (written
    # to the scenario folder).
    # Restrict aggregation to certain sets by listing their names here
    # (None = aggregate all sets found).
    #selected = None
    selected = ["beecs", "nbeecs"]

    agg_all = False
    fol = folders[1]

    to_process = folders if agg_all else [fol]

    # Scan the Out folder(s) and aggregate the run sets found there.
    for folder in to_process:
        out_dir = path.join(base_dir, folder, "Out")
        agg_sets = scan_agg_sets(out_dir)
        if not agg_sets:
            print(f"No run files found in '{out_dir}' -> skipped")
            continue
        names = (
            list(agg_sets)
            if selected is None
            else [name for name in selected if name in agg_sets]
        )
        for name in names:
            files, out_name = agg_sets[name]
            out_file = path.join(base_dir, folder, out_name)
            print(f"Aggregating {len(files)} '{name}' runs of '{folder}' -> {out_file}")
            agg_beecs(files, out_file)
