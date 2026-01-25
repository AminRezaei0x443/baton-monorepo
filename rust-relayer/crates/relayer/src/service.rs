use std::collections::{BTreeMap, BTreeSet};
use std::time::Duration;

use anyhow::{Context, Result, anyhow, bail};
use base64::Engine as _;
use base64::engine::general_purpose::STANDARD as BASE64_STANDARD;
use cosmrs::proto::cosmos::base::abci::v1beta1::TxResponse;
use cosmrs::{Amount, Any, Coin};
use ibc_proto::ibc::core::channel::v1::{MsgAcknowledgement, MsgRecvPacket, Packet};
use ibc_proto::ibc::core::client::v1::Height as IbcHeight;
use prost::Message as _;
use tokio::time::sleep;
use tokio::task::JoinSet;
use futures::{stream::FuturesUnordered, StreamExt};

use crate::grpc_relayer::GrpcRelayer;
use crate::ibc_config::IbcPath;
use crate::ics033::{packet_acknowledgement_key, packet_commitment_key};
use crate::mhproto as mh;
use xroute_cosmos::chain::{CosmosChain, Error};
use xroute_cosmos::grpc::CosmosChainWithGrpc;
use xroute_cosmos::rpc::CosmosChainWithRpc;
use xroute_cosmos::sender::{CosmosSender, Sender};

#[derive(Debug, Clone, serde::Deserialize)]
pub struct ChainConfig {
    pub chain_id: String,
    pub grpc_addr: String,
    pub rpc_url: String,
    pub prefix: String,
    pub denom: String,
    pub mnemonic: String,
}

#[derive(Debug, Clone, serde::Deserialize)]
pub struct EndpointConfig {
    #[serde(flatten)]
    pub chain: ChainConfig,
    #[serde(default = "default_transfer_port")]
    pub port: String,
    pub channel: String,
}

fn default_transfer_port() -> String {
    "transfer".to_string()
}

#[derive(Debug, Clone, serde::Deserialize)]
pub struct ServiceConfig {
    pub src: EndpointConfig,
    pub dst: EndpointConfig,
    #[serde(default)]
    pub hops: Vec<ChainConfig>,
    pub path: IbcPath,
    #[serde(default)]
    pub poll_interval_ms: u64,
    #[serde(default = "default_operation_mode")]
    pub relayer_operation: OperationMode,
}

fn default_operation_mode() -> OperationMode {
    OperationMode::Solo
}

#[derive(Debug, Clone, serde::Deserialize)]
#[serde(tag = "mode", rename_all = "snake_case")]
pub enum OperationMode {
    Solo,
    Coop {
        #[serde(flatten)]
        scheduler: CoopScheduler,
    },
}

#[derive(Debug, Clone, serde::Deserialize)]
#[serde(tag = "scheduler", rename_all = "snake_case")]
pub enum CoopScheduler {
    RoundRobin {
        relayer_count: u32,
        relayer_index: u32,
    },
    Split { role: SplitRole },
    // One dedicated update relayer ensures clients; many fwd/bwd relayers split work RR
    UpdateRr {
        role: UpdateRrRole,
        // RR fields are used only when role is Forward/Backward. For Update role they can be 0.
        #[serde(default)]
        relayer_count: u32,
        #[serde(default)]
        relayer_index: u32,
        #[serde(default = "default_workers")]
        workers: u32,
    },
}

fn default_workers() -> u32 { 1 }

#[derive(Debug, Clone, serde::Deserialize, PartialEq, Eq)]
#[serde(rename_all = "snake_case")]
pub enum SplitRole {
    Forward,
    Backward,
}

#[derive(Debug, Clone, serde::Deserialize, PartialEq, Eq)]
#[serde(rename_all = "snake_case")]
pub enum UpdateRrRole {
    Update,
    Forward,
    Backward,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
enum ClientUpdateMode {
    Update,
    WaitOnly,
}

#[derive(Debug, Clone)]
struct PacketMeta {
    sequence: u64,
    data: Vec<u8>,
    ack_data: Vec<u8>,
    timeout_height: Option<IbcHeight>,
    timeout_timestamp: u64,
    dst_port: String,
    dst_channel: String,
    src_height: u64, // block height containing send_packet (commitment)
}

pub struct RelayerService {
    cfg: ServiceConfig,
    chains: BTreeMap<String, CosmosChainWithGrpc>,
    rpcs: BTreeMap<String, CosmosChainWithRpc>,
    senders: BTreeMap<String, CosmosSender<'static, CosmosChainWithGrpc>>, // 'static via leak
    forward: GrpcRelayer,
    reverse: GrpcRelayer,
}

impl RelayerService {
    async fn dest_next_sequence_receive(&self) -> Result<u64> {
        let dst_chain_id = &self.cfg.dst.chain.chain_id;
        let chain = self
            .chains
            .get(dst_chain_id)
            .cloned()
            .ok_or_else(|| anyhow!("missing destination chain handle"))?;
        let seq = chain
            .query_next_sequence_receive(&self.cfg.dst.port, &self.cfg.dst.channel)
            .await
            .with_context(|| {
                format!(
                    "query next_sequence_receive on {}:{}:{}",
                    dst_chain_id, self.cfg.dst.port, self.cfg.dst.channel
                )
            })?;
        Ok(seq)
    }
    pub async fn from_config(cfg: ServiceConfig) -> Result<std::sync::Arc<Self>> {
        // Validate cooperative config, if provided
        match &cfg.relayer_operation {
            OperationMode::Solo => {}
            OperationMode::Coop { scheduler } => match scheduler {
                CoopScheduler::RoundRobin {
                    relayer_count,
                    relayer_index,
                } => {
                    if *relayer_count == 0 {
                        bail!("relayer_count must be > 0 for round_robin scheduler");
                    }
                    if *relayer_index >= *relayer_count {
                        bail!(
                            "relayer_index ({}) must be < relayer_count ({})",
                            relayer_index, relayer_count
                        );
                    }
                }
                CoopScheduler::Split { .. } => {}
                CoopScheduler::UpdateRr {
                    role,
                    relayer_count,
                    relayer_index,
                    workers,
                } => {
                    match role {
                        UpdateRrRole::Update => {
                            // single updater expected
                        }
                        UpdateRrRole::Forward | UpdateRrRole::Backward => {
                            if *relayer_count == 0 {
                                bail!(
                                    "relayer_count must be > 0 for update_rr forward/backward roles"
                                );
                            }
                            if *relayer_index >= *relayer_count {
                                bail!(
                                    "relayer_index ({}) must be < relayer_count ({})",
                                    relayer_index, relayer_count
                                );
                            }
                            if *workers == 0 {
                                bail!("workers must be > 0 for update_rr roles");
                            }
                        }
                    }
                }
            },
        }

        // Build chain handles and senders
        let mut chains: BTreeMap<String, CosmosChainWithGrpc> = BTreeMap::new();
        let mut rpcs: BTreeMap<String, CosmosChainWithRpc> = BTreeMap::new();

        let mut add_chain = |c: &ChainConfig| {
            chains.insert(
                c.chain_id.clone(),
                CosmosChainWithGrpc::new(&c.grpc_addr, &c.chain_id, &c.prefix, &c.denom),
            );
            rpcs.insert(
                c.chain_id.clone(),
                CosmosChainWithRpc::new(&c.rpc_url, &c.chain_id, &c.prefix, &c.denom),
            );
        };

        add_chain(&cfg.src.chain);
        for h in &cfg.hops {
            add_chain(h);
        }
        add_chain(&cfg.dst.chain);

        // Build senders; we need owned chains with 'static lifetime for CosmosSender<'static>
        // We'll leak the chain clones to extend their lifetime safely for the test/service duration.
        let mut senders: BTreeMap<String, CosmosSender<'static, CosmosChainWithGrpc>> =
            BTreeMap::new();
        for c in [&cfg.src.chain]
            .into_iter()
            .chain(cfg.hops.iter())
            .chain([&cfg.dst.chain].into_iter())
        {
            let chain_inst = chains
                .get(&c.chain_id)
                .cloned()
                .ok_or_else(|| anyhow!("missing chain handle for {}", c.chain_id))?;
            let leaked: &'static CosmosChainWithGrpc = Box::leak(Box::new(chain_inst));
            let sender = CosmosSender::from_seed_phrase(&c.mnemonic, leaked)
                .map_err(|e| anyhow!("sender init on {}: {e}", c.chain_id))?;
            senders.insert(c.chain_id.clone(), sender);
        }

        let forward = GrpcRelayer::new(chains.clone(), cfg.path.clone())
            .map_err(|e| anyhow!("construct forward relayer: {e}"))?;
        // Build reversed path for ack relaying
        let mut reversed = cfg.path.clone();
        // swap src/dst, reverse hops and each hop's path_ends order
        std::mem::swap(&mut reversed.src, &mut reversed.dst);
        reversed.hops.reverse();
        for h in &mut reversed.hops {
            h.path_ends.reverse();
        }
        let reverse = GrpcRelayer::new(chains.clone(), reversed)
            .map_err(|e| anyhow!("construct reverse relayer: {e}"))?;

        Ok(std::sync::Arc::new(Self {
            cfg,
            chains,
            rpcs,
            senders,
            forward,
            reverse,
        }))
    }

    pub async fn run(self: &std::sync::Arc<Self>) -> Result<()> {
        // Decide which workers to run based on operation mode
        match &self.cfg.relayer_operation {
            OperationMode::Solo => {
                tokio::try_join!(self.run_forward(), self.run_backward())?;
            }
            OperationMode::Coop { scheduler } => match scheduler {
                CoopScheduler::RoundRobin { .. } => {
                    // Process both directions, but guard each packet by modulo rule
                    tokio::try_join!(self.run_forward(), self.run_backward())?;
                }
                CoopScheduler::Split { role } => match role {
                    SplitRole::Forward => {
                        self.run_forward().await?;
                    }
                    SplitRole::Backward => {
                        self.run_backward().await?;
                    }
                },
                CoopScheduler::UpdateRr { role, .. } => match role {
                    UpdateRrRole::Update => {
                        tokio::try_join!(
                            self.run_forward_update_only(),
                            self.run_backward_update_only()
                        )?;
                    }
                    UpdateRrRole::Forward => {
                        self.run_forward_rr_parallel().await?;
                    }
                    UpdateRrRole::Backward => {
                        self.run_backward_rr_parallel().await?;
                    }
                },
            },
        }
        Ok(())
    }

    fn should_process_forward(&self, seq: u64) -> bool {
        match &self.cfg.relayer_operation {
            OperationMode::Solo => true,
            OperationMode::Coop { scheduler } => match scheduler {
                CoopScheduler::RoundRobin {
                    relayer_count,
                    relayer_index,
                } => (seq % (*relayer_count as u64)) == (*relayer_index as u64),
                CoopScheduler::Split { role } => *role == SplitRole::Forward,
                CoopScheduler::UpdateRr { role, relayer_count, relayer_index, workers } => match role {
                    UpdateRrRole::Update => false,
                    UpdateRrRole::Forward => (seq % (*relayer_count as u64))
                        == (*relayer_index as u64),
                    UpdateRrRole::Backward => false,
                },
            },
        }
    }

    fn should_process_backward(&self, seq: u64) -> bool {
        match &self.cfg.relayer_operation {
            OperationMode::Solo => true,
            OperationMode::Coop { scheduler } => match scheduler {
                CoopScheduler::RoundRobin {
                    relayer_count,
                    relayer_index,
                } => (seq % (*relayer_count as u64)) == (*relayer_index as u64),
                CoopScheduler::Split { role } => *role == SplitRole::Backward,
                CoopScheduler::UpdateRr { role, relayer_count, relayer_index, workers } => match role {
                    UpdateRrRole::Update => false,
                    UpdateRrRole::Forward => false,
                    UpdateRrRole::Backward => (seq % (*relayer_count as u64))
                        == (*relayer_index as u64),
                },
            },
        }
    }

    fn client_update_mode_forward(&self) -> ClientUpdateMode {
        match &self.cfg.relayer_operation {
            OperationMode::Solo => ClientUpdateMode::Update,
            OperationMode::Coop { scheduler } => match scheduler {
                CoopScheduler::RoundRobin { .. } => ClientUpdateMode::Update,
                CoopScheduler::Split { .. } => ClientUpdateMode::Update,
                CoopScheduler::UpdateRr { role, .. } => match role {
                    UpdateRrRole::Update => ClientUpdateMode::Update,
                    UpdateRrRole::Forward => ClientUpdateMode::WaitOnly,
                    UpdateRrRole::Backward => ClientUpdateMode::Update,
                },
            },
        }
    }

    fn client_update_mode_backward(&self) -> ClientUpdateMode {
        match &self.cfg.relayer_operation {
            OperationMode::Solo => ClientUpdateMode::Update,
            OperationMode::Coop { scheduler } => match scheduler {
                CoopScheduler::RoundRobin { .. } => ClientUpdateMode::Update,
                CoopScheduler::Split { .. } => ClientUpdateMode::Update,
                CoopScheduler::UpdateRr { role, .. } => match role {
                    UpdateRrRole::Update => ClientUpdateMode::Update,
                    UpdateRrRole::Forward => ClientUpdateMode::Update,
                    UpdateRrRole::Backward => ClientUpdateMode::WaitOnly,
                },
            },
        }
    }

    pub async fn run_forward(&self) -> Result<()> {
        let src_id = self.cfg.src.chain.chain_id.clone();
        let dst_id = self.cfg.dst.chain.chain_id.clone();
        let port = self.cfg.src.port.clone();
        let channel = self.cfg.src.channel.clone();

        let src_rpc = self
            .rpcs
            .get(&src_id)
            .ok_or_else(|| anyhow!("missing RPC handle for source"))?;

        // Track next sequence to check; seed from destination's next_sequence_receive - 1
        let mut next_seq: u64 = self.dest_next_sequence_receive().await?.saturating_sub(1);
        let mut in_flight: BTreeSet<u64> = BTreeSet::new();

        let poll_ms = self.poll_ms();
        println!(
            "[service-forward] starting: {}:{} -> {}:{} (poll {} ms)",
            src_id, channel, dst_id, self.cfg.dst.channel, poll_ms
        );

        loop {
            // Search a bounded window of sequences to avoid heavy queries
            let window = self.seq_window();
            let upper = next_seq.saturating_add(window);
            let mut results = match src_rpc
                .search_send_packet_txs_seq_range(&port, &channel, next_seq, upper)
                .await
            {
                Ok(r) => r,
                Err(e) => {
                    eprintln!(
                        "[error] query send_packet seq>={}..<{} {}:{}: {:#}",
                        next_seq, upper, port, channel, e
                    );
                    sleep(Duration::from_millis(poll_ms)).await;
                    continue;
                }
            };
            results.sort_by_key(|(h, _)| *h);
            let mut max_seq_seen = next_seq;
            for (height, events) in results {
                for meta in Self::extract_packet_metadata_tm("send_packet", &events) {
                    if in_flight.contains(&meta.sequence) {
                        continue;
                    }
                    println!(
                        "[discover] seq={} h={} {}:{} -> {}:{}",
                        meta.sequence,
                        height,
                        port,
                        channel,
                        meta.dst_port,
                        meta.dst_channel
                    );
                    let mut enriched = meta.clone();
                    enriched.src_height = height as u64;
                    if self.should_process_forward(enriched.sequence) {
                        if let Err(e) = self
                            .handle_recv(&enriched)
                            .await
                            .with_context(|| format!(
                                "handle recv for sequence {}",
                                enriched.sequence
                            ))
                        {
                            eprintln!(
                                "[error] forward handle_recv seq {}: {:#}",
                                enriched.sequence, e
                            );
                        } else {
                            in_flight.insert(enriched.sequence);
                        }
                    }
                    if enriched.sequence > max_seq_seen {
                        max_seq_seen = enriched.sequence;
                    }
                }
            }
            if max_seq_seen == next_seq {
                // no discoveries in this window; jump to next window
                next_seq = upper;
            } else {
                next_seq = max_seq_seen;
            }

            sleep(Duration::from_millis(poll_ms)).await;
        }
    }


    pub async fn run_backward(&self) -> Result<()> {
        let src_id = self.cfg.src.chain.chain_id.clone();
        let dst_id = self.cfg.dst.chain.chain_id.clone();
        let port = self.cfg.dst.port.clone();
        let channel = self.cfg.dst.channel.clone();

        let dst_rpc = self
            .rpcs
            .get(&dst_id)
            .ok_or_else(|| anyhow!("missing RPC handle for destination"))?;

        // Sequence-based scanning; seed from destination's next_sequence_receive - 1
        let mut next_seq: u64 = self.dest_next_sequence_receive().await?.saturating_sub(1);
        let mut in_flight: BTreeSet<u64> = BTreeSet::new();

        let poll_ms = self.poll_ms();
        println!(
            "[service-backward] starting: {}:{} -> {}:{} (poll {} ms)",
            src_id, channel, dst_id, self.cfg.dst.channel, poll_ms
        );

        loop {
            // Windowed ack sequence search
            let window = self.seq_window();
            let upper = next_seq.saturating_add(window);
            let mut results = match dst_rpc
                .search_ack_packet_txs_seq_range(&port, &channel, next_seq, upper)
                .await
            {
                Ok(r) => r,
                Err(e) => {
                    eprintln!(
                        "[error] query write_ack seq>={}..<{} {}:{}: {:#}",
                        next_seq, upper, port, channel, e
                    );
                    sleep(Duration::from_millis(poll_ms)).await;
                    continue;
                }
            };
            results.sort_by_key(|(h, _)| *h);
            let mut max_seq_seen = next_seq;
            for (height, events) in results {
                for meta in Self::extract_packet_metadata_tm("write_acknowledgement", &events) {
                    if in_flight.contains(&meta.sequence) {
                        continue;
                    }
                    println!(
                        "[discover] seq={} h={} {}:{} -> {}:{}",
                        meta.sequence,
                        height,
                        port,
                        channel,
                        meta.dst_port,
                        meta.dst_channel
                    );
                    let mut enriched = meta.clone();
                    enriched.src_height = height as u64;
                    if self.should_process_backward(enriched.sequence) {
                        if let Err(e) = self
                            .handle_ack(&enriched)
                            .await
                            .with_context(|| format!(
                                "handle ack for sequence {}",
                                enriched.sequence
                            ))
                        {
                            eprintln!(
                                "[error] backward handle_ack seq {}: {:#}",
                                enriched.sequence, e
                            );
                        } else {
                            in_flight.insert(enriched.sequence);
                        }
                    }
                    if enriched.sequence > max_seq_seen {
                        max_seq_seen = enriched.sequence;
                    }
                }
            }
            if max_seq_seen == next_seq {
                next_seq = upper;
            } else {
                next_seq = max_seq_seen;
            }

            sleep(Duration::from_millis(poll_ms)).await;
        }
    }

    fn update_rr_workers(&self) -> usize {
        match &self.cfg.relayer_operation {
            OperationMode::Coop {
                scheduler:
                    CoopScheduler::UpdateRr {
                        workers,
                        ..
                    },
            } => (*workers).max(1) as usize,
            _ => 1,
        }
    }

    pub async fn run_forward_rr_parallel(self: &std::sync::Arc<Self>) -> Result<()> {
        let src_id = self.cfg.src.chain.chain_id.clone();
        let dst_id = self.cfg.dst.chain.chain_id.clone();
        let port = self.cfg.src.port.clone();
        let channel = self.cfg.src.channel.clone();

        let src_rpc = self
            .rpcs
            .get(&src_id)
            .ok_or_else(|| anyhow!("missing RPC handle for source"))?;

        // Sequence-based scanning; seed from destination's next_sequence_receive - 1
        let mut next_seq: u64 = self.dest_next_sequence_receive().await?.saturating_sub(1);

        let poll_ms = self.poll_ms();
        let max_workers = self.update_rr_workers();
        println!(
            "[service-forward-rr] starting: {}:{} -> {}:{} (poll {} ms, workers {})",
            src_id, channel, dst_id, self.cfg.dst.channel, poll_ms, max_workers
        );

        // retry queue: sequence -> (packet, tries, next_due_instant)
        let mut retry_queue: BTreeMap<u64, (PacketMeta, u32, std::time::Instant)> = BTreeMap::new();

        loop {
            // Fill tasks using a bounded window of sequences
            let mut tasks: JoinSet<Option<PacketMeta>> = JoinSet::new();
            let mut failures: Vec<PacketMeta> = Vec::new();
            let window = self.seq_window();
            let upper = next_seq.saturating_add(window);
            let mut results = match src_rpc
                .search_send_packet_txs_seq_range(&port, &channel, next_seq, upper)
                .await
            {
                Ok(r) => r,
                Err(e) => {
                    eprintln!(
                        "[error] query send_packet seq>={}..<{} {}:{}: {:#}",
                        next_seq, upper, port, channel, e
                    );
                    sleep(Duration::from_millis(poll_ms)).await;
                    continue;
                }
            };
            results.sort_by_key(|(h, _)| *h);
            let mut max_seq_seen = next_seq;
            for (height, events) in results {
                for meta in Self::extract_packet_metadata_tm("send_packet", &events) {
                    let mut enriched = meta.clone();
                    enriched.src_height = height as u64;
                    if !self.should_process_forward(enriched.sequence) {
                        continue;
                    }
                    while tasks.len() >= max_workers {
                        if let Some(res) = tasks.join_next().await {
                            match res {
                                Ok(opt) => {
                                    if let Some(failed) = opt {
                                        failures.push(failed);
                                    }
                                }
                                Err(e) => {
                                    eprintln!("[error] forward worker join error: {e}");
                                }
                            }
                        }
                    }
                    let svc = std::sync::Arc::clone(self);
                    let seq_for_max = enriched.sequence;
                    tasks.spawn(async move {
                        match svc
                            .handle_recv(&enriched)
                            .await
                            .with_context(|| {
                                format!("handle recv for sequence {}", enriched.sequence)
                            })
                        {
                            Ok(_) => None,
                            Err(e) => {
                                eprintln!(
                                    "[error] forward handle_recv seq {}: {:#}",
                                    enriched.sequence, e
                                );
                                Some(enriched)
                            }
                        }
                    });
                    if seq_for_max > max_seq_seen {
                        max_seq_seen = seq_for_max;
                    }
                }
            }
            while let Some(res) = tasks.join_next().await {
                match res {
                    Ok(opt) => {
                        if let Some(failed) = opt {
                            failures.push(failed);
                        }
                    }
                    Err(e) => {
                        eprintln!("[error] forward worker join error: {e}");
                    }
                }
            }
            for pkt in failures {
                let due = std::time::Instant::now()
                    + Duration::from_millis(self.retry_delay_ms());
                retry_queue
                    .entry(pkt.sequence)
                    .and_modify(|e| e.2 = due)
                    .or_insert((pkt, 0, due));
            }

            // Process retries without blocking mainstream too much
            // We'll attempt one retry pass for all queued, respecting worker cap
            if !retry_queue.is_empty() {
                let now = std::time::Instant::now();
                let keys_due: Vec<u64> = retry_queue
                    .iter()
                    .filter_map(|(k, (_p, _t, due))| if *due <= now { Some(*k) } else { None })
                    .collect();
                let mut retry_tasks: JoinSet<(u64, bool)> = JoinSet::new();
                for key in keys_due.into_iter() {
                    let (pkt, tries, _due) = if let Some((p, t, d)) = retry_queue.get(&key).cloned() {
                        (p, t, d)
                    } else {
                        continue;
                    };
                    if tries >= 3 {
                        // give up
                        retry_queue.remove(&key);
                        continue;
                    }
                    while retry_tasks.len() >= max_workers {
                        if let Some(res) = retry_tasks.join_next().await {
                            match res {
                                Ok((k, ok)) => {
                                    if ok {
                                        retry_queue.remove(&k);
                                    } else if let Some((_p, t, due)) = retry_queue.get_mut(&k) {
                                        *t = t.saturating_add(1);
                                        *due = std::time::Instant::now()
                                            + Duration::from_millis(self.retry_delay_ms());
                                    }
                                }
                                Err(e) => {
                                    eprintln!("[error] forward retry join error: {e}");
                                }
                            }
                        }
                    }
                    let svc = std::sync::Arc::clone(self);
                    retry_tasks.spawn(async move {
                        let ok = svc
                            .handle_recv(&pkt)
                            .await
                            .with_context(|| {
                                format!("retry recv for sequence {}", pkt.sequence)
                            })
                            .is_ok();
                        (key, ok)
                    });
                }
                while let Some(res) = retry_tasks.join_next().await {
                    match res {
                        Ok((k, ok)) => {
                            if ok {
                                retry_queue.remove(&k);
                            } else if let Some((_p, t, due)) = retry_queue.get_mut(&k) {
                                *t = t.saturating_add(1);
                                *due = std::time::Instant::now()
                                    + Duration::from_millis(self.retry_delay_ms());
                            }
                        }
                        Err(e) => {
                            eprintln!("[error] forward retry join error: {e}");
                        }
                    }
                }
                // prune exhausted
                let exhausted: Vec<u64> = retry_queue
                    .iter()
                    .filter_map(|(k, (_p, t, _due))| if *t >= 3 { Some(*k) } else { None })
                    .collect();
                for k in exhausted {
                    eprintln!("[warn] dropping forward seq {} after 3 retries", k);
                    retry_queue.remove(&k);
                }
            }

            // Advance window
            if max_seq_seen == next_seq {
                next_seq = upper;
            } else {
                next_seq = max_seq_seen;
            }

            sleep(Duration::from_millis(poll_ms)).await;
        }
    }

    pub async fn run_backward_rr_parallel(self: &std::sync::Arc<Self>) -> Result<()> {
        let src_id = self.cfg.src.chain.chain_id.clone();
        let dst_id = self.cfg.dst.chain.chain_id.clone();
        let port = self.cfg.dst.port.clone();
        let channel = self.cfg.dst.channel.clone();

        let dst_rpc = self
            .rpcs
            .get(&dst_id)
            .ok_or_else(|| anyhow!("missing RPC handle for destination"))?;

        // Sequence-based scanning; seed from destination's next_sequence_receive - 1
        let mut next_seq: u64 = self.dest_next_sequence_receive().await?.saturating_sub(1);

        let poll_ms = self.poll_ms();
        let max_workers = self.update_rr_workers();
        println!(
            "[service-backward-rr] starting: {}:{} -> {}:{} (poll {} ms, workers {})",
            src_id, channel, dst_id, self.cfg.dst.channel, poll_ms, max_workers
        );

        // retry queue: sequence -> (packet, tries, next_due_instant)
        let mut retry_queue: BTreeMap<u64, (PacketMeta, u32, std::time::Instant)> = BTreeMap::new();

        loop {
            // Build a batch of ack sequences up to worker cap via range query
            let mut tasks: JoinSet<Option<PacketMeta>> = JoinSet::new();
            let mut failures: Vec<PacketMeta> = Vec::new();
            let window = self.seq_window();
            let upper = next_seq.saturating_add(window);
            let mut results = match dst_rpc
                .search_ack_packet_txs_seq_range(&port, &channel, next_seq, upper)
                .await
            {
                Ok(r) => r,
                Err(e) => {
                    eprintln!(
                        "[error] query write_ack seq>={}..<{} {}:{}: {:#}",
                        next_seq, upper, port, channel, e
                    );
                    sleep(Duration::from_millis(poll_ms)).await;
                    continue;
                }
            };
            results.sort_by_key(|(h, _)| *h);
            let mut max_seq_seen = next_seq;
            for (height, events) in results {
                for meta in Self::extract_packet_metadata_tm("write_acknowledgement", &events) {
                    let mut enriched = meta.clone();
                    enriched.src_height = height as u64;
                    if !self.should_process_backward(enriched.sequence) {
                        continue;
                    }
                    while tasks.len() >= max_workers {
                        if let Some(res) = tasks.join_next().await {
                            match res {
                                Ok(opt) => {
                                    if let Some(failed) = opt {
                                        failures.push(failed);
                                    }
                                }
                                Err(e) => {
                                    eprintln!("[error] backward worker join error: {e}");
                                }
                            }
                        }
                    }
                    let svc = std::sync::Arc::clone(self);
                    let seq_for_max = enriched.sequence;
                    tasks.spawn(async move {
                        match svc
                            .handle_ack(&enriched)
                            .await
                            .with_context(|| {
                                format!("handle ack for sequence {}", enriched.sequence)
                            })
                        {
                            Ok(_) => None,
                            Err(e) => {
                                eprintln!(
                                    "[error] backward handle_ack seq {}: {:#}",
                                    enriched.sequence, e
                                );
                                Some(enriched)
                            }
                        }
                    });
                    if seq_for_max > max_seq_seen {
                        max_seq_seen = seq_for_max;
                    }
                }
            }
            while let Some(res) = tasks.join_next().await {
                match res {
                    Ok(opt) => {
                        if let Some(failed) = opt {
                            failures.push(failed);
                        }
                    }
                    Err(e) => {
                        eprintln!("[error] backward worker join error: {e}");
                    }
                }
            }
            // Add failures to retry queue with initial try=0 and a delay before first retry
            for pkt in failures {
                let due = std::time::Instant::now()
                    + Duration::from_millis(self.retry_delay_ms());
                retry_queue
                    .entry(pkt.sequence)
                    .and_modify(|e| e.2 = due)
                    .or_insert((pkt, 0, due));
            }

            // Retry pass
            if !retry_queue.is_empty() {
                let now = std::time::Instant::now();
                let keys_due: Vec<u64> = retry_queue
                    .iter()
                    .filter_map(|(k, (_p, _t, due))| if *due <= now { Some(*k) } else { None })
                    .collect();
                let mut retry_tasks: JoinSet<(u64, bool)> = JoinSet::new();
                for key in keys_due.into_iter() {
                    let (pkt, tries, _due) = if let Some((p, t, d)) = retry_queue.get(&key).cloned() {
                        (p, t, d)
                    } else {
                        continue;
                    };
                    if tries >= 3 {
                        retry_queue.remove(&key);
                        continue;
                    }
                    while retry_tasks.len() >= max_workers {
                        if let Some(res) = retry_tasks.join_next().await {
                            match res {
                                Ok((k, ok)) => {
                                    if ok {
                                        retry_queue.remove(&k);
                                    } else if let Some((_p, t, due)) = retry_queue.get_mut(&k) {
                                        *t = t.saturating_add(1);
                                        *due = std::time::Instant::now()
                                            + Duration::from_millis(self.retry_delay_ms());
                                    }
                                }
                                Err(e) => {
                                    eprintln!("[error] backward retry join error: {e}");
                                }
                            }
                        }
                    }
                    let svc = std::sync::Arc::clone(self);
                    retry_tasks.spawn(async move {
                        let ok = svc
                            .handle_ack(&pkt)
                            .await
                            .with_context(|| {
                                format!("retry ack for sequence {}", pkt.sequence)
                            })
                            .is_ok();
                        (key, ok)
                    });
                }
                while let Some(res) = retry_tasks.join_next().await {
                    match res {
                        Ok((k, ok)) => {
                            if ok {
                                retry_queue.remove(&k);
                            } else if let Some((_p, t, due)) = retry_queue.get_mut(&k) {
                                *t = t.saturating_add(1);
                                *due = std::time::Instant::now()
                                    + Duration::from_millis(self.retry_delay_ms());
                            }
                        }
                        Err(e) => {
                            eprintln!("[error] backward retry join error: {e}");
                        }
                    }
                }
                let exhausted: Vec<u64> = retry_queue
                    .iter()
                    .filter_map(|(k, (_p, t, _due))| if *t >= 3 { Some(*k) } else { None })
                    .collect();
                for k in exhausted {
                    eprintln!("[warn] dropping backward seq {} after 3 retries", k);
                    retry_queue.remove(&k);
                }
            }

            // Advance window
            if max_seq_seen == next_seq {
                next_seq = upper;
            } else {
                next_seq = max_seq_seen;
            }

            sleep(Duration::from_millis(poll_ms)).await;
        }
    }

    pub fn poll_ms(&self) -> u64 {
        if self.cfg.poll_interval_ms == 0 {
            100
        } else {
            self.cfg.poll_interval_ms
        }
    }

    pub fn retry_delay_ms(&self) -> u64 {
        2_000 // 2 seconds before attempting a retry
    }

    pub fn seq_window(&self) -> u64 {
        100
    }

    pub async fn run_forward_update_only(self: &std::sync::Arc<Self>) -> Result<()> {
        let src_id = self.cfg.src.chain.chain_id.clone();
        let dst_id = self.cfg.dst.chain.chain_id.clone();
        let port = self.cfg.src.port.clone();
        let channel = self.cfg.src.channel.clone();

        let src_rpc = self
            .rpcs
            .get(&src_id)
            .ok_or_else(|| anyhow!("missing RPC handle for source"))?;

        // Sequence-based discovery for updates; seed from destination's next_sequence_receive - 1
        let mut next_seq: u64 = self.dest_next_sequence_receive().await?.saturating_sub(1);
        let mut processed_heights: BTreeSet<u64> = BTreeSet::new();
        let mut in_progress_heights: BTreeSet<u64> = BTreeSet::new();
        let mut tasks: JoinSet<(u64, bool)> = JoinSet::new();

        let poll_ms = self.poll_ms();
        println!(
            "[update-forward] observing: {}:{} -> {}:{} (poll {} ms)",
            src_id, channel, dst_id, self.cfg.dst.channel, poll_ms
        );

        let max_workers = self.update_rr_workers();
        loop {
            // Try to find next sequence and schedule ensure on its height
            match src_rpc
                .search_send_packet_tx(&port, &channel, next_seq)
                .await
            {
                Ok(results) if !results.is_empty() => {
                    for (height, events) in results {
                        let h = height as u64;
                        if processed_heights.contains(&h) || in_progress_heights.contains(&h) {
                            next_seq = next_seq.saturating_add(1);
                            continue;
                        }
                        let metas = Self::extract_packet_metadata_tm("send_packet", &events);
                        if metas.is_empty() {
                            next_seq = next_seq.saturating_add(1);
                            continue;
                        }
                        println!(
                            "[update-forward] schedule ensure clients for height {} ({} packets)",
                            height,
                            metas.len()
                        );
                        while tasks.len() >= max_workers {
                            if let Some(res) = tasks.join_next().await {
                                match res {
                                    Ok((done_h, ok)) => {
                                        in_progress_heights.remove(&done_h);
                                        if ok {
                                            processed_heights.insert(done_h);
                                        } else {
                                            eprintln!(
                                                "[error] ensure forward clients failed at height {}",
                                                done_h
                                            );
                                        }
                                    }
                                    Err(e) => {
                                        eprintln!("[error] update-forward join error: {e}");
                                    }
                                }
                            }
                        }
                        let svc = std::sync::Arc::clone(self);
                        in_progress_heights.insert(h);
                        tasks.spawn(async move {
                            let ok = svc
                                .ensure_forward_clients(h, ClientUpdateMode::Update)
                                .await
                                .is_ok();
                            (h, ok)
                        });
                        next_seq = next_seq.saturating_add(1);
                    }
                }
                Ok(_) => {
                    // No new sequence yet
                }
                Err(e) => {
                    eprintln!(
                        "[error] update-forward query by seq {} on {}:{}: {:#}",
                        next_seq, port, channel, e
                    );
                }
            }

            // opportunistically collect finished updates without blocking if none are ready
            while tasks.len() > 0 && tasks.len() >= max_workers {
                if let Some(res) = tasks.join_next().await {
                    match res {
                        Ok((done_h, ok)) => {
                            in_progress_heights.remove(&done_h);
                            if ok {
                                processed_heights.insert(done_h);
                            } else {
                                eprintln!(
                                    "[error] ensure forward clients failed at height {}",
                                    done_h
                                );
                            }
                        }
                        Err(e) => {
                            eprintln!("[error] update-forward join error: {e}");
                        }
                    }
                }
            }

            sleep(Duration::from_millis(poll_ms)).await;
        }
    }

    pub async fn run_backward_update_only(self: &std::sync::Arc<Self>) -> Result<()> {
        let src_id = self.cfg.src.chain.chain_id.clone();
        let dst_id = self.cfg.dst.chain.chain_id.clone();
        let port = self.cfg.dst.port.clone();
        let channel = self.cfg.dst.channel.clone();

        let dst_rpc = self
            .rpcs
            .get(&dst_id)
            .ok_or_else(|| anyhow!("missing RPC handle for destination"))?;

        // Sequence-based discovery for updates; seed from destination's next_sequence_receive - 1
        let mut next_seq: u64 = self.dest_next_sequence_receive().await?.saturating_sub(1);
        let mut processed_heights: BTreeSet<u64> = BTreeSet::new();
        let mut in_progress_heights: BTreeSet<u64> = BTreeSet::new();
        let mut tasks: JoinSet<(u64, bool)> = JoinSet::new();

        let poll_ms = self.poll_ms();
        println!(
            "[update-backward] observing: {}:{} -> {}:{} (poll {} ms)",
            src_id, channel, dst_id, self.cfg.dst.channel, poll_ms
        );

        let max_workers = self.update_rr_workers();
        loop {
            match dst_rpc
                .search_ack_packet_tx(&port, &channel, next_seq)
                .await
            {
                Ok(results) if !results.is_empty() => {
                    for (height, events) in results {
                        let h = height as u64;
                        if processed_heights.contains(&h) || in_progress_heights.contains(&h) {
                            next_seq = next_seq.saturating_add(1);
                            continue;
                        }
                        let metas = Self::extract_packet_metadata_tm(
                            "write_acknowledgement",
                            &events,
                        );
                        if metas.is_empty() {
                            next_seq = next_seq.saturating_add(1);
                            continue;
                        }
                        println!(
                            "[update-backward] schedule ensure clients for height {} ({} packets)",
                            height,
                            metas.len()
                        );
                        while tasks.len() >= max_workers {
                            if let Some(res) = tasks.join_next().await {
                                match res {
                                    Ok((done_h, ok)) => {
                                        in_progress_heights.remove(&done_h);
                                        if ok {
                                            processed_heights.insert(done_h);
                                        } else {
                                            eprintln!(
                                                "[error] ensure reverse clients failed at height {}",
                                                done_h
                                            );
                                        }
                                    }
                                    Err(e) => {
                                        eprintln!("[error] update-backward join error: {e}");
                                    }
                                }
                            }
                        }
                        let svc = std::sync::Arc::clone(self);
                        in_progress_heights.insert(h);
                        tasks.spawn(async move {
                            let ok = svc
                                .ensure_reverse_clients(h, ClientUpdateMode::Update)
                                .await
                                .is_ok();
                            (h, ok)
                        });
                        next_seq = next_seq.saturating_add(1);
                    }
                }
                Ok(_) => {}
                Err(e) => {
                    eprintln!(
                        "[error] update-backward query by seq {} on {}:{}: {:#}",
                        next_seq, port, channel, e
                    );
                }
            }

            // opportunistically collect finished updates if over capacity
            while tasks.len() > 0 && tasks.len() >= max_workers {
                if let Some(res) = tasks.join_next().await {
                    match res {
                        Ok((done_h, ok)) => {
                            in_progress_heights.remove(&done_h);
                            if ok {
                                processed_heights.insert(done_h);
                            } else {
                                eprintln!(
                                    "[error] ensure reverse clients failed at height {}",
                                    done_h
                                );
                            }
                        }
                        Err(e) => {
                            eprintln!("[error] update-backward join error: {e}");
                        }
                    }
                }
            }

            sleep(Duration::from_millis(poll_ms)).await;
        }
    }

    async fn handle_recv(&self, pkt: &PacketMeta) -> Result<()> {
        // Pre-check: if destination already has packet receipt, skip
        {
            let dst_chain_id = &self.cfg.dst.chain.chain_id;
            let dst_chain = self
                .chains
                .get(dst_chain_id)
                .cloned()
                .ok_or_else(|| anyhow!("missing destination chain handle"))?;
            if dst_chain
                .query_packet_receipt(&pkt.dst_port, &pkt.dst_channel, pkt.sequence)
                .await
                .unwrap_or(false)
            {
                println!(
                    "[skip] recv already processed on dst: seq={} {}:{}",
                    pkt.sequence, pkt.dst_port, pkt.dst_channel
                );
                return Ok(());
            }
        }

        // 1) Ensure clients are updated (or already updated) along forward path to satisfy proof heights
        let ph_a = pkt.src_height; // packet inclusion height
        let update_mode = self.client_update_mode_forward();

        let mut proof_heights;
        let mut can_prove;
        loop {
            (can_prove, proof_heights) = self
                .ensure_forward_clients(ph_a, update_mode)
                .await
                .context("ensuring forward clients A->...->B")?;
            if can_prove {
                break;
            }
            sleep(Duration::from_millis(self.poll_ms())).await;
        }

        // 2) Build multihop proof over (src->...->dst)
        let (proof_bytes, _builder_height) = self
            .forward
            .build_packet_commitment_proof(
                &self.cfg.src.port,
                &self.cfg.src.channel,
                pkt.sequence,
                true,
                Some(
                    proof_heights
                        .get(&self.cfg.path.src.chain_id)
                        .cloned()
                        .ok_or_else(|| anyhow!(
                            "missing proof height for src chain {}",
                            self.cfg.path.src.chain_id
                        ))?,
                ),
                Some(
                    proof_heights
                        .get(&self.cfg.path.hops[0].chain_id)
                        .cloned()
                        .ok_or_else(|| anyhow!(
                            "missing proof height for first hop chain {}",
                            self.cfg.path.hops[0].chain_id
                        ))?,
                ),
            )
            .await
            .map_err(|e| anyhow!("build multihop recv proof: {e}"))?;

        // 3) Submit MsgRecvPacket on destination with proof_height = update_a_on_b_height + 1
        let dst_chain_id = &self.cfg.dst.chain.chain_id;
        let dst_sender = self
            .senders
            .get(dst_chain_id)
            .ok_or_else(|| anyhow!("missing sender for destination"))?;
        let dst_chain = self
            .chains
            .get(dst_chain_id)
            .cloned()
            .ok_or_else(|| anyhow!("missing destination chain handle"))?;
        // revision number must match C's client(B)
        let dst_client_latest = dst_chain
            .query_client_state_latest_height(&self.cfg.path.dst.client_id)
            .await
            .map_err(|e| anyhow!("query dest client latest: {e}"))?;
        let proof_height = IbcHeight {
            revision_number: dst_client_latest.revision_number,
            revision_height: proof_heights
                .get(&self.cfg.path.dst.chain_id)
                .cloned()
                .ok_or_else(|| anyhow!(
                    "missing proof height for dst chain {}",
                    self.cfg.path.dst.chain_id
                ))?,
        };

        let packet = Packet {
            sequence: pkt.sequence,
            source_port: self.cfg.src.port.clone(),
            source_channel: self.cfg.src.channel.clone(),
            destination_port: pkt.dst_port.clone(),
            destination_channel: pkt.dst_channel.clone(),
            data: pkt.data.clone(),
            timeout_height: pkt.timeout_height.clone(),
            timeout_timestamp: pkt.timeout_timestamp,
        };
        let recv = MsgRecvPacket {
            packet: Some(packet.clone()),
            proof_commitment: proof_bytes.clone(),
            proof_height: Some(proof_height.clone()),
            signer: dst_sender.address().map_err(|e| anyhow!(e.to_string()))?,
        };
        let resp = dst_sender
            .send([Any::from_msg(&recv)?], "", 0, None, None)
            .await
            .map_err(|e| anyhow!("broadcast MsgRecvPacket: {e}"))?;
        if resp.code != 0 {
            return Err(anyhow!(
                "recv packet failed code {}: {}",
                resp.code,
                resp.raw_log
            ));
        }
        println!(
            "[recv] seq={} height={} txhash={}",
            pkt.sequence, resp.height, resp.txhash
        );

        Ok(())
    }

    async fn ensure_forward_clients(
        &self,
        ph_a: u64,
        mode: ClientUpdateMode,
    ) -> Result<(bool, BTreeMap<String, u64>)> {
        // chain sequence: src -> hops... -> dst
        let mut chain_ids: Vec<String> = vec![self.cfg.src.chain.chain_id.clone()];
        chain_ids.extend(self.cfg.hops.iter().map(|h| h.chain_id.clone()));
        chain_ids.push(self.cfg.dst.chain.chain_id.clone());

        // Resolve client-ids on each intermediate hop that tracks the previous chain
        let mut client_ids: Vec<String> = self
            .cfg
            .path
            .hops
            .iter()
            .map(|h| {
                h.path_ends
                    .first()
                    .expect("hop path_end[0]")
                    .client_id
                    .clone()
            })
            .collect();
        client_ids.push(self.cfg.path.dst.client_id.clone());

        self.ensure_clients(chain_ids, client_ids, ph_a, mode).await
    }

    async fn ensure_clients<Hops, Clients>(
        &self,
        hops: Hops,
        clients: Clients,
        ph_a: u64,
        mode: ClientUpdateMode,
    ) -> Result<(bool, BTreeMap<String, u64>)>
    where
        Hops: IntoIterator<Item = String>,
        Clients: IntoIterator<Item = String>,
    {
        // chain sequence: src -> hops... -> dst
        let mut chain_ids: Vec<String> = hops.into_iter().collect();
        // Resolve client-ids on each intermediate hop that tracks the previous chain
        let client_ids: Vec<(String, String)> = chain_ids[1..]
            .iter()
            .cloned()
            .zip(clients.into_iter())
            .collect();

        println!(
            "[updating path] chain_ids={:?}",
            chain_ids
                .clone()
                .into_iter()
                .reduce(|acc, c| format!("{} -> {}", acc, c))
        );
        println!(
            "[updating clients] hop client_ids={:?}",
            client_ids
                .clone()
                .into_iter()
                .fold("".to_string(), |acc, c| format!(
                    "{} -> {}:{}",
                    acc, c.0, c.1
                ))
        );

        let mut proof_heights = BTreeMap::<String, u64>::new();

        let mut prev_height = ph_a; // in which block did the event of interest happen ?
        let mut prev_chain_id = chain_ids[0].clone();

        let mut last_state: Option<(CosmosChainWithGrpc, String, u64)> = None;
        let mut force_update = false;
        for (on_chain, target_client) in &client_ids {
            let chain = self
                .chains
                .get(on_chain)
                .cloned()
                .ok_or_else(|| anyhow!("missing chain {on_chain}"))?;

            // Trusted height on curr
            let latest_on_curr = chain
                .query_client_state_at(&target_client, None)
                .await
                .map_err(|e| {
                    anyhow!("query client latest on {on_chain} for {target_client}: {e}")
                })?;
            let trusted_height = latest_on_curr.revision_height;
            println!(
                "[state] {on_chain} is tracking {prev_chain_id} with trusted height = {trusted_height}"
            );

            if !force_update {
                let (tracks_change, ph) =
                    if let Some((ref prev_chain, ref prev_client, prev_height)) = last_state {
                        let pinned_on_prev = prev_chain
                            .query_client_state_at(prev_client, Some(trusted_height - 1))
                            .await
                            .map_err(|e| {
                                anyhow!(
                                    "query client latest on {on_chain} for {target_client}: {e}"
                                )
                            })?;
                        let h = pinned_on_prev.revision_height;
                        (h > prev_height, trusted_height - 1)
                    } else {
                        (trusted_height > prev_height, trusted_height - 1)
                    };
                if tracks_change {
                    // no need to update, move to next.
                    proof_heights.insert(prev_chain_id.clone(), ph);
                    last_state = Some((chain, target_client.clone(), prev_height));
                    prev_chain_id = on_chain.clone();
                    continue;
                } else {
                    match mode {
                        ClientUpdateMode::Update => {
                            // we update this client, so we are obligated to update the next ones,
                            // as it's impossible for them to track this already; point in future.
                            force_update = true;
                        }
                        ClientUpdateMode::WaitOnly => {
                            // In wait-only mode, we do not submit updates. Wait until the client catches up.
                            return Ok((false, BTreeMap::new()))
                        }
                    }
                }
            }

            // we need to track at least prev_height+1
            let prev_rpc = self
                .rpcs
                .get(&prev_chain_id)
                .cloned()
                .ok_or_else(|| anyhow!("missing chain {prev_chain_id}"))?;

            // we need to wait for the source to become available for our target height.
            let mut latest_height: u64 = 0;
            for _ in 0..50 {
                latest_height = prev_rpc
                    .latest_height()
                    .await
                    .with_context(|| {
                        format!(
                            "query latest height on {} while preparing update for client {}",
                            prev_chain_id, target_client
                        )
                    })?;
                if latest_height > prev_height {
                    break;
                }
                sleep(Duration::from_millis(self.poll_ms())).await;
            }
            if latest_height == 0 {
                bail!(
                    "failed to obtain matching source height on {} (prev_height = {}) for client update on {}",
                    prev_chain_id, prev_height, on_chain
                );
            }

            if let ClientUpdateMode::Update = mode {
                let header = prev_rpc
                    .build_tm_update_header(trusted_height, latest_height)
                    .await
                    .map_err(|e| {
                        anyhow!(
                            "build header {}->{} (trusted {}, target {}): {e}",
                            prev_chain_id,
                            on_chain,
                            trusted_height,
                            latest_height
                        )
                    })?;
                let header_any = Any {
                    type_url: "/ibc.lightclients.tendermint.v1.Header".to_string(),
                    value: prost::Message::encode_to_vec(&header),
                };
                let sender = self
                    .senders
                    .get(on_chain)
                    .ok_or_else(|| anyhow!("missing sender for {on_chain}"))?;

                let msg = ibc_proto::ibc::core::client::v1::MsgUpdateClient {
                    client_id: target_client.clone(),
                    client_message: Some(header_any),
                    signer: sender.address().map_err(|e| anyhow!(e.to_string()))?,
                };
                let resp = sender
                    .send([Any::from_msg(&msg)?], "", 0, None, None)
                    .await
                    .map_err(|e| anyhow!("broadcast update client on {on_chain}: {e}"))?;
                if resp.code != 0 {
                    return Err(anyhow!(
                        "update client on {} failed code {}: {}",
                        on_chain,
                        resp.code,
                        resp.raw_log
                    ));
                }
                // Wait until the client on `curr` reflects >= target_height
                let _ = Self::wait_for_client_height(&chain, &target_client, latest_height, 80, self.poll_ms())
                    .await
                    .with_context(|| {
                        format!(
                            "waiting for client {} on {} to reach >= {}",
                            target_client, on_chain, latest_height
                        )
                    })?;
                proof_heights.insert(prev_chain_id.clone(), latest_height - 1);
                prev_chain_id = on_chain.clone();
                // TODO: this logic can be greatly optimized.
                let rpc = self
                    .rpcs
                    .get(on_chain)
                    .cloned()
                    .ok_or_else(|| anyhow!("missing chain {on_chain}"))?;
                prev_height = rpc
                    .latest_height()
                    .await
                    .with_context(|| format!(
                        "query latest height on {} after client update",
                        on_chain
                    ))?;
            } else {
                // WaitOnly path is handled above; unreachable here
                unreachable!()
            }
        }

        // set last proof height => ph[last_hop]+1
        proof_heights.insert(
            chain_ids[chain_ids.len() - 1].clone(),
            proof_heights
                .get(&chain_ids[chain_ids.len() - 2])
                .cloned()
                .unwrap_or(0u64)
                + 1,
        );
        println!("[update] proof_heights={:?}", proof_heights);

        Ok((true, proof_heights))
    }

    async fn handle_ack(&self, pkt: &PacketMeta) -> Result<()> {
        // Pre-check: if source no longer has packet commitment, ack is redundant; skip
        {
            let src_chain_id = &self.cfg.src.chain.chain_id;
            let src_chain = self
                .chains
                .get(src_chain_id)
                .cloned()
                .ok_or_else(|| anyhow!("missing source chain handle"))?;
            if !src_chain
                .has_packet_commitment(&self.cfg.src.port, &self.cfg.src.channel, pkt.sequence)
                .await
                .unwrap_or(true)
            {
                println!(
                    "[skip] ack already processed on src: seq={} {}:{}",
                    pkt.sequence, self.cfg.src.port, self.cfg.src.channel
                );
                return Ok(());
            }
        }

        // Ensure clients along reverse path: C -> ... -> A
        let update_mode = self.client_update_mode_backward();

        let mut proof_heights;
        let mut can_prove;
        loop {
            (can_prove, proof_heights) = self
                .ensure_reverse_clients(pkt.src_height, update_mode)
                .await
                .context("ensuring reverse clients C->...->B")?;
            if can_prove {
                break;
            }
            sleep(Duration::from_millis(self.poll_ms())).await;
        }

        // Build multihop proof over reversed path for the ack key
        let (proof_bytes, _builder_height) = self
            .reverse
            .build_packet_ack_proof(
                &pkt.dst_port,
                &pkt.dst_channel,
                pkt.sequence,
                true,
                Some(
                    proof_heights
                        .get(&self.cfg.path.dst.chain_id)
                        .cloned()
                        .ok_or_else(|| anyhow!(
                            "missing reverse proof height for dst chain {}",
                            self.cfg.path.dst.chain_id
                        ))?,
                ),
                Some(
                    proof_heights
                        .get(&self.cfg.path.hops[0].chain_id)
                        .cloned()
                        .ok_or_else(|| anyhow!(
                            "missing reverse proof height for first hop chain {}",
                            self.cfg.path.hops[0].chain_id
                        ))?,
                ),
            )
            .await
            .map_err(|e| anyhow!("build multihop ack proof: {e}"))?;

        // proof height = b_update_height + 1 on source's client(B)
        let src_id = &self.cfg.src.chain.chain_id;
        let src_chain = self
            .chains
            .get(src_id)
            .cloned()
            .ok_or_else(|| anyhow!("missing source chain handle"))?;
        let src_sender = self
            .senders
            .get(src_id)
            .ok_or_else(|| anyhow!("missing sender for source"))?;
        let src_client_latest = src_chain
            .query_client_state_latest_height(&self.cfg.path.src.client_id)
            .await
            .map_err(|e| anyhow!("query source client latest: {e}"))?;
        let proof_height = IbcHeight {
            revision_number: src_client_latest.revision_number,
            revision_height: proof_heights
                .get(&self.cfg.path.src.chain_id)
                .cloned()
                .ok_or_else(|| anyhow!(
                    "missing reverse proof height for src chain {}",
                    self.cfg.path.src.chain_id
                ))?,
        };

        let ack = MsgAcknowledgement {
            packet: Some(Packet {
                sequence: pkt.sequence,
                source_port: self.cfg.src.port.clone(),
                source_channel: self.cfg.src.channel.clone(),
                destination_port: pkt.dst_port.clone(),
                destination_channel: pkt.dst_channel.clone(),
                data: pkt.data.clone(),
                timeout_height: pkt.timeout_height.clone(),
                timeout_timestamp: pkt.timeout_timestamp,
            }),
            acknowledgement: pkt.ack_data.clone(),
            proof_acked: proof_bytes,
            proof_height: Some(proof_height),
            signer: src_sender.address().map_err(|e| anyhow!(e.to_string()))?,
        };
        let resp = src_sender
            .send([Any::from_msg(&ack)?], "", 0, None, None)
            .await
            .map_err(|e| anyhow!("broadcast MsgAcknowledgement: {e}"))?;
        if resp.code != 0 {
            return Err(anyhow!(
                "acknowledgement failed code {}: {}",
                resp.code,
                resp.raw_log
            ));
        }
        println!(
            "[ack] relayed seq={} height={} txhash={}",
            pkt.sequence, resp.height, resp.txhash
        );
        Ok(())
    }

    async fn ensure_reverse_clients(
        &self,
        ack_height: u64,
        mode: ClientUpdateMode,
    ) -> Result<(bool, BTreeMap<String, u64>)> {
        // chain sequence: dst -> hops[::-1]... -> src
        let mut chain_ids: Vec<String> = vec![self.cfg.dst.chain.chain_id.clone()];
        chain_ids.extend(self.cfg.hops.iter().rev().map(|h| h.chain_id.clone()));
        chain_ids.push(self.cfg.src.chain.chain_id.clone());

        // Resolve client-ids on each intermediate hop that tracks the previous chain
        let mut client_ids: Vec<String> = self
            .cfg
            .path
            .hops
            .iter()
            .rev()
            .map(|h| {
                h.path_ends
                    .last()
                    .expect("hop path_end[0]")
                    .client_id
                    .clone()
            })
            .collect();
        client_ids.push(self.cfg.path.src.client_id.clone());

        self.ensure_clients(chain_ids, client_ids, ack_height, mode).await
    }

    async fn wait_for_client_height(
        curr_chain: &CosmosChainWithGrpc,
        client_id: &str,
        target_height: u64,
        mut retries: u32,
        interval_ms: u64,
    ) -> Result<u64> {
        // Initial snapshot
        let h0 = curr_chain
            .query_client_state_latest_height(client_id)
            .await
            .with_context(|| format!("initial client latest height query for {}", client_id))?;
        if h0.revision_height >= target_height {
            return Ok(h0.revision_height);
        }
        loop {
            let h = curr_chain
                .query_client_state_latest_height(client_id)
                .await
                .with_context(|| format!("re-check client latest height for {}", client_id))?;
            if h.revision_height >= target_height {
                return Ok(h.revision_height);
            }
            if retries == 0 {
                break;
            }
            retries -= 1;
            sleep(Duration::from_millis(interval_ms)).await;
        }
        let h = curr_chain
            .query_client_state_latest_height(client_id)
            .await
            .with_context(|| format!("final client latest height check for {}", client_id))?;
        if h.revision_height < target_height {
            return Err(anyhow!(
                "client {} not updated sufficiently (have {}, need >= {})",
                client_id,
                h.revision_height,
                target_height
            ));
        }
        Ok(h.revision_height)
    }

    fn extract_packet_metadata_tm(
        from_event: &str,
        events: &Vec<tendermint::abci::Event>,
    ) -> Vec<PacketMeta> {
        let mut out = Vec::new();
        for ev in events {
            if ev.kind != from_event {
                continue;
            }
            let mut seq: Option<u64> = None;
            let mut dst_port: Option<String> = None;
            let mut dst_channel: Option<String> = None;
            let mut data_hex: Option<String> = None;
            let mut ack_hex: Option<String> = None;
            let mut timeout_height: Option<IbcHeight> = None;
            let mut timeout_timestamp: Option<u64> = None;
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
                            seq = Some(v)
                        }
                    }
                    "packet_dst_port" => dst_port = Some(value.to_string()),
                    "packet_dst_channel" => dst_channel = Some(value.to_string()),
                    // nodes often expose packet_data_hex on Tendermint events
                    "packet_data_hex" => data_hex = Some(value.to_string()),
                    "packet_ack_hex" => ack_hex = Some(value.to_string()),
                    "packet_timeout_timestamp" => {
                        if let Ok(v) = value.parse::<u64>() {
                            timeout_timestamp = Some(v)
                        }
                    }
                    "packet_timeout_height" => {
                        if value != "0-0" {
                            let mut parts = value.split('-');
                            if let (Some(rn), Some(rh)) = (parts.next(), parts.next()) {
                                if let (Ok(rn), Ok(rh)) = (rn.parse::<u64>(), rh.parse::<u64>()) {
                                    timeout_height = Some(IbcHeight {
                                        revision_number: rn,
                                        revision_height: rh,
                                    });
                                }
                            }
                        }
                    }
                    _ => {}
                }
            }
            if let (Some(sequence), Some(dp), Some(dc)) = (seq, dst_port, dst_channel) {
                let data = hex::decode(data_hex.unwrap_or_default()).unwrap_or_default();
                let ack_data = hex::decode(ack_hex.unwrap_or_default()).unwrap_or_default();
                out.push(PacketMeta {
                    sequence,
                    data,
                    ack_data,
                    timeout_height,
                    timeout_timestamp: timeout_timestamp.unwrap_or(0),
                    dst_port: dp,
                    dst_channel: dc,
                    src_height: 0,
                });
            }
        }
        out
    }
}
