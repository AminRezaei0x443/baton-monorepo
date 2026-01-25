from __future__ import annotations

import bisect
from array import array
from dataclasses import dataclass
from typing import Protocol


class RandomLike(Protocol):
    def random(self) -> float: ...


@dataclass(frozen=True)
class ZipfChooser:
    n: int
    exponent: float
    rng: RandomLike

    def __post_init__(self) -> None:
        if self.n <= 0:
            raise ValueError("n must be > 0")
        if self.exponent <= 0:
            raise ValueError("exponent must be > 0")
        object.__setattr__(self, "_cdf", self._build_cdf())

    def _build_cdf(self) -> array:
        weights_sum = 0.0
        for rank in range(1, self.n + 1):
            weights_sum += 1.0 / (rank**self.exponent)

        cdf = array("d")
        acc = 0.0
        for rank in range(1, self.n + 1):
            acc += (1.0 / (rank**self.exponent)) / weights_sum
            cdf.append(acc)
        cdf[-1] = 1.0
        return cdf

    def sample_index(self) -> int:
        u = self.rng.random()
        return bisect.bisect_left(self._cdf, u)

