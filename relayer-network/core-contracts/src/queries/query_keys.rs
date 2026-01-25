use cosmwasm_std::{to_binary, Addr, Deps, StdResult};

use crate::msg::KeysResponse;
use crate::state::RELAYERS;

pub fn query_keys(deps: Deps) -> StdResult<cosmwasm_std::Binary> {
    let relayers = RELAYERS
        .range(deps.storage, None, None, cosmwasm_std::Order::Ascending)
        .map(|item| {
            let (_key, relayer) = item?;
            Ok((relayer.addr, relayer.networks))
        })
        .collect::<StdResult<Vec<_>>>()?;

    to_binary(&KeysResponse { relayers })
}
