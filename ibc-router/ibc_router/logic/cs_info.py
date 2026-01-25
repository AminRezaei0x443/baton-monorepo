import requests
from ibc_router.app.config import Config
from ibc_router.db.mongo import Database


def try_client_state(chain: dict, client_id: str, api_idx: int = 0):
    api = chain["apis"]["rest"][api_idx]["address"]
    end = f"{api}/ibc/core/client/v1/client_states/{client_id}"
    try:
        r = requests.get(end, timeout=Config.rest_timeout()).json()
        return True, r
    except Exception as e:
        return False, e


def retry_cs_with_all(chain: dict, client_id: str, prefer: int = -1):
    ids = list(range(len(chain["apis"]["rest"])))
    if prefer != -1:
        ids.remove(prefer)
        ids.insert(0, prefer)

    errors = {}
    for api_idx in ids:
        ok, state = try_client_state(chain, client_id, api_idx)
        if ok:
            return api_idx, state
        else:
            errors[api_idx] = state
    return -1, errors


def fetch_client_states(chain_id: str, l_chain=False):
    chain = None

    if l_chain:
        chain = Database.get_l_chain_info(chain_id)
    else:
        chain = Database.get_chain_info(chain_id)

    if chain is None:
        return False, "Chain Not Found!"

    conns = Database.get_chain_connections(chain_id)

    if conns is None:
        return False, "No Connections for Chain Found!"

    csl = set()
    for cx in conns:
        csl.add(cx["client_id"])

    fails = {}
    pref_now = 0
    for c_n in csl:
        pref, state = retry_cs_with_all(chain, c_n, prefer=pref_now)
        if pref != -1:
            pref_now = pref
            Database.store_client_state(chain_id, c_n, state)
            print(f"Successfully retreieved client state {c_n} for chain {chain_id}")
        else:
            print(
                f"Failed retreieving client state {c_n} for chain {chain_id}, err: {state}"
            )
            fails[c_n] = state

    return fails
