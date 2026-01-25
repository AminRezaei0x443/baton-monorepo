use crate::chain::{ChainInfo, CosmosChain, Error};
use crate::types::StrType;
use cosmos_sdk_proto::cosmos::base::tendermint::v1beta1::{
    AbciQueryRequest, AbciQueryResponse, service_client::ServiceClient as TendermintSC,
};
use cosmrs::auth::BaseAccount;
use cosmrs::bank::{MsgMultiSend, MsgSend, MultiSendIo};
use cosmrs::proto::cosmos::auth::v1beta1::QueryAccountRequest;
use cosmrs::proto::cosmos::auth::v1beta1::query_client::QueryClient as AuthQC;
use cosmrs::proto::cosmos::bank::v1beta1::query_client::QueryClient as BankQC;
use cosmrs::proto::cosmos::bank::v1beta1::{QueryAllBalancesRequest, QueryBalanceRequest};
use cosmrs::proto::cosmos::base::abci::v1beta1::TxResponse;
use cosmrs::proto::cosmos::tx::v1beta1::service_client::ServiceClient as TxSC;
use cosmrs::proto::cosmos::tx::v1beta1::{
    BroadcastMode, BroadcastTxRequest, GetTxRequest, GetTxsEventRequest,
};
use cosmrs::proto::traits::Message;
use cosmrs::tx::Msg;
use cosmrs::{AccountId, Amount, Any, Coin};
use ibc_proto::ibc::applications::transfer::v1::MsgTransfer;
use ibc_proto::ibc::core::channel::v1::query_client::QueryClient as ChannelQC;
use ibc_proto::ibc::core::channel::v1::{
    QueryNextSequenceReceiveRequest, QueryPacketAcknowledgementRequest, QueryPacketCommitmentRequest,
    QueryPacketReceiptRequest,
};
use ibc_proto::ibc::core::client::v1::query_client::QueryClient as ClientQC;
use ibc_proto::ibc::core::client::v1::{
    Height as IbcHeight, QueryClientStateRequest, QueryConsensusStateRequest,
};
use ibc_proto::ibc::core::commitment::v1::MerklePrefix;
use ibc_proto::ibc::core::connection::v1::query_client::QueryClient as ConnectionQC;
use ibc_proto::ibc::core::connection::v1::{ConnectionEnd, QueryConnectionRequest};
// use prost::Name; // unused
use std::time::{Duration, SystemTime, UNIX_EPOCH};
use std::u64;
use tendermint_rpc::Order;
use tendermint_rpc::query::Query;
use tonic::Request;
use tonic::metadata::MetadataValue;
use tonic::service::Interceptor;

fn height_interceptor(height: Option<u64>) -> impl Interceptor {
    move |mut req: Request<()>| {
        if let Some(height) = height {
            req.metadata_mut().insert(
                "x-cosmos-block-height",
                MetadataValue::try_from(height.to_string()).unwrap(),
            );
        }
        Ok(req)
    }
}

#[derive(Clone)]
pub struct CosmosChainWithGrpc {
    grpc_addr: String,
    info: ChainInfo,
}

impl CosmosChainWithGrpc {
    pub fn new<S1, S2, S3, S4>(
        grpc_addr: S1,
        chain_id: S2,
        chain_prefix: S3,
        chain_denom: S4,
    ) -> Self
    where
        S1: StrType,
        S2: StrType,
        S3: StrType,
        S4: StrType,
    {
        CosmosChainWithGrpc {
            grpc_addr: grpc_addr.as_ref().to_string(),
            info: ChainInfo {
                id: chain_id.as_ref().to_string(),
                prefix: chain_prefix.as_ref().to_string(),
                denom: chain_denom.as_ref().to_string(),
            },
        }
    }

    #[allow(dead_code)]
    pub fn grpc_addr(&self) -> &str {
        &self.grpc_addr
    }

    #[allow(dead_code)]
    fn parse_packet_key(key: &str) -> Result<(&str, &str, u64), Error> {
        let segments: Vec<&str> = key.split('/').collect();
        if segments.len() < 7 {
            return Err(Error::msg(format!("invalid packet key path: {key}")));
        }
        if segments[0] != "channelEnds" || segments[1] != "ports" || segments[3] != "channels" {
            return Err(Error::msg(format!("unexpected packet key layout: {key}")));
        }
        let port_id = segments[2];
        let channel_id = segments[4];
        let seq_raw = segments
            .get(6)
            .ok_or_else(|| Error::msg("missing packet sequence component"))?;
        let sequence = seq_raw.parse::<u64>().map_err(Error::std)?;
        Ok((port_id, channel_id, sequence))
    }

    #[allow(dead_code)]
    pub async fn query_packet_commitment_proof_from_key_string(
        &self,
        key: &str,
    ) -> Result<(Vec<u8>, Option<IbcHeight>, Vec<u8>), Error> {
        let (port_id, channel_id, sequence) = Self::parse_packet_key(key)?;
        let mut qc = ChannelQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let response = qc
            .packet_commitment(QueryPacketCommitmentRequest {
                port_id: port_id.to_string(),
                channel_id: channel_id.to_string(),
                sequence,
            })
            .await
            .map_err(Error::std)?
            .into_inner();
        Ok((response.commitment, response.proof_height, response.proof))
    }

    #[allow(dead_code)]
    pub async fn query_connection_with_proof(
        &self,
        connection_id: &str,
    ) -> Result<(ConnectionEnd, IbcHeight, Vec<u8>), Error> {
        // let mut qc = ConnectionQC::connect(self.grpc_addr.clone())
        //     .await
        //     .map_err(Error::std)?;

        let req = QueryConnectionRequest {
            connection_id: connection_id.to_string(),
        };

        let conn = tonic::transport::Endpoint::new(self.grpc_addr.clone())
            .unwrap()
            .connect()
            .await
            .unwrap();
        let mut qc = ConnectionQC::with_interceptor(conn, height_interceptor(Some(130538)));

        // println!("{:?}", hex::encode(req.encode_to_vec()));
        // let mut sc = ServiceClient::connect(self.grpc_addr.clone()).await.map_err(Error::std)?;
        // let rq = sc.abci_query(AbciQueryRequest {
        //     data: req.encode_to_vec(),
        //     path: QueryConnectionRequest::type_url().to_string(),
        //     height: 0,
        //     prove: true,
        // }).await.map_err(Error::std)?;
        // let j = rq.into_inner();
        // println!("{:?}", j);

        let response = qc.connection(req).await.map_err(Error::std)?.into_inner();
        println!("{:?}", response);
        let connection = response
            .connection
            .ok_or_else(|| Error::msg(format!("connection {connection_id} not found")))?;
        let proof_height = response
            .proof_height
            .ok_or_else(|| Error::msg("connection proof height missing"))?;
        if response.proof.is_empty() {
            return Err(Error::msg(format!(
                "expected non-empty connection proof for {connection_id}"
            )));
        }
        Ok((connection, proof_height, response.proof))
    }

    #[allow(dead_code)]
    pub async fn query_client_state_latest_height(
        &self,
        client_id: &str,
    ) -> Result<IbcHeight, Error> {
        self.query_client_state_at(client_id, None).await
    }

    pub async fn query_client_state_at(
        &self,
        client_id: &str,
        height: Option<u64>,
    ) -> Result<IbcHeight, Error> {
        let conn = tonic::transport::Endpoint::new(self.grpc_addr.clone())
            .unwrap()
            .connect()
            .await
            .unwrap();
        let mut qc = ClientQC::with_interceptor(conn, height_interceptor(height));

        let response = qc
            .client_state(QueryClientStateRequest {
                client_id: client_id.to_string(),
            })
            .await
            .map_err(Error::std)?
            .into_inner();

        let any_state = response
            .client_state
            .ok_or_else(|| Error::msg(format!("client state for {client_id} missing")))?;
        let client_state =
            ibc_proto::ibc::lightclients::tendermint::v1::ClientState::decode(&*any_state.value)
                .map_err(Error::std)?;
        let latest = client_state
            .latest_height
            .ok_or_else(|| Error::msg("client state missing latest height"))?;
        Ok(latest)
    }

    #[allow(dead_code)]
    pub async fn query_consensus_state_with_proof(
        &self,
        client_id: &str,
        height: IbcHeight,
    ) -> Result<(Vec<u8>, IbcHeight, Vec<u8>), Error> {
        let mut qc = ClientQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let response = qc
            .consensus_state(QueryConsensusStateRequest {
                client_id: client_id.to_string(),
                revision_number: height.revision_number,
                revision_height: height.revision_height,
                latest_height: false,
            })
            .await
            .map_err(Error::std)?
            .into_inner();

        let consensus_any = response
            .consensus_state
            .ok_or_else(|| Error::msg("missing consensus state value"))?;
        let proof_height = response
            .proof_height
            .ok_or_else(|| Error::msg("consensus proof height missing"))?;
        if response.proof.is_empty() {
            return Err(Error::msg(format!(
                "missing consensus proof for client {client_id}"
            )));
        }
        Ok((consensus_any.value, proof_height, response.proof))
    }

    // Fetch consensus state Any via gRPC without requiring proof (some nodes omit proofs in this API).
    pub async fn grpc_consensus_state_any(
        &self,
        client_id: &str,
        height: IbcHeight,
    ) -> Result<ibc_proto::google::protobuf::Any, Error> {
        let mut qc = ClientQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let response = qc
            .consensus_state(QueryConsensusStateRequest {
                client_id: client_id.to_string(),
                revision_number: height.revision_number,
                revision_height: height.revision_height,
                latest_height: false,
            })
            .await
            .map_err(Error::std)?
            .into_inner();

        let any = response
            .consensus_state
            .ok_or_else(|| Error::msg("missing consensus state value"))?;
        Ok(any)
    }

    #[allow(dead_code)]
    pub fn default_prefix() -> MerklePrefix {
        MerklePrefix {
            key_prefix: b"ibc".to_vec(),
        }
    }

    // ABCI query with proof via Tendermint service (gRPC)
    async fn abci_query_store_key(
        &self,
        module: &str,
        key: &[u8],
        height: Option<i64>,
    ) -> Result<AbciQueryResponse, Error> {
        let mut cli = TendermintSC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let path = format!("store/{}/key", module);
        let req = AbciQueryRequest {
            data: key.to_vec(),
            path,
            height: height.unwrap_or(0),
            prove: true,
        };
        let rsp = cli.abci_query(req).await.map_err(Error::std)?.into_inner();
        Ok(rsp)
    }

    pub async fn abci_query_ibc_key(
        &self,
        key: &[u8],
        height: Option<i64>,
    ) -> Result<AbciQueryResponse, Error> {
        self.abci_query_store_key("ibc", key, height).await
    }

    pub async fn abci_client_state_any(&self, client_id: &str) -> Result<Vec<u8>, Error> {
        let key = format!("clients/{}/clientState", client_id);
        let rsp = self.abci_query_ibc_key(key.as_bytes(), None).await?;
        Ok(rsp.value)
    }
}

impl CosmosChain for CosmosChainWithGrpc {
    async fn transfer_funds<S1, S2>(&self, from: S1, to: S2, amount: Coin) -> Result<Any, Error>
    where
        S1: StrType,
        S2: StrType,
    {
        let msg = MsgSend {
            from_address: from.as_ref().parse()?,
            to_address: to.as_ref().parse()?,
            amount: vec![amount],
        };
        let msg_any = msg.into_any()?;
        Ok(msg_any)
    }

    async fn batch_transfer_funds<S1, S2, S3>(
        &self,
        from: S1,
        outs: Vec<(S2, Amount)>,
        denom: S3,
    ) -> Result<Any, Error>
    where
        S1: StrType,
        S2: StrType,
        S3: StrType,
    {
        let from: AccountId = from.as_ref().parse()?;

        let outputs: Vec<MultiSendIo> = outs
            .iter()
            .map(|(to, am)| {
                Ok(MultiSendIo {
                    address: to.as_ref().parse()?, // may fail → Error
                    coins: vec![Coin::new(*am, denom.as_ref())?],
                })
            })
            .collect::<Result<Vec<_>, Error>>()?;
        let inputs = vec![MultiSendIo {
            address: from,
            coins: vec![Coin::new(
                outs.iter().map(|(_, am)| *am).sum::<Amount>(),
                denom.as_ref(),
            )?],
        }];
        let msg = MsgMultiSend { inputs, outputs };
        let msg_any = msg.into_any()?;
        Ok(msg_any)
    }

    async fn ibc_transfer<S1, S2, S3>(
        &self,
        from: S1,
        channel: S2,
        to: S3,
        amount: Coin,
    ) -> Result<Any, Error>
    where
        S1: StrType,
        S2: StrType,
        S3: StrType,
    {
        // NOTE: the type doesn't enforce it, but you should provide at least one of timeout_height
        // or timeout_timestamp fields. otherwise, the packet is not constructed and is thrown away
        // here we specify a default of 10 minutes.
        let timeout_ns: u64 = (SystemTime::now() + Duration::from_secs(6 * 60 * 60))
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos()
            .try_into()
            .unwrap();
        let msg = MsgTransfer {
            source_port: "transfer".to_string(),
            source_channel: channel.as_ref().to_string(),
            token: Some(amount.into()),
            sender: from.as_ref().to_string(),
            receiver: to.as_ref().to_string(),
            timeout_height: None,
            timeout_timestamp: timeout_ns,
            memo: "".to_string(),
        };
        Any::from_msg(&msg).map_err(Error::std)
    }

    async fn query_ibc_transfer<S>(&self, _channel: S, _seq_no: u64) -> Result<(), Error>
    where
        S: StrType,
    {
        todo!()
    }

    async fn query_balance<S1, S2>(&self, address: S1, denom: S2) -> Result<Coin, Error>
    where
        S1: StrType,
        S2: StrType,
    {
        let mut qc = BankQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let balance = qc
            .balance(QueryBalanceRequest {
                address: address.as_ref().to_string(),
                denom: denom.as_ref().to_string(),
            })
            .await
            .map_err(Error::std)?;
        let balance = balance
            .into_inner()
            .balance
            .ok_or(Error::msg("expected non-empty balance"))?;
        Ok(balance.try_into()?)
    }

    async fn query_all_balances<S>(&self, address: S) -> Result<Vec<Coin>, Error>
    where
        S: StrType,
    {
        let mut qc = BankQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let balance = qc
            .all_balances(QueryAllBalancesRequest {
                address: address.as_ref().to_string(),
                pagination: None,
                resolve_denom: false,
            })
            .await
            .map_err(Error::std)?;
        let balance = balance.into_inner().balances;
        Ok(balance.iter().map(|b| b.try_into().unwrap()).collect())
    }

    async fn query_account<S>(&self, address: S) -> Result<BaseAccount, Error>
    where
        S: StrType,
    {
        let mut qc = AuthQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let account_response = qc
            .account(QueryAccountRequest {
                address: address.as_ref().to_string(),
            })
            .await
            .map_err(Error::std)?;

        let account_response = account_response.into_inner();
        let raw_response = account_response
            .account
            .ok_or(Error::msg("expected non-empty balance"))?
            .value;
        let account = cosmrs::proto::cosmos::auth::v1beta1::BaseAccount::decode(&*raw_response)
            .map_err(Error::std)?;

        Ok(BaseAccount::try_from(account)?)
    }

    async fn send_and_wait(&self, tx_bytes: Vec<u8>) -> Result<TxResponse, Error> {
        let mut qc = TxSC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let rsp = qc
            .broadcast_tx(BroadcastTxRequest {
                tx_bytes,
                // Block mode waits for CheckTx and DeliverTx results
                mode: BroadcastMode::Sync.into(),
            })
            .await
            .map_err(Error::std)?;
        let rsp = rsp.into_inner();
        let rsp = rsp
            .tx_response
            .ok_or(Error::msg("expected non empty tx-response"))?;
        Ok(rsp)
    }

    async fn query_tx<S>(&self, tx_hash: S) -> Result<TxResponse, Error>
    where
        S: StrType,
    {
        let mut qc = TxSC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let rsp = qc
            .get_tx(GetTxRequest {
                hash: tx_hash.as_ref().to_string(),
            })
            .await
            .map_err(Error::std)?;
        rsp.into_inner()
            .tx_response
            .ok_or(Error::msg("expected non-empty tx-response"))
    }

    fn chain_info(&self) -> &ChainInfo {
        &self.info
    }
}

impl CosmosChainWithGrpc {
    pub async fn query_packet_acknowledgement(
        &self,
        port_id: &str,
        channel_id: &str,
        sequence: u64,
    ) -> Result<bool, Error> {
        let mut qc = ChannelQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        match qc
            .packet_acknowledgement(QueryPacketAcknowledgementRequest {
                port_id: port_id.to_string(),
                channel_id: channel_id.to_string(),
                sequence,
            })
            .await
        {
            Ok(resp) => {
                let ack = resp.into_inner().acknowledgement;
                Ok(!ack.is_empty())
            }
            Err(_status) => {
                println!("[ack-err] {}", _status);
                Ok(false)
            }
        }
    }

    pub async fn query_ack_via_txs_event(&self, sequence: u64) -> Result<bool, Error> {
        // gRPC: cosmos.tx.v1beta1.Service/GetTxsEvent with event filter
        // Use acknowledge_packet on source; for dest use write_acknowledgement
        let mut qc = TxSC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let request = GetTxsEventRequest {
            events: vec![format!("acknowledge_packet.packet_sequence={}", sequence)],
            pagination: None,
            order_by: 1, // ORDER_BY_DESC
            page: 1,
            limit: 1,
            query: "".to_string(),
        };
        let resp = qc
            .get_txs_event(request)
            .await
            .map_err(Error::std)?
            .into_inner();
        Ok(!resp.tx_responses.is_empty())
    }

    pub async fn search_send_packet_txs(
        &self,
        src_port: &str,
        src_channel: &str,
        min_height_exclusive: u64,
        limit: usize,
    ) -> Result<Vec<(u64, Vec<tendermint_proto::abci::Event>)>, Error> {
        // Tendermint RPC tx_search with event filter; load all pages.
        let mut qc = TxSC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;

        let mut page: u64 = 1;
        let per_page: u64 = 10; // tendermint max per page
        let mut out: Vec<(u64, Vec<tendermint_proto::abci::Event>)> = Vec::new();
        loop {
            println!("loading page: {page}, per page : {per_page}");

            let request = GetTxsEventRequest {
                events: vec![
                    format!("tx.height={}", min_height_exclusive),
                ],
                pagination: None,
                order_by: 0, // ORDER_BY_ASC
                page,
                limit: per_page,
                query: "".to_string(),
            };
            let resp = qc
                .get_txs_event(request)
                .await
                .map_err(Error::std)?
                .into_inner();


            let count_before = out.len();
            out.extend(resp.tx_responses.into_iter().map(|tx| (tx.height as u64, tx.events)));

            let total = resp.total as usize;
            println!("loaded page: {page}, per page : {per_page}, total: {total}");
            if out.len() >= total || out.len() == count_before || page == u64::MAX {
                break;
            }
            page = page.saturating_add(1);
        }
        Ok(out)
    }

    pub async fn query_ack_via_txs_event_meta(
        &self,
        sequence: u64,
    ) -> Result<Option<(i64, String)>, Error> {
        let mut qc = TxSC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let request = GetTxsEventRequest {
            events: vec![format!("acknowledge_packet.packet_sequence={}", sequence)],
            pagination: None,
            order_by: 1, // ORDER_BY_DESC
            page: 1,
            limit: 1,
            query: "".to_string(),
        };
        let resp = qc
            .get_txs_event(request)
            .await
            .map_err(Error::std)?
            .into_inner();

        if let Some(txr) = resp.tx_responses.into_iter().next() {
            let height = txr.height;
            let txhash = txr.txhash;
            return Ok(Some((height, txhash)));
        }
        Ok(None)
    }

    pub async fn query_packet_receipt(
        &self,
        port_id: &str,
        channel_id: &str,
        sequence: u64,
    ) -> Result<bool, Error> {
        let mut qc = ChannelQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        match qc
            .packet_receipt(QueryPacketReceiptRequest {
                port_id: port_id.to_string(),
                channel_id: channel_id.to_string(),
                sequence,
            })
            .await
        {
            Ok(resp) => Ok(resp.into_inner().received),
            Err(_status) => Ok(false),
        }
    }

    pub async fn has_packet_commitment(
        &self,
        port_id: &str,
        channel_id: &str,
        sequence: u64,
    ) -> Result<bool, Error> {
        let mut qc = ChannelQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        match qc
            .packet_commitment(QueryPacketCommitmentRequest {
                port_id: port_id.to_string(),
                channel_id: channel_id.to_string(),
                sequence,
            })
            .await
        {
            Ok(resp) => Ok(!resp.into_inner().commitment.is_empty()),
            Err(_status) => Ok(false),
        }
    }

    pub async fn query_next_sequence_receive(
        &self,
        port_id: &str,
        channel_id: &str,
    ) -> Result<u64, Error> {
        let mut qc = ChannelQC::connect(self.grpc_addr.clone())
            .await
            .map_err(Error::std)?;
        let resp = qc
            .next_sequence_receive(QueryNextSequenceReceiveRequest {
                port_id: port_id.to_string(),
                channel_id: channel_id.to_string(),
            })
            .await
            .map_err(Error::std)?
            .into_inner();
        Ok(resp.next_sequence_receive)
    }
}
