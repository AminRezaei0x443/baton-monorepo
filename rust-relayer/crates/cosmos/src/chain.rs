use std::fmt::{Debug, Display};

use crate::types::StrType;
use anyhow::anyhow;
use cosmrs::auth::BaseAccount;
use cosmrs::proto::cosmos::base::abci::v1beta1::TxResponse;
use cosmrs::{Amount, Any, Coin, ErrorReport};

#[derive(Debug)]
pub struct Error(anyhow::Error);

impl Error {
    pub fn msg<T>(s: T) -> Self
    where
        T: Display + Debug + Send + Sync + 'static,
    {
        Self(anyhow!(s))
    }

    pub fn std<E>(value: E) -> Self
    where
        E: std::error::Error + Send + Sync + 'static,
    {
        Self(value.into())
    }
}

impl From<ErrorReport> for Error {
    fn from(value: ErrorReport) -> Self {
        Self(anyhow!(value.to_string()))
    }
}

impl Display for Error {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        std::fmt::Display::fmt(&self.0, f)
    }
}

impl std::error::Error for Error {
    fn source(&self) -> Option<&(dyn std::error::Error + 'static)> {
        self.0.source()
    }
}

#[derive(Clone)]
pub struct ChainInfo {
    pub id: String,
    pub prefix: String,
    pub denom: String,
}

#[allow(async_fn_in_trait)]
pub trait CosmosChain {
    async fn transfer_funds<S1, S2>(&self, from: S1, to: S2, amount: Coin) -> Result<Any, Error>
    where
        S1: StrType,
        S2: StrType;
    async fn batch_transfer_funds<S1, S2, S3>(
        &self,
        from: S1,
        outs: Vec<(S2, Amount)>,
        denom: S3,
    ) -> Result<Any, Error>
    where
        S1: StrType,
        S2: StrType,
        S3: StrType;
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
        S3: StrType;

    async fn query_ibc_transfer<S>(&self, channel: S, seq_no: u64) -> Result<(), Error>
    where
        S: StrType;
    async fn query_balance<S1, S2>(&self, address: S1, denom: S2) -> Result<Coin, Error>
    where
        S1: StrType,
        S2: StrType;
    async fn query_all_balances<S>(&self, address: S) -> Result<Vec<Coin>, Error>
    where
        S: StrType;
    async fn query_account<S>(&self, address: S) -> Result<BaseAccount, Error>
    where
        S: StrType;
    async fn send_and_wait(&self, tx_bytes: Vec<u8>) -> Result<TxResponse, Error>;
    async fn query_tx<S>(&self, tx_hash: S) -> Result<TxResponse, Error>
    where
        S: StrType;

    fn chain_info(&self) -> &ChainInfo;
}
