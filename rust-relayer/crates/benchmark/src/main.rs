use std::path::PathBuf;

mod ibc_config;
mod relayer;
mod runtime;

use crate::runtime::{BenchmarkConfig, BenchmarkRuntime};
use clap::{Parser, Subcommand};
use tokio::fs;
use xroute_cosmos::chain::Error;

#[derive(Parser, Debug)]
#[command(
    name = "multihop-benchmark",
    about = "Multi-chain benchmark harness for Cosmos relayer operations"
)]
struct Cli {
    /// Path to the benchmark configuration file
    #[arg(short, long, default_value = "configs/benchmark-config.json")]
    config: PathBuf,

    /// Path to the relayer binary to drive IBC commands
    #[arg(long, default_value = "./bin/rly")]
    relayer_binary: PathBuf,

    #[command(subcommand)]
    command: Option<Commands>,
}

#[derive(Subcommand, Debug)]
enum Commands {
    /// Run the IBC setup workflow after loading configuration
    SetupIbc,
    /// Only configure chains and fund relayer account(s)
    SetupChains,
    /// Start the relayer process
    StartRelayer {
        /// If provided, redirect relayer stdout/stderr to this file
        #[arg(short = 'o', long)]
        output: Option<PathBuf>,
    },
    /// Re-check ACKs for sequences that are missing or timed out in CSV
    ReconcileAcks {
        /// Input CSV path produced by FloodIbcTransfers
        #[arg(long, default_value = "ibc_flood_log.csv")]
        csv: PathBuf,
        /// Output CSV path; if omitted, appends ACK updates to input file
        #[arg(long)]
        output: Option<PathBuf>,
        /// Max parallel ack queries
        #[arg(long, default_value_t = 16)]
        concurrency: usize,
    },
    /// Export IBC paths (clients/connections) to JSON
    ExportIbcConfig {
        /// Output JSON file path
        #[arg(short = 'o', long, default_value = "configs/ibc_config.json")]
        output: PathBuf,
    },
    /// Import IBC paths (clients/connections) from JSON
    ImportIbcConfig {
        /// Input JSON file path
        #[arg(short = 'i', long, default_value = "configs/ibc_config.json")]
        input: PathBuf,
    },
    /// Create accounts
    CreateAccounts {
        /// Number of accounts to ensure exist
        #[arg(short = 'n', long, default_value_t = 5)]
        count: usize,
        /// Number of accounts to ensure exist
        #[arg(short = 'f', long)]
        force_topup: bool,
        /// Path to the accounts file storing mnemonic/address pairs
        #[arg(long, default_value = "accounts.json")]
        accounts_file: PathBuf,
    },
    /// Send IBC transfer
    SendIbcTransfer {
        #[arg(short = 'i', long)]
        account_index: usize,
        #[arg(short = 's', long)]
        src: String,
        #[arg(short = 'c', long)]
        channel: String,
        #[arg(short = 'a', long)]
        amount: u128,
    },
    CheckBalance {
        #[arg(short = 'i', long)]
        account_index: Option<usize>,
        #[arg(short = 'a', long)]
        address: Option<String>,
    },
    CheckTx {
        #[arg(short = 'c', long)]
        chain: String,
        #[arg(long)]
        hash: String,
    },
    /// Send many IBC transfers in parallel using different accounts
    FloodIbcTransfers {
        /// Source chain id
        #[arg(short = 's', long)]
        src: String,
        /// Destination chain id (for stats; ack is checked on source)
        #[arg(short = 'd', long)]
        dst: String,
        /// Source channel id (on src chain)
        #[arg(short = 'c', long)]
        channel: String,
        /// Total messages to send
        #[arg(short = 'n', long)]
        count: usize,
        /// Send rate (messages per second)
        #[arg(short = 'r', long)]
        rate: f64,
        /// Transfer amount per message
        #[arg(short = 'a', long)]
        amount: u128,
        /// Path to accounts list (mnemonic/address)
        #[arg(long, default_value = "configs/accounts.json")]
        accounts_file: PathBuf,
        /// CSV log path for event timestamps
        #[arg(long, default_value = "ibc_flood_log.csv")]
        csv: PathBuf,
        /// Number of parallel ACK workers
        #[arg(long, default_value_t = 4)]
        ack_workers: usize,
        /// Number of IBC transfer messages to pack per transaction
        #[arg(long, default_value_t = 1)]
        msgs_per_tx: usize,
    },
}

#[tokio::main]
async fn main() -> Result<(), Error> {
    dotenv::dotenv().ok();

    let cli = Cli::parse();
    let config_bytes = fs::read(&cli.config).await.map_err(Error::std)?;
    let config: BenchmarkConfig = serde_json::from_slice(&config_bytes).map_err(Error::std)?;

    let runtime = BenchmarkRuntime::from_config(config, cli.relayer_binary)?;
    match cli.command {
        Some(Commands::SetupIbc) => runtime.setup_ibc().await?,
        Some(Commands::SetupChains) => runtime.setup_chains().await?,
        Some(Commands::StartRelayer { output }) => runtime.start_relayer(output.as_deref()).await?,
        Some(Commands::ExportIbcConfig { output }) => {
            runtime.export_ibc_config(&output).await?;
            println!("Exported IBC config to {}", output.display());
        }
        Some(Commands::ImportIbcConfig { input }) => {
            runtime.import_ibc_config(&input).await?;
            println!("Imported IBC config from {}", input.display());
        }
        Some(Commands::CreateAccounts {
            count,
            force_topup,
            accounts_file,
        }) => {
            let accounts = runtime
                .setup_accounts(count, force_topup, &accounts_file)
                .await?;
            println!(
                "Wrote {} account(s) to {}",
                accounts.len(),
                accounts_file.display()
            );
            for (idx, account) in accounts.iter().enumerate() {
                println!(" {}: {}", idx, account.address);
            }
        }
        Some(Commands::SendIbcTransfer {
            amount,
            channel,
            account_index,
            src,
        }) => {
            runtime
                .send_ibc_transfer(account_index, &src, &channel, amount)
                .await?
        }
        Some(Commands::CheckBalance {
            address,
            account_index,
        }) => {
            runtime
                .check_balances(address.as_deref(), account_index)
                .await?
        }
        Some(Commands::CheckTx { chain, hash }) => runtime.check_tx(&chain, &hash).await?,
        Some(Commands::FloodIbcTransfers {
            src,
            dst,
            channel,
            count,
            rate,
            amount,
            accounts_file,
            csv,
            ack_workers,
            msgs_per_tx,
        }) => {
            runtime
                .flood_ibc_transfers_parallel(
                    &src,
                    &dst,
                    &channel,
                    amount,
                    count,
                    rate,
                    &accounts_file,
                    &csv,
                    ack_workers,
                    msgs_per_tx,
                )
                .await?
        }
        Some(Commands::ReconcileAcks {
            csv,
            output,
            concurrency,
        }) => {
            runtime
                .reconcile_acks(&csv, output.as_deref(), concurrency)
                .await?
        }
        None => runtime.print_summary(),
    }

    Ok(())
}
