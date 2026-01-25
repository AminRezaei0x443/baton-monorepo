use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use tokio::fs;
use xroute_cosmos::chain::Error;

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

fn config_yaml_path(home: &Path) -> PathBuf {
    home.join("config").join("config.yaml")
}

pub async fn export_to_json(home: &Path, output: &Path) -> Result<(), Error> {
    let yaml_path = config_yaml_path(home);
    let data = fs::read(&yaml_path).await.map_err(Error::std)?;
    let root: ConfigRoot = serde_yaml::from_slice(&data).map_err(Error::std)?;

    let mut out = IbcConfigJson::default();
    for (name, path) in root.paths.into_iter() {
        out.connections.push(ConnectionEntry {
            name,
            src: path.src,
            dst: path.dst,
            hops: path.hops,
        });
    }

    // Channels are not stored in config; leave empty unless we later persist them separately.
    let json = serde_json::to_vec_pretty(&out).map_err(Error::std)?;
    if let Some(parent) = output.parent() {
        fs::create_dir_all(parent).await.map_err(Error::std)?;
    }
    fs::write(output, json).await.map_err(Error::std)?;
    Ok(())
}

pub async fn import_from_json(home: &Path, input: &Path) -> Result<(), Error> {
    // Read JSON
    let json = fs::read(input).await.map_err(Error::std)?;
    let cfg: IbcConfigJson = serde_json::from_slice(&json).map_err(Error::std)?;

    // Load existing YAML (requires relayer init to have been run at least once)
    let yaml_path = config_yaml_path(home);
    let existing_bytes = fs::read(&yaml_path).await.map_err(Error::std)?;
    let mut root: ConfigRoot = serde_yaml::from_slice(&existing_bytes).map_err(Error::std)?;

    // Upsert/replace paths from JSON
    for c in cfg.connections {
        let name = if c.name.trim().is_empty() {
            format!("p-{}-{}", c.src.chain_id, c.dst.chain_id)
        } else {
            c.name
        };
        let entry = IbcPath {
            src: c.src,
            dst: c.dst,
            hops: c.hops,
            src_channel_filter: Some(
                serde_yaml::from_str("{\n  rule: \"\",\n  channel-list: []\n}")
                    .unwrap_or(serde_yaml::Value::Null),
            ),
            disable: false,
        };
        root.paths.insert(name, entry);
    }

    // Write back YAML
    let yaml_out = serde_yaml::to_string(&root).map_err(Error::std)?;
    if let Some(parent) = yaml_path.parent() {
        fs::create_dir_all(parent).await.map_err(Error::std)?;
    }
    fs::write(&yaml_path, yaml_out).await.map_err(Error::std)?;

    // Channels are not applied to config; if provided, store alongside for reference
    // to assist external tooling (optional best-effort).
    // We persist them under the relayer home for portability: $HOME/config/channels.json
    let channels_path = home.join("config").join("channels.json");
    let channels_json = serde_json::to_vec_pretty(&IbcConfigJson {
        connections: vec![],
        channels: cfg.channels,
    })
    .map_err(Error::std)?;
    fs::write(channels_path, channels_json)
        .await
        .map_err(Error::std)?;

    Ok(())
}
