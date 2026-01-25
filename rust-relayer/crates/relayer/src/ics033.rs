use crate::mhproto as mh;
use ibc_proto::ibc::core::client::v1::Height as IbcHeight;
use ibc_proto::ibc::core::commitment::v1::MerkleProof as IbcMerkleProof;
use ics23::commitment_proof::Proof::Exist;
use ics23::{
    CommitmentProof as Ics23CommitmentProof, HostFunctionsManager, HostFunctionsProvider,
    calculate_existence_root,
};
use prost::Message;
use xroute_cosmos::chain::Error;
use xroute_cosmos::grpc::CosmosChainWithGrpc;

// Minimal host path helpers (ICS-24 style) used to construct Merkle paths.
#[allow(dead_code)]
pub fn packet_commitment_key(port_id: &str, channel_id: &str, sequence: u64) -> String {
    format!(
        "commitments/ports/{}/channels/{}/sequences/{}",
        port_id, channel_id, sequence
    )
}

#[allow(dead_code)]
pub fn packet_acknowledgement_key(port_id: &str, channel_id: &str, sequence: u64) -> String {
    // ICS-24 standard path for packet acknowledgements mirrors packet commitments:
    // acknowledgements are stored under: acks/ports/{port}/channels/{channel}/sequences/{seq}
    format!(
        "acks/ports/{}/channels/{}/sequences/{}",
        port_id, channel_id, sequence
    )
}

#[allow(dead_code)]
pub fn connection_key(connection_id: &str) -> String {
    format!("connections/{}", connection_id)
}

#[allow(dead_code)]
pub fn consensus_state_key(client_id: &str, height: IbcHeight) -> String {
    format!(
        "clients/{}/consensusStates/{}-{}",
        client_id, height.revision_number, height.revision_height
    )
}

#[allow(dead_code)]
fn merkle_path_from_key(path: &str) -> Vec<String> {
    path.split('/')
        .filter(|segment| !segment.is_empty())
        .map(|s| s.to_string())
        .collect()
}

#[derive(Debug, Clone)]
#[allow(dead_code)]
pub struct MultihopProver;

#[allow(dead_code)]
impl MultihopProver {
    pub async fn build_packet_proof(
        chains_ordered: &[(String, CosmosChainWithGrpc)], // [src, hop1, ..., dst]
        connection_hops: &[String], // length = number of chains minus 1, ordered dst->src or src->dst?
        key_on_source: String,
        include_value: bool,
        key_proof_height_on_src: Option<u64>,
        hop_proof_height_on_mid: Option<u64>,
    ) -> Result<(Vec<u8>, IbcHeight), Error> {
        if chains_ordered.len() < 2 {
            return Err(Error::msg("need at least 2 chains for multihop"));
        }

        // We assume connection_hops is ordered from source->...->dest corresponding to chains_ordered[1..]
        if connection_hops.len() != chains_ordered.len() - 1 {
            return Err(Error::msg("connection_hops length invalid"));
        }

        // 1) Key proof on source chain via ABCI query with proof
        let (_src_id, src_chain) = &chains_ordered[0];
        let abci_key = src_chain
            .abci_query_ibc_key(
                key_on_source.as_bytes(),
                key_proof_height_on_src.map(|h| h as i64),
            )
            .await
            .map_err(|e| Error::msg(format!("abci key proof: {e:?}")))?;
        let commitment = abci_key.value.clone();
        let key_proof_height = Some(IbcHeight {
            revision_number: 0,
            revision_height: abci_key.height as u64,
        });
        let mut key_proof = Vec::new();
        if let Some(pops) = &abci_key.proof_ops {
            // Some nodes return proof ops in the order [multistore, iavl];
            // ibc-go expects proofs ordered from lowest->highest subtree, i.e. [iavl, multistore].
            // Reorder if necessary by inspecting op.type strings.
            #[derive(Clone)]
            struct Op<'a> {
                t: &'a str,
                data: &'a [u8],
            }
            let mut ops: Vec<Op> = Vec::new();
            for op in &pops.ops {
                let t = op.r#type.as_str();
                ops.push(Op { t, data: &op.data });
            }
            // Partition by type: iavl first, then others (e.g., multistore)
            let mut ordered: Vec<Op> = Vec::with_capacity(ops.len());
            // iavl op names can vary by version; match substrings conservatively
            for is_iavl in [true, false] {
                for o in ops.iter() {
                    let is_iavl_op = o.t.contains("iavl") || o.t.contains("IAVL");
                    if is_iavl == is_iavl_op {
                        ordered.push(o.clone());
                    }
                }
            }
            let mut proofs = Vec::new();
            let hh = HostFunctionsManager::sha2_256(abci_key.value.as_ref());
            println!("{:?}", hex::encode(hh));
            println!("{:?}", hex::encode(abci_key.value));
            // ordered.reverse();
            for o in ordered {
                let cp = Ics23CommitmentProof::decode(o.data).map_err(Error::std)?;
                if let Some(Exist(px)) = cp.clone().proof {
                    let cr = calculate_existence_root::<HostFunctionsManager>(&px)
                        .unwrap()
                        .to_vec();
                    println!("[proof] existence_root: {:?}", hex::encode(cr));
                    println!("[existant value] p: {:?}", hex::encode(px.value));
                }
                proofs.push(cp);
            }
            let mp = IbcMerkleProof { proofs };
            mp.encode(&mut key_proof).map_err(Error::std)?;
        }
        let key_ops = abci_key
            .proof_ops
            .as_ref()
            .map(|o| o.ops.len())
            .unwrap_or(0);
        println!(
            "[PROOF:KEY] key={} height={} val_len={} ops={}",
            key_on_source,
            key_proof_height_on_src.unwrap_or(0),
            commitment.len(),
            key_ops
        );

        let key_value = if include_value {
            commitment
        } else {
            Vec::new()
        };
        // For key proof, SDK expects two segments: ["ibc", "<full key path>"]
        let mut prefixed = vec!["ibc".to_string()];
        prefixed.push(key_on_source.clone());
        prefixed.reverse();
        let key_proof_pd = mh::MultihopProof {
            proof: key_proof,
            value: key_value,
            prefixed_key: Some(mh::MerklePath { key_path: prefixed }),
        };

        // 2) Intermediate proofs: for each index i from 1..(N-1)
        // On chain i, prove: consensus state of chain i-1 and connection end Conn(i, i-1)
        let mut consensus_proofs: Vec<mh::MultihopProof> = Vec::new();
        let mut connection_proofs: Vec<mh::MultihopProof> = Vec::new();
        let mut consensus_heights: Vec<u64> = Vec::new();

        let mut final_proof_height: Option<IbcHeight> = None;
        // Per spec, stop at the second-to-last chain (exclude destination)
        let last_intermediate = chains_ordered.len().saturating_sub(1);
        for i in 1..last_intermediate {
            let (chain_i_id, chain_i) = &chains_ordered[i];
            let conn_id = &connection_hops[i - 1];
            // Connection end proof via ABCI
            let conn_key_path = connection_key(conn_id);
            let conn_abci = chain_i
                .abci_query_ibc_key(
                    conn_key_path.as_bytes(),
                    hop_proof_height_on_mid.map(|h| h as i64),
                )
                .await?;
            // Do not re-encode connection end; use the exact stored bytes for value to
            // ensure the proof commits to identical bytes as in the IBC store.
            let mut conn: ibc_proto::ibc::core::connection::v1::ConnectionEnd = Default::default();
            if !conn_abci.value.is_empty() {
                conn =
                    ibc_proto::ibc::core::connection::v1::ConnectionEnd::decode(&*conn_abci.value)
                        .map_err(Error::std)?;
            }
            let mut conn_proof = Vec::new();
            if let Some(pops) = &conn_abci.proof_ops {
                let mut proofs = Vec::new();
                for op in &pops.ops {
                    let cp = Ics23CommitmentProof::decode(&*op.data).map_err(Error::std)?;
                    proofs.push(cp);
                }
                let mp = IbcMerkleProof { proofs };
                mp.encode(&mut conn_proof).map_err(Error::std)?;
            }
            let conn_ops = conn_abci
                .proof_ops
                .as_ref()
                .map(|o| o.ops.len())
                .unwrap_or(0);
            println!(
                "[PROOF:CONN] chain={} conn_id={} height={} resp_val_len={} ops={}",
                chain_i_id,
                conn_id,
                hop_proof_height_on_mid.unwrap_or(0),
                conn_abci.value.len(),
                conn_ops
            );

            // prove consensus state for client on chain_i which tracks chain_{i-1}
            let client_id = conn.client_id.clone();
            // Use consensus height on the previous chain that is guaranteed to exist.
            // If the packet was committed at height N on the source, update clients to N+1;
            // therefore the stored consensus state on chain_i for chain_{i-1} is at N+1.
            let picked = IbcHeight {
                revision_number: 0,
                revision_height: key_proof_height_on_src
                    .ok_or_else(|| Error::msg("missing key_proof_height_on_src (ph_A)"))?
                    .saturating_add(1),
            };
            // Consensus state proof via ABCI at the picked height
            let cs_key_path = consensus_state_key(&client_id, picked);
            let cs_abci = chain_i
                .abci_query_ibc_key(
                    cs_key_path.as_bytes(),
                    hop_proof_height_on_mid.map(|h| (h) as i64),
                )
                .await?;
            // Use the ABci value at the pinned height to ensure it matches store bytes exactly
            let cs_value = cs_abci.value.clone();
            let mut cs_proof = Vec::new();
            if let Some(pops) = &cs_abci.proof_ops {
                let mut proofs = Vec::new();
                for op in &pops.ops {
                    let cp = Ics23CommitmentProof::decode(&*op.data).map_err(Error::std)?;
                    proofs.push(cp);
                }
                let mp = IbcMerkleProof { proofs };
                mp.encode(&mut cs_proof).map_err(Error::std)?;
            }
            let cs_proof_height = hop_proof_height_on_mid
                .map(|h| IbcHeight {
                    revision_number: 0,
                    revision_height: h,
                })
                .unwrap_or(IbcHeight {
                    revision_number: 0,
                    revision_height: cs_abci.height as u64,
                });
            let cons_ops = cs_abci.proof_ops.as_ref().map(|o| o.ops.len()).unwrap_or(0);
            println!(
                "[PROOF:CONS] chain={} client={} key={} proof_height={} val_len={} ops={}",
                chain_i_id,
                client_id,
                cs_key_path,
                cs_proof_height.revision_height,
                cs_value.len(),
                cons_ops
            );

            // For consensus proof, SDK expects two segments: ["ibc", "clients/<id>/consensusStates/<rev>"]
            let mut cs_prefixed = vec!["ibc".to_string()];
            cs_prefixed.push(format!(
                "clients/{}/consensusStates/{}-{}",
                client_id, picked.revision_number, picked.revision_height
            ));
            consensus_proofs.push(mh::MultihopProof {
                proof: cs_proof,
                value: cs_value,
                prefixed_key: Some(mh::MerklePath {
                    key_path: cs_prefixed,
                }),
            });
            consensus_heights.push(picked.revision_height);

            // Use the raw store bytes for the connection end value
            let conn_bytes = conn_abci.value.clone();
            let mut conn_prefixed = vec!["ibc".to_string()];
            conn_prefixed.push(format!("connections/{}", conn_id));
            connection_proofs.push(mh::MultihopProof {
                proof: conn_proof,
                value: conn_bytes,
                prefixed_key: Some(mh::MerklePath {
                    key_path: conn_prefixed,
                }),
            });

            // Record proof heights and set final proof height for MsgRecvPacket
            if cs_proof_height.revision_height == 0 {
                return Err(Error::msg(format!(
                    "consensus proof height for client {} on {} is zero",
                    client_id, chain_i_id
                )));
            }
            final_proof_height = Some(cs_proof_height);
        }

        // Align proof counts with chain expectations; keep the first N hops starting from the first intermediate (closest to source)
        // - connectionProofs length must equal (connectionHops.len() - 1)
        // - consensusProofs length must equal connectionProofs length
        let expected_conn_count = if connection_hops.is_empty() {
            0
        } else {
            connection_hops.len() - 1
        };
        if connection_proofs.len() > expected_conn_count {
            connection_proofs.truncate(expected_conn_count);
        }
        if consensus_proofs.len() > expected_conn_count {
            consensus_proofs.truncate(expected_conn_count);
        }
        if consensus_heights.len() > expected_conn_count {
            consensus_heights.truncate(expected_conn_count);
        }

        // Overall proof height equals the mid-hop proof height (ph_B)
        let proof_height = hop_proof_height_on_mid
            .map(|h| IbcHeight {
                revision_number: 0,
                revision_height: h,
            })
            .or(final_proof_height)
            .or(key_proof_height)
            .unwrap_or(IbcHeight {
                revision_number: 0,
                revision_height: 0,
            });

        // Reverse consensus heights to match ibc-go expectation
        consensus_heights.reverse();
        println!(
            "[PROOF:RESULT] proof_height={} cons_heights={:?}",
            proof_height.revision_height, consensus_heights
        );
        let msg = mh::MsgMultihopProofs {
            key_proof: Some(key_proof_pd),
            connection_proofs,
            consensus_proofs,
            consensus_heights,
            policy_proofs: vec![],
        };
        let bytes = Message::encode_to_vec(&msg);
        Ok((bytes, proof_height))
    }
}
