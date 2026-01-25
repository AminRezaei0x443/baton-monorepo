use anyhow::{bail, Result};
use base64::Engine;
use base64::prelude::BASE64_STANDARD;
use cosmos_sdk_proto::cosmos::base::tendermint::v1beta1::{AbciQueryResponse};
use ics23::commitment_proof::Proof::Exist;
use ics23::{calculate_existence_root, CommitmentProof, HostFunctionsManager};
use bytes::{Buf, BytesMut, BufMut};
use ics23::commitment_proof::Proof;
use prost::Message;
use crate::abci_rpc::AbciResponse;
use crate::util::{decode_proof, decode_proof_from_bytes, decode_proof_rpc, vec_mapper};

#[derive(Debug)]
pub struct DataWithProof<T> {
    key: Option<Vec<u8>>,
    value: Option<Vec<u8>>,
    proofs: Vec<Proof>,
    height: i64,
    dummy: Option<T>,
}

pub trait Readable {
    fn read(buf: &[u8]) -> Result<Self> where Self: Default;
}

impl<T> DataWithProof<T> where T: Readable + Default {
    pub fn from_abci_response(rsp: AbciQueryResponse) -> Result<DataWithProof<T>> {
        if rsp.proof_ops.is_none() {
            bail!("Proof doesn't exist on response")
        }
        let proof_ops = rsp.proof_ops.unwrap().ops;
        let height = rsp.height;
        let proofs = vec_mapper(&proof_ops, decode_proof)?;

        Ok(DataWithProof::<T> { proofs, height, dummy: None, key: Some(rsp.key), value: Some(rsp.value) })
    }
    pub fn from_abci_response_rpc(rsp: AbciResponse) -> Result<DataWithProof<T>> {

        let mut proofs: Vec<Proof> = Vec::new();
        if rsp.proof_ops.is_some() {
            let proof_ops = rsp.proof_ops.unwrap();
            proofs = vec_mapper(&proof_ops.ops, decode_proof_rpc)?;
        }

        let height = rsp.height.parse::<i64>()?;
        let key_str = rsp.key;
        let mut key_bytes: Option<Vec<u8>> = None;
        if key_str.is_some() {
            let s = key_str.unwrap();
            key_bytes = Some(BASE64_STANDARD.decode(s.as_bytes())?);
        }
        let val_str = rsp.value;
        let mut val_bytes: Option<Vec<u8>> = None;
        if val_str.is_some() {
            let s = val_str.unwrap();
            val_bytes = Some(BASE64_STANDARD.decode(s.as_bytes())?);
        }
        Ok(DataWithProof::<T> { proofs, height, dummy: None, key: key_bytes, value: val_bytes })
    }

    pub fn verify(&self, against_root: Option<Vec<u8>>) -> Result<Vec<u8>> {
        if self.proofs.len() < 1 {
            bail!("No proofs exist on data")
        }
        let cps = &self.proofs;
        if against_root.is_none() {
            let p = cps.get(0);
            if p.is_none() {
                bail!("Malformed Proof Op")
            }
            if let Exist(exp) = p.unwrap() {
                return Ok(exp.value.to_vec());
            } else {
                bail!("Unsupported Type")
            }
        }
        let mut current_expected_root = against_root.unwrap();
        for value in cps.iter().rev() {
            if let Exist(px) = value {
                let c_root = calculate_existence_root::<HostFunctionsManager>(px)?;
                let calculated_root = c_root.to_vec();
                if current_expected_root != calculated_root {
                    bail!("Mismatching roots: expected {:?} != got {:?}", hex::encode(current_expected_root), hex::encode(calculated_root))
                }
                current_expected_root = px.value.to_vec();
            } else {
                todo!("Other Proof Types")
            }
        }
        Ok(current_expected_root)
    }

    pub fn read_data(&self) -> Result<T> {
        if self.value.is_none() {
            bail!("Empty value")
        }
        let t = T::read(self.value.as_ref().unwrap().as_slice())?;
        Ok(t)
    }
    
    pub fn read(&self, against_root: Option<Vec<u8>>) -> Result<T> {
        let data = self.verify(against_root)?;
        let t = T::read(data.as_slice())?;
        Ok(t)
    }

    pub fn to_bytes(&self) -> Result<Vec<u8>> {
        let mut v: Vec<u8> = Vec::new();
        v.put_i64_le(self.height);
        v.put_u8(self.proofs.len() as u8);
        for p in &self.proofs {
            let mut tmp = BytesMut::new();
            let c = CommitmentProof{proof: Some(p.clone())};
            c.encode(&mut tmp)?;
            // p.encode(&mut tmp);
            v.put_u32(tmp.len() as u32);
            v.put(tmp);
        }
        Ok(v)
    }

    pub fn height(&self) -> i64 {
        self.height
    }

    pub fn from_bytes(data: Vec<u8>) -> Result<DataWithProof<T>> {
        let mut bm = BytesMut::from(data.as_slice());
        let height = bm.get_i64_le();
        let n = bm.get_u8();

        let mut proofs: Vec<Proof> = Vec::new();
        for _ in 0..n {
            let p_n = bm.get_u32();
            let mut b = BytesMut::zeroed(p_n as usize);
            bm.copy_to_slice(b.as_mut());
            // CommitmentProof{proof: }
            // let op = CommitmentProof::decode(b)?;
            let pr = decode_proof_from_bytes(b.as_ref())?;
            proofs.push(pr);
        }
        Ok(DataWithProof::<T> {
            proofs,
            height,
            dummy: None,
            key: None,
            value: None,
        })
    }
}

