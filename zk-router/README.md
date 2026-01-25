# zkRouter

Implementation of the zkRouter toolchain for verifiable route computation.

## Components

- `data-collector/`: gathers chain-registry metadata and RPC state, plus light-client proofs.
- `methods/`: RISC Zero guest program that verifies state and computes routes.
- `host/`: host executor that runs the guest program and produces proofs.

The guest program validates proofs, builds the routing graph, and computes routes. The RISC Zero zkVM produces a zero-knowledge proof of correct execution that verifiers can check before accepting route decisions.
