from abc import ABC, abstractmethod


class RouteRequirements(ABC):
    @abstractmethod
    def get_source_chain(self) -> str:
        pass

    @abstractmethod
    def get_target_chain(self) -> str:
        pass

    @abstractmethod
    def get_min_validators(self) -> int:
        pass

    @abstractmethod
    def get_min_stake_usd(self) -> float:
        pass

    @abstractmethod
    def get_max_gas_price(self) -> float:
        pass

    @abstractmethod
    def get_max_hops(self) -> int:
        pass

    @abstractmethod
    def get_hop_weight(self) -> float:
        pass

    @abstractmethod
    def get_gas_weight(self) -> float:
        pass

    @abstractmethod
    def get_security_weight(self) -> float:
        pass

    @abstractmethod
    def get_stake_usd_weight(self) -> float:
        pass
