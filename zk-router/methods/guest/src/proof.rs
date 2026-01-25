use anyhow::{bail, Result};
use ics23::commitment_proof::Proof::Exist;
use ics23::{calculate_existence_root, CommitmentProof, HostFunctionsManager};
use bytes::{Buf, BytesMut, BufMut};
use ics23::commitment_proof::Proof;
use prost::Message;
use crate::util::{decode_proof_from_bytes, vec_mapper};

#[derive(Debug)]
pub struct DataWithProof<T> {
    proofs: Vec<Proof>,
    height: i64,
    dummy: Option<T>,
}

pub trait Readable {
    fn read(buf: &[u8]) -> Result<Self> where Self: Default;
}

impl<T> DataWithProof<T> where T: Readable + Default {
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
        })
    }
}

