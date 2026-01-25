use cosmwasm_std::{DepsMut, MessageInfo, Response};

use crate::error::ContractError;
use crate::state::{IBC_EVENT_SEQ, IBC_EVENTS, IbcEvent};
use crate::utils::ensure_relayer::ensure_relayer;

pub fn execute_submit_ibc_event(
    deps: DepsMut,
    info: MessageInfo,
    event_type: String,
    source_chain: String,
    destination_chain: String,
    tx_hash: String,
    attributes: Option<Vec<(String, String)>>,
) -> Result<Response, ContractError> {
    ensure_relayer(&deps, &info.sender)?;

    let mut id = IBC_EVENT_SEQ.load(deps.storage)?;
    id += 1;
    IBC_EVENT_SEQ.save(deps.storage, &id)?;

    let event = IbcEvent {
        id,
        event_type,
        source_chain,
        destination_chain,
        tx_hash,
        attributes: attributes.unwrap_or_default(),
    };

    IBC_EVENTS.save(deps.storage, id, &event)?;

    Ok(Response::new()
        .add_attribute("action", "submit_ibc_event")
        .add_attribute("ibc_event_id", id.to_string()))
}
