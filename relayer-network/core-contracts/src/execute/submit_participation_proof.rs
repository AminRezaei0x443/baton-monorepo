use cosmwasm_std::{Binary, DepsMut, MessageInfo, Response, StdResult};

use crate::error::ContractError;
use crate::state::{PARTICIPATION_PROOFS, ParticipationProof};
use crate::utils::ensure_relayer::ensure_relayer;

pub fn execute_submit_participation_proof(
    deps: DepsMut,
    info: MessageInfo,
    tx_id: String,
    proof_type: String,
    chain_id: String,
    signature: Binary,
) -> Result<Response, ContractError> {
    ensure_relayer(&deps, &info.sender)?;

    PARTICIPATION_PROOFS.update(
        deps.storage,
        (tx_id.clone(), info.sender.clone()),
        |old| -> StdResult<_> {
            let _ = old; // We either overwrite or create new
            Ok(ParticipationProof {
                tx_id: tx_id.clone(),
                proof_type,
                chain_id,
                signature,
                relayer: info.sender.clone(),
            })
        },
    )?;

    Ok(Response::new()
        .add_attribute("action", "submit_participation_proof")
        .add_attribute("tx_id", tx_id))
}
