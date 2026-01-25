use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;

// Minimal structures to parse and write relayer config.yaml "paths" entries

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct PathEnd {
    #[serde(rename = "chain-id")]
    pub chain_id: String,
    #[serde(rename = "client-id")]
    pub client_id: String,
    #[serde(rename = "connection-id")]
    pub connection_id: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct Hop {
    #[serde(rename = "chain-id")]
    pub chain_id: String,
    #[serde(rename = "path-ends")]
    pub path_ends: Vec<PathEnd>,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct IbcPath {
    pub src: PathEnd,
    pub dst: PathEnd,
    #[serde(default)]
    pub hops: Vec<Hop>,
    #[serde(default, rename = "src-channel-filter")]
    pub src_channel_filter: Option<serde_yaml::Value>,
    #[serde(default)]
    pub disable: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct ConfigRoot {
    #[serde(default)]
    pub global: serde_yaml::Value,
    #[serde(default)]
    pub chains: serde_yaml::Value,
    #[serde(default)]
    pub paths: BTreeMap<String, IbcPath>,
}

// JSON import/export schema

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct ConnectionEntry {
    pub name: String,
    pub src: PathEnd,
    pub dst: PathEnd,
    #[serde(default)]
    pub hops: Vec<Hop>,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct ChannelEntry {
    pub path_name: String,
    pub src_chain: String,
    pub dst_chain: String,
    pub src_port: String,
    pub dst_port: String,
    pub src_channel: String,
    pub dst_channel: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct IbcConfigJson {
    #[serde(default)]
    pub connections: Vec<ConnectionEntry>,
    #[serde(default)]
    pub channels: Vec<ChannelEntry>,
}
