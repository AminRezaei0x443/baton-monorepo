use cosmwasm_std::{DepsMut, MessageInfo, Response};

use crate::error::ContractError;
use crate::msg::ChainProposalKind;
use crate::state::{Proposal, PROPOSAL_SEQ, PROPOSALS, ProposalType};
use crate::utils::ensure_relayer::ensure_relayer;

pub fn execute_create_chain_proposal(
    deps: DepsMut,
    info: MessageInfo,
    proposal_kind: ChainProposalKind,
) -> Result<Response, ContractError> {
    ensure_relayer(&deps, &info.sender)?;

    let data_str = serde_json::to_string(&proposal_kind)
        .map_err(|_| ContractError::InvalidProposalData {})?;

    let mut proposal_id = PROPOSAL_SEQ.load(deps.storage)?;
    proposal_id += 1;
    PROPOSAL_SEQ.save(deps.storage, &proposal_id)?;

    let proposal = Proposal {
        id: proposal_id,
        proposal_type: ProposalType::ChainProposal,
        data: data_str,
        voters: vec![],
        signatures: vec![],
        executed: false,
    };
    PROPOSALS.save(deps.storage, proposal_id, &proposal)?;

    Ok(Response::new()
        .add_attribute("action", "create_chain_proposal")
        .add_attribute("proposal_id", proposal_id.to_string()))
}
