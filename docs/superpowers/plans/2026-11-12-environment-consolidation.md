# Environment consolidation implementation plan

> Execute inline using executing-plans. User approved the four-entry plus CI-template design and implementation; no further confirmation needed.

**Goal:** Replace suite-specific environment copies with four resource/permission entries and one CI template.
**Architecture:** Existing YAML loader and explicit environment selection; no inheritance or allocation DSL.
**Tech Stack:** Go, YAML, Python/PyYAML.
**Spec:** User-approved proposal in this conversation, recorded below.

## Approved design and constraints

Keep 40-dingostore.yaml for ordinary suites, 40-dingostore-cache.yaml for cache/joint suites, 40-dingostore-filesystem-admin.yaml for mutable filesystem suites, and 16-tikv-attached.yaml for attached suites. Move CI to templates with runtime rendering. Archive all ten original environments unchanged. Preserve case inventories, profiles, isolation and concurrency defaults. Use cluster40 for the shared lock domain. Do not change historical reports or deploy shared components.

## Tasks

- [x] Archive originals, merge environments preserving pool identities/addresses and client bindings. Common cleanup timeout 5m; retain health/stop/unmount values per operational entry.
- [x] Update suite mapping, acceptance generation and tests; add filesystem-admin coverage mapping missing from old generator. Make CI template render to an explicit private environment; require filesystem/work-root inputs and refuse output overwrite.
- [x] Update current docs and historical links, generate suite coverage, run Go/Python validation and read-only resource probes.
- [x] Independent review and final delivery.

## Review focus

Mutable filesystem permission must remain isolated; shared lock identity must not split; no historical report rewriting; attached helper compatibility must be reported accurately; CI must not run against an old hardcoded filesystem.

## Ledger

Workspace has no Git repository; changes are in place with a pre-edit backup under /tmp/go-auto-env-consolidation-20261112/before. User authorization covers this migration. No service upgrades or test workloads are required for resource inventory probes.

- Completed: all ten original environments archived byte-identically; active root has four YAML files and one CI template in templates/.
- Ruling: pool node IDs are global in the existing loader, so lifecycle/capacity node IDs now carry pool names; binary, IP, port and work roots are unchanged.
- Ruling: retain normal-20 member-tests pool in the general environment because existing ordinary suites reference it; do not force unrelated Suite changes.
- Tests: full Go suite PASS; 30 Python tests PASS; generated suite coverage --check PASS. Prior snapshot expectations account explicitly for approved cleanup15s->5m, leaving every other assertion intact. Unrendered CI template is rejected; rendered baseline/diagnostic/all selections validate.
- Read-only probes: cluster40 ready/unheld and configured ports free; client/cache/CLI executable. Admin control tool is not executable. Node16/17/18 stable helpers and node17/18 old P2 helpers report protocol17 versus controller20. Documented as existing deployment prerequisites; no shared services or remote helpers changed.
- Independent review: no Important/Critical issues. Clarified historical machine-report wording; reviewer could not independently compare excluded report artifacts or run Go from PATH. Parent ran Go via /usr/local/go/bin/go; raw report artifacts were not edited.
- Build: -buildvcs=false required in this non-Git workspace; rebuilt local bin/dingofs-test and preserved previous binary in task backup.
