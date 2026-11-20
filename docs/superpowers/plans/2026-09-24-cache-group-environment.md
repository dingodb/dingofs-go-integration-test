# Cache group environment implementation plan

Spec: [cache group environment design](../specs/2026-09-24-cache-group-environment-design.md).

1. Add `CacheGroupSpec` to `internal/environment/spec.go`. Extend
   `internal/config/load.go` with strict top-level `cache_groups` YAML binding,
   validate borrowed ownership, absolute dingo binary, unique host:port
   members, and all nonempty profile references. Start with failing config
   tests in `internal/config/load_test.go`.
2. Add `internal/cachegroup` with a bounded read-only CLI query and strict
   JSON parser/evaluator. Start with failing tests for good, missing, extra,
   offline, zero-weight, wrong-group, malformed, and command-error responses.
3. Integrate observer into `internal/runner/plan.go` and
   `internal/runner/run.go`. Plan BLOCKED on failed preflight; Run records
   evidence and refuses group preparation on failure. Add report structure in
   `internal/report/model.go`. Test with a fake CLI and fixture Driver that
   cannot be started on mismatch.
4. Update the cluster 40 cache YAML (later consolidated into
   `configs/local/40-dingostore.yaml`), usage docs, and
   README. Run full tests, race, vet, and build. Recheck 40 member list and
   perform one bounded real run without changing the borrowed cache group.

Keep the existing local-read profiles free of remote cache declarations. The
workspace has no usable Git metadata; changes proceed in place.
