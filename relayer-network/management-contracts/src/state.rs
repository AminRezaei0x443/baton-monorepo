use cosmwasm_std::Binary;
use cosmwasm_storage::{singleton, singleton_read, Singleton, ReadonlySingleton};
use schemars::JsonSchema;
use serde::{Deserialize, Serialize};

pub static PUBLIC_KEYS: &[u8] = b"public_keys";

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
pub struct PublicKeys {
    pub keys: Vec<Binary>,
}

pub fn public_keys_storage(storage: &mut dyn cosmwasm_std::Storage) -> Singleton<PublicKeys> {
    singleton(storage, PUBLIC_KEYS)
}

pub fn public_keys_storage_read(storage: &dyn cosmwasm_std::Storage) -> ReadonlySingleton<PublicKeys> {
    singleton_read(storage, PUBLIC_KEYS)
}