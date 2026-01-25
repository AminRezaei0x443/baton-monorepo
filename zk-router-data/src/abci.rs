use anyhow::{bail, Result};
use cosmos_sdk_proto::cosmos::base::tendermint::v1beta1::AbciQueryRequest;
use cosmos_sdk_proto::cosmos::base::tendermint::v1beta1::service_client::ServiceClient;
use cosmos_sdk_proto::ibc::lightclients::tendermint::v1::ClientState;
use tendermint_light_client_verifier::types::SignedHeader;
use tonic::transport::Channel;

use crate::abci_rpc::{AbciRequest, AbciResult, CommitRequest, CommitResponse};
use crate::ez_types::{ConnectionEnd, TendermintClientState};
use crate::proof::{DataWithProof, Readable};
use crate::rpc::request;
use crate::types::{AMsg, RMsg};

#[derive(PartialEq)]
pub enum CollectionEngine {
    RPC,
    GPRC,
}

pub struct RouterDataCollector {
    grpc_addr: Option<String>,
    rpc_addr: Option<String>,
    mode: CollectionEngine,
    cli: ServiceClient<Channel>,
    height: Option<i64>,
}

impl RouterDataCollector {
    pub async fn new_grpc(grpc_addr: String) -> Result<RouterDataCollector> {
        let cli = ServiceClient::connect(grpc_addr.clone()).await?;
        let rd = RouterDataCollector {
            grpc_addr: Some(grpc_addr),
            rpc_addr: None,
            cli,
            mode: CollectionEngine::GPRC,
            height: None,
        };
        return Ok(rd);
    }

    pub async fn new_rpc(rpc_addr: String) -> Result<RouterDataCollector> {
        let cli = ServiceClient::connect(rpc_addr.clone()).await?;
        let rd = RouterDataCollector {
            grpc_addr: None,
            rpc_addr: Some(rpc_addr),
            cli,
            mode: CollectionEngine::RPC,
            height: None,
        };
        return Ok(rd);
    }

    pub fn with_height(mut self, height: i64) -> RouterDataCollector {
        self.height = Some(height);
        self
    }

    pub async fn make_abci_request<T: Readable + Default>(mut self, path: String, data: Vec<u8>, height: Option<i64>) -> Result<DataWithProof<T>> {
        if self.mode == CollectionEngine::GPRC {
            let rb = AbciQueryRequest {
                data,
                path: path.to_string(),
                height: height.unwrap_or(self.height.unwrap_or(0)),
                prove: true,
            };
            let r = tonic::Request::new(rb);
            let rsp = self.cli.abci_query(r).await?;
            let abci_rsp = rsp.into_inner();
            let dwp = DataWithProof::<T>::from_abci_response(abci_rsp)?;
            return Ok(dwp);
        } else if self.mode == CollectionEngine::RPC {
            if self.rpc_addr.is_none() {
                bail!("Empty rpc addr!")
            }
            let rb = AbciRequest {
                path: path.to_string(),
                data: hex::encode(data),
                height: height.unwrap_or(self.height.unwrap_or(0)).to_string(),
                prove: true,
            };
            let z: Option<AbciResult> = request(self.rpc_addr.unwrap(), "abci_query".to_string(), rb, Some("id".to_string())).await?;
            if z.is_none() {
                bail!("Invalid response")
            }
            let x = z.unwrap();
            if x.response.is_none() {
                bail!("Invalid response")
            }
            let dwp = DataWithProof::<T>::from_abci_response_rpc(x.response.unwrap())?;
            return Ok(dwp);
        }
        bail!("Not supported engine!")
    }
    pub async fn query_store<T: Readable + Default>(self, key: String, module: String, height: Option<i64>) -> Result<DataWithProof<T>> {
        let d = format!("store/{}/key", module);
        self.make_abci_request(d, key.as_bytes().to_vec(), height).await
    }

    pub async fn get_next_seq_no_conn(self) -> Result<DataWithProof<u64>> {
        self.query_store::<u64>("nextConnectionSequence".to_string(), "ibc".to_string(), None).await
    }
    pub async fn get_next_seq_no_client(self) -> Result<DataWithProof<u64>> {
        self.query_store::<u64>("nextClientSequence".to_string(), "ibc".to_string(), None).await
    }
    pub async fn get_connection(self, id: String) -> Result<DataWithProof<RMsg<ConnectionEnd>>> {
        self.query_store::<RMsg<ConnectionEnd>>(format!("connections/{id}"), "ibc".to_string(), None).await
    }

    pub async fn get_tendermint_client_state(self, id: String) -> Result<DataWithProof<AMsg<TendermintClientState>>> {
        self.query_store::<AMsg<TendermintClientState>>(format!("clients/{id}/clientState"), "ibc".to_string(), None).await
    }

    pub async fn get_signed_header(self, height: Option<u64>) -> Result<SignedHeader> {
        if self.rpc_addr.is_none() {
            bail!("This is rpc only request!")
        }
        let r = CommitRequest{height};
        let z: Option<CommitResponse> = request(self.rpc_addr.unwrap(), "commit".to_string(), r, Some("id".to_string())).await?;
        if z.is_none() {
            bail!("Invalid response")
        }
        Ok(z.unwrap().signed_header)
    }

}

