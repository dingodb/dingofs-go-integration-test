from dataclasses import dataclass

from dingofs_scale_test.config.schema import EnvConfig, NodeConfig
from dingofs_scale_test.resources.selector import ResourceSelector


@dataclass(frozen=True)
class Inventory:
    nodes: list[NodeConfig]

    @classmethod
    def from_env(cls, env: EnvConfig) -> "Inventory":
        nodes: list[NodeConfig] = []
        for cluster in env.clusters:
            nodes.extend(cluster.nodes)
        return cls(nodes=nodes)

    def select(self, roles: list[str], count: int) -> list[NodeConfig]:
        return ResourceSelector(self.nodes).select(roles, count)
