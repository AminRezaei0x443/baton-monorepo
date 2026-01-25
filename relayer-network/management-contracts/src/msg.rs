use cosmwasm_std::Binary;
use schemars::JsonSchema;
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize, JsonSchema)]
pub struct InstantiateMsg {
    pub public_keys: Vec<Binary>, // Initial list of stored public keys
}

#[derive(Serialize, Deserialize, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub enum ExecuteMsg {
    Verify {
        message: Binary,
        signatures: Vec<Binary>,
        target: String,
    },
    UpdateKeys {
        public_keys: Vec<Binary>,
        signatures: Vec<Binary>,
    },
    WithdrawRequest {
        targets: Vec<String>,
        denom: String,
        amount: u128,
        signatures: Vec<Binary>,
    },
}

#[derive(Serialize, Deserialize, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub enum QueryMsg {
    GetPublicKeys {},
}