from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol


class RandomLike(Protocol):
    def random(self) -> float: ...

    def randrange(self, stop: int, /) -> int: ...


@dataclass
class Reservoir:
    size: int
    rng: RandomLike

    def __post_init__(self) -> None:
        if self.size <= 0:
            raise ValueError("Reservoir size must be > 0")
        self._n_seen = 0
        self._samples: list[float] = []

    def add(self, value: float) -> None:
        self._n_seen += 1
        if len(self._samples) < self.size:
            self._samples.append(value)
            return
        index = self.rng.randrange(self._n_seen)
        if index < self.size:
            self._samples[index] = value

    @property
    def n_seen(self) -> int:
        return self._n_seen

    @property
    def samples(self) -> list[float]:
        return list(self._samples)


@dataclass
class LatencyStats:
    reservoir: Reservoir

    def __post_init__(self) -> None:
        self.count = 0
        self._mean = 0.0
        self._m2 = 0.0
        self.min = float("inf")
        self.max = float("-inf")

    def add(self, latency_seconds: float) -> None:
        self.count += 1
        delta = latency_seconds - self._mean
        self._mean += delta / self.count
        delta2 = latency_seconds - self._mean
        self._m2 += delta * delta2
        self.min = min(self.min, latency_seconds)
        self.max = max(self.max, latency_seconds)
        self.reservoir.add(latency_seconds)

    def mean(self) -> float | None:
        if self.count == 0:
            return None
        return self._mean

    def variance(self) -> float | None:
        if self.count < 2:
            return None
        return self._m2 / (self.count - 1)

    def standard_error(self) -> float | None:
        var = self.variance()
        if var is None:
            return None
        return (var / self.count) ** 0.5

    def mean_ci(self, *, z: float) -> tuple[float, float] | None:
        mean = self.mean()
        se = self.standard_error()
        if mean is None or se is None:
            return None
        low = mean - z * se
        high = mean + z * se
        return (max(0.0, low), high)

    def quantile(self, q: float) -> float | None:
        if not (0.0 <= q <= 1.0):
            raise ValueError("q must be between 0 and 1")
        samples = self.reservoir.samples
        if not samples:
            return None
        samples.sort()
        index = int(round(q * (len(samples) - 1)))
        return samples[index]
