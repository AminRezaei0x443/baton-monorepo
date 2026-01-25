import json
import requests
import os
from os import path
from ibc_router.db.mongo import Database

IGNORE_FOLDERS: list[str] = [
    "_IBC",
    "_memo_keys",
    "_non-cosmos",
    "_scripts",
    "_template",
    ".github",
    "testnets",
    ".git",
    ".mypy_cache",
]


def load_all_chains():
    chains = {}
    cdir = "data/chain-registry"
    for x in os.listdir(cdir):
        chain_d = path.join(cdir, x)
        if x not in IGNORE_FOLDERS and path.isdir(chain_d):
            m_d = path.join(chain_d, "chain.json")
            if not path.exists(m_d):
                continue
            with open(m_d) as f:
                ci = json.load(f)
                chains[x] = ci
                apis = ci.get("apis", {})
                ci["rpc_count"] = len(apis.get("rpc", []))
                ci["rest_count"] = len(apis.get("rest", []))
    return chains


def store_chains(chains: dict):
    for c, v in chains.items():
        Database.set_chain_info(c, v)
