from dataclasses import dataclass, field


@dataclass
class SshConfig:
    user: str
    key_file: str | None = None
    timeout_sec: int = 20


@dataclass
class NodePaths:
    mount: str
    workdir: str
    logs: str


@dataclass
class NodeConfig:
    host: str
    roles: list[str]
    paths: NodePaths
    labels: dict[str, str] = field(default_factory=dict)


@dataclass
class ClusterConfig:
    name: str
    mds_addr: str | None = None
    nodes: list[NodeConfig] = field(default_factory=list)


@dataclass
class ToolConfig:
    type: str = "external"
    command: str | None = None
    url: str | None = None


@dataclass
class EnvConfig:
    name: str
    ssh: SshConfig
    clusters: list[ClusterConfig]
    tools: dict[str, ToolConfig] = field(default_factory=dict)


@dataclass
class ConcurrencyConfig:
    global_limit: int
    per_host: int = 1


@dataclass
class TimeoutConfig:
    case_sec: int = 1800
    command_sec: int = 300
    collect_sec: int = 180


@dataclass
class RetryConfig:
    max_attempts: int = 0
    retry_on: list[str] = field(default_factory=list)


@dataclass
class FailurePolicyConfig:
    fail_fast: bool = False
    skip_dependents: bool = True
    preserve_on_failure: bool = True


@dataclass
class CollectionConfig:
    logs: bool = True
    metrics: bool = False
    dmesg: bool = True
    service_health: bool = True


@dataclass
class ProfileConfig:
    concurrency: ConcurrencyConfig
    timeouts: TimeoutConfig = field(default_factory=TimeoutConfig)
    retry: RetryConfig = field(default_factory=RetryConfig)
    failure_policy: FailurePolicyConfig = field(default_factory=FailurePolicyConfig)
    collection: CollectionConfig = field(default_factory=CollectionConfig)
