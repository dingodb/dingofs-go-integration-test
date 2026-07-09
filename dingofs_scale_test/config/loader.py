from pathlib import Path

import yaml

from dingofs_scale_test.config.schema import (
    ClusterConfig,
    CollectionConfig,
    ConcurrencyConfig,
    EnvConfig,
    FailurePolicyConfig,
    NodeConfig,
    NodePaths,
    ProfileConfig,
    RetryConfig,
    SshConfig,
    TimeoutConfig,
    ToolConfig,
)
from dingofs_scale_test.config.validator import ConfigValidationError


def _load_yaml(path: Path) -> dict:
    if not path.exists():
        raise ConfigValidationError(f"config file does not exist: {path}")
    with path.open("r", encoding="utf-8") as file:
        data = yaml.safe_load(file) or {}
    if not isinstance(data, dict):
        raise ConfigValidationError(f"config file must contain a mapping: {path}")
    return data


def load_env(path: Path) -> EnvConfig:
    data = _load_yaml(path)
    try:
        if not data.get("clusters"):
            raise ConfigValidationError("env must define at least one cluster")
        clusters = [
            ClusterConfig(
                name=_non_empty_string(cluster["name"], "cluster.name"),
                mds_addr=cluster.get("mds_addr"),
                nodes=[
                    NodeConfig(
                        host=_non_empty_string(node["host"], "node.host"),
                        roles=_list_of_strings(node["roles"], "roles"),
                        labels=dict(node.get("labels", {})),
                        paths=_node_paths(node["paths"]),
                    )
                    for node in cluster.get("nodes", [])
                ],
            )
            for cluster in data.get("clusters", [])
        ]
        tools = {name: ToolConfig(**value) for name, value in data.get("tools", {}).items()}
        env = EnvConfig(name=data["name"], ssh=SshConfig(**data["ssh"]), clusters=clusters, tools=tools)
        for cluster in env.clusters:
            if not cluster.nodes:
                raise ConfigValidationError(f"cluster {cluster.name} must define at least one node")
        return env
    except (KeyError, TypeError) as exc:
        raise ConfigValidationError(f"invalid config {path}: {exc}") from exc


def load_profile(path: Path) -> ProfileConfig:
    data = _load_yaml(path)
    try:
        concurrency = data["concurrency"]
        profile = ProfileConfig(
            concurrency=ConcurrencyConfig(global_limit=concurrency["global"], per_host=concurrency.get("per_host", 1)),
            timeouts=TimeoutConfig(**data.get("timeouts", {})),
            retry=RetryConfig(**data.get("retry", {})),
            failure_policy=FailurePolicyConfig(**data.get("failure_policy", {})),
            collection=CollectionConfig(**data.get("collection", {})),
        )
        if profile.concurrency.global_limit < 1 or profile.concurrency.per_host < 1:
            raise ConfigValidationError("concurrency values must be positive")
        if profile.timeouts.case_sec < 1 or profile.timeouts.command_sec < 1 or profile.timeouts.collect_sec < 1:
            raise ConfigValidationError("timeout values must be positive")
        return profile
    except (KeyError, TypeError) as exc:
        raise ConfigValidationError(f"invalid config {path}: {exc}") from exc


def _list_of_strings(value, field_name: str) -> list[str]:
    if not isinstance(value, list) or not value or not all(isinstance(item, str) and item.strip() for item in value):
        raise ConfigValidationError(f"{field_name} must be a list of strings")
    return value


def _non_empty_string(value, field_name: str) -> str:
    if not isinstance(value, str) or not value.strip():
        raise ConfigValidationError(f"{field_name} must be a non-empty string")
    return value


def _node_paths(value) -> NodePaths:
    if not isinstance(value, dict):
        raise ConfigValidationError("node.paths must be a mapping")
    return NodePaths(
        mount=_non_empty_string(value.get("mount"), "node.paths.mount"),
        workdir=_non_empty_string(value.get("workdir"), "node.paths.workdir"),
        logs=_non_empty_string(value.get("logs"), "node.paths.logs"),
    )
