# One environment per cluster implementation plan

> Execute inline with executing-plans; user approved the unified inventory and explicit per-run filesystem-control authorization. No repeated approval needed.

**Goal:** One maintained environment per cluster; Suite/Group selects resources.
**Architecture:** Merge existing inventories, preserve existing pool selection and scheduler; require --allow-filesystem-control for selected control.* capabilities at runner entry, before locks/probes or mutation. YAML records tool location, never substitutes for per-run permission.
**Tech Stack:** Go, YAML, Python.
**Spec:** Approved conversation: 40-dingostore.yaml + 16-tikv.yaml; no split by ordinary/cache/admin; CI rendered environments are run artifacts.

## Constraints and review focus

Preserve borrowed vs owned resources, cache pool identities and ports, case inventory and scheduling protection. Legacy mutable_test_filesystem must not bypass authorization. Authorization applies to all selected candidates; ordinary cases must not initialize the control tool. Keep shared lock identity. Archive prior four-entry configuration; no remote deployment or workload needed for this migration.

## Tasks

- [x] Tests RED: control inventory without authority, legacy true refused at runtime, explicit authorization and candidate consistency, CLI rejects invalid/duplicate flag usage.
- [x] Implement explicit runner/CLI authorization and evidence, merge inventory, rename attached entry, move CI template out of daily environment directory.
- [x] Update suite/acceptance mappings, tests, docs; full Go/Python checks, generated docs, build binary and CLI smoke checks.
- [x] Independent review; archive and delivery evidence.

## Ledger

No Git repository; pre-edit snapshot in /tmp/go-auto-single-environment-20261112/before. Continue inline. The prior proposal confused capability inventory with permission boundaries; this revision removes that file-level separation.

- Completed: only two active environment YAML files; all prior four entries plus CI template archived byte-identically. All cache pool definitions preserved exactly, 16 environment byte-identical after rename.
- Ruling: unified client root is the regular /work; common health/unmount/stop/cleanup budgets are existing joint 60s/10s/30s/5m, avoiding a reduction in joint cleanup budget. No case timeout/assertion/concurrency changes.
- Ruling: existing inode/semantics subdir scenarios intentionally overlap in two cases; their old environment differences previously hid duplication. Preserve both suites and allow only these exact pairs in the inventory test.
- Permission gate verified RED/GREEN for legacy bypass and ordinary tool leakage. Additional checks cover explicit grant, candidate propagation, missing tool, CLI duplicate/mount arguments and plan/run refusal before resource preparation.
- Verification: full Go suite PASS; 30 Python tests PASS; targeted runner race PASS; generated suite docs --check PASS. Built CLI rejects unapproved management plan/run; all four managed workload types and rendered CI validate against current inputs.
- Independent review: no Important/Critical findings. No remote workloads or deployments in this revision; previously documented protocol17/20 and missing admin tool prerequisites remain.
- Rebuilt bin/dingofs-test; previous binary and source backup retained under /tmp/go-auto-single-environment-20261112. Evidence in docs/single-environment-20261112.
