# Pilot follow-up implementation plan

Goal: separate directory convergence timing from final content validation, retain all integrity checks, and narrow client startup waits.

Approved scope: user confirmed the preceding diagnosis and proposed handling. Implement inline. Git metadata is unavailable in this workspace; preserve originals in /tmp and do not claim a commit.

Design: after writer completion, poll exact directory names using the existing 200ms stability tracker and 10s first-match window. Only after successful namespace convergence, re-stat and read every published file once, with the existing overall context deadline. Record the directory first-match elapsed independently. Content failures still fail. Update the case description SHA to distinguish changed timing semantics; YAML version remains schema version 1.

- [x] Add regression coverage: slow valid full-content validation does not consume namespace window; late/missing names fail; corrupt final content still fails.
- [x] Observe failing tests, implement minimal scan change, update definition, run case tests and full Go suite.
- [x] Build isolated binary, verify reader dentry-off metadata control on 40-dingofs with unchanged health timeout and original baseline preserved.
- [x] Gather startup wait evidence without changing shared client or MDS settings; report unresolved causes honestly.
- [x] Review change and evidence, then run six-round control only when prerequisite checks pass.

## Execution evidence and rulings

- Namespace timing tests reproduced slow-audit failure, completion-overlap failure, deadline false-pass and discarded duplicate listing; all pass after fixes. Full Go suite passed before health isolation change, and is rerunning after it.
- Root-cause scope expanded by concrete remote failure: simultaneous Group health helpers used identical RunID/health-reader directories. Added actual exclusive POSIX namespace creation regression (failed EEXIST before fix); use health-SessionID-role thereafter. Remote Managed calls the same Ready implementation.
- Client startup sampler captured 13 io_uring_register waits across 9 threads in __gup_longterm_locked. Use an isolated 32 MiB/shard base configuration as a mitigation experiment, not a product fix; no shared client/MDS modifications.
- First small-pool control attempt passed serial round 1 and parallel round 1, then stopped on the health namespace collision in parallel round 2. Preserve all original reports. Restart six rounds in a fresh output directory with the isolation fix.
- Independent review completed for timing and health namespace fixes; no remaining blockers.

Final evidence: full Go suite passed after health isolation fix; six fresh control runs completed, 36 PASS, 24 client startups 0.238–18.212s, no cleanup residue. Serial/parallel median 114.36/80.97s; speedup 1.412 only for the documented control.
