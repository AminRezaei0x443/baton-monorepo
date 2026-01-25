# Relayer Network

The Relayer Network is a Cosmos SDK chain (with `wasmd`) that coordinates relayers as an independent, governance-controlled network. Core logic lives in CosmWasm contracts for upgradeability and safe evolution.

## Components

- `chain/`: Cosmos SDK chain code, including policy enforcement interfaces.
- `core-contracts/`: CosmWasm contracts for relayer lifecycle, governance, accounting, and slashing.
- `management-contracts/`: Lightweight contracts deployed on source and destination chains to escrow fees and verify routing decisions.
- `scripts/`: deployment helpers.
