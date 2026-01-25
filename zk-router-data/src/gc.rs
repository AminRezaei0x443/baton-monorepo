use anyhow::{Result};
use cosmos_sdk_proto::ibc::core::channel::v1::query_client::{QueryClient as ChannelQC};
use cosmos_sdk_proto::ibc::core::channel::v1::{QueryChannelsRequest, QueryChannelsResponse};
use cosmos_sdk_proto::ibc::core::connection::v1::query_client::{QueryClient as ConnQC};
use cosmos_sdk_proto::ibc::core::client::v1::query_client::{QueryClient as ClientQC};
use cosmos_sdk_proto::ibc::core::client::v1::{QueryClientStatesRequest, QueryClientStatesResponse};
use cosmos_sdk_proto::ibc::core::connection::v1::{QueryConnectionsRequest, QueryConnectionsResponse};
use prost::Message;
use crate::abci::RouterDataCollector;
use crate::cosmos_types::ConfigResponse;
use crate::types::RMsg;

pub struct GeneralDataCollector {
    dc: RouterDataCollector,
    grpc_addr: Option<String>
}

impl GeneralDataCollector {
    pub async fn new_rpc(rpc_addr: String) -> Result<GeneralDataCollector> {
        let rd = GeneralDataCollector {
            dc: RouterDataCollector::new_rpc(rpc_addr).await?,
            grpc_addr: None
        };
        return Ok(rd);
    }

    pub async fn new_grpc(grpc_addr: String) -> Result<GeneralDataCollector> {
        let rd = GeneralDataCollector {
            dc: RouterDataCollector::new_grpc(grpc_addr.clone()).await?,
            grpc_addr: Some(grpc_addr)
        };
        return Ok(rd);
    }

    pub async fn get_clients(self) -> Result<QueryClientStatesResponse> {
        let rq = QueryClientStatesRequest{
            pagination: None,
        };
        let d = rq.encode_to_vec();
        let q = self.dc.make_abci_request::<RMsg<QueryClientStatesResponse>>("/ibc.core.client.v1.Query/ClientStates".to_string(), d, None).await?;
        let x = q.read_data()?.data;
        Ok(x)
    }

    pub async fn get_connections(self) -> Result<QueryConnectionsResponse> {
        let rq = QueryConnectionsRequest{
            pagination: None,
        };
        let d = rq.encode_to_vec();
        let q = self.dc.make_abci_request::<RMsg<QueryConnectionsResponse>>("/ibc.core.connection.v1.Query/Connections".to_string(), d, None).await?;
        let x = q.read_data()?.data;
        Ok(x)
    }
    
    pub async fn get_config(self) -> Result<ConfigResponse> {
        let d: Vec<u8> = Vec::new();
        let q = self.dc.make_abci_request::<RMsg<ConfigResponse>>("/cosmos.base.node.v1beta1.Service/Config".to_string(), d, None).await?;
        let x = q.read_data()?.data;
        Ok(x)
    }

    pub async fn get_clients_grpc(self) -> Result<QueryClientStatesResponse> {
        let mut qc= ClientQC::connect(self.grpc_addr.unwrap()).await?;
        let rq = QueryClientStatesRequest{
            pagination: None,
        };
        let r = tonic::Request::new(rq);
        let rsp = qc.client_states(r).await?;
        let inner_rsp = rsp.into_inner();
        Ok(inner_rsp)
    }
    pub async fn get_connections_grpc(self) -> Result<QueryConnectionsResponse> {
        let mut qc= ConnQC::connect(self.grpc_addr.unwrap()).await?;
        let rq = QueryConnectionsRequest{
            pagination: None,
        };
        let r = tonic::Request::new(rq);
        let rsp = qc.connections(r).await?;
        let inner_rsp = rsp.into_inner();
        Ok(inner_rsp)
    }
    pub async fn get_channels_grpc(self) -> Result<QueryChannelsResponse> {
        let mut qc= ChannelQC::connect(self.grpc_addr.unwrap()).await?;
        let rq = QueryChannelsRequest{
            pagination: None,
        };
        let r = tonic::Request::new(rq);
        let rsp = qc.channels(r).await?;
        let inner_rsp = rsp.into_inner();
        Ok(inner_rsp)
    }

}

