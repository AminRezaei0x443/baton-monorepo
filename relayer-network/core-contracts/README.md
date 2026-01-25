# Relayer Network Core Contracts

CosmWasm contracts that implement the Relayer Network’s coordination and accountability logic. These contracts are deployed on the Relayer Network chain and provide upgradeable, on-chain governance for relayers.

## Responsibilities

- Relayer lifecycle: join/leave, key management, and registration.
- Governance: proposals to update chain and client identifiers and authorize signing intents.
- Accounting: fee withdrawal proposals backed by participation proofs.
- Security: slashing proposals when policy violations are proven.

## Related Components

- Management contracts live in `relayer-network/management-contracts/` and are deployed on source/destination chains to escrow fees and verify route decisions.
