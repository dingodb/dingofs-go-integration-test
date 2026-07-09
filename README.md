# dingofs-scale-test

DingoFS scale test framework and scenario suites. The project provides a
CLI-first test runner for smoke, scale, chaos, and soak scenarios against
DingoFS environments.

## Repository Layout

- `dingofs_scale_test/`: Python package for configuration loading, scheduling,
  execution, reporting, and resource selection.
- `suites/`: test suite definitions and scenario cases.
- `envs/`: environment inventory files, including nodes, roles, SSH settings,
  paths, and DingoFS addresses.
- `profiles/`: run profiles such as smoke, nightly, and soak.
- `workloads/`: workload source code used by scale scenarios.
- `tools/`: helper scripts for environment checks and operations.
- `tests/`: unit tests for the framework.
- `runs/`: generated run artifacts. This directory is ignored by Git.

## Requirements

- Python 3.10 or newer
- Go, when rebuilding workload binaries under `workloads/`
- SSH access to target nodes when using `--executor ssh`

Install the package in editable mode with test dependencies:

```bash
python3 -m pip install -e ".[test]"
```

## Quick Start

List available suites:

```bash
dingo-test list
```

Run the local smoke suite with the example environment:

```bash
dingo-test run --suite smoke --env example --profile smoke
```

Run a scale suite against a configured DingoFS environment:

```bash
dingo-test run --suite scale --env env_40_dingofs_non_rdma_tmp --profile smoke --executor ssh
```

Inspect or resume a previous run:

```bash
dingo-test inspect <run-id>
dingo-test resume <run-id>
dingo-test rerun <run-id> --failed
```

Check whether a real environment is ready for SSH-based runs:

```bash
dingo-test precheck --env env_40_dingofs_non_rdma_tmp --executor ssh
```

Run artifacts are written under `runs/<run-id>/`, including task state,
events, reports, and command output.

## Configuration Model

A run combines three inputs:

- Suite: `suites/<suite>/suite.yaml` selects test cases and tasks.
- Environment: `envs/<env>.yaml` describes clusters, nodes, roles, paths, and
  tool commands.
- Profile: `profiles/<profile>.yaml` defines run-level options such as
  concurrency and timeouts.

Use `envs/example.yaml` and `profiles/smoke.yaml` as starting points for a new
environment. See `docs/configuration.md` for the supported fields.

## Development

Run the test suite before submitting changes:

```bash
pytest
```

Generated output, logs, Python caches, pytest caches, and built workload
binaries are ignored by Git. Keep committed changes focused on source code,
suite definitions, environment templates, profiles, tests, and documentation.
