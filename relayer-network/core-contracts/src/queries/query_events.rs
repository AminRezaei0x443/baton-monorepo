use cosmwasm_std::{to_binary, Deps, StdResult};

use crate::msg::EventsResponse;
use crate::state::IBC_EVENTS;

pub fn query_events(deps: Deps) -> StdResult<cosmwasm_std::Binary> {
    let events = IBC_EVENTS
        .range(deps.storage, None, None, cosmwasm_std::Order::Ascending)
        .map(|p| {
            let (_id, event) = p?;
            Ok(event)
        })
        .collect::<StdResult<Vec<_>>>()?;

    to_binary(&EventsResponse { events })
}
