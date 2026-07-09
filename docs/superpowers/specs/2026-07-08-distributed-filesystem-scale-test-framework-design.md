# Distributed Filesystem Scale Test Automation Framework Design

## Summary

Build a CLI-first special-purpose test automation framework for distributed file systems, initially targeting existing SSH-accessible DingoFS clusters. The framework will support smoke, scale, chaos, and soak suites through a shared execution model, artifact layout, reporting pipeline, and adapter interfaces.

The first version is not a web platform. It is a Python orchestration framework with optional Go workload binaries for high-concurrency filesystem operations.

## Goals

- Run against existing physical or virtual SSH clusters.
- Support 1-3 clusters, 5-50 clients, and hundreds of cases for day-level special test runs.
- Provide unified modeling for smoke, scale, chaos, and soak suites.
- Use external chaos tools through adapters instead of implementing chaos actions in the framework.
- Generate Allure and JUnit reports, plus structured `run.json`, `events.jsonl`, task state files, logs, metrics, and environment snapshots.
- Support resume and rerun of failed or pending tasks.
- Keep environment facts, execution policy, and test intent separate.

## Non-Goals

- Web UI.
- Central database.
- Distributed agent service.
- Kubernetes executor.
- Permission or user management.
- Automatic cluster capacity scheduling.
- Self-developed chaos tool.
- Full performance dashboard or long-term trend analysis.

These capabilities should remain possible through extension points, but they are outside the first implementation.

## Recommended Approach

Use a special-purpose test orchestration framework:

- CLI entrypoint for users and CI.
- Python control plane for configuration, scheduling, SSH execution, adapters, assertions, artifact management, and reporting.
- Go workload binaries for high-concurrency file operations and performance-sensitive filesystem stress.
- YAML configuration for environments, profiles, and suites.
- File-based run state for the first version.

This keeps the first version practical while avoiding a script-only structure that would be hard to scale later.

## Architecture

The framework has six logical layers.

### CLI Layer

The CLI parses commands, loads config, selects suites, creates a run id, and starts execution.

Example commands:

```bash
dingo-test run --suite scale --env cluster40 --profile nightly --report allure
dingo-test list suites
dingo-test inspect run <run_id>
dingo-test resume <run_id>
dingo-test rerun <run_id> --failed
```

### Orchestration Layer

The orchestration layer expands suites into task graphs and manages:

- Case filtering.
- Parameter matrix expansion.
- Sharding across clients.
- Dependencies.
- Concurrency.
- Retries.
- Timeouts.
- Failure policy.
- Setup and cleanup hooks.

### Resource And Environment Layer

This layer describes clusters, nodes, clients, mount points, service roles, credentials, paths, labels, and resource locks. Cases should request resources by role and label instead of hardcoding IPs or paths.

### Executor Layer

The first implementation provides an SSH executor. It handles:

- Remote command execution.
- File upload and download.
- Process management.
- Script and binary distribution.
- stdout and stderr capture.
- Exit code classification.

The interface should allow future local, Kubernetes, or agent-based executors without changing case code.

### Adapter Layer

Adapters encapsulate external systems and domain-specific actions:

- DingoFS health, mount, status, and logs.
- External chaos tool invocation and artifact collection.
- Prometheus or metric query export.
- Log collection.
- Workload binary distribution and result parsing.

The core framework should call adapter interfaces, not specific external command implementations.

### Result And Reporting Layer

Each run writes an isolated artifact directory:

```text
runs/<run_id>/
  run.json
  events.jsonl
  env.snapshot.json
  junit.xml
  allure-results/
  summary.md
  tasks/
  logs/
    by_task/
    by_node/
  metrics/
    prometheus/
  chaos/
  workload/
  artifacts/
```

## Proposed Directory Structure

```text
scale_test/
  pyproject.toml
  README.md
  dingofs_scale_test/
    cli/
      main.py
      commands.py
    core/
      models.py
      runner.py
      scheduler.py
      state.py
      errors.py
    config/
      loader.py
      schema.py
      validator.py
    resources/
      inventory.py
      selector.py
      lock.py
    executors/
      base.py
      ssh.py
      local.py
    adapters/
      dingofs.py
      chaos.py
      metrics.py
      logs.py
      workload.py
    suites/
      registry.py
      loader.py
    reporters/
      junit.py
      allure.py
      run_json.py
    artifacts/
      manager.py
      retention.py
    utils/
      retry.py
      timeout.py
      shell.py
      time.py
  suites/
    smoke/
      suite.yaml
      cases/
    scale/
      suite.yaml
      cases/
    chaos/
      suite.yaml
      cases/
    soak/
      suite.yaml
      cases/
  workloads/
    fs_workload/
      go.mod
      cmd/
      internal/
  envs/
    cluster40.yaml
    db_dingofs.yaml
  profiles/
    smoke.yaml
    nightly.yaml
    soak.yaml
  docs/
    superpowers/
      specs/
  tests/
```

## Language Boundary

Use Python for the framework:

- CLI.
- Config parsing and validation.
- Suite and case orchestration.
- SSH execution.
- Artifact collection.
- Assertions.
- Reporting.

Use Go for high-concurrency workload binaries:

- Large file creation.
- Mixed create/read/write/delete.
- rename/unlink stress.
- Directory walk and stat pressure.
- Checksum verification.
- OPS and latency sampling.
- Long-running worker processes.

Python cases call Go binaries through the workload adapter. Go output should be machine-readable, preferably JSONL for events and summary JSON for final results.

Example case shape:

```python
def test_create_many_files(ctx):
    bin_path = ctx.tools.ensure_workload_binary("fs_workload")
    result = ctx.executor.run_parallel(
        ctx.resources.clients,
        f"{bin_path} create --dir {ctx.mount}/test --files 1000000 --concurrency 64 --json",
    )
    ctx.assertions.workload_success(result)
```

## Data Model

The first version should keep the model small and stable.

### Run

Fields:

- `id`
- `suite`
- `env`
- `profile`
- `status`
- `start_time`
- `end_time`
- `config_digest`
- `git_commit`
- `artifact_dir`
- `summary`
- `failures`

### Suite

Fields:

- `name`
- `description`
- `cases`
- `hooks`
- `default_params`

### Case

Fields:

- `id`
- `name`
- `type`
- `tags`
- `params`
- `resource_requirements`
- `timeout`
- `retries`
- `dependencies`
- `steps`
- `assertions`

### Task

Fields:

- `id`
- `case_id`
- `shard_id`
- `node_selector`
- `status`
- `attempt`
- `timeout`
- `dependencies`
- `artifacts`

### Resource

Fields:

- `cluster`
- `node`
- `role`
- `labels`
- `capacity`
- `paths`
- `mountpoints`

### StepResult

Fields:

- `step_name`
- `status`
- `start_time`
- `end_time`
- `stdout`
- `stderr`
- `exit_code`
- `attachments`

### RunResult

Fields:

- `passed`
- `failed`
- `skipped`
- `xfailed`
- `duration`
- `failed_cases`
- `failed_tasks`
- `artifact_index`

## State Files

The first version uses file-based state:

```text
runs/<run_id>/
  run.json
  tasks/<task_id>.json
  events.jsonl
```

Task state files allow resume and failed-only reruns without requiring a database.

## Execution Flow

### Prepare

The CLI loads `env`, `profile`, and `suite`, then validates schemas, paths, SSH reachability, DingoFS health, and basic prerequisites.

### Plan

The suite loader expands cases into a task graph:

- Apply tag and profile filters.
- Expand parameter matrices.
- Expand client shards.
- Resolve dependencies.
- Bind resource requirements.

### Provision

The framework prepares selected resources:

- Upload scripts or Go workload binaries.
- Create remote work directories.
- Confirm or establish mount state.
- Open log and metric collection windows.

### Execute

The scheduler runs tasks under configured concurrency:

- Per-task timeout.
- Configurable retries.
- Dependency skip handling.
- fail-fast or continue-on-failure policy.
- stdout and stderr written to artifacts.

### Collect

After each task, collect:

- Command stdout and stderr.
- DingoFS client, cache, mds, and metaserver logs for the relevant window.
- Chaos tool outputs for chaos cases.
- Prometheus query exports when configured.
- `dmesg`, process state, disk, network, and mount state for infrastructure failures.

### Assert

Assertions happen at two levels:

- Case-level assertions: exit code, checksum, data consistency, expected workload summary, performance threshold.
- Run-level assertions: no core files, no fatal logs, service health after run, error rate threshold.

### Report

Generate:

- `run.json`
- `events.jsonl`
- `junit.xml`
- `allure-results`
- `summary.md`

The terminal output should stay concise and include the run id, suite, pass/fail counts, and artifact path.

### Cleanup

Cleanup follows profile policy:

- `always`: temporary directories, test processes, resource locks.
- `on_success`: test data.
- `on_failure`: preserve failure scene.
- `manual`: only print cleanup commands.

## Configuration Model

Configuration is split into three categories:

- `envs/*.yaml`: cluster facts.
- `profiles/*.yaml`: execution policy.
- `suites/*/suite.yaml`: test intent.

This allows the same suite to run on different clusters and the same environment to run under smoke, nightly, or soak policies.

### Environment Example

```yaml
name: cluster40
ssh:
  user: dingofs
  key_file: ~/.ssh/id_rsa
  timeout_sec: 20

clusters:
  - name: dingo-store
    mds_addr: 10.0.0.1:6700,10.0.0.2:6700
    nodes:
      - host: 10.0.0.11
        roles: [client, cache]
        labels: { rack: r1, disk: nvme }
        paths:
          mount: /mnt/dingofs
          workdir: /tmp/dingo-test
          logs: /home/dingofs/logs
      - host: 10.0.0.12
        roles: [client]
        labels: { rack: r1, disk: ssd }
        paths:
          mount: /mnt/dingofs
          workdir: /tmp/dingo-test
          logs: /home/dingofs/logs

tools:
  chaos:
    type: external
    command: /home/dingofs/tools/chaosctl
  prometheus:
    url: http://10.0.0.20:9090
```

### Profile Example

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

### Suite Example

```yaml
name: scale
description: DingoFS scale and stability suite

defaults:
  timeout_sec: 1800
  tags: [scale]

cases:
  - id: metadata_create_many_files
    module: suites.scale.cases.metadata_stress
    function: test_create_many_files
    tags: [metadata, file-create]
    params:
      file_count: [100000, 1000000]
      client_count: [5, 10]
    resources:
      roles: [client]
      count: "{{ client_count }}"

  - id: chaos_kill_cache_during_io
    module: suites.chaos.cases.cache_failure
    function: test_kill_cache_during_io
    tags: [chaos, cache, io]
    params:
      duration_sec: 900
    resources:
      roles: [client, cache]
      count: 5
```

## Adapter Interfaces

### Executor

```python
class Executor:
    def run(self, target, command, timeout): ...
    def run_parallel(self, commands, timeout): ...
    def put_file(self, target, local, remote): ...
    def get_file(self, target, remote, local): ...
```

### DingoFSAdapter

```python
class DingoFSAdapter:
    def health_check(self, cluster): ...
    def ensure_mounted(self, clients): ...
    def collect_status(self, window): ...
    def collect_logs(self, nodes, window): ...
```

### ChaosAdapter

```python
class ChaosAdapter:
    def inject(self, action, targets, duration=None, params=None): ...
    def recover(self, injection_id): ...
    def collect_artifacts(self, injection_id): ...
```

### MetricsAdapter

```python
class MetricsAdapter:
    def mark_window(self): ...
    def query_range(self, expr, start, end): ...
    def export_dashboard_snapshot(self, window): ...
```

### WorkloadAdapter

```python
class WorkloadAdapter:
    def ensure_binary(self, name, targets): ...
    def run(self, workload, targets, params, timeout): ...
    def parse_result(self, artifact): ...
    def aggregate(self, results): ...
```

## Error Classification

Classify failures into five categories:

- `config_error`: invalid configuration, missing paths, invalid suite schema.
- `infra_error`: SSH failure, node unreachable, disk full, permission issue.
- `product_error`: DingoFS or related service failure, mount failure, IO error, service crash.
- `test_error`: invalid case implementation, invalid params, malformed workload output.
- `assertion_failure`: tested behavior violates expectations, checksum mismatch, threshold miss.

Scheduler behavior:

- `config_error`: fail before task execution.
- `infra_error`: retry according to profile, then mark blocked if retries fail.
- `product_error`: fail and force evidence collection.
- `test_error`: mark broken to avoid mislabeling as a product defect.
- `assertion_failure`: mark failed and include normal failure report.

## Observability

Observability is based on time windows:

- Run window.
- Case window.
- Chaos action window.
- Failure collection window.

Every run records structured events in `events.jsonl`:

```json
{"ts":"2026-07-08T14:30:00Z","type":"task_started","task_id":"metadata_create_many_files[0]"}
{"ts":"2026-07-08T14:35:02Z","type":"chaos_injected","action":"kill_cache","target":"10.0.0.11"}
{"ts":"2026-07-08T14:42:10Z","type":"assertion_failed","message":"checksum mismatch","artifact":"artifacts/checksum.json"}
```

Log collection policy:

- Successful cases retain stdout, stderr, summary, and key metrics.
- Failed cases collect full logs for the relevant time window.
- Infrastructure failures also collect `dmesg`, disk, network, process, and mount state.
- Chaos cases collect chaos action and recovery records.
- Long-running runs segment logs by task and window.

Metric collection policy:

- Export Prometheus query results as JSON or CSV.
- Keep metric definitions in suite or profile config.
- Do not build a dashboard in the first version.

Example metric definitions:

```yaml
metrics:
  - name: client_ops
    query: rate(dingofs_client_ops_total[1m])
  - name: io_error
    query: increase(dingofs_client_io_errors_total[5m])
```

## Suites

### Smoke Suite

Purpose: verify the environment is testable before running large suites.

Initial cases:

- SSH connectivity.
- Node information collection: OS, kernel, disk, memory, and time sync.
- DingoFS service health.
- client and cache process checks.
- mount state check.
- Single-client create/read/write/delete.
- Multi-client visibility.
- Basic rename/unlink/stat/list.
- Basic error-log scan.

Target runtime: 5-10 minutes.

### Scale Suite

Purpose: validate metadata, small-file, multi-client concurrency, and mixed operation behavior at medium scale.

Initial cases:

- Multi-client small-file creation.
- Large-directory file creation.
- Multi-level directory tree creation.
- Multi-client concurrent stat/list.
- Concurrent rename/unlink.
- Mixed create/read/write/delete.
- Checksum and consistency verification.
- Post-run error-log scan and service health check.

Go workload commands:

```text
fs_workload create
fs_workload mixed
fs_workload verify
fs_workload cleanup
```

### Chaos Suite

Purpose: correlate external fault injection with filesystem behavior and recovery.

Initial cases:

- Kill client during IO.
- Kill cache during IO.
- Restart metadata service during IO.
- Network latency or packet loss during read/write.
- Disk pressure during file creation.
- Recovery followed by data verification.

The framework only provides the chaos adapter and event correlation. It does not implement chaos actions itself.

### Soak Suite

Purpose: run day-level stability tests and detect long-tail reliability issues.

Initial cases:

- Continuous mixed IO for 6-24 hours.
- Periodic service health checks.
- Periodic log scanning.
- Periodic metric sampling.
- Final data consistency verification.
- Detection of core files, panic logs, IO errors, and resource leak indicators.

## MVP Scope

Must implement:

- `dingo-test run`.
- `dingo-test list suites`.
- `dingo-test inspect run <run_id>`.
- `dingo-test resume <run_id>`.
- `dingo-test rerun <run_id> --failed`.
- YAML env/profile/suite loading and validation.
- SSH executor.
- Artifact manager.
- `run.json`, `events.jsonl`, and task JSON files.
- JUnit and Allure report output.
- Log collection adapter.
- DingoFS health, mount, and log adapter.
- External chaos adapter.
- Metrics export adapter.
- Python case API.
- Go workload distribution and result aggregation.
- Smoke Suite.
- Scale Suite with at least:
  - Multi-client small-file creation.
  - Mixed create/read/write/delete.
  - verify and cleanup.
- Chaos Suite with at least one external fault injection case.
- Soak Suite with one configurable long-running mixed IO case.

Deferred:

- Web UI.
- Central database.
- Kubernetes executor.
- Agent executor.
- Permission system.
- Automatic resource capacity scheduling.
- Historical trend analysis.
- Full performance dashboard.

## Acceptance Criteria

- Smoke Suite runs successfully on one real SSH cluster.
- Scale Suite runs on 5-10 clients and executes Go `fs_workload` binaries.
- Go workload JSON output is aggregated into case assertions and reports.
- Chaos Suite invokes an existing external chaos tool and records the fault window in `events.jsonl`.
- Soak Suite runs a configurable long mixed-IO workload and periodically collects health, logs, and metrics.
- Failed tasks collect related node logs, stdout, stderr, environment snapshot, and workload artifacts.
- Each run generates `run.json`, `events.jsonl`, `junit.xml`, `allure-results`, and `summary.md`.
- `resume` or `rerun --failed` can continue from file-based task state.
- Configuration errors fail before execution with clear messages.

## Risks And Mitigations

- Risk: Framework grows into a full platform too early.
  Mitigation: keep the first version CLI-first and file-state based.

- Risk: Cases hardcode cluster details.
  Mitigation: enforce env/profile/suite separation and resource selectors.

- Risk: Large runs produce too much log data.
  Mitigation: collect summaries for successful tasks and full windows only for failures or configured soak intervals.

- Risk: Go workload output becomes inconsistent.
  Mitigation: define stable JSONL event and summary schemas before implementing workload commands.

- Risk: Chaos integration varies by cluster.
  Mitigation: keep chaos behind an external adapter with per-env command configuration.

## Implementation Order

1. Skeleton package and CLI.
2. Config schema and validation.
3. Artifact manager and run state files.
4. SSH executor.
5. Resource inventory and selector.
6. Suite loader and scheduler.
7. Reporters for run JSON, JUnit, and Allure.
8. DingoFS log and health adapters.
9. Python case API.
10. Smoke Suite.
11. Go `fs_workload` create/mixed/verify/cleanup.
12. Scale Suite.
13. Metrics adapter.
14. External chaos adapter and one Chaos Suite case.
15. Soak Suite mixed IO case.
16. Resume and failed-only rerun hardening.
