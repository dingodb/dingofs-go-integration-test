# Cache Capacity and Topology — 6-Case Coverage Audit

Date: 2026-11-11

This batch adds six normal-operation cache-node scenarios. Four portable scenarios cover two-directory initialization, independent indexed status, exact configured capacities, and a reduced 1:2 capacity ratio. Two local privileged scenarios cover real 10% and 5% free-space thresholds on an isolated 500 MiB loop/ext4 fixture.

## Evidence status

- Unit evidence covers typed layout validation, deterministic cache-dir rendering, indexed variable and fixed log-marker allowlists, partial fixture rollback, mount identity verification, cleanup order, handler success/failure oracles, and cross-threshold rejection.
- Configuration evidence covers exactly six one-case groups, portable versus privileged selections, local-only fixtures, required capability matching, and explicit cache lifecycle exclusivity.
- Generated catalog and suite coverage are deterministic and checked in.
- Offline validation proves configuration consistency only; it does not probe hosts or execute cache processes.
- No live-cluster PASS is claimed here. The two threshold cases require archived raw reports from a host with loop, ext4, mount, and `cache.disk-fixture` privileges before they can be reported as live PASS.

## Scenario mapping

| Case | Scope | Primary oracle |
| --- | --- | --- |
| `cache_node.multi_cache_dirs_initialization` | Portable | Two distinct indexed directories; both `cache_full=0` |
| `cache_node.multi_dir_size_ratio_initialization` | Portable | Ordered capacities 10240 and 20480; both ready |
| `cache_node.multi_dir_independent_status` | Portable | Independent index-0/index-1 variable observations |
| `cache_node.capacity_ratio_configuration` | Portable | Positive configured capacities reduce exactly to 1:2 |
| `cache_node.free_space_threshold_10pct` | Local privileged | Free ratio `<0.10`, `cache_full=1`, stop marker, `90.00` |
| `cache_node.free_space_threshold_5pct` | Local privileged | Free ratio `<0.05`, `cache_full=1`, stop marker, `95.00` |

The suite is [cache-capacity-topology.yaml](../configs/suites/managed/cache-capacity-topology.yaml), paired with the explicit local environment [40-dingostore.yaml](../configs/environments/40-dingostore.yaml).
