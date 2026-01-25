// TODO: remove this and a proper impl interface
#![expect(unused)]

use crate::chain::{ChainInfo, CosmosChain, Error};
use crate::types::StrType;
use cosmrs::auth::BaseAccount;
use cosmrs::proto::cosmos::base::abci::v1beta1::TxResponse;
use cosmrs::rpc::Client;
use cosmrs::rpc::endpoint::tx::Response as RTxResponse;
use cosmrs::tendermint::Hash;
use cosmrs::tendermint::block::Height as TMHeight;
use cosmrs::{Amount, Any, Coin};
use ibc_proto::ibc::core::client::v1::Height as IbcHeight;
use ibc_proto::ibc::lightclients::tendermint::v1::Header as TmHeader;
use std::str::FromStr;
use tendermint::PublicKey;
use tendermint_proto::crypto as tmcrypto;
use tendermint_proto::types as tmproto;
use tendermint_rpc::Order;
use tendermint_rpc::query::Query;
use tendermint_rpc::{Client as TMClient, HttpClient as TMHttpClient, Paging};

#[derive(Clone)]
pub struct CosmosChainWithRpc {
    rpc_addr: String,
    info: ChainInfo,
}

impl CosmosChainWithRpc {
    pub fn new<S1, S2, S3, S4>(
        rpc_addr: S1,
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
        CosmosChainWithRpc {
            rpc_addr: rpc_addr.as_ref().to_string(),
            info: ChainInfo {
                id: chain_id.as_ref().to_string(),
                prefix: chain_prefix.as_ref().to_string(),
                denom: chain_denom.as_ref().to_string(),
            },
        }
    }
}

impl CosmosChain for CosmosChainWithRpc {
    async fn transfer_funds<S1, S2>(&self, from: S1, to: S2, amount: Coin) -> Result<Any, Error>
    where
        S1: StrType,
        S2: StrType,
    {
        todo!()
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
        todo!()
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
        todo!()
    }

    async fn query_ibc_transfer<S>(&self, channel: S, seq_no: u64) -> Result<(), Error>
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
        todo!()
    }

    async fn query_all_balances<S>(&self, address: S) -> Result<Vec<Coin>, Error>
    where
        S: StrType,
    {
        todo!()
    }

    async fn query_account<S>(&self, address: S) -> Result<BaseAccount, Error>
    where
        S: StrType,
    {
        todo!()
    }

    async fn send_and_wait(&self, tx_bytes: Vec<u8>) -> Result<TxResponse, Error> {
        todo!()
    }

    async fn query_tx<S>(&self, tx_hash: S) -> Result<TxResponse, Error>
    where
        S: StrType,
    {
        todo!()
    }

    fn chain_info(&self) -> &ChainInfo {
        &self.info
    }
}

impl CosmosChainWithRpc {
    pub async fn get_tx_by_hash<S>(&self, tx_hash: S) -> Result<RTxResponse, Error>
    where
        S: StrType,
    {
        let rpc_client =
            cosmrs::rpc::client::HttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let tx = rpc_client
            .tx(Hash::from_str(tx_hash.as_ref()).map_err(Error::std)?, false)
            .await
            .map_err(Error::std)?;
        Ok(tx)
    }

    pub async fn get_block_time_ms(&self, height: u64) -> Result<u128, Error> {
        let rpc_client =
            cosmrs::rpc::client::HttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        // Tendermint height type
        let h = TMHeight::try_from(height).map_err(Error::std)?;
        let resp = rpc_client.block(h).await.map_err(Error::std)?;
        let t = resp.block.header.time;
        // Convert to milliseconds since UNIX_EPOCH (second precision)
        let secs = t.unix_timestamp();
        let ms = (secs as i128) * 1000;
        Ok(ms as u128)
    }

    pub async fn latest_height(&self) -> Result<u64, Error> {
        let rpc_client =
            cosmrs::rpc::client::HttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let status = rpc_client.status().await.map_err(Error::std)?;
        Ok(status.sync_info.latest_block_height.value())
    }

    pub async fn search_send_packet_txs(
        &self,
        src_port: &str,
        src_channel: &str,
        min_height_exclusive: u64,
        limit: usize,
    ) -> Result<Vec<(u64, Vec<tendermint::abci::Event>)>, Error> {
        // Tendermint RPC tx_search with event filter; load all pages.
        let client = TMHttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let query_str = format!(
            "send_packet.packet_src_port='{}' AND send_packet.packet_src_channel='{}' AND tx.height>{}",
            src_port, src_channel, min_height_exclusive
        );
        let mut page: u8 = 1;
        let per_page: u8 = 100; // tendermint max per page
        let mut out: Vec<(u64, Vec<tendermint::abci::Event>)> = Vec::new();
        loop {
            let q: Query = query_str.parse().map_err(Error::std)?;
            let resp = client
                .tx_search(q, false, page as u32, per_page, Order::Ascending)
                .await
                .map_err(Error::std)?;

            let count_before = out.len();
            out.extend(resp.txs.into_iter().map(|tx| (tx.height.value(), tx.tx_result.events)));

            let total = resp.total_count as usize;
            if out.len() >= total || out.len() == count_before || page == u8::MAX {
                break;
            }
            page = page.saturating_add(1);
        }
        Ok(out)
    }

    pub async fn search_ack_packet_txs(
        &self,
        src_port: &str,
        src_channel: &str,
        min_height_exclusive: u64,
        limit: usize,
    ) -> Result<Vec<(u64, Vec<tendermint::abci::Event>)>, Error> {
        // Tendermint RPC tx_search with event filter; load all pages.
        let client = TMHttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let query_str = format!(
            "write_acknowledgement.packet_src_port='{}' AND write_acknowledgement.packet_src_channel='{}' AND tx.height>{}",
            src_port, src_channel, min_height_exclusive
        );
        let mut page: u8 = 1;
        let per_page: u8 = 100; // tendermint max per page
        let mut out: Vec<(u64, Vec<tendermint::abci::Event>)> = Vec::new();
        loop {
            let q: Query = query_str.parse().map_err(Error::std)?;
            let resp = client
                .tx_search(q, false, page as u32, per_page, Order::Ascending)
                .await
                .map_err(Error::std)?;

            let count_before = out.len();
            out.extend(resp.txs.into_iter().map(|tx| (tx.height.value(), tx.tx_result.events)));

            let total = resp.total_count as usize;
            if out.len() >= total || out.len() == count_before || page == u8::MAX {
                break;
            }
            page = page.saturating_add(1);
        }
        Ok(out)
    }

    pub async fn search_ack_packet_tx(
        &self,
        src_port: &str,
        src_channel: &str,
        seqno: u64,
    ) -> Result<Vec<(u64, Vec<tendermint::abci::Event>)>, Error> {
        // Tendermint RPC tx_search with event filter; requires at least one event in query
        let client = TMHttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let query_str = format!(
            "write_acknowledgement.packet_src_port='{}' AND write_acknowledgement.packet_src_channel='{}' AND write_acknowledgement.packet_sequence={}",
            src_port, src_channel, seqno
        );
        let q: Query = query_str.parse().map_err(Error::std)?;
        // page=1, per_page=min(limit, 100), ascending
        let resp = client
            .tx_search(q, false, 1, 100, Order::Ascending)
            .await
            .map_err(Error::std)?;

        let out = resp
            .txs
            .into_iter()
            .map(|tx| (tx.height.value(), tx.tx_result.events))
            .collect();
        Ok(out)
    }

    pub async fn search_send_packet_tx(
        &self,
        src_port: &str,
        src_channel: &str,
        seqno: u64,
    ) -> Result<Vec<(u64, Vec<tendermint::abci::Event>)>, Error> {
        // Tendermint RPC tx_search with event filter; requires at least one event in query
        let client = TMHttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let query_str = format!(
            "send_packet.packet_src_port='{}' AND send_packet.packet_src_channel='{}' AND send_packet.packet_sequence={}",
            src_port, src_channel, seqno
        );
        let q: Query = query_str.parse().map_err(Error::std)?;
        // Query a single page (these queries should be very small)
        let resp = client
            .tx_search(q, false, 1, 100, Order::Ascending)
            .await
            .map_err(Error::std)?;
        let out = resp
            .txs
            .into_iter()
            .map(|tx| (tx.height.value(), tx.tx_result.events))
            .collect();
        Ok(out)
    }

    pub async fn search_send_packet_txs_seq_range(
        &self,
        src_port: &str,
        src_channel: &str,
        min_seq_exclusive: u64,
        max_seq_exclusive: u64,
    ) -> Result<Vec<(u64, Vec<tendermint::abci::Event>)>, Error> {
        let client = TMHttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let query_str = format!(
            "send_packet.packet_src_port='{}' AND send_packet.packet_src_channel='{}' AND send_packet.packet_sequence>{} AND send_packet.packet_sequence<{}",
            src_port, src_channel, min_seq_exclusive, max_seq_exclusive
        );
        let q: Query = query_str.parse().map_err(Error::std)?;
        let resp = client
            .tx_search(q, false, 1, 100, Order::Ascending)
            .await
            .map_err(Error::std)?;
        let out = resp
            .txs
            .into_iter()
            .map(|tx| (tx.height.value(), tx.tx_result.events))
            .collect();
        Ok(out)
    }

    pub async fn search_ack_packet_txs_seq_range(
        &self,
        src_port: &str,
        src_channel: &str,
        min_seq_exclusive: u64,
        max_seq_exclusive: u64,
    ) -> Result<Vec<(u64, Vec<tendermint::abci::Event>)>, Error> {
        let client = TMHttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let query_str = format!(
            "write_acknowledgement.packet_src_port='{}' AND write_acknowledgement.packet_src_channel='{}' AND write_acknowledgement.packet_sequence>{} AND write_acknowledgement.packet_sequence<{}",
            src_port, src_channel, min_seq_exclusive, max_seq_exclusive
        );
        let q: Query = query_str.parse().map_err(Error::std)?;
        let resp = client
            .tx_search(q, false, 1, 100, Order::Ascending)
            .await
            .map_err(Error::std)?;
        let out = resp
            .txs
            .into_iter()
            .map(|tx| (tx.height.value(), tx.tx_result.events))
            .collect();
        Ok(out)
    }

    pub async fn latest_send_packet_seq(
        &self,
        src_port: &str,
        src_channel: &str,
    ) -> Result<Option<u64>, Error> {
        let client = TMHttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let query_str = format!(
            "send_packet.packet_src_port='{}' AND send_packet.packet_src_channel='{}'",
            src_port, src_channel
        );
        let q: Query = query_str.parse().map_err(Error::std)?;
        let resp = client
            .tx_search(q, false, 1, 1, Order::Descending)
            .await
            .map_err(Error::std)?;
        for tx in resp.txs {
            for ev in tx.tx_result.events {
                if ev.kind == "send_packet" {
                    for attr in ev.attributes {
                        let key = match attr.key_str() { Ok(s) => s, Err(_) => continue };
                        if key == "packet_sequence" {
                            let val = match attr.value_str() { Ok(s) => s, Err(_) => continue };
                            if let Ok(seq) = val.parse::<u64>() {
                                return Ok(Some(seq));
                            }
                        }
                    }
                }
            }
        }
        Ok(None)
    }

    pub async fn latest_ack_packet_seq(
        &self,
        src_port: &str,
        src_channel: &str,
    ) -> Result<Option<u64>, Error> {
        let client = TMHttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let query_str = format!(
            "write_acknowledgement.packet_src_port='{}' AND write_acknowledgement.packet_src_channel='{}'",
            src_port, src_channel
        );
        let q: Query = query_str.parse().map_err(Error::std)?;
        let resp = client
            .tx_search(q, false, 1, 1, Order::Descending)
            .await
            .map_err(Error::std)?;
        for tx in resp.txs {
            for ev in tx.tx_result.events {
                if ev.kind == "write_acknowledgement" {
                    for attr in ev.attributes {
                        let key = match attr.key_str() { Ok(s) => s, Err(_) => continue };
                        if key == "packet_sequence" {
                            let val = match attr.value_str() { Ok(s) => s, Err(_) => continue };
                            if let Ok(seq) = val.parse::<u64>() {
                                return Ok(Some(seq));
                            }
                        }
                    }
                }
            }
        }
        Ok(None)
    }

    pub async fn get_signed_header(&self, height: u64) -> Result<tmproto::SignedHeader, Error> {
        let rpc_client =
            cosmrs::rpc::client::HttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let h = TMHeight::try_from(height).map_err(Error::std)?;
        let resp = rpc_client.commit(h).await.map_err(Error::std)?;
        let sh = resp.signed_header;
        let pb: tmproto::SignedHeader = sh.into();
        Ok(pb)
    }

    pub async fn get_validator_set_with_proposer(
        &self,
        height: u64,
    ) -> Result<tmproto::ValidatorSet, Error> {
        // Fetch header at height to discover proposer address
        let sh = self.get_signed_header(height).await?;
        let proposer_addr = sh
            .header
            .as_ref()
            .map(|h| h.proposer_address.clone())
            .unwrap_or_default();

        let rpc_client =
            cosmrs::rpc::client::HttpClient::new(self.rpc_addr.as_str()).map_err(Error::std)?;
        let h = TMHeight::try_from(height).map_err(Error::std)?;
        let resp = rpc_client
            .validators(h, Paging::All)
            .await
            .map_err(Error::std)?;

        let mut validators: Vec<tmproto::Validator> = Vec::with_capacity(resp.validators.len());
        let mut proposer: Option<tmproto::Validator> = None;
        let mut total_voting_power: i64 = 0;

        for v in resp.validators {
            let pub_key = match v.pub_key {
                tendermint::PublicKey::Ed25519(pk) => tmcrypto::PublicKey {
                    sum: Some(tmcrypto::public_key::Sum::Ed25519(pk.as_bytes().to_vec())),
                },
                tendermint::PublicKey::Secp256k1(pk) => tmcrypto::PublicKey {
                    sum: Some(tmcrypto::public_key::Sum::Secp256k1(
                        pk.to_encoded_point(true).as_bytes().to_vec(),
                    )),
                },
                _ => {
                    // Unexpected key type for validators; skip
                    continue;
                }
            };

            let voting_power = v.power.value() as i64;
            total_voting_power = total_voting_power.saturating_add(voting_power);

            let val = tmproto::Validator {
                address: v.address.as_bytes().to_vec(),
                pub_key: Some(pub_key),
                voting_power,
                proposer_priority: 0,
            };

            if proposer.is_none() && val.address == proposer_addr {
                proposer = Some(val.clone());
            }
            validators.push(val);
        }

        // Fallback: set proposer to first validator if exact match not found
        if proposer.is_none() {
            if let Some(first) = validators.first() {
                proposer = Some(first.clone());
            }
        }

        Ok(tmproto::ValidatorSet {
            validators,
            proposer,
            total_voting_power,
        })
    }

    pub async fn build_tm_update_header(
        &self,
        trusted_height: u64,
        target_height: u64,
    ) -> Result<TmHeader, Error> {
        let sh = self.get_signed_header(target_height).await?;
        let vs = self.get_validator_set_with_proposer(target_height).await?;
        let trusted_vs = self.get_validator_set_with_proposer(trusted_height).await?;
        Ok(TmHeader {
            signed_header: Some(sh),
            validator_set: Some(vs),
            trusted_height: Some(IbcHeight {
                revision_number: 0,
                revision_height: trusted_height,
            }),
            trusted_validators: Some(trusted_vs),
        })
    }
}
