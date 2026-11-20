# Registered client requirements

Approved scope: move fixed client roles into Go registrations beside handlers; preserve actual resource identity checks, lifecycle capabilities, Group physical topology and case documentation visibility. No generic topology language.

Go Registration has Handler and ExecutionRequirements. ExecutionRequirements has Clients ClientRequirements and Capabilities []string. ClientRequirements has Mode ClientMode (NoClients, SingleClient, WriterReader, WriterReaders), MinReaders int (only variable multi-reader mode), IndependentMounts bool and SameFilesystem bool. ExecutionRequirements.RequiredRoles() returns minimum roles. ClientRequirements.BindRoles([]string) ([]string,error) binds explicit client, writer/reader, or writer plus all contiguous Group reader roles, rejects unrelated roles for multi-reader binding. Case.Execution holds cloned requirements; remove Dual/Multi. Registration constructors singleRegistration/pairRegistration/readersRegistration/cacheRegistration declare immutable constraints and required capabilities.

YAML removes roles and fixed requirements.capabilities/same_filesystem; requirements.operations, consistency_contracts and cache_members retained. CLI exposes registered execution requirements in human/JSON views; YAML output remains source schema. Report records execution contract optionally for new runs, legacy snapshots remain readable. Missing-role capability matching uses Case.Execution. Prepared identities must retain existing mount/root/filesystem/cross-host checks. Group still owns actual endpoint/profile selection.

Tasks:
- [x] Registration model, schema migration and explicit catalog validation, tests.
- [x] YAML migration, CLI/catalog presentation and documentation.
- [x] Runtime matching, binding and preflight preserving lifecycle safety; tests.
- [x] Cross-package tests migration, independent review, full Go suite and generated docs.

Review: original 53 definitions compared against registered modes/capabilities. Group cross-host permissions remain group-scoped; per-case binding checks independent mounts and same filesystem without requiring a selected pair to span hosts. Regression reproduced then fixed. Registered execution requirements are captured in optional report snapshots; historical reports remain readable. Existing group preparation and lifecycle isolation preserved.

Validation: final `go test ./...` passed (cases 204.414s, executor 119.792s, runner 0.710s). Log: /tmp/go-auto-client-contract-final.log. CLI validates 53 definitions; generated catalog --check passed. Dedicated tests cover invalid execution registrations, missing/extra roles, alias isolation, same-mount/wrong-filesystem rejection, group-scoped cross-host permissions, snapshot requirements and legacy YAML rejection. No live cluster operations.
