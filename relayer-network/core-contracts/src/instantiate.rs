use cosmwasm_std::{DepsMut, Env, MessageInfo, Response};

use crate::error::ContractError;
use crate::msg::InstantiateMsg;
use crate::state::{CONFIG, Config, PROPOSAL_SEQ, IBC_EVENT_SEQ};

pub fn instantiate(
    deps: DepsMut,
    _env: Env,
    _info: MessageInfo,
    msg: InstantiateMsg,
) -> Result<Response, ContractError> {
    // Default threshold = 67 => ~2/3
    let threshold_percent = msg.threshold_percent.unwrap_or(67);

    // Save config
    let cfg = Config {
        threshold_percent,
    };
    CONFIG.save(deps.storage, &cfg)?;

    // Initialize counters
    PROPOSAL_SEQ.save(deps.storage, &0)?;
    IBC_EVENT_SEQ.save(deps.storage, &0)?;

    Ok(Response::new().add_attribute("action", "instantiate"))
}
