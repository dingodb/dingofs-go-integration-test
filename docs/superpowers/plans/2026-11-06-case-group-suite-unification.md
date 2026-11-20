# Case / Group / Suite unification implementation plan

**Goal:** Implement the user-approved breaking migration: Case names for tests, Group for client configurations, Suite for ordered groups; one version 3 run schema and no compatibility aliases.

**Architecture:** Decode a typed unified document, resolve inline/external environment and profiles, validate and expand groups directly into GroupSpec. Keep existing operation, lifecycle and cache safety checks. Preserve historical evidence and cache-group names.

**Tech stack:** Go 1.24, yaml.v3.

**Spec:** Approved conversation design and its review. CLI requires exactly one --group/--suite with --config; --mount remains smoke. Group cases are all required; case sets precede direct cases, duplicate cases fail. Suite output overrides run.output. Only suite success sets suite_complete. Runtime config version 3; report schema 2. Environment/profile/case definition versions retain their separate meanings.

## Tasks
- [x] 1. Capture active effective-config baseline and test baseline. Add failing unified-schema tests.
- [x] 2. Replace multi-format parsing with direct typed schema and selection. Migrate active YAML; preserve parameter/coverage/order equivalence.
- [x] 3. Unify Case names, CLI/API selection, plan/report fields, tests and local helper execution fixtures.
- [x] 4. Update current documentation and generated catalog, run full tests/build/vet and review changes.

## Review focus
- Attached cross-host identity/permissions and Managed profile/port constraints remain enforced.
- Missing/duplicate/unknown groups, cases, profiles, ambiguous selections, old formats are rejected.
- Inline/external input collisions and path traversal are rejected.
- Report selection scope and required coverage match execution, including startup failure.
- Active migration preserves effective parameters, ordered cases, required coverage and suite output.

## Progress and rulings
- Snapshot saved in /tmp/go-auto-group-unification-baseline. Working directory has no usable git metadata; edit in place and compare snapshot, no commits/worktree possible.
- Historical docs/reports and configs/.legacy are immutable evidence. Current docs will identify them as historical unsupported input.
- No cluster execution is needed for this configuration and naming migration.

- Tasks 1–3 implemented; initial new-schema test failed against the old decoder as expected, then core tests passed. Snapshot equality verifies all preexisting active groups and suites.
- Concurrent user work added crash diagnostic cases and OBSERVED status; preserve them. Two diagnostic ports were moved from 11505/11506 to 11605/11606 because existing cross-suite validation caught collisions.
- User assigned TestDiagnosticCleanupFailureCannotRemainObserved to the other task; do not modify its status handling.
- Ruling: docs/go.mod isolates immutable historical Go snippets from the active module's ./... build. Archived config-check.go imports a removed API; rewriting archival source would corrupt evidence, and keeping an obsolete runtime API would contradict the approved scope.
- Ruling: the old generated scenario-catalog.md remains a historical snapshot for old design links; current generator, README and case guide use case-catalog.md only.

## Final verification
- Full active-module `go test ./... -count=1` passed; log: `/tmp/go-auto-group-full-tests.log`. Local TCP tests required sandbox escalation; no remote cluster execution occurred.
- The only active source change during the final run was concurrent work in `internal/config/crash_diagnostics_test.go`; a fresh `go test ./internal/config -count=1` passed afterward.
- `go vet ./...`, CLI build and generated case catalog `--check` passed. The current registry contains 44 cases, including the two concurrently added diagnostic cases.
- Independent review caught yaml.v3 truncating fractional integer values. Regression tests demonstrated the defect, strict integer-scalar validation fixed it, and follow-up review found no remaining important issues.
- Effective-config snapshots cover the 37 preexisting groups and 13 original selections; active selection rules intentionally require explicit group/suite names. Historical files and unrelated workspace changes remain preserved.
