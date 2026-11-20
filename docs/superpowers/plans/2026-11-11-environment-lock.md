# Environment lock implementation plan

User approved: one active task per independent environment, shared by attached/managed and CI/manual invocation. Online plan also locks. Static validation does not lock.

Architecture: OS advisory flock on a permanent inode in an explicitly shared filesystem directory; separate atomic/fsynced state file records environment, run, task, host, PID, phase and recovery reason. All controllers must use the same directory with working cross-host flock semantics. Never unlink lock files. A crashed owner leaves dirty state; next task refuses until explicit audited recovery. Recovery takes the same flock, validates the previous RunID and requires a reason, so cannot unlock a running task.

- [x] Implement envlock Spec, Acquire, Lease.Close, Status and Recover. Test mutual exclusion, independent IDs, waiting/cancel, crash persistence, recovery and ownership.
- [x] Wire environment.id/lock through config and runner. Require identity and lock directory for configured plan/run (environment variables can supply defaults); direct --mount also requires runtime identity. Lock before online side effects, release only after cleanup/report finalization; failures with uncertain resources quarantine.
- [x] Add CLI waiting/task labels/status/recover, migration docs and active environment configuration IDs.
- [x] Add integration tests, run regression, independent review and document limits.

No live deployment or real environment recovery is authorized by this implementation request. Existing lifecycle and group concurrency semantics remain in force.

Validation (2026-11-11): go test -buildvcs=false ./... passed; go test -race -buildvcs=false ./internal/envlock ./internal/runner ./internal/cli passed; go vet on these three packages passed. Built bin/dingofs-test. Independent review found a final-report error/exit-code issue, corrected before final validation. Cross-process SIGKILL, busy owner, separate environment IDs, waiter cancellation/release, guarded recovery, runtime guard and CLI recovery are covered. No real-cluster or cross-host shared-filesystem acceptance was performed in this change.
