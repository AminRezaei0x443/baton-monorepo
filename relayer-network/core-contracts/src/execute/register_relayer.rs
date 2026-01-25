use std::hash::Hash;

use cosmwasm_std::{
    DepsMut, MessageInfo, Response,
};

use crate::error::ContractError;
use crate::state::{RelayerInfo, RELAYERS};
use crate::utils::is_relayer::is_validator;

pub fn execute_register_relayer(
    deps: DepsMut,
    info: MessageInfo,
    networks: Vec<String>,
) -> Result<Response, ContractError> {
    let is_validator = is_validator(&deps, &info.sender).expect("failed to fetch validators");
    if !is_validator {
        return Err(ContractError::Unauthorized {});
    }

    // All checks passed, register the relayer
    let relayer_info = RelayerInfo {
        addr: info.sender.clone(),
        networks,
    };
    RELAYERS.save(deps.storage, &info.sender, &relayer_info)?;

    Ok(Response::new()
        .add_attribute("action", "register_relayer")
        .add_attribute("relayer", info.sender))
}
