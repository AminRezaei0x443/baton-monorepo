import json
import os

from repo_walk import RepoWalker

REPO_PATH = "./tmp/chain-registry"


def gather_info(commit):
    chain_count = 0
    for d in os.listdir(REPO_PATH):
        if os.path.isdir(os.path.join(REPO_PATH, d)):
            if (
                os.path.exists(os.path.join(REPO_PATH, d, "chain.json"))
                and d != "_template"
            ):
                chain_count += 1
    ibc = os.path.join(REPO_PATH, "_IBC")
    if not os.path.exists(ibc) or not os.path.isdir(ibc):
        conns = 0
    else:
        conns = os.listdir(ibc)
        conns = [x.replace(".json", "") for x in conns]
    return {"chain_count": chain_count, "ibc_conns": conns}


rw = RepoWalker(REPO_PATH)
rmap, cmap = rw.walk(gather_info)

chain_data = []
conn_data = []
for hx, commit in cmap.items():
    t = commit.committed_datetime.timestamp()
    chain_data.append({"time": t, "chain_count": rmap[hx]["chain_count"]})
    conn_data.append({"time": t, "conns": rmap[hx]["ibc_conns"]})

with open("data/chain_count.json", "w") as f:
    json.dump(chain_data, f)
with open("data/ibc-connections.json", "w") as f:
    json.dump(conn_data, f)
