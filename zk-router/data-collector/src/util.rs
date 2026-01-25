use anyhow::bail;
use base64::Engine;
use base64::prelude::BASE64_STANDARD;
use cosmos_sdk_proto::cosmos::base::tendermint::v1beta1::ProofOp;
use crate::abci_rpc::{ProofOp as ProofOpRPC};
use cosmos_sdk_proto::prost::Message;
use ics23::commitment_proof::Proof;
use ics23::CommitmentProof;

pub(crate) fn decode_proof_from_bytes(p: &[u8]) -> anyhow::Result<Proof> {
    let cp = CommitmentProof::decode(p)?;
    let p2 = cp.proof;
    if p2.is_none() {
        bail!("Malformed Proof Op")
    }
    Ok(p2.unwrap())
}

pub(crate) fn decode_proof(p: &ProofOp) -> anyhow::Result<Proof> {
    decode_proof_from_bytes(p.data.as_slice())
}

pub(crate) fn decode_proof_rpc(p: &ProofOpRPC) -> anyhow::Result<Proof> {
    let d= BASE64_STANDARD.decode(p.data.as_bytes())?;
    decode_proof_from_bytes(d.as_slice())
}

pub(crate) fn vec_mapper<A, B>(iv: &Vec<A>, t: fn(&A) -> anyhow::Result<B>) -> anyhow::Result<Vec<B>> {
    let mut ov = Vec::new();
    for a in iv {
        let b = t(a)?;
        ov.push(b)
    }
    Ok(ov)
}