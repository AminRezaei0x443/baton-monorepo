use std::env;

use anyhow::{Context, Result};
use xroute_relayer::service::{RelayerService, ServiceConfig};

#[tokio::main(flavor = "multi_thread")]
async fn main() -> Result<()> {
    // Minimal CLI: `start [--config <path>]`
    let mut args = env::args().skip(1).collect::<Vec<_>>();
    if args.is_empty() || args[0] == "-h" || args[0] == "--help" {
        eprintln!(
            "usage: xroute-relayer start [--config <path>]\n  Reads JSON config compatible with tests (src/dst/hops/path).\n  If --config is omitted, uses $RELAYER_CONFIG or $MULTIHOP_E2E_CONFIG."
        );
        std::process::exit(1);
    }
    let cmd = args.remove(0);
    match cmd.as_str() {
        "start" => {
            let mut cfg_path: Option<String> = None;
            let mut i = 0;
            while i < args.len() {
                match args[i].as_str() {
                    "--config" => {
                        if i + 1 >= args.len() {
                            eprintln!("--config requires a path");
                            std::process::exit(2);
                        }
                        cfg_path = Some(args[i + 1].clone());
                        i += 2;
                    }
                    _ => {
                        i += 1;
                    }
                }
            }

            let cfg_path = cfg_path
                .or_else(|| env::var("RELAYER_CONFIG").ok())
                .or_else(|| env::var("MULTIHOP_E2E_CONFIG").ok())
                .ok_or_else(|| anyhow::anyhow!(
                    "config path is required: pass --config or set RELAYER_CONFIG/MULTIHOP_E2E_CONFIG"
                ))?;

            let cfg_bytes = tokio::fs::read(&cfg_path)
                .await
                .with_context(|| format!("unable to read config from {cfg_path}"))?;
            let cfg: ServiceConfig = serde_json::from_slice(&cfg_bytes)
                .with_context(|| format!("invalid JSON config at {cfg_path}"))?;

            let service = RelayerService::from_config(cfg).await?;
            service.run().await?;
        }
        other => {
            eprintln!("unknown command: {}", other);
            std::process::exit(1);
        }
    }
    Ok(())
}
