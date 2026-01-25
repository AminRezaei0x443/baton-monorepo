#[cfg(test)]
mod tests {
    use cosmwasm_std::{Addr, Empty, Binary};
    use cw_multi_test::{App, AppBuilder, Contract, ContractWrapper, Executor, StakingInfo};

    use crate::contract::{execute, instantiate, query};
    use crate::msg::{
        InstantiateMsg, ExecuteMsg, QueryMsg,
        ProposalsResponse, ChainProposalKind,
    };
    use crate::state::{ProposalType, Chain, Client, Connection, Channel, CHAINS};

    fn contract() -> Box<dyn Contract<Empty>> {
        Box::new(ContractWrapper::new(execute, instantiate, query))
    }

    #[test]
    fn test_add_chain_proposal() {
        let mut app = App::default();

        // Store code
        let code_id = app.store_code(contract());

        // Instantiate
        let init_msg = InstantiateMsg {
            threshold_percent: Some(67),
        };
        let contract_addr = app
            .instantiate_contract(
                code_id,
                Addr::unchecked("deployer"),
                &init_msg,
                &[],
                "RelayerContract",
                None,
            )
            .unwrap();

        // Register relayers
        let reg_msg = ExecuteMsg::RegisterRelayer {
            networks: vec!["chainA".into()],
        };
        app.execute_contract(
            Addr::unchecked("relayer1"),
            contract_addr.clone(),
            &reg_msg,
            &[],
        ).unwrap();

        let reg_msg = ExecuteMsg::RegisterRelayer {
            networks: vec!["chainB".into()],
        };
        app.execute_contract(
            Addr::unchecked("relayer2"),
            contract_addr.clone(),
            &reg_msg,
            &[],
        ).unwrap();

        // Create AddChain proposal
        let new_chain = Chain {
            chain_id: "NewChain".into(),
            clients: vec![Client { client_id: "client1".into(), chain_id: "".to_string() }],
            connections: vec![Connection { connection_id: "conn1".into(), client_id: "client1".into() }],
            channels: vec![Channel {
                channel_id: "channel1".into(),
                port_id: "port1".into(),
                connection_hops: vec!["conn1".into()],
                ordering: "ORDER_UNORDERED".into(),
            }],
        };

        let chain_msg = ExecuteMsg::CreateChainProposal {
            proposal_kind: ChainProposalKind::AddChain { chain: new_chain.clone() },
        };
        app.execute_contract(
            Addr::unchecked("relayer1"),
            contract_addr.clone(),
            &chain_msg,
            &[],
        ).unwrap();

        // Relayer2 signs the proposal
        let proposals: ProposalsResponse = app.wrap()
            .query_wasm_smart(
                &contract_addr,
                &QueryMsg::QueryProposals {},
            )
            .unwrap();
        let prop = &proposals.proposals[0];

        let sign_msg = ExecuteMsg::SignProposal {
            proposal_id: prop.id,
            signature: Binary::from(b"signature".as_ref()),
        };
        app.execute_contract(
            Addr::unchecked("relayer2"),
            contract_addr.clone(),
            &sign_msg,
            &[],
        ).unwrap();

        // Verify that the chain is added
        let stored_chain: Chain = app.wrap()
            .query_wasm_smart(
                &contract_addr,
                &QueryMsg::QueryChain { chain_id: "NewChain".into() },
            )
            .unwrap();
        assert_eq!(stored_chain.chain_id, "NewChain");
    }

    // Additional test cases can be added here following the test plan
}
