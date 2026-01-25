use cosmwasm_std::{Addr, DepsMut, QueryRequest};
use QueryRequest::Staking;
use crate::ContractError;


use crate::state::RELAYERS;

pub fn is_relayer(deps: &DepsMut, sender: &Addr) -> bool {
    RELAYERS.may_load(deps.storage, sender).unwrap_or(None).is_some()
}

pub fn is_validator(deps: &DepsMut, sender: &Addr) -> Result<bool, ContractError> {
    let validators: cosmwasm_std::AllValidatorsResponse = deps.querier.query(&Staking(
        cosmwasm_std::StakingQuery::AllValidators {},
    ))?;

    for v in validators.validators {
        if v.address == sender.to_string() {
            return Ok(true);
        }
    }

    Ok(false)
}