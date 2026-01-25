import time
from pymongo import MongoClient, DESCENDING, ASCENDING
from pymongo.database import Database

from ibc_router.app.config import Config


class Database:
    cli: MongoClient
    db: Database

    @classmethod
    def connect(cls):
        cls.cli = MongoClient(Config.atlas())
        cls.db = cls.cli[Config.mdb()]

    @classmethod
    def _set_chain_info(cls, name: str, value: dict, coll: str):
        c = cls.db[coll]
        d = c.replace_one(
            {
                "c_name": name,
            },
            {
                "c_name": name,
                **value,
            },
            True,
        )  # upsert
        return d

    @classmethod
    def _get_chain_info(cls, name: str, coll: str):
        c = cls.db[coll]
        d = c.find_one(
            {
                "c_name": name,
            }
        )
        return d

    @classmethod
    def set_chain_info(cls, name: str, value: dict):
        return cls._set_chain_info(name, value, "chains")

    @classmethod
    def get_chain_info(cls, name: str, value: dict):
        return cls._get_chain_info(name, "chains")

    @classmethod
    def set_l_chain_info(cls, name: str, value: dict):
        return cls._set_chain_info(name, value, "l-chains")

    @classmethod
    def get_l_chain_info(cls, name: str):
        return cls._get_chain_info(name, "l-chains")

    @classmethod
    def store_chain_list(cls, chain_list: list[dict]):
        c = cls.db["chains"]
        r = c.insert_many(
            {
                **c,  # NOTE: this is for customization in future.
            }
            for c in chain_list
        )
        return len(r.inserted_ids)

    @classmethod
    def store_chain_connections(cls, chain_id: str, conns: list[dict]):
        c = cls.db["chain-conns"]
        r = c.replace_one(
            {
                "key": chain_id,
            },
            {
                "key": chain_id,
                "conns": conns,
            },
            True,
        )  # upsert
        return r

    @classmethod
    def get_chain_connections(cls, chain_id: str):
        c = cls.db["chain-conns"]
        r = c.find_one(
            {
                "key": chain_id,
            }
        )
        if r is None:
            return None
        return r.get("conns", None)

    @classmethod
    def store_client_state(cls, chain_id: str, client_id: str, data: dict):
        c = cls.db["chain-conn-states"]
        r = c.replace_one(
            {
                "chain": chain_id,
                "client": client_id,
            },
            {
                "chain": chain_id,
                "client": client_id,
                "data": data,
            },
            True,
        )  # upsert
        return r

    @classmethod
    def get_client_state(cls, chain_id: str, client_id: str):
        c = cls.db["chain-conns"]
        r = c.find_one(
            {
                "chain": chain_id,
                "client": client_id,
            }
        )
        return r

    @classmethod
    def store_chain_vs(cls, chain_id: str, validators: list[dict]):
        c = cls.db["chain-vs"]
        r = c.replace_one(
            {
                "key": chain_id,
            },
            {
                "key": chain_id,
                "vs": validators,
            },
            True,
        )  # upsert
        return r

    @classmethod
    def get_chain_vs(cls, chain_id: str):
        c = cls.db["chain-vs"]
        r = c.find_one(
            {
                "key": chain_id,
            }
        )
        return r

    @classmethod
    def get_all_chains(cls, l_chain: bool = False):
        coll = "l-chains" if l_chain else "chains"
        c = cls.db[coll]
        d = c.find({})
        return d
