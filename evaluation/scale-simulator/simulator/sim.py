from __future__ import annotations

import random
from collections import defaultdict
from dataclasses import dataclass
from typing import Any

import simpy

from .stats import LatencyStats, Reservoir
from .zipf import ZipfChooser


@dataclass(frozen=True)
class TxReceipt:
    chain_id: str
    tx_type: str
    submitted_at: float
    included_at: float
    block_height: int
    slot: int
    meta: dict[str, Any]


@dataclass(frozen=True)
class TxHandle:
    receipt: TxReceipt
    event: simpy.Event


class Chain:
    def __init__(
        self,
        env: simpy.Environment,
        chain_id: str,
        *,
        block_time_s: float,
        tx_per_second: int,
    ) -> None:
        if block_time_s <= 0:
            raise ValueError("block_time_s must be > 0")
        if tx_per_second <= 0:
            raise ValueError("tx_per_second must be > 0")
        self.env = env
        self.chain_id = chain_id
        self.block_time_s = float(block_time_s)
        self.tx_per_block = int(tx_per_second * self.block_time_s)
        if self.tx_per_block <= 0:
            raise ValueError("tx_per_block must be > 0")

        self._scheduled_in_block: dict[int, int] = defaultdict(int)
        self.tx_counts: dict[str, int] = defaultdict(int)

    def _next_block_height(self, submitted_at: float) -> int:
        # Strictly-next block: tx at exact boundary lands in the next block.
        return int(submitted_at // self.block_time_s) + 1

    def schedule_tx(self, tx_type: str, *, meta: dict[str, Any] | None = None) -> TxHandle:
        submitted_at = float(self.env.now)
        block_height = self._next_block_height(submitted_at)
        while self._scheduled_in_block[block_height] >= self.tx_per_block:
            block_height += 1

        slot = self._scheduled_in_block[block_height]
        self._scheduled_in_block[block_height] += 1
        self.tx_counts[tx_type] += 1

        included_at = block_height * self.block_time_s
        receipt = TxReceipt(
            chain_id=self.chain_id,
            tx_type=tx_type,
            submitted_at=submitted_at,
            included_at=included_at,
            block_height=block_height,
            slot=slot,
            meta=dict(meta or {}),
        )
        event = self.env.timeout(included_at - submitted_at, value=receipt)
        return TxHandle(receipt=receipt, event=event)

    def last_scheduled_block_height(self) -> int:
        return max(self._scheduled_in_block, default=0)


@dataclass(frozen=True)
class Route:
    src_zone: str
    hub: str
    dst_zone: str


@dataclass(frozen=True)
class Packet:
    packet_id: int
    created_at: float
    route: Route
    send_tx: TxHandle


@dataclass
class SimulationConfig:
    mode: str  # "baseline" | "overlay"
    seed: int = 1

    zones: int = 100
    hubs: int = 100

    block_time_s: float = 1.0
    tx_per_second: int = 400
    relay_delay_s: float = 0.05

    traffic_seconds: float = 100.0
    drain_seconds: float = 20.0

    global_packets_per_second: float = 100.0
    zipf_exponent_src: float = 0.0
    zipf_exponent_hub: float = 1.1
    zipf_exponent_dst: float = 1.1

    reservoir_size: int = 50_000


@dataclass
class SimulationResult:
    config: SimulationConfig
    generated: int
    delivered: int
    latency: LatencyStats
    chain_summaries: dict[str, dict[str, int]]


class Relayer:
    def __init__(
        self,
        env: simpy.Environment,
        *,
        chains: dict[str, Chain],
        relay_delay_s: float,
    ) -> None:
        self.env = env
        self.chains = chains
        self.relay_delay_s = relay_delay_s
        self._client_update_cache: dict[tuple[str, str, int], TxHandle] = {}

    def ensure_client_update(self, *, src_chain: str, dst_chain: str, src_height: int) -> TxHandle:
        key = (src_chain, dst_chain, src_height)
        existing = self._client_update_cache.get(key)
        if existing is not None:
            return existing

        handle = self.chains[dst_chain].schedule_tx(
            "update_client",
            meta={"src_chain": src_chain, "src_height": src_height},
        )
        self._client_update_cache[key] = handle
        return handle

    def relay_baseline(self, packet: Packet, *, latency: LatencyStats) -> simpy.events.Event:
        return self.env.process(self._relay_baseline(packet, latency=latency))

    def relay_overlay(self, packet: Packet, *, latency: LatencyStats) -> simpy.events.Event:
        return self.env.process(self._relay_overlay(packet, latency=latency))

    def _relay_baseline(self, packet: Packet, *, latency: LatencyStats):
        send_receipt: TxReceipt = yield packet.send_tx.event
        yield self.env.timeout(self.relay_delay_s)

        hub_chain_id = packet.route.hub
        hub_chain = self.chains[hub_chain_id]

        self.ensure_client_update(
            src_chain=packet.route.src_zone,
            dst_chain=hub_chain_id,
            src_height=send_receipt.block_height,
        )
        hub_recv = hub_chain.schedule_tx(
            "recv_packet_hop",
            meta={
                "packet_id": packet.packet_id,
                "src_zone": packet.route.src_zone,
                "dst_zone": packet.route.dst_zone,
                "hub": packet.route.hub,
                "src_height": send_receipt.block_height,
            },
        )
        hub_recv_receipt: TxReceipt = yield hub_recv.event
        yield self.env.timeout(self.relay_delay_s)

        dst_chain_id = packet.route.dst_zone
        dst_chain = self.chains[dst_chain_id]

        self.ensure_client_update(
            src_chain=hub_chain_id,
            dst_chain=dst_chain_id,
            src_height=hub_recv_receipt.block_height,
        )
        dst_recv = dst_chain.schedule_tx(
            "recv_packet_dst",
            meta={
                "packet_id": packet.packet_id,
                "src_zone": packet.route.src_zone,
                "dst_zone": packet.route.dst_zone,
                "hub": packet.route.hub,
                "hub_height": hub_recv_receipt.block_height,
            },
        )
        dst_recv_receipt: TxReceipt = yield dst_recv.event
        latency.add(dst_recv_receipt.included_at - packet.created_at)

    def _relay_overlay(self, packet: Packet, *, latency: LatencyStats):
        send_receipt: TxReceipt = yield packet.send_tx.event
        yield self.env.timeout(self.relay_delay_s)

        hub_chain_id = packet.route.hub
        hub_update = self.ensure_client_update(
            src_chain=packet.route.src_zone,
            dst_chain=hub_chain_id,
            src_height=send_receipt.block_height,
        )
        hub_update_receipt: TxReceipt = yield hub_update.event
        yield self.env.timeout(self.relay_delay_s)

        dst_chain_id = packet.route.dst_zone
        dst_chain = self.chains[dst_chain_id]

        self.ensure_client_update(
            src_chain=hub_chain_id,
            dst_chain=dst_chain_id,
            src_height=hub_update_receipt.block_height,
        )
        dst_recv = dst_chain.schedule_tx(
            "recv_packet_dst",
            meta={
                "packet_id": packet.packet_id,
                "src_zone": packet.route.src_zone,
                "dst_zone": packet.route.dst_zone,
                "hub": packet.route.hub,
                "src_height": send_receipt.block_height,
                "hub_height": hub_update_receipt.block_height,
            },
        )
        dst_recv_receipt: TxReceipt = yield dst_recv.event
        latency.add(dst_recv_receipt.included_at - packet.created_at)


class TrafficGenerator:
    def __init__(
        self,
        env: simpy.Environment,
        *,
        zones: list[str],
        hubs: list[str],
        zipf_src: ZipfChooser | None,
        zipf_hub: ZipfChooser | None,
        zipf_dst: ZipfChooser | None,
        rng: random.Random,
    ) -> None:
        self.env = env
        self.zones = zones
        self.hubs = hubs
        self.zipf_src = zipf_src
        self.zipf_hub = zipf_hub
        self.zipf_dst = zipf_dst
        self.rng = rng

    def pick_route(self) -> Route:
        src = (
            self.zones[self.zipf_src.sample_index()]
            if self.zipf_src is not None
            else self.rng.choice(self.zones)
        )
        hub = (
            self.hubs[self.zipf_hub.sample_index()]
            if self.zipf_hub is not None
            else self.rng.choice(self.hubs)
        )

        if len(self.zones) == 1:
            raise ValueError("Need >= 2 zones to pick distinct destination")
        while True:
            dst = (
                self.zones[self.zipf_dst.sample_index()]
                if self.zipf_dst is not None
                else self.rng.choice(self.zones)
            )
            if dst != src:
                return Route(src_zone=src, hub=hub, dst_zone=dst)


def _build_chains(
    env: simpy.Environment, *, config: SimulationConfig
) -> tuple[dict[str, Chain], list[str], list[str]]:
    zones = [f"A_{i}" for i in range(1, config.zones + 1)]
    hubs = [f"B_{i}" for i in range(1, config.hubs + 1)]
    chains: dict[str, Chain] = {}
    for chain_id in zones + hubs:
        chains[chain_id] = Chain(
            env,
            chain_id,
            block_time_s=config.block_time_s,
            tx_per_second=config.tx_per_second,
        )
    return chains, zones, hubs


def run_simulation(config: SimulationConfig) -> SimulationResult:
    if config.mode not in {"baseline", "overlay"}:
        raise ValueError("mode must be 'baseline' or 'overlay'")
    if config.global_packets_per_second <= 0:
        raise ValueError("global_packets_per_second must be > 0")
    if config.traffic_seconds <= 0:
        raise ValueError("traffic_seconds must be > 0")
    if config.drain_seconds < 0:
        raise ValueError("drain_seconds must be >= 0")

    rng = random.Random(config.seed)
    env = simpy.Environment()

    chains, zones, hubs = _build_chains(env, config=config)
    relayer = Relayer(env, chains=chains, relay_delay_s=config.relay_delay_s)
    latency = LatencyStats(reservoir=Reservoir(size=config.reservoir_size, rng=rng))

    traffic = TrafficGenerator(
        env,
        zones=zones,
        hubs=hubs,
        zipf_src=(
            ZipfChooser(n=len(zones), exponent=config.zipf_exponent_src, rng=rng)
            if config.zipf_exponent_src > 0
            else None
        ),
        zipf_hub=(
            ZipfChooser(n=len(hubs), exponent=config.zipf_exponent_hub, rng=rng)
            if config.zipf_exponent_hub > 0
            else None
        ),
        zipf_dst=(
            ZipfChooser(n=len(zones), exponent=config.zipf_exponent_dst, rng=rng)
            if config.zipf_exponent_dst > 0
            else None
        ),
        rng=rng,
    )

    generated = 0
    delivered_before_end = 0

    def _on_delivered(_event: simpy.Event) -> None:
        nonlocal delivered_before_end
        delivered_before_end += 1

    def traffic_process():
        nonlocal generated
        packet_id = 0
        while env.now < config.traffic_seconds:
            interarrival = rng.expovariate(config.global_packets_per_second)
            yield env.timeout(interarrival)
            if env.now >= config.traffic_seconds:
                break

            route = traffic.pick_route()
            src_chain = chains[route.src_zone]
            send_tx = src_chain.schedule_tx(
                "send_packet_src",
                meta={
                    "packet_id": packet_id,
                    "src_zone": route.src_zone,
                    "dst_zone": route.dst_zone,
                    "hub": route.hub,
                },
            )
            packet = Packet(
                packet_id=packet_id,
                created_at=float(env.now),
                route=route,
                send_tx=send_tx,
            )
            packet_id += 1
            generated += 1

            if config.mode == "baseline":
                done = relayer.relay_baseline(packet, latency=latency)
            else:
                done = relayer.relay_overlay(packet, latency=latency)
            done.callbacks.append(_on_delivered)

    env.process(traffic_process())
    env.run(until=config.traffic_seconds + config.drain_seconds)

    chain_summaries: dict[str, dict[str, int]] = {
        chain_id: dict(chain.tx_counts) for chain_id, chain in chains.items()
    }
    return SimulationResult(
        config=config,
        generated=generated,
        delivered=delivered_before_end,
        latency=latency,
        chain_summaries=chain_summaries,
    )


def format_result(result: SimulationResult) -> str:
    mean = result.latency.mean()
    ci95 = result.latency.mean_ci(z=1.959963984540054)
    ci99 = result.latency.mean_ci(z=2.5758293035489004)
    p50 = result.latency.quantile(0.50)
    p90 = result.latency.quantile(0.90)
    p99 = result.latency.quantile(0.99)

    mean_s = "n/a" if mean is None else f"{mean:.3f}s"
    ci95_s = (
        "n/a"
        if ci95 is None
        else f"[{ci95[0]:.3f}s,{ci95[1]:.3f}s]"
    )
    ci99_s = (
        "n/a"
        if ci99 is None
        else f"[{ci99[0]:.3f}s,{ci99[1]:.3f}s]"
    )
    p50_s = "n/a" if p50 is None else f"{p50:.3f}s"
    p90_s = "n/a" if p90 is None else f"{p90:.3f}s"
    p99_s = "n/a" if p99 is None else f"{p99:.3f}s"

    return (
        f"mode={result.config.mode} generated={result.generated} delivered={result.delivered} "
        f"mean={mean_s} ci95={ci95_s} ci99={ci99_s} p50={p50_s} p90={p90_s} p99={p99_s}"
    )
