# Component configuration files

User approved implementation of optional Managed base configuration and read-only configuration evidence for Attached clients and borrowed cache members. No live cluster operations.

- [x] Strict bounded regular-file reader/parser and redacted snapshots; raw bytes never in reports. Snapshot proves disk content only.
- [x] Bounded local/remote read and inspect helper protocol with cancellation and matching helper requirement.
- [x] Add environment.client_base_config and clients.*.base_config for Managed; clients.*.config_file for Attached. Host inventory can provide base_config default. Clean absolute node-local paths. Binding replaces endpoint config fields.
- [x] Add cache_groups.*.member_configs keyed by declared expected endpoint. Each source has config_file and optional host/remote_helper/SSH settings, with host inventory resolution.
- [x] Merge base flags then explicit Profile then owned runtime directory/foreground/port settings; forbid nested flag files and resource-identity overrides. New client.conf only, never edit base. Validate final keys against binary template.
- [x] Record base digest, overridden key names, final redacted configuration in Managed resource evidence (including remote responses). Preserve runtime observed evidence separately.
- [x] Attached resource and plan evidence record disk snapshots; cache Observe records per-member snapshots and fails explicit probe errors. No restart or config modification for borrowed resources.
- [x] Offline schema tests, merging and redaction tests, protocol tests, integration tests, examples and docs. Independent review after integration.

Default no-config behavior remains unchanged. Optional capture is an explicit requirement when configured: missing/unreadable/invalid file blocks instead of silently passing. Config identity in upgrade adapter remains authoritative for upgrades; this feature does not add another restart path. Existing preparation component_id link remains available.

## Verification (2026-11-09)

- Relevant package tests passed: configfile, config, cachegroup, drivers/dingofs, environment, runner, executor.
- Targeted race tests passed for config parsing/snapshots, cache member capture, and config-file transport.
- go vet passed for those packages and cmd/dingofs-test; CLI build passed with -buildvcs=false.
- CLI validate passed for 40-dual-client-modes with 40-dingostore and the named-cache-host/multiple-slot review reproduction.
- Independent review found repeated named-host resolution across client slots; fixed by resolving shared cache sources once before binding. Regression test reproduced failure then passed.
- No live cluster operations performed. Remote helpers require the updated protocol implementation.
