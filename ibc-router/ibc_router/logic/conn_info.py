import requests
from ibc_router.app.config import Config
from ibc_router.app.log import log_info, log_error
from ibc_router.db.mongo import Database


def try_all_connections(chain: dict, api_idx: int = 0):
    api = chain["apis"]["rest"][api_idx]["address"]
    conns = []
    last_key = ""
    while True:
        end = f"{api}/ibc/core/connection/v1/connections"
        if last_key is None:
            break
        if last_key != "":
            end += f"?pagination.key={last_key}"
        try:
            r = requests.get(end, timeout=Config.rest_timeout()).json()
            conns.extend(r["connections"])
            last_key = r["pagination"]["next_key"]
        except Exception as e:
            return (False, e)
    return (True, conns)


def retry_conns_with_all_api(chain: dict):
    errors = {}
    for i in range(len(chain["apis"]["rest"])):
        (ok, conn) = try_all_connections(chain, i)
        if ok:
            return True, conn
        else:
            errors[i] = conn
    return False, errors


def fetch_connections(chain_id: str, l_chain=False):
    chain = None

    if l_chain:
        chain = Database.get_l_chain_info(chain_id)
    else:
        chain = Database.get_chain_info(chain_id)

    if chain is None:
        return False, "Chain Not Found!"

    ok, conn = retry_conns_with_all_api(chain)
    if not ok:
        return ok, conn

    d = Database.store_chain_connections(chain_id, conn)
    return True, d
