import requests
from ibc_router.app.config import Config
from ibc_router.db.mongo import Database


def try_all_validators_rpc(chain: dict, api_idx: int = 0):
    api = chain["apis"]["rpc"][api_idx]["address"]
    vset = []
    page = 1
    total = 0
    while True:
        end = f"{api}/validators?page={page}"
        try:
            r = requests.get(end, timeout=Config.rpc_timeout()).json()
            if "result" not in r:
                return (
                    False,
                    "Unexpected response, looking for key 'result' found: "
                    + ", ".join(r.keys()),
                )
            rs = r["result"]
            total = int(rs["total"])
            vset.extend(rs["validators"])
            if total == len(vset):
                break
            else:
                page += 1
        except Exception as e:
            return (False, e)
    return (True, vset)


def try_validator_state(chain: dict):
    errors = {}
    for i in range(len(chain["apis"]["rpc"])):
        (ok, vs) = try_all_validators_rpc(chain, i)
        if ok:
            return True, vs
        else:
            errors[i] = vs
    return False, errors


def fetch_validator_state(chain_id: str, l_chain=False):
    chain = None

    if l_chain:
        chain = Database.get_l_chain_info(chain_id)
    else:
        chain = Database.get_chain_info(chain_id)

    if chain is None:
        return False, "Chain Not Found!"

    ok, vs = try_validator_state(chain)
    if not ok:
        return ok, vs

    d = Database.store_chain_vs(chain_id, vs)
    return True, d
