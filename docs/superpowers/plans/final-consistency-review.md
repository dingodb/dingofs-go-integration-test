# Shared observation review

Scope: Task 1 report and shared observation implementation, plus final_consistency.go and the final branch of observeStrictCTO. Production configuration and unfinished direct-case migration excluded. Existing reported tests accepted; not rerun.

Verdict: Core endpoint semantics pass inspection. visibilityProgress uses round start rather than completion, ignores arbitrary intermediate mismatches and early matches, and rejects a mismatching boundary round. Operation errors return immediately. Successful logical duration avoids rejecting RPC latency; observation elapsed values retain real completion times. observeFinalPublication waits before digest/stat/EOF checks and checks all three at the endpoint.

Important findings:

1. Observation evidence is incomplete in append_visibility.go:99, batch_namespace.go:213 and rename_recreate.go:169: records omit PhaseStartedUnixNano and RoundStartedElapsed although these loops correctly call progress.begin. Their artifacts cannot establish that the final round started after the window. Add both fields from the publication start and progress.roundStarted. Root independently identified this in the fresh attached append/truncate artifact.
2. final_consistency.go observeFinalPublication returns failed check errors on endpoint mismatch without ConsistencyError, unlike shared progress and the Task 1 report's stated contract. Failure is still enforced; callers relying on errors.As for consistency classification will see different behavior. Join a ConsistencyError when correct is false, retaining all check results.

No evidence of an early-success or boundary-crossing correctness defect in the inspected common progress and final publication code. Review is limited to inspected paths, not a full audit of unfinished migration or independent live validation.
