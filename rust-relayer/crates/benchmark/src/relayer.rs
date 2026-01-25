use std::collections::BTreeMap;
use std::ffi::OsString;
use std::io;
use std::path::PathBuf;
use std::process::Stdio;

use ibc_proto::ibc::core::channel::v1::Order;
use serde::{Deserialize, Serialize};
use tokio::process::{Child, Command};
use tokio::sync::Mutex;
use xroute_cosmos::chain::Error;

fn parse_error(message: impl Into<String>) -> Error {
    Error::std(io::Error::other(message.into()))
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PathStatus {
    pub index: usize,
    pub name: String,
    pub has_channels: bool,
    pub has_clients: bool,
    pub has_connection: bool,
    pub endpoints: Vec<String>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ChainStatus {
    pub index: usize,
    pub name: String,
    pub chain_type: String,
    pub has_key: bool,
    pub has_balance: bool,
    pub has_path: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct KeyRecord {
    pub name: String,
    pub address: String,
}

#[derive(Default, Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct ChainConfig {
    pub key: String,
    #[serde(rename = "chain-id")]
    pub chain_id: String,
    #[serde(rename = "rpc-addr")]
    pub rpc_addr: String,
    #[serde(rename = "account-prefix")]
    pub account_prefix: String,
    #[serde(rename = "keyring-backend")]
    pub keyring_backend: String,
    #[serde(rename = "gas-adjustment")]
    pub gas_adjustment: f64,
    #[serde(rename = "gas-prices")]
    pub gas_prices: String,
    pub debug: bool,
    pub timeout: String,
    #[serde(rename = "output-format")]
    pub output_format: String,
    #[serde(rename = "sign-mode")]
    pub sign_mode: String,
}

#[derive(Debug, Clone, PartialEq, Serialize)]
pub struct RChainConfig<'a> {
    #[serde(rename = "type")]
    pub chain_type: String,
    #[serde(rename = "value")]
    pub chain: &'a ChainConfig,
}

/// An IBC Relayer is capable of working with several chains and send ibc messages,
/// updates, create connections and clients, ...
pub trait IbcRelayer {
    async fn initialize(&self) -> Result<(), Error>;

    async fn configure_chain(&self, config: ChainConfig) -> Result<(), Error>;
    async fn load_keys(
        &self,
        key_id: &str,
        seed_phrase: Option<&str>,
        chain_id: &str,
    ) -> Result<(), Error>;
    async fn use_key(&self, key_id: &str, chain_id: &str) -> Result<(), Error>;

    async fn new_path<I>(&self, name: &str, src: &str, dst: &str, hops: I) -> Result<(), Error>
    where
        I: IntoIterator,
        I::Item: AsRef<str>;
    async fn create_clients(&self, path_name: &str) -> Result<(), Error>;
    async fn create_connections(&self, path_name: &str) -> Result<(), Error>;
    async fn create_channel(
        &self,
        path_name: &str,
        name: &str,
        src_port: &str,
        dst_port: &str,
        order: Order,
        version: &str,
    ) -> Result<(), Error>;

    #[allow(dead_code)]
    async fn update_client(&self, path_name: &str, chain_id: &str) -> Result<(), Error>;

    async fn start(
        &self,
        blocking: bool,
        stream_output: bool,
        output_file: Option<&std::path::Path>,
    ) -> Result<(), Error>;

    async fn list_paths(&self) -> Result<Vec<PathStatus>, Error>;
    async fn list_chains(&self) -> Result<Vec<ChainStatus>, Error>;
    async fn list_keys(&self, chain_id: &str) -> Result<Vec<KeyRecord>, Error>;
}

#[derive(Debug)]
pub struct BinaryRelayer {
    binary: PathBuf,
    home: Option<PathBuf>,
    working_dir: PathBuf,
    config_dir: PathBuf,
    env: BTreeMap<OsString, OsString>,
    forward_parent_env: bool,
    init_args: Vec<OsString>,
    start_args: Vec<OsString>,
    channel_override: bool,
    non_blocking_children: Mutex<Vec<Child>>,
}

impl BinaryRelayer {
    pub fn new<P>(binary: P) -> Result<Self, Error>
    where
        P: Into<PathBuf>,
    {
        let working_dir = std::env::current_dir().map_err(Error::std)?;
        let config_dir = working_dir.join("configs");
        Ok(Self {
            binary: binary.into(),
            home: None,
            working_dir,
            config_dir,
            env: BTreeMap::new(),
            forward_parent_env: true,
            init_args: Vec::new(),
            start_args: Vec::new(),
            channel_override: false,
            non_blocking_children: Mutex::new(Vec::new()),
        })
    }

    pub fn with_home_dir<P>(mut self, home: P) -> Self
    where
        P: Into<PathBuf>,
    {
        self.home = Some(home.into());
        self
    }

    pub fn with_init_arg<S>(mut self, arg: S) -> Self
    where
        S: Into<OsString>,
    {
        self.init_args.push(arg.into());
        self
    }

    #[allow(dead_code)]
    pub fn with_working_dir<P>(mut self, working_dir: P) -> Self
    where
        P: Into<PathBuf>,
    {
        self.working_dir = working_dir.into();
        self
    }

    #[allow(dead_code)]
    pub fn with_config_dir<P>(mut self, config_dir: P) -> Self
    where
        P: Into<PathBuf>,
    {
        self.config_dir = config_dir.into();
        self
    }

    pub fn with_env<K, V>(mut self, key: K, value: V) -> Self
    where
        K: Into<OsString>,
        V: Into<OsString>,
    {
        self.env.insert(key.into(), value.into());
        self
    }

    #[allow(dead_code)]
    pub fn with_forward_parent_env(mut self, enabled: bool) -> Self {
        self.forward_parent_env = enabled;
        self
    }

    #[allow(dead_code)]
    pub fn with_start_arg<S>(mut self, arg: S) -> Self
    where
        S: Into<OsString>,
    {
        self.start_args.push(arg.into());
        self
    }

    #[allow(dead_code)]
    pub fn with_channel_override(mut self, enabled: bool) -> Self {
        self.channel_override = enabled;
        self
    }

    fn push_home(&self, args: &mut Vec<OsString>) {
        if let Some(home) = &self.home {
            args.push(OsString::from("--home"));
            args.push(OsString::from(home));
        }
    }

    fn command_string(&self, args: &[OsString]) -> String {
        let mut parts = Vec::with_capacity(args.len() + 1);
        parts.push(self.binary.to_string_lossy().to_string());
        parts.extend(args.iter().map(|arg| arg.to_string_lossy().into_owned()));
        parts.join(" ")
    }

    fn prepare_command(&self, args: &[OsString]) -> Command {
        let mut command = Command::new(&self.binary);
        command.args(args);
        command.current_dir(&self.working_dir);
        // Explicitly forward parent environment if enabled (defaults to true)
        if self.forward_parent_env {
            command.envs(std::env::vars_os());
        }
        for (key, value) in &self.env {
            command.env(key, value);
        }
        command
    }

    async fn run_command<S>(&self, args: Vec<OsString>, description: S) -> Result<(), Error>
    where
        S: AsRef<str>,
    {
        self.run_command_capture(args, description)
            .await
            .map(|_| ())
    }

    async fn run_command_capture<S>(
        &self,
        args: Vec<OsString>,
        description: S,
    ) -> Result<String, Error>
    where
        S: AsRef<str>,
    {
        let description = description.as_ref();
        let rendered = self.command_string(&args);
        let mut command = self.prepare_command(&args);
        let output = command.output().await.map_err(Error::std)?;
        if output.status.success() {
            return String::from_utf8(output.stdout).map_err(Error::std);
        }

        let stdout = String::from_utf8_lossy(&output.stdout);
        let stderr = String::from_utf8_lossy(&output.stderr);
        let message = format!(
            "{description} failed via `{rendered}` with status {}.\nstdout:\n{stdout}\nstderr:\n{stderr}",
            output.status
        );
        Err(parse_error(message))
    }

    async fn run_command_live<S>(
        &self,
        args: Vec<OsString>,
        description: S,
        output_file: Option<&std::path::Path>,
    ) -> Result<(), Error>
    where
        S: AsRef<str>,
    {
        let description = description.as_ref();
        let mut command = self.prepare_command(&args);
        command.stdin(Stdio::null());
        if let Some(path) = output_file {
            let file = std::fs::OpenOptions::new()
                .create(true)
                .append(true)
                .open(path)
                .map_err(Error::std)?;
            let file2 = file.try_clone().map_err(Error::std)?;
            command.stdout(file);
            command.stderr(file2);
        } else {
            command.stdout(Stdio::inherit());
            command.stderr(Stdio::inherit());
        }

        let mut child = command.spawn().map_err(|err| {
            let message = format!(
                "{description} failed to spawn `{}`: {err}",
                self.command_string(&args)
            );
            parse_error(message)
        })?;

        let status = child.wait().await.map_err(Error::std)?;
        if status.success() {
            Ok(())
        } else {
            Err(parse_error(format!(
                "{description} exited with status {status}"
            )))
        }
    }

    async fn spawn_and_track<S>(
        &self,
        args: Vec<OsString>,
        description: S,
        stream_output: bool,
        output_file: Option<&std::path::Path>,
    ) -> Result<(), Error>
    where
        S: AsRef<str>,
    {
        let description = description.as_ref();
        let mut command = self.prepare_command(&args);
        command.stdin(Stdio::null());
        if let Some(path) = output_file {
            let file = std::fs::OpenOptions::new()
                .create(true)
                .append(true)
                .open(path)
                .map_err(Error::std)?;
            let file2 = file.try_clone().map_err(Error::std)?;
            command.stdout(file);
            command.stderr(file2);
        } else if stream_output {
            command.stdout(Stdio::inherit());
            command.stderr(Stdio::inherit());
        } else {
            command.stdout(Stdio::null());
            command.stderr(Stdio::null());
        }
        let child = command.spawn().map_err(|err| {
            let message = format!(
                "{description} failed to spawn `{}`: {err}",
                self.command_string(&args)
            );
            parse_error(message)
        })?;

        self.non_blocking_children.lock().await.push(child);
        Ok(())
    }

    fn channel_order_to_str(order: Order) -> Result<&'static str, Error> {
        match order {
            Order::Ordered => Ok("ordered"),
            Order::Unordered => Ok("unordered"),
            _ => Err(Error::msg("channel order must be ordered or unordered")),
        }
    }

    async fn write_chain_config(&self, config: &ChainConfig) -> Result<PathBuf, Error> {
        tokio::fs::create_dir_all(&self.config_dir)
            .await
            .map_err(Error::std)?;
        let file_name = format!("{}-config.json", config.chain_id);
        let path = self.config_dir.join(file_name);
        let fconfig = RChainConfig {
            chain_type: "cosmos".to_string(),
            chain: config,
        };
        let json = serde_json::to_vec_pretty(&fconfig).map_err(Error::std)?;
        tokio::fs::write(&path, json).await.map_err(Error::std)?;
        Ok(path)
    }
}

#[allow(clippy::too_many_arguments)]
impl IbcRelayer for BinaryRelayer {
    async fn initialize(&self) -> Result<(), Error> {
        let mut args = vec![OsString::from("config")];
        self.push_home(&mut args);
        args.push(OsString::from("init"));
        args.extend(self.init_args.iter().cloned());

        self.run_command(args, "initializing relayer configuration")
            .await
    }

    async fn configure_chain(&self, config: ChainConfig) -> Result<(), Error> {
        let config_path = self.write_chain_config(&config).await?;
        let alias = config.chain_id.clone();
        let mut args = vec![OsString::from("chains")];
        self.push_home(&mut args);
        args.push(OsString::from("add"));
        args.push(OsString::from("--file"));
        args.push(OsString::from(config_path.as_os_str()));
        args.push(OsString::from(&alias));

        self.run_command(args, format!("configuring chain {alias}"))
            .await
    }

    async fn load_keys(
        &self,
        key_id: &str,
        seed_phrase: Option<&str>,
        chain_id: &str,
    ) -> Result<(), Error> {
        let mut args = vec![OsString::from("keys")];
        self.push_home(&mut args);
        match seed_phrase {
            Some(phrase) => {
                args.push(OsString::from("restore"));
                args.push(OsString::from(chain_id));
                args.push(OsString::from(key_id));
                args.push(OsString::from(phrase));
            }
            None => {
                args.push(OsString::from("add"));
                args.push(OsString::from(chain_id));
                args.push(OsString::from(key_id));
            }
        }

        self.run_command(args, format!("loading key {key_id} for chain {chain_id}"))
            .await
    }

    async fn use_key(&self, key_id: &str, chain_id: &str) -> Result<(), Error> {
        let mut args = vec![OsString::from("keys")];
        self.push_home(&mut args);
        args.push(OsString::from("use"));
        args.push(OsString::from(chain_id));
        args.push(OsString::from(key_id));

        self.run_command(
            args,
            format!("setting key {key_id} as active for chain {chain_id}"),
        )
        .await
    }

    async fn new_path<I>(&self, name: &str, src: &str, dst: &str, hops: I) -> Result<(), Error>
    where
        I: IntoIterator,
        I::Item: AsRef<str>,
    {
        let mut args = vec![OsString::from("paths")];
        self.push_home(&mut args);
        args.push(OsString::from("new"));
        args.push(OsString::from(src));
        args.push(OsString::from(dst));
        args.push(OsString::from(name));
        for hop in hops {
            args.push(OsString::from(hop.as_ref()));
        }

        self.run_command(args, format!("creating path {name} from {src} to {dst}"))
            .await
    }

    async fn create_clients(&self, path_name: &str) -> Result<(), Error> {
        let mut args = vec![OsString::from("tx")];
        self.push_home(&mut args);
        args.push(OsString::from("clients"));
        args.push(OsString::from(path_name));

        self.run_command(args, format!("creating clients for path {path_name}"))
            .await
    }

    async fn create_connections(&self, path_name: &str) -> Result<(), Error> {
        let mut args = vec![OsString::from("tx")];
        self.push_home(&mut args);
        args.push(OsString::from("connection"));
        args.push(OsString::from(path_name));

        self.run_command(args, format!("creating connection for path {path_name}"))
            .await
    }

    async fn create_channel(
        &self,
        path_name: &str,
        name: &str,
        src_port: &str,
        dst_port: &str,
        order: Order,
        version: &str,
    ) -> Result<(), Error> {
        let order = Self::channel_order_to_str(order)?;
        let mut args = vec![OsString::from("tx")];
        self.push_home(&mut args);
        args.push(OsString::from("channel"));
        args.push(OsString::from(path_name));
        args.push(OsString::from("--src-port"));
        args.push(OsString::from(src_port));
        args.push(OsString::from("--dst-port"));
        args.push(OsString::from(dst_port));
        args.push(OsString::from("--order"));
        args.push(OsString::from(order));
        args.push(OsString::from("--version"));
        args.push(OsString::from(version));
        if self.channel_override {
            args.push(OsString::from("--override"));
        }

        self.run_command(args, format!("creating channel {name} on path {path_name}"))
            .await
    }

    async fn update_client(&self, path_name: &str, chain_id: &str) -> Result<(), Error> {
        let mut args = vec![OsString::from("tx")];
        self.push_home(&mut args);
        args.push(OsString::from("update-client"));
        args.push(OsString::from(path_name));
        args.push(OsString::from(chain_id));

        self.run_command(
            args,
            format!("updating client on path {path_name} for chain {chain_id}"),
        )
        .await
    }

    async fn start(
        &self,
        blocking: bool,
        stream_output: bool,
        output_file: Option<&std::path::Path>,
    ) -> Result<(), Error> {
        let mut args = vec![OsString::from("start")];
        self.push_home(&mut args);
        args.extend(self.start_args.iter().cloned());

        if blocking {
            if stream_output {
                self.run_command_live(args, "starting relayer", output_file)
                    .await
            } else {
                // Non-streaming blocking: redirect to file if provided, else run without output
                if let Some(path) = output_file {
                    let mut command = self.prepare_command(&args);
                    command.stdin(Stdio::null());
                    let file = std::fs::OpenOptions::new()
                        .create(true)
                        .append(true)
                        .open(path)
                        .map_err(Error::std)?;
                    let file2 = file.try_clone().map_err(Error::std)?;
                    command.stdout(file);
                    command.stderr(file2);

                    let status = command.status().await.map_err(Error::std)?;
                    if status.success() {
                        Ok(())
                    } else {
                        Err(parse_error(format!(
                            "starting relayer exited with status {status}"
                        )))
                    }
                } else {
                    self.run_command(args, "starting relayer").await
                }
            }
        } else {
            self.spawn_and_track(
                args,
                "starting relayer in background",
                stream_output,
                output_file,
            )
            .await
        }
    }

    async fn list_paths(&self) -> Result<Vec<PathStatus>, Error> {
        let mut args = vec![];
        self.push_home(&mut args);
        args.push(OsString::from("paths"));
        args.push(OsString::from("list"));

        let output = self.run_command_capture(args, "listing paths").await?;
        Self::parse_paths_output(&output)
    }

    async fn list_chains(&self) -> Result<Vec<ChainStatus>, Error> {
        let mut args = vec![OsString::from("chains")];
        self.push_home(&mut args);
        args.push(OsString::from("list"));

        let output = self.run_command_capture(args, "listing chains").await?;
        Self::parse_chains_output(&output)
    }

    async fn list_keys(&self, chain_id: &str) -> Result<Vec<KeyRecord>, Error> {
        let mut args = vec![OsString::from("keys")];
        self.push_home(&mut args);
        args.push(OsString::from("list"));
        args.push(OsString::from(chain_id));

        let description = format!("listing keys for {chain_id}");
        let output = self.run_command_capture(args, &description).await?;
        Self::parse_keys_output(&output)
    }
}

impl BinaryRelayer {
    fn parse_paths_output(output: &str) -> Result<Vec<PathStatus>, Error> {
        output
            .lines()
            .filter(|line| !line.trim().is_empty())
            .map(Self::parse_path_line)
            .collect()
    }

    fn parse_path_line(line: &str) -> Result<PathStatus, Error> {
        let (left, right) = line
            .split_once("->")
            .ok_or_else(|| parse_error("unexpected path line format"))?;

        let (index_part, name_part) = left
            .split_once(':')
            .ok_or_else(|| parse_error("missing path index"))?;
        let index: usize = index_part
            .trim()
            .parse()
            .map_err(|_| parse_error("invalid path index"))?;
        let name = name_part.trim().to_string();

        let (status_part, endpoints_part) = right
            .rsplit_once('(')
            .ok_or_else(|| parse_error("missing path endpoints"))?;
        let endpoints_raw = endpoints_part.trim().trim_end_matches(')').trim();
        let endpoints = endpoints_raw
            .split("<>")
            .map(|segment| segment.trim().to_string())
            .filter(|segment| !segment.is_empty())
            .collect::<Vec<_>>();

        let has_channels = Self::parse_marker(status_part, "chns(")?;
        let has_clients = Self::parse_marker(status_part, "clnts(")?;
        let has_connection = Self::parse_marker(status_part, "conn(")?;

        Ok(PathStatus {
            index,
            name,
            has_channels,
            has_clients,
            has_connection,
            endpoints,
        })
    }

    fn parse_chains_output(output: &str) -> Result<Vec<ChainStatus>, Error> {
        output
            .lines()
            .filter(|line| !line.trim().is_empty())
            .map(Self::parse_chain_line)
            .collect()
    }

    fn parse_chain_line(line: &str) -> Result<ChainStatus, Error> {
        let (left, right) = line
            .split_once("->")
            .ok_or_else(|| parse_error("unexpected chain line format"))?;

        let (index_part, name_part) = left
            .split_once(':')
            .ok_or_else(|| parse_error("missing chain index"))?;
        let index: usize = index_part
            .trim()
            .parse()
            .map_err(|_| parse_error("invalid chain index"))?;
        let name = name_part.trim().to_string();

        let chain_type = Self::extract_segment(right, "type(")?.to_string();
        let has_key = Self::parse_marker(right, "key(")?;
        let has_balance = Self::parse_marker(right, "bal(")?;
        let has_path = Self::parse_marker(right, "path(")?;

        Ok(ChainStatus {
            index,
            name,
            chain_type,
            has_key,
            has_balance,
            has_path,
        })
    }

    fn parse_keys_output(output: &str) -> Result<Vec<KeyRecord>, Error> {
        output
            .lines()
            .filter_map(|line| {
                let trimmed = line.trim();
                if trimmed.is_empty() {
                    return None;
                }
                Some(Self::parse_key_line(trimmed))
            })
            .collect()
    }

    fn parse_key_line(line: &str) -> Result<KeyRecord, Error> {
        let (left, right) = line
            .split_once("->")
            .ok_or_else(|| parse_error("unexpected key line format"))?;
        let left = left.trim();
        let right = right.trim();

        let name = Self::extract_segment(left, "key(")?.to_string();
        if right.is_empty() {
            return Err(parse_error("missing key address"));
        }

        Ok(KeyRecord {
            name,
            address: right.to_string(),
        })
    }

    fn parse_marker(input: &str, label: &str) -> Result<bool, Error> {
        let value = Self::extract_segment(input, label)?;
        match value {
            "✔" => Ok(true),
            "✘" => Ok(false),
            other => Err(parse_error(format!("unexpected marker `{other}`"))),
        }
    }

    fn extract_segment<'a>(input: &'a str, label: &str) -> Result<&'a str, Error> {
        let start = input
            .find(label)
            .ok_or_else(|| parse_error(format!("missing segment `{label}`")))?
            + label.len();
        let end = input[start..]
            .find(')')
            .ok_or_else(|| parse_error(format!("unterminated segment `{label}`")))?
            + start;
        Ok(input[start..end].trim())
    }
}
