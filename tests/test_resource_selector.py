from pathlib import Path

import pytest

from dingofs_scale_test.config.loader import load_env
from dingofs_scale_test.resources.inventory import Inventory
from dingofs_scale_test.resources.selector import ResourceSelectionError


def test_select_client_nodes_by_role():
    inventory = Inventory.from_env(load_env(Path("envs/example.yaml")))
    nodes = inventory.select(roles=["client"], count=1)
    assert len(nodes) == 1
    assert nodes[0].host == "127.0.0.1"


def test_select_too_many_nodes_has_clear_error():
    inventory = Inventory.from_env(load_env(Path("envs/example.yaml")))
    with pytest.raises(ResourceSelectionError, match="requested 4"):
        inventory.select(roles=["client"], count=4)
