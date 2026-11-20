# Managed Cache Group and Client Lifecycle — 10 Normal Cases

## Intent

Add ten normal-operation end-to-end cases that connect an exclusively managed cache group to managed DingoFS clients. The batch proves that cache-member creation, runtime group-name binding, client mounting, remote-cache data paths, normal remounts, namespace mutations, and bounded cleanup work as one lifecycle.

The reference suite's `remote_cache_e2e`, cache mount, writeback mount, and verified read/write templates motivate this batch. Existing `cache.*` cases already cover many isolated path-counter combinations, so the new value is joint ownership and lifecycle evidence rather than duplicating those handlers under new names.

## Scope and case IDs

1. `cache.joint_remote_fill_write_read`
2. `cache.joint_remote_lazy_fill_read`
3. `cache.joint_remote_repeated_hit`
4. `cache.joint_remote_direct_read`
5. `cache.joint_remote_remount_persistence`
6. `cache.joint_remote_writeback_flush`
7. `cache.joint_remote_overwrite_refresh`
8. `cache.joint_remote_truncate_refresh`
9. `cache.joint_remote_rename_visibility`
10. `cache.joint_remote_delete_recreate`

All cases use normal starts, reads, writes, namespace operations, graceful client remount/unmount, and framework cleanup. They do not stop, kill, isolate, resize, or otherwise fault a cache member.

## Goals

- Create one exclusive cache group with `member1` initially online.
- Bind the generated cache group name into the client profile before mount.
- Prove the mounted client and cache evidence reference the same owned group.
- Verify deterministic content, length, operation byte counts, and cleanup.
- Use bounded cache counters to distinguish write fill, lazy read fill, repeated hit, remote stage, and direct remote read when the selected case requires path attribution.
- Verify normal remount persistence and common overwrite, truncate, rename, and delete/recreate transitions without stale cached content.
- Preserve cache session evidence in reports and release the cache group only after client cleanup is confirmed safe.

## Non-goals and anti-goals

- No cache-member outage, SIGKILL/SIGTERM, network partition, lock/unlock, recovery, or degraded-read behavior.
- No arbitrary cache group supplied by a case definition; the group must be session-owned.
- No claim that client counters alone prove cache-server backend behavior.
- No duplicate cases that merely change file size without changing the behavioral oracle.
- No PASS when required counters reset, identities change, background traffic prevents attribution, or direct I/O is unsupported; those results remain inconclusive.
- No cleanup of a cache session when client cleanup is unverified.

## Approaches considered

### Extend the existing single-client cache matrix

This is inexpensive and reuses mature counter evaluators, but most reference smoke behavior is already covered by `cache.remote_read`, fill true/false, local-stage, and writeback cases. It would create substantial duplicate coverage.

### Managed cache group plus complete client lifecycle — selected

The runner already has a joint-cache boundary: it creates the isolated group, binds its generated name into client profiles, starts initially-online members, and retains ownership if client cleanup is unsafe. Building on this boundary covers the largest current gap and keeps resource ownership explicit.

### Dual-client cache visibility first

Cross-mount visibility is valuable but overlaps existing filesystem consistency suites unless every assertion also carries strong cache-path evidence. It is deferred until the single-client joint lifecycle is stable.

## Architecture

### Resource contract

Each group declares exactly one isolated cache resource with group scope, one `member1`, and `initial_online: [member1]`. Each case requires a managed client and capabilities `cache.observe`, `cache.member.observe`, and `cache.member.control`.

Configuration validation requires:

- a managed client group;
- exactly one isolated cache resource;
- group-scoped ownership;
- the required member initially online;
- a cache profile compatible with the case oracle;
- no remote privileged fixture requirement.

The generated group name remains runner-owned. Definitions and parameters cannot provide or override it.

Before adding handlers, extend the managed resource evidence with a non-secret rendered `CacheGroup` value. The runner compares it with `CacheControl.Evidence().GroupName` before any case mutation and retains the comparison in the report. This proves actual rendered binding rather than only runner intent.

Profile compatibility is validated through a typed joint-cache profile contract shared by all ten cases, not case-ID conditionals. It admits the selected remote-only CTO, remote lazy-fill, and remote writeback profiles while rejecting local-only, empty-group, or incompatible combinations.

### Required runner foundations

The current runner needs four explicit foundations before the cases are implementable:

- add a single-client graceful-remount lifecycle that injects a replacement `Client` and `CacheClient`, preserves the same effective profile and generated cache group, and requires a changed mount identity;
- allow `client.remount` for the single-client joint lifecycle while retaining existing multi-client constraints;
- inject typed metadata and mutation interfaces into single-client contexts so truncate and rename do not fall back to shell operations;
- allow the typed remote-writeback joint profile and prove client shutdown/flush completes before cache-session release; unsafe cleanup quarantines and retains the session.

Report attachment becomes evidence-presence based instead of using hard-coded case-ID allowlists, so populated cache-path, write-placement, object-bypass, remount, and group-binding evidence cannot be silently omitted.

### Shared handler phases

Every handler follows a common skeleton:

1. validate client, cache observer, cache controller, evidence slots, and checks;
2. wait for `member1` online and confirm the owned group identity is nonempty;
3. sample the required bounded counters;
4. perform deterministic data or namespace operations;
5. verify exact bytes, length, content, and the case-specific cache-path transition;
6. delete all case-owned data and verify absence.

Shared helpers generate payload versions and evaluate counters. They must not execute shell commands or accept arbitrary metric names.

### Case oracles

`joint_remote_fill_write_read` uses remote-only CTO with fill enabled. The write must increase remote cache-fill bytes without local cache/stage growth; the subsequent direct read must return exact content through the remote-cache path.

`joint_remote_lazy_fill_read` uses fill disabled. The write must not populate remote cache or stage. Both direct reads require positive remote load, zero local load, and zero client object get, matching the reference verify contract. Neither a first-read client miss nor server-side population is inferred from these counters.

`joint_remote_repeated_hit` performs three bounded reads after warmup. All contents must match and each attributable window must remain a remote-cache hit without local load or counter reset.

`joint_remote_direct_read` writes an exact `1MiB+1` deterministic payload, crossing the declared 1 MiB test boundary, and verifies a direct read's exact content and remote path. Unsupported direct I/O is inconclusive.

`joint_remote_remount_persistence` writes and fills remote cache, performs a graceful managed remount with the same profile and owned group binding, requires the mount identity to change, then verifies exact content and remote-cache access.

`joint_remote_writeback_flush` uses remote writeback. The write must use remote stage and bypass direct client object writes; after graceful remount, the file must be complete and readable without stale stage data.

`joint_remote_overwrite_refresh` writes version 1, warms it, fully overwrites with version 2 of the same length, and requires all subsequent reads to return only version 2 with a valid remote path.

`joint_remote_truncate_refresh` warms deterministic version 1, truncates it to an exact smaller length, and expects `version1[:newLength]`, EOF at the new boundary, and no stale suffix through the remote path. It does not write a second payload, keeping the oracle specific to truncate invalidation.

`joint_remote_rename_visibility` warms a source path, renames it normally, verifies the old path is absent and the destination returns exact content through a valid remote path, then deletes the destination.

`joint_remote_delete_recreate` warms version 1, deletes the path, recreates the same name with version 2, and proves no version-1 data or length is returned.

### Evidence and result semantics

Reports retain:

- cache session ID, generated group name, member identity and online observations;
- client mount identity before and after remount where relevant;
- normalized cache-path, write-placement, and object-bypass evidence;
- exact operation results and check ledger entries;
- cleanup/quarantine evidence.

Content or state mismatches are FAIL. Missing required metrics, counter resets, identity changes, background noise, or unsupported direct reads are INCONCLUSIVE. Transport, orchestration, or cleanup failures are ERROR. Missing declared capabilities are UNSUPPORTED before mutation.

## Definitions and suite

Add ten YAML definitions under `internal/cases/definitions/cache/`, one explicit runner policy per ID, and a dedicated managed suite with one group per case. Every registration requires `cache.observe`, `cache.member.observe`, and `cache.member.control`, plus `member1`; the remount and writeback-flush cases additionally require `client.remount`. Groups use compatible profiles selected from the existing cache-mode profile inventory. Every joint case uses the single deterministic `cacheLifecycleExclusive` policy because it owns a cache session; lifecycle mechanics do not introduce a second effective policy.

The suite uses a local isolated cache pool but does not require `cache.disk-fixture`. Generated catalog and suite coverage are updated deterministically.

## Testing

### Reference verify contracts

Use `testcases/client_test_cases/verify_client/cache/mode/` in the reference integration project as the primary verification source, rather than smoke checks alone:

- `remote_only_fill_true_cto.yaml`: write requires object put and remote cache fill, zero remote stage and local stage/cache; wait for cache-node used_bytes growth (the reference uses >10MB for a 50MiB payload); direct read requires remote load, 100% client-visible remote hit, zero client object get and local load.
- `remote_only_fill_false_cto.yaml`: write requires object put and zero remote cache/stage fill; both reads require remote load, zero local load and zero client object get. It does NOT assert a client-visible miss on the first read. Replace the earlier lazy-fill first-miss requirement with this contract unless independent server evidence supports a stronger assertion.
- `remote_only_fill_true_writeback.yaml`: write requires remote stage growth and zero local stage/cache; reads require remote load, zero local load and zero client object get.

Preserve checksum/content checks in all phases. Scale usage-growth expectations to payload size; do not copy a 10MB threshold into a 64KiB case. Distinguish client object_get=0 from cache-server backend reads: the former does not prove the latter absent. Record client hit evidence and server usage evidence separately; server disk-hit/backend attribution needs additional verified metrics and must not be inferred from usage growth.

- Handler fixtures cover success and wrong-content, wrong-length, missing member, wrong group identity, counter reset/noise, stale overwrite/truncate/rename/recreate results, and remount identity failures.
- Configuration tests reject borrowed resources, case-scoped resources, empty `initial_online`, incompatible profiles, arbitrary group names, and missing capabilities.
- Runner tests prove cache preparation precedes client mount, generated group binding reaches every relevant profile, client cleanup precedes cache release, and unsafe client cleanup retains the cache session.
- Runner foundation tests prove single-client remount replaces client/cache interfaces, changes mount identity, preserves profile and cache group, and injects typed truncate/rename interfaces.
- Selection tests assert exactly ten group/case pairs and exact profile/capability/resource contracts.
- Full repository tests and generated-document checks are required before completion. Live PASS is reported only from archived cluster reports.

## Constraints and builder calls

- Reuse existing `cachepath` parsers/evaluators; add only typed evaluators needed for mutation transitions.
- Prefer shared internal helpers while keeping ten independently registered handlers and definition contracts.
- Use deterministic payloads and bounded sizes; default to 64 KiB except the direct-read boundary case.
- Preserve concurrent unrelated workspace changes and do not fold `cache.member_outage_read` fixes into this batch.
- The current workspace has no usable Git repository, so retain RED/GREEN command evidence instead of claiming commits.
