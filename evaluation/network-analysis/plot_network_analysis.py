import json
import os
import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import datetime
import scienceplots

plt.style.use("science")
import os
import matplotlib
import numpy as np
from network import Network
from collections import defaultdict
from networkx import all_simple_paths
from itertools import combinations
import random

cmap = matplotlib.cm.get_cmap("YlGnBu")


def get_n_colors(N):
    gradient = np.linspace(0, 1, N)
    colors = [matplotlib.colors.to_hex(cmap(i)) for i in gradient]
    return colors


def get_colors(a):
    colors = [matplotlib.colors.to_hex(cmap(i)) for i in a]
    return colors


def get_color(a):
    return matplotlib.colors.to_hex(cmap(a))


# -------------- NETWORK GROWTH ----------------

d = datetime.datetime(2021, 10, 1, 0, 0, 0, 0)
D = int(d.timestamp())

with open("data/paper-eval/chain_count.json") as f:
    chain_count = json.load(f)
df = pd.DataFrame(chain_count, columns=["time", "chain_count"])
df = df[df.apply(lambda row: row["chain_count"] > 0, axis=1)]
df = df[df.apply(lambda row: row["time"] > D, axis=1)]
df["datetime"] = pd.to_datetime(df["time"], unit="s")

with open("data/paper-eval/ibc-connections.json") as f:
    conns = json.load(f)
for d in conns:
    if isinstance(d["conns"], list):
        d["conns"] = len(d["conns"])

df2 = pd.DataFrame(conns, columns=["time", "conns"])
df2 = df2[df2.apply(lambda row: row["time"] > D, axis=1)]
df2["datetime"] = pd.to_datetime(df2["time"], unit="s")

# Plots the network growth.
df.sort_values(by="time", ascending=False, inplace=True)
from matplotlib.ticker import MaxNLocator

plt.gca().xaxis.set_major_locator(MaxNLocator(nbins=5))  # ~5 ticks
plt.plot(df["datetime"], df["chain_count"], color=get_color(0.4))
plt.plot(df2["datetime"], df2["conns"], linestyle="--", color=get_color(0.8))
plt.gcf().set_size_inches(5, 1.5)
plt.legend(["Blockchains", "Connections"], ncol=1)
plt.savefig("../graphs/network_state.pdf")

# -------------- NETWORK CONNECTIVITY ----------------

CHAIN_VS_DIR = "data/paper-eval/chain-validators"
# for paper eval make sure to checkout "addf89a9"
CHAIN_REGISTRY = "tmp/chain-registry"

validator_sets = {}
for chain_n in os.listdir(CHAIN_VS_DIR):
    with open(f"{CHAIN_VS_DIR}/{chain_n}") as f:
        chain_v = json.load(f)
    chain = chain_n.replace(".json", "")
    validator_sets[chain] = chain_v


def calculate_nakamoto_coefficient(vs, threshold_percentage=33):
    voting_powers = [int(validator["voting_power"]) for validator in vs]
    total_voting_power = sum(voting_powers)
    sorted_voting_powers = sorted(voting_powers, reverse=True)

    cumulative_sum = 0
    nakamoto_coefficient = 0
    cumulative_voting_powers = []

    threshold_value = (threshold_percentage / 100) * total_voting_power

    for power in sorted_voting_powers:
        cumulative_sum += power
        nakamoto_coefficient += 1
        cumulative_voting_powers.append(cumulative_sum)
        if cumulative_sum > threshold_value:
            break

    return nakamoto_coefficient


nk = {k: calculate_nakamoto_coefficient(v) for k, v in validator_sets.items()}
nk_x = []
nk_y = []
nk_v = list(nk.values())
for i in range(max(nk.values())):
    nk_x.append(i + 1)
    n = sum([v > i for v in nk_v])
    nk_y.append(n)
connections = os.listdir(f"{CHAIN_REGISTRY}/_IBC")
connections = [c.replace(".json", "").split("-") for c in connections]

network = Network()
for connection in connections:
    network.add(connection[0], connection[1])

n2_net = network.clone()
n3_net = network.clone()
nk_6 = {k: v for k, v in nk.items() if v >= 6}
nk_6v = list(nk_6.keys())
# this loop randomly connects a chain that has a degree of 1
# to a chain that has nakamoto coefficient gte 6.
# ensures no chain has degree < 2.
while True:
    d = n2_net.graph.degree
    chain, degree = min(list(d), key=lambda x: x[1])
    if degree > 1:
        break
    i = random.randint(0, len(nk_6v) - 1)
    n2_net.add(chain, nk_6v[i])
# the same as above, but for chains with degree 2 or 1.
# ensures no chain has degree < 3.
while True:
    d = n3_net.graph.degree
    chain, degree = min(list(d), key=lambda x: x[1])
    if degree > 2:
        break
    i = random.randint(0, len(nk_6v) - 1)
    n3_net.add(chain, nk_6v[i])

# connections counts.
a = sum(connections, start=[])
cc = defaultdict(lambda: 0)
for chain in a:
    cc[chain] += 1
cc = sorted(cc.items(), key=lambda x: x[1], reverse=True)

# Taking out top chains
to_x = []
to_y2 = []
to_y3 = []

r_net = network.clone()
to_x.append(0)
to_y2.append(r_net.connectivity(2))
to_y3.append(r_net.connectivity(3))
for i in range(10):
    to_x.append(i + 1)
    r_net = network.clone()
    for k, _ in cc[: i + 1]:
        r_net.remove_node(k)
        r_net.graph.add_node(k)

    to_y2.append(r_net.connectivity(2))
    to_y3.append(r_net.connectivity(3))

to_y2_2 = []
to_y3_2 = []

r_net = n2_net.clone()
to_y2_2.append(r_net.connectivity(2))
to_y3_2.append(r_net.connectivity(3))
for i in range(10):
    r_net = n2_net.clone()
    for k, _ in cc[: i + 1]:
        r_net.remove_node(k)
        r_net.graph.add_node(k)

    to_y2_2.append(r_net.connectivity(2))
    to_y3_2.append(r_net.connectivity(3))

ng = network.graph
path_dict = {}
cx = 0
for u, v in combinations(set(map(lambda x: x[0], cc)), 2):
    ks1, ks2 = sorted([u, v])
    k = f"{ks1}-{ks2}"
    if k not in path_dict:
        cx += 1
        print(cx, ks1, ks2)
        path_dict[k] = list(all_simple_paths(ng, source=ks1, target=ks2, cutoff=3))

path_nk_2 = {}
for k, v in path_dict.items():
    pt_l = []
    for path in v:
        if len(path) == 2:
            # these guys are directly connected
            pt_l.append(100)
        # elif len(path) > 2:
        elif len(path) == 3:
            itmd = path[1:-1]
            pt_l.append(min([nk.get(i, 0) for i in itmd]))
    if len(pt_l) == 0:
        pt_l = [0]
    path_nk_2[k] = max(pt_l)

path_nk_3 = {}
for k, v in path_dict.items():
    pt_l = []
    for path in v:
        if len(path) == 2:
            # these guys are directly connected
            pt_l.append(100)
        elif len(path) > 2:
            # elif len(path) == 3:
            itmd = path[1:-1]
            pt_l.append(min([nk.get(i, 0) for i in itmd]))
    if len(pt_l) == 0:
        pt_l = [0]
    path_nk_3[k] = max(pt_l)

path_nk_1 = {}
for k, v in path_dict.items():
    pt_l = []
    for path in v:
        if len(path) == 2:
            # these guys are directly connected
            pt_l.append(100)
    if len(pt_l) == 0:
        pt_l = [0]
    path_nk_1[k] = max(pt_l)

path_nk_axelar = {}
for k, v in path_dict.items():
    pt_l = []
    for path in v:
        if len(path) == 2:
            # these guys are directly connected
            pt_l.append(100)
        # elif len(path) > 2:
        elif len(path) == 3:
            itmd = path[1:-1]
            if itmd[0] == "axelar":
                pt_l.append(min([nk.get(i, 0) for i in itmd]))
    if len(pt_l) == 0:
        pt_l = [0]
    path_nk_axelar[k] = max(pt_l)

nk_x = []
nk_cy_1 = []
nk_cy_2 = []
nk_cy_3 = []
nk_cy_ax = []
nk_v = list(nk.values())
for i in range(max(nk.values())):
    nk_x.append(i + 1)
    cvt_1 = sum(map(lambda x: x > i, path_nk_1.values())) / len(path_nk_1)
    nk_cy_1.append(cvt_1)
    cvt_2 = sum(map(lambda x: x > i, path_nk_2.values())) / len(path_nk_2)
    nk_cy_2.append(cvt_2)
    cvt_3 = sum(map(lambda x: x > i, path_nk_3.values())) / len(path_nk_3)
    nk_cy_3.append(cvt_3)
    cvt_ax = sum(map(lambda x: x > i, path_nk_axelar.values())) / len(path_nk_axelar)
    nk_cy_ax.append(cvt_ax)
nk_cy_1 = [100 * x for x in nk_cy_1]
nk_cy_2 = [100 * x for x in nk_cy_2]
nk_cy_3 = [100 * x for x in nk_cy_3]
nk_cy_ax = [100 * x for x in nk_cy_ax]

plt.close("all")
plt.xlabel("Nakamoto Coefficient")
plt.ylabel("\% Connectivity")
colors = get_n_colors(7)[2:-1]
plt.plot(nk_x, nk_cy_1, color=colors[0], marker="x")
plt.plot(nk_x, nk_cy_2, color=colors[1], marker=".")
plt.plot(nk_x, nk_cy_3, color=colors[3], marker="v")
plt.plot(nk_x, nk_cy_ax, color=colors[2], marker="*")
plt.legend(["Direct", "2-Hop", "3-Hop", "Axelar"])
ff = plt.gcf()
ff.set_figheight(2)
ff.set_figwidth(5)
plt.savefig("../graphs/nakamoto_connectivity.pdf")

ax_idx = [x[0] for x in cc].index("axelar")
to_axelar_kk = ([nk_cy_ax[0]] * ax_idx) + ([nk_cy_ax[-1]] * (len(to_y2) - ax_idx))

plt.close("all")
plt.xlabel("Takeout Top-X Chains")
plt.ylabel("\% Connectivity")
colors = get_n_colors(8)[2:-1]
plt.plot(
    to_x, to_y3, label="3-Hop [Current]", linestyle="-", marker="v", color=colors[0]
)
plt.plot(
    to_x, to_y2, label="2-Hop [Current]", linestyle="-", marker=".", color=colors[1]
)
plt.plot(
    to_x, to_y3_2, label="3-Hop [Upgraded]", linestyle="--", marker="v", color=colors[2]
)
plt.plot(
    to_x, to_y2_2, label="2-Hop [Upgraded]", linestyle="--", marker=".", color=colors[3]
)
plt.plot(
    to_x,
    to_axelar_kk,
    label="Hub-and-Spoke [Axelar]",
    linestyle="-",
    marker="x",
    color=colors[4],
)
plt.legend()
plt.xticks(range(11))
plt.ylim(0, 110)
ff = plt.gcf()
ff.set_figheight(2.5)
ff.set_figwidth(5)
plt.savefig("../graphs/takeout.pdf")
