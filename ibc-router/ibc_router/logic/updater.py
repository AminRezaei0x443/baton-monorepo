import asyncio
from ibc_router.logic.chain_info import load_all_chains
from ibc_router.logic.conn_info import fetch_connections
from ibc_router.logic.cs_info import fetch_client_states
from ibc_router.logic.vs_info import fetch_validator_state
from ibc_router.db.mongo import Database


async def update_l_chains():
    chains = list(Database.get_all_chains(l_chain=True))
    names = list(map(lambda t: t["c_name"], chains))
    print(f"Got {len(names)} chains to update: [{', '.join(names)}]")
    for chain in chains:
        print(chain)
        cid = chain["c_name"]
        ok, r = fetch_connections(cid, True)
        print(f"fetched connections for {cid}, state: {ok}, rsp: {r}")
        ok, r = fetch_client_states(cid, True)
        print(f"fetched client states for {cid}, state: {ok}, rsp: {r}")
        ok, r = fetch_validator_state(cid, True)
        print(f"fetched validator set for {cid}, state: {ok}, rsp: {r}")


async def update_all_chain_states():
    while True:
        await update_l_chains()
        await asyncio.sleep(60)
