use thiserror::Error;
use cosmwasm_std::StdError;

#[derive(Error, Debug)]
pub enum ContractError {
    #[error("{0}")]
    Std(#[from] StdError),

    #[error("Unauthorized")]
    Unauthorized {},

    #[error("Relayer not registered")]
    RelayerNotRegistered {},

    #[error("Proposal not found")]
    ProposalNotFound {},

    #[error("Already voted")]
    AlreadyVoted {},

    #[error("Proposal already executed")]
    ProposalAlreadyExecuted {},

    #[error("Invalid proposal data")]
    InvalidProposalData {},

    #[error("Cannot parse proposal data")]
    InvalidProposalType {},

    #[error("Chain already exists: {chain_id}")]
    ChainAlreadyExists { chain_id: String },

    #[error("Chain not found: {chain_id}")]
    ChainNotFound { chain_id: String },
}
