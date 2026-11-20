# Cross-client naming migration

**Goal:** Replace the ambiguous current term `dual` with names that state the test relationship.

**Naming:** Suite and file names use `cross-client`; writer/reader Group names use `writer-reader`; `cross-node` and `multi-client` retain their existing meanings.

**Scope:** Rename current suite files, Group/Suite IDs, examples, commands, tests and internal variables. Preserve dated validation reports, report artifacts and the historical migration baseline with their original identifiers.

**Compatibility record:** Add an explicit old-to-new migration table. This is a configuration identifier migration, not a runtime alias layer.

**Verification:** Validate formal suite coverage, run the full Go and Python tests, rebuild the CLI, and search current entry points for unexplained `dual` terminology.

## Progress

- [x] Rename public configuration and example identifiers.
- [x] Update code, tests and baseline translation.
- [x] Update current documentation and migration table.
- [x] Run full verification and review remaining terminology.

## Result

- Current file/Suite names use `cross-client`; writer/reader Group names use `writer-reader`.
- The formal suite still contains the same 20 Groups, 10 Suites, case lists, Profiles, run settings and ordering. A structural comparison confirmed that only identifiers changed.
- Historical test data and dated reports retain `dual`; `migration_baseline_test.go` translates those historical identifiers to current names.
- Full Go tests, 30 Python tests, generated suite documentation check, offline validation, and Group/Suite listing checks passed.
