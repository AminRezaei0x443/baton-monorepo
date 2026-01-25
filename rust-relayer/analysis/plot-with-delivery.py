import os
from math import sqrt
from statistics import mean, stdev

import pandas as pd
import matplotlib.pyplot as plt
from matplotlib.ticker import LogLocator, LogFormatter
from cycler import cycler

REP_DIR = "/Volumes/Workspace/xRoute/multihop-benchmark/flood-reports"
Z95 = 1.96  # 95% confidence using normal approx
# Heuristic to flag unstable/crashed runs when acked << included
# Interpret as: minimum acceptable delivery ratio (acked/included)
CRASH_DISPARITY_FACTOR = float(os.environ.get("CRASH_DISPARITY_FACTOR", "0.8"))
CRASH_FLATLINE = os.environ.get("CRASH_FLATLINE", "0") in ("1", "true", "True")


def list_reports(rep_dir: str):
    for f in os.listdir(rep_dir):
        if f.endswith(".csv"):
            yield f


def parse_meta(filename: str):
    name = filename.replace(".csv", "").replace("ibc_flood_log_", "").strip()
    parts = name.split("_")
    # Skip xr-bucketed builder files if present
    if "xr" in parts and "b" in parts:
        return None
    relayers = parts[0]
    mapper = {
        "ntpxr": "2-cooperating-rust-relayers",
        "pxr": "1-rust-relayer",
        "1r": "1-go-relayer",
        "2r": "2-go-relayers",
    }
    if relayers not in mapper:
        return None
    relayers = mapper[relayers]
    rate = int(parts[1].replace("e", ""))
    run = int(parts[-1]) if len(parts) >= 3 and parts[-1].isdigit() else 0
    return {
        "relayers": relayers,
        "rate": rate,
        "run": run,
        "file": filename,
    }


def compute_metrics(df: pd.DataFrame):
    acks = df[df["event"] == "ack"]
    inc = df[df["event"] == "included"]
    ack_n = len(acks)
    inc_n = len(inc)
    # Compute delivery ratio first so it is always available
    delivery_ratio = ack_n / max(inc_n, 1)
    # Base crash conditions: missing data or non-positive interval
    if ack_n == 0 or inc_n == 0:
        return {
            "tps": None,
            "crash": True,
            "ack_n": ack_n,
            "inc_n": inc_n,
            "delivery": delivery_ratio,
        }
    diff_ms = acks.block_time_ms.max() - inc.block_time_ms.min()
    # diff_ms = acks.block_time_ms.max() - inc.block_time_ms.max()
    # diff_ms = acks.block_time_ms.max() - inc.block_time_ms.max()
    if pd.isna(diff_ms) or diff_ms <= 0:
        return {
            "tps": None,
            "crash": True,
            "ack_n": ack_n,
            "inc_n": inc_n,
            "delivery": delivery_ratio,
        }
    # Heuristic crash: acked << included => low delivery ratio
    if delivery_ratio <= CRASH_DISPARITY_FACTOR:
        return {
            "tps": None,
            "crash": True,
            "ack_n": ack_n,
            "inc_n": inc_n,
            "delivery": delivery_ratio,
        }
    # Otherwise compute tps
    latency_s = diff_ms / 1000
    # tps = ack_n / latency_s if latency_s > 0 else None
    tps = inc_n / latency_s if latency_s > 0 else None
    return {
        "tps": tps,
        "crash": False,
        "ack_n": ack_n,
        "inc_n": inc_n,
        "delivery": delivery_ratio,
    }


def aggregate_by_relayer_rate(items):
    # Structure: { relayers: { rate: {"tps": [..], "delivery": [..], "crash_runs": int, "runs": int} } }
    agg = {}
    for it in items:
        rel = it["relayers"]
        rate = it["rate"]
        bucket = agg.setdefault(rel, {}).setdefault(
            rate, {"tps": [], "delivery": [], "crash_runs": 0, "runs": 0}
        )
        bucket["runs"] += 1
        if it.get("crash"):
            bucket["crash_runs"] += 1
        else:
            bucket["tps"].append(it["tps"])
        # Always collect delivery ratio to show reliability even on crash
        if "delivery" in it and it["delivery"] is not None:
            bucket["delivery"].append(it["delivery"])
    return agg


def ci95(values):
    n = len(values)
    if n <= 1:
        m = values[0]
        return m, 0.0
    m = mean(values)
    s = stdev(values)  # sample stdev (n-1)
    hw = Z95 * (s / sqrt(n))
    return m, hw


def main():
    # Publication-style aesthetics
    plt.rcParams.update(
        {
            "figure.dpi": 300,
            "savefig.dpi": 300,
            "figure.figsize": (
                6.0,
                3.5,
            ),  # width x height in inches (single-column friendly)
            "font.family": "serif",
            "font.serif": ["Times New Roman", "Times", "DejaVu Serif", "Nimbus Roman"],
            "mathtext.fontset": "stix",
            "axes.titlesize": 12,
            "axes.labelsize": 12,
            "xtick.labelsize": 10,
            "ytick.labelsize": 10,
            "legend.fontsize": 10,
            "axes.linewidth": 0.8,
            "lines.linewidth": 2.0,
            "lines.markersize": 6,
            "pdf.fonttype": 42,  # embed fonts in PDF
            "ps.fonttype": 42,
        }
    )

    # Vibrant color palette (ColorBrewer Set1), falls back to tab20 if needed
    set1 = plt.get_cmap("Set1")
    palette = [set1(i) for i in range(9)]
    markers = ["o", "s", "^", "D", "v", "P", "X", "h", "*", "8"]
    plt.rcParams["axes.prop_cycle"] = cycler(color=palette)

    files = []
    for f in list_reports(REP_DIR):
        meta = parse_meta(f)
        if not meta:
            continue
        files.append(meta)

    # Compute per-file metrics
    items = []
    for m in files:
        df = pd.read_csv(os.path.join(REP_DIR, m["file"]))
        met = compute_metrics(df)
        print({"file": m["file"], **met})
        items.append({**m, **met})

    # Aggregate by relayers/rate
    agg = aggregate_by_relayer_rate(items)

    # Create two-panel figure: top TPS, bottom delivery squares
    series_keys = list(agg.keys())
    n_series = len(series_keys)
    series_thresh = {}
    fig, (ax1, ax2) = plt.subplots(
        nrows=2, ncols=1, sharex=True, height_ratios=[2.6, 0.8], figsize=(6.0, 4.2)
    )

    # Plot per-relayer mean +/- 95% CI across runs (top)
    for idx, (relayers, by_rate) in enumerate(agg.items()):
        # Determine crash threshold: first rate where any run crashed
        sorted_rates = sorted(by_rate.keys())
        crash_threshold = None
        for r in sorted_rates:
            if by_rate[r]["crash_runs"] > 0:
                crash_threshold = r
                break
        series_thresh[relayers] = crash_threshold

        # Prepare series under crash threshold (strictly < threshold)
        plot_rates = [
            r for r in sorted_rates if crash_threshold is None or r < crash_threshold
        ]
        means = []
        lowers = []
        uppers = []
        for r in plot_rates:
            tps_values = by_rate[r]["tps"]
            if len(tps_values) == 0:
                continue
            m, hw = ci95(tps_values)
            means.append(m)
            lowers.append(max(0, m - hw))
            uppers.append(m + hw)

        marker = markers[idx % len(markers)]
        if plot_rates and means:
            ax1.plot(plot_rates, means, marker=marker, label=f"{relayers}")
            # Shade CI if we have any multi-run rate
            has_multi = any(len(by_rate[r]["tps"]) > 1 for r in plot_rates)
            if has_multi:
                ax1.fill_between(plot_rates, lowers, uppers, alpha=0.15, linewidth=0)

        # Annotate crash threshold and beyond
        # If crashed, draw dashed connection to crash point and 'x' marker at last valid y
        if crash_threshold is not None and means:
            color = palette[idx % len(palette)]
            x_last = plot_rates[-1]
            y_last = means[-1]
            # dashed horizontal segment through all post-crash rates, with repeated 'x' markers
            post_rates = [rr for rr in sorted_rates if rr >= crash_threshold]
            ax1.plot(
                [x_last] + post_rates,
                [y_last] * (len(post_rates) + 1),
                linestyle="--",
                color=color,
                linewidth=1.5,
            )
            ax1.scatter(
                post_rates,
                [y_last] * len(post_rates),
                marker="x",
                color=color,
                zorder=6,
            )

    # Prepare x-axis ticks exactly at observed rates
    all_rates = sorted(
        {
            r
            for _rel, br in agg.items()
            for r in br.keys()
            if isinstance(r, (int, float))
        }
    )
    # Log scale x-axis on powers of 2, but tick exactly at our points
    try:
        ax1.set_xscale("log", base=2)
        # ax1.set_yscale('log', base=2)
    except TypeError:
        ax1.set_xscale("log", basex=2)
        # ax1.set_yscale('log', basey=2)
    ax1.set_xticks(all_rates)
    ax1.set_xticklabels([str(r) for r in all_rates])

    # Styling: labels, grid, legend for top
    ax1.set_ylabel("Throughput (tx/s)")
    ax1.grid(axis="y", linestyle="--", linewidth=0.6, alpha=0.4)
    for spine in ["top", "right"]:
        ax1.spines[spine].set_visible(False)
    ax1.tick_params(axis="both", which="major", length=4, width=0.8)
    ax1.tick_params(axis="both", which="minor", length=2, width=0.6)
    leg = ax1.legend(loc="best", frameon=True, framealpha=0.9)
    leg.get_frame().set_linewidth(0.8)

    # (Crash markers drawn inline above; no top-of-plot markers.)

    # Bottom panel: beautiful grouped bar chart for delivery ratio
    group_frac = 0.3  # group width as fraction of rate (log-consistent width)
    for r in all_rates:
        w_group = r * group_frac
        slot_w = w_group / max(n_series, 1)
        bar_w = slot_w * 0.8
        x_group_left = r - w_group / 2
        for idx, (relayers, by_rate) in enumerate(agg.items()):
            color = palette[idx % len(palette)]
            deliveries = by_rate.get(r, {}).get("delivery", [])
            th = series_thresh.get(relayers)
            crashed = (th is not None and r >= th) or (
                by_rate.get(r, {}).get("crash_runs", 0) > 0
            )
            if deliveries:
                m_del, hw_del = ci95(deliveries)
                m_del = max(0.0, min(1.0, m_del))
            else:
                m_del, hw_del = 0.0, 0.0
            x_center = x_group_left + idx * slot_w + slot_w / 2
            hatch = "///" if crashed else None
            ax2.bar(
                x_center,
                m_del,
                width=bar_w,
                color=color,
                alpha=0.9,
                edgecolor="white",
                linewidth=0.6,
                hatch=hatch,
            )
            if hw_del > 0:
                ax2.errorbar(
                    x_center,
                    m_del,
                    yerr=hw_del,
                    fmt="none",
                    ecolor="black",
                    elinewidth=0.8,
                    capsize=2,
                    alpha=0.6,
                )

    # Threshold line for delivery
    ax2.axhline(
        CRASH_DISPARITY_FACTOR, linestyle="--", color="gray", linewidth=1.0, alpha=0.7
    )
    ax2.set_ylim(0.0, 1.05)
    # Match x scaling and ticks (shared x)
    try:
        ax2.set_xscale("log", base=2)
    except TypeError:
        ax2.set_xscale("log", basex=2)
    ax2.set_xticks(all_rates)
    ax2.set_xticklabels([str(r) for r in all_rates])

    ax2.set_xlabel("Rate (msgs/s)")
    ax2.set_ylabel("Delivery %")
    ax2.grid(axis="y", linestyle="--", linewidth=0.6, alpha=0.4)
    for spine in ["top", "right"]:
        ax2.spines[spine].set_visible(False)
    ax2.tick_params(axis="both", which="major", length=4, width=0.8)
    ax2.tick_params(axis="both", which="minor", length=2, width=0.6)

    plt.tight_layout()
    fig.savefig("flood_rates.png", bbox_inches="tight")
    fig.savefig("flood_rates.pdf", bbox_inches="tight")


if __name__ == "__main__":
    main()
