from ibc_router.logic.router_types import RouteRequirements
from ibc_router.db.mongo import Database
from random import random
import networkx as nx


def generate_route(reqs: RouteRequirements, l_chain: bool = False):
    # Construct the graph first
    chains = Database.get_all_chains(l_chain=l_chain)
    chains = list(chains)  # unwrap cursor
    chain_metas = {}
    for chain in chains:
        name = chain["c_name"]
        meta = {}
        # Fetch price for gas fees
        if l_chain:
            meta["price"] = chain["default_price"]
        else:
            # TODO: Load Asset list => Determine Coingecko ID
            meta["price"] = random() * 20
        # Fetch Validator Count
        vs = Database.get_chain_vs(name)
        if vs is not None:
            validators = vs.get("vs", [])
        else:
            validators = []
        v_c = len(validators)
        v_total_stake = 0
        for v in validators:
            v_total_stake += int(v["voting_power"])
        meta["validator_count"] = v_c
        meta["network_total_stake"] = v_total_stake
        chain_metas[name] = meta

    target_chains = {}
    for chain_name, meta in chain_metas.items():
        vc = meta["validator_count"]
        total_stake = meta["network_total_stake"]
        price = meta["price"]
        total_stake_usd = total_stake * price
        if reqs.get_min_stake_usd() > total_stake_usd:
            continue
        if reqs.get_min_validators() > vc:
            continue

        gas_price = meta.get("avg_gas", 0) * price
        if reqs.get_max_gas_price() < gas_price:
            continue

        target_chains[chain_name] = meta

    g_conns = {}
    for chain, meta in target_chains.items():
        connections = Database.get_chain_connections(chain)
        for conn in connections:
            if conn["state"] == "STATE_OPEN":
                cli = conn["client_id"]
                state = Database.get_client_state(chain, cli)
                if state is not None:
                    css = state["client_state"]
                    id_ = css.get("chain_id", "")
                    if id_ != "":
                        dst = id_.split("-")[0]
                        g_conns[f"{name}-{dst}"] = (name, dst)

    id_2_chain = {}
    chain_2_id = {}
    for i, k in enumerate(target_chains):
        id_2_chain[i] = k
        chain_2_id[k] = i

    G = nx.Graph()
    for i, k in id_2_chain.items():
        G.add_node(i, label=k)

    for (s, d) in g_conns.values():
        if s not in chain_2_id or d not in chain_2_id:
            continue
        G.add_edge(chain_2_id[s], chain_2_id[d])

    try:
        i1 = chain_2_id[reqs.get_source_chain()]
        i2 = chain_2_id[reqs.get_target_chain()]
        path = nx.bellman_ford_path(G, i1, i2) # TODO: add weights here.
        return True, path
    except nx.NetworkXNoPath:
        return False, "Unreachable"
