# Configuration

Each run combines a suite, an environment, and a profile:

```bash
dingo-test run --suite smoke --env example --profile smoke
```

The command above loads:

- `suites/smoke/suite.yaml`
- `envs/example.yaml`
- `profiles/smoke.yaml`

## Environment Files

Environment files live in `envs/` and describe target clusters, nodes, paths,
SSH settings, and external tools.

Required top-level fields:

- `name`: environment name.
- `ssh`: default SSH connection settings for `--executor ssh`.
- `clusters`: one or more DingoFS clusters.

`ssh` fields:

- `user`: SSH user. A `user/password` value is accepted for password-based
  test environments.
- `key_file`: optional private key path.
- `timeout_sec`: SSH connection timeout.

Each cluster defines:

- `name`: cluster name.
- `mds_addr`: optional DingoFS MDS address.
- `nodes`: one or more target nodes.

Each node defines:

- `host`: SSH host or local target name.
- `roles`: node roles such as `client` and `cache`.
- `labels`: optional scheduling labels.
- `paths.mount`: mounted DingoFS path.
- `paths.workdir`: remote work directory for workload binaries and data.
- `paths.logs`: remote log path.

Optional `tools` entries configure external integrations. For example, the
`chaos` tool can provide a command used by chaos scenarios.

## Profile Files

Profile files live in `profiles/` and define run-level behavior.

Supported fields:

- `concurrency.global`: intended maximum number of concurrent tasks.
- `concurrency.per_host`: intended per-host concurrency limit.
- `timeouts.case_sec`: timeout for a full case or workload step.
- `timeouts.command_sec`: timeout for a single shell command.
- `timeouts.collect_sec`: timeout for artifact collection.
- `retry.max_attempts`: intended retry count.
- `retry.retry_on`: failure categories eligible for retry.
- `failure_policy.fail_fast`: intended stop-on-first-failure behavior.
- `failure_policy.skip_dependents`: intended dependent-task skip behavior.
- `failure_policy.preserve_on_failure`: keep remote artifacts after failure.
- `collection.logs`: collect logs after runs.
- `collection.metrics`: collect metrics after runs.
- `collection.dmesg`: collect kernel logs after runs.
- `collection.service_health`: collect service health after runs.

Concurrency, retry, failure policy, and collection fields are part of the
configuration contract. Some of these controls are currently parsed before the
runner implements the full behavior.

## Suite Files

Suite files live in `suites/<suite>/suite.yaml`.

Required fields:

- `name`: suite name.
- `cases`: inline case list, or `includes` pointing to YAML files containing
  `cases`.

Each case must define:

- `id`: unique task and case identifier.
- `resources.roles`: roles required for selected nodes.
- `resources.count`: number of nodes to select.

A case can be implemented either as a Python function:

```yaml
- id: smoke_basic
  module: suites.smoke.cases.basic
  function: run
```

Or as scenario steps:

```yaml
- id: example_shell
  resources:
    roles: [client]
    count: 1
  steps:
    - name: check mount
      shell: "mountpoint -q {{ mount }}"
  assertions:
    - exit_code_zero
```

Supported scenario step actions:

- `shell`: run a shell command.
- `workload`: run a workload binary command.
- `chaos`: run an external chaos action.

## Precheck

Before running against a real cluster, verify the environment:

```bash
dingo-test precheck --env env_40_dingofs_non_rdma_tmp --executor ssh
```

The precheck validates mount points and expected client/cache processes based
on node roles.
