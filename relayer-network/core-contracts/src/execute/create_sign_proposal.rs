use cosmwasm_std::{DepsMut, MessageInfo, Response};
use serde_json::json;

use crate::error::ContractError;
use crate::state::{Proposal, PROPOSAL_SEQ, PROPOSALS, ProposalType};
use crate::utils::ensure_relayer::ensure_relayer;

pub fn execute_create_sign_proposal(
    deps: DepsMut,
    info: MessageInfo,
    purpose: String,
    json_payload: String,
) -> Result<Response, ContractError> {
    ensure_relayer(&deps, &info.sender)?;
    
    let data_json = json!({
        "purpose": purpose,
        "payload": json_payload,
    });

    let mut proposal_id = PROPOSAL_SEQ.load(deps.storage)?;
    proposal_id += 1;
    PROPOSAL_SEQ.save(deps.storage, &proposal_id)?;

    let proposal = Proposal {
        id: proposal_id,
        proposal_type: ProposalType::SignProposal,
        data: data_json.to_string(),
        voters: vec![],
        signatures: vec![],
        executed: false,
    };
    PROPOSALS.save(deps.storage, proposal_id, &proposal)?;

    Ok(Response::new()
        .add_attribute("action", "create_sign_proposal")
        .add_attribute("proposal_id", proposal_id.to_string()))
}
