# Batch 01 execution preflight (2026-11-12)

## Decision

`BLOCKED` — do not run `batch-01` and do not start any of the remaining 114 Groups.

The fixed program recorded by `provenance.json` is not available locally or on the cluster-40 execution node. A rebuild from the current workspace does not reproduce the recorded SHA-256, so it must not be substituted or deployed.

## Frozen inputs

- Batch: `docs/40-acceptance-ledger-20261112/batch-01.yaml`
- Batch SHA-256: `1297613f4b4383eb571a474f9a4a4edd67bc7abd3577413a339c926c8a8a67ed`
- Suite: `batch-01`
- Group count: 13
- Environment: `configs/environments/40-dingostore.yaml`
- Environment ID: `cluster40`
- Required program SHA-256: `7c7b4e784fcae67889caed00ed8ffbc4f9730f279993de913d4023674098e0d8`
- Execution concurrency: `jobs: 1`, `group_jobs: 1`
- Stop rule: stop before the next Group after any `FAIL`, `ERROR`, `INCONCLUSIVE`, diagnostic non-green terminal state, or cleanup failure.

## Evidence collected

### Environment lock

Read-only status was queried on `sd-shangdi-ceph40` as the `dingofs` execution user with lock directory `/home/dingofs/dingofs-test/environment-locks`.

- Status: `ready`
- Held: `false`
- Last owner: run `91a174686ae67d56b1288e891493e63f`, task `server-flush40-all`
- Last update: `2026-11-12T03:04:36.861026207Z`

This proves the lock state observed at preflight time only. The eventual online plan and run must acquire the same lock again; this record does not reserve it.

### Program identity

Existing repository binaries do not match the required hash:

- `bin/dingofs-test`: `ab2c9306416f38bf07cb5fbc1cf24b37cffd5da41860501b2d8d1a889928ce1c`
- `bin/dingofs-test-runner-ci-20261111-8140efad2c37`: `8140efad2c37082144ab4dc59bc55a71cdd9d97c5a904649c5eb0299589aa088`

Rebuilding with Go 1.24.2 using the documented command (`go build -buildvcs=false ./cmd/dingofs-test-runner`) produced:

- `/tmp/dingofs-test-acceptance`: `29b55d3e3ca51da704c825f4a713c26b91acbbb08ada9e8d2f12ae705a92d0ff`

A read-only scan of candidate `dingofs-test*` executables under `/home/dingofs/dingofs-test` on the execution node found no file with the required hash. No binary was uploaded or replaced.

### Configuration-only validation

The frozen batch passes offline validation with the current rebuilt program:

```text
VALID (configuration only; environment not probed)
```

No online `plan` was run because it would not be produced by the required fixed program.

### Fault-injection scope review

The crash driver rejects the operation unless all of the following are true:

- the target is a locally tracked client created by this driver;
- both requested and tracked roles are `writer`;
- the Group is `managed` and its work root is absolute;
- the mount is exactly the Group-owned `<work_root>/<instance>/mount` path;
- mount ID, FUSE type, DingoFS source, root and device identity all match the tracked resource;
- PID, process start token and executable identity still match immediately before signalling;
- the platform supports pidfd; there is deliberately no raw-PID fallback;
- `pidfd_send_signal(SIGKILL)` is followed by confirmation that the tracked process exited because of SIGKILL.

Focused tests also cover refusal of untracked IDs, reader targets, invalid mounts/scopes, forged start tokens, changed executables and cancelled requests.

## Required resume gate

Before any online plan or run:

1. Recover the exact fixed executable with SHA-256 `7c7b4e...e0d8`, or intentionally regenerate the ledger/provenance and batch against a newly fixed executable after reviewing why the original artifact was lost.
2. Deploy it to a new isolated execution directory; do not overwrite shared or historical binaries.
3. Verify the hash locally and remotely.
4. Re-query `cluster40` lock status and stop if it is not `ready` and unheld.
5. Run the online plan under the shared lock and save the complete expanded plan, including Groups, Profiles, environment, resources and cleanup intentions.
6. Review that evidence before starting the first Group.

No report synchronization, ledger regeneration, or `batch-02` generation is valid until `batch-01` has actually reached a terminal audited state.
