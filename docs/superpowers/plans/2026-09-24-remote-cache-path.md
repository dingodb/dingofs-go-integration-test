# Remote cache read path implementation plan

Spec: [remote cache path design](../specs/2026-09-24-remote-cache-path-design.md).

## Tasks

1. Add `internal/cachepath` parsing and evaluation. Test that absent or
   malformed counters, reset or mismatched epochs, and noisy baseline cannot
   PASS. Test a hand-calculated 3 hits/1 miss as 75%, then implement parsing,
   delta calculation, and structured evidence.
2. Extend the versioned helper protocol with bounded `cache_stats` and
   `read_direct` operations. Test a real local helper against a regular file,
   missing `.stats`, and replacement mount identity before implementation.
   Keep path access bound to the prepared mount and owned test file.
3. Add strict YAML binding and profile rendering for `fill_group_cache` and
   `cache.remote_read`. Test invalid profile/mode and correct rendered flags
   before implementation.
4. Add the scenario and Runner/report integration. Test content failure,
   valid path PASS, incomplete evidence INCONCLUSIVE, and valid contradictory
   path FAIL with a real fixture driver/helper. Then implement one-file write,
   direct warm/read, snapshots, and independent checks.
5. Add a separate 40 cache example and update usage docs. Verify all unit and
   integration tests, race tests, vet, build, and static plan. If available,
   perform a bounded real run with an owned client and borrowed cache group;
   record exact limits in a validation note.

## Review focus

- Helper cannot read arbitrary target paths or accept symlink replacement.
- Missing metrics and zero operations never satisfy negative assertions.
- A successful remote RPC count is interpreted only under the recorded client
  version and cache-path contract.
- The existing 40 local-read profiles keep `cache_group` empty.
- A failed or uncertain read does not produce PASS or unsafe cleanup.

Ruling: this workspace has an empty `.git` directory and no usable Git history;
work proceeds in place with this plan as the implementation ledger.
