# IBC Router

Off-chain routing service used by relayers to compute routes under user constraints. The router maintains a fresh snapshot of network state by polling RPC endpoints and consuming chain-registry metadata.

## Features

- Route selection with shortest-path and policy-aware heuristics.
- Cached state refresh with backoff and health checks.
- HTTP API for relayer consumption.

## Project layout

- `ibc_router/`: Python application code.
- `docker-compose.yaml`: local deployment setup.
- `test/`: unit and integration tests.
