use cosmwasm_std::{Binary, DepsMut};

use crate::error::ContractError;
use crate::state::{CONFIG, PROPOSALS, ProposalType};
use crate::utils::current_relayer_count;
use crate::utils::current_relayer_count::current_relayer_count;

pub fn process_if_threshold_reached(
    deps: DepsMut,
    proposal_id: u64,
    signature: Binary,
) -> Result<(), ContractError> {
    let config = CONFIG.load(deps.storage)?;
    let mut proposal = PROPOSALS
        .may_load(deps.storage, proposal_id)?
        .ok_or(ContractError::ProposalNotFound {})?;

    if proposal.executed {
        return Ok(()); // Already done
    }

    // Count relayers
    let total_relayers = current_relayer_count(&deps);
    if total_relayers == 0 {
        return Ok(()); // No relayers, no threshold
    }

    let yes_count = proposal.voters.len() as u64;
    // yes_pct = yes_count * 100 / total_relayers
    let yes_pct = yes_count.saturating_mul(100) / total_relayers;

    if yes_pct >= config.threshold_percent {
        // Mark as executed
        proposal.executed = true;
        PROPOSALS.save(deps.storage, proposal_id, &proposal)?;

        // If it's a ChainProposal => parse data & apply changes
        match proposal.proposal_type {
            ProposalType::ChainProposal => {
                let chain_proposal: crate::msg::ChainProposalKind = serde_json::from_str(&proposal.data)
                    .map_err(|_| ContractError::InvalidProposalType {})?;
                crate::execute::apply_chain_proposal::apply_chain_proposal(deps, chain_proposal)?;
            },
            ProposalType::SignProposal => {
                // Nothing, The intent is to record signatures on chain for later usage.
            },
        }
    }

    Ok(())
}
