use serde::{Deserialize, Serialize};
use tendermint_light_client_verifier::types::SignedHeader;

#[derive(Serialize, Deserialize, Debug)]
pub(crate) struct AbciRequest {
    pub path: String,
    pub data: String,
    pub height: String,
    pub prove: bool
}

#[derive(Serialize, Deserialize, Debug)]
pub(crate) struct ProofOp {
    #[serde(rename = "type")]
    pub proof_type: String,
    pub key: String,
    pub data: String
}


#[derive(Serialize, Deserialize, Debug)]
pub(crate) struct ProofOps {
    pub ops: Vec<ProofOp>
}


#[derive(Serialize, Deserialize, Debug)]
pub(crate) struct AbciResponse {
    pub code: u64,
    pub log: String,
    pub info: String,
    pub index: String,
    pub height: String,
    pub codespace: String,
    pub key: Option<String>,
    pub value: Option<String>,
    #[serde(rename = "proofOps")]
    pub proof_ops: Option<ProofOps>,
}

#[derive(Serialize, Deserialize, Debug)]
pub struct AbciResult {
    pub response: Option<AbciResponse>,
}

#[derive(Serialize, Deserialize, Debug)]
pub(crate) struct CommitRequest {
    pub height: Option<u64>
}

#[derive(Serialize, Deserialize, Debug)]
pub struct CommitResponse {
    pub signed_header: SignedHeader,
}