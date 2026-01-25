use cosmwasm_schema::QueryResponses;
use cosmwasm_std::{Addr, Binary};
use schemars::JsonSchema;
use serde::{Deserialize, Serialize};
use crate::state::{Chain, IbcEvent, Proposal};

/// The contract configuration, includes a threshold in integer %
/// for "more than 2/3" type voting. For example, if threshold=67,
/// then yes_votes * 100 / total_relayers >= 67 means success.
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct InstantiateMsg {
    pub threshold_percent: Option<u64>,
    // E.g. 67 => 2/3 threshold. Default to 67 if not set.
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub enum ExecuteMsg {
    /// RegisterRelayer
    /// Checks if the sender is an actual validator (in a real scenario,
    /// you'd have chain-level checks). For simplicity, we just let
    /// anyone register.
    RegisterRelayer {
        networks: Vec<String>,
    },

    /// CreateChainProposal
    /// (sender should be in the relayer set)
    /// Creates a chain-modification proposal. If > 2/3 (threshold param)
    /// of registered relayers vote "yes," the changes get applied.
    CreateChainProposal {
        proposal_kind: ChainProposalKind,
    },

    /// CreateSignProposal
    /// (sender should be in the relayer set)
    /// Creates a sign proposal.
    CreateSignProposal {
        purpose: String,
        json_payload: String,
    },

    /// SignProposal
    /// (sender should be in the relayer set)
    /// Vote "yes" on a proposal. Provide a signature that proves
    /// the relayer endorses it. If threshold is reached, the proposal
    /// is executed (for chain proposals) or marked as approved
    /// (for sign proposals).
    SignProposal {
        proposal_id: u64,
        signature: Binary,
    },

    /// SubmitIBCEvent
    /// (sender should be in the relayer set)
    SubmitIBCEvent {
        event_type: String,
        source_chain: String,
        destination_chain: String,
        tx_hash: String,
        attributes: Option<Vec<(String, String)>>,
    },

    /// SubmitParticipationProof
    /// A relayer that performed an action on another chain can
    /// submit proof of that.
    SubmitParticipationProof {
        tx_id: String,
        proof_type: String,
        chain_id: String,
        signature: Binary,
    },
}

/// A chain proposal has two kinds: AddChain or ModifyChain
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub enum ChainProposalKind {
    AddChain {
        chain: Chain,
    },
    ModifyChain {
        chain_id: String,
        changes: Vec<ChainChange>,
    },
}

/// Optional struct for storing chain connections
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct ConnectionInfo {
    pub client_ids: Vec<String>,
    pub connection_ids: Vec<String>,
    pub channel_ids: Vec<String>,
}

/// Each change modifies some aspect of the chain
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub enum ChainChange {
    MapClientId { client_id: String },
    RemoveClient { client_id: String },
    RemoveConnection { connection_id: String },
    RemoveChannel { channel_id: String },
    AddChannel { channel_id: String },
    AddConnection { connection_id: String },
    AddClient { client_id: String },
}

/// Query Messages
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema, QueryResponses)]
pub enum QueryMsg {
    /// Query all registered relayers (public keys or addresses)
    #[returns(KeysResponse)]
    QueryKeys {},
    /// Query all proposals
    #[returns(ProposalsResponse)]
    QueryProposals {},
    /// Query all IBC events
    #[returns(EventsResponse)]
    QueryEvents {},
    /// Query a specific chain by chain_id
    #[returns(ChainResponse)]
    QueryChain { chain_id: String },
}

/// Query Responses
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct ChainResponse {
    pub chain: Chain,
}

/// Keys Response
#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct KeysResponse {
    pub relayers: Vec<(Addr, Vec<String>)>,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct ProposalsResponse {
    pub proposals: Vec<Proposal>,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct EventsResponse {
    pub events: Vec<IbcEvent>,
}