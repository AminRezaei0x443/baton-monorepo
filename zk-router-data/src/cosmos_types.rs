#[derive(Clone, PartialEq, prost::Message)]
pub struct ConfigResponse {
    #[prost(string, tag = "1")]
    pub minimum_gas_price: String,
    #[prost(string, tag = "2")]
    pub pruning_keep_recent: String,
    #[prost(string, tag = "3")]
    pub pruning_interval: String,
    #[prost(uint64, tag = "4")]
    pub halt_height: u64,
}