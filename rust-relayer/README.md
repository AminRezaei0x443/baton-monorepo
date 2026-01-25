# Rust Relayer and Benchmark Tools

This workspace contains the cooperation-aware Rust relayer and evaluation tooling.

## Components

- `crates/relayer/`: multi-hop relayer with specialization and path scheduling.
- `crates/relayer` minimal updates: specification-aligned client update planning that batches and avoids unnecessary updates across hops.
- `crates/benchmark/`: multi-hop load generator that records throughput, success rate, and latency.
- `runner/`: orchestration for benchmark sweeps and tagged result storage.
- `analysis/`: plotting scripts for benchmark result graphs.
- `crates/cosmos/`: shared Cosmos RPC/GRPC client abstractions.
