# Suite file naming cleanup

**Goal:** Name active Suite YAML files by test object and purpose, without case counts or historical P0/P1/P2 labels.

**Changes:** Rename seven Managed files, merge `attached/16-p2-cross-host.yaml` into `attached/16-tikv.yaml`, and rename the merged Group/Suite to `cross-node-file-operations`.

**Constraints:** Preserve all Groups, Cases, Profiles, ordering, timeouts and concurrency settings. Keep dated reports and machine artifacts unchanged; update only current references and add a migration table.

**Verification:** Compare normalized YAML before/after, validate all active Suites, regenerate coverage documentation, and run relevant/full tests.

## Progress

- [x] Rename and merge active YAML files.
- [x] Update current code, tests and documentation references.
- [x] Verify semantic equivalence and full test suite.

## Results

- Active inventory reduced from 11 to 10 YAML files; the former cross-host Attached file is now the `cross-node-file-operations` entry in `attached/16-tikv.yaml`.
- Seven Managed renames are byte-identical to the pre-change backup. Existing internal Suite/Group IDs and output paths remain stable.
- The merged Attached document uses the former cross-host file's 120-minute outer timeout because `run.timeout` is document-wide; case-level consistency windows are unchanged.
- `go test ./...`, 30 Python tool tests, coverage generation/check, current CLI build, and validation of all 10 active Suite files passed on 2026-11-12.
