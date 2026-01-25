from dotenv import dotenv_values


class Config:
    _loaded = {}

    @classmethod
    def load(cls, file: str = ".env"):
        cls._loaded = dotenv_values(file)

    @classmethod
    def port(cls) -> int:
        return int(cls._loaded.get("PORT", "9000"))

    @classmethod
    def atlas(cls) -> int:
        return cls._loaded.get("ATLAS", "")

    @classmethod
    def mdb(cls) -> int:
        return cls._loaded.get("DB", "")

    @classmethod
    def rpc_timeout(cls) -> float:
        return int(cls._loaded.get("RPC_TIMEOUT", "1500")) / 1000

    @classmethod
    def rest_timeout(cls) -> float:
        return int(cls._loaded.get("REST_TIMEOUT", "1500")) / 1000

    @classmethod
    def update_allowed(cls) -> bool:
        return int(cls._loaded.get("DISABLE_UPDATES", "1")) == 0

    @classmethod
    def router_key(cls) -> float:
        return cls._loaded.get("ROUTER_KEY", "")
