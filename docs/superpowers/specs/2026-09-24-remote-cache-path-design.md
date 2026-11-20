# Remote cache read path, first slice

## Purpose and scope

Add one cache-path scenario to the existing Go runner. It must prove that a
dedicated Managed client read the test payload through the remote cache while
independently checking the payload bytes. The first slice uses an already
running, borrowed cache group; the runner owns only its newly started client.
It does not clear the group, change cache members, or claim backend-origin
behavior. Attached clients and the existing local-read profiles retain their
current behavior.

## Contract

`cache.remote_read` is eligible only for one Managed primary with a nonempty
`cache_group`, `cache_store: none`, `enable_cache: false`,
`enable_stage: true`, and `fill_group_cache: true`. Static validation rejects
other bindings before Acquire. A distinct YAML group binds this profile; the
existing 40 local-read groups remain unchanged.

The helper reads only its bound mount's virtual `.stats`, with mount identity
checked before every request. It returns a bounded allowlist of raw metric
lines. It also supports a direct read of an owned test file, using aligned
buffers and `O_DIRECT`; an unsupported direct read is INCONCLUSIVE. The
protocol version changes with these operations, so mixed helper versions
fail at handshake.

The scenario writes deterministic bytes, verifies the write, warms with a
direct read, then takes a quiet baseline. It takes another snapshot immediately
before a measured direct read and one after. It checks the measured read's
content and length independently. For the path check it requires the same
client identity and metric epoch, remote range bytes > 0, remote hit count > 0,
remote miss count = 0, and local cache load bytes = 0. Hit rate is computed
from hit/miss deltas, not the last one-second display row. A counter decrease,
missing or malformed metric, changed identity, traffic during the quiet
baseline, or no attributable remote operation makes path INCONCLUSIVE. A
measured wrong payload or a contradictory valid path observation is FAIL.

Required metrics are `dingofs_remote_cache_cluster_range_total_bytes`,
`dingofs_remote_cache_hit_count`, `dingofs_remote_cache_miss_count`, and
`dingofs_disk_cache_group_load_total_bytes`. `dingo_version` and the prepared
mount identity identify the metric epoch. No missing metric is replaced with
zero. The report retains raw before/after values, deltas, calculated hit rate,
and the path reason separately from content checks.

## Evidence and limits

The legacy Python cases use `dingo fs stats --schema ufbor -v`, direct reads,
checksum, remote load/hit, local load, and object-get checks. Their hit-rate
parser keeps the last active sample rather than aggregating the operation,
and missing values can default to zero. This slice uses raw counter deltas.
The running 40 client's `.stats` exposes the four required cache counters but
does not expose client object-get totals, so this slice does not assert that
the remote service never fetched from backend storage. A client process must
be dedicated to this scenario for the aggregate counters to be attributable.

Offline tests cover missing and reset counters, 100% versus partial hit rate,
quiet-window contamination, direct-read behavior, protocol identity, and the
report's data/path distinction. A real 40-cluster run requires the new helper
and a separate remote-cache profile; it must not modify the borrowed group.
