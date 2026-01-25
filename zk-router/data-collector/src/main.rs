mod rpc;
mod abci;
mod types;
mod util;
mod proof;
mod gc;
mod abci_rpc;
mod cosmos_types;
mod verify;
mod ez_types;

use anyhow::Result;
use crate::abci::CollectionEngine::RPC;
use crate::gc::GeneralDataCollector;
use crate::proof::DataWithProof;
use crate::verify::verify;

const GRPC_ADDR: &str = "grpc://cosmoshub-mainnet.grpc.l0vd.com:80";
const RPC_ADDR: &str = "https://cosmoshub.tendermintrpc.lava.build";

#[tokio::main]
async fn main() -> Result<()> {
    let collector = abci::RouterDataCollector::new_rpc(RPC_ADDR.to_string()).await?;
    let f = collector.get_tendermint_client_state("07-tendermint-13".to_string()).await?;
    let d = f.read(None).unwrap().data;
    println!("{d:?}");
    Ok(())
}

#[cfg(test)]
mod tests {
    use crate::{abci, GRPC_ADDR, RPC_ADDR};
    use anyhow::Result;
    use tendermint_light_client_verifier::{ProdVerifier, Verifier};
    use crate::gc::GeneralDataCollector;

    #[tokio::test]
    async fn test_client_seq_no() -> Result<()> {
        let collector = abci::RouterDataCollector::new_grpc(GRPC_ADDR.to_string()).await?;
        let seq_no = collector.with_height(21686266).get_next_seq_no_client().await?;
        let header = hex::decode("a7f6aa089f4e2dfa0c520e0ea38cc215d6c8fcca25aaab4e7252ab89d7108d3a")?;
        let seq = seq_no.read(Some(header))?;
        assert_eq!(seq, 1319);
        Ok(())
    }

    #[tokio::test]
    async fn test_client_seq_no_rpc() -> Result<()> {
        let collector = abci::RouterDataCollector::new_rpc(RPC_ADDR.to_string()).await?;
        let seq_no = collector.with_height(21686266).get_next_seq_no_client().await?;
        println!("Height: {:?}", seq_no.height());
        let header = hex::decode("1dda380283d87de1478bcdcf40944821873ed20fda121585505f0aab33771cea")?;
        let seq = seq_no.read(Some(header))?;
        assert_eq!(seq, 1319);
        Ok(())
    }

    #[tokio::test]
    async fn test_conn_seq_no() -> Result<()> {
        let collector = abci::RouterDataCollector::new_grpc(GRPC_ADDR.to_string()).await?;
        let seq_no = collector.with_height(21670812).get_next_seq_no_conn().await?;
        let header = hex::decode("3130beec5e1cac0dd084b8372dca7a6eeaca51be6e4ef3f26aef4281c84e6f5d")?;
        let seq = seq_no.read(Some(header))?;
        assert_eq!(seq, 1051);
        Ok(())
    }

    #[tokio::test]
    async fn test_get_clients_general() -> Result<()> {
        let collector = GeneralDataCollector::new_rpc(RPC_ADDR.to_string()).await?;
        let clients = collector.get_clients().await?;
        println!("Got clients: {:?}", clients);
        Ok(())
    }
    #[tokio::test]
    async fn test_connections_general() -> Result<()> {
        let collector = GeneralDataCollector::new_rpc(RPC_ADDR.to_string()).await?;
        let connections = collector.get_connections().await?;
        println!("Got connections: {:?}", connections);
        Ok(())
    }

    #[tokio::test]
    async fn test_commit() -> Result<()> {
        let collector = abci::RouterDataCollector::new_rpc(RPC_ADDR.to_string()).await?;
        let header = collector.get_signed_header(None).await?;
        println!("Got header: {:?}", header);
        Ok(())
    }

    #[tokio::test]
    async fn test_config() -> Result<()> {
        let collector = GeneralDataCollector::new_rpc(RPC_ADDR.to_string()).await?;
        let config = collector.get_config().await?;
        println!("Got config: {:?}", config);
        Ok(())
    }
    #[tokio::test]
    async fn test_v() -> Result<()> {
        let x = ProdVerifier::default();
        // x.verify_update_header()
        let collector = GeneralDataCollector::new_rpc(RPC_ADDR.to_string()).await?;
        let config = collector.get_config().await?;
        println!("Got config: {:?}", config);
        Ok(())
    }
}