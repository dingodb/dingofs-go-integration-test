"""POSIX probes executed on an isolated mount, with no fault injection commands."""


def size(value):
    if isinstance(value, int):
        return value
    m = re.fullmatch(r"(\d+)([KMG]?)B?", str(value).upper())
    return int(m[1]) * 1024 ** ("", "K", "M", "G").index(m[2])


def payload(name, n):
    return hashlib.shake_256((req["run"] + str(name)).encode()).digest(n)


def location(directory, relative):
    name = Path(relative)
    require(not name.is_absolute() and ".." not in name.parts and name.parts, "invalid data path")
    return directory / name


def open_writer(path, mode, reopen_empty):
    try:
        stream = path.open(mode)
    except FileExistsError:
        if not reopen_empty:
            raise
        # A lost create reply can leave the single writer's private staging
        # file behind. Never replay a write, fsync or rename.
        import stat
        fd = os.open(path, os.O_WRONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
        stream = os.fdopen(fd, "wb")
        try:
            info = os.fstat(fd)
            require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1 and
                    info.st_size == 0, "unexpected pending file")
        except Exception:
            stream.close()
            raise
    return stream


def write(path, data, mode="wb", reopen_empty=False):
    stage = "mkdir"
    try:
        path.parent.mkdir(exist_ok=True, parents=True)
        stage = "open_exclusive" if mode == "xb" else "open"
        with open_writer(path, mode, reopen_empty) as f:
            stage = "write"
            require(f.write(data) == len(data), "short write")
            stage = "flush"
            f.flush()
            stage = "fsync"
            os.fsync(f.fileno())
            stage = "close"
    except OSError as exc:
        exc.io_stage = stage
        raise


def publish(path, data, create_eexist_retries=0):
    tmp = path.with_name(path.name + ".pending")
    write(tmp, data, reopen_empty=create_eexist_retries == 1)
    tmp.replace(path)


def rolling_failure(exc, operation, path, target=None):
    # Never retry a mutation. Only inspect names after the failure, under
    # the existing worker lease and watchdog. Preserve cancellation fences.
    if isinstance(exc, (TimeoutError, InterruptedError)):
        raise exc
    def state(item):
        try:
            info = item.lstat()
            return f"inode={info.st_ino},size={info.st_size},nlink={info.st_nlink}"
        except (TimeoutError, InterruptedError):
            raise
        except OSError as probe:
            return f"errno={probe.errno}"
    stage = getattr(exc, "io_stage", "rename" if target is not None else "unknown")
    message = (f"{operation} stage={stage} errno={exc.errno} time_ns={time.time_ns()} "
               f"name={path.name} file[{state(path)}] parent[{state(path.parent)}]")
    if target is not None:
        message += f" target[{state(target)}]"
    raise RollingIOError(message) from exc


def same(path, data):
    require(path.read_bytes() == data, "wrong content or length")


def marker(a, hold=True):
    if "barrier" not in a or (role != a["leader"] and not a.get("local_restart_gate")):
        return
    gate = root / a["barrier"]
    gate.touch()
    if hold:
        wait(gate.with_suffix(".release").exists, a.get("timeout", 900))


def probe_stats(fn, metrics_required):
    if not metrics_required:
        return fn()
    args = [req["dingo"], "fs", "stats", str(mount), "-c", "6", "-i", "1s", "--schema", "ufbor", "-v"]
    proc = subprocess.Popen(args, pass_fds=worker_fds(), stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
    try:
        time.sleep(1.1)
        data = fn()
        lines = proc.communicate(timeout=15)[0].decode().splitlines()
        require(proc.returncode == 0, "missing IO stats")
    finally:
        if proc.poll() is None:
            proc.terminate()
            proc.wait(timeout=5)
    columns = ("cpu mem rbuf wbuf fuse_ops latency fuse_read fuse_write blockcache_load "
               "blockcache_stage blockcache_cache object_get gets get_lat object_put puts "
               "put_lat remotecache_load remotecache_stage remotecache_cache hit").split()
    rows = [x.replace("|", " ").split() for x in lines if re.match(r"^\s*\|?\s*\d", x)]
    rows = [row for row in rows if len(row) >= len(columns)]
    require(rows, "no stats samples")
    for key, value in metrics_required.items():
        observations = [float(row[columns.index(key)].rstrip("KMG%")) for row in rows]
        require(value in ("=0", ">0") and (max(observations) > 0) == (value == ">0"),
                "failed metric " + key)
    return data


def data_io(op, path, a, v):
    if op.startswith("fio"):
        path.parent.mkdir(parents=True, exist_ok=True)
        if op == "fio_verify_optional_after_crash" and (not path.exists() or path.stat().st_size == 0):
            return {}
        writing = op == "fio_write"
        cmd = ["fio", "--name=fault", "--filename=" + str(path), "--size=" + a["size"],
               "--bs=" + a["bs"], "--rw=" + a["rw"], "--verify=" + a["verify_data"],
               "--verify_fatal=1", "--output-format=json", "--ioengine=sync",
               "--end_fsync=" + str(int(a.get("end_fsync", writing))),
               "--do_verify=" + str(int(not writing))]
        if not writing:
            cmd.extend(["--verify_only=1", "--allow_file_create=0"])
        job = json.loads(run(*cmd, timeout=570))["jobs"][0]
        report = job["write" if writing else "read"]
        require(not job["error"] and report["io_bytes"] == size(a["size"]) and
                report["bw"] >= v.get("bw_mb_min", 0) * 1024, "fio verification")
        return {}
    block = size(a.get("bs", "1M"))
    def transfer():
        if op == "dd_write_with_verify":
            path.parent.mkdir(parents=True, exist_ok=True)
            digest = hashlib.sha256()
            with path.open("wb") as out:
                for i in range(a["count"]):
                    data = payload(str(path.name) + str(i), block)
                    require(out.write(data) == block, "short write")
                    digest.update(data)
                out.flush()
                os.fdatasync(out.fileno())
            return dict(sha256=digest.hexdigest(), size=block*a["count"])
        if a.get("direct"):
            proc = subprocess.Popen(["dd", "if=" + str(path), "iflag=direct",
                                     "bs=" + str(block), "status=none"], stdout=subprocess.PIPE,
                                    stderr=subprocess.PIPE, pass_fds=worker_fds())
            stream = proc.stdout
        else:
            proc = None
            stream = path.open("rb")
        digest = hashlib.sha256()
        n = 0
        with stream:
            for data in iter(lambda: stream.read(block), b""):
                digest.update(data)
                n += len(data)
        if proc:
            detail = proc.stderr.read().decode(errors="replace").strip()
            require(proc.wait() == 0, f"direct read failed after {n} bytes: {detail[-100:]}")
        require(n and digest.hexdigest() == a.get("expected"), "read checksum mismatch")
        return dict(sha256=digest.hexdigest(), size=n)
    return probe_stats(transfer, v)


def expected_failure(path, a, v, allow_valid=False):
    if a["operation"] != "read":
        path.parent.mkdir(parents=True, exist_ok=True)
    require(path.parent.is_dir(), "missing storage test parent")
    time.sleep(a.get("delay_s", 0))
    allowed = {int(x) for x in str(a.get("allowed_errno", v.get("errno", 5))).split(",")}
    start_at = time.monotonic()
    result = {}
    try:
        if a["operation"] == "read":
            data = path.read_bytes()
            if allow_valid:
                # The controller records the returned digest and samples the
                # proxy before recovery, including on a mismatching GET.
                result = dict(sha256=hashlib.sha256(data).hexdigest(), size=len(data))
            else:
                require(a.get("allow_empty_file") and not data, "unexpected visible data")
        else:
            data = payload(path.name, size(a["size"]))
            if a["operation"] == "atomic_publish":
                publish(path, data)
            else:
                write(path, data, "ab" if a["operation"] == "append" else "wb")
            raise RuntimeError("operation unexpectedly succeeded")
    except OSError as exc:
        require(exc.errno in allowed, "unexpected storage errno " + str(exc.errno))
        result["errno"] = exc.errno
    require(time.monotonic() - start_at <= min(a["deadline_s"], v.get("max_elapsed_s",
            a.get("max_elapsed_s", a["deadline_s"]))), "error deadline")
    return result


def interrupted(op, path, a):
    n = a.get("block_size", 1048576)
    count = a.get("total_blocks") or size(a["size"]) // n
    path.parent.mkdir(exist_ok=True, parents=True)
    digest = hashlib.sha256()
    hit = False
    try:
        with path.open("wb", buffering=0) as stream:
            for i in range(count):
                data = payload(i, n)
                require(stream.write(data) == n, "short interrupted write")
                digest.update(data)
                if (a.get("phase", "during_write") == "during_write" and
                        i+1 == a.get("trigger_blocks", size(a.get("trigger_after", "8M"))//n)):
                    if op == "kill_client_during_write":
                        # The length lower bound is only durable after a successful
                        # checkpoint. Keep writing while the controller sends SIGKILL.
                        os.fsync(stream.fileno())
                        marker(a, hold=False)
                    else:
                        marker(a)
                    hit = True
                time.sleep(a.get("delay_ms", 0)/1000)
            if a.get("phase") == "before_fsync":
                hit = True
                marker(a)
            os.fsync(stream.fileno())
            if a.get("phase") == "after_fsync":
                hit = True
                marker(a)
    except OSError as exc:
        if op == "kill_client_during_write" and hit and exc.errno in (5, 107, 103, 9):
            return {}
        raise
    require(hit and op != "kill_client_during_write", "write missed trigger")
    return dict(sha256=digest.hexdigest(), size=count*n)


def recovery_objects(a, folder, expected, retained):
    """Check the two parent directories, both hardlink groups and the cut file."""
    import stat
    left, right = folder / "left", folder / "right"
    moved, live = left / "move", right / "live"
    alias, previous, cut = left / "alias", right / "previous", left / "cut"
    original = payload("cut-" + str(a["seed"]), len(expected))
    short = original[:len(original)//2]
    require(0 < len(short) < len(original), "invalid truncate fixture")

    def sync(path):
        fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW)
        try:
            os.fsync(fd)
        finally:
            os.close(fd)

    if a["action"] == "prepare":
        left.mkdir()
        right.mkdir()
        for path, data in ((moved, expected), (live, retained), (cut, original)):
            with path.open("xb") as stream:
                require(stream.write(data) == len(data), "short write to " + path.name)
                stream.flush()
                os.fsync(stream.fileno())
        os.link(moved, alias)
        os.link(live, previous)
        for path in (moved, live, left, right, folder):
            sync(path)
        source, old, initial = moved.lstat(), live.lstat(), cut.lstat()
        require(source.st_nlink == old.st_nlink == 2 and source.st_ino != old.st_ino
                and alias.lstat().st_ino == source.st_ino and previous.lstat().st_ino == old.st_ino,
                "bad links before rename")
        same(cut, original)
        moved.replace(live)
        with cut.open("r+b") as stream:
            stream.truncate(len(short))
            os.fsync(stream.fileno())
        for path in (live, previous, left, right, folder):
            sync(path)
        require(live.lstat().st_ino == source.st_ino and previous.lstat().st_ino == old.st_ino
                and cut.lstat().st_ino == initial.st_ino, "mutation replaced an inode")

    for parent, names in ((left, ["alias", "cut"]), (right, ["live", "previous"])):
        require(stat.S_ISDIR(parent.lstat().st_mode)
                and sorted(p.name for p in parent.iterdir()) == names, "bad entries: " + parent.name)
    try:
        moved.lstat()
    except FileNotFoundError:
        pass
    else:
        raise RuntimeError("old source is visible")
    for path, links, data in ((alias, 2, expected), (live, 2, expected),
                              (previous, 1, retained), (cut, 1, short)):
        info = path.lstat()
        require(stat.S_ISREG(info.st_mode) and info.st_nlink == links,
                "bad type or link count: " + path.name)
        same(path, data)
    require(live.lstat().st_ino == alias.lstat().st_ino
            and len({p.lstat().st_ino for p in (live, previous, cut)}) == 3,
            "bad recovered aliases")
    return left, right, live, previous, alias, cut


def reextend_recovered(a, folder):
    # A separate request after the controller accepted the read-only manifest.
    # Recheck it before opening the existing short file without O_CREAT.
    verified = directory_boundary(dict(a, action="verify"), folder)
    require(verified["directory_digest"] == a["baseline"], "changed before re-extension")
    path = folder / "left" / "cut"
    info = path.lstat()
    fd = os.open(path, os.O_RDWR | os.O_NOFOLLOW)
    with os.fdopen(fd, "r+b") as stream:
        require(os.path.samestat(info, os.fstat(fd)), "cut inode changed")
        stream.truncate(a["payload_size"])
        os.fsync(fd)
    want = payload("cut-" + str(a["seed"]), a["payload_size"])[:info.st_size]
    same(path, want + bytes(a["payload_size"] - len(want)))
    require(path.lstat().st_ino == info.st_ino, "extension changed identity")
    return dict(zero_tail=True)


def recovery_xattrs(path, prepare):
    # Use an existing file so a failed rename cannot be hidden by re-creation.
    values = {"user.dur_keep": b"unchanged", "user.dur_update": b"new\x00value",
              "user.dur_added": b"added"}
    removed = "user.dur_removed"
    if prepare:
        with path.open("r+b") as stream:
            fd = stream.fileno()
            os.setxattr(fd, "user.dur_keep", values["user.dur_keep"])
            os.setxattr(fd, "user.dur_update", b"old")
            os.setxattr(fd, removed, b"obsolete")
            os.fsync(fd)
            require(os.getxattr(fd, removed) == b"obsolete" and
                    os.getxattr(fd, "user.dur_update") == b"old", "missing initial xattrs")
            os.setxattr(fd, "user.dur_added", values["user.dur_added"])
            os.setxattr(fd, "user.dur_update", values["user.dur_update"])
            os.removexattr(fd, removed)
            os.fsync(fd)
    keys = {k for k in os.listxattr(path) if k.startswith("user.dur_")}
    require(keys == set(values), f"unexpected recovery xattrs: {sorted(keys)}")
    for key, expected in values.items():
        require(os.getxattr(path, key) == expected, "wrong recovery xattr: " + key)
    try:
        os.getxattr(path, removed)
    except OSError as exc:
        if exc.errno != errno.ENODATA:
            raise
    else:
        raise RuntimeError("deleted xattr still readable")


def directory_boundary(a, folder):
    import stat
    # The initial names must themselves be durable before testing the delta.
    # Verification is read-only, including when an expected name is absent.
    expected = payload(a["seed"], a["payload_size"])
    retained = payload("retained-" + str(a["seed"]), a["payload_size"])

    def create(name, data):
        with (folder / name).open("xb") as f:
            require(f.write(data) == len(data), "short write to " + name)
            f.flush()
            os.fdatasync(f.fileno())

    created = {}

    def create_dir(name):
        path = folder / name
        path.mkdir()
        fd = os.open(path, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            os.fchmod(fd, 0o750)
            os.fsync(fd)
            created[name] = os.fstat(fd).st_ino
        finally:
            os.close(fd)

    require(a["action"] in ("prepare", "verify"), "invalid directory action")
    if a["action"] == "prepare":
        folder.mkdir(parents=True, exist_ok=True)
        fd = os.open(folder, os.O_RDONLY | os.O_DIRECTORY)
        try:
            create("source", expected)
            create("removed", b"obsolete")
            create_dir("survivor")
            create_dir("obsolete-dir")
            os.fsync(fd)
            create("retained", retained)
            source = folder / "source"
            initial = source.lstat()
            source.rename(folder / "final")
            require(os.path.samestat(initial, (folder / "final").lstat()),
                    "rename changed source identity")
            (folder / "removed").unlink()
            create_dir("new-dir")
            require(len(set(created.values())) == 3 and min(created.values()) > 0,
                    "invalid initial directory identities")
            (folder / "obsolete-dir").rmdir()
            os.fsync(fd)
        finally:
            os.close(fd)

    extra = recovery_objects(a, folder, expected, retained)
    names = sorted(entry.name for entry in folder.iterdir())
    require(names == ["final", "left", "new-dir", "retained", "right", "survivor"], f"unexpected directory entries: {names}")
    for name, data in (("final", expected), ("retained", retained)):
        path = folder / name
        require(not path.is_symlink() and path.is_file(), "invalid file: " + name)
        same(path, data)
    recovery_xattrs(folder / "retained", a["action"] == "prepare")
    directories = []
    for name in ("new-dir", "survivor"):
        path = folder / name
        info = path.lstat()
        require(stat.S_ISDIR(info.st_mode) and stat.S_IMODE(info.st_mode) == 0o750
                and info.st_ino > 0 and not any(path.iterdir()), "invalid directory: " + name)
        if a["action"] == "prepare":
            require(info.st_ino == created[name], "directory replaced before fault: " + name)
        directories.append((name, info.st_ino, info.st_mode))
    require(directories[0][1] != directories[1][1], "directory identities collide")
    for name in ("source", "removed", "obsolete-dir"):
        try:
            (folder / name).lstat()
        except FileNotFoundError:
            continue
        raise RuntimeError("old name is still accessible: " + name)
    # Reads can change atime. Other attributes must survive the restart.
    manifest = []
    for path in (folder, folder / "final", folder / "retained", folder / "new-dir", folder / "survivor", *extra):
        st = path.lstat()
        require(st.st_ino > 0 and st.st_nlink > 0, "missing identity: " + path.name)
        manifest.append([str(path.relative_to(folder)), st.st_ino, st.st_mode, st.st_nlink,
                         st.st_uid, st.st_gid, st.st_size, st.st_mtime_ns, st.st_ctime_ns])
    # Keep 64-bit inode and nanosecond fields exact through the Go JSON transport.
    fields = ("inode", "mode", "nlink", "uid", "gid", "size", "mtime_ns", "ctime_ns")
    details = {row[0]: dict(zip(fields, map(str, row[1:]))) for row in manifest}
    return dict(directory_digest=hashlib.sha256(json.dumps(manifest).encode()).hexdigest(),
                directory_attributes=details)


def disk_boundary(a, folder):
    path = folder / "published"
    data = payload("disk", a["payload_mb"] << 20)
    if a["action"] == "attempt":
        try:
            publish(path, data)
        except OSError as exc:
            require(exc.errno in (5, 28, 30) and not path.exists(), "unexpected disk failure")
            save("publish", {"published": False})
        else:
            save("publish", {"published": True})
    if load("publish")["published"]:
        same(path, data)
    else:
        require(not path.exists(), "failed publication visible")


def workload(op, a, v):
    if req.get("id") in ("TC-FAULT-CONSISTENCY-016", "TC-FAULT-CONSISTENCY-017") and op in (
            "prepare_writeback", "capture_writeback", "wait_writeback_progress", "capture_replay_remainder", "verify_writeback_replay", "verify_writeback_file"):
        return writeback_probe(op, a)
    if op == "s3_mount_or_io_expect_error":
        start("client", a)
    check_mount()
    if req.get("id") in ("TC-FAULT-CONSISTENCY-015", "TC-FAULT-DUR-META-01", "TC-FAULT-DUR-META-02"):
        if op in ("kill_client_during_write", "kill_mds_during_metadata"):
            return crash_stream(a)
        if op == "verify_crash_manifest":
            return verify_crash(a["manifest"])
    if op.startswith("mds_switch_"):
        return switch_workload(op, a)
    if op == "rebalance_gate":
        return reader_gate(a)
    if op in ("rebalance_reader", "rebalance_publish"):
        path = location(location(base, a["scenario_root"]), a["filename"])
        if op == "rebalance_publish":
            publish(path, payload(1 if a["phase"] == "start" else 2, size(a["size"])))
            return {}
        require("--fuse_enable_direct_io=true" in (root / "client.conf").read_text().splitlines(),
                "continuous reader requires FUSE direct I/O")
        return continuous_reads(path, a)
    if op in ("cleanup_dfs_scenario", "cleanup_client_data"):
        if base.exists():
            shutil.rmtree(base)
        return {}
    if op == "prepare_stat_probe":
        location(base, a["relative_path"]).mkdir(parents=True, exist_ok=False)
        return {}
    if op in ("metadata_probe", "metadata_retry"):
        path = base / "recovery-probe"
        if a.get("operation") == "stat":
            location(base, a["relative_path"]).stat()
        elif op == "metadata_retry" and path.exists():
            same(path, b"proof")
        else:
            write(path, b"proof", "xb")
        return {}
    if op == "dur_disk_verify_fault_evidence":
        def log_match():
            return any(re.search(a["error_pattern"], path.read_text(errors="replace"))
                       for path in (root / "logs").rglob("*") if path.is_file())
        wait(log_match, a["timeout"])
        return {}
    folder = location(base, a.get("scenario_root", "files"))
    path = location(folder, a.get("filename", "target"))
    if op in ("dd_read_with_verify", "dd_write_with_verify", "fio_write", "fio_read",
              "fio_verify_optional_after_crash", "fault_corrupt_local_cache_read"):
        return data_io(op, path, a, v)
    if op in ("s3_mount_or_io_expect_error", "s3_io_expect_error", "s3_io_verify_error_or_valid_data"):
        return expected_failure(path, a, v, op == "s3_io_verify_error_or_valid_data")
    if op == "verify_file_absent":
        require(not path.exists(), "failed file is visible")
    elif op == "verify_interrupted_write":
        n = path.stat().st_size
        require(a["min_size"] <= n <= a["max_size"], f"interrupted size={n}, expected {a['min_size']}..{a['max_size']}")
        block_size = a.get("block_size", 1048576)
        with path.open("rb") as src:
            # A short read must not advance the writer's payload block index.
            for i, start in enumerate(range(0, n, block_size)):
                expected = payload(i, min(block_size, n - start))
                pos = 0
                while pos < len(expected):
                    data = src.read(len(expected) - pos)
                    require(data, f"early EOF at offset {start + pos}, expected {n} bytes")
                    require(data == expected[pos:pos + len(data)], f"torn prefix at offset {start + pos}")
                    pos += len(data)
            require(src.read(1) == b"", f"read beyond declared size {n}")
    elif op in ("kill_client_during_write", "kill_isolated_cache_during_eviction_write",
                "fault_path_loss_during_write"):
        return interrupted(op, path, a)
    elif op == "dur_dir_fsync_boundary":
        if a["action"] == "reextend":
            return reextend_recovered(a, folder)
        return directory_boundary(a, folder)
    elif op == "dur_disk_atomic_publish":
        disk_boundary(a, folder)
    else:
        multi(op, a, folder, path)
    return {}


def archive_round(folder, index, count, pool):
    from zipfile import ZipFile
    import stat
    source, restored = folder / "source", folder / "restored"
    source.mkdir()
    restored.mkdir()
    expected = {"small-" + str(i): payload((index, i), 4096) for i in range(count)}
    def exclusive(path, value):
        try:
            write(path, value, "xb")
        except OSError as exc:
            rolling_failure(exc, f"archive round={index + 1} dir={path.parent.name}", path)
    def create(name):
        exclusive(source / name, expected[name])
    list(pool.map(create, expected))
    archive = folder / "files.zip"
    with archive.open("xb") as out:
        with ZipFile(out, "w") as bundle:
            for name in expected:
                bundle.write(source / name, name)
        out.flush()
        os.fsync(out.fileno())
    with ZipFile(archive) as bundle:
        require(bundle.namelist() == list(expected), "archive member mismatch")
        for name, value in expected.items():
            require(bundle.getinfo(name).file_size == len(value), "archive size mismatch")
            exclusive(restored / name, bundle.read(name))
    for directory in (source, restored):
        require({f.name for f in directory.iterdir()} == set(expected), "directory mismatch")
        for name, value in expected.items():
            f = directory / name
            info = f.lstat()
            require(stat.S_ISREG(info.st_mode) and info.st_size == len(value), "metadata mismatch")
            same(f, value)
            f.unlink()
        directory.rmdir()
    archive.unlink()


def verify_version(path, expected, previous, phase, seconds, deadline, draining, observations):
    """Only exact historical payloads may converge. Unknown bytes fail on first sight."""
    start = time.monotonic()
    end = min(deadline, start + seconds) if seconds else deadline
    require(start < end, "cache verification deadline")
    stats = observations[phase] = dict(reads=0, limit_s=seconds)
    while True:
        require(not draining.exists(), "cache verification cancelled by cleanup")
        actual = path.read_bytes()
        now = time.monotonic()
        stats.update(reads=stats["reads"] + 1, elapsed_ms=round((now - start) * 1000))
        if actual == expected and now < end:
            stats["last_version"] = "expected"
            return
        version = next((name for name, data in previous.items() if actual == data), "unknown")
        if actual == expected:
            version = "late"
        if "first" not in stats or version == "unknown":
            sample = dict(version=version, size=len(actual), sha256=hashlib.sha256(actual).hexdigest(),
                          elapsed_ms=stats["elapsed_ms"])
            stats.setdefault("first", sample)
            if version == "unknown":
                if phase == "truncate" and len(actual) > len(expected):
                    # Describe the original read without probing again or extending the deadline.
                    tail = memoryview(actual)[len(expected):]
                    sample.update(expected_size=len(expected), prefix_matches=actual.startswith(expected),
                                  tail_bytes=len(tail), tail_all_zero=not any(tail))
                stats["unexpected"] = sample
        stats["last_version"] = version
        if seconds and version in previous and now < end:
            time.sleep(min(.05, end - now))
            now = time.monotonic()
            stats["elapsed_ms"] = round((now - start) * 1000)
        if not seconds or version == "unknown" or now >= end:
            # Keep recovery prefixes recognizable by the controller.
            prefix = (f"stale_base={version == 'base'}, size={len(actual)}, expected={len(expected)}"
                      if phase == "rewrite" else
                      f"truncate mismatch: got {len(actual)}, expected {len(expected)} bytes")
            raise RuntimeError(f"{prefix}, version={version}, elapsed_ms={stats['elapsed_ms']}")


TRANSIENT_READ_ERRORS = {errno.ENOENT, errno.EIO, errno.EAGAIN, errno.ECONNABORTED,
                         errno.ENOTCONN, errno.ETIMEDOUT}


def retry_probe(probe, phase, seconds, interval, deadline, draining, observations):
    """Read-only probes return None while waiting for a namespace transition."""
    require(seconds >= 0 and interval > 0, "invalid read retry settings")
    start = time.monotonic()
    require(start < deadline, f"{phase} deadline")
    end = min(deadline, start + seconds) if seconds else deadline
    retries = 0
    while True:
        require(not draining.exists(), f"{phase} cancelled by cleanup")
        error = None
        try:
            result = probe()
        except OSError as exc:
            # Watchdog timeouts have no errno. Do not mask cancellation.
            if exc.errno not in TRANSIENT_READ_ERRORS or not seconds:
                raise
            error = exc.errno
            result = None
        now = time.monotonic()
        if result is not None and not retries:
            # A successful first read is subject to the workflow deadline.
            # The retry budget only applies when the first probe fails.
            require(now < deadline, f"{phase} completed after deadline")
            return result
        stats = observations.setdefault(phase, dict(retries=0, limit_s=seconds))
        stats["elapsed_ms"] = round((now - start) * 1000)
        if result is not None:
            require(now < end, f"{phase} recovered after deadline")
            return result
        if error is not None:
            stats.setdefault("first_errno", error)
            stats["last_errno"] = error
        else:
            stats["present_reads"] = stats.get("present_reads", 0) + 1
        detail = f"errno={error}" if error else "source still present"
        if seconds and now < end:
            time.sleep(min(interval, end - now))
        now = time.monotonic()
        if not seconds or now >= end:
            stats["elapsed_ms"] = round((now - start) * 1000)
            raise RuntimeError(f"{phase} exhausted {detail} attempts={retries+1} limit={seconds}s")
        retries += 1
        stats["retries"] += 1


def absent(path):
    try:
        path.lstat()
    except FileNotFoundError:
        return True
    return None


def multi(op, a, folder, path):
    cohort = a["cohort"]
    leader = cohort[0] == role
    phase = a.get("phase")
    control = folder / (".sync-" + a["token"])
    control.mkdir(exist_ok=True, parents=True)
    deadline = time.monotonic() + a.get("timeout", 300)
    draining = root / "draining"
    observations = a.get("_observations", {})

    def barrier(tag):
        (control / (tag + role)).touch()
        def arrived():
            # A peer may already have failed. Only interrupt waiting, never
            # interrupt a mutation or discard the evidence hold.
            require(not (root / "draining").exists(), "peer barrier cancelled by cleanup")
            return all((control / (tag + r)).exists() for r in cohort)
        wait(arrived, max(1, deadline-time.monotonic()))

    def sync(tag, produce, check):
        if leader:
            produce()
        barrier(tag)
        if not leader:
            try:
                check()
            except RuntimeError as exc:
                raise RuntimeError(f"{tag}: {exc}") from exc
        barrier(tag + "done")

    def checkpoint():
        marker(a, False)

    released_at = None

    def unfinished():
        nonlocal released_at
        if "barrier" not in a:
            return False
        require(time.monotonic() < deadline, "fault window deadline")
        if a.get("local_restart_gate"):
            return not (root / (a["barrier"] + ".release")).exists()
        if leader and (root / (a["barrier"] + ".release")).exists():
            if released_at is None:
                released_at = time.monotonic()
            if time.monotonic() - released_at >= a.get("min_fault_seconds", 0):
                (control / "released").touch()
        return not (control / "released").exists()

    if op == "dfs_small_file_storm":
        checkpoint()
        rounds = 0
        from concurrent.futures import ThreadPoolExecutor
        def small_file(i):
            f = folder / ("small-" + str(i))
            data = payload((rounds, i), 4096)
            publish(f, data)
            same(f, data)
            f.unlink()
        # Keep rounds ordered and each file's publish/read/unlink sequence intact.
        with ThreadPoolExecutor(max_workers=16) as pool:
            while rounds < a["rounds"] or unfinished():
                require(not (root / "draining").exists(), "small file storm cancelled by cleanup")
                if a.get("archive_storm"):
                    archive_round(folder, rounds, a["file_count"], pool)
                else:
                    list(pool.map(small_file, range(a["file_count"])))
                rounds += 1
    elif op == "s3_fsync_failure_visibility_before_close":
        path.parent.mkdir(parents=True, exist_ok=True)
        if leader:
            stream = path.open("wb", buffering=0)
            failed_sync = False
            try:
                data = payload("failed", size(a["size"]))
                require(stream.write(data) == len(data), "short write before fsync")
                try:
                    os.fsync(stream.fileno())
                except OSError as exc:
                    require(exc.errno == errno.EIO, "unexpected fsync errno")
                    failed_sync = True
                else:
                    raise RuntimeError("fsync succeeded unexpectedly")
                barrier("open")
                barrier("checked")
            finally:
                try:
                    stream.close()
                except OSError as exc:
                    # A failed flush leaves this handle sticky-broken (ADR-0003).
                    if not failed_sync or exc.errno != errno.EIO:
                        raise
        else:
            barrier("open")
            try:
                require(not path.read_bytes(), "failed data visible before close")
            except OSError as exc:
                require(exc.errno in (2, 5), "unexpected reader errno")
            barrier("checked")
    elif op == "dfs_negative_dentry_recovery_after_remount":
        if phase == "prime":
            require(not path.exists(), "negative lookup failed")
        elif phase == "publish":
            publish(path, b"new")
        else:
            same(path, b"new")
    elif op == "dfs_kill9_namespace_recovery":
        stable, pending = folder / "stable", folder / ".publishing.tmp"
        files = {f"item-{i:04d}.txt": payload(i, 4096) for i in range(a["file_count"])}
        manifest = "".join(name + "\n" for name in files).encode()
        if phase == "prepare":
            pending.mkdir()
            for name, data in files.items():
                write(pending / name, data, "xb")
            victim = pending / "unlinked"
            write(victim, b"temporary", "xb")
            victim.unlink()
            pending.replace(stable)
            write(folder / "manifest.txt", manifest, "xb")
        else:
            require(phase == "verify", "invalid namespace phase")
        require(not os.path.lexists(pending), "temporary publishing path remained")
        same(folder / "manifest.txt", manifest)
        require(set(os.listdir(stable)) == set(files), "stable directory entries mismatch")
        for name, data in files.items():
            file = stable / name
            info = file.stat()
            require(info.st_size == len(data) and info.st_nlink == 1, "wrong stable file metadata")
            same(file, data)
    elif op == "dfs_remote_cache_recover_stale_pollution":
        n = size(a["size"])
        version = 1 if phase == "warm_v1" else 2
        value = payload(version, n)
        require(phase in ("warm_v1", "offline_update_v2", "post_recover_verify"), "invalid cache phase")
        if leader and phase == "warm_v1":
            write(path, value, "xb")
        if leader and phase == "offline_update_v2":
            # Keep the original inode so a new file cannot hide stale cache entries.
            inode = path.stat().st_ino
            write(path, value)
            require(path.stat().st_ino == inode, "cache overwrite replaced inode")
        barrier("published")
        for _ in range(a.get("post_recover_reads", a.get("min_reads", 3))):
            same(path, value)
    elif op in ("dfs_metadata_convergence", "dfs_cross_client_cache_invalidation",
                "dfs_directory_entry_convergence"):
        n = size(a.get("initial_size", a.get("size", "4K")))
        value = payload("base", n)
        sync("prime", lambda: publish(path, value), lambda: same(path, value))
        changed = payload("changed", n)
        cache_check = op == "dfs_cross_client_cache_invalidation"
        if cache_check:
            window = a.get("convergence_seconds", a.get("truncate_convergence_seconds", 10))
            require(0 <= window <= 10, "invalid cache convergence window")
        def verify_rewrite():
            if cache_check:
                return verify_version(path, changed, {"base": value}, "rewrite",
                                      window, deadline, draining, observations)
            actual = path.read_bytes()
            require(actual == changed,
                    f"stale_base={actual == value}, size={len(actual)}, expected={n}")
        sync("rewrite", lambda: write(path, changed), verify_rewrite)
        length = size(a.get("truncate_size", n//2))
        def verify_truncate():
            expected = changed[:length]
            if cache_check:
                return verify_version(path, expected, {"base": value, "changed": changed},
                                      "truncate", window, deadline, draining, observations)
            seconds = a.get("truncate_convergence_seconds", 0)
            end = min(deadline, time.monotonic() + seconds)
            while True:
                actual = path.read_bytes()
                if actual == expected:
                    return
                # Only the previous intact version is eligible for convergence.
                require(actual == changed and time.monotonic() < end,
                        f"truncate mismatch: got {len(actual)}, expected {length} bytes")
                time.sleep(.1)
        sync("truncate", lambda: os.truncate(path, length), verify_truncate)
        if "xattr_name" in a:
            key, val = a["xattr_name"], a["xattr_value"].encode()
            def set_meta():
                path.chmod(int(str(a["mode"]), 8))
                os.setxattr(path, key, val)
            def verify_meta():
                require(os.getxattr(path, key) == val and
                        path.stat().st_mode & 0o777 == int(str(a["mode"]), 8), "stale attributes")
            sync("attributes", set_meta, verify_meta)
        if op == "dfs_directory_entry_convergence":
            renamed = path.with_suffix(".renamed")
            sync("rename", lambda: path.rename(renamed),
                 lambda: require(renamed.exists() and not path.exists(), "stale name"))
            sync("delete", renamed.unlink, lambda: require(not renamed.exists(), "stale dentry"))
    elif op in ("dfs_single_file_linearizable_history", "dur_mds_single_file_history"):
        for round_id in range(a["rounds"]):
            for i in range(8):
                tag = f"phase-{round_id}-{i}-"
                data = payload((a["seed"], round_id, i), 4096)
                if role == cohort[i % 2]:
                    publish(path, data)
                barrier(tag + "write")
                same(path, data)
                barrier(tag + "read")
                if i+1 == a.get("restart_after_phase"):
                    marker(dict(a, leader=role))
                    barrier(tag + "restart")
    elif op == "dfs_exclusive_create_mkdir_atomicity":
        for i in range(a["attempts_per_client"]):
            for typ in ("file", "directory"):
                name = folder / (typ + str(i))
                barrier(name.name)
                try:
                    if typ == "file":
                        write(name, role.encode(), "xb")
                    else:
                        name.mkdir()
                    (control / (name.name + ".won." + role)).touch()
                except FileExistsError:
                    pass
                barrier(name.name + ".end")
                wins = list(control.glob(name.name + ".won.*"))
                require(len(wins) == 1, "exclusive race must have one winner")
                if typ == "file":
                    same(name, wins[0].name.split(".")[-1].encode())
    elif op == "dfs_rename_unlink_race_consistency":
        for i in range(a["iterations"]):
            name = folder / str(i)
            dest = name.with_suffix(".dest")
            if leader:
                write(name, b"x")
            barrier(str(i))
            try:
                name.rename(dest) if leader else name.unlink()
                (control / f"{i}.won.{role}").touch()
            except FileNotFoundError:
                pass
            barrier(str(i) + ".end")
            # A cached directory listing is not evidence of the contenders' return codes.
            winners = [actor for actor in cohort if (control / f"{i}.won.{actor}").exists()]
            src_present, dst_present = name.exists(), dest.exists()
            require(len(winners) == 1 and not src_present and dst_present == (winners == [cohort[0]]),
                    f"rename-unlink round={i} winners={winners} src={src_present} dest={dst_present}")
            if dst_present:
                same(dest, b"x")
    elif op.endswith("large_dir_readdir_stat"):
        directory = folder / "large"
        expected = {str(i): f"entry-{i}\n".encode() for i in range(a["file_count"])}
        if leader:
            directory.mkdir()
            from concurrent.futures import ThreadPoolExecutor
            def create_file(name):
                write(directory / name, expected[name], "xb")
            with ThreadPoolExecutor(max_workers=8) as pool:
                list(pool.map(create_file, expected))
        barrier("ready")
        checkpoint()
        started = time.monotonic()
        if leader:
            while unfinished():
                require(not draining.exists(), "directory writer cancelled by cleanup")
                time.sleep(.05)
            return
        def scan():
            try:
                entries = list(directory.iterdir())
            except OSError as exc:
                raise RuntimeError(f"large directory readdir errno={exc.errno}") from exc
            require(len(entries) == len(expected) and {x.name for x in entries} == expected.keys(),
                    "inconsistent directory")
            for entry in entries:
                require(not draining.exists() and time.monotonic() < deadline, "directory scan stopped")
                data = expected[entry.name]
                phase = "stat"
                try:
                    require(entry.stat().st_size == len(data), "wrong content or length in directory")
                    phase = "read"
                    same(entry, data)
                except OSError as exc:
                    raise RuntimeError(f"large directory {phase} entry={entry.name} errno={exc.errno}") from exc
        while unfinished() or time.monotonic() - started < a["reader_seconds"]:
            scan()
            time.sleep(.05)
        scan()
    elif op.endswith(("unlink_response_idempotency", "create_rename_response_idempotency")):
        unlink = op.endswith("unlink_response_idempotency")
        def numbered(prefix, i):
            return prefix.with_name(f"{prefix.name}.{i}")
        def check_entries(directory):
            names = os.listdir(directory)
            require(len(names) == len(set(names)), "duplicate directory entry")
        if unlink:
            from concurrent.futures import ThreadPoolExecutor
            def prepare(i):
                write(numbered(path, i), f"payload-{i}".encode(), "xb")
            with ThreadPoolExecutor(max_workers=8) as pool:
                list(pool.map(prepare, range(1, a["iterations"] + 1)))
        else:
            create = location(folder, a.get("create_filename", "create/object.dat"))
            source = location(folder, a.get("rename_source", "rename/source.dat"))
            target = location(folder, a.get("rename_target", "rename/target.dat"))
            for directory in {create.parent, source.parent, target.parent}:
                directory.mkdir(parents=True, exist_ok=True)
        checkpoint()
        # Prepare all unlink victims before the restart. Execute each mutation
        # exactly once; only the post-unlink absence check has a settle window.
        for i in range(1, a["iterations"] + 1):
            require(not draining.exists() and time.monotonic() < deadline, "metadata workload stopped")
            phase = "unlink" if unlink else "exclusive create"
            try:
                if unlink:
                    src = numbered(path, i)
                    src.unlink()
                    phase = "source stat"
                    retry_probe(lambda: absent(src), "unlink_settle", a.get("settle_timeout", 30),
                                .1, deadline, draining, observations)
                else:
                    created = numbered(create, i)
                    write(created, f"create-payload-{i}\n".encode(), "xb")
                    phase = "verify create"
                    require(created.is_file(), "missing created file")
                    check_entries(created.parent)
                    phase = "prepare rename source"
                    src, dest = numbered(source, i), numbered(target, i)
                    data = f"rename-payload-{i}\n".encode()
                    write(src, data, "xb")
                    phase = "rename"
                    src.rename(dest)
                    phase = "source stat"
                    require(absent(src), "source still exists")
                    phase = "read renamed file"
                    same(dest, data)
                    phase = "verify rename directory"
                    check_entries(dest.parent)
            except (TimeoutError, InterruptedError):
                raise
            except OSError as exc:
                if hasattr(exc, "io_stage"):
                    phase += "/" + exc.io_stage
                raise RuntimeError(f"iteration {i} during {phase}: errno={exc.errno}") from exc
            except RuntimeError as exc:
                raise RuntimeError(f"iteration {i} during {phase}: {exc}") from exc
            time.sleep(.01)
        while unfinished():
            require(not draining.exists(), "metadata workload cancelled by cleanup")
            time.sleep(.05)
    elif op.endswith("negative_dentry_rename_publish"):
        require(absent(path), "expected negative dentry")
        barrier("negative")
        checkpoint()
        if leader:
            if "publish_gate" in a:
                gate = (root / a["publish_gate"]).with_suffix(".release")
                while not gate.exists():
                    require(not draining.exists() and unfinished(), "missed publish window")
                    time.sleep(.05)
                require(unfinished(), "missed publish window")
            require(not draining.exists(), "publication cancelled by cleanup")
            publish(path, b"v2")
        while unfinished():
            require(not draining.exists(), "publication cancelled by cleanup")
            time.sleep(.05)
        barrier("published")
        while True:
            require(not draining.exists() and time.monotonic() < deadline, "published name not visible")
            try:
                same(path, b"v2")
                break
            except FileNotFoundError:
                if leader:
                    raise
                time.sleep(.05)
    elif op in ("dfs_rename_atomicity", "dfs_rename_namespace_atomicity",
                "fault_mds_restart_during_rename_overwrite_atomicity"):
        n = size(a.get("payload_size", "64K"))
        values = [payload(i, n) for i in range(2)]
        def publish_version(value, iteration):
            try:
                publish(path, value, a.get("create_eexist_retries", 0))
            except OSError as exc:
                if req.get("id") in ("TC-FAULT-EXTERNAL-CHAOS-011", "TC-FAULT-EXTERNAL-CHAOS-012"):
                    rolling_failure(exc, f"publish iteration={iteration}",
                                    path.with_name(path.name + ".pending"), path)
                if iteration in ("initial", "final"):
                    raise
                raise RuntimeError(f"publish iteration={iteration}, errno={exc.errno}, "
                                   f"path={Path(exc.filename).name if exc.filename else 'fd'}") from exc
        if leader:
            publish_version(values[0], "initial")
        barrier("ready")
        checkpoint()
        if leader:
            index = 0
            while index < a["iterations"] or unfinished():
                require(not (root / "draining").exists(), "rename writer cancelled by cleanup")
                index += 1
                publish_version(values[index % 2], index)
            publish_version(values[1], "final")
            if not a.get("local_restart_gate"):
                (control / "complete").touch()
        else:
            started = time.monotonic()
            retry_seconds = a.get("read_retry_timeout", a.get("read_enoent_timeout", 0))
            def read_version():
                return retry_probe(path.read_bytes, "rename_read", retry_seconds,
                                   a.get("read_retry_interval", .05), deadline, draining, observations)
            def reading():
                if a.get("local_restart_gate"):
                    return unfinished()
                return not (control / "complete").exists()
            while reading() or time.monotonic() - started < a.get("reader_seconds", 0):
                require(not (root / "draining").exists(), "rename reader cancelled by cleanup")
                require(time.monotonic() < deadline, "rename timeout")
                require(read_version() in values, "torn rename content")
        barrier("done")
        if leader:
            same(path, values[1])
        else:
            require(read_version() == values[1], "wrong content or length")
    else:
        raise RuntimeError("unknown operation " + op)


# Only fs2 touches these control files. Neither control nor evidence depends
# on the mount being readable during a cache membership change.
READER_PHASES = ("start", "mark_shrunk", "publish_v2", "mark_recovered")


def remote_hits():
    key = "dingofs_remote_cache_hit_count"
    text = metrics(node["Host"], node["ClientPort"], key)
    match = re.search(r"(?m)^" + key + r"\s*:\s*(\d+)\s*$", text)
    require(match, "missing dedicated client cache hit counter")
    return int(match[1])


def reader_gate(a):
    phase = a["phase"]
    if phase != "start":
        state = load("reader-state")
        require(running(state) and not state.get("error"), "continuous reader exited")
        if phase == "publishing":
            require(state["phase"] == "mark_shrunk", "publication before shrink")
            (root / "publishing").touch(exist_ok=False)
            return {}
        previous = (READER_PHASES + ("verify_stop",)).index(phase) - 1
        require(state["phase"] == READER_PHASES[previous], "out-of-order reader phase")
        save("reader-command", phase)
        if phase == "verify_stop":
            return {}
    def ready():
        if not (root / "reader-state").exists():
            return False
        state = load("reader-state")
        require(not state.get("error"), state.get("error"))
        require(running(state), "continuous reader exited")
        return state["phase"] == phase and state["count"] >= a["min_reads"] and state["hits"] > 0
    wait(ready, a["timeout"])
    return load("reader-state")


def verify_sample(data, expected, seen_v2, phase):
    digest = hashlib.sha256(data).hexdigest()
    version = expected.get(digest)
    require(version is not None, "wrong content or length: " + digest)
    require(not (version == 1 and (seen_v2 or phase in ("publish_v2", "mark_recovered"))),
            "stale version after v2 publication")
    require(phase != "start" or version == 1, "unexpected v2 before shrink")
    return version, digest


def continuous_reads(path, a):
    n = size(a["size"])
    expected = {hashlib.sha256(payload(v, n)).hexdigest(): v for v in (1, 2)}
    counts = {phase: 0 for phase in READER_PHASES}
    pid = os.getpid()
    state = dict(pid=pid, start_ticks=identity(pid), phase="start", count=0,
                 counts=counts, hits=0, seen_v2=False)
    samples = []
    before = remote_hits()
    state["initial_hits"] = before
    save("reader-command", "start")
    save("reader-state", state)
    try:
        while True:
            phase = load("reader-command")
            if phase == "verify_stop":
                break
            check_mount()
            started = time.monotonic_ns()
            data = path.read_bytes()
            ended = time.monotonic_ns()
            try:
                version, digest = verify_sample(data, expected, state["seen_v2"], phase)
            except RuntimeError:
                state["invalid"] = dict(phase=phase, size=len(data), sha256=hashlib.sha256(data).hexdigest(),
                                        started_ns=str(started), elapsed_us=(ended-started)//1000)
                raise
            require(version != 2 or (root / "publishing").exists(), "unexpected v2 before publication")
            state["seen_v2"] |= version == 2
            stable = phase == load("reader-command")
            if stable and version == (1 if phase in READER_PHASES[:2] else 2):
                counts[phase] += 1
            sample = dict(phase=phase, stable=stable, version=version, size=len(data),
                          sha256=digest, started_ns=str(started), elapsed_us=(ended-started)//1000)
            samples.append(sample)
            state.update(phase=phase, count=counts[phase], last=sample, total=len(samples))
            if phase == "start" and counts[phase] >= a["min_reads"] and not state["hits"]:
                state["hits"] = remote_hits() - before
                require(state["hits"] > 0, "no remote cache hit during warmup")
            save("reader-state", state)
            time.sleep(.2)
        require(state["seen_v2"] and all(c >= a["min_reads"] for c in counts.values()),
                "missing stable reader samples")
        return dict(state, complete=True, samples=samples, expected={str(v): d for d, v in expected.items()})
    except Exception as exc:
        state["error"] = str(exc)[:180]
        save("reader-state", state)
        raise


def recovered_read(args):
    import stat
    path = location(location(base, args["folder"]), args["file"])
    n = size(args["length"])
    require(0 < n <= 16 << 20 and path.resolve(strict=True) == path, "invalid recovery target")
    expected = args.get("digest") or hashlib.sha256(payload("changed", n)).hexdigest()
    before = path.lstat()
    require(stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and before.st_size == n,
            "unexpected recovery metadata")
    data = subprocess.run(["dd", "if=" + str(path), "iflag=direct", "bs=1M", "status=none"],
                          capture_output=True, check=True, timeout=35).stdout
    after = path.lstat()
    digest = hashlib.sha256(data).hexdigest()
    require(before.st_ino == after.st_ino and after.st_size == len(data) == n and digest == expected,
            "post-recovery data mismatch")
    return dict(inode=str(after.st_ino), bytes=n, sha256=digest, expected=expected)
