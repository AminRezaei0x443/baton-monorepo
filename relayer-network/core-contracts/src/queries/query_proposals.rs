use cosmwasm_std::{to_binary, Deps, StdResult};

use crate::msg::ProposalsResponse;
use crate::state::PROPOSALS;

pub fn query_proposals(deps: Deps) -> StdResult<cosmwasm_std::Binary> {
    let proposals = PROPOSALS
        .range(deps.storage, None, None, cosmwasm_std::Order::Ascending)
        .map(|p| {
            let (_id, proposal) = p?;
            Ok(proposal)
        })
        .collect::<StdResult<Vec<_>>>()?;

    to_binary(&ProposalsResponse { proposals })
}
