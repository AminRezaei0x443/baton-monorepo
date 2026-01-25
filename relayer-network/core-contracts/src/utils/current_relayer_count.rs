use cosmwasm_std::DepsMut;

use crate::state::RELAYERS;

pub fn current_relayer_count(deps: &DepsMut) -> u64 {
    let mut count = 0u64;
    for _ in RELAYERS
        .range(deps.storage, None, None, cosmwasm_std::Order::Ascending)
    {
        count += 1;
    }
    count
}
