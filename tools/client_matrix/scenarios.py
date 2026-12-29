import errno, random, signal, time, threading
from concurrent.futures import ThreadPoolExecutor

cases = {}
ALL = "none local remote wb layered joint"
MiB = 1024**2


def case(level="P1", profiles="none"):
    def register(fn):
        cases[fn.__name__] = (level, profiles.split(), fn)
        return fn

    return register


@case(profiles=ALL)
def truncate_append(a, b, c, **kw):
    ino = a("put", "x", "A", 8192)
    b("read", "x", [["A", 8192]], ino)
    b("action", "truncate", "x", 4095)
    a("put", "x", "B", 4097, "ab")
    c("read", "x", [["A", 4095], ["B", 4097]], ino)
    a("action", "truncate", "x", 1)
    b("put", "x", "C", 1, "ab")
    for n in (a, b, c):
        n("read", "x", [["A", 1], ["C", 1]], ino)


@case(profiles=ALL)
def shrink_extend(a, b, c, **kw):
    ino = a("put", "x", "A", 65537)
    b("read", "x", [["A", 65537]], ino)
    a("action", "truncate", "x", 4095)
    b("read", "x", [["A", 4095]], ino)
    a("action", "truncate", "x", 65537)
    for n in (b, c):
        n("read", "x", [["A", 4095], ["\0", 61442]], ino)


@case()
def link_fd(a, b, c, **kw):
    ino = a("put", "x", "A")
    a("action", "link", "x", "y")
    assert a("hold", "x") == ino
    b("action", "rename", "y", "z")
    b("action", "unlink", "x")
    c("meta", "x", expect=errno.ENOENT)
    assert a("fd", "B", 32) == [1, "A" * 32 + "B"]
    c("read", "z", [["A", 32], ["B", 1]], ino)
    b("action", "unlink", "z")
    assert a("fd") == [0, "A" * 32 + "B"]


@case(profiles=ALL)
def attributes(a, b, c, **kw):
    ino = a("put", "x", "A")
    a("action", "link", "x", "y")
    a("action", "chmod", "y", 0o644)
    a("attr", "x", "user.test", "v1")
    a("action", "truncate", "x", 17)
    for n in (b, c):
        for path in ("x", "y"):
            assert n("meta", path)[:4] == [ino, 17, 0o644, 2]
            assert n("attr", path, "user.test") == "v1"
            n("read", path, [["A", 17]], ino)
    a("action", "removexattr", "y", "user.test")
    for n in (b, c):
        assert "user.test" not in n("action", "listxattr", "x")
        n("attr", "x", "user.test", expect=errno.ENODATA)


@case()
def symlink(a, b, c, **kw):
    ino = a("put", "target", "A")
    a("action", "symlink", "target", "ln")
    link = b("meta", "ln")[0]
    b("action", "rename", "ln", "alias")
    c("read", "alias", [["A", 32]], ino)
    a("action", "unlink", "target")
    assert c("action", "readlink", "alias") == "target"
    assert c("meta", "alias")[0] == link
    c("sample", "alias", expect=errno.ENOENT)


@case()
def byte_names(a, b, c, **kw):
    names = ["é", "e\u0301", " 汉字\t\n", "--*?{}\\", "名" * 85]
    for i, p in enumerate(names):
        a("put", p, str(i))
    a("put", "名" * 85 + "x", "x", expect=errno.ENAMETOOLONG)
    assert sorted(b("action", "listdir", ".")) == sorted(names)
    for i, p in enumerate(names):
        b("action", "rename", p, "new" + str(i))
        c("read", "new" + str(i), [[str(i), 32]])
    assert sorted(c("action", "listdir", ".")) == ["new" + str(i) for i in range(len(names))]


@case(profiles="identity")
def permission(a, b, c, **kw):
    a("put", "x", "A")
    ids = [n("identity") for n in (a, b, c)]
    assert len({i[0] for i in ids}) == 3
    for n, ident in zip((a, b, c), ids):
        assert n("meta", "x")[4:6] == ident
    a("action", "chmod", "x", 0)
    for n in (a, b, c):
        n("sample", "x", expect=errno.EACCES)
    a("action", "chmod", "x", 0o640)
    for n in (b, c):
        n("read", "x", [["A", 32]])
        assert n("other", "nobody", "read", "x") == errno.EACCES
        assert n("other", "nobody", "read", "x", True) == 0
        assert n("other", "nobody", "write", "x", True) == errno.EACCES
    a("action", "chmod", "x", 0o660)
    assert b("other", "nobody", "write", "x", True) == 0
    c("read", "x", [["A", 32], ["B", 1]])
    return ids


@case("P2", "identity")
def sticky(a, b, c, **kw):
    a("action", "chmod", ".", 0o1777)
    assert b("meta", ".")[2] == 0o1777
    for owner in ("nobody", "sunjj"):
        assert b("other", "nobody", "touch", "x") == 0
        assert c("meta", "x")[4] == 65534
        assert c("other", "daemon", "unlink", "x") == errno.EPERM
        if owner == "nobody":
            assert b("other", "nobody", "unlink", "x") == 0
        else:
            a("action", "unlink", "x")
        c("meta", "x", expect=errno.ENOENT)


@case(profiles="identity")
def private_dir(a, b, c, **kw):
    a("action", "chmod", ".", 0o700)
    assert b("other", "nobody", "touch", "x", True) == errno.EACCES
    a("action", "chmod", ".", 0o770)
    assert b("other", "nobody", "touch", "x") == errno.EACCES
    assert b("other", "nobody", "touch", "x", True) == 0
    assert c("meta", "x")[4] == 65534


@case()
def direct_buffered(a, b, c, **kw):
    ino = a("put", "x", "A", 12288)
    b("direct", "x", True)
    c("read", "x", [["A", 4096], ["D", 4096], ["A", 4096]], ino)
    a("put", "x", "B", 4096, "r+b", 4096)
    b("direct", "x", False)
    c("read", "x", [["A", 4096], ["B", 4096], ["A", 4096]], ino)


def range_case(kind):
    def check(a, b, c, **kw):
        ino = a("put", "x", "A", 12288)
        b("change_range", "x", kind)
        for n in (a, c):
            n("read", "x", [["A", 4096], ["M" if kind == "map" else "\0", 4096], ["A", 4096]], ino)

    check.__name__ = "range_" + kind
    case()(check)


for kind in ("map", "hole", "zero"):
    range_case(kind)


@case("P2")
def parallel_create(a, b, c, **kw):
    with ThreadPoolExecutor(3) as pool:
        list(pool.map(lambda pair: pair[1]("bulk", pair[0]), enumerate((a, b, c))))
    paths = {f"{k}-{i}" for k in range(3) for i in range(128)}
    for k, n in enumerate((b, c, a)):
        names = n("action", "listdir", ".")
        assert len(names) == 384 and set(names) == paths
        n("bulk", k, True)


def tool_case(tool):
    def check(a, b, c, **kw):
        a("action", "mkdir", "src")
        a("put", "src/x", "A")
        a("action", "link", "src/x", "src/y")
        a("action", "symlink", "x", "src/s")
        a("action", "chmod", "src/x", 0o640)
        a("touch", "src/x", 1700000000000000000)
        if tool == "rsync":
            a("attr", "src/x", "user.test", "ok")
        if tool == "tar":
            a("action", "mkdir", "dst")
            a("put", "dst/x", "B", 80)
            a("put", "dst/base", "B")
            a("workload", "pack")
            b("workload", "unpack")
            c("read", "dst/base", [["B", 32]])
        else:
            a("workload", tool)
        assert sorted(c("action", "listdir", "dst")) == sorted(
            ["x", "y", "s"] + (["base"] if tool == "tar" else [])
        )
        st = c("meta", "dst/x")
        src = c("meta", "src/x")
        assert c("action", "readlink", "dst/s") == "x"
        for p in ("x", "y", "s"):
            c("read", "dst/" + p, [["A", 32]], st[0])
        if tool == "rsync":
            assert c("attr", "dst/y", "user.test") == "ok"
        views = [node("meta", "dst/x") for node in (a, b, c)]
        assert st[1:7] == src[1:7], (tool, src, views)

    check.__name__ = "tree_" + tool
    case("P2")(check)


for tool in ("cp", "rsync", "tar"):
    tool_case(tool)


def delta(before, after):
    return {k: after[k] - v for k, v in before.items() if v != after[k]}


@case(profiles=ALL)
def publication(a, b, c, profile, **kw):
    evidence = {}
    n = MiB
    for i, op in enumerate(
        ("overwrite", "truncate", "rename", "recreate", "append", "move_create")
    ):
        p = str(i)
        old = a("put", p, "A", n)
        for _ in range(2):
            b("read", p, [["A", n]], old)
        spec = [["B", n]]
        if op == "overwrite":
            new = a("put", p, "B", n, "r+b")
        if op == "truncate":
            a("action", "truncate", p, 4095)
            new = old
            spec = [["A", 4095]]
        if op == "rename":
            new = a("put", "tmp", "B", n)
            a("action", "rename", "tmp", p)
        if op in ("recreate", "move_create"):
            if op == "recreate":
                a("action", "unlink", p)
            else:
                a("action", "rename", p, "saved")
            new = a("put", p, "B", n, "xb")
        if op == "append":
            new = a("put", p, "B", 4097, "ab")
            spec = [["A", n], ["B", 4097]]
        assert (new == old) == (op in ("overwrite", "append", "truncate"))
        start = time.monotonic()
        errors = []
        for role, node in [("warm", b), ("cold", c)]:
            try:
                node("read", p, spec, new)
            except AssertionError as e:
                errors.append([role, str(e)[-250:]])
        deadline = start + 10
        for node in (b, c):
            while True:
                try:
                    node("read", p, spec, new)
                    break
                except AssertionError:
                    if time.monotonic() >= deadline:
                        raise
                    time.sleep(0.05)
        evidence[op] = [round(time.monotonic() - start, 3), errors]
        if op == "move_create":
            c("read", "saved", [["A", n]], old)
    assert not any(v[1] for v in evidence.values()), evidence
    return evidence


@case("P2", "local remote wb layered none joint")
def generations(a, b, c, **kw):
    before = b("metrics")
    for i in range(50):
        v = chr(65 + i % 26)
        ino = a("put", "tmp", v, 65536 + i)
        a("action", "rename", "tmp", "x")
        for n in (b, c, b):
            n("read", "x", [[v, 65536 + i]], ino)
    return delta(before, b("metrics"))


@case("P2", "none local remote wb layered joint")
def size_edges(a, b, c, **kw):
    ino = a("put", "x", "A", 0)
    sizes = [
        1,
        0,
        4095,
        4096,
        4097,
        4 * MiB - 1,
        4 * MiB,
        4 * MiB + 1,
        64 * MiB - 1,
        64 * MiB,
        64 * MiB + 1,
        1,
        0,
    ]
    for i, size in enumerate(sizes):
        v = chr(65 + i)
        assert a("put", "x", v, size) == ino
        for n in (b, c):
            n("read", "x", [[v, size]], ino)
    return sizes


@case("P2", "local remote layered joint none wb")
def chunk_edges(a, b, c, **kw):
    n = 64 * MiB
    ino = a("put", "x", "A", n + 2)
    for r in (b, c):
        r("read", "x", [["A", n + 2]], ino)
    a("put", "x", "B", 2, "r+b", n - 1)
    for r in (b, c):
        r("read", "x", [["A", n - 1], ["B", 2], ["A", 1]], ino)
    a("action", "truncate", "x", n - 1)
    a("action", "truncate", "x", n + 1)
    for r in (b, c):
        r("read", "x", [["A", n - 1], ["\0", 2]], ino)


@case(profiles="local layered remote expiry")
def cache_source(a, b, c, profile, **kw):
    size = 4 * MiB
    ino = a("put", "x", "A", size)
    values = []
    for _ in range(5):
        before = b("metrics")
        b("read", "x", [["A", size]], ino)
        values.append(delta(before, b("metrics")))
        time.sleep(0.4)
    key = "remote_cache_hit_count" if profile == "remote" else "disk_cache_group_load_total_bytes"
    assert any(v.get(key, 0) > 0 for v in values[1:]), values
    if profile == "expiry":
        for _ in range(20):
            time.sleep(3)
            before = b("metrics")
            b("read", "x", [["A", size]], ino)
            d = delta(before, b("metrics"))
            if d.get("block_read_block_bps_total_count", 0) > 0:
                values.append(d)
                break
        else:
            raise AssertionError(("no backend refill", d))
        time.sleep(1)
        before = b("metrics")
        b("read", "x", [["A", size]], ino)
        values.append(delta(before, b("metrics")))
        assert values[-1].get(key, 0) > 0, values
    return values


@case(profiles="local")
def local_hot(a, b, c, **kw):
    proof = {}
    for op in ("append", "overwrite", "move", "truncate", "unlink"):
        n = 4 * MiB
        ino = c("put", op, "A", n)
        a("read", op, [["A", n]], ino)
        time.sleep(0.5)
        before = a("metrics")
        a("read", op, [["A", n]], ino)
        proof[op] = delta(before, a("metrics"))
        assert proof[op].get("disk_cache_group_load_total_bytes", 0) > 0, proof
        expect = [["B", n]]
        current = ino
        if op == "append":
            a("put", op, "B", 4096, "ab")
            expect = [["A", n], ["B", 4096]]
        elif op == "overwrite":
            a("put", op, "B", n, "r+b")
        elif op == "truncate":
            a("action", "truncate", op, 4096)
            expect = [["A", 4096]]
        else:
            if op == "move":
                a("action", "rename", op, "saved")
            else:
                a("action", "unlink", op)
            current = a("put", op, "B", n, "xb")
            assert current != ino
        for node in (a, b, a):
            node("read", op, expect, current)
        if op == "move":
            # Retain the original first-read order before alternating names.
            for node in (a, b, a):
                node("read", "saved", [["A", n]], ino)
                node("read", op, expect, current)
            proof["rename_inodes"] = {"saved": ino, "move": current}
    return proof


@case(profiles="suffix wb local")
def stage_policy(a, b, c, profile, folder):
    proof = {}
    for name in ("x.dat", "x.txt", "x.yaml"):
        before = a("metrics")
        ino = a("put", name, "A", 4 * MiB)
        d = delta(before, a("metrics"))
        proof[name] = d
        stage = profile == "wb" or (profile == "suffix" and name.endswith((".txt", ".yaml")))
        assert (d.get("disk_cache_group_stage_total_bytes", 0) > 0) == stage, proof
        if not stage:
            assert d.get("block_write_block_bps_total_count", 0) > 0, proof
        b("read", name, [["A", 4 * MiB]], ino)
    a("action", "rename", "x.txt", "published")
    c("read", "published", [["A", 4 * MiB]])
    remount(a, profile, folder)
    for name in ("x.dat", "published", "x.yaml"):
        a("read", name, [["A", 4 * MiB]])
    return proof


def concurrent(*jobs):
    gate = threading.Barrier(len(jobs))

    def timed(job):
        gate.wait(timeout=5)
        start = time.monotonic_ns()
        result = job()
        return start, time.monotonic_ns(), result

    with ThreadPoolExecutor(len(jobs)) as pool:
        return list(pool.map(timed, jobs))


def linear(initial, events, final):
    """Find a serial order respecting disjoint RPC intervals and all return values."""
    import hashlib

    def visit(state, pending):
        if not pending:
            return state == final
        for i, (op, start, end, result) in enumerate(pending):
            if any(t < start for _, _, t, _ in pending):
                continue
            new = state.copy()
            want = 0
            if op == "list":
                want = sorted(state)
            elif op == "create":
                if "x" in state:
                    want = errno.EEXIST
                else:
                    new["x"] = b""
            elif "x" not in state:
                want = errno.ENOENT
            elif op == "unlink":
                del new["x"]
            elif op == "rename":
                new["y"] = new.pop("x")
            elif op == "read":
                want = [len(state["x"]), hashlib.sha256(state["x"]).hexdigest()]
            elif op == "short":
                new["x"] = state["x"][:4096]
            elif op == "write":
                new["x"] = state["x"][:4096] + b"B" * 4096
            elif op != "stat":
                raise ValueError(op)
            if want == result and visit(new, pending[:i] + pending[i + 1 :]):
                return True
        return False

    return visit(initial, events)


@case()
def namespace_history(a, b, c, **kw):
    histories = []
    for i in range(12):
        a("put", "x", "A", 0, "xb")
        ops = [
            ("rename", "unlink", "list"),
            ("unlink", "create", "stat"),
            ("rename", "create", "list"),
        ][i % 3]
        events = [
            (op, *res)
            for op, res in zip(
                ops, concurrent(*(lambda n=n, o=o: n("event", o) for n, o in zip((a, b, c), ops)))
            )
        ]
        final = {p: b"" for p in c("action", "listdir", ".")}
        assert linear({"x": b""}, events, final), (events, list(final))
        histories.append(events)
        for p in final:
            a("action", "unlink", p)
    return histories


@case(profiles="none wb")
def file_history(a, b, c, **kw):
    histories = []
    for i in range(6):
        a("put", "x", "A", 8192)
        ops = ["write", "short", "read"]
        events = [
            (op, *res)
            for op, res in zip(
                ops, concurrent(*(lambda n=n, o=o: n("event", o) for n, o in zip((a, b, c), ops)))
            )
        ]
        n = c("meta", "x")[1]
        assert n in (4096, 8192)
        final = b"A" * 4096 + b"B" * (n - 4096)
        c("read", "x", [["A", 4096], ["B", n - 4096]])
        assert linear({"x": b"A" * 8192}, events, {"x": final}), (i, n, events)
        histories.append(events)
    return histories


@case()
def state_machine(a, b, c, **kw):
    seed = 20261223
    r = random.Random(seed)
    model = {}
    trace = []
    for step in range(80):
        actor = r.choice((a, b))
        p = r.choice("abcd")
        q = r.choice("abcd")
        v = chr(65 + step % 26)
        op = r.choice(["put", "append", "rename", "truncate", "unlink"]) if p in model else "put"
        trace.append([actor.host, op, p, q, v])
        try:
            if op == "put":
                actor("put", p, v, 8)
                model[p] = v * 8
            elif op == "append":
                actor("put", p, v, 1, "ab")
                model[p] += v
            elif op == "rename":
                actor("action", "rename", p, q)
                model[q] = model.pop(p)
            elif op == "truncate":
                actor("action", "truncate", p, 2)
                model[p] = model[p][:2]
            else:
                actor("action", "unlink", p)
                del model[p]
            assert sorted(c("action", "listdir", ".")) == sorted(model)
            for k, s in model.items():
                assert c("sample", k) == s
        except Exception as e:
            raise AssertionError((seed, step, trace[-1], str(e))) from e
    return dict(seed=seed, steps=trace)


@case()
def rename_race(a, b, c, **kw):
    for _ in range(8):
        x = a("put", "x", "A")
        y = b("put", "y", "B")
        concurrent(
            lambda: a("action", "rename", "x", "dest"), lambda: b("action", "rename", "y", "dest")
        )
        assert c("action", "listdir", ".") == ["dest"]
        winner = c("meta", "dest")[0]
        assert winner in (x, y)
        c("read", "dest", [["A" if winner == x else "B", 32]], winner)


@case()
def rename_scan(a, b, c, **kw):
    for directory in (False, True):
        if directory:
            a("action", "mkdir", "left")
        else:
            a("put", "left", "A")
        windows = concurrent(
            lambda: a("oscillate", 80), lambda: b("scan", 160), lambda: c("scan", 160)
        )
        assert max(t[0] for t in windows) < min(t[1] for t in windows)
        for n in (a, b, c):
            assert n("action", "listdir", ".") == ["left"]
        a("action", "rmdir" if directory else "unlink", "left")


@case()
def rename_errors(a, b, c, **kw):
    a("action", "mkdir", "d")
    a("action", "mkdir", "d/sub")
    a("put", "x", "A")
    a("put", "d/sub/y", "B")
    for p, q, code in [
        ("x", "d", errno.EISDIR),
        ("d", "x", errno.ENOTDIR),
        ("d", "d/sub/z", errno.EINVAL),
    ]:
        b("action", "rename", p, q, expect=code)
        c("read", "x", [["A", 32]])
        c("read", "d/sub/y", [["B", 32]])
        assert sorted(c("action", "listdir", ".")) == ["d", "x"]


@case()
def path_max(a, b, c, **kw):
    a("path_limit")
    b("read", "x", [["A", 32]])


@case()
def mapped_truncate(a, b, c, **kw):
    def probe(path, writer):
        ino = a("put", path, "A", 32768)
        a("map_hold", path, ino)
        writer("map_shrink", path, ino)
        result = a("map_probe")
        for node in (a, b, c):
            node("read", path, [["A", 16384]], ino)
        return result

    control = probe("control", a)
    assert control == dict(tail_signal=int(signal.SIGBUS), tail_byte=None), control
    remote = probe("peer", b)
    supported = remote == control
    if not supported:
        value = remote["tail_byte"]
        assert type(value) is int and 0 <= value <= 255 and remote["tail_signal"] == 0, remote
    return dict(same_client=control, cross_client=remote,
                active_mmap_invalidation_supported=supported)


@case(profiles="none wb")
def fsync_held(a, b, c, **kw):
    ino = a("put", "x", "A", 4096)
    assert b("hold", "x") == ino
    windows = concurrent(lambda: b("sample_fd", 80), lambda: a("sync_write"))
    assert windows[0][0] < windows[1][1] and windows[1][0] < windows[0][1]
    for n in (b, c):
        n("read", "x", [["B", 4096]], ino)
    return windows


@case()
def timestamps(a, b, c, **kw):
    a("put", "x", "A")
    history = []
    for op in ("write", "truncate", "chmod", "utime", "rename"):
        old = b("meta", "x")
        time.sleep(0.01)
        if op == "write":
            a("put", "x", "B", 2, "r+b")
        elif op == "truncate":
            a("action", "truncate", "x", 1)
        elif op == "chmod":
            a("action", "chmod", "x", 0o640)
        elif op == "utime":
            a("touch", "x", 1700000000123456789)
        else:
            a("action", "rename", "x", "y")
        p = "y" if op == "rename" else "x"
        new = a("meta", p)
        views = [new, b("meta", p), c("meta", p)]
        for n, view in zip((a, b, c), views):
            assert view[4:6] == n("identity") and view[:4] + view[6:] == new[:4] + new[6:], (
                op,
                views,
            )
        assert new[7] > old[7], (op, old, new)
        if op in ("write", "truncate"):
            assert new[6] > old[6]
        if op == "utime":
            assert new[6] == 1700000000123456789
        history.append(new)
    c("read", "y", [["B", 1]])
    return history


@case()
def directory_manifest(a, b, c, **kw):
    for op, args in [
        ("mkdir", ["d"]),
        ("symlink", ["d", "s"]),
        ("rename", ["d", "m"]),
        ("unlink", ["s"]),
        ("rmdir", ["m"]),
    ]:
        old = b("meta", ".")
        time.sleep(0.01)
        a("action", op, *args)
        new = c("meta", ".")
        assert new[6] > old[6] and new[7] > old[7], (op, old, new)
        assert a("manifest") == b("manifest") == c("manifest")


@case("P2")
def root_visibility(a, b, c, folder, **kw):
    # run_case created our unique top-level directory. Only test this name.
    ino = a("meta", ".")[0]
    for n in (b, c):
        assert n("meta", "../" + folder)[0] == ino
        assert folder in n("action", "listdir", "..")


@case("P2")
def rotate_direct(a, b, c, **kw):
    nodes = [a, b, c]
    for k, n in enumerate(nodes):
        v = chr(65 + k)
        n("put", "x", v, 64 * MiB)
        windows = concurrent(*(lambda m=m: m("direct_check", "x", v) for m in nodes if m != n))
        assert max(x[0] for x in windows) < min(x[1] for x in windows)


@case("P2")
def mixed64(a, b, c, **kw):
    ino = a("put", "x", "Z", 64 * MiB)
    windows = concurrent(*(lambda n=n, k=k: n("mixed", "x", k) for k, n in enumerate((a, b, c))))
    assert max(x[0] for x in windows) < min(x[1] for x in windows)
    for n in (a, b, c):
        n("read", "x", [[v, MiB] for v in "ABC" * 16] + [["Z", 16 * MiB]], ino)


@case("P2")
def build_cache(a, b, c, **kw):
    a("action", "mkdir", "objects")
    for gen in range(6):
        v = chr(65 + gen)
        key = "objects/" + v
        a("put", "tmp", v, MiB)
        a("action", "rename", "tmp", key)
        a("put", "new-index", v, 1)
        a("action", "rename", "new-index", "index")
        for n in (b, c):
            assert n("sample", "index") == v
            n("read", key, [[v, MiB]])
    for v in "ABCDEF":
        c("read", "objects/" + v, [[v, MiB]])


def remount(n, profile, folder, term=False):
    old = n("meta", ".")[0]
    code = n("stop", term)
    n("start", profile)
    assert n("enter", folder) == old
    assert code == 0, code


@case("P2", "none local")
def persisted_edges(a, b, c, profile, folder):
    names = ["名" * 85, "x"]
    sizes = [4 * MiB + 1, 64 * MiB + 1]
    inos = [b("put", p, "Z", size) for p, size in zip(names, sizes)]
    b("action", "link", "x", "link")
    b("action", "rename", "link", "alias")
    remount(b, profile, folder)
    for n in (b, c):
        for p, size, ino in zip(names, sizes, inos):
            n("read", p, [["Z", size]], ino)
        assert n("meta", "alias")[0] == inos[1]
        assert sorted(n("action", "listdir", ".")) == sorted(names + ["alias"])


@case(profiles="identity")
def mapped_remount(a, b, c, profile, folder):
    a("put", "x", "A")
    a("action", "chmod", "x", 0o640)
    remount(b, profile, folder)
    assert b("meta", "x")[4:6] == b("identity")
    assert b("other", "nobody", "read", "x") == errno.EACCES
    assert b("other", "nobody", "read", "x", True) == 0


@case(profiles="lifecycle")
def sigterm(a, b, c, profile, folder):
    ino = b("put", "x", "T", MiB)
    remount(b, "none", folder, True)
    for n in (b, c):
        n("read", "x", [["T", MiB]], ino)


def rejection(kind):
    def check(a, b, c, folder, **kw):
        c("stop")
        try:
            return c("start", "local" if kind == "denied" else "none", kind)
        finally:
            c("stop")
            c("start", "none")
            c("enter", folder)

    check.__name__ = "reject_" + kind
    case(profiles="lifecycle")(check)


for kind in ("group", "fs", "mds", "denied"):
    rejection(kind)


@case(profiles="invalid-byte")
def non_utf8(a, b, c, **kw):
    a("put", "\udcff", "A")
    c("read", "\udcff", [["A", 32]])


def pressure_case(stage, at_start):
    def check(a, b, c, folder, **kw):
        size = 4 * MiB
        mode = "pressure-stage" if stage else "pressure-cache"
        percent = (4 if stage else 9) if at_start else 1
        c("stop")
        try:
            if at_start:
                low = c("pressure", percent)
            c("start", mode)
            c("enter", folder)
            if not at_start:
                low = c("pressure", percent)
            assert 0 < low < (0.05 if stage else 0.10), low
            before = c("metrics")
            if stage:
                c("put", "x", "A", size)
                c("read", "x", [["A", size]])
            else:
                a("put", "x", "A", size)
                c("read", "x", [["A", size]])
            during = delta(before, c("metrics"))
            recovered = c("pressure", None)
            assert recovered > 0.1
            before = c("metrics")
            if stage:
                c("put", "y", "B", size)
            else:
                b("put", "y", "B", size)
                for attempt in range(12):
                    c("read", "y", [["B", size]])
                    if (
                        delta(before, c("metrics")).get("disk_cache_group_load_total_bytes", 0)
                        >= size
                    ):
                        break
                    time.sleep(2)
            after = delta(before, c("metrics"))
            remount(c, "none", folder)
            for p, v in [("x", "A"), ("y", "B")]:
                c("read", p, [[v, size]])
            key = "disk_cache_group_" + ("stage" if stage else "load") + "_total_bytes"
            proof = dict(low=low, recovered=recovered, during=during, after=after)
            assert after.get(key, 0) > 0, proof
            if not stage:
                assert during.get("block_read_block_bps_total_count", 0) >= size, proof
            return proof
        except Exception:
            c("pressure", None)
            c("stop")
            c("start", "none")
            c("enter", folder)
            raise

    check.__name__ = ("stage" if stage else "cache") + (
        "_low_start" if at_start else "_low_runtime"
    )
    case(profiles="pressure")(check)


for stage in (False, True):
    for at_start in (True, False):
        pressure_case(stage, at_start)


@case()
def rename_unlink(a, b, c, **kw):
    for i in range(10):
        old = a("put", "x", "A", 4096, "xb")
        res = concurrent(lambda: a("event", "rename"), lambda: b("event", "unlink"))
        move, delete = [t[-1] for t in res]
        assert sorted([move, delete]) == [0, errno.ENOENT], res
        new = b("put", "x", "B", 4096, "xb")
        assert old != new
        c("read", "x", [["B", 4096]], new)
        if move == 0:
            c("read", "y", [["A", 4096]], old)
            a("action", "unlink", "y")
        else:
            c("meta", "y", expect=errno.ENOENT)
        a("action", "unlink", "x")


class RaceFailure(AssertionError):
    def __init__(self, evidence):
        self.evidence = evidence
        super().__init__(evidence["violations"])


def judge_race(events, samples, final, iterations):
    versions = set()
    deleted = created = 0
    errors = []
    for actor in ("A", "B"):
        rows = events[actor]
        if len(rows) != iterations:
            errors.append(f"{actor}: incomplete history")
        for seq, row in enumerate(rows):
            if row["seq"] != seq or row["unlink"][2] not in (0, errno.ENOENT):
                errors.append(f"{actor}:{seq} unexpected unlink or sequence")
            deleted += row["unlink"][2] == 0
            code = row.get("open", [None, None, None])[2]
            if code == 0:
                created += 1
                if row.get("bytes") != 4096 or "io_errno" in row or "ino" not in row:
                    errors.append(f"{actor}:{seq} write, fsync or close failed")
                else:
                    versions.add((row["ino"], actor, seq))
            elif code != errno.EEXIST:
                errors.append(f"{actor}:{seq} unexpected open result")
    # An exclusive create publishes a name before its first write. A racing
    # reader may observe an empty file. Once both writers finish it must be full.
    if not samples or any(
        v is not None and v[1] != "empty" and tuple(v) not in versions for v in samples
    ):
        errors.append("missing samples or invalid concurrent version")
    if (
        len(final) != 3
        or any(v != final[0] for v in final)
        or tuple(final[0] or ()) not in versions
    ):
        errors.append("absent, inconsistent or invalid final version")
    evidence = dict(
        created=created,
        deleted=deleted,
        final=final,
        integrity_ok=not errors,
        accounting_ok=created == deleted + 1,
        events=events,
        samples=samples,
        violations=errors,
    )
    if created != deleted + 1:
        errors.append("exclusive creates minus successful unlinks must equal one")
    return evidence


@case()
def same_name_race(a, b, c, **kw):
    iterations = 40
    assert all(n("event", "stat") == errno.ENOENT for n in (a, b, c))
    samples = []
    with ThreadPoolExecutor(1) as pool:
        future = pool.submit(
            concurrent,
            lambda: a("unlink_create", "A", iterations),
            lambda: b("unlink_create", "B", iterations),
        )
        while not future.done():
            samples.append(c("race_view"))
            time.sleep(0.01)
        writers = future.result()
    final = [n("race_view") for n in (a, b, c)]
    evidence = judge_race(dict(A=writers[0][2], B=writers[1][2]), samples, final, iterations)
    evidence["rpc_windows_ns"] = [r[:2] for r in writers]
    if max(r[0] for r in writers) >= min(r[1] for r in writers):
        evidence["violations"].append("writers did not overlap")
    if evidence["violations"]:
        raise RaceFailure(evidence)
    return evidence


@case()
def unlink_single_winner(a, b, c, **kw):
    ino = a("put", "x", "A", 1, "xb")
    assert all(n("meta", "x")[0] == ino for n in (a, b, c))
    windows = concurrent(lambda: a("race_unlink"), lambda: b("race_unlink"))
    results = [w[2] for w in windows]
    absent = [n("event", "stat") for n in (a, b, c)]
    control = a("race_unlink")
    evidence = dict(
        inode=ino,
        unlinks=results,
        after=absent,
        control=control,
        rpc_windows_ns=[w[:2] for w in windows],
        violations=[],
    )
    if sorted(r[2] for r in results) != [0, errno.ENOENT]:
        evidence["violations"].append("expected one successful unlink and one ENOENT")
    if absent != [errno.ENOENT] * 3 or control[2] != errno.ENOENT:
        evidence["violations"].append("missing-path control failed")
    if evidence["violations"]:
        raise RaceFailure(evidence)
    return evidence


@case()
def tree_race(a, b, c, **kw):
    a("action", "mkdir", "left")
    ino = a("put", "left/data", "R", 8193)
    res = concurrent(
        lambda: a("oscillate", 40), lambda: b("tree_reader", 80), lambda: c("tree_reader", 80)
    )
    assert max(t[0] for t in res) < min(t[1] for t in res)
    c("read", "left/data", [["R", 8193]], ino)
    return res


@case()
def paged_scan(a, b, c, **kw):
    n = 384
    a("empty_set", n)
    windows = concurrent(lambda: a("churn", 0, n), lambda: b("churn", 1, n), lambda: c("pages", n))
    assert max(t[0] for t in windows) < min(t[1] for t in windows)
    want = sorted("item%04d.new" % i for i in range(n))
    for node in (a, b, c):
        assert sorted(node("action", "listdir", ".")) == want
    return windows


@case()
def mmap_concurrent(a, b, c, **kw):
    ino = a("put", "x", "A", 8192)

    def shrink():
        time.sleep(0.05)
        b("action", "truncate", "x", 4096)

    windows = concurrent(lambda: a("mapped_race"), shrink)
    assert windows[0][0] < windows[1][1] < windows[0][1], windows
    for n in (b, c):
        n("read", "x", [["M", 4096]], ino)


@case("P2", "identity identity-local identity-remote identity-wb")
def metadata_matrix(a, b, c, **kw):
    assert b("action", "listdir", ".") == []
    a("action", "mkdir", "new")
    assert b("action", "listdir", ".") == ["new"]
    assert b("meta", "new")[0] == a("meta", "new")[0]
    a("action", "rmdir", "new")
    b("meta", "new", expect=errno.ENOENT)
    assert b("action", "listdir", ".") == []
    attributes(a, b, c)
    a("action", "unlink", "x")
    assert c("meta", "y")[3] == 1
    return permission(a, b, c)


@case("P2", "remote")
def remote_fill(a, b, c, **kw):
    n = 16 * MiB
    start = a("metrics")
    ino = a("put", "x", "F", n)
    time.sleep(2)
    write = delta(start, a("metrics"))
    before = b("metrics")
    b("read", "x", [["F", n]], ino)
    read = delta(before, b("metrics"))
    assert write.get("block_write_block_bps_total_count", 0) >= n, (write, read)
    assert write.get("remote_cache_cluster_cache_total_bytes", 0) >= n, (write, read)
    assert (
        read.get("remote_cache_cluster_range_total_bytes", 0) >= n
        and read.get("remote_cache_hit_count", 0) > 0
    ), (write, read)
    assert not read.get("block_read_block_bps_total_count", 0), read
    return [write, read]


@case()
def allocation(a, b, c, **kw):
    ino = a("put", "x", "A", 4096)
    b("preallocate")
    for n in (a, c):
        n("read", "x", [["A", 4096], ["\0", 8192]], ino)


@case("P2")
def tar_layers(a, b, c, **kw):
    for d in ("src", "dst"):
        a("action", "mkdir", d)
    a("put", "src/base", "Z")
    for i, v in enumerate("ABC"):
        if i == 1:
            a("action", "unlink", "src/base")
        a("put", "src/overwritten", v, 8192 - i * 1000)
        a("put", "src/" + v, v)
        a("workload", "pack")
        b("workload", "unpack")
        c("read", "dst/base", [["Z", 32]])
        c("read", "dst/overwritten", [[v, 8192 - i * 1000]])
        for prior in "ABC"[: i + 1]:
            c("read", "dst/" + prior, [[prior, 32]])
    assert sorted(c("action", "listdir", "dst")) == ["A", "B", "C", "base", "overwritten"]


@case(profiles="pressure")
def stage_drain_control(a, b, c, folder, **kw):
    # An explicit upload barrier is a diagnostic control. The immediate
    # unmount cases above still stand on their own.
    c("stop")
    c("start", "pressure-stage")
    c("enter", folder)
    size = 4 * MiB
    start = c("metrics")
    ino = c("put", "x", "D", size)
    deadline = time.monotonic() + 90
    while True:
        proof = delta(start, c("metrics"))
        assert proof.get("disk_cache_group_stage_total_bytes", 0) >= size, proof
        if not c("pending_stage") and proof.get("block_write_block_bps_total_count", 0) >= size:
            break
        assert time.monotonic() < deadline, proof
        time.sleep(1)
    remount(c, "none", folder)
    c("read", "x", [["D", size]], ino)
    return proof
