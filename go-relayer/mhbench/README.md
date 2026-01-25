mhbench — Multihop Relayer Benchmark (CLI)

Overview
- Runs benchmarks against already running chains and relayer configs.
- Interacts with chains directly over Tendermint RPC (queries, tx broadcast) and gRPC (account + packet queries).
- No dependency on interchaintest or internal relayer packages.

Scenarios
- single: start 1 relayer (rly start) on the multihop path and run load.
- multi: start N independent relayers on the same multihop path and run load.
- collab: coordinate three roles off‑chain using round‑robin:
  1) update client on path AB targeting B,
  2) update client on path BC targeting C (or B as configured),
  3) flush multihop path AC (optionally limited to channel).

Ack measurement
- Sends ICS20 transfers from A→C and polls the destination chain C for packet acknowledgements via gRPC `QueryPacketAcknowledgement` against the configured Tendermint RPC endpoint.

Setup and quick start
1) Ensure your chains are running and reachable via the configured RPC (26657) and gRPC (9090/909x) endpoints.
2) Create a config.json (see below). You can either:
   - Provide relayer_homes only (mhbench will just start/coordinate), or
   - Provide setup_homes + chain config files + keys + paths_base_config to have mhbench fully initialize homes.
3) Run mhbench with --setup (default true) to wipe/init homes, add chains, restore keys, copy paths, and optionally fund.

Config (JSON)
{
  "rly_bin": "./lab/rly",
  "path_ab": "path1",
  "path_bc": "path2",
  "path_ac": "path3",
  "chain_a": {
    "rpc_addr": "http://localhost:26657",
    "grpc_addr": "http://localhost:9090",
    "chain_id": "baton-0",
    "channel": "channel-0",
    "denom": "stake",
    "account_prefix": "cosmos",
    "gas_prices": "0.01stake"
  },
  "chain_b": {
    "rpc_addr": "http://localhost:16657",
    "grpc_addr": "http://localhost:9091",
    "chain_id": "baton-1",
    "account_prefix": "cosmos"
  },
  "chain_c": {
    "rpc_addr": "http://localhost:36657",
    "grpc_addr": "http://localhost:9092",
    "chain_id": "baton-2",
    "account_prefix": "cosmos",
    "recv_addr": "cosmos1..."
  },
  "relayer_homes": ["/Users/me/.relayer-c0", "/Users/me/.relayer-c1", "/Users/me/.relayer-c2"],
  "fees": "4000stake",
  "amount": "100000stake"
}

Examples
- Full setup + single relayer baseline:
  mhbench --config config.json --setup --refresh --mode single --messages 100 --rate 10

- Full setup + 5 relayers (no coordination):
  mhbench --config config.json --setup --refresh --mode multi --relayers 5 --messages 200 --rate 20

- Full setup + collaborative round‑robin:
  mhbench --config config.json --setup --refresh --mode collab --relayers 3 --duration 120s

Multi-account sending
- To avoid account sequence mismatches under concurrency, mhbench can send from multiple accounts on chain A.
- Use `--accounts N` to have mhbench generate N ephemeral keys backed by the configured RPC chain (default is ceil(--rate)).
- Keys are named `<prefix>0..N-1` with `--account-prefix` (default `bench`). Each is funded via the configured faucet (`faucets[chain_a.chain_id]`) using RPC-signed bank sends.

Build
- go build ./mhbench

Setup schema (partial)
- setup_homes: list of relayer homes to prepare. Each entry:
  - home: filesystem path
  - op_mode: e.g., "cooperative"
  - coi: chain-of-interest (e.g., baton-0)
  - chains: [{ chain_id, file }] to add via rly chains add --file
  - keys: [{ chain_id, name, mnemonic }] to restore and select
  - fund: true/false to fund restored keys using faucets mapping
- paths_base_config: YAML whose "paths" section will be copied into each home (equivalent to lab/set_path.py). Optionally set paths_script to override the Python path.
- faucets: map of chain_id to RPC connection details `{ rpc_addr, grpc_addr, mnemonic, amount, gas_prices }` used to fund relayer accounts and generated senders.
