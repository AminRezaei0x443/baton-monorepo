use cosmwasm_std::{Addr, Binary};
use cw_storage_plus::{Item, Map};
use schemars::JsonSchema;
use serde::{Deserialize, Serialize};

// ---------------------
//   Contract Config
// ---------------------
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct Config {
    pub threshold_percent: u64, // e.g., 67 => ~2/3 threshold
}

// Only one config item stored
pub const CONFIG: Item<Config> = Item::new("config");

// ---------------------
//   Relayers
// ---------------------
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct RelayerInfo {
    pub addr: Addr,
    pub networks: Vec<String>,
}

// Map of relayer address -> relayer info
pub const RELAYERS: Map<&Addr, RelayerInfo> = Map::new("relayers");

// ---------------------
//   Chains, Clients, Connections, Channels
// ---------------------

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct Chain {
    pub chain_id: String,
    pub clients: Vec<Client>,
    pub connections: Vec<Connection>,
    pub channels: Vec<Channel>,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct Client {
    pub client_id: String,
    pub chain_id: String,
    // Additional client details can be added here
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct Connection {
    pub connection_id: String,
    pub client_id: String,
    // Additional connection details can be added here
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct Channel {
    pub channel_id: String,
    pub port_id: String,
    pub connection_hops: Vec<String>, // List of connection IDs
    pub ordering: String,
    // Additional channel details can be added here
}

// Mappings
pub const CHAINS: Map<String, Chain> = Map::new("chains");

// ---------------------
//   Proposals
// ---------------------
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub enum ProposalType {
    ChainProposal,
    SignProposal,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct Proposal {
    pub id: u64,
    pub proposal_type: ProposalType,
    /// We store data as a JSON string describing the proposal details
    pub data: String,
    pub voters: Vec<Addr>,
    pub signatures: Vec<Binary>,
    pub executed: bool,
    // Could also store signatures in a separate structure if needed
}

pub const PROPOSAL_SEQ: Item<u64> = Item::new("proposal_seq"); // incremental ID
pub const PROPOSALS: Map<u64, Proposal> = Map::new("proposals");

// ---------------------
//   IBC Events
// ---------------------
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct IbcEvent {
    pub id: u64,
    pub event_type: String,
    pub source_chain: String,
    pub destination_chain: String,
    pub tx_hash: String,
    pub attributes: Vec<(String, String)>,
}

pub const IBC_EVENT_SEQ: Item<u64> = Item::new("ibc_event_seq");
pub const IBC_EVENTS: Map<u64, IbcEvent> = Map::new("ibc_events");

// ---------------------
//   Participation Proof
// ---------------------
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct ParticipationProof {
    pub tx_id: String,
    pub proof_type: String,
    pub chain_id: String,
    pub signature: Binary,
    pub relayer: Addr,
}

// key: (tx_id, relayer_addr)
pub const PARTICIPATION_PROOFS: Map<(String, Addr), ParticipationProof>
= Map::new("participation_proofs");
