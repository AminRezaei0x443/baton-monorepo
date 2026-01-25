use xroute_cosmos::grpc::CosmosChainWithGrpc;
use xroute_cosmos::rpc::CosmosChainWithRpc;

#[tokio::test]
async fn rpc_query_packets() -> anyhow::Result<()> {
    let rpc = CosmosChainWithRpc::new(
        "http://157.180.38.175:10266",
        "chain-a",
        "cosmos",
        "stake"
    );
    let x = rpc.search_send_packet_txs("transfer", "channel-0", 18860, 0).await?;
    Ok(())
}

#[tokio::test]
async fn rpc_latest_packets() -> anyhow::Result<()> {
    let rpc = CosmosChainWithRpc::new(
        "http://157.180.38.175:10266",
        "chain-a",
        "cosmos",
        "stake"
    );
    let x = rpc.latest_send_packet_seq("transfer", "channel-0").await?;
    println!("{:?}", x);
    Ok(())
}

// #[tokio::test]
// async fn grpc_query_packets() -> anyhow::Result<()> {
//     let rpc = CosmosChainWithGrpc::new(
//         "http://157.180.38.175:10090",
//         "chain-a",
//         "cosmos",
//         "stake"
//     );
//     let x = rpc.search_send_packet_txs("transfer", "channel-0", 18860, 0).await?;
//     Ok(())
// }