"""One private foreground DingoFS mount per SSH session. Linux only."""

import os, sys, time, subprocess as sp, tempfile, shutil, socket, json, traceback, errno, mmap, ctypes, hashlib, uuid
from pathlib import Path

MDS = ",".join("10.220.32.%d:26900" % i for i in (40, 41, 42))
FS = "dingofs-main-auto"
BIN = Path.home() / ".dingo/components/dingo-client/main/dingo-client"
proc = None
mapping = None
held = None
ops = {}


def operation(f):
    ops[f.__name__] = f
    return f


def mounted():
    for line in Path("/proc/self/mountinfo").read_text().splitlines():
        if line.split()[4] == str(mount):
            return line.split(" - ")[1].split()[:2]
    return None


@operation
def stop(term=False):
    global proc
    if held is not None or mapping is not None:
        closefd()
    os.chdir(work)
    if proc is None:
        return
    if term:
        proc.terminate()
    elif mounted():
        sp.run(["fusermount3", "-u", str(mount)], check=True, timeout=20)
    elif proc.poll() is None:
        proc.terminate()
    try:
        code = proc.wait(timeout=140)
    except sp.TimeoutExpired:
        proc.terminate()
        code = proc.wait(timeout=30)
        raise RuntimeError("client exit timeout")
    finally:
        if proc.poll() is not None and mounted() is None:
            proc = None
    assert not mounted(), "mount survives exit"
    return code


@operation
def start(profile, negative="", group="client-gn-auto"):
    global proc, port, log
    assert proc is None and not mounted()
    os.chdir(work)
    log = Path(tempfile.mkdtemp(dir=work))
    identities = profile.startswith("identity")
    if profile.startswith("identity-"):
        profile = profile.split("-", 1)[1]
    disk = profile in ("local", "wb", "layered", "suffix", "expiry", "joint")
    wb = profile in ("wb", "suffix", "joint")
    cache = log / "blocks"
    cache.mkdir()
    if negative == "denied":
        cache.chmod(0)
    with socket.socket() as s:
        s.bind(("", 0))
        port = s.getsockname()[1]
    opts = dict(
        cache_store="disk" if disk else "none",
        cache_dir=cache,
        cache_size_mb=1024,
        enable_cache=disk,
        enable_stage=wb,
        vfs_data_writeback=wb,
        fuse_enable_keep_cache=False,
        fuse_attr_cache_timeout_s=0,
        fuse_entry_cache_timeout_s=0,
        vfs_meta_dentry_cache_ttl_s=0,
        vfs_meta_inode_attr_ttl_s=0,
        log_dir=log,
        vfs_dummy_server_port=port,
        daemonize=False,
    )
    if profile in ("pressure-cache", "pressure-stage"):
        target = fixture()
        opts.update(
            cache_dir=target / log.name,
            cache_size_mb=1024,
            cache_store="disk",
            enable_cache=True,
            enable_stage=profile == "pressure-stage",
            vfs_data_writeback=profile == "pressure-stage",
            free_space_ratio=0.10,
        )
    if negative == "denied":
        opts["enable_stage"] = True
    if identities:
        opts["fuse_mount_options"] = "default_permissions,allow_other"
    if profile == "suffix":
        opts.update(vfs_data_writeback=False, vfs_data_writeback_suffix=".txt:.yaml")
    if profile == "expiry":
        opts["cache_expire_s"] = 3
    if profile in ("remote", "layered", "joint"):
        opts.update(cache_group=group, fill_group_cache=True)
    if negative == "group":
        opts["cache_group"] = "absent-" + uuid.uuid4().hex
    mds = "127.0.0.1:1" if negative == "mds" else MDS
    fs = "absent-" + uuid.uuid4().hex if negative == "fs" else FS
    with (log / "console").open("wb") as out:
        proc = sp.Popen(
            [
                BIN,
                *[
                    "--%s=%s" % (k, str(v).lower() if isinstance(v, bool) else v)
                    for k, v in opts.items()
                ],
                f"mds://{mds}/{fs}",
                mount,
            ],
            stdout=out,
            stderr=out,
            start_new_session=True,
        )
    until = time.monotonic() + 55
    while time.monotonic() < until and proc.poll() is None and (negative or not mounted()):
        time.sleep(0.1)
    if negative:
        if negative == "denied":
            cache.chmod(0o700)
        assert proc.poll() is not None and not mounted(), (negative, proc.poll(), str(log))
        import re

        diag = "".join(
            f.read_text(errors="ignore")[-20000:]
            for f in (log / "console", log / "dingo-client.INFO", log / "dingo-client.ERROR")
            if f.exists()
        )
        assert re.search(
            dict(
                group="no member in specified cache group|fail to sync members",
                mds="no alive mds|connect.*failed",
                fs="not.?found|ENOT_FOUND",
                denied="permission denied|not writable|access denied|operation not permitted",
            )[negative],
            diag,
            re.I,
        ), str(log)
        assert "is ready at" not in diag
        match = re.search(r"(?im)^.*(?:fail to start|start vfs fail|permission denied).*$", diag)
        return [stop(), negative, match[0][-160:] if match else "diagnosed"]
    assert mounted() == ["fuse.dingofs", "DingoFS:" + FS], (str(log), mounted(), proc.poll())
    os.chdir(mount)
    return [socket.gethostname(), os.getuid(), str(log), proc.pid, port, mds, mounted()]


@operation
def enter(case="", create=False):
    assert mounted() == ["fuse.dingofs", "DingoFS:" + FS]
    os.chdir(mount)
    if case:
        assert case.isidentifier()
        if create:
            os.mkdir(case, 0o777)
        os.chdir(case)
    return os.stat(".").st_ino


@operation
def remove(case, inode):
    enter()
    assert case.startswith("gap40_") and case.isidentifier()
    st = os.lstat(case)
    assert st.st_ino == inode and st.st_uid == os.getuid()
    shutil.rmtree(case)


@operation
def put(p, v, n=32, mode="wb", offset=0):
    with open(p, mode, buffering=0) as f:
        f.seek(offset)
        assert f.write(v.encode() * n) == n
        os.fsync(f.fileno())
        return os.fstat(f.fileno()).st_ino


@operation
def meta(p):
    s = os.lstat(p)
    return [
        s.st_ino,
        s.st_size,
        s.st_mode & 4095,
        s.st_nlink,
        s.st_uid,
        s.st_gid,
        s.st_mtime_ns,
        s.st_ctime_ns,
    ]


@operation
def read(p, spec, inode=None):
    with open(p, "rb") as f:
        st = os.fstat(f.fileno())
        if inode is not None:
            assert st.st_ino == inode, (st.st_ino, inode)
        expect = b"".join(v.encode() * n for v, n in spec)
        got = f.read()
        assert st.st_size == len(expect) and got == expect, (
            p,
            st.st_size,
            len(got),
            len(expect),
            got[:16],
            got[-16:],
        )
        return st.st_ino


@operation
def sample(p):
    with open(p, "rb") as f:
        return f.read(4096).decode()


@operation
def action(op, *args):
    return {
        n: getattr(os, n)
        for n in (
            "mkdir",
            "rmdir",
            "rename",
            "unlink",
            "truncate",
            "link",
            "symlink",
            "readlink",
            "listdir",
            "chmod",
            "listxattr",
            "removexattr",
        )
    }[op](*args)


@operation
def attr(p, key, v=None):
    if v is not None:
        os.setxattr(p, key, v.encode())
    return os.getxattr(p, key).decode()


@operation
def touch(p, t):
    os.utime(p, ns=(t, t))


@operation
def hold(p):
    global held
    assert held is None
    held = open(p, "r+b", buffering=0)
    return os.fstat(held.fileno()).st_ino


@operation
def fd(v="", offset=0):
    if v:
        assert os.pwrite(held.fileno(), v.encode(), offset) == len(v)
        os.fsync(held.fileno())
    return [os.fstat(held.fileno()).st_nlink, os.pread(held.fileno(), 4096, 0).decode()]


@operation
def closefd():
    global held, mapping
    if mapping is not None:
        mapping.close()
        mapping = None
    if held:
        held.close()
    held = None


def serve():
    global work, mount
    if not __debug__:
        raise SystemExit("assertions must be enabled")
    os.umask(0)
    work = Path(tempfile.mkdtemp(prefix="client-matrix-"))
    mount = work / "mnt"
    mount.mkdir(0o700)
    try:
        for line in sys.stdin:
            name, args = json.loads(line)
            try:
                result = [None, ops[name](*args)]
            except Exception as e:
                result = [getattr(e, "errno", None) or -1, traceback.format_exc()[-950:]]
            print(json.dumps(result), flush=True)
    finally:
        for cache in work.glob("tmp*/blocks"):
            if not cache.is_symlink():
                cache.chmod(0o700)
        stop()
        if mounted() or any(p.is_file() for d in work.rglob("stage") for p in d.rglob("*")):
            raise RuntimeError(f"preserved mounted or unflushed directory {work}")
        shutil.rmtree(work)


@operation
def identity():
    return [os.getuid(), os.getgid()]


@operation
def other(user, op, p, group=False):
    assert user in ("daemon", "nobody") and "/" not in p and p not in ("", ".", "..")
    code = """import sys,os
path=sys.argv[2]
try:
    if sys.argv[1]=='unlink':os.unlink(path)
    elif sys.argv[1]=='touch':open(path,'xb').close()
    elif sys.argv[1]=='write':open(path,'ab').write(b'B')
    elif sys.argv[1]=='read':open(path,'rb').read()
    else:sys.exit(100)
except OSError as e:sys.exit(e.errno)
"""
    cmd = ["sudo", "-n", "-u", user]
    if group:
        cmd = [
            "sudo",
            "-n",
            "setpriv",
            "--reuid=nobody",
            "--regid=sunjj",
            "--clear-groups",
            "--no-new-privs",
        ]
    res = sp.run(cmd + ["python3", "-I", "-c", code, op, p], timeout=10, stderr=sp.PIPE)
    assert not res.stderr, res.stderr
    return res.returncode


@operation
def direct(p, write):
    with mmap.mmap(-1, 4096) as buf:
        f = os.open(p, os.O_DIRECT | (os.O_RDWR if write else os.O_RDONLY))
        try:
            if write:
                buf[:] = b"D" * 4096
                assert os.pwritev(f, [buf], 4096) == 4096
                os.fsync(f)
            else:
                assert os.preadv(f, [buf], 4096) == 4096
                assert buf[:] == b"B" * 4096
        finally:
            os.close(f)


@operation
def change_range(p, kind):
    with open(p, "r+b") as f:
        if kind == "map":
            with mmap.mmap(f.fileno(), 0, flags=mmap.MAP_SHARED) as m:
                m[4096:8192] = b"M" * 4096
                m.flush()
        else:
            libc = ctypes.CDLL(None, use_errno=True)
            if libc.fallocate(
                f.fileno(),
                {"hole": 3, "zero": 17}[kind],
                ctypes.c_longlong(4096),
                ctypes.c_longlong(4096),
            ):
                raise OSError(ctypes.get_errno(), kind)
        os.fsync(f.fileno())


@operation
def bulk(k, verify=False):
    for i in range(128):
        p = f"{k}-{i}"
        if verify:
            read(p, [[str(k), i + 1]])
        else:
            put(p, str(k), i + 1, "xb")


@operation
def workload(tool):
    cmd = {
        "cp": ["cp", "-a", "src", "dst"],
        "rsync": ["rsync", "-aHAX", "--numeric-ids", "src/", "dst/"],
        "pack": ["tar", "cf", "layer.tar", "-C", "src", "."],
        "unpack": ["tar", "xf", "layer.tar", "-C", "dst"],
    }[tool]
    sp.run(cmd, check=True, timeout=60, stdout=sp.DEVNULL)


@operation
def metrics():
    import http.client

    h = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
    h.request("GET", "/vars")
    res = h.getresponse()
    assert res.status == 200
    d = {}
    for line in res.read().decode(errors="ignore").splitlines():
        k, _, v = line.partition(" : ")
        if (
            k.startswith("dingofs_")
            and v.isdigit()
            and (
                "total_bytes" in k
                or "block_bps_total_count" in k
                or "hit_count" in k
                or "miss_count" in k
            )
        ):
            d[k[8:]] = int(v)
    h.close()
    return d


@operation
def event(op):
    try:
        if op == "create":
            with open("x", "xb"):
                pass
        elif op == "rename":
            os.rename("x", "y")
        elif op == "unlink":
            os.unlink("x")
        elif op == "stat":
            os.stat("x")
        elif op == "list":
            return sorted(os.listdir("."))
        elif op == "read":
            with open("x", "rb") as f:
                s = os.pread(f.fileno(), 8193, 0)
                return [len(s), hashlib.sha256(s).hexdigest()]
        elif op == "short":
            os.truncate("x", 4096)
        elif op == "write":
            with open("x", "r+b", buffering=0) as f:
                assert os.pwrite(f.fileno(), b"B" * 4096, 4096) == 4096
                os.fsync(f.fileno())
        else:
            raise ValueError(op)
        return 0
    except OSError as e:
        return e.errno


@operation
def oscillate(loop):
    for _ in range(loop):
        os.rename("left", "right")
        os.rename("right", "left")


@operation
def scan(loop):
    for _ in range(loop):
        names = os.listdir(".")
        assert len(set(names)) == len(names) and len(set(names) & {"left", "right"}) <= 1, names
        for p in names:
            try:
                os.stat(p)
            except FileNotFoundError:
                pass
    return loop


@operation
def path_limit():
    p = "./" * 2047 + "x"
    assert len(os.fsencode(p)) == 4095
    put(p, "A")
    try:
        os.stat(p + "a")
    except OSError as e:
        assert e.errno == errno.ENAMETOOLONG
    else:
        raise AssertionError("PATH_MAX not enforced")
    assert os.listdir(".") == ["x"]


@operation
def map_hold(path, inode):
    global mapping
    assert mapping is None
    assert 24576 // mmap.PAGESIZE * mmap.PAGESIZE >= 16384, "tail shares a retained page"
    with open(path, "rb") as f:
        st = os.fstat(f.fileno())
        assert (st.st_ino, st.st_size) == (inode, 32768)
        mapping = mmap.mmap(f.fileno(), 32768, flags=mmap.MAP_SHARED, prot=mmap.PROT_READ)


@operation
def map_shrink(path, inode):
    with open(path, "r+b", buffering=0) as f:
        assert os.fstat(f.fileno()).st_ino == inode
        os.ftruncate(f.fileno(), 16384)
        os.fsync(f.fileno())
        assert os.fstat(f.fileno()).st_size == 16384


@operation
def map_probe():
    # A fault before the retained-prefix marker is not a successful tail probe.
    import resource
    import signal

    global mapping
    assert mapping is not None
    rd, wr = os.pipe()
    try:
        pid = os.fork()
        if not pid:
            try:
                os.close(rd)
                resource.setrlimit(resource.RLIMIT_CORE, (0, 0))
                signal.signal(signal.SIGBUS, signal.SIG_DFL)
                if mapping[:4096] != b"A" * 4096:
                    os._exit(2)
                os.write(wr, b"P")
                os.write(wr, mapping[24576:24577])
                os._exit(0)
            except BaseException:
                os._exit(3)
        code = os.waitstatus_to_exitcode(os.waitpid(pid, 0)[1])
        os.close(wr)
        wr = None
        data = os.read(rd, 3)
        if data == b"P" and code == -signal.SIGBUS:
            return dict(tail_signal=int(signal.SIGBUS), tail_byte=None)
        if len(data) == 2 and data[:1] == b"P" and code == 0:
            return dict(tail_signal=0, tail_byte=data[1])
        raise AssertionError(("invalid held mapping result", code, data))
    finally:
        if wr is not None:
            os.close(wr)
        os.close(rd)
        mapping.close()
        mapping = None


@operation
def sample_fd(count):
    seen = set()
    for _ in range(count):
        held_data = os.pread(held.fileno(), 4096, 0)
        with open("x", "rb") as f:
            reopened = f.read()
        for data in (held_data, reopened):
            assert data in (b"A" * 4096, b"B" * 4096), (len(data), data[:8], data[-8:])
            seen.add(data[0])
        time.sleep(0.003)
    return sorted(seen)


@operation
def sync_write():
    with open("x", "r+b", buffering=0) as f:
        assert os.pwrite(f.fileno(), b"B" * 4096, 0) == 4096
        os.fsync(f.fileno())


@operation
def manifest():
    return sorted((name, os.lstat(name).st_ino, os.lstat(name).st_size) for name in os.listdir("."))


@operation
def mixed(p, k):
    with open(p, "r+b", buffering=0) as f:
        for i in range(16):
            idx = (i * 7) % 16
            off = (idx * 3 + k) * MiB
            assert os.pwrite(f.fileno(), bytes([65 + k]) * MiB, off) == MiB
            assert os.pread(f.fileno(), MiB, 48 * MiB + idx * MiB) == b"Z" * MiB
        os.fsync(f.fileno())


@operation
def direct_check(p, v):
    with mmap.mmap(-1, MiB) as buf:
        f = os.open(p, os.O_DIRECT | os.O_RDONLY)
        try:
            for i in range(64):
                assert os.preadv(f, [buf], i * MiB) == MiB
                assert buf[:] == v.encode() * MiB
            assert os.preadv(f, [buf], 64 * MiB) == 0
        finally:
            os.close(f)


MiB = 1024**2


def fixture():
    target = Path(os.environ["MATRIX_DISK"])
    assert (
        target.parent.parent == Path("/tmp")
        and target.parent.name.startswith("matrix-disk.")
        and target.name == "volume"
    )
    assert target.is_mount() and target.stat().st_uid == os.getuid()
    kind = sp.check_output(
        ["findmnt", "-n", "-o", "SOURCE,FSTYPE", "-M", target], text=True
    ).split()
    assert kind[0].startswith("/dev/loop") and kind[1] == "ext4", kind
    assert 200 * MiB < os.statvfs(target).f_blocks * os.statvfs(target).f_frsize <= 256 * MiB
    return target


@operation
def pressure(free_percent):
    target = fixture()
    pad = target / "pressure"
    if free_percent is None:
        pad.unlink(missing_ok=True)
    else:
        assert free_percent in (1, 4, 9)
        info = os.statvfs(target)
        size = (info.f_bavail - info.f_blocks * free_percent // 100) * info.f_frsize
        assert 0 < size <= 256 * MiB
        with pad.open("xb") as f:
            os.posix_fallocate(f.fileno(), 0, size)
    time.sleep(5)
    st = os.statvfs(target)
    return st.f_bavail / st.f_blocks


@operation
def empty_set(n):
    for i in range(n):
        with open("item%04d" % i, "xb"):
            pass


@operation
def churn(k, n):
    for i in range(k, n, 2):
        p = "item%04d" % i
        os.rename(p, p + ".new")
        with open(p + ".tmp", "xb"):
            pass
        os.unlink(p + ".tmp")


@operation
def pages(n):
    count = 0
    for i in range(12):
        with os.scandir(".") as it:
            names = set()
            for ent in it:
                assert ent.name not in names, ent.name
                names.add(ent.name)
                if count % 8 == 0:
                    try:
                        ent.stat()
                    except FileNotFoundError:
                        pass
                count += 1
        assert len(names) <= n * 2
    return count


@operation
def tree_reader(n):
    seen = 0
    for _ in range(n):
        for prefix in ("left", "right"):
            try:
                f = open(prefix + "/data", "rb")
            except FileNotFoundError:
                continue
            with f:
                s = os.fstat(f.fileno())
                assert f.read() == b"R" * 8193 and s.st_size == 8193
                assert s.st_ino == os.fstat(f.fileno()).st_ino
                seen += 1
    assert seen
    return seen


def race_payload(actor, seq):
    # Differentiate every version, including two writes from the same client.
    tag = f"{actor}:{seq:06d}".encode("ascii")
    return tag * 512


@operation
def race_unlink():
    start = time.time_ns()
    try:
        os.unlink("x")
        code = 0
    except OSError as exc:
        code = exc.errno
    return [start, time.time_ns(), code]


@operation
def unlink_create(actor, iterations=40):
    events = []
    for seq in range(iterations):
        deleted = race_unlink()
        row = {"seq": seq, "unlink": deleted}
        events.append(row)
        if deleted[2] not in (0, errno.ENOENT):
            break
        start = time.time_ns()
        try:
            fd = os.open("x", os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o666)
        except OSError as exc:
            row["open"] = [start, time.time_ns(), exc.errno]
            if exc.errno == errno.EEXIST:
                continue
            break
        row["open"] = [start, time.time_ns(), 0]
        try:
            with os.fdopen(fd, "wb", buffering=0) as f:
                row["ino"] = os.fstat(fd).st_ino
                row["bytes"] = f.write(race_payload(actor, seq))
                os.fsync(fd)
        except OSError as exc:
            row["io_errno"] = exc.errno
            break
    return events


@operation
def race_view():
    try:
        fd = os.open("x", os.O_RDONLY)
    except FileNotFoundError:
        return None
    try:
        ino = os.fstat(fd).st_ino
        data = os.pread(fd, 4097, 0)
    finally:
        os.close(fd)
    if not data:
        return [ino, "empty"]
    if len(data) == 4096 and data[:2] in (b"A:", b"B:") and data[2:8].isdigit():
        actor, seq = chr(data[0]), int(data[2:8])
        if data == race_payload(actor, seq):
            return [ino, actor, seq]
    return [ino, "invalid", len(data), hashlib.sha256(data).hexdigest()]


@operation
def mapped_race():
    with open("x", "r+b") as f, mmap.mmap(f.fileno(), 8192, flags=mmap.MAP_SHARED) as m:
        for _ in range(30):
            m[:4096] = b"M" * 4096
            m.flush(0, 4096)
            time.sleep(0.005)


@operation
def preallocate():
    with open("x", "r+b", buffering=0) as f:
        os.posix_fallocate(f.fileno(), 4096, 8192)
        os.fsync(f.fileno())


@operation
def pending_stage():
    disk = fixture() / log.name
    assert disk.is_dir()
    return sum(1 for directory in disk.rglob("stage") for p in directory.rglob("*") if p.is_file())
