use std::collections::BTreeMap;

use crate::ibc_config::{Hop, IbcPath};
use crate::ics033::{MultihopProver, packet_acknowledgement_key, packet_commitment_key};
use ibc_proto::ibc::core::client::v1::Height as IbcHeight;
use xroute_cosmos::chain::Error;
use xroute_cosmos::grpc::CosmosChainWithGrpc;

/// A lightweight relayer that assembles multi-hop proofs purely over gRPC.
///
/// The relayer expects the caller to provide a fully specified [`IbcPath`]
/// describing the clients and connections along the multi-hop route, and a set
/// of [`CosmosChainWithGrpc`] handles for every chain referenced by that path.
#[allow(dead_code)]
pub struct GrpcRelayer {
    chains: BTreeMap<String, CosmosChainWithGrpc>,
    path: IbcPath,
    chain_sequence: Vec<String>,
    connection_hops: Vec<String>,
}

#[allow(dead_code)]
impl GrpcRelayer {
    /// Construct a new relayer for the supplied path.
    pub fn new(
        chains: BTreeMap<String, CosmosChainWithGrpc>,
        path: IbcPath,
    ) -> Result<Self, Error> {
        if chains.is_empty() {
            return Err(Error::msg("at least one chain definition is required"));
        }

        let mut chain_sequence = Vec::with_capacity(path.hops.len() + 2);
        chain_sequence.push(path.src.chain_id.clone());
        for hop in &path.hops {
            chain_sequence.push(hop.chain_id.clone());
        }
        chain_sequence.push(path.dst.chain_id.clone());

        for chain_id in &chain_sequence {
            if !chains.contains_key(chain_id) {
                return Err(Error::msg(format!(
                    "chain {} required by path but not provided",
                    chain_id
                )));
            }
        }

        let mut connection_hops = Vec::with_capacity(path.hops.len() + 1);
        for hop in &path.hops {
            connection_hops.push(Self::extract_prev_connection_id(hop)?);
        }
        connection_hops.push(path.dst.connection_id.clone());

        if connection_hops.iter().any(|id| id.trim().is_empty()) {
            return Err(Error::msg("connection hop identifiers must be non-empty"));
        }

        Ok(Self {
            chains,
            path,
            chain_sequence,
            connection_hops,
        })
    }

    fn extract_prev_connection_id(hop: &Hop) -> Result<String, Error> {
        hop.path_ends
            .first()
            .map(|end| end.connection_id.clone())
            .ok_or_else(|| {
                Error::msg(format!(
                    "hop {} missing connection to previous chain",
                    hop.chain_id
                ))
            })
    }

    /// Ordered list of chain IDs traversed when relaying from source to destination.
    pub fn chain_sequence(&self) -> &[String] {
        &self.chain_sequence
    }

    /// Connection identifiers used when proving across hops (excluding the source connection).
    pub fn connection_hops(&self) -> &[String] {
        &self.connection_hops
    }

    /// Access to the underlying [`IbcPath`] configuration.
    pub fn path(&self) -> &IbcPath {
        &self.path
    }

    fn ordered_chains(&self) -> Vec<(String, CosmosChainWithGrpc)> {
        self.chain_sequence
            .iter()
            .filter_map(|id| {
                self.chains
                    .get(id)
                    .cloned()
                    .map(|chain| (id.clone(), chain))
            })
            .collect()
    }

    /// Build a multi-hop proof for the packet commitment stored under the given (port, channel, sequence).
    pub async fn build_packet_commitment_proof(
        &self,
        port_id: &str,
        channel_id: &str,
        sequence: u64,
        include_value: bool,
        key_proof_height_on_src: Option<u64>,
        hop_proof_height_on_mid: Option<u64>,
    ) -> Result<(Vec<u8>, IbcHeight), Error> {
        let key = packet_commitment_key(port_id, channel_id, sequence);
        let chains = self.ordered_chains();
        if chains.len() != self.chain_sequence.len() {
            return Err(Error::msg(
                "failed to resolve chain handles for multi-hop path",
            ));
        }
        MultihopProver::build_packet_proof(
            &chains,
            &self.connection_hops,
            key,
            include_value,
            key_proof_height_on_src,
            hop_proof_height_on_mid,
        )
        .await
    }

    pub async fn build_packet_ack_proof(
        &self,
        port_id: &str,
        channel_id: &str,
        sequence: u64,
        include_value: bool,
        key_proof_height_on_src: Option<u64>,
        hop_proof_height_on_mid: Option<u64>,
    ) -> Result<(Vec<u8>, IbcHeight), Error> {
        let key = packet_acknowledgement_key(port_id, channel_id, sequence);
        let chains = self.ordered_chains();
        if chains.len() != self.chain_sequence.len() {
            return Err(Error::msg(
                "failed to resolve chain handles for multi-hop path",
            ));
        }
        MultihopProver::build_packet_proof(
            &chains,
            &self.connection_hops,
            key,
            include_value,
            key_proof_height_on_src,
            hop_proof_height_on_mid,
        )
        .await
    }
}
