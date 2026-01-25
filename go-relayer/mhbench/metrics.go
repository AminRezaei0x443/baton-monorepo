package main

import (
	"math"
	"sort"
)

type RunStats struct {
	Mode         string  `json:"mode"`
	Relayers     int     `json:"relayers"`
	Messages     int     `json:"messages"`
	DurationSec  float64 `json:"duration_sec"`
	Sent         int     `json:"sent"`
	Acked        int     `json:"acked"`
	Failed       int     `json:"failed"`
	ThroughputPS float64 `json:"throughput_ps"`
	P50Latency   float64 `json:"p50_latency_sec"`
	P95Latency   float64 `json:"p95_latency_sec"`
	P99Latency   float64 `json:"p99_latency_sec"`
}

func summarize(mode string, relayers, messages int, dur float64, lats []float64, sent, acked, failed int) RunStats {
	p50, p95, p99 := percentiles(lats, 0.5, 0.95, 0.99)
	return RunStats{
		Mode: mode, Relayers: relayers, Messages: messages,
		DurationSec: dur, Sent: sent, Acked: acked, Failed: failed,
		ThroughputPS: safeDiv(float64(acked), dur),
		P50Latency:   p50, P95Latency: p95, P99Latency: p99,
	}
}

func percentiles(xs []float64, ps ...float64) (float64, float64, float64) {
	if len(xs) == 0 {
		return 0, 0, 0
	}
	cp := make([]float64, len(xs))
	copy(cp, xs)
	sort.Float64s(cp)
	get := func(q float64) float64 {
		if math.IsNaN(q) {
			return 0
		}
		if q <= 0 {
			return cp[0]
		}
		if q >= 1 {
			return cp[len(cp)-1]
		}
		idx := int(q * float64(len(cp)-1))
		return cp[idx]
	}
	var v [3]float64
	for i := 0; i < 3 && i < len(ps); i++ {
		v[i] = get(ps[i])
	}
	return v[0], v[1], v[2]
}

func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	if math.IsInf(a, 0) || math.IsNaN(a) {
		return 0
	}
	return a / b
}
