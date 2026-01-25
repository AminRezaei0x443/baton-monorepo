# Relayer Network

Relayer network is a BFT chain that coordinates relayers as a separate network. It is built using Ignite/CosmosSDK and has capability of executing CosmWasm contracts.

`chain` contains the main source code for the blockchain, `core-contracts` are the core smart contracts that govern the chain, and `management-contracts` are deployed on baton-enabled chains that wish to use relayer network's services.