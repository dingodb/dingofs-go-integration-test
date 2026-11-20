# Cache group environment declarations and read-only preflight

The `cache.remote_read` scenario currently selects `client-gn-auto` through a
profile string. That string does not describe who owns the group or which cache
members are expected. Add a top-level `cache_groups` map to the same environment
YAML. A nonempty profile `cache_group` must refer to one of these declarations.

The first supported declaration is a borrowed, pre-existing group:

```yaml
cache_groups:
  client-gn-auto:
    ownership: borrowed
    dingo_binary: /home/dingofs/.dingo/bin/dingo
    expected_members:
      - 10.220.32.40:50020
      - 10.220.32.41:50020
      - 10.220.32.42:50022
```

Names and endpoints are validated when YAML is loaded. Duplicate members,
missing declaration, invalid ownership, and unsafe binary paths fail before
any client starts. `owned` is reserved for a later lifecycle design and is
rejected now. Existing profiles with an empty `cache_group` need no declaration.

The observer calls the configured local `dingo_binary` directly, without a
shell: `cache member list --mdsaddr <one configured MDS> --group <name>
--format json`. The output is bounded, the command has a short deadline, and
the JSON response must have success code zero and a valid `result.members`
array. Group members must match the exact configured endpoint set, each with
state `1` and positive weight. A locked member can be healthy. No cache member
is started, modified, removed, or cleaned by this feature.

`plan` performs the check and marks dependent items BLOCKED on mismatch.
`run` checks immediately before group preparation; on mismatch it leaves the
client unstarted and the case INCONCLUSIVE with an environment error. Reports
record the declaration, observed members, capture time, verdict, and reason.
YAML is an expectation; only the fresh control-plane query is actual state.

Tests cover strict binding, malformed and contradictory JSON, unhealthy or
unexpected members, a failing command, plan blocking, run refusal before
client startup, and the existing cache scenario. A bounded real 40-node run
must verify the declaration and retain the previous cache-path conclusion.
