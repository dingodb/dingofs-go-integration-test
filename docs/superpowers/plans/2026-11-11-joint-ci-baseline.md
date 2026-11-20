# Joint cache CI baseline

User authorized unattended execution after a one-hour delay; delay completed 2026-11-11 12:01:14 UTC.

- [x] Freeze source inputs; run full Go regression, relevant race checks and tool tests; build exact artifact.
- [x] Execute cluster40 plan and all 12 joint cases with existing dedicated filesystem, owned cache and managed clients; preserve all failures and audit cleanup/environment lock.
- [x] Publish reproducible CI configuration/entry, source and binary hashes, local logs and live evidence.

Rulings:
- No usable Git repository exists; use a hashed source snapshot under /tmp and archive it. Do not depend on mutable workspace while testing/building.
- Execute all ten joint_remote cases plus both outage cases. writeback_flush deliberately returns INCONCLUSIVE without upload-completion evidence; never relabel it PASS. Keep it as a separate diagnostic from the mandatory baseline if the other cases pass.
- Do not alter shared deployments, historic filesystem mounts or shared cache members. Use cluster40 environment lock, dedicated ports/directories and the existing acceptance filesystem.
- No automatic retry of test failures, no lock recovery without resource audit, no weakened content/path checks.

- CI aggregation lives in configs/ci, outside the formal scenario catalog: it reuses existing cases with dedicated acceptance endpoints and must not alter formal catalog counts or fixed production slot-port assumptions. Initial regression caught incorrect placement under configs/suites; move the aggregation and validate its 12-case coverage explicitly.

- Local final full regression passes. Broad race selection included an unrelated 64 MiB chunk-matrix timing test which failed 1s budget at 1.27s; all content checks passed, no DATA RACE reported. Joint-only race and full envlock race pass; preserve broad failure.
- First live plan passed; run rejected CLI --output with --config before executing cases. CI script now writes output into copied YAML, saves original suite.input.yaml, and preserves attempt 1 before attempt 2.

- Full live attempt b267ff9d25f22abb5551c4cd5bf405f9 failed: HTML disk-usage response and invalid MountID-change assumption; owned client/cache quarantined and later safely recovered using exact process identity/journals. External business FS10000 mounts changed independently; no business resources touched.
- Fixed HTTP text negotiation and single-remount identity validation with red/green tests. Functional chunk-matrix fixture uses allowed 10s window under race; production/read-content assertions unchanged. Remount integration fixture now supplies PID and replacement mount paths.
- All initial failures and audited recovery retained. New binary SHA256 8140efad2c37082144ab4dc59bc55a71cdd9d97c5a904649c5eb0299589aa088, staged in separate remote directory.

## Final outcome

Final all run 464c2568502b2ddaa5a0d0f518c433c8: 11 baseline PASS, writeback_flush INCONCLUSIVE (missing backend completion evidence), exit 3, suite_complete=false. All 12 groups Closed, no cleanup errors, inventories identical, process/mount/ports empty, lock ready. Final full Go regression and scoped race checks pass; complete envlock race and 22 Python tests pass. See ../../40-joint-ci-baseline-20261111-validation.md.
