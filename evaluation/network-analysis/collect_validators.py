import json
import requests
import os
from os import path
from tqdm import tqdm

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

lf = open("process.log", "w")

def log(*args):
    r = json.dumps([*args]) + "\n"
    lf.write(r)
    lf.flush()

chains = {}
cdir = "./tmp/chain-registry"
for x in os.listdir(cdir):
    chain_d = path.join(cdir, x)
    if x not in IGNORE_FOLDERS and path.isdir(chain_d):
        m_d = path.join(chain_d, "chain.json")
        if not path.exists(m_d):
            continue
        with open(m_d) as f:
            chains[x] = json.load(f)

no_rpc = {}
for c, m in chains.items():
    if "apis" not in m or "rest" not in m["apis"] or len(m["apis"]["rest"]) == 0:
        print(c)
        no_rpc[c] = m
for c in no_rpc:
    chains.pop(c)


# def try_all_connections(chain, api_idx=0):
#     api = chain["apis"]["rest"][api_idx]["address"]
#     conns = []
#     last_key = ""
#     while True:
#         end = f"{api}/ibc/core/connection/v1/connections"
#         if last_key is None:
#             break
#         if last_key != "":
#             end += f"?pagination.key={last_key}"
#         try:
#             log("trying", end)
#             r = requests.get(end, timeout=1.5).json()
#             conns.extend(r["connections"])
#             last_key = r["pagination"]["next_key"]
#             log("got", end)
#         except Exception as e:
#             log(str(e))
#             return (False, [])
#     return (True, conns)

# od = "data/chain_conns"
# os.makedirs(od, exist_ok=True)

# def retry_with_all_api(c):
#     api_idx = 0
#     while True:
#         a = len(c["apis"]["rest"])
#         if api_idx == a:
#             log("failed all:", c["chain_name"])
#             break
#         (ok, conn) = try_all_connections(c, api_idx)
#         if ok:
#             fn = f"{od}/{c['chain_name']}.json"
#             with open(fn, "w") as f:
#                 json.dump(conn, f)
#             log(f"success: {api_idx}", c["chain_name"])
#             return
#         else:
#             log(f"failed: {api_idx}", c["chain_name"])
#             api_idx += 1

# for c in chains.values():
#     retry_with_all_api(c)

# def try_client_state(chain, client_id, api_idx=0):
#     api = chain["apis"]["rest"][api_idx]["address"]
#     end = f"{api}/ibc/core/client/v1/client_states/{client_id}"
#     try:
#         log("trying cs", end)
#         r = requests.get(end, timeout=1.5).json()
#         log("got cs", end)
#         return r
#     except Exception as e:
#         log(str(e))
#         return None    
    
# def retry_cs_with_all(c, client_id, prefer=-1):
#     ids = list(range(len(c["apis"]["rest"])))
#     if prefer != -1:
#         ids.remove(prefer)
#         ids.insert(0, prefer)

#     for api_idx in ids: 
#         r = try_client_state(c, client_id, api_idx)
#         if r is not None:
#             return r, api_idx
#         else:
#             log(f"failed cs: {api_idx}", c["chain_name"], client_id)
#             api_idx += 1
#     log("failed all cs:", c["chain_name"], client_id)
#     return None, -1

# csd = "data/chain_cs"
# os.makedirs(csd, exist_ok=True)

# def get_all_cs(c):
#     acs = {}
#     name = c["chain_name"]
    
#     fn = f"{od}/{name}.json"
#     if not path.exists(fn):
#         return acs
    
#     with open(fn) as f:
#         conns = json.load(f)
    
#     csl = set()
#     for cx in conns:
#         csl.add(cx["client_id"])
    
#     pref_now = 0
#     for c_n in csl:
#         r, pref = retry_cs_with_all(c, c_n, prefer=pref_now)
#         if pref != -1:
#             pref_now = pref
#         acs[c_n] = r

#     with open(f"{csd}/{name}.json", "w") as f:
#         json.dump(acs, f)

# at = ['cryptoorgchain',
#  'cudos',
#  'decentr',
#  'gitopia',
#  'highbury',
#  'migaloo',
#  'realio',
#  'terra',
#  'unification']

# for c in chains.values():
#     if c["chain_name"] in at:
#         continue
#     get_all_cs(c)
#     print("got", c["chain_name"])

def try_all_validators_rpc(chain, api_idx=0):
    api = chain["apis"]["rpc"][api_idx]["address"]
    vset = []
    page = 1
    total = 0
    while True:
        end = f"{api}/validators?page={page}"
        try:
            log("trying vs rpc", end)
            r = requests.get(end, timeout=1.5).json()
            if "result" not in r:
                log(r)
                return (False, [])
            rs = r["result"]
            total = int(rs["total"])
            vset.extend(rs["validators"])
            log(total, len(vset))
            if total == len(vset):
                break
            else:
                page += 1
            log("got vs", end)
        except Exception as e:
            log(str(e))
            return (False, [])
    return (True, vset)

def try_all_validators(chain, api_idx=0):
    api = chain["apis"]["rest"][api_idx]["address"]
    vset = []
    last_key = ""
    while True:
        end = f"{api}/validatorsets/latest"
        if last_key is None:
            break
        if last_key != "":
            end += f"?pagination.key={last_key}"
        try:
            log("trying vs", end)
            r = requests.get(end, timeout=1.5).json()
            if "validators" in r:
                vset.extend(r["validators"])
            elif "result" in r:
                if "validators" in r["result"]:
                    vset.extend(r["result"]["validators"])
            else:
                raise Exception("what is this?!")
            if "pagination" in r:
                last_key = r["pagination"]["next_key"]
            else:
                last_key = None
            log("got vs", end)
        except Exception as e:
            log(str(e))
            return (False, [])
    return (True, vset)

vsd = "data/chain_vss"
os.makedirs(vsd, exist_ok=True)

def retry_vs_with_all_rpc(c):
    api_idx = 0
    while True:
        a = len(c["apis"]["rpc"])
        if api_idx == a:
            log("failed all:", c["chain_name"])
            break
        (ok, vs) = try_all_validators_rpc(c, api_idx)
        if ok:
            fn = f"{vsd}/{c['chain_name']}.json"
            with open(fn, "w") as f:
                json.dump(vs, f)
            log(f"success: {api_idx}", c["chain_name"])
            return
        else:
            log(f"failed: {api_idx}", c["chain_name"])
            api_idx += 1

def retry_vs_with_all_api(c):
    api_idx = 0
    while True:
        a = len(c["apis"]["rest"])
        if api_idx == a:
            log("failed all:", c["chain_name"])
            break
        (ok, vs) = try_all_validators(c, api_idx)
        if ok:
            fn = f"{vsd}/{c['chain_name']}.json"
            with open(fn, "w") as f:
                json.dump(vs, f)
            log(f"success: {api_idx}", c["chain_name"])
            return
        else:
            log(f"failed: {api_idx}", c["chain_name"])
            api_idx += 1

# for c in chains.values():
#     retry_vs_with_all_api(c)
#     print("got", c["chain_name"])

for c in tqdm(chains.values()):
    retry_vs_with_all_rpc(c)
    print("got", c["chain_name"])