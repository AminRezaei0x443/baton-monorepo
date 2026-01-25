use bip32::secp256k1::elliptic_curve::rand_core::OsRng;
use bip32::{Language, Mnemonic};
use cosmrs::crypto::secp256k1::SigningKey;
use cosmrs::proto::cosmos::base::abci::v1beta1::TxResponse;
use cosmrs::tx::{Fee, SignDoc, SignerInfo};
use cosmrs::{Any, Coin, tx};

use crate::chain::{CosmosChain, Error};
use crate::types::StrType;
use tokio::sync::Mutex;

pub const COSMOS_DERIVATION_PATH: &str = "m/44'/118'/0'/0/0";

#[allow(async_fn_in_trait)]
pub trait Sender {
    async fn send<I, S>(
        &self,
        messages: I,
        memo: S,
        timeout_height: u32,
        fee: Option<Coin>,
        gas_limit: Option<u64>,
    ) -> Result<TxResponse, Error>
    where
        I: IntoIterator<Item = Any>,
        S: StrType;
}

pub struct CosmosSender<'a, T>
where
    T: CosmosChain,
{
    chain: &'a T,
    signing_key: SigningKey,
    // Tracks account_number and next sequence to minimize on-chain queries and
    // avoid sequence mismatches when submitting bursts of transactions.
    seq_state: Mutex<SeqState>,
}

#[derive(Debug, Default, Clone, Copy)]
struct SeqState {
    account_number: Option<u64>,
    next_sequence: Option<u64>,
}

impl<'a, T> CosmosSender<'a, T>
where
    T: CosmosChain,
{
    pub fn from_seed_phrase<S>(mnemonics: S, chain: &'a T) -> Result<Self, Error>
    where
        S: StrType,
    {
        let mnemonic = Mnemonic::new(mnemonics, Language::English).map_err(Error::std)?;
        let seed = mnemonic.to_seed("");
        let derivation_path = COSMOS_DERIVATION_PATH.parse().map_err(Error::std)?;
        let signing_key =
            SigningKey::derive_from_path(&seed, &derivation_path).map_err(Error::std)?;
        Ok(Self::from(signing_key, chain))
    }

    pub fn from(signing_key: SigningKey, chain: &'a T) -> Self {
        Self {
            chain,
            signing_key,
            seq_state: Mutex::new(SeqState::default()),
        }
    }

    pub fn with_new_seed_from(chain: &'a T) -> Result<(String, Self), Error> {
        let mnemonic = Mnemonic::random(OsRng, Language::English);
        let sender = Self::from_seed_phrase(mnemonic.phrase(), chain)?;
        Ok((mnemonic.phrase().to_string(), sender))
    }

    pub fn address(&self) -> Result<String, Error> {
        let public_key = self.signing_key.public_key();
        let account_id = public_key.account_id(&self.chain.chain_info().prefix)?;
        let address = account_id.to_string();
        Ok(address)
    }

    // Refresh on-chain account info and seed the local sequence cache.
    async fn refresh_sequence_cache(&self) -> Result<(u64, u64), Error> {
        let address = self.address()?;
        let account = self.chain.query_account(&address).await?;
        let account_number = account.account_number;
        let sequence = account.sequence;
        let mut st = self.seq_state.lock().await;
        st.account_number = Some(account_number);
        st.next_sequence = Some(sequence);
        Ok((account_number, sequence))
    }

    // Ensure we have an initialized cache; returns (account_number, next_sequence)
    async fn ensure_sequence_cache(&self) -> Result<(u64, u64), Error> {
        let st = self.seq_state.lock().await;
        if let (Some(a), Some(s)) = (st.account_number, st.next_sequence) {
            drop(st);
            Ok((a, s))
        } else {
            drop(st);
            self.refresh_sequence_cache().await
        }
    }

    fn parse_seq_mismatch(raw_log: &str) -> Option<(u64, u64)> {
        // Look for a message like:
        // "account sequence mismatch, expected 26, got 25: incorrect account sequence"
        // Be lenient and just find the first numbers after "expected" and "got".
        let lowered = raw_log.to_ascii_lowercase();
        if !(lowered.contains("account sequence mismatch")
            || lowered.contains("incorrect account sequence"))
        {
            return None;
        }

        fn extract_num_after<'s>(s: &'s str, needle: &str) -> Option<u64> {
            let start = s.find(needle)? + needle.len();
            let tail = &s[start..];
            let digits: String = tail
                .chars()
                .skip_while(|c| !c.is_ascii_digit())
                .take_while(|c| c.is_ascii_digit())
                .collect();
            digits.parse::<u64>().ok()
        }

        let exp = extract_num_after(&lowered, "expected ")?;
        let got = extract_num_after(&lowered, "got ")?;
        Some((exp, got))
    }
}

impl<'a, T> Sender for CosmosSender<'a, T>
where
    T: CosmosChain,
{
    async fn send<I, S>(
        &self,
        messages: I,
        memo: S,
        timeout_height: u32,
        fee: Option<Coin>,
        gas_limit: Option<u64>,
    ) -> Result<TxResponse, Error>
    where
        I: IntoIterator<Item = Any>,
        S: StrType,
    {
        // Serialize sends for this signer to avoid racing on sequence.
        let mut st = self.seq_state.lock().await;

        // Initialize cache if missing
        if st.account_number.is_none() || st.next_sequence.is_none() {
            let address = self.address()?;
            let account = self.chain.query_account(&address).await?;
            st.account_number = Some(account.account_number);
            st.next_sequence = Some(account.sequence);
        }

        let account_number = st.account_number.expect("cached account_number");
        let mut next_sequence = st.next_sequence.expect("cached next_sequence");

        // Prepare messages once for potential retries
        let msgs_vec: Vec<Any> = messages.into_iter().collect();

        // Retry on sequence mismatch a few times
        let max_retries = 5usize;
        let mut attempt = 0usize;
        loop {
            // Build tx using locally tracked sequence
            let tx_bytes = self
                .build_tx_with_account(
                    msgs_vec.clone(),
                    memo.as_ref(),
                    timeout_height,
                    fee.clone(),
                    gas_limit,
                    account_number,
                    next_sequence,
                )
                .await?;

            // Send and await CheckTx result
            let rsp = self.chain.send_and_wait(tx_bytes).await?;
            if rsp.code == 0 {
                // Success; advance local sequence
                next_sequence = next_sequence.saturating_add(1);
                st.next_sequence = Some(next_sequence);
                return Ok(rsp);
            }

            // Sequence mismatch mitigation
            if let Some((expected, got)) = Self::parse_seq_mismatch(&rsp.raw_log) {
                eprintln!(
                    "[sender] account sequence mismatch (expected {}, got {}), retrying (attempt {}/{})",
                    expected,
                    got,
                    attempt + 1,
                    max_retries
                );
                // Align local sequence with node expectation and retry
                next_sequence = expected;
                st.next_sequence = Some(next_sequence);
                attempt += 1;
                if attempt <= max_retries {
                    continue;
                }
            } else {
                // Unknown failure; try refreshing cache once and retry
                // if attempt == 0 {
                //     eprintln!(
                //         "[sender] tx failed (code {}), refreshing account state and retrying once",
                //         rsp.code
                //     );
                //     let address = self.address()?;
                //     let account = self.chain.query_account(&address).await?;
                //     st.account_number = Some(account.account_number);
                //     next_sequence = account.sequence;
                //     st.next_sequence = Some(next_sequence);
                //     attempt += 1;
                //     continue;
                // }
            }

            // Give up and return the last response
            return Ok(rsp);
        }
    }
}

impl<'a, T> CosmosSender<'a, T>
where
    T: CosmosChain,
{
    pub async fn build_tx<I, S>(
        &self,
        messages: I,
        memo: S,
        timeout_height: u32,
        fee: Option<Coin>,
        gas_limit: Option<u64>,
    ) -> Result<Vec<u8>, Error>
    where
        I: IntoIterator<Item = Any>,
        S: StrType,
    {
        // Preserve existing API; delegate to the account-aware builder by fetching on-chain values.
        let addr = self.address()?;
        let account = self.chain.query_account(&addr).await?;
        self
            .build_tx_with_account(
                messages,
                memo,
                timeout_height,
                fee,
                gas_limit,
                account.account_number,
                account.sequence,
            )
            .await
    }

    pub async fn build_tx_with_account<I, S>(
        &self,
        messages: I,
        memo: S,
        timeout_height: u32,
        fee: Option<Coin>,
        gas_limit: Option<u64>,
        account_number: u64,
        sequence: u64,
    ) -> Result<Vec<u8>, Error>
    where
        I: IntoIterator<Item = Any>,
        S: StrType,
    {
        let tx_body = tx::Body::new(messages, memo.as_ref(), timeout_height);
        let public_key = self.signing_key.public_key();
        let signer_info = SignerInfo::single_direct(Some(public_key), sequence);
        let fee_amount = fee.unwrap_or(Coin::new(50_000u128, &self.chain.chain_info().denom)?);
        let fee = Fee::from_amount_and_gas(fee_amount, gas_limit.unwrap_or(200_000));
        let auth_info = signer_info.auth_info(fee);
        let chain_id = self.chain.chain_info().id.parse().map_err(Error::std)?;

        let sign_doc = SignDoc::new(&tx_body, &auth_info, &chain_id, account_number)?;
        let tx_raw = sign_doc.sign(&self.signing_key)?;
        let tx_bytes = tx_raw.to_bytes()?;
        Ok(tx_bytes)
    }
}
