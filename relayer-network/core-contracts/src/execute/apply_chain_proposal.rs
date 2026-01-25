use cosmwasm_std::DepsMut;

use crate::error::ContractError;
use crate::msg::{ChainChange, ChainProposalKind};
use crate::state::{CHAINS, Channel, Client, Connection};

pub fn apply_chain_proposal(
    deps: DepsMut,
    chain_proposal: ChainProposalKind,
) -> Result<(), ContractError> {
    match chain_proposal {
        ChainProposalKind::AddChain { chain, .. } => {
            let chain_id = chain.chain_id.clone();
            if CHAINS.has(deps.storage, chain_id.clone()) {
                return Err(ContractError::ChainAlreadyExists { chain_id });
            }
            CHAINS.save(deps.storage, chain_id.clone(), &chain)?;
        }
        ChainProposalKind::ModifyChain { chain_id, changes } => {
            let mut chain = CHAINS.load(deps.storage, chain_id.clone())
                .map_err(|_| ContractError::ChainNotFound { chain_id: chain_id.clone() })?;

            for change in changes {
                match change {
                    ChainChange::AddClient { client_id } => {
                        chain.clients.push(Client { client_id, chain_id: "".to_string() });
                    }
                    ChainChange::RemoveClient { client_id } => {
                        chain.clients.retain(|c| c.client_id != client_id);
                    }
                    ChainChange::AddConnection { connection_id, .. } => {
                        chain.connections.push(Connection { connection_id, client_id: "".to_string() });
                    }
                    ChainChange::RemoveConnection { connection_id } => {
                        chain.connections.retain(|c| c.connection_id != connection_id);
                    }
                    ChainChange::AddChannel { channel_id, .. } => {
                        chain.channels.push(Channel { channel_id, port_id: "".to_string(), connection_hops: vec![], ordering: "".to_string() });
                    }
                    ChainChange::RemoveChannel { channel_id } => {
                        chain.channels.retain(|c| c.channel_id != channel_id);
                    }
                    _ => {}
                }
            }

            CHAINS.save(deps.storage, chain_id, &chain)?;
        }
    }
    Ok(())
}
