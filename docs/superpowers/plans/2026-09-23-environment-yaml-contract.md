# Environment YAML Contract Plan

**Goal:** Move cluster identity, run timeout, test placement, and managed client profile settings into validated YAML.

**Design:** Attached groups may declare the expected mount source/root and a safe relative `test_subdir`. The helper validates and opens the subdirectory beneath the probed mount. `run.timeout` sets the overall deadline unless an explicit CLI timeout overrides it. Managed configurations define named profiles explicitly; the framework continues to generate cache/log paths and forces foreground execution.

## Tasks

- [x] Add failing config tests for expected mount, test subdirectory, run timeout, and explicit managed profiles; reject malformed values.
- [x] Implement config model, timeout precedence, mount identity checks, and profile rendering.
- [x] Add failing helper tests for safe test subdirectories and route the field through runner/helper protocol.
- [x] Update examples and local YAML, plus docs for the new schema.
- [x] Run focused and full Go tests, race detector and vet; build a static helper.
- [x] Deploy and validate node 16 and the 17→18 pair with the updated YAML.

## Verification

- `go test ./...`, `go test -race ./...`, and `go vet ./...` passed on 2026-09-23.
- Static protocol 2 helper SHA-256 `a9d6b0bc903f2615ec56c9ddbb70d1dc0c4906bf911f339210cde2341b67a2fd` verified on controller and nodes 16/17/18.
- Node 16 `plan` returned READY for all three cases; report `/home/sunjj/dingofs-test/16-tikv/results/840c6d6efa55c1e25c8a68157c82521f/report.json` shows all PASS, `timeout=1m0s`, expected mount source, closed groups, and no cleanup errors.
- 17→18 `plan` returned READY; report `/tmp/dingofs-test-17-18-results/42304974c66b69baa32d31b00e2f0946/report.json` shows PASS, `timeout=1m0s`, expected mount source, closed group, and no cleanup errors.
- After setting `test_subdir: dingofs-test-qa`, 17→18 `plan` again returned READY and 20 serial real runs all passed. See [docs/16-tikv-cross-node-20-round-summary.json](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/16-tikv-cross-node-20-round-summary.json); the maximum convergence time was 18.035ms for v1, 128.804ms for v2, and 835.786ms for deletion. All groups closed with no cleanup errors, and no instance directory remained beneath the dedicated subdirectory.
