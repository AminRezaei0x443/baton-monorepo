pub mod register_relayer;
pub mod create_chain_proposal;
pub mod create_sign_proposal;
pub mod sign_proposal;
pub mod submit_ibc_event;
pub mod submit_participation_proof;
pub mod process_if_threshold_reached;
pub mod apply_chain_proposal;

use cosmwasm_std::{DepsMut, Env, MessageInfo, Response};

use crate::error::ContractError;
use crate::msg::ExecuteMsg;

pub fn execute(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    msg: ExecuteMsg,
) -> Result<Response, ContractError> {
    match msg {
        ExecuteMsg::RegisterRelayer { networks } => {
            register_relayer::execute_register_relayer(deps, info, networks)
        }
        ExecuteMsg::CreateChainProposal { proposal_kind } => {
            create_chain_proposal::execute_create_chain_proposal(deps, info, proposal_kind)
        }
        ExecuteMsg::CreateSignProposal { purpose, json_payload } => {
            create_sign_proposal::execute_create_sign_proposal(deps, info, purpose, json_payload)
        }
        ExecuteMsg::SignProposal { proposal_id, signature } => {
            sign_proposal::execute_sign_proposal(deps, info, proposal_id, signature)
        }
        ExecuteMsg::SubmitIBCEvent {
            event_type,
            source_chain,
            destination_chain,
            tx_hash,
            attributes,
        } => {
            submit_ibc_event::execute_submit_ibc_event(
                deps, info,
                event_type, source_chain, destination_chain,
                tx_hash, attributes
            )
        }
        ExecuteMsg::SubmitParticipationProof {
            tx_id,
            proof_type,
            chain_id,
            signature,
        } => {
            submit_participation_proof::execute_submit_participation_proof(
                deps, info,
                tx_id, proof_type, chain_id,
                signature
            )
        }
    }
}
