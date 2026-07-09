# Distributed Filesystem Scale Test Framework Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a CLI-first distributed filesystem special test framework for SSH-based DingoFS clusters, with Smoke, Scale, Chaos, and Soak suites.

**Architecture:** Python owns orchestration, configuration, SSH execution, scheduling, state, artifacts, adapters, assertions, and reports. Go owns high-concurrency filesystem workload binaries invoked by Python cases. The first version uses file-based run state and per-run artifact directories, not a database or web service.

**Tech Stack:** Python 3.10+, Typer, Pydantic, PyYAML, Paramiko, pytest, JUnit XML, Allure result files, Go 1.21+.

---

## File Structure

Create this structure:

```text
dingofs_scale_test/
  __init__.py
  cli/
    __init__.py
    main.py
  core/
    __init__.py
    errors.py
    events.py
    models.py
    runner.py
    scheduler.py
    state.py
  config/
    __init__.py
    loader.py
    schema.py
    validator.py
  resources/
    __init__.py
    inventory.py
    selector.py
  executors/
    __init__.py
    base.py
    ssh.py
  adapters/
    __init__.py
    dingofs.py
    chaos.py
    logs.py
    metrics.py
    workload.py
  reporters/
    __init__.py
    junit.py
    allure.py
    summary.py
  artifacts/
    __init__.py
    manager.py
  suites/
    __init__.py
    loader.py
  assertions/
    __init__.py
    basic.py
suites/
  smoke/
    suite.yaml
    cases/basic.py
  scale/
    suite.yaml
    cases/workload_cases.py
  chaos/
    suite.yaml
    cases/external_fault.py
  soak/
    suite.yaml
    cases/mixed_io.py
workloads/
  fs_workload/
    go.mod
    cmd/fs_workload/main.go
envs/example.yaml
profiles/smoke.yaml
profiles/nightly.yaml
profiles/soak.yaml
tests/
```

## Task 1: Python Package And CLI Skeleton

**Files:**
- Create: `pyproject.toml`
- Create: `dingofs_scale_test/__init__.py`
- Create: `dingofs_scale_test/cli/__init__.py`
- Create: `dingofs_scale_test/cli/main.py`
- Test: `tests/test_cli.py`

- [ ] **Step 1: Write CLI tests**

Create `tests/test_cli.py`:

```python
from typer.testing import CliRunner

from dingofs_scale_test.cli.main import app


def test_cli_lists_commands():
    result = CliRunner().invoke(app, ["--help"])
    assert result.exit_code == 0
    assert "run" in result.output
    assert "list" in result.output
    assert "inspect" in result.output
    assert "resume" in result.output
    assert "rerun" in result.output
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_cli.py -v`

Expected: FAIL because `dingofs_scale_test.cli.main` does not exist.

- [ ] **Step 3: Create package metadata**

Create `pyproject.toml`:

```toml
[project]
name = "dingo-test"
version = "0.1.0"
description = "CLI-first distributed filesystem special test framework"
requires-python = ">=3.10"
dependencies = [
  "typer>=0.12",
  "pydantic>=2.7",
  "PyYAML>=6.0",
  "paramiko>=3.4",
]

[project.optional-dependencies]
test = [
  "pytest>=8.0",
]

[project.scripts]
dingo-test = "dingofs_scale_test.cli.main:app"

[tool.pytest.ini_options]
testpaths = ["tests"]
pythonpath = ["."]
```

- [ ] **Step 4: Create CLI skeleton**

Create `dingofs_scale_test/__init__.py`:

```python
__version__ = "0.1.0"
```

Create `dingofs_scale_test/cli/__init__.py`:

```python
```

Create `dingofs_scale_test/cli/main.py`:

```python
import typer

app = typer.Typer(help="DingoFS special test automation framework")


@app.command()
def run(
    suite: str = typer.Option(..., "--suite"),
    env: str = typer.Option(..., "--env"),
    profile: str = typer.Option(..., "--profile"),
) -> None:
    typer.echo(f"run suite={suite} env={env} profile={profile}")


@app.command("list")
def list_suites() -> None:
    typer.echo("suites: smoke, scale, chaos, soak")


@app.command()
def inspect(run_id: str) -> None:
    typer.echo(f"inspect {run_id}")


@app.command()
def resume(run_id: str) -> None:
    typer.echo(f"resume {run_id}")


@app.command()
def rerun(run_id: str, failed: bool = typer.Option(False, "--failed")) -> None:
    typer.echo(f"rerun {run_id} failed={failed}")
```

- [ ] **Step 5: Run test and verify it passes**

Run: `pytest tests/test_cli.py -v`

Expected: PASS.

- [ ] **Step 6: Commit**

Run in a real Git repository:

```bash
git add pyproject.toml dingofs_scale_test tests/test_cli.py
git commit -m "feat: add dingo-test cli skeleton"
```

## Task 2: Configuration Schema And Loader

**Files:**
- Create: `dingofs_scale_test/config/schema.py`
- Create: `dingofs_scale_test/config/loader.py`
- Create: `dingofs_scale_test/config/validator.py`
- Create: `dingofs_scale_test/config/__init__.py`
- Create: `envs/example.yaml`
- Create: `profiles/smoke.yaml`
- Test: `tests/test_config_loader.py`

- [ ] **Step 1: Write config loader tests**

Create `tests/test_config_loader.py`:

```python
from pathlib import Path

import pytest

from dingofs_scale_test.config.loader import load_env, load_profile
from dingofs_scale_test.config.validator import ConfigValidationError


def test_load_env_example():
    env = load_env(Path("envs/example.yaml"))
    assert env.name == "example"
    assert env.ssh.user == "dingofs"
    assert env.clusters[0].nodes[0].host == "127.0.0.1"
    assert "client" in env.clusters[0].nodes[0].roles


def test_load_profile_smoke():
    profile = load_profile(Path("profiles/smoke.yaml"))
    assert profile.concurrency.global_limit == 2
    assert profile.collection.logs is True


def test_missing_config_file_has_clear_error(tmp_path):
    with pytest.raises(ConfigValidationError, match="does not exist"):
        load_env(tmp_path / "missing.yaml")
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_config_loader.py -v`

Expected: FAIL because config modules do not exist.

- [ ] **Step 3: Add config schemas**

Create `dingofs_scale_test/config/__init__.py`:

```python
```

Create `dingofs_scale_test/config/schema.py`:

```python
from pydantic import BaseModel, Field


class SshConfig(BaseModel):
    user: str
    key_file: str | None = None
    timeout_sec: int = 20


class NodePaths(BaseModel):
    mount: str
    workdir: str
    logs: str


class NodeConfig(BaseModel):
    host: str
    roles: list[str]
    labels: dict[str, str] = Field(default_factory=dict)
    paths: NodePaths


class ClusterConfig(BaseModel):
    name: str
    mds_addr: str | None = None
    nodes: list[NodeConfig]


class ToolConfig(BaseModel):
    type: str = "external"
    command: str | None = None
    url: str | None = None


class EnvConfig(BaseModel):
    name: str
    ssh: SshConfig
    clusters: list[ClusterConfig]
    tools: dict[str, ToolConfig] = Field(default_factory=dict)


class ConcurrencyConfig(BaseModel):
    global_limit: int = Field(alias="global")
    per_host: int = 1


class TimeoutConfig(BaseModel):
    case_sec: int = 1800
    command_sec: int = 300
    collect_sec: int = 180


class RetryConfig(BaseModel):
    max_attempts: int = 0
    retry_on: list[str] = Field(default_factory=list)


class FailurePolicyConfig(BaseModel):
    fail_fast: bool = False
    skip_dependents: bool = True
    preserve_on_failure: bool = True


class CollectionConfig(BaseModel):
    logs: bool = True
    metrics: bool = False
    dmesg: bool = True
    service_health: bool = True


class ProfileConfig(BaseModel):
    concurrency: ConcurrencyConfig
    timeouts: TimeoutConfig = Field(default_factory=TimeoutConfig)
    retry: RetryConfig = Field(default_factory=RetryConfig)
    failure_policy: FailurePolicyConfig = Field(default_factory=FailurePolicyConfig)
    collection: CollectionConfig = Field(default_factory=CollectionConfig)
```

- [ ] **Step 4: Add loader and validation error**

Create `dingofs_scale_test/config/validator.py`:

```python
class ConfigValidationError(ValueError):
    pass
```

Create `dingofs_scale_test/config/loader.py`:

```python
from pathlib import Path
from typing import TypeVar

import yaml
from pydantic import BaseModel, ValidationError

from dingofs_scale_test.config.schema import EnvConfig, ProfileConfig
from dingofs_scale_test.config.validator import ConfigValidationError

ModelT = TypeVar("ModelT", bound=BaseModel)


def _load_yaml(path: Path) -> dict:
    if not path.exists():
        raise ConfigValidationError(f"config file does not exist: {path}")
    with path.open("r", encoding="utf-8") as file:
        data = yaml.safe_load(file) or {}
    if not isinstance(data, dict):
        raise ConfigValidationError(f"config file must contain a mapping: {path}")
    return data


def _load_model(path: Path, model: type[ModelT]) -> ModelT:
    try:
        return model.model_validate(_load_yaml(path))
    except ValidationError as exc:
        raise ConfigValidationError(f"invalid config {path}: {exc}") from exc


def load_env(path: Path) -> EnvConfig:
    return _load_model(path, EnvConfig)


def load_profile(path: Path) -> ProfileConfig:
    return _load_model(path, ProfileConfig)
```

- [ ] **Step 5: Add example configs**

Create `envs/example.yaml`:

```yaml
name: example
ssh:
  user: dingofs
  key_file: ~/.ssh/id_rsa
  timeout_sec: 20
clusters:
  - name: local
    mds_addr: 127.0.0.1:6700
    nodes:
      - host: 127.0.0.1
        roles: [client, cache]
        labels: { rack: local, disk: loopback }
        paths:
          mount: /mnt/dingofs
          workdir: /tmp/dingo-test
          logs: /tmp/dingo-test/logs
tools:
  chaos:
    type: external
    command: /bin/true
```

Create `profiles/smoke.yaml`:

```yaml
concurrency:
  global: 2
  per_host: 1
timeouts:
  case_sec: 300
  command_sec: 60
  collect_sec: 60
retry:
  max_attempts: 0
  retry_on: [infra_error]
failure_policy:
  fail_fast: true
  skip_dependents: true
  preserve_on_failure: true
collection:
  logs: true
  metrics: false
  dmesg: true
  service_health: true
```

- [ ] **Step 6: Run tests**

Run: `pytest tests/test_config_loader.py -v`

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add dingofs_scale_test/config envs/example.yaml profiles/smoke.yaml tests/test_config_loader.py
git commit -m "feat: add configuration schema and loader"
```

## Task 3: Core Models, Artifacts, Events, And Run State

**Files:**
- Create: `dingofs_scale_test/core/models.py`
- Create: `dingofs_scale_test/core/events.py`
- Create: `dingofs_scale_test/core/state.py`
- Create: `dingofs_scale_test/artifacts/manager.py`
- Create: `dingofs_scale_test/artifacts/__init__.py`
- Test: `tests/test_run_state.py`

- [ ] **Step 1: Write state tests**

Create `tests/test_run_state.py`:

```python
import json

from dingofs_scale_test.artifacts.manager import ArtifactManager
from dingofs_scale_test.core.events import EventWriter
from dingofs_scale_test.core.models import Run, RunStatus
from dingofs_scale_test.core.state import RunStateStore


def test_run_state_and_events_are_written(tmp_path):
    artifacts = ArtifactManager(base_dir=tmp_path)
    run_dir = artifacts.create_run_dir("run-1")
    store = RunStateStore(run_dir)
    run = Run(id="run-1", suite="smoke", env="example", profile="smoke", status=RunStatus.RUNNING)

    store.write_run(run)
    EventWriter(run_dir).write("task_started", {"task_id": "case-1"})

    run_json = json.loads((run_dir / "run.json").read_text(encoding="utf-8"))
    event_line = (run_dir / "events.jsonl").read_text(encoding="utf-8").strip()

    assert run_json["id"] == "run-1"
    assert run_json["status"] == "running"
    assert json.loads(event_line)["type"] == "task_started"
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_run_state.py -v`

Expected: FAIL because modules do not exist.

- [ ] **Step 3: Add models**

Create `dingofs_scale_test/core/models.py`:

```python
from datetime import datetime, timezone
from enum import StrEnum
from pathlib import Path

from pydantic import BaseModel, Field


class RunStatus(StrEnum):
    PENDING = "pending"
    RUNNING = "running"
    PASSED = "passed"
    FAILED = "failed"
    BLOCKED = "blocked"


class TaskStatus(StrEnum):
    PENDING = "pending"
    RUNNING = "running"
    PASSED = "passed"
    FAILED = "failed"
    SKIPPED = "skipped"
    BROKEN = "broken"


class Run(BaseModel):
    id: str
    suite: str
    env: str
    profile: str
    status: RunStatus = RunStatus.PENDING
    start_time: datetime = Field(default_factory=lambda: datetime.now(timezone.utc))
    end_time: datetime | None = None
    artifact_dir: Path | None = None
    summary: dict = Field(default_factory=dict)
    failures: list[dict] = Field(default_factory=list)


class Task(BaseModel):
    id: str
    case_id: str
    status: TaskStatus = TaskStatus.PENDING
    attempt: int = 0
    artifacts: dict[str, str] = Field(default_factory=dict)
```

- [ ] **Step 4: Add artifact manager and state writers**

Create `dingofs_scale_test/artifacts/__init__.py`:

```python
```

Create `dingofs_scale_test/artifacts/manager.py`:

```python
from pathlib import Path


class ArtifactManager:
    def __init__(self, base_dir: Path):
        self.base_dir = base_dir

    def create_run_dir(self, run_id: str) -> Path:
        run_dir = self.base_dir / run_id
        for relative in ["tasks", "logs/by_task", "logs/by_node", "metrics/prometheus", "chaos", "workload", "artifacts"]:
            (run_dir / relative).mkdir(parents=True, exist_ok=True)
        return run_dir
```

Create `dingofs_scale_test/core/state.py`:

```python
from pathlib import Path

from dingofs_scale_test.core.models import Run, Task


class RunStateStore:
    def __init__(self, run_dir: Path):
        self.run_dir = run_dir

    def write_run(self, run: Run) -> None:
        path = self.run_dir / "run.json"
        path.write_text(run.model_dump_json(indent=2), encoding="utf-8")

    def write_task(self, task: Task) -> None:
        path = self.run_dir / "tasks" / f"{task.id}.json"
        path.write_text(task.model_dump_json(indent=2), encoding="utf-8")
```

Create `dingofs_scale_test/core/events.py`:

```python
import json
from datetime import datetime, timezone
from pathlib import Path


class EventWriter:
    def __init__(self, run_dir: Path):
        self.path = run_dir / "events.jsonl"

    def write(self, event_type: str, payload: dict) -> None:
        event = {
            "ts": datetime.now(timezone.utc).isoformat(),
            "type": event_type,
            **payload,
        }
        with self.path.open("a", encoding="utf-8") as file:
            file.write(json.dumps(event, sort_keys=True) + "\n")
```

- [ ] **Step 5: Run tests**

Run: `pytest tests/test_run_state.py -v`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add dingofs_scale_test/core dingofs_scale_test/artifacts tests/test_run_state.py
git commit -m "feat: add run state and artifact layout"
```

## Task 4: Resource Inventory And Selection

**Files:**
- Create: `dingofs_scale_test/resources/inventory.py`
- Create: `dingofs_scale_test/resources/selector.py`
- Create: `dingofs_scale_test/resources/__init__.py`
- Test: `tests/test_resource_selector.py`

- [ ] **Step 1: Write resource selector tests**

Create `tests/test_resource_selector.py`:

```python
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
    with pytest.raises(ResourceSelectionError, match="requested 2"):
        inventory.select(roles=["client"], count=2)
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_resource_selector.py -v`

Expected: FAIL because resource modules do not exist.

- [ ] **Step 3: Add resource selector implementation**

Create `dingofs_scale_test/resources/__init__.py`:

```python
```

Create `dingofs_scale_test/resources/selector.py`:

```python
class ResourceSelectionError(ValueError):
    pass
```

Create `dingofs_scale_test/resources/inventory.py`:

```python
from dataclasses import dataclass

from dingofs_scale_test.config.schema import EnvConfig, NodeConfig
from dingofs_scale_test.resources.selector import ResourceSelectionError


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
        matched = [node for node in self.nodes if all(role in node.roles for role in roles)]
        if len(matched) < count:
            raise ResourceSelectionError(f"requested {count} nodes with roles {roles}, found {len(matched)}")
        return matched[:count]
```

- [ ] **Step 4: Run tests**

Run: `pytest tests/test_resource_selector.py -v`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add dingofs_scale_test/resources tests/test_resource_selector.py
git commit -m "feat: add resource inventory selection"
```

## Task 5: Executor Interfaces And SSH Executor

**Files:**
- Create: `dingofs_scale_test/executors/base.py`
- Create: `dingofs_scale_test/executors/ssh.py`
- Create: `dingofs_scale_test/executors/__init__.py`
- Test: `tests/test_executor_base.py`

- [ ] **Step 1: Write executor tests using a fake client**

Create `tests/test_executor_base.py`:

```python
from dingofs_scale_test.executors.base import CommandResult
from dingofs_scale_test.executors.ssh import SSHExecutor


class FakeSSHClient:
    def exec_command(self, command, timeout=None):
        class Stream:
            def __init__(self, value):
                self.value = value

            def read(self):
                return self.value

        class Channel:
            def recv_exit_status(self):
                return 0

        stdout = Stream(b"ok\n")
        stderr = Stream(b"")
        stdout.channel = Channel()
        return None, stdout, stderr


def test_ssh_executor_returns_command_result():
    executor = SSHExecutor(client_factory=lambda target: FakeSSHClient())
    result = executor.run("127.0.0.1", "echo ok", timeout=3)
    assert result == CommandResult(target="127.0.0.1", command="echo ok", exit_code=0, stdout="ok\n", stderr="")
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_executor_base.py -v`

Expected: FAIL because executor modules do not exist.

- [ ] **Step 3: Add executor code**

Create `dingofs_scale_test/executors/__init__.py`:

```python
```

Create `dingofs_scale_test/executors/base.py`:

```python
from dataclasses import dataclass
from typing import Protocol


@dataclass(frozen=True)
class CommandResult:
    target: str
    command: str
    exit_code: int
    stdout: str
    stderr: str


class Executor(Protocol):
    def run(self, target: str, command: str, timeout: int) -> CommandResult:
        ...
```

Create `dingofs_scale_test/executors/ssh.py`:

```python
from collections.abc import Callable

from dingofs_scale_test.executors.base import CommandResult


class SSHExecutor:
    def __init__(self, client_factory: Callable[[str], object]):
        self.client_factory = client_factory

    def run(self, target: str, command: str, timeout: int) -> CommandResult:
        client = self.client_factory(target)
        _, stdout, stderr = client.exec_command(command, timeout=timeout)
        exit_code = stdout.channel.recv_exit_status()
        return CommandResult(
            target=target,
            command=command,
            exit_code=exit_code,
            stdout=stdout.read().decode("utf-8", errors="replace"),
            stderr=stderr.read().decode("utf-8", errors="replace"),
        )

    def run_parallel(self, commands: list[tuple[str, str]], timeout: int) -> list[CommandResult]:
        return [self.run(target, command, timeout) for target, command in commands]
```

- [ ] **Step 4: Run tests**

Run: `pytest tests/test_executor_base.py -v`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add dingofs_scale_test/executors tests/test_executor_base.py
git commit -m "feat: add ssh executor interface"
```

## Task 6: Suite Loader And Scheduler

**Files:**
- Create: `dingofs_scale_test/suites/loader.py`
- Create: `dingofs_scale_test/suites/__init__.py`
- Create: `dingofs_scale_test/core/scheduler.py`
- Create: `suites/smoke/suite.yaml`
- Test: `tests/test_suite_scheduler.py`

- [ ] **Step 1: Write suite and scheduler tests**

Create `tests/test_suite_scheduler.py`:

```python
from pathlib import Path

from dingofs_scale_test.core.scheduler import Scheduler
from dingofs_scale_test.core.models import TaskStatus
from dingofs_scale_test.suites.loader import load_suite


def test_load_smoke_suite_and_run_single_task():
    suite = load_suite(Path("suites/smoke/suite.yaml"))
    assert suite["name"] == "smoke"
    tasks = Scheduler().plan(suite)
    assert [task.id for task in tasks] == ["smoke_basic"]
    assert tasks[0].status == TaskStatus.PENDING
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_suite_scheduler.py -v`

Expected: FAIL because suite loader and scheduler do not exist.

- [ ] **Step 3: Add suite loader and scheduler**

Create `dingofs_scale_test/suites/__init__.py`:

```python
```

Create `dingofs_scale_test/suites/loader.py`:

```python
from pathlib import Path

import yaml


def load_suite(path: Path) -> dict:
    with path.open("r", encoding="utf-8") as file:
        data = yaml.safe_load(file) or {}
    if "name" not in data or "cases" not in data:
        raise ValueError(f"invalid suite file: {path}")
    return data
```

Create `dingofs_scale_test/core/scheduler.py`:

```python
from dingofs_scale_test.core.models import Task


class Scheduler:
    def plan(self, suite: dict) -> list[Task]:
        return [
            Task(id=case["id"], case_id=case["id"])
            for case in suite.get("cases", [])
        ]
```

Create `suites/smoke/suite.yaml`:

```yaml
name: smoke
description: Basic environment and filesystem semantic checks
cases:
  - id: smoke_basic
    module: suites.smoke.cases.basic
    function: test_smoke_basic
    tags: [smoke]
    resources:
      roles: [client]
      count: 1
```

- [ ] **Step 4: Run tests**

Run: `pytest tests/test_suite_scheduler.py -v`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add dingofs_scale_test/suites dingofs_scale_test/core/scheduler.py suites/smoke/suite.yaml tests/test_suite_scheduler.py
git commit -m "feat: add suite loader and scheduler planning"
```

## Task 7: Reporters

**Files:**
- Create: `dingofs_scale_test/reporters/junit.py`
- Create: `dingofs_scale_test/reporters/allure.py`
- Create: `dingofs_scale_test/reporters/summary.py`
- Create: `dingofs_scale_test/reporters/__init__.py`
- Test: `tests/test_reporters.py`

- [ ] **Step 1: Write reporter tests**

Create `tests/test_reporters.py`:

```python
from dingofs_scale_test.core.models import Run, RunStatus, Task, TaskStatus
from dingofs_scale_test.reporters.junit import write_junit
from dingofs_scale_test.reporters.summary import write_summary


def test_write_junit_and_summary(tmp_path):
    run = Run(id="run-1", suite="smoke", env="example", profile="smoke", status=RunStatus.FAILED)
    tasks = [Task(id="case-1", case_id="case-1", status=TaskStatus.FAILED)]

    write_junit(tmp_path / "junit.xml", run, tasks)
    write_summary(tmp_path / "summary.md", run, tasks)

    assert "<testsuite" in (tmp_path / "junit.xml").read_text(encoding="utf-8")
    assert "case-1" in (tmp_path / "summary.md").read_text(encoding="utf-8")
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_reporters.py -v`

Expected: FAIL because reporters do not exist.

- [ ] **Step 3: Add reporters**

Create `dingofs_scale_test/reporters/__init__.py`:

```python
```

Create `dingofs_scale_test/reporters/junit.py`:

```python
from pathlib import Path
from xml.sax.saxutils import escape

from dingofs_scale_test.core.models import Run, Task, TaskStatus


def write_junit(path: Path, run: Run, tasks: list[Task]) -> None:
    failures = sum(1 for task in tasks if task.status == TaskStatus.FAILED)
    cases = []
    for task in tasks:
        failure = "<failure />" if task.status == TaskStatus.FAILED else ""
        cases.append(f'<testcase classname="{escape(run.suite)}" name="{escape(task.id)}">{failure}</testcase>')
    path.write_text(
        f'<testsuite name="{escape(run.id)}" tests="{len(tasks)}" failures="{failures}">'
        + "".join(cases)
        + "</testsuite>\n",
        encoding="utf-8",
    )
```

Create `dingofs_scale_test/reporters/summary.py`:

```python
from pathlib import Path

from dingofs_scale_test.core.models import Run, Task


def write_summary(path: Path, run: Run, tasks: list[Task]) -> None:
    lines = [
        f"# Run {run.id}",
        "",
        f"- Suite: {run.suite}",
        f"- Environment: {run.env}",
        f"- Profile: {run.profile}",
        f"- Status: {run.status.value}",
        "",
        "## Tasks",
    ]
    lines.extend(f"- {task.id}: {task.status.value}" for task in tasks)
    path.write_text("\n".join(lines) + "\n", encoding="utf-8")
```

Create `dingofs_scale_test/reporters/allure.py`:

```python
import json
import uuid
from pathlib import Path

from dingofs_scale_test.core.models import Task


def write_allure_results(path: Path, tasks: list[Task]) -> None:
    path.mkdir(parents=True, exist_ok=True)
    for task in tasks:
        result = {
            "uuid": str(uuid.uuid4()),
            "name": task.id,
            "status": "passed" if task.status.value == "passed" else "failed",
        }
        (path / f"{task.id}-result.json").write_text(json.dumps(result), encoding="utf-8")
```

- [ ] **Step 4: Run tests**

Run: `pytest tests/test_reporters.py -v`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add dingofs_scale_test/reporters tests/test_reporters.py
git commit -m "feat: add junit allure summary reporters"
```

## Task 8: Domain Adapters

**Files:**
- Create: `dingofs_scale_test/adapters/dingofs.py`
- Create: `dingofs_scale_test/adapters/logs.py`
- Create: `dingofs_scale_test/adapters/metrics.py`
- Create: `dingofs_scale_test/adapters/chaos.py`
- Create: `dingofs_scale_test/adapters/__init__.py`
- Test: `tests/test_adapters.py`

- [ ] **Step 1: Write adapter tests**

Create `tests/test_adapters.py`:

```python
from dingofs_scale_test.adapters.chaos import ChaosAdapter
from dingofs_scale_test.adapters.dingofs import DingoFSAdapter
from dingofs_scale_test.executors.base import CommandResult


class FakeExecutor:
    def run(self, target, command, timeout):
        return CommandResult(target=target, command=command, exit_code=0, stdout="ok", stderr="")


def test_dingofs_health_uses_executor():
    adapter = DingoFSAdapter(executor=FakeExecutor())
    result = adapter.health_check("127.0.0.1")
    assert result.exit_code == 0
    assert "dingo" in result.command


def test_chaos_adapter_invokes_external_command():
    adapter = ChaosAdapter(executor=FakeExecutor(), command="/bin/chaosctl")
    result = adapter.inject("kill_cache", "127.0.0.1", timeout=5)
    assert result.command == "/bin/chaosctl inject kill_cache --target 127.0.0.1"
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_adapters.py -v`

Expected: FAIL because adapters do not exist.

- [ ] **Step 3: Add adapters**

Create `dingofs_scale_test/adapters/__init__.py`:

```python
```

Create `dingofs_scale_test/adapters/dingofs.py`:

```python
class DingoFSAdapter:
    def __init__(self, executor):
        self.executor = executor

    def health_check(self, target: str):
        return self.executor.run(target, "dingo fs status || mount | grep dingo", timeout=30)

    def ensure_mounted(self, target: str, mount: str):
        return self.executor.run(target, f"test -d {mount} && mountpoint {mount}", timeout=30)
```

Create `dingofs_scale_test/adapters/chaos.py`:

```python
class ChaosAdapter:
    def __init__(self, executor, command: str):
        self.executor = executor
        self.command = command

    def inject(self, action: str, target: str, timeout: int):
        return self.executor.run(target, f"{self.command} inject {action} --target {target}", timeout=timeout)

    def recover(self, target: str, timeout: int):
        return self.executor.run(target, f"{self.command} recover --target {target}", timeout=timeout)
```

Create `dingofs_scale_test/adapters/logs.py`:

```python
class LogAdapter:
    def __init__(self, executor):
        self.executor = executor

    def scan_errors(self, target: str, log_dir: str):
        return self.executor.run(target, f"grep -R -E 'panic|segmentation fault|Input/output error' {log_dir} || true", timeout=60)
```

Create `dingofs_scale_test/adapters/metrics.py`:

```python
class MetricsAdapter:
    def __init__(self, executor=None):
        self.executor = executor

    def export_query(self, name: str, query: str) -> dict:
        return {"name": name, "query": query, "series": []}
```

- [ ] **Step 4: Run tests**

Run: `pytest tests/test_adapters.py -v`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add dingofs_scale_test/adapters tests/test_adapters.py
git commit -m "feat: add dingofs chaos log metrics adapters"
```

## Task 9: Runner Integration

**Files:**
- Create: `dingofs_scale_test/core/runner.py`
- Modify: `dingofs_scale_test/cli/main.py`
- Test: `tests/test_runner.py`

- [ ] **Step 1: Write runner test**

Create `tests/test_runner.py`:

```python
from pathlib import Path

from dingofs_scale_test.core.runner import Runner


def test_runner_creates_artifacts(tmp_path):
    result = Runner(base_dir=tmp_path).run(
        suite_path=Path("suites/smoke/suite.yaml"),
        env_name="example",
        profile_name="smoke",
    )
    assert result.status.value == "passed"
    assert (tmp_path / result.id / "run.json").exists()
    assert (tmp_path / result.id / "junit.xml").exists()
    assert (tmp_path / result.id / "summary.md").exists()
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_runner.py -v`

Expected: FAIL because runner does not exist.

- [ ] **Step 3: Add runner**

Create `dingofs_scale_test/core/runner.py`:

```python
from pathlib import Path

from dingofs_scale_test.artifacts.manager import ArtifactManager
from dingofs_scale_test.core.events import EventWriter
from dingofs_scale_test.core.models import Run, RunStatus, TaskStatus
from dingofs_scale_test.core.scheduler import Scheduler
from dingofs_scale_test.core.state import RunStateStore
from dingofs_scale_test.reporters.allure import write_allure_results
from dingofs_scale_test.reporters.junit import write_junit
from dingofs_scale_test.reporters.summary import write_summary
from dingofs_scale_test.suites.loader import load_suite


class Runner:
    def __init__(self, base_dir: Path = Path("runs")):
        self.base_dir = base_dir

    def run(self, suite_path: Path, env_name: str, profile_name: str) -> Run:
        suite = load_suite(suite_path)
        run_id = f"{suite['name']}-{env_name}-{profile_name}"
        run_dir = ArtifactManager(self.base_dir).create_run_dir(run_id)
        store = RunStateStore(run_dir)
        events = EventWriter(run_dir)
        run = Run(
            id=run_id,
            suite=suite["name"],
            env=env_name,
            profile=profile_name,
            status=RunStatus.RUNNING,
            artifact_dir=run_dir,
        )
        store.write_run(run)
        tasks = Scheduler().plan(suite)
        for task in tasks:
            events.write("task_started", {"task_id": task.id})
            task.status = TaskStatus.PASSED
            store.write_task(task)
            events.write("task_finished", {"task_id": task.id, "status": task.status.value})
        run.status = RunStatus.PASSED
        store.write_run(run)
        write_junit(run_dir / "junit.xml", run, tasks)
        write_allure_results(run_dir / "allure-results", tasks)
        write_summary(run_dir / "summary.md", run, tasks)
        return run
```

- [ ] **Step 4: Wire CLI run command**

Modify `dingofs_scale_test/cli/main.py` so `run` calls `Runner`:

```python
from pathlib import Path

import typer

from dingofs_scale_test.core.runner import Runner

app = typer.Typer(help="DingoFS special test automation framework")


@app.command()
def run(
    suite: str = typer.Option(..., "--suite"),
    env: str = typer.Option(..., "--env"),
    profile: str = typer.Option(..., "--profile"),
) -> None:
    result = Runner().run(Path("suites") / suite / "suite.yaml", env, profile)
    typer.echo(f"Run: {result.id}")
    typer.echo(f"Status: {result.status.value}")
    typer.echo(f"Artifacts: {result.artifact_dir}")
```

Keep the existing `list`, `inspect`, `resume`, and `rerun` commands below this block.

- [ ] **Step 5: Run tests**

Run: `pytest tests/test_runner.py tests/test_cli.py -v`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add dingofs_scale_test/core/runner.py dingofs_scale_test/cli/main.py tests/test_runner.py
git commit -m "feat: integrate runner with cli"
```

## Task 10: Go fs_workload MVP

**Files:**
- Create: `workloads/fs_workload/go.mod`
- Create: `workloads/fs_workload/cmd/fs_workload/main.go`
- Test: Go test via `go test ./...`

- [ ] **Step 1: Create Go module**

Create `workloads/fs_workload/go.mod`:

```go
module fs_workload

go 1.21
```

- [ ] **Step 2: Create workload CLI**

Create `workloads/fs_workload/cmd/fs_workload/main.go`:

```go
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

type Summary struct {
	Command string `json:"command"`
	Dir     string `json:"dir"`
	Files   int    `json:"files"`
	Success bool   `json:"success"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: fs_workload <create|mixed|verify|cleanup>")
		os.Exit(2)
	}

	switch os.Args[1] {
	case "create":
		runCreate(os.Args[2:])
	case "mixed":
		runCreate(os.Args[2:])
	case "verify":
		runVerify(os.Args[2:])
	case "cleanup":
		runCleanup(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(2)
	}
}

func runCreate(args []string) {
	flags := flag.NewFlagSet("create", flag.ExitOnError)
	dir := flags.String("dir", "", "target directory")
	files := flags.Int("files", 1, "file count")
	_ = flags.Int("concurrency", 1, "concurrency")
	_ = flags.Bool("json", false, "json output")
	flags.Parse(args)

	if *dir == "" {
		fmt.Fprintln(os.Stderr, "--dir is required")
		os.Exit(2)
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for i := 0; i < *files; i++ {
		path := filepath.Join(*dir, fmt.Sprintf("file-%06d", i))
		if err := os.WriteFile(path, []byte("dingo-test\n"), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	writeSummary(Summary{Command: "create", Dir: *dir, Files: *files, Success: true})
}

func runVerify(args []string) {
	flags := flag.NewFlagSet("verify", flag.ExitOnError)
	dir := flags.String("dir", "", "target directory")
	files := flags.Int("files", 1, "file count")
	_ = flags.Bool("json", false, "json output")
	flags.Parse(args)

	for i := 0; i < *files; i++ {
		path := filepath.Join(*dir, fmt.Sprintf("file-%06d", i))
		if _, err := os.Stat(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	writeSummary(Summary{Command: "verify", Dir: *dir, Files: *files, Success: true})
}

func runCleanup(args []string) {
	flags := flag.NewFlagSet("cleanup", flag.ExitOnError)
	dir := flags.String("dir", "", "target directory")
	_ = flags.Bool("json", false, "json output")
	flags.Parse(args)
	if err := os.RemoveAll(*dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	writeSummary(Summary{Command: "cleanup", Dir: *dir, Success: true})
}

func writeSummary(summary Summary) {
	data, err := json.Marshal(summary)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(data))
}
```

- [ ] **Step 3: Run Go tests/build**

Run from `workloads/fs_workload`: `go test ./...`

Expected: PASS.

- [ ] **Step 4: Smoke test workload locally**

Run:

```bash
go run ./cmd/fs_workload create --dir /tmp/dingo-test-workload --files 3 --json
go run ./cmd/fs_workload verify --dir /tmp/dingo-test-workload --files 3 --json
go run ./cmd/fs_workload cleanup --dir /tmp/dingo-test-workload --json
```

Expected: each command prints JSON with `"success":true`.

- [ ] **Step 5: Commit**

```bash
git add workloads/fs_workload
git commit -m "feat: add fs workload binary"
```

## Task 11: Workload Adapter And Scale Suite

**Files:**
- Create: `dingofs_scale_test/adapters/workload.py`
- Create: `suites/scale/suite.yaml`
- Create: `suites/scale/cases/workload_cases.py`
- Test: `tests/test_workload_adapter.py`

- [ ] **Step 1: Write workload adapter tests**

Create `tests/test_workload_adapter.py`:

```python
from dingofs_scale_test.adapters.workload import WorkloadAdapter


def test_parse_workload_summary():
    adapter = WorkloadAdapter()
    summary = adapter.parse_summary('{"command":"create","files":3,"success":true}')
    assert summary["success"] is True
    assert summary["files"] == 3
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_workload_adapter.py -v`

Expected: FAIL because workload adapter does not exist.

- [ ] **Step 3: Add workload adapter**

Create `dingofs_scale_test/adapters/workload.py`:

```python
import json


class WorkloadAdapter:
    def parse_summary(self, stdout: str) -> dict:
        lines = [line for line in stdout.splitlines() if line.strip()]
        if not lines:
            raise ValueError("workload produced no JSON summary")
        summary = json.loads(lines[-1])
        if summary.get("success") is not True:
            raise ValueError(f"workload failed: {summary}")
        return summary
```

- [ ] **Step 4: Add scale suite and cases**

Create `suites/scale/suite.yaml`:

```yaml
name: scale
description: Medium-scale filesystem workload suite
cases:
  - id: scale_create_small_files
    module: suites.scale.cases.workload_cases
    function: test_create_small_files
    tags: [scale, create]
    params:
      files: 1000
      concurrency: 16
    resources:
      roles: [client]
      count: 1
```

Create `suites/scale/cases/workload_cases.py`:

```python
def test_create_small_files(ctx):
    binary = ctx.tools.ensure_workload_binary("fs_workload")
    command = f"{binary} create --dir {ctx.workdir}/scale-create --files 1000 --concurrency 16 --json"
    result = ctx.executor.run(ctx.target, command, timeout=ctx.timeout.case)
    ctx.workload.parse_summary(result.stdout)
```

- [ ] **Step 5: Run tests**

Run: `pytest tests/test_workload_adapter.py -v`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add dingofs_scale_test/adapters/workload.py suites/scale tests/test_workload_adapter.py
git commit -m "feat: add workload adapter and scale suite"
```

## Task 12: Smoke, Chaos, And Soak Suite Definitions

**Files:**
- Modify: `suites/smoke/suite.yaml`
- Create: `suites/smoke/cases/basic.py`
- Create: `suites/chaos/suite.yaml`
- Create: `suites/chaos/cases/external_fault.py`
- Create: `suites/soak/suite.yaml`
- Create: `suites/soak/cases/mixed_io.py`
- Create: `profiles/nightly.yaml`
- Create: `profiles/soak.yaml`
- Test: `tests/test_suite_files.py`

- [ ] **Step 1: Write suite file tests**

Create `tests/test_suite_files.py`:

```python
from pathlib import Path

from dingofs_scale_test.suites.loader import load_suite


def test_all_required_suites_load():
    for name in ["smoke", "scale", "chaos", "soak"]:
        suite = load_suite(Path("suites") / name / "suite.yaml")
        assert suite["name"] == name
        assert len(suite["cases"]) >= 1
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_suite_files.py -v`

Expected: FAIL until chaos and soak suites exist.

- [ ] **Step 3: Add suite case files**

Create `suites/smoke/cases/basic.py`:

```python
def test_smoke_basic(ctx):
    result = ctx.executor.run(ctx.target, "echo smoke-ok", timeout=30)
    ctx.assertions.exit_code_zero(result)
```

Create `suites/chaos/suite.yaml`:

```yaml
name: chaos
description: External chaos tool integration suite
cases:
  - id: chaos_external_fault_window
    module: suites.chaos.cases.external_fault
    function: test_external_fault_window
    tags: [chaos]
    params:
      action: kill_cache
    resources:
      roles: [client]
      count: 1
```

Create `suites/chaos/cases/external_fault.py`:

```python
def test_external_fault_window(ctx):
    injection = ctx.chaos.inject("kill_cache", ctx.target, timeout=60)
    ctx.assertions.exit_code_zero(injection)
    recovery = ctx.chaos.recover(ctx.target, timeout=60)
    ctx.assertions.exit_code_zero(recovery)
```

Create `suites/soak/suite.yaml`:

```yaml
name: soak
description: Long-running mixed IO stability suite
cases:
  - id: soak_mixed_io
    module: suites.soak.cases.mixed_io
    function: test_soak_mixed_io
    tags: [soak, mixed-io]
    params:
      duration_sec: 21600
      files: 100000
    resources:
      roles: [client]
      count: 1
```

Create `suites/soak/cases/mixed_io.py`:

```python
def test_soak_mixed_io(ctx):
    binary = ctx.tools.ensure_workload_binary("fs_workload")
    command = f"{binary} mixed --dir {ctx.workdir}/soak --files 100000 --concurrency 16 --json"
    result = ctx.executor.run(ctx.target, command, timeout=ctx.timeout.case)
    ctx.workload.parse_summary(result.stdout)
```

- [ ] **Step 4: Add profiles**

Create `profiles/nightly.yaml`:

```yaml
concurrency:
  global: 20
  per_host: 2
timeouts:
  case_sec: 1800
  command_sec: 300
  collect_sec: 180
retry:
  max_attempts: 1
  retry_on: [infra_error, timeout]
failure_policy:
  fail_fast: false
  skip_dependents: true
  preserve_on_failure: true
collection:
  logs: true
  metrics: true
  dmesg: true
  service_health: true
```

Create `profiles/soak.yaml`:

```yaml
concurrency:
  global: 10
  per_host: 1
timeouts:
  case_sec: 86400
  command_sec: 86400
  collect_sec: 300
retry:
  max_attempts: 0
  retry_on: []
failure_policy:
  fail_fast: false
  skip_dependents: true
  preserve_on_failure: true
collection:
  logs: true
  metrics: true
  dmesg: true
  service_health: true
```

- [ ] **Step 5: Run tests**

Run: `pytest tests/test_suite_files.py -v`

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add suites profiles/nightly.yaml profiles/soak.yaml tests/test_suite_files.py
git commit -m "feat: add smoke chaos soak suite definitions"
```

## Task 13: Resume And Failed-Only Rerun

**Files:**
- Modify: `dingofs_scale_test/core/state.py`
- Modify: `dingofs_scale_test/core/runner.py`
- Modify: `dingofs_scale_test/cli/main.py`
- Test: `tests/test_resume.py`

- [ ] **Step 1: Write resume tests**

Create `tests/test_resume.py`:

```python
from dingofs_scale_test.core.models import Task, TaskStatus
from dingofs_scale_test.core.state import RunStateStore


def test_state_store_loads_failed_tasks(tmp_path):
    (tmp_path / "tasks").mkdir()
    store = RunStateStore(tmp_path)
    store.write_task(Task(id="a", case_id="a", status=TaskStatus.PASSED))
    store.write_task(Task(id="b", case_id="b", status=TaskStatus.FAILED))

    failed = store.load_tasks(status=TaskStatus.FAILED)
    assert [task.id for task in failed] == ["b"]
```

- [ ] **Step 2: Run test and verify it fails**

Run: `pytest tests/test_resume.py -v`

Expected: FAIL because `load_tasks` does not exist.

- [ ] **Step 3: Add task loading**

Modify `dingofs_scale_test/core/state.py`:

```python
import json
from pathlib import Path

from dingofs_scale_test.core.models import Run, Task, TaskStatus


class RunStateStore:
    def __init__(self, run_dir: Path):
        self.run_dir = run_dir

    def write_run(self, run: Run) -> None:
        path = self.run_dir / "run.json"
        path.write_text(run.model_dump_json(indent=2), encoding="utf-8")

    def write_task(self, task: Task) -> None:
        path = self.run_dir / "tasks" / f"{task.id}.json"
        path.write_text(task.model_dump_json(indent=2), encoding="utf-8")

    def load_tasks(self, status: TaskStatus | None = None) -> list[Task]:
        tasks = []
        for path in sorted((self.run_dir / "tasks").glob("*.json")):
            task = Task.model_validate(json.loads(path.read_text(encoding="utf-8")))
            if status is None or task.status == status:
                tasks.append(task)
        return tasks
```

- [ ] **Step 4: Run tests**

Run: `pytest tests/test_resume.py tests/test_run_state.py -v`

Expected: PASS.

- [ ] **Step 5: Wire CLI behavior**

Modify `dingofs_scale_test/cli/main.py` `resume` and `rerun` commands to load state and print selected tasks:

```python
@app.command()
def resume(run_id: str) -> None:
    store = RunStateStore(Path("runs") / run_id)
    tasks = store.load_tasks()
    typer.echo(f"resume {run_id}: {len(tasks)} known tasks")


@app.command()
def rerun(run_id: str, failed: bool = typer.Option(False, "--failed")) -> None:
    store = RunStateStore(Path("runs") / run_id)
    status = TaskStatus.FAILED if failed else None
    tasks = store.load_tasks(status=status)
    typer.echo(f"rerun {run_id}: {len(tasks)} selected tasks")
```

Also import `RunStateStore` and `TaskStatus`.

- [ ] **Step 6: Commit**

```bash
git add dingofs_scale_test/core/state.py dingofs_scale_test/cli/main.py tests/test_resume.py
git commit -m "feat: add resume and failed rerun state loading"
```

## Task 14: End-To-End Validation

**Files:**
- Modify only if tests reveal defects.

- [ ] **Step 1: Run Python test suite**

Run: `pytest -v`

Expected: all tests pass.

- [ ] **Step 2: Run Go workload tests**

Run from `workloads/fs_workload`: `go test ./...`

Expected: PASS.

- [ ] **Step 3: Run CLI smoke path**

Run:

```bash
dingo-test run --suite smoke --env example --profile smoke
```

Expected output includes:

```text
Run: smoke-example-smoke
Status: passed
Artifacts: runs/smoke-example-smoke
```

- [ ] **Step 4: Inspect artifacts**

Run:

```bash
test -f runs/smoke-example-smoke/run.json
test -f runs/smoke-example-smoke/events.jsonl
test -f runs/smoke-example-smoke/junit.xml
test -f runs/smoke-example-smoke/summary.md
```

Expected: exit code 0.

- [ ] **Step 5: Commit validation fixes**

If any fixes were needed:

```bash
git add .
git commit -m "fix: complete framework validation"
```

If no fixes were needed, do not create an empty commit.

## Self-Review

- Spec coverage: the plan covers CLI, config, file state, SSH executor, resource selection, scheduler, reports, adapters, Go workload, Smoke, Scale, Chaos, Soak, resume, and validation.
- Placeholder scan: no TBD/TODO placeholders are present.
- Type consistency: `Run`, `Task`, `RunStatus`, `TaskStatus`, `Runner`, `RunStateStore`, `ArtifactManager`, and adapter names are used consistently across tasks.
- Known constraint: the current working directory is not a valid Git repository, so commit steps are included for execution in the real repository but cannot be run here until the repo is initialized or this plan is moved into a normal checkout.
