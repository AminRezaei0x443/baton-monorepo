from pydantic import BaseModel

from ibc_router.logic.router_types import RouteRequirements


class SampleRequest(BaseModel):
    text: str


class AddLChainRequest(BaseModel):
    name: str
    chain_id: str
    denom: str
    default_price: float
    rpc_addr: str
    rest_addr: str


class RouteRequest(BaseModel, RouteRequirements):
    source_chain: str
    target_chain: str
    min_validators: int
    min_stake_usd: float
    max_gas_price: float
    max_hops: int
    hop_weight: float
    gas_weight: float
    security_weight: float
    stake_usd_weight: float

    def get_source_chain(self) -> str:
        return self.source_chain

    def get_target_chain(self) -> str:
        return self.target_chain

    def get_min_validators(self) -> int:
        return self.min_validators

    def get_min_stake_usd(self) -> float:
        return self.min_stake_usd

    def get_max_gas_price(self) -> float:
        return self.max_gas_price

    def get_max_hops(self) -> int:
        return self.max_hops

    def get_hop_weight(self) -> float:
        return self.hop_weight

    def get_gas_weight(self) -> float:
        return self.gas_weight

    def get_security_weight(self) -> float:
        return self.security_weight

    def get_stake_usd_weight(self) -> float:
        return self.stake_usd_weight


class MockedRouteRequest(RouteRequest):
    desired_path: str
