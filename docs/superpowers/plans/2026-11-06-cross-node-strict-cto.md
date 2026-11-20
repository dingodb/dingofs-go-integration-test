# Cross-node Strict CTO Execution Plan

> Execute inline with superpowers:executing-plans. Use existing runner/helper, no production implementation change.

**Goal:** Four mutation scenarios on distinct writer/reader hosts across four cache modes.
**Architecture:** Owned node lifecycle scripts + existing attached SSH runner, identical pinned candidate/tester.
**Tech Stack:** Existing Go CLI, YAML, Python SSH orchestration.
**Spec:** ../specs/2026-11-06-cross-node-strict-cto-design.md

- [x] Read-only host/user/mount/SSH discovery; choose40writer/42reader and cross-host permissions.
- [x] Stage identical candidate/tester in new directories; verify hashes; record shared binaries and preexisting mounts.
- [x] Start no-cache clients, verify flags/source/distinct host IDs, plan4READY, run4 cases, clean owned clients.
- [x] Repeat local-read/remote-shared/writeback with fresh clients and record all outcomes, no retries.
- [x] Verify original mounts/binaries preserved, no owned processes/mounts/ports left; archive sanitized evidence and independent result review.

Ruling: User explicit execution approval persists. Skill deployment presets used for cluster context only; no deploy_env or shared service changes. Existing client binary copied only into dedicated task roots.

Final: Three pre-case preparation failures retained (HTTP row marker/default annotation; YAML aliases), all cleaned, zero executed cases. Final retry3 four configs4READY each,16PASS,4Closed;48 first observations max529151415ns;8clients parameters verified; final8scopes empty and original3+4mounts/shared binaries preserved. No application/product change; previous28source hashes preserved. Full result report docs/40-cross-node-strict-cto-20261106-validation.md.
