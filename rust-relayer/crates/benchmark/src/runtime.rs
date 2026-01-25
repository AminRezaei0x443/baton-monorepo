use crate::ibc_config;
use crate::relayer::{BinaryRelayer, ChainConfig, IbcRelayer};
use cosmrs::{Amount, Coin};
use ibc_proto::ibc::core::channel::v1::Order;
use serde::{Deserialize, Serialize};
use std::collections::{BTreeMap, HashSet};
use std::path::{Path, PathBuf};
use std::sync::Arc;
use std::sync::atomic::{AtomicUsize, Ordering};
use std::time::{Duration, SystemTime, UNIX_EPOCH};
use tokio::fs;
use tokio::fs::OpenOptions;
use tokio::io::AsyncWriteExt;
use tokio::sync::{Semaphore, mpsc};
use tokio::time::Instant;
use xroute_cosmos::chain::{CosmosChain, Error};
use xroute_cosmos::grpc::CosmosChainWithGrpc;
use xroute_cosmos::rpc::CosmosChainWithRpc;
use xroute_cosmos::sender::{CosmosSender, Sender};

#[derive(Debug, Deserialize)]
pub struct BenchmarkConfig {
    #[serde(default)]
    chains: Vec<ChainSpec>,
    #[serde(default)]
    relayers: Vec<RelayerSpec>,
    #[serde(default)]
    topology: TopologySpec,
}

#[derive(Debug, Deserialize, Clone)]
pub struct ChainSpec {
    id: String,
    prefix: String,
    denom: String,
    #[serde(rename = "grpc_url")]
    grpc_url: String,
    #[serde(rename = "rpc_url")]
    rpc_url: String,
    #[serde(rename = "gas_price")]
    gas_price: String,
    faucet: String,
}

#[derive(Debug, Deserialize, Clone)]
pub struct RelayerSpec {
    home: PathBuf,
    key: String,
    #[serde(default, deserialize_with = "empty_string_as_none")]
    operation_mode: Option<String>,
    #[serde(default, deserialize_with = "empty_string_as_none")]
    chain_of_interest: Option<String>,
}

#[derive(Debug, Deserialize, Clone, Default)]
pub struct TopologySpec {
    #[serde(default)]
    paths: Vec<PathSpec>,
}

#[derive(Debug, Deserialize, Clone)]
pub struct ChannelSpec {
    src_port: String,
    dst_port: String,
    #[serde(rename = "order")]
    _order: String,
    version: String,
}

#[derive(Debug, Deserialize, Clone)]
pub struct PathSpec {
    from: String,
    to: String,
    #[serde(default)]
    hops: Vec<String>,
    #[serde(default)]
    channel: Option<ChannelSpec>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AccountEntry {
    pub mnemonic: String,
    pub address: String,
}

const DEFAULT_ACCOUNTS_FILE: &str = "configs/accounts.json";

pub struct ChainContext {
    spec: ChainSpec,
    chain: CosmosChainWithGrpc,
}

pub struct RelayerContext {
    spec: RelayerSpec,
    relayer: BinaryRelayer,
}

pub struct BenchmarkRuntime {
    chains: BTreeMap<String, ChainContext>,
    relayers: Vec<RelayerContext>,
    topology: TopologySpec,
}

impl BenchmarkRuntime {
    pub fn from_config(config: BenchmarkConfig, relayer_binary: PathBuf) -> Result<Self, Error> {
        let BenchmarkConfig {
            chains,
            relayers,
            topology,
        } = config;

        let mut chain_map = BTreeMap::new();
        for chain_spec in chains {
            let id = chain_spec.id.clone();
            let chain = CosmosChainWithGrpc::new(
                &chain_spec.grpc_url,
                &chain_spec.id,
                &chain_spec.prefix,
                &chain_spec.denom,
            );
            chain_map.insert(
                id,
                ChainContext {
                    spec: chain_spec,
                    chain,
                },
            );
        }

        let mut relayer_contexts = Vec::new();
        for relayer_spec in relayers {
            let mut relayer = BinaryRelayer::new(relayer_binary.clone())?
                .with_home_dir(relayer_spec.home.clone())
                .with_env("RELAYER_DISABLE_HOP_COORD", "false");

            if let Some(mode) = relayer_spec.operation_mode.as_deref() {
                relayer = relayer.with_init_arg("--op-mode").with_init_arg(mode);
            }

            if let Some(coi) = relayer_spec.chain_of_interest.as_deref() {
                relayer = relayer.with_init_arg("--coi").with_init_arg(coi);
            }

            relayer_contexts.push(RelayerContext {
                spec: relayer_spec,
                relayer,
            });
        }

        Ok(Self {
            chains: chain_map,
            relayers: relayer_contexts,
            topology,
        })
    }

    pub fn print_summary(&self) {
        println!(
            "Loaded {} chain(s) and {} relayer(s) from configuration",
            self.chains.len(),
            self.relayers.len()
        );

        if !self.chains.is_empty() {
            println!("Chains:");
            for (id, context) in &self.chains {
                println!(
                    " - {id}: grpc={}, rpc={}, denom={}, gas_price={}",
                    context.spec.grpc_url,
                    context.spec.rpc_url,
                    context.spec.denom,
                    context.spec.gas_price
                );
            }
        }

        if !self.relayers.is_empty() {
            println!("Relayers:");
            for relayer in &self.relayers {
                println!(
                    " - home: {}, key: <redacted>, op-mode: {}, coi: {}",
                    relayer.spec.home.display(),
                    relayer
                        .spec
                        .operation_mode
                        .as_deref()
                        .unwrap_or("unspecified"),
                    relayer.spec.chain_of_interest.as_deref().unwrap_or("none")
                );
            }
        }

        if !self.topology.paths.is_empty() {
            println!("Topology paths:");
            for path in &self.topology.paths {
                if path.hops.is_empty() {
                    println!(" - {} -> {}", path.from, path.to);
                } else {
                    println!(
                        " - {} -> {} via {}",
                        path.from,
                        path.to,
                        path.hops.join(", ")
                    );
                }
            }
        }
    }

    pub async fn setup_ibc(&self) -> Result<(), Error> {
        // First, configure chains and fund relayer wallet(s)
        self.setup_chains().await?;
        // Use the general-purpose relayer for path operations
        let relayer_ctx = self
            .relayers
            .iter()
            .find(|x| x.spec.chain_of_interest.is_none())
            .ok_or(Error::msg(
                "To setup ibc you should provide at least one general purpose relayer",
            ))?;
        let relayer = &relayer_ctx.relayer;
        // we should query and add paths, create clients if necessary
        let paths = relayer.list_paths().await?;
        let mut pairs: Vec<String> = paths
            .iter()
            .map(|x| format!("{}-{}", x.endpoints[0], x.endpoints[1]))
            .collect();
        pairs.extend(
            paths
                .iter()
                .map(|x| format!("{}-{}", x.endpoints[1], x.endpoints[0]))
                .collect::<Vec<String>>(),
        );
        for i in &self.topology.paths {
            let n = format!("{}-{}", i.from, i.to);
            let pn = format!("p-{}", n);
            if !pairs.contains(&n) {
                // we create the path only if it doesn't exist.
                println!("creating new path: {}", pn);
                relayer.new_path(&pn, &i.from, &i.to, &i.hops).await?;
            }
            if i.hops.is_empty() {
                // we only create clients and connections, if-and-only-if there are no hops
                // create client txs
                println!("creating clients: {}", pn);
                relayer.create_clients(&pn).await?;
                tokio::time::sleep(Duration::from_secs(5)).await;
                // create connection txs
                println!("creating connections: {}", pn);
                relayer.create_connections(&pn).await?;
                tokio::time::sleep(Duration::from_secs(5)).await;
            }
            // create channel txs
            if let Some(chan) = &i.channel {
                println!("creating channel: {}", pn);
                relayer
                    .create_channel(
                        &pn,
                        &format!("chan-{}", pn),
                        &chan.src_port,
                        &chan.dst_port,
                        Order::Unordered,
                        &chan.version,
                    )
                    .await?;
            }
        }

        Ok(())
    }

    pub async fn setup_chains(&self) -> Result<(), Error> {
        let relayer_ctx = self
            .relayers
            .iter()
            .find(|x| x.spec.chain_of_interest.is_none())
            .ok_or(Error::msg(
                "To setup chains you should provide at least one general purpose relayer",
            ))?;
        let relayer = &relayer_ctx.relayer;

        let ri = relayer.initialize().await;
        if ri.is_err() {
            println!("using already configured relayer");
        } else {
            println!("initializing new relayer config");
        }

        let chains = relayer.list_chains().await?;
        let chain_ids = chains
            .iter()
            .map(|f| f.name.clone())
            .collect::<HashSet<String>>();
        for (chain_id, ctx) in &self.chains {
            // we should add the chain if not present
            if !chain_ids.contains(chain_id) {
                println!("configuring chain {}", chain_id);
                relayer
                    .configure_chain(ChainConfig {
                        key: "default".to_string(),
                        chain_id: chain_id.clone(),
                        rpc_addr: ctx.spec.rpc_url.clone(),
                        account_prefix: ctx.spec.prefix.clone(),
                        keyring_backend: "test".to_string(),
                        gas_adjustment: 1.5,
                        gas_prices: "0.025stake".to_string(),
                        debug: true,
                        timeout: "120s".to_string(),
                        output_format: "json".to_string(),
                        sign_mode: "direct".to_string(),
                    })
                    .await?;
            }
            // we should check balance and transfer from faucet if not enough
            let keys = relayer.list_keys(chain_id).await?;
            let chain = &ctx.chain;
            let wallet = if keys.is_empty() {
                relayer
                    .load_keys("k0", Some(&relayer_ctx.spec.key), chain_id)
                    .await?;
                relayer.use_key("k0", chain_id).await?;
                let relayer_wallet = CosmosSender::from_seed_phrase(&relayer_ctx.spec.key, chain)?;
                relayer_wallet.address()?
            } else {
                keys.first()
                    .expect("infallible; we check for non-empty list of keys")
                    .address
                    .clone()
            };
            println!("using relayer wallet: {}", wallet);
            let balance = chain
                .query_balance(&wallet, &chain.chain_info().denom)
                .await?;
            if balance.amount < 100_000_000 {
                println!("getting some balance: {}", wallet);
                let faucet = CosmosSender::from_seed_phrase(&ctx.spec.faucet, &ctx.chain)?;
                let msg = chain
                    .transfer_funds(
                        &faucet.address()?,
                        &wallet,
                        Coin::new(10_000_000_000, &chain.chain_info().denom)?,
                    )
                    .await?;
                faucet.send(vec![msg], "", 0, None, None).await?;
                println!("waiting for balance to arrive");
                tokio::time::sleep(Duration::from_secs(4)).await;
            }
        }

        Ok(())
    }

    pub async fn setup_accounts<P>(
        &self,
        desired: usize,
        force_topup: bool,
        accounts_file: P,
    ) -> Result<Vec<AccountEntry>, Error>
    where
        P: AsRef<Path>,
    {
        // TODO: mostly AI generated, tidy this up.
        if desired == 0 {
            let path = accounts_file.as_ref();
            if let Some(parent) = path.parent() {
                fs::create_dir_all(parent).await.map_err(Error::std)?;
            }
            fs::write(path, b"[]").await.map_err(Error::std)?;
            return Ok(Vec::new());
        }

        let (chain_id, chain_ctx) = self
            .chains
            .iter()
            .next()
            .ok_or(Error::msg("setup_accounts requires at least one chain"))?;
        let denom = &chain_ctx.chain.chain_info().denom;

        let path = accounts_file.as_ref();
        let mut existing: Vec<AccountEntry> = if fs::try_exists(path).await.map_err(Error::std)? {
            let bytes = fs::read(path).await.map_err(Error::std)?;
            if bytes.is_empty() {
                Vec::new()
            } else {
                serde_json::from_slice(&bytes).map_err(Error::std)?
            }
        } else {
            Vec::new()
        };

        let faucet = CosmosSender::from_seed_phrase(&chain_ctx.spec.faucet, &chain_ctx.chain)?;
        let faucet_address = faucet.address()?;

        let mut seen = HashSet::new();
        let mut accounts = Vec::new();
        let mut top_ups: Vec<(String, u128)> = Vec::new();
        let mut new_entries: Vec<AccountEntry> = Vec::new();
        let mut new_funding: Vec<(String, u128)> = Vec::new();

        const MIN_BALANCE: u128 = 5_000_000; // 5 stake
        const TOP_UP_AMOUNT: u128 = 100_000_000; // 100 stake

        for entry in existing.drain(..) {
            if accounts.len() >= desired {
                break;
            }
            if !seen.insert(entry.address.clone()) {
                continue;
            }

            if force_topup {
                top_ups.push((entry.address.clone(), TOP_UP_AMOUNT));
                accounts.push(entry);
                continue;
            }

            let balance_amount = match chain_ctx.chain.query_balance(&entry.address, denom).await {
                Ok(balance) => balance.amount,
                Err(err) => {
                    println!(
                        "failed to query balance for {}: {:?}. treating as zero",
                        entry.address, err
                    );
                    0
                }
            };

            if balance_amount < MIN_BALANCE {
                println!(
                    "topping up existing account {} (current {})",
                    entry.address, balance_amount
                );
                top_ups.push((entry.address.clone(), TOP_UP_AMOUNT));
            } else {
                println!(
                    "existing account {} has sufficient balance: {})",
                    entry.address, balance_amount
                );
            }

            accounts.push(entry);
        }

        while accounts.len() + new_entries.len() < desired {
            let (mnemonic, sender) = CosmosSender::with_new_seed_from(&chain_ctx.chain)?;
            let address = sender.address()?;
            if !seen.insert(address.clone()) {
                continue;
            }
            println!("creating new account: {}", address);

            new_funding.push((address.clone(), TOP_UP_AMOUNT));
            new_entries.push(AccountEntry { mnemonic, address });
        }

        if !top_ups.is_empty() {
            let outs: Vec<(&str, u128)> = top_ups
                .iter()
                .map(|(addr, amount)| (addr.as_str(), *amount))
                .collect();
            let msg = chain_ctx
                .chain
                .batch_transfer_funds(&faucet_address, outs, denom)
                .await?;
            let rsp = faucet
                .send(
                    vec![msg],
                    "",
                    0,
                    Some(Coin::new(100_000_000, denom)?),
                    Some(1_000_000_000),
                )
                .await?;
            println!("{:?}", rsp);
            tokio::time::sleep(Duration::from_secs(3)).await;
        }

        if !new_funding.is_empty() {
            let outs: Vec<(&str, u128)> = new_funding
                .iter()
                .map(|(addr, amount)| (addr.as_str(), *amount))
                .collect();
            let msg = chain_ctx
                .chain
                .batch_transfer_funds(&faucet_address, outs, denom)
                .await?;
            let rsp = faucet
                .send(
                    vec![msg],
                    "",
                    0,
                    Some(Coin::new(100_000_000, denom)?),
                    Some(1_000_000_000),
                )
                .await?;
            println!("{:?}", rsp);
            tokio::time::sleep(Duration::from_secs(3)).await;
        }

        accounts.extend(new_entries);

        if let Some(parent) = path.parent() {
            fs::create_dir_all(parent).await.map_err(Error::std)?;
        }
        let json = serde_json::to_vec_pretty(&accounts).map_err(Error::std)?;
        fs::write(path, json).await.map_err(Error::std)?;

        println!(
            "{} funded account(s) available on chain {}. stored at {}",
            accounts.len(),
            chain_id,
            path.display()
        );

        Ok(accounts)
    }

    pub async fn send_ibc_transfer(
        &self,
        index: usize,
        src: &str,
        channel: &str,
        amount: Amount,
    ) -> Result<(), Error> {
        let accounts_path = Path::new(DEFAULT_ACCOUNTS_FILE);
        let accounts_bytes = fs::read(accounts_path).await.map_err(Error::std)?;
        let accounts: Vec<AccountEntry> =
            serde_json::from_slice(&accounts_bytes).map_err(Error::std)?;
        let account = accounts.get(index).ok_or(Error::msg("expected account"))?;
        let src = self.chains.get(src).ok_or(Error::msg(format!(
            "expected chain:{} to be configured",
            src
        )))?;
        let sender = CosmosSender::from_seed_phrase(&account.mnemonic, &src.chain)?;
        let sender_address = sender.address()?;
        let amount = Coin::new(amount, &src.chain.chain_info().denom)?;
        let msg = src
            .chain
            .ibc_transfer(&sender_address, channel, &sender_address, amount)
            .await?;

        let tx_response = sender.send(vec![msg], "", 0, None, None).await?;

        println!("{:?}", tx_response);

        Ok(())
    }

    pub async fn check_balances(
        &self,
        address: Option<&str>,
        index: Option<usize>,
    ) -> Result<(), Error> {
        let addr = match (address, index) {
            (Some(address), None) => address.to_string(),
            (None, Some(idx)) => {
                let accounts_path = Path::new(DEFAULT_ACCOUNTS_FILE);
                let accounts_bytes = fs::read(accounts_path).await.map_err(Error::std)?;
                let accounts: Vec<AccountEntry> =
                    serde_json::from_slice(&accounts_bytes).map_err(Error::std)?;
                let account = accounts
                    .get(idx)
                    .ok_or(Error::msg("expected at least one active account"))?;
                account.address.clone()
            }
            _ => return Err(Error::msg("address or index should be provided")),
        };
        let src = self
            .chains
            .get("chain-c")
            .ok_or(Error::msg("expected chain-a to be configured"))?;
        let balances = src.chain.query_all_balances(addr).await?;

        println!("{:?}", balances);

        Ok(())
    }

    pub async fn check_tx(&self, chain: &str, hash: &str) -> Result<(), Error> {
        let ctx = self
            .chains
            .get(chain)
            .ok_or(Error::msg("expected chain to be configured"))?;
        let rpc = CosmosChainWithRpc::new(&ctx.spec.rpc_url, "", "", "");
        let tx = rpc.get_tx_by_hash(hash).await?;
        println!("{:#?}", tx);
        Ok(())
    }

    pub async fn start_relayer(&self, output: Option<&Path>) -> Result<(), Error> {
        let ctx = self
            .relayers
            .first()
            .ok_or(Error::msg("expected at least one relayer"))?;
        ctx.relayer.start(true, true, output).await
    }

    pub async fn export_ibc_config<P>(&self, output: P) -> Result<(), Error>
    where
        P: AsRef<Path>,
    {
        let relayer_ctx = self
            .relayers
            .iter()
            .find(|x| x.spec.chain_of_interest.is_none())
            .or_else(|| self.relayers.first())
            .ok_or(Error::msg("expected at least one relayer"))?;

        // Ensure relayer config exists (ignore error if already initialized)
        let _ = relayer_ctx.relayer.initialize().await;

        ibc_config::export_to_json(&relayer_ctx.spec.home, output.as_ref()).await
    }

    pub async fn import_ibc_config<P>(&self, input: P) -> Result<(), Error>
    where
        P: AsRef<std::path::Path>,
    {
        let relayer_ctx = self
            .relayers
            .iter()
            .find(|x| x.spec.chain_of_interest.is_none())
            .or_else(|| self.relayers.first())
            .ok_or(Error::msg("expected at least one relayer"))?;

        // Ensure relayer config exists (ignore error if already initialized)
        let _ = relayer_ctx.relayer.initialize().await;

        ibc_config::import_from_json(&relayer_ctx.spec.home, input.as_ref()).await
    }

    #[allow(clippy::too_many_arguments)]
    pub async fn flood_ibc_transfers_parallel(
        &self,
        src: &str,
        dst: &str,
        channel: &str,
        amount: Amount,
        count: usize,
        rate: f64,
        accounts_path: &Path,
        csv_path: &Path,
        ack_workers: usize,
        msgs_per_tx: usize,
    ) -> Result<(), Error> {
        println!(
            "[flood] start src={} dst={} channel={} count={} rate={:.2}/s amount={} csv={}",
            src,
            dst,
            channel,
            count,
            rate,
            amount,
            csv_path.display()
        );
        if rate <= 0.0 {
            return Err(Error::msg("rate must be > 0"));
        }

        let src_ctx = self
            .chains
            .get(src)
            .ok_or(Error::msg(format!("expected chain:{src} to be configured")))?;
        let dst_ctx = self
            .chains
            .get(dst)
            .ok_or(Error::msg(format!("expected chain:{dst} to be configured")))?;

        // Load accounts
        let accounts_bytes = fs::read(accounts_path).await.map_err(Error::std)?;
        let accounts: Vec<AccountEntry> =
            serde_json::from_slice(&accounts_bytes).map_err(Error::std)?;
        if accounts.is_empty() {
            return Err(Error::msg(
                "no accounts available; run CreateAccounts first",
            ));
        }
        println!("[flood] loaded {} funded account(s)", accounts.len());

        let denom = src_ctx.chain.chain_info().denom.clone();
        let coin = Coin::new(amount, &denom)?;
        let port_id = "transfer".to_string();

        // Reuse chain clients by cloning lightweight structs
        let src_chain = src_ctx.chain.clone();
        let dst_chain = dst_ctx.chain.clone();
        // Tendermint RPC client for inclusion/event parsing
        let src_rpc = CosmosChainWithRpc::new(
            &src_ctx.spec.rpc_url,
            &src_ctx.spec.id,
            &src_ctx.spec.prefix,
            &src_ctx.spec.denom,
        );

        // CSV log setup
        let need_header = fs::metadata(csv_path).await.is_err();
        let csv_file = OpenOptions::new()
            .create(true)
            .append(true)
            .open(csv_path)
            .await
            .map_err(Error::std)?;
        let csv_file = Arc::new(tokio::sync::Mutex::new(csv_file));
        if need_header {
            let mut f = csv_file.lock().await;
            f.write_all(b"time_ms,block_time_ms,event,src_chain,dst_chain,account_index,address,txhash,height,code,sequence,src_port,src_channel,dst_port,dst_channel\n").await.map_err(Error::std)?;
            f.flush().await.map_err(Error::std)?;
        }
        println!("[csv] logging to {}", csv_path.display());

        // Per-account single-flight guard
        let semaphores: Vec<Arc<Semaphore>> = (0..accounts.len())
            .map(|_| Arc::new(Semaphore::new(1)))
            .collect();

        // Stats
        let attempts = Arc::new(AtomicUsize::new(0));
        let submitted = Arc::new(AtomicUsize::new(0));
        let acked = Arc::new(AtomicUsize::new(0));

        // Ack worker channel
        #[derive(Clone)]
        struct PacketMeta {
            sequence: u64,
            src_channel_id: String,
            src_port_id: String,
            dst_channel_id: String,
            dst_port_id: String,
            txhash: String,
            account_index: usize,
            address: String,
        }

        // Ack workers: shard by (src_port, src_channel) to reduce contention
        let worker_count = ack_workers.max(1);
        let mut ack_txs = Vec::with_capacity(worker_count);
        let mut ack_handles = Vec::with_capacity(worker_count);
        for wid in 0..worker_count {
            let (ack_tx, mut ack_rx) = mpsc::channel::<PacketMeta>(count.max(64));
            ack_txs.push(ack_tx);

            // Per-worker clones
            let src_chain_cl = src_chain.clone();
            let dst_chain_cl = dst_chain.clone(); // for CSV context only
            let acked_cl = acked.clone();
            let csv_file_ack = csv_file.clone();
            let ack_src_grpc = src_chain.clone();
            let ack_src_rpc = src_rpc.clone();

            let handle =
                tokio::spawn(async move {
                    use std::collections::BTreeMap;
                    struct PktState {
                        meta: PacketMeta,
                        inserted_at: Instant,
                    }
                    let mut queues: BTreeMap<(String, String), BTreeMap<u64, PktState>> =
                        BTreeMap::new();
                    let mut interval = tokio::time::interval(Duration::from_millis(100));
                    let per_packet_timeout = Duration::from_secs(5 * 60);

                    println!("[ack:{}] worker started", wid);
                    loop {
                        // Drain channel
                        while let Ok(meta) = ack_rx.try_recv() {
                            let key = (meta.src_port_id.clone(), meta.src_channel_id.clone());
                            queues.entry(key).or_default().insert(
                                meta.sequence,
                                PktState {
                                    meta,
                                    inserted_at: Instant::now(),
                                },
                            );
                        }

                        // Exit if channel is closed and no pending packets
                        if ack_rx.is_closed() && queues.values().all(|m| m.is_empty()) {
                            println!("[ack:{}] worker finished (no pending packets)", wid);
                            break;
                        }

                        // Iterate all pending sequences in ascending order per channel
                        for ((_src_port, _src_channel), seqs) in queues.iter_mut() {
                            let mut to_remove = Vec::new();
                            for (seq, st) in seqs.iter() {
                                // timeout first
                                if st.inserted_at.elapsed() >= per_packet_timeout {
                                    let now = SystemTime::now()
                                        .duration_since(UNIX_EPOCH)
                                        .unwrap()
                                        .as_millis();
                                    let mut f = csv_file_ack.lock().await;
                                    let _ = f.write_all(format!(
                                    "{now},,ack_timeout,{},{},{},{},{},,,{},{},{},{},{}\n",
                                    src_chain_cl.chain_info().id,
                                    dst_chain_cl.chain_info().id,
                                    st.meta.account_index,
                                    st.meta.address,
                                    st.meta.txhash,
                                    st.meta.sequence,
                                    st.meta.src_port_id,
                                    st.meta.src_channel_id,
                                    st.meta.dst_port_id,
                                    st.meta.dst_channel_id,
                                ).as_bytes()).await;
                                    let _ = f.flush().await;
                                    println!(
                                        "[ack:{}] timeout seq={} src={}/{} tx={}",
                                        wid,
                                        st.meta.sequence,
                                        st.meta.src_port_id,
                                        st.meta.src_channel_id,
                                        st.meta.txhash
                                    );
                                    to_remove.push(*seq);
                                    continue;
                                }

                                match ack_src_grpc.query_ack_via_txs_event_meta(*seq).await {
                                    Ok(Some((height, _txh))) => {
                                        acked_cl.fetch_add(1, Ordering::Relaxed);
                                        let now = SystemTime::now()
                                            .duration_since(UNIX_EPOCH)
                                            .unwrap()
                                            .as_millis();
                                        let block_ms = match ack_src_rpc
                                            .get_block_time_ms(height as u64)
                                            .await
                                        {
                                            Ok(ms) => ms.to_string(),
                                            Err(_) => String::new(),
                                        };
                                        let mut f = csv_file_ack.lock().await;
                                        let _ = f.write_all(format!(
                                        "{now},{block_ms},ack,{},{},{},{},{},,,{},{},{},{},{}\n",
                                        src_chain_cl.chain_info().id,
                                        dst_chain_cl.chain_info().id,
                                        st.meta.account_index,
                                        st.meta.address,
                                        st.meta.txhash,
                                        st.meta.sequence,
                                        st.meta.src_port_id,
                                        st.meta.src_channel_id,
                                        st.meta.dst_port_id,
                                        st.meta.dst_channel_id,
                                    ).as_bytes()).await;
                                        let _ = f.flush().await;
                                        println!(
                                            "[ack:{}] acked seq={} src={}/{} tx={}",
                                            wid,
                                            st.meta.sequence,
                                            st.meta.src_port_id,
                                            st.meta.src_channel_id,
                                            st.meta.txhash
                                        );
                                        to_remove.push(*seq);
                                    }
                                    Ok(None) => {}
                                    Err(x) => {
                                        println!("[ack:{}] error={:?}", wid, x);
                                    }
                                }
                            }
                            for s in to_remove {
                                let _ = seqs.remove(&s);
                            }
                        }

                        interval.tick().await;
                    }
                });
            ack_handles.push(handle);
        }

        // Rate control
        let msgs_per_tx = msgs_per_tx.max(1);
        let total_txs = (count + msgs_per_tx - 1) / msgs_per_tx;
        let tx_rate = rate / msgs_per_tx as f64; // transactions per second
        let interval_sec = if tx_rate > 0.0 { 1.0 / tx_rate } else { 1.0 };
        let mut ticker = tokio::time::interval(Duration::from_secs_f64(interval_sec));

        // Spawn send tasks per transaction
        let mut join_handles = Vec::with_capacity(total_txs);
        let mut remaining_msgs = count;
        for i in 0..total_txs {
            ticker.tick().await;
            let batch_len = remaining_msgs.min(msgs_per_tx);
            remaining_msgs -= batch_len;
            attempts.fetch_add(batch_len, Ordering::Relaxed);

            // Determine account round-robin
            let idx = i % accounts.len();
            let sem = semaphores[idx].clone();
            let AccountEntry {
                mnemonic,
                address: _,
            } = accounts[idx].clone();
            let channel_id = channel.to_string();
            let ack_senders = ack_txs.clone();
            let worker_count_cl = worker_count;
            let coin = coin.clone();
            let port_id = port_id.clone();
            let batch_len_cl = batch_len;
            let submitted_cl = submitted.clone();
            let csv_file_cl = csv_file.clone();
            let src_chain_cl = src_chain.clone();
            let dst_chain_cl = dst_chain.clone();
            let src_rpc_cl = src_rpc.clone();
            let account_index = idx;

            let handle = tokio::spawn(async move {
                // Ensure single in-flight per account
                let _permit = sem.acquire_owned().await.unwrap();

                // Prepare sender and message
                let sender = match CosmosSender::from_seed_phrase(&mnemonic, &src_chain_cl) {
                    Ok(s) => s,
                    Err(_) => return,
                };
                let from = match sender.address() {
                    Ok(a) => a,
                    Err(_) => return,
                };
                // Build batch of IBC transfer messages and broadcast
                let mut msgs: Vec<cosmrs::Any> = Vec::with_capacity(batch_len_cl);
                for _ in 0..batch_len_cl {
                    match src_chain_cl
                        .ibc_transfer(&from, &channel_id, &from, coin.clone())
                        .await
                    {
                        Ok(m) => msgs.push(m),
                        Err(_) => return,
                    }
                }
                let rsp = match sender.send(msgs, "", 0,
                                            Some(Coin::new(1_00_000, &src_chain_cl.chain_info().denom).unwrap()),
                                            Some(1_000_000_000),).await {
                    Ok(b) => b,
                    Err(_) => return,
                };
                println!("{:?}", rsp);

                // Log sent event
                let now_ms = SystemTime::now()
                    .duration_since(UNIX_EPOCH)
                    .unwrap()
                    .as_millis();
                {
                    let mut f = csv_file_cl.lock().await;
                    let _ = f
                        .write_all(
                            format!(
                                "{now_ms},,sent,{},{},{},{},{}, , , ,{},{},,\n",
                                src_chain_cl.chain_info().id,
                                dst_chain_cl.chain_info().id,
                                account_index,
                                from,
                                rsp.txhash,
                                port_id,
                                channel_id,
                            )
                            .as_bytes(),
                        )
                        .await;
                    let _ = f.flush().await;
                }
                println!(
                    "[send] submitted tx {}/{} (msgs={}) tx={} from={} account_index={}",
                    i + 1,
                    total_txs,
                    batch_len_cl,
                    rsp.txhash,
                    from,
                    account_index
                );

                // Poll for inclusion and extract sequence and dst channel (via Tendermint RPC)
                let hash = rsp.txhash.clone();
                let deadline = Instant::now() + Duration::from_secs(120);
                let mut intv = tokio::time::interval(Duration::from_millis(500));
                while Instant::now() < deadline {
                    intv.tick().await;
                    if let Ok(txr) = src_rpc_cl.get_tx_by_hash(&hash).await {
                        let height = txr.height.value();
                        let code = txr.tx_result.code.value();
                        if code == 0 && height > 0 {
                            let metas = extract_send_packets_metadata_tm(&txr.tx_result.events);
                            if !metas.is_empty() {
                                submitted_cl.fetch_add(metas.len(), Ordering::Relaxed);
                            }
                            for meta in metas {
                                let now_ms = SystemTime::now()
                                    .duration_since(UNIX_EPOCH)
                                    .unwrap()
                                    .as_millis();
                                let block_ms = match src_rpc_cl.get_block_time_ms(height).await {
                                    Ok(ms) => ms.to_string(),
                                    Err(_) => String::new(),
                                };
                                let mut f = csv_file_cl.lock().await;
                                let _ = f
                                    .write_all(
                                        format!(
                                            "{},{},included,{},{},{},{},{},{},{},{},{},{},{},{}\n",
                                            now_ms,
                                            block_ms,
                                            src_chain_cl.chain_info().id,
                                            dst_chain_cl.chain_info().id,
                                            account_index,
                                            from,
                                            hash,
                                            height,
                                            0u32,
                                            meta.sequence,
                                            meta.src_port,
                                            meta.src_channel,
                                            meta.dst_port,
                                            meta.dst_channel,
                                        )
                                        .as_bytes(),
                                    )
                                    .await;
                                let _ = f.flush().await;
                                println!(
                                    "[include] tx={} height={} seq={} src={}/{} dst={}/{}",
                                    hash,
                                    height,
                                    meta.sequence,
                                    meta.src_port,
                                    meta.src_channel,
                                    meta.dst_port,
                                    meta.dst_channel
                                );

                                use std::collections::hash_map::DefaultHasher;
                                use std::hash::{Hash, Hasher};
                                let pm = PacketMeta {
                                    sequence: meta.sequence,
                                    src_channel_id: meta.src_channel,
                                    src_port_id: meta.src_port,
                                    dst_channel_id: meta.dst_channel,
                                    dst_port_id: meta.dst_port,
                                    txhash: hash.clone(),
                                    account_index,
                                    address: from.clone(),
                                };

                                // Shard by (src_port, src_channel)
                                let mut hasher = DefaultHasher::new();
                                pm.src_port_id.hash(&mut hasher);
                                pm.src_channel_id.hash(&mut hasher);
                                meta.sequence.hash(&mut hasher);
                                let idx = (hasher.finish() as usize) % worker_count_cl;
                                let _ = ack_senders[idx].send(pm).await;
                            }
                            break;
                        }
                    }
                }
            });
            join_handles.push(handle);
        }

        drop(ack_txs); // close channels when all sends are scheduled (task clones remain)
        for h in join_handles {
            let _ = h.await;
        }
        for h in ack_handles {
            let _ = h.await;
        }

        println!(
            "[summary] attempts={} created(src)={} acked={}",
            attempts.load(Ordering::Relaxed),
            submitted.load(Ordering::Relaxed),
            acked.load(Ordering::Relaxed)
        );

        Ok(())
    }

    pub async fn reconcile_acks(
        &self,
        input_csv: &Path,
        output_csv: Option<&Path>,
        concurrency: usize,
    ) -> Result<(), Error> {
        // Load CSV into memory
        let csv_bytes = fs::read(input_csv).await.map_err(Error::std)?;
        let csv_str = String::from_utf8(csv_bytes).map_err(Error::std)?;

        // Header indices (fixed header in our code)
        // time_ms,block_time_ms,event,src_chain,dst_chain,account_index,address,txhash,height,code,sequence,src_port,src_channel,dst_port,dst_channel
        let mut acked: std::collections::HashSet<(String, String, String, u64)> =
            std::collections::HashSet::new();
        let mut candidates: BTreeMap<(String, String, String, u64), (String, String)> =
            BTreeMap::new();

        for (i, line) in csv_str.lines().enumerate() {
            if i == 0 {
                // header
                continue;
            }
            if line.trim().is_empty() {
                continue;
            }
            let cols: Vec<&str> = line.split(',').collect();
            if cols.len() < 15 {
                continue;
            }
            let event = cols[2].trim();
            let src_chain = cols[3].trim().to_string();
            let _dst_chain = cols[4].trim();
            let txhash = cols[7].trim().to_string();
            let seq = cols[10].trim().parse::<u64>().unwrap_or(0);
            let src_port = cols[11].trim().to_string();
            let src_channel = cols[12].trim().to_string();

            if seq == 0 || src_port.is_empty() || src_channel.is_empty() {
                continue;
            }

            let key = (
                src_chain.clone(),
                src_port.clone(),
                src_channel.clone(),
                seq,
            );
            match event {
                "ack" => {
                    acked.insert(key);
                }
                "included" | "ack_timeout" => {
                    // Store candidate with latest txhash for context
                    candidates.insert(key, (txhash.clone(), _dst_chain.to_string()));
                }
                _ => {}
            }
        }

        // Build list of checks for keys that are not acked
        let mut to_check: Vec<(String, String, String, u64)> = Vec::new();
        for key in candidates.keys() {
            if !acked.contains(key) {
                to_check.push((key.0.clone(), key.1.clone(), key.2.clone(), key.3));
            }
        }

        if to_check.is_empty() {
            println!("[reconcile] nothing to check; all sequences have ack or none included");
            return Ok(());
        }

        println!(
            "[reconcile] checking {} sequences for late ACKs",
            to_check.len()
        );

        // Prepare output file: append to input if no output path given, else copy content then append
        let out_path = output_csv.unwrap_or(input_csv);
        if Some(out_path) != Some(input_csv) {
            // Different file: write original content first
            fs::write(out_path, csv_str.as_bytes())
                .await
                .map_err(Error::std)?;
        }
        let mut out_file = OpenOptions::new()
            .create(true)
            .append(true)
            .open(out_path)
            .await
            .map_err(Error::std)?;

        // Concurrency limiter
        let max_inflight = concurrency.max(1);
        let sem = Arc::new(Semaphore::new(max_inflight));

        let mut tasks = Vec::with_capacity(to_check.len());
        for (src_chain_id, src_port, src_channel, seq) in to_check.into_iter() {
            let permit = sem.clone().acquire_owned().await.unwrap();
            let chain_ctx = match self.chains.get(&src_chain_id) {
                Some(c) => c,
                None => continue,
            };
            let rpc_url = chain_ctx.spec.rpc_url.clone();
            let id = chain_ctx.spec.id.clone();
            let prefix = chain_ctx.spec.prefix.clone();
            let denom = chain_ctx.spec.denom.clone();
            let chain_grpc = chain_ctx.chain.clone();
            tasks.push(tokio::spawn(async move {
                let _p = permit; // keep permit alive for task duration
                // First, precise check using channel/port
                match chain_grpc
                    .query_ack_via_txs_event_meta(seq)
                    .await.ok().flatten()
                {
                    Some((height, txhash)) => {
                        let src_rpc = CosmosChainWithRpc::new(&rpc_url, &id, &prefix, &denom);
                        let block_ms = src_rpc.get_block_time_ms(height as u64).await.ok();
                        let now_ms = SystemTime::now()
                            .duration_since(UNIX_EPOCH)
                            .unwrap()
                            .as_millis();
                        Ok::<_, Error>((
                            src_chain_id,
                            src_port,
                            src_channel,
                            seq,
                            now_ms,
                            block_ms.map(|v| v.to_string()).unwrap_or_default(),
                            txhash,
                        ))
                    }
                    None => Err(Error::msg("no ack for")),
                }
            }));
        }

        for t in tasks {
            if let Ok((src_chain_id, src_port, src_channel, seq, now_ms, block_ms, txhash)) =
                t.await.map_err(Error::std)?
            {
                let line = format!(
                    "{now_ms},{block_ms},ack,{src_chain_id},,,{txhash},,{seq},{src_port},{src_channel},,\n"
                );
                out_file
                    .write_all(line.as_bytes())
                    .await
                    .map_err(Error::std)?;
            }
        }
        out_file.flush().await.map_err(Error::std)?;
        println!("[reconcile] completed");
        Ok(())
    }
}

fn empty_string_as_none<'de, D>(deserializer: D) -> Result<Option<String>, D::Error>
where
    D: serde::Deserializer<'de>,
{
    let value = Option::<String>::deserialize(deserializer)?;
    Ok(value.and_then(|s| if s.trim().is_empty() { None } else { Some(s) }))
}

struct PacketEventMeta {
    sequence: u64,
    src_port: String,
    src_channel: String,
    dst_port: String,
    dst_channel: String,
}

fn extract_send_packet_metadata_tm(events: &[tendermint::abci::Event]) -> Option<PacketEventMeta> {
    for ev in events {
        if ev.kind == "send_packet" {
            let mut seq: Option<u64> = None;
            let mut src_port: Option<String> = None;
            let mut src_channel: Option<String> = None;
            let mut dst_port: Option<String> = None;
            let mut dst_channel: Option<String> = None;
            for attr in &ev.attributes {
                let key = match attr.key_str() {
                    Ok(s) => s,
                    Err(_) => continue,
                };
                let value = match attr.value_str() {
                    Ok(s) => s,
                    Err(_) => continue,
                };
                match key {
                    "packet_sequence" => {
                        if let Ok(v) = value.parse::<u64>() {
                            seq = Some(v);
                        }
                    }
                    "packet_src_port" => src_port = Some(value.to_string()),
                    "packet_src_channel" => src_channel = Some(value.to_string()),
                    "packet_dst_port" => dst_port = Some(value.to_string()),
                    "packet_dst_channel" => dst_channel = Some(value.to_string()),
                    _ => {}
                }
            }
            if let (
                Some(sequence),
                Some(src_port),
                Some(src_channel),
                Some(dst_port),
                Some(dst_channel),
            ) = (seq, src_port, src_channel, dst_port, dst_channel)
            {
                return Some(PacketEventMeta {
                    sequence,
                    src_port,
                    src_channel,
                    dst_port,
                    dst_channel,
                });
            }
        }
    }
    None
}

fn extract_send_packets_metadata_tm(events: &[tendermint::abci::Event]) -> Vec<PacketEventMeta> {
    let mut out = Vec::new();
    for ev in events {
        if ev.kind == "send_packet" {
            let mut seq: Option<u64> = None;
            let mut src_port: Option<String> = None;
            let mut src_channel: Option<String> = None;
            let mut dst_port: Option<String> = None;
            let mut dst_channel: Option<String> = None;
            for attr in &ev.attributes {
                let key = match attr.key_str() {
                    Ok(s) => s,
                    Err(_) => continue,
                };
                let value = match attr.value_str() {
                    Ok(s) => s,
                    Err(_) => continue,
                };
                match key {
                    "packet_sequence" => {
                        if let Ok(v) = value.parse::<u64>() {
                            seq = Some(v);
                        }
                    }
                    "packet_src_port" => src_port = Some(value.to_string()),
                    "packet_src_channel" => src_channel = Some(value.to_string()),
                    "packet_dst_port" => dst_port = Some(value.to_string()),
                    "packet_dst_channel" => dst_channel = Some(value.to_string()),
                    _ => {}
                }
            }
            if let (
                Some(sequence),
                Some(src_port),
                Some(src_channel),
                Some(dst_port),
                Some(dst_channel),
            ) = (seq, src_port, src_channel, dst_port, dst_channel)
            {
                out.push(PacketEventMeta {
                    sequence,
                    src_port,
                    src_channel,
                    dst_port,
                    dst_channel,
                });
            }
        }
    }
    out
}
