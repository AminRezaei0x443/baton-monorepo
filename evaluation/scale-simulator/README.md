## scale-simulator

Discrete-event simulation (SimPy) for comparing Baton routing capacity under:

- **baseline (hub-and-spoke hop recording):** `A -> B -> C`, where the intermediate hop `B` records a per-packet transaction.
- **overlay (multi-hop with light clients):** `A -> B -> C`, where `B` only records light-client updates (per source block), and `C` verifies packets with merkle proofs via `B` (no per-packet record on `B`).

The model assumes:

- Block time: 5s (configurable)
- Per-chain throughput: 4000 tx/s (configurable)
- Many zone chains `A_1..A_N` and hub chains `B_1..B_M`
- Traffic uses Zipf-skewed source/hub/destination selection (set `--zipf-*=0` for uniform)

### Run

Install deps and run:

- `uv sync`
- `uv run simulator simulate --mode baseline --pps 100`
- `uv run simulator simulate --mode overlay --pps 100`
- `uv run simulator simulate --mode both --pps 100`
