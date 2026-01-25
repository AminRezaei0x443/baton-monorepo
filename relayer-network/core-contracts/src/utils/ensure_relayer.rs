use cosmwasm_std::{Addr, DepsMut};

use crate::error::ContractError;
use crate::utils::is_relayer::is_relayer;

pub fn ensure_relayer(deps: &DepsMut, sender: &Addr) -> Result<(), ContractError> {
    if !is_relayer(deps, sender) {
        return Err(ContractError::RelayerNotRegistered {});
    }
    Ok(())
}
