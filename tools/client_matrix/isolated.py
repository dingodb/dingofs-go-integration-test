"""40-dingofs only. Invoked by TestClientCacheMatrix on the cache host."""

import os, sys, time, tempfile, shutil, uuid
from pathlib import Path
import worker as w


def blocks(path):
    return sum(
        f.stat().st_size for f in path.rglob("*") if f.is_file() and f.stat().st_size >= 4 * w.MiB
    )


def run(mode, root):
    n = 4 * w.MiB
    if mode == "ratio":
        dirs = [root / "data-0", root / "data-1"]
        before = [blocks(d) for d in dirs]
        for i in range(96):
            w.put(str(i), "X", n, "xb")
        deadline = time.monotonic() + 60
        while True:
            sizes = [blocks(d) - base for d, base in zip(dirs, before)]
            if sum(sizes) >= 96 * n or time.monotonic() > deadline:
                break
            time.sleep(1)
        print("cache byte deltas", sizes)
        assert sum(sizes) >= 96 * n and 1.4 * sizes[0] <= sizes[1] <= 2.6 * sizes[0], sizes
        for i in (0, 48, 95):
            w.read(str(i), [["X", n]])
        return
    w.put("x", "X", n, "xb")
    time.sleep(1)

    def sample():
        before = w.metrics()
        w.read("x", [["X", n]])
        after = w.metrics()
        delta = {k: after[k] - v for k, v in before.items() if v != after[k]}
        print("read", delta)
        return delta

    if mode == "offline":
        assert sample().get("block_read_block_bps_total_count", 0) >= n
        return
    hit = "remote_cache_hit_count"
    for _ in range(4):
        if sample().get(hit, 0) > 0:
            break
        time.sleep(0.25)
    else:
        raise AssertionError("no initial hit")

    # The cache server can refill its own miss. Client RPC success still
    # increments remote_cache_hit_count in that case. Observe disk directly.
    def await_size(want):
        end = time.monotonic() + 30
        while time.monotonic() < end:
            try:
                size = blocks(root / "data")
            except FileNotFoundError:
                continue
            if size == want:
                print("cache bytes", size)
                return
            time.sleep(0.2)
        raise AssertionError((want, size))

    await_size(n)
    await_size(0)
    assert sample().get("remote_cache_cluster_range_total_bytes", 0) >= n
    await_size(n)
    assert sample().get(hit, 0) > 0


def main(mode, group, mds, root):
    assert group.startswith("go-boundary-") and mds == w.MDS
    w.work = Path(tempfile.mkdtemp(prefix="matrix-cache-"))
    w.mount = w.work / "mnt"
    w.mount.mkdir()
    name = "gap40_" + uuid.uuid4().hex
    ino = None
    try:
        print(w.start("remote", group=group))
        ino = w.enter(name, True)
        run(mode, Path(root))
    finally:
        try:
            if ino is not None:
                w.remove(name, ino)
        finally:
            w.stop()
            shutil.rmtree(w.work)


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("enable assertions")
    main(*sys.argv[1:])
