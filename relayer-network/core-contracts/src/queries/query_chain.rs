use cosmwasm_std::{to_binary, Deps, StdResult};
use crate::state::CHAINS;
use crate::msg::ChainResponse;

pub fn query_chain(deps: Deps, chain_id: String) -> StdResult<cosmwasm_std::Binary> {
    let chain = CHAINS.load(deps.storage, chain_id)?;
    to_binary(&ChainResponse { chain })
}
