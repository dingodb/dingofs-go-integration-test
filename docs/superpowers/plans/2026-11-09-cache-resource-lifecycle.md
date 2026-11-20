# Cache Resource Lifecycle Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement task-by-task; independent modules may use dispatching-parallel-agents.

**Goal:** Implement approved phase one: unchanged borrowed cache behavior and isolated cache member cases without client mounts.
**Architecture:** Typed cache resources in environment/Group, cache session with owned identity and cleanup, existing Go case registry, and runner case-scoped lifecycle. No live cluster actions.
**Tech Stack:** Go, YAML, Linux process supervision, SSH helper protocol.
**Spec:** docs/superpowers/specs/2026-11-09-cache-resource-lifecycle-design.md

## Global Constraints
- Existing environment v1 and Suite v3 remain compatible; no change to client-gn-auto.
- Owned resources only; no borrowed write actions; no arbitrary shell from cases.
- Every isolated case gets independent group/member identities and directories.
- Slot/port/directory cross-process leases, write-ahead intent, identity-checked cleanup, quarantine on uncertainty.
- plan is read-only. No upgrades, no cluster changes during development.
- This checkout has no usable Git metadata: work in supplied workspace; no commits or worktree creation.

## Review Focus
- Controller crash after process start but before registration must retain recoverable intent.
- Alias paths/nodes and concurrent runners must not defeat slot exclusion.
- Empty initial membership and global member deletion are distinct from query failure.
- Resource cleanup failure must not produce a passing run or free unsafe slots.
- Existing clients/profiles/config bindings and Attached behavior must remain compatible.

## Shared Interfaces
Package cachegroup will define:
- Node{ID,Host,RemoteHelper,Binary,BaseConfig,WorkRoot,ListenIP string; ListenPort,SSHPort int; SSHConnectTimeout time.Duration}.
- Pool{Name,ClusterID,DingoBinary,GroupPrefix string; Nodes []Node}.
- Request{Mode,Binding,Pool,Scope string; Members,InitialOnline []string}.
- Resource{Request Request; Pool Pool; Borrowed *Spec}.
- SessionOptions{RunID,CaseID,OutputDir string; MDS []string; Pool Pool; Members,InitialOnline []string; Timeout,CleanupTimeout time.Duration}.
- Controller interface: Start/Stop/Kill/Leave/Unlock/Delete(context.Context,string) error; SetWeight(context.Context,string,float64) error; Observe(context.Context,bool)(Snapshot,error); Wait(context.Context,Expectation)(Snapshot,error); Close(context.Context) error; Evidence() SessionEvidence.
- NewSession(context.Context,SessionOptions)(*Session,error), PlanSession(context.Context,SessionOptions) error.
- Snapshot{Members []Member; CapturedAt time.Time}; Member retains existing fields and adds Locked *bool.
- Expectation{GroupName string; Count,OnlineCount *int; Members map[string]MemberExpectation}; MemberExpectation{Exists,InGroup *bool; State *int; Locked *bool; Weight *float64}.
- Query(context.Context,Spec,string,bool)(Snapshot,error); CheckSnapshot(Snapshot,Expectation) error. Query global=true queries all members; raw IDs in CheckSnapshot, role keys in Controller.Wait resolved by session.
- SessionEvidence includes SessionID,GroupName string; Actions and Resources (runtime module defines details); CleanupError string; Quarantined bool.
- GroupSpec.CacheResources map[string]cachegroup.Resource, Config.CachePools map[string]cachegroup.Pool.
- CaseContext.CacheControl cachegroup.Controller.

## Tasks
- [x] 1. Query/policy separation and member cases: write failing tests for empty lists, offline/locked, group absence vs global absence, API error; implement Query/CheckSnapshot preserving Observe; add cache_node handlers and YAML requirements with fake-controller tests. Files internal/cachegroup/observe.go, snapshot.go and tests; internal/cases/cache_node.go, catalog.go, registry.go, definitions/cache_node/*, definition capability validation.
- [x] 2. Runtime/session: TDD typed options, role binding, validation, intent journal, owned config generation, node helper process identity and leases, CLI actions, bounded waits, idempotent cleanup/quarantine and read-only plan. Files internal/cachegroup/session*.go, node*.go and tests; cmd/dingofs-test internal dispatch; executor SSH entrypoint whitelist as needed. Cover cancellation and interrupted-process recovery. Produce all shared interfaces except snapshot types.
- [x] 3. Configuration/capabilities: TDD environment cache_nodes/cache_pools, Group resources.cache, binding and named-host resolution; permit no clients only for cache resource groups; reject borrowed writes and bad scopes, duplicates and unknown roles. Files internal/config/*, internal/environment/spec.go, internal/applicability/*.go. First-phase isolated client-free only; joint client fault cases remain phase three and are explicitly rejected, not silently ignored.
- [x] 4. Runner: integrate resource claims, pure cache Group path, case-scoped controller factory, report evidence, cleanup independent of canceled test context, plan read-only probes; preserve legacy client groups. Files internal/runner/cache_resources.go, group_run.go, group_resources.go, plan.go, internal/report types and tests. Test two cases use different sessions, blocked plan starts no process, failure cleanup and no false pass.
- [x] 5. Documentation and offline example: add isolated cache suite/environment example with placeholders clearly labeled; document protocol/helper updates, no live acceptance claimed. Update catalog documentation as required.
- [x] 6. Verification/review: relevant package tests, race checks on session logic, build/vet, example CLI validate, independent review and fix confirmed findings. Record exact limits (no live SSH/FUSE acceptance).

Each task: observe failing tests, implement minimal behavior, rerun relevant tests, update this ledger. Interfaces are shared across modules; communicate any necessary changes before integration.

## Execution ledger
- User explicitly approved implementation; proceed without another plan approval. Independent modules delegated under dispatching-parallel-agents; root integrates runner and reviews.
- Ruling: phase one rejects isolated+clients explicitly; approved design schedules real client/cache fault linkage for phase three. Pure cache cases fully supported now; borrowed explicit observation with existing clients remains supported.

- Task1 complete: snapshot/global scope/nullable fields, 8 handlers and metadata, fake-controller and targeted race tests passed; strict group_name presence added after review.
- Task3 complete: config/applicability full tests and targeted race tests passed; legacy migration retained.
- Task4 complete: runner unit + end-to-end fake-controller tests cover independent cases, partial prep, cancellation, cleanup quarantine, plan no start, all-skip, and no client-helper requirement. Full runner/report tests passed.
- Ruling: cache core cases explicitly use CacheLifecycleExclusive policy; no client remount dispatch reused. Node slots stay conservatively exclusive.
- Task5: isolated example pair and usage doc added; offline CLI validate passed. Catalog and suite coverage generated.
- Review findings: sticky Close failure, stable cross-user lease registry, missing group_name, retained process logs; fixes tracked with regression tests. Further distinguish state mismatch from transport failure in case checks.

## Final verification

- Task2 complete: node/session lifecycle, host-global leases, durable intent and recovery CLI, bounded remote protocol, private artifact retention. Full cachegroup race tests passed; repeated Close quarantine and mismatch-vs-transport regression covered.
- Full package tests passed: internal/config, internal/applicability, internal/runner, internal/report, internal/cli, cmd/dingofs-test.
- Final targeted race run passed: internal/cachegroup (17.298s), internal/cases (1.844s), internal/runner (1.811s), covering new cache/session/query/handler/integration paths.
- Build and go vet passed for changed packages. Case catalog and suite coverage freshness checks passed; 53 registered definitions validated.
- CLI validate passed for examples/cache-members/suite.yaml with its environment and current configs/suites/managed/dual-client-modes.yaml with 40-dingostore. Suite path migrated concurrently by other workspace work; preserved that migration.
- Independent final review confirmed all four reported findings fixed, no remaining blocker in reviewed changes.
- No live MDS/cache/SSH operations performed. Remote helper deployment and real 40-dingofs acceptance remain operational follow-up, not claimed as completed. Full historical cases suite was not used as a passing signal; targeted new cases verified.
