pub mod query_keys;
pub mod query_proposals;
pub mod query_events;
pub mod query_chain;

use cosmwasm_std::{Deps, Env, Binary, StdResult};

use crate::msg::QueryMsg;

pub fn query(deps: Deps, _env: Env, msg: QueryMsg) -> StdResult<Binary> {
    match msg {
        QueryMsg::QueryKeys {} => query_keys::query_keys(deps),
        QueryMsg::QueryProposals {} => query_proposals::query_proposals(deps),
        QueryMsg::QueryEvents {} => query_events::query_events(deps),
        QueryMsg::QueryChain { chain_id } => query_chain::query_chain(deps, chain_id),
    }
}
