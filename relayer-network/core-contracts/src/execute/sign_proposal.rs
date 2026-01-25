use cosmwasm_std::{Binary, DepsMut, MessageInfo, Response};

use crate::error::ContractError;
use crate::execute::process_if_threshold_reached::process_if_threshold_reached;
use crate::state::{PROPOSALS};
use crate::utils::ensure_relayer::ensure_relayer;

pub fn execute_sign_proposal(
    deps: DepsMut,
    info: MessageInfo,
    proposal_id: u64,
    signature: Binary,
) -> Result<Response, ContractError> {
    ensure_relayer(&deps, &info.sender)?;

    // Load the proposal
    let mut proposal = PROPOSALS
        .may_load(deps.storage, proposal_id)?
        .ok_or(ContractError::ProposalNotFound {})?;

    if proposal.executed {
        return Err(ContractError::ProposalAlreadyExecuted {});
    }

    // If already in yes, error
    if proposal.voters.iter().any(|x| x == &info.sender) {
        return Err(ContractError::AlreadyVoted {});
    }

    proposal.voters.push(info.sender.clone());
    proposal.signatures.push(signature.clone());

    PROPOSALS.save(deps.storage, proposal_id, &proposal)?;

    // Check threshold
    process_if_threshold_reached(deps, proposal_id, signature)?;

    Ok(Response::new()
        .add_attribute("action", "sign_proposal")
        .add_attribute("proposal_id", proposal_id.to_string()))
}
