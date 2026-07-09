class ResourceSelectionError(ValueError):
    pass


class ResourceSelector:
    def __init__(self, nodes):
        self.nodes = list(nodes)

    def select(self, roles: list[str], count: int):
        matched = [node for node in self.nodes if all(role in node.roles for role in roles)]
        if len(matched) < count:
            raise ResourceSelectionError(f"requested {count} nodes with roles {roles}, found {len(matched)}")
        return matched[:count]
