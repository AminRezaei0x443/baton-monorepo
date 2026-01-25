# Baton Chain

Baton is the Cosmos SDK chain used for our experiments. It integrates multihop IBC (ICS-033) and Baton-specific modules for routing, policy enforcement, and message handling.

## What’s inside

- `x/ibcx-go/`: multihop IBC implementation used for experimentation.
- `x/router/` and `x/baton/`: routing and policy enforcement modules.
- `x/splitter/` and `x/mail/`: app-layer experiments for multi-hop delivery.
- `scripts/`: local testnet and demo workflows.

## Demos

For local multi-chain demos and setup scripts, see `baton/scripts/README.md`. These demos are used to validate multi-hop routing and policy enforcement flows.
