from fastapi.routing import APIRouter
from ibc_router.app.config import Config
from ibc_router.logic.chain_info import load_all_chains, store_chains
from ibc_router.srv.routers.models import (
    MockedRouteRequest,
    SampleRequest,
    AddLChainRequest,
)
from ibc_router.db.mongo import Database
from ibc_router.logic.signer import load_keypair, sign_b
import json
import hashlib

router = APIRouter()


@router.post("/ping")
async def sample(req: SampleRequest):
    return {"pong": req.text}


@router.post("/addLChain")
async def add_l_chain(req: AddLChainRequest):
    chain = {
        "c_name": req.name,
        "chain_name": req.name,
        "chain_id": req.chain_id,
        "apis": {
            "rpc": [
                {
                    "address": req.rpc_addr,
                }
            ],
            "rest": [
                {
                    "address": req.rest_addr,
                }
            ],
        },
        "rpc_count": 1,
        "rest_count": 1,
        "fixed_price": req.default_price,
    }
    Database.set_l_chain_info(req.name, chain)
    return {"ok": True}


@router.get("/reloadLChains")
async def reload_l_chains():
    chains = load_all_chains()
    store_chains(chains)
    return {"ok": True}


@router.get("/reloadMainChains")
async def reload_main_chains():
    chains = load_all_chains()
    store_chains(chains)
    return {"ok": True}


@router.post("/mockedRouter")
async def mocked_router(req: MockedRouteRequest):
    pt = req.desired_path.split(",")
    route_object = {
        "path": pt,
    }
    route_str = json.dumps(route_object, separators=(":", ","))
    bs = hashlib.sha256(route_str.encode("utf-8")).digest()
    sk, _ = load_keypair(Config.router_key())
    sig = sign_b(sk, bs)
    return {
        "route_info": route_object,
        "route_str": route_str,
        "signature": sig.hex(),
    }


@router.get("/")
async def root():
    return {"message": "Welcome To The IBC Router"}
