use std::collections::BTreeMap;
use std::time::Duration;

use anyhow::{Context, Result, anyhow, bail, ensure};
use base64::{Engine as _, engine::general_purpose::STANDARD as BASE64_STANDARD};
use cosmrs::Coin;
use cosmrs::proto::cosmos::base::abci::v1beta1::TxResponse;
use cosmrs::{Amount, Any};
use ibc_proto::ibc::core::channel::v1::{MsgRecvPacket, Packet};
use ibc_proto::ibc::core::client::v1::Height as IbcHeight;
use ibc_proto::ibc::core::client::v1::MsgUpdateClient;
use ibc_proto::ibc::core::commitment::v1::MerkleProof as IbcMerkleProof;
use prost::Message as _;
use serde::Deserialize;
use tokio::time::sleep;
use xroute_cosmos::chain::CosmosChain;
use xroute_cosmos::grpc::CosmosChainWithGrpc;
use xroute_cosmos::rpc::CosmosChainWithRpc;
use xroute_cosmos::sender::{CosmosSender, Sender};
use xroute_relayer::grpc_relayer::GrpcRelayer;
use xroute_relayer::ibc_config::IbcPath;
use xroute_relayer::mhproto as mh;

#[derive(Debug, Deserialize, Clone)]
struct ChainConfig {
    chain_id: String,
    grpc_addr: String,
    rpc_url: String,
    prefix: String,
    denom: String,
    mnemonic: String,
}

#[derive(Debug, Deserialize, Clone)]
struct EndpointConfig {
    #[serde(flatten)]
    chain: ChainConfig,
    // mnemonic: String,
    #[serde(default = "default_transfer_port")]
    port: String,
    channel: String,
}

fn default_transfer_port() -> String {
    "transfer".to_string()
}

#[derive(Debug, Deserialize)]
struct TestConfig {
    src: EndpointConfig,
    dst: EndpointConfig,
    #[serde(default)]
    hops: Vec<ChainConfig>,
    path: IbcPath,
    transfer_amount: u128,
}

#[derive(Debug)]
struct PacketMeta {
    sequence: u64,
    data: Vec<u8>,
    timeout_height: Option<IbcHeight>,
    timeout_timestamp: u64,
    dst_port: String,
    dst_channel: String,
}

async fn load_config() -> Result<TestConfig> {
    dotenv::dotenv().ok();
    let config_path = match std::env::var("MULTIHOP_E2E_CONFIG") {
        Ok(path) => path,
        Err(_) => {
            bail!("skipping grpc_multihop_packet_delivery: MULTIHOP_E2E_CONFIG not set");
        }
    };

    let cfg_bytes = tokio::fs::read(&config_path)
        .await
        .with_context(|| format!("unable to read config from {config_path}"))?;
    let cfg: TestConfig = serde_json::from_slice(&cfg_bytes)
        .with_context(|| format!("invalid JSON test config at {config_path}"))?;
    println!(
        "[config] src={} dst={} hops=[{}]",
        cfg.src.chain.chain_id,
        cfg.dst.chain.chain_id,
        cfg.hops
            .iter()
            .map(|h| h.chain_id.clone())
            .collect::<Vec<_>>()
            .join(",")
    );
    println!(
        "[config] src channel {}:{} -> dst {}:{}",
        cfg.src.port, cfg.src.channel, cfg.dst.port, cfg.dst.channel
    );

    Ok(cfg)
}

async fn query_multihop_ibc_packet(
    rpc: &CosmosChainWithRpc,
    hash: &str,
    max_attempts: Option<i32>,
) -> Result<PacketMeta> {
    let packet_meta = {
        // Query Tendermint RPC by hash and parse events
        let mut meta: Option<PacketMeta> = None;
        let mut attempts = 0;
        while attempts < max_attempts.unwrap_or(1) {
            if let Ok(rsp) = rpc.get_tx_by_hash(hash).await {
                println!("[xfer:included] height={}", rsp.height);
                if let Some(m) = extract_send_packet_metadata_tm_local(&rsp.tx_result.events) {
                    println!(
                        "[A:SEND_PACKET] seq={} dst={}/{} timeout_h={:?} timeout_t={}",
                        m.sequence,
                        m.dst_port,
                        m.dst_channel,
                        m.timeout_height,
                        m.timeout_timestamp
                    );
                    meta = Some(PacketMeta {
                        sequence: m.sequence,
                        data: m.data,
                        timeout_height: m.timeout_height,
                        timeout_timestamp: m.timeout_timestamp,
                        dst_port: m.dst_port,
                        dst_channel: m.dst_channel,
                    });
                    break;
                }
            }
            sleep(Duration::from_millis(500)).await;
            attempts += 1;
        }
        meta.ok_or_else(|| anyhow!("send_packet event not found via Tendermint RPC"))?
    };

    Ok(packet_meta)
}

async fn send_multihop_ibc_packet<T: CosmosChain>(
    chain: &T,
    sender: &CosmosSender<'_, T>,
    amount: Amount,
    channel: &str,
    rpc: &CosmosChainWithRpc,
) -> Result<PacketMeta> {
    let info = chain.chain_info();
    let amount =
        Coin::new(amount, &info.denom).map_err(|e| anyhow!("invalid transfer amount: {e}"))?;
    let addr = sender
        .address()
        .map_err(|e| anyhow!("sender address error"))?;
    println!("[keys] src_addr={} dst_addr={}", addr, addr);

    let transfer_msg = chain
        .ibc_transfer(&addr, channel, &addr, amount)
        .await
        .map_err(|e| anyhow!("building ibc transfer message: {e:?}"))?;

    let tx_response = sender
        .send([transfer_msg], "", 0, None, None)
        .await
        .map_err(|e| anyhow!("broadcasting transfer: {e:?}"))?;

    ensure!(
        tx_response.code == 0,
        "transfer failed with code {}: {}",
        tx_response.code,
        tx_response.raw_log
    );
    println!(
        "[xfer] txhash={} height={}",
        tx_response.txhash, tx_response.height
    );

    let packet_meta = query_multihop_ibc_packet(rpc, &tx_response.txhash, Some(20)).await?;
    Ok(packet_meta)
}

async fn update_clients_on_path(
    cfg: &TestConfig,
    chains: &BTreeMap<String, CosmosChainWithGrpc>,
    rpc_map: &BTreeMap<String, CosmosChainWithRpc>,
    senders: &BTreeMap<String, CosmosSender<'_, CosmosChainWithGrpc>>,
) -> Result<()> {
    // Convenience: resolve client-id on each intermediate hop that tracks the previous chain
    let hop_client_ids: Vec<String> = cfg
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

    // Ordered chain IDs: src -> hops... -> dst
    let mut chain_ids: Vec<String> = vec![cfg.src.chain.chain_id.clone()];
    chain_ids.extend(cfg.hops.iter().map(|h| h.chain_id.clone()));
    chain_ids.push(cfg.dst.chain.chain_id.clone());

    for i in 1..chain_ids.len() {
        let prev = &chain_ids[i - 1];
        let curr = &chain_ids[i];

        // Determine the client-id on current chain that tracks the previous chain
        let client_id_on_curr = if i == chain_ids.len() - 1 {
            // destination chain uses dst client id
            cfg.path.dst.client_id.clone()
        } else {
            // hop i corresponds to hops[i-1]
            hop_client_ids[i - 1].clone()
        };

        // Query trusted height (latest recorded on current chain for that client)
        let curr_chain = chains
            .get(curr)
            .cloned()
            .ok_or_else(|| anyhow!("missing gRPC handle for chain {curr}"))?;
        let latest_on_curr = curr_chain
            .query_client_state_latest_height(&client_id_on_curr)
            .await
            .map_err(|e| anyhow!("query client latest on {curr} for {client_id_on_curr}: {e:?}"))?;
        let trusted_height = latest_on_curr.revision_height;

        // Target height from previous chain via Tendermint RPC
        let prev_rpc = rpc_map
            .get(prev)
            .ok_or_else(|| anyhow!("missing RPC for {prev}"))?;
        let target_height = prev_rpc
            .latest_height()
            .await
            .map_err(|e| anyhow!("latest height on {prev}: {e:?}"))?;

        // Build Tendermint header and send MsgUpdateClient on current chain
        println!(
            "[UPDATE] curr={} prev={} client={} trusted={} target={}",
            curr, prev, client_id_on_curr, trusted_height, target_height
        );
        let tm_header = prev_rpc
            .build_tm_update_header(trusted_height, target_height)
            .await
            .map_err(|e| anyhow!(
                "build header {prev}->{curr} (trusted {trusted_height}, target {target_height}): {e:?}"
            ))?;
        let header_any = Any {
            type_url: "/ibc.lightclients.tendermint.v1.Header".to_string(),
            value: prost::Message::encode_to_vec(&tm_header),
        };

        let sender = senders.get(curr).unwrap();
        let update = MsgUpdateClient {
            client_id: client_id_on_curr.clone(),
            client_message: Some(header_any),
            signer: sender.address().unwrap(),
        };
        let update_any = Any::from_msg(&update).context("pack MsgUpdateClient")?;

        let resp = sender
            .send([update_any], "", 0, None, None)
            .await
            .map_err(|e| anyhow!("broadcast update client on destination: {e:?}"))?;
        ensure!(
            resp.code == 0,
            "UpdateClient on destination failed: {}",
            resp.raw_log
        );
        println!(
            "[INCLUDED] curr={} prev={} height={} txhash={}",
            curr, prev, resp.height, resp.txhash
        );

        // Wait for the update to be reflected on-chain before moving on.
        // For hops: ensure {curr}'s client for {prev} reaches >= target_height
        // For destination: ensure {curr}'s client for last hop reaches >= target_height
        let mut retries = 60u32;
        // initial snapshot
        let h0 = curr_chain
            .query_client_state_latest_height(&client_id_on_curr)
            .await
            .map_err(|e| anyhow!("re-check client latest on {curr}: {e:?}"))?;
        println!(
            "[POLL:BEGIN] chain={} client={} latest={} need>={}",
            curr, client_id_on_curr, h0.revision_height, target_height
        );
        loop {
            let h = curr_chain
                .query_client_state_latest_height(&client_id_on_curr)
                .await
                .map_err(|e| anyhow!("re-check client latest on {curr}: {e:?}"))?;
            if h.revision_height >= target_height {
                println!(
                    "[POLL:DONE] chain={} client={} latest={}",
                    curr, client_id_on_curr, h.revision_height
                );
                break;
            }
            if retries == 0 {
                break;
            }
            retries -= 1;
            sleep(Duration::from_millis(500)).await;
        }
        // If after retries the client height still lags, fail early
        let h = curr_chain
            .query_client_state_latest_height(&client_id_on_curr)
            .await
            .map_err(|e| anyhow!("final client check on {curr}: {e:?}"))?;
        ensure!(
            h.revision_height >= target_height,
            "client {} on {} not updated sufficiently (have {}-{}, need >= {}-{})",
            client_id_on_curr,
            curr,
            h.revision_number,
            h.revision_height,
            h.revision_number,
            target_height
        );
    }
    Ok(())
}

/// Integration test that drives a multihop transfer end-to-end via gRPC queries.
///
/// To enable this test set the `MULTIHOP_E2E_CONFIG` environment variable to a JSON
/// file describing the source/destination chains, intermediate hops, and the
/// multihop path metadata (clients/connections). The provided mnemonic keys must
/// be funded and permissions granted to relay packets across the specified path.
///
/// The test is ignored by default and will be skipped automatically if the
/// configuration variable is unset.
#[tokio::test]
async fn grpc_multihop_packet_delivery() -> Result<()> {
    let cfg = load_config().await?;

    let mut chains: BTreeMap<String, CosmosChainWithGrpc> = BTreeMap::new();
    let mut chains_rpc: BTreeMap<String, CosmosChainWithRpc> = BTreeMap::new();
    let mut senders: BTreeMap<String, CosmosSender<'_, CosmosChainWithGrpc>> = BTreeMap::new();
    let mut insert_chain = |entry: &ChainConfig| {
        chains.insert(
            entry.chain_id.clone(),
            CosmosChainWithGrpc::new(
                &entry.grpc_addr,
                &entry.chain_id,
                &entry.prefix,
                &entry.denom,
            ),
        );
        chains_rpc.insert(
            entry.chain_id.clone(),
            CosmosChainWithRpc::new(&entry.rpc_url, &entry.chain_id, &entry.prefix, &entry.denom),
        );
    };

    let mut chain_configs = vec![&cfg.src.chain, &cfg.dst.chain];
    chain_configs.extend(cfg.hops.iter());

    for c in chain_configs.iter() {
        insert_chain(c);
    }
    for c in chain_configs.iter() {
        senders.insert(
            c.chain_id.clone(),
            CosmosSender::from_seed_phrase(&c.mnemonic, chains.get(c.chain_id.as_str()).unwrap())
                .unwrap(),
        );
    }

    let relayer = GrpcRelayer::new(chains.clone(), cfg.path.clone())
        .map_err(|e| anyhow!("failed constructing GrpcRelayer: {e:?}"))?;

    let src_chain = chains.get(&cfg.src.chain.chain_id).cloned().unwrap();
    let src_rpc = chains_rpc.get(&cfg.src.chain.chain_id).unwrap();
    let src_sender = senders.get(&cfg.src.chain.chain_id).unwrap();

    let packet_meta = send_multihop_ibc_packet(
        &src_chain,
        &src_sender,
        cfg.transfer_amount,
        &cfg.src.channel,
        &src_rpc,
    )
    .await?;
    println!("[PARTIAL] packet_meta={:?}", packet_meta);
    // sleep(Duration::from_millis(5000)).await;
    // update_clients_on_path(&cfg, &chains, &chains_rpc, &senders).await?;
    // sleep(Duration::from_millis(6000)).await;
    // update_clients_on_path(&cfg, &chains, &chains_rpc, &senders).await?;
    //
    // let packet_meta = query_multihop_ibc_packet(
    //     &src_rpc,
    //     "506BA3C68B7702E0F63989573CF212CC4378D87C0E8D0AD7B6A3004A80ECB780",
    //     None,
    // )
    // .await?;
    //
    // let (proof_bytes, _proof_height_from_builder) = relayer
    //     .build_packet_commitment_proof(
    //         &cfg.src.port,
    //         &cfg.src.channel,
    //         packet_meta.sequence,
    //         true,
    //         // key proof height on source (ph_A): height of send_packet tx
    //         Some(338),
    //         // mid-hop proof height on B (ph_B)
    //         Some(343),
    //     )
    //     .await
    //     .map_err(|e| anyhow!("building multihop packet proof: {e:?}"))?;
    // println!("[proof] bytes_len={}", proof_bytes.len());
    // if let Ok(msg) = mh::MsgMultihopProofs::decode(proof_bytes.as_slice()) {
    //     println!(
    //         "[proof] conn_count={} cons_count={} cons_heights={:?}",
    //         msg.connection_proofs.len(),
    //         msg.consensus_proofs.len(),
    //         msg.consensus_heights
    //     );
    //     for (i, cp) in msg.connection_proofs.iter().enumerate() {
    //         let ops = IbcMerkleProof::decode(cp.proof.as_slice())
    //             .map(|p| p.proofs.len())
    //             .unwrap_or(0);
    //         let path = cp
    //             .prefixed_key
    //             .as_ref()
    //             .map(|k| k.key_path.join("|"))
    //             .unwrap_or_default();
    //         println!(
    //             "[proof][conn#{}] path=[{}] ops={} val_len={}",
    //             i,
    //             path,
    //             ops,
    //             cp.value.len()
    //         );
    //     }
    //     for (i, sp) in msg.consensus_proofs.iter().enumerate() {
    //         let ops = IbcMerkleProof::decode(sp.proof.as_slice())
    //             .map(|p| p.proofs.len())
    //             .unwrap_or(0);
    //         let path = sp
    //             .prefixed_key
    //             .as_ref()
    //             .map(|k| k.key_path.join("|"))
    //             .unwrap_or_default();
    //         println!(
    //             "[proof][cons#{}] path=[{}] ops={} val_len={}",
    //             i,
    //             path,
    //             ops,
    //             sp.value.len()
    //         );
    //     }
    // }
    //
    // // Recompute proof_height with the correct revision_number from C's client(B)
    // let dst_client_after = chains
    //     .get(&cfg.dst.chain.chain_id)
    //     .unwrap()
    //     .query_client_state_latest_height(&cfg.path.dst.client_id)
    //     .await
    //     .map_err(|e| anyhow!("query dst client latest height after updates: {e:?}"))?;
    // let proof_height = IbcHeight {
    //     revision_number: dst_client_after.revision_number,
    //     revision_height: 344,
    // };
    // println!(
    //     "[proof] proof_height={} - {}",
    //     proof_height.revision_number, proof_height.revision_height
    // );
    //
    // println!("packet metaa: {:?}", packet_meta);
    // let packet = Packet {
    //     sequence: packet_meta.sequence,
    //     source_port: cfg.src.port.clone(),
    //     source_channel: cfg.src.channel.clone(),
    //     destination_port: packet_meta.dst_port,
    //     destination_channel: packet_meta.dst_channel,
    //     data: packet_meta.data.clone(),
    //     timeout_height: packet_meta.timeout_height,
    //     timeout_timestamp: packet_meta.timeout_timestamp,
    // };
    // println!("packet: {:?}", packet);
    // println!(
    //     "packet hash = {:?}",
    //     hex::encode(commit_packet(
    //         &packet_meta.data,
    //         None,
    //         packet_meta.timeout_timestamp
    //     ))
    // );
    //
    // let dst_sender = senders.get(&cfg.dst.chain.chain_id).unwrap();
    // let recv_packet_msg = MsgRecvPacket {
    //     packet: Some(packet),
    //     proof_commitment: proof_bytes,
    //     proof_height: Some(proof_height),
    //     signer: dst_sender.address().unwrap(),
    // };
    // let recv_any = Any::from_msg(&recv_packet_msg).context("encoding MsgRecvPacket")?;
    //
    // let recv_response = dst_sender
    //     .send([recv_any], "", 0, None, None)
    //     .await
    //     .map_err(|e| anyhow!("broadcasting recv packet: {e:?}"))?;
    // ensure!(
    //     recv_response.code == 0,
    //     "recv packet failed with code {}: {}",
    //     recv_response.code,
    //     recv_response.raw_log
    // );

    Ok(())
}
fn commit_packet(data: &[u8], t_height: Option<(u64, u64)>, t_timestamp: u64) -> [u8; 32] {
    use sha2::{Digest, Sha256};
    let mut buf = Vec::with_capacity(8 + 8 + 8 + 32);
    buf.extend_from_slice(&t_timestamp.to_be_bytes());
    let (rn, rh) = t_height.unwrap_or((0, 0));
    buf.extend_from_slice(&rn.to_be_bytes());
    buf.extend_from_slice(&rh.to_be_bytes());
    let mut dh = Sha256::new();
    dh.update(data);
    buf.extend_from_slice(&dh.finalize());
    let mut h = Sha256::new();
    h.update(&buf);
    let out = h.finalize();
    let mut res = [0u8; 32];
    res.copy_from_slice(&out);
    res
}

fn extract_packet_meta(tx: &TxResponse) -> Result<PacketMeta> {
    let event = tx
        .events
        .iter()
        .find(|ev| ev.r#type == "send_packet")
        .ok_or_else(|| anyhow!("send_packet event not found"))?;

    let lookup = |key: &str| -> Result<String> {
        event
            .attributes
            .iter()
            .find(|attr| attr.key == key)
            .map(|attr| attr.value.clone())
            .ok_or_else(|| anyhow!("missing attribute {key}"))
    };

    let sequence = lookup("packet_sequence")?
        .parse::<u64>()
        .context("invalid packet_sequence")?;
    let dst_port = lookup("packet_dst_port")?;
    let dst_channel = lookup("packet_dst_channel")?;
    let data_b64 = lookup("packet_data")?;
    let data = BASE64_STANDARD
        .decode(data_b64.as_bytes())
        .context("invalid base64 packet data")?;

    let timeout_timestamp = lookup("packet_timeout_timestamp")?
        .parse::<u64>()
        .context("invalid timeout timestamp")?;
    let timeout_height = parse_height(&lookup("packet_timeout_height")?)?;

    Ok(PacketMeta {
        sequence,
        data,
        timeout_height,
        timeout_timestamp,
        dst_port,
        dst_channel,
    })
}

fn parse_height(value: &str) -> Result<Option<IbcHeight>> {
    if value.trim().is_empty() || value == "0-0" {
        return Ok(None);
    }
    let mut parts = value.split('-');
    let revision_number = parts
        .next()
        .ok_or_else(|| anyhow!("missing revision number"))?
        .parse::<u64>()
        .context("invalid revision number")?;
    let revision_height = parts
        .next()
        .ok_or_else(|| anyhow!("missing revision height"))?
        .parse::<u64>()
        .context("invalid revision height")?;
    Ok(Some(IbcHeight {
        revision_number,
        revision_height,
    }))
}

// Local copy of extract_send_packet_metadata_tm for tendermint RPC events
fn extract_send_packet_metadata_tm_local(
    events: &Vec<tendermint::abci::Event>,
) -> Option<PacketMeta> {
    for ev in events {
        if ev.kind == "send_packet" {
            let mut seq: Option<u64> = None;
            let mut dst_port: Option<String> = None;
            let mut dst_channel: Option<String> = None;
            let mut data_b64: Option<String> = None;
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
                    // "packet_data" => data_b64 = Some(value.to_string()),
                    "packet_data_hex" => data_b64 = Some(value.to_string()),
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
                // packet_data attribute is base64-encoded; decode to raw bytes for MsgRecvPacket
                // let data = data_b64
                //     .and_then(|s| base64::decode(s.as_bytes()).ok())
                //     .unwrap_or_default();
                return Some(PacketMeta {
                    sequence,
                    data: hex::decode(data_b64.unwrap_or("".to_string())).unwrap(),
                    timeout_height,
                    timeout_timestamp: timeout_timestamp.unwrap_or(0),
                    dst_port: dp,
                    dst_channel: dc,
                });
            }
        }
    }
    None
}
