use cosmwasm_std::{
    attr, entry_point, to_binary, Addr, BankMsg, Binary, CosmosMsg, Deps, DepsMut, Env,
    MessageInfo, QueryResponse, Response, StdResult, Uint128,
};
use crate::error::ContractError;
use crate::msg::{ExecuteMsg, InstantiateMsg, QueryMsg};
use crate::state::{public_keys_storage, public_keys_storage_read, PublicKeys};
use cosmwasm_crypto::{Pubkey, Signature, verify_signature};
use sha2::Digest;

const THRESHOLD_NUMERATOR: u64 = 2;
const THRESHOLD_DENOMINATOR: u64 = 3;

#[entry_point]
pub fn instantiate(
    deps: DepsMut,
    _env: Env,
    _info: MessageInfo,
    msg: InstantiateMsg,
) -> StdResult<Response> {
    if msg.public_keys.is_empty() {
        return Err(StdError::generic_err("Public keys cannot be empty"));
    }

    let public_keys = PublicKeys { keys: msg.public_keys };
    public_keys_storage(deps.storage).save(&public_keys)?;

    Ok(Response::default())
}

#[entry_point]
pub fn execute(
    deps: DepsMut,
    env: Env,
    info: MessageInfo,
    msg: ExecuteMsg,
) -> Result<Response, ContractError> {
    match msg {
        ExecuteMsg::Verify { message, signatures, target } => {
            execute_verify(deps, env, info, message, signatures, target)
        }
        ExecuteMsg::UpdateKeys { public_keys, signatures } => {
            execute_update_keys(deps, env, info, public_keys, signatures)
        }
        ExecuteMsg::WithdrawRequest { targets, denom, amount, signatures } => {
            execute_withdraw_request(deps, env, info, targets, denom, amount, signatures)
        }
    }
}

fn execute_verify(
    deps: DepsMut,
    _env: Env,
    _info: MessageInfo,
    message: Binary,
    signatures: Vec<Binary>,
    target: String,
) -> Result<Response, ContractError> {
    let valid = verify_signatures(deps.as_ref(), &message, &signatures)?;

    if valid {
        // For demonstration purposes, we include an attribute indicating success.
        Ok(Response::new()
            .add_attribute("action", "verify")
            .add_attribute("target", target))
    } else {
        Err(ContractError::NotEnoughSignatures {})
    }
}

fn execute_update_keys(
    deps: DepsMut,
    _env: Env,
    _info: MessageInfo,
    new_public_keys: Vec<Binary>,
    signatures: Vec<Binary>,
) -> Result<Response, ContractError> {
    let message = to_binary(&new_public_keys)?;
    let valid = verify_signatures(deps.as_ref(), &message, &signatures)?;

    if valid {
        let public_keys = PublicKeys { keys: new_public_keys };
        public_keys_storage(deps.storage).save(&public_keys)?;
        Ok(Response::new()
            .add_attribute("action", "update_keys"))
    } else {
        Err(ContractError::NotEnoughSignatures {})
    }
}

fn execute_withdraw_request(
    deps: DepsMut,
    env: Env,
    _info: MessageInfo,
    targets: Vec<String>,
    denom: String,
    amount: u128,
    signatures: Vec<Binary>,
) -> Result<Response, ContractError> {
    let message = to_binary(&(targets.clone(), denom.clone(), amount))?;
    let valid = verify_signatures(deps.as_ref(), &message, &signatures)?;

    if valid {
        // Distribute the specified amount equally among the targets
        let mut msgs: Vec<CosmosMsg> = vec![];
        let amount_per_target = amount / (targets.len() as u128);
        let coin = cosmwasm_std::Coin { denom, amount: Uint128::from(amount_per_target) };
        for target in targets {
            let recipient: Addr = deps.api.addr_validate(&target)?;
            msgs.push(CosmosMsg::Bank(BankMsg::Send { to_address: recipient.into(), amount: vec![coin.clone()] }));
        }

        Ok(Response::new()
            .add_attribute("action", "withdraw_request")
            .add_messages(msgs))
    } else {
        Err(ContractError::NotEnoughSignatures {})
    }
}

fn verify_signatures(
    deps: Deps,
    message: &Binary,
    signatures: &Vec<Binary>,
) -> Result<bool, ContractError> {
    let public_keys = public_keys_storage_read(deps.storage).load()?;
    let total_keys = public_keys.keys.len() as u64;
    let mut valid_signatures = 0_u64;

    let required_threshold = (THRESHOLD_NUMERATOR * total_keys + THRESHOLD_DENOMINATOR - 1) / THRESHOLD_DENOMINATOR;

    let mut unique_pubkeys = public_keys.keys.clone();

    for signature_bin in signatures.iter() {
        let signature = Signature::from(signature_bin.to_vec());
        let message_hash = sha2::Sha256::digest(message).to_vec();

        for pubkey_bin in unique_pubkeys.iter() {
            let pubkey = Pubkey::from(pubkey_bin.to_vec());

            if verify_signature(&pubkey, &message_hash, &signature).is_ok() {
                valid_signatures += 1;
                // Remove the pubkey to prevent counting it again
                unique_pubkeys.retain(|pk| pk != pubkey_bin);
                break;
            }
        }
        if valid_signatures >= required_threshold {
            return Ok(true);
        }
    }
    Ok(false)
}

#[entry_point]
pub fn query(
    deps: Deps,
    _env: Env,
    msg: QueryMsg,
) -> StdResult<QueryResponse> {
    match msg {
        QueryMsg::GetPublicKeys {} => to_binary(&query_public_keys(deps)?),
    }
}

fn query_public_keys(deps: Deps) -> StdResult<PublicKeys> {
    let public_keys = public_keys_storage_read(deps.storage).load()?;
    Ok(public_keys)
}