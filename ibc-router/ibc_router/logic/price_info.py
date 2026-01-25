from pycoingecko import CoinGeckoAPI


class PriceLogic:
    @classmethod
    def _init(cls):
        if cls.init:
            return
        cls.init = True
        cls.cg = CoinGeckoAPI()

    @classmethod
    def price_from_ids(cls, ids: str) -> float:
        cls._init()
        return cls.cg.get_price(ids=ids, vs_currencies='usd')
