import json
from networkx import Graph
import numpy as np
import networkx as nx
import matplotlib.pyplot as plt
import scienceplots

plt.style.use("science")
import os


def maximum_possible_trade_with_slippage(token_a_amount, token_b_amount, min_slippage):
    initial_price = token_b_amount / token_a_amount
    new_price = initial_price - (initial_price * min_slippage)
    k = token_a_amount * token_b_amount
    max_t = (k / new_price) ** 0.5 - token_a_amount
    return max_t


def calculate_price_impact_and_receive_amount(
    token_a_amount, token_b_amount, trade_amount
):
    initial_price = token_b_amount / token_a_amount
    new_token_a_amount = token_a_amount + trade_amount
    new_token_b_amount = (token_a_amount * token_b_amount) / new_token_a_amount
    receive_amount = token_b_amount - new_token_b_amount
    new_price = new_token_b_amount / new_token_a_amount
    price_impact = ((new_price - initial_price) / initial_price) * 100
    return price_impact, receive_amount


def optimal_trade_across_chains(chains, min_slippage, trade_amount):
    sorted_chains = sorted(chains, key=lambda x: x["reserves"][0], reverse=True)
    trades = []
    for chain in sorted_chains:
        if trade_amount == 0:
            break
        A, B = chain["reserves"]
        max_t = maximum_possible_trade_with_slippage(A, B, min_slippage)
        if max_t > trade_amount:
            target_trade = trade_amount
        else:
            target_trade = max_t
        trade_amount -= target_trade
        print(
            f"Max Trade on {chain['name']} :: target {target_trade:.2f} :: trade_amount {trade_amount}\n"
        )
        impact, recv = calculate_price_impact_and_receive_amount(A, B, target_trade)
        trades.append((chain["name"], impact, recv, target_trade))
    return trades, trade_amount


def distribute(total_liquidity, n_chains):
    # Generate a Zipf distribution for the given number of chains
    ranks = np.arange(1, n_chains + 1)
    zipf_weights = 1 / ranks
    zipf_weights /= zipf_weights.sum()  # Normalize to sum to 1
    # Distribute total liquidity according to the normalized weights
    distribution = zipf_weights * total_liquidity
    return distribution


def trade(G, src_chain, n_hops, trade_amount, is_unified, slippage):
    chains = nx.single_source_shortest_path_length(G, src_chain, cutoff=n_hops)
    chains = list(chains.keys())
    min_slippage = slippage
    print("---- TRADE INFO ----")
    print(f"Trade Amount: {trade_amount} USDT")
    print(f"Minimum Slippage: {min_slippage * 100}%\n")
    chain_data = [
        {"name": chain, "reserves": (G.nodes[chain]["L"], G.nodes[chain]["L"])}
        for chain in chains
    ]
    x, left = optimal_trade_across_chains(chain_data, min_slippage, trade_amount)
    fulfilled = (left / trade_amount) < 0.001
    yi = round(sum([x[2] for x in x]), 2)
    if is_unified:
        yi2 = round(sum([x[-1] for x in x]), 2)
        unified_l = sum([x["L"] for x in G.nodes.values()])
        _, recv2 = calculate_price_impact_and_receive_amount(unified_l, unified_l, yi2)
        return recv2, True
    print(f"Cross Chain Swaps :: {yi:.2f} USDC")
    print("\n")
    return yi, fulfilled


# load market info
with open("data/market-info.json", "r") as f:
    market = json.load(f)
# process market caps
d = {m["chain"]: m["market"]["values"]["cap"] for m in market}
d = {k: v for k, v in d.items() if v != 0 and v is not None}
sd = dict(sorted(d.items(), key=lambda x: -x[1]))
with open("data/market.json", "w") as f:
    json.dump(sd, f)
capd = sd
capdp = {k: v / sum(capd.values()) for k, v in capd.items()}

# match chain ids to chain market names (coingecko)
with open("data/chains-info.json", "r") as f:
    chains_info = json.load(f)
mmm = {}
for cname in chains_info["names"]:
    found_name = ""
    for n in sd.keys():
        if n in cname:
            mmm[cname] = n
            break
# set gateway liquidity
capdp["gateway"] = 0.01
# set total liquidoty to $10B
total_liquidity = 1e10
num_chains = len(chains_info["names"])
# scale the existing on-chain liquidity of each chain to match total $10B
g = Graph()
for i in range(num_chains):
    n = chains_info["names"][i]
    prop = capdp.get(mmm.get(n, n), 0.00000000001)
    g.add_node(n, L=prop * total_liquidity)

for node, conns in chains_info["conns"].items():
    for conn in conns:
        g.add_edge(node, conn)


def x_trade(g, c, h, a, u):
    min_slippage = 0.01 * 0.01  # Minimum possible slippage
    max_slippage = 0.01 * 98  # Maximum possible slippage
    epsilon = 1e-4  # Acceptable error margin for slippage
    got = None
    fulfilled = False

    while max_slippage - min_slippage > epsilon:
        latest_slippage = (min_slippage + max_slippage) / 2
        got, fulfilled = trade(g, c, h, a, u, latest_slippage)

        if fulfilled:
            # Trade was fulfilled; try with a lower slippage
            max_slippage = latest_slippage
        else:
            # Trade was not fulfilled; increase the slippage
            min_slippage = latest_slippage

    # Perform the trade with the minimal slippage found
    final_slippage = max_slippage
    got, fulfilled = trade(g, c, h, a, u, final_slippage)

    return got, fulfilled, final_slippage


trades = range(int(1e5), int(1e8), int(1e5))
### Store into json
result = []
for trade_amount in trades:
    values = {}
    values["ideal"] = trade_amount
    userchain = "gateway"
    unified_l = sum([x["L"] for x in g.nodes.values()])
    yi2 = trade(g, userchain, 3, trade_amount, True, 0.01 * 5)
    _, rc2v = calculate_price_impact_and_receive_amount(
        unified_l, unified_l, trade_amount
    )
    values["unified"] = rc2v
    three_hop = x_trade(g, userchain, 3, trade_amount, False)
    two_hop = x_trade(g, userchain, 2, trade_amount, False)
    one_hop = x_trade(g, userchain, 1, trade_amount, False)
    z_hop = x_trade(g, userchain, 0, trade_amount, False)
    values["3-hop"] = three_hop[0]
    values["2-hop"] = two_hop[0]
    values["1-hop"] = one_hop[0]
    values["0-hop"] = z_hop[0]

    result.append({"amount": trade_amount, "values": values})

ex = list(result[0]["values"].keys())
x = [i["amount"] for i in result]
d = {k: [i["values"][k] for i in result] for k in ex}

markers = ["o", "s", "^", "d", "*", "v", "<", ">", "p", "h"]
for i, k in enumerate(d):
    plt.plot(
        x, d[k], label=k, marker=markers[i % len(markers)], markevery=110, markersize=4
    )
plt.legend()
plt.yticks(
    ticks=[0, 2.5e7, 5e7, 7.5e7, 1e8], labels=["0", "\$25M", "\$50M", "\$75M", "\$100M"]
)
plt.xticks(
    rotation=0,
    ticks=[0, 2.5e7, 5e7, 7.5e7, 1e8],
    labels=["0", "\$25M", "\$50M", "\$75M", "\$100M"],
)
plt.xlabel("Traded USDT")
plt.ylabel("USDC Received")
ff = plt.gcf()
ff.set_figheight(2.25)
ff.set_figwidth(5)
plt.savefig("../graphs/dex.pdf")
