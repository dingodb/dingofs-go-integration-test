# Group resource slots and parallel execution

> Implementation uses subagent-driven-development for configuration and a focused reviewer; runner integration is performed inline.

Goal: execute independent Groups concurrently using leased client slots; preserve existing serial configurations and per-case safety rules.

Approved direction: user confirmed client resource management + multi-Group parallelism, with jobs=1 by default. No deployment changes or invented production clients.

Architecture: environment client_slots maps slot names to role -> client binding. Group client_slots lists eligible slots; clients retains role/profile requirements without physical bindings. Loader validates each candidate through existing endpoint/profile checks and exposes Config.GroupCandidates map[string][]GroupSpec; GroupSpec.SlotID records assignment. Fixed bindings remain one candidate. Scheduler leases conflict keys until cleanup completes, quarantines affected keys after uncertain cleanup, and merges private group reports in selection order. Attached probes run for the selected candidate before preparation. Config.GroupJobs defaults 1, bounded 1..4; jobs remains 1..4.

Safety: slot IDs, physical client IDs, host/port and work-root/mount scopes conflict; shared distributed cache groups serialize conservatively. Unreviewed group case effects and strict timing contracts use a global barrier initially. Safe reviewed data operations and client-local lifecycle cases may run on independent slots. No cross-process/distributed lease is claimed. Different SSH aliases cannot be assumed independent: concurrent managed candidates on different endpoint labels serialize conservatively unless identities can be proven. Attached physical identities augment lease keys. Cancellation drains running groups before reporting. Output has deterministic group/case order, assignment, queue/run durations and peak group concurrency.

- [x] Configuration + validation tests: slots, candidates, strict unknown keys, mixed modes, selection, invalid overlap/role/profile/ports, legacy compatibility.
- [x] Scheduler tests first: real overlap, capacity, slot reuse, resource conflicts, barrier, quarantine, cancellation, deterministic ordering.
- [x] Extract single Group execution with private report; integrate scheduler, probes, lifecycle and final aggregation.
- [x] Document configuration with runnable-shape examples using placeholders, update plan/report output and README; keep formal resources intact.
- [x] Run targeted/race tests, full tests and build; fresh review and address findings.

Review focus: shared clients hidden behind different slots, cancellation while resources active, residual preparation without resource handles, capability differences between candidates, report races and lost SKIPs. Repository has no usable Git metadata, so changes are made in current workspace and no commit is attempted.

Rulings and implementation evidence:
- User approval above covers the resource-slot + group parallel direction; no additional permission requested for routine implementation choices.
- Managed work-root and port claims ignore SSH labels conservatively. Explicitly different roots/ports are needed for independent slots; no unverifiable host alias distinction is used.
- Attached inventory is fully probed before dispatch and identities rechecked under lease. Unavailable alternate inventory aborts preflight (documented initial availability boundary).
- Separate versioned cross-Group audit permits 17 bounded-convergence namespace handlers without changing intra-Group Unknown policies; reviewer verified scoped paths/no global side effects. Strict close-to-open remains exclusive.
- First integration RED: independent preparations did not overlap. GREEN: true parallel preparations and ordered reports; slot reuse/quarantine tests also pass with race checking.
- Existing remote-primary integration assertion updated from 3 to 4 helper starts to account for scheduling identity probe plus under-lease recheck.

Final verification:
- `go test ./... -count=1`: all packages pass except two pre-existing POSIX local TCP fixture tests prohibited by sandbox (`TestClearLocalCacheViaAPIRestoresFlagsAndConfirmsZero`, `TestClearLocalCacheViaAPIRejectsMissingUsageAndRestoresFlags`: socket operation not permitted). Executor integration package passes; cases package passes.
- `go test -race ./internal/config ./internal/environment ./internal/runner ./internal/report`: passes.
- `go test -race ./internal/executor -run 'TestManagedGroupsRunInParallel|Test.*Slot|TestAttachedRemotePrimary' -count=3`: passes.
- `go vet ./...`, CLI build with `-buildvcs=false`, generated suite coverage `--check`, example CLI configuration validation: pass.
- Fresh reviewer found no remaining important gap after attached identity correction and the independent group-policy audit. No real cluster deployment, remote mutations, or timing benchmark performed. Formal resource inventories and suite jobs remain unchanged.
