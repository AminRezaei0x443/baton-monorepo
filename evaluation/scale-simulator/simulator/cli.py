from __future__ import annotations

import argparse
import csv
import sys

from .sim import SimulationConfig, format_result, run_simulation


def _positive_float(value: str) -> float:
    parsed = float(value)
    if parsed <= 0:
        raise argparse.ArgumentTypeError("must be > 0")
    return parsed


def _nonnegative_float(value: str) -> float:
    parsed = float(value)
    if parsed < 0:
        raise argparse.ArgumentTypeError("must be >= 0")
    return parsed


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="final-simulator")
    sub = parser.add_subparsers(dest="cmd", required=True)

    sim = sub.add_parser("simulate", help="Run a single simulation")
    sim.add_argument("--mode", choices=["baseline", "overlay"], default="baseline")
    sim.add_argument("--seed", type=int, default=1)
    sim.add_argument("--zones", type=int, default=100)
    sim.add_argument("--hubs", type=int, default=100)
    sim.add_argument("--block-time", type=_positive_float, default=5.0)
    sim.add_argument("--tps", type=int, default=4000)
    sim.add_argument("--relay-delay", type=_nonnegative_float, default=0.2)
    sim.add_argument("--traffic-seconds", type=_positive_float, default=300.0)
    sim.add_argument("--drain-seconds", type=_nonnegative_float, default=60.0)
    sim.add_argument(
        "--pps", type=_positive_float, default=100.0, help="Global packets per second"
    )
    sim.add_argument("--zipf-src", type=_nonnegative_float, default=0.0)
    sim.add_argument("--zipf-hub", type=_nonnegative_float, default=1.1)
    sim.add_argument("--zipf-dst", type=_nonnegative_float, default=1.1)
    sim.add_argument("--reservoir", type=int, default=50_000)

    sweep = sub.add_parser("sweep", help="Run multiple PPS points and emit CSV")
    sweep.add_argument(
        "--mode", choices=["baseline", "overlay", "both"], default="both"
    )
    sweep.add_argument(
        "--pps-list", required=True, help="Comma-separated PPS points, e.g. 10,100,1000"
    )
    sweep.add_argument("--seed", type=int, default=1)
    sweep.add_argument("--zones", type=int, default=100)
    sweep.add_argument("--hubs", type=int, default=100)
    sweep.add_argument("--block-time", type=_positive_float, default=5.0)
    sweep.add_argument("--tps", type=int, default=4000)
    sweep.add_argument("--relay-delay", type=_nonnegative_float, default=0.2)
    sweep.add_argument("--traffic-seconds", type=_positive_float, default=300.0)
    sweep.add_argument("--drain-seconds", type=_nonnegative_float, default=60.0)
    sweep.add_argument("--zipf-src", type=_nonnegative_float, default=0.0)
    sweep.add_argument("--zipf-hub", type=_nonnegative_float, default=1.1)
    sweep.add_argument("--zipf-dst", type=_nonnegative_float, default=1.1)
    sweep.add_argument("--reservoir", type=int, default=50_000)
    sweep.add_argument("--out", default="-", help="Output CSV path, or '-' for stdout")

    return parser


def _config_from_args(
    args: argparse.Namespace, *, mode: str, pps: float
) -> SimulationConfig:
    return SimulationConfig(
        mode=mode,
        seed=args.seed,
        zones=args.zones,
        hubs=args.hubs,
        block_time_s=args.block_time,
        tx_per_second=args.tps,
        relay_delay_s=args.relay_delay,
        traffic_seconds=args.traffic_seconds,
        drain_seconds=args.drain_seconds,
        global_packets_per_second=pps,
        zipf_exponent_src=args.zipf_src,
        zipf_exponent_hub=args.zipf_hub,
        zipf_exponent_dst=args.zipf_dst,
        reservoir_size=args.reservoir,
    )


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    if args.cmd == "simulate":
        cfg = _config_from_args(args, mode=args.mode, pps=args.pps)
        result = run_simulation(cfg)
        print(format_result(result))
        return 0

    if args.cmd == "sweep":
        pps_list = [float(x.strip()) for x in args.pps_list.split(",") if x.strip()]
        if not pps_list:
            print("pps-list must contain at least one value", file=sys.stderr)
            return 2

        modes = ["baseline", "overlay"] if args.mode == "both" else [args.mode]

        out_fh = sys.stdout if args.out == "-" else open(args.out, "w", newline="")
        try:
            writer = csv.DictWriter(
                out_fh,
                fieldnames=[
                    "mode",
                    "pps",
                    "generated",
                    "delivered",
                    "mean_s",
                    "ci95_low_s",
                    "ci95_high_s",
                    "ci99_low_s",
                    "ci99_high_s",
                    "p50_s",
                    "p90_s",
                    "p99_s",
                ],
            )
            writer.writeheader()

            for mode in modes:
                for pps in pps_list:
                    cfg = _config_from_args(args, mode=mode, pps=pps)
                    result = run_simulation(cfg)
                    ci95 = result.latency.mean_ci(z=1.959963984540054)
                    ci99 = result.latency.mean_ci(z=2.5758293035489004)
                    writer.writerow(
                        {
                            "mode": mode,
                            "pps": pps,
                            "generated": result.generated,
                            "delivered": result.delivered,
                            "mean_s": result.latency.mean(),
                            "ci95_low_s": None if ci95 is None else ci95[0],
                            "ci95_high_s": None if ci95 is None else ci95[1],
                            "ci99_low_s": None if ci99 is None else ci99[0],
                            "ci99_high_s": None if ci99 is None else ci99[1],
                            "p50_s": result.latency.quantile(0.50),
                            "p90_s": result.latency.quantile(0.90),
                            "p99_s": result.latency.quantile(0.99),
                        }
                    )
            return 0
        finally:
            if out_fh is not sys.stdout:
                out_fh.close()

    return 2
