# Baton Monorepo

This repository contains the research prototype and evaluation artifacts for Baton, including the implementation of decentralized, cooperative IBC message routing.

## Components
- `baton/`: Baton-enabled Cosmos SDK chain with multihop IBC support and policy-enforcement modules for experiments and demos.
- `relayer-network/`: Cosmos SDK chain with `wasmd` and CosmWasm contracts for relayer lifecycle, governance, accounting, and slashing, plus source/destination management contracts.
- `rust-relayer/`: Cooperation-aware relayer with specialization and minimal-update scheduling, plus benchmark tooling.
- `ibc-router/`: Off-chain router service (Python) that maintains network state and computes routes under constraints.
- `zk-router/`: zkRouter prover, host, and data-collector for verifiable route computation.
- `evaluation/`: Simulation and analysis tooling (SimPy congestion model, topology/churn analysis, and multi-hop benchmarks).
- `baton-evmx/`: Cosmos SDK chain integrating an EVM module for application-level experiments.

## Demos and Experiments

Local demos and scripts live in `baton/scripts/` and `relayer-network/scripts/`. Each subdirectory README provides the workflow and prerequisites for that component.
