"""Sequential crash workloads. The worker and its journal live outside FUSE."""
import stat

CRASH_LIMIT = 512
CRASH_GATE = 12
META_OPS = ("mkdir", "rmdir", "create", "unlink", "link-old", "link-new", "replace", "mkdir-kept")


def crash_sync_dir(folder):
    fd = os.open(folder, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def crash_record(index, metadata):
    if metadata:
        return [index, META_OPS[index % len(META_OPS)]]
    data = payload(index, 4096)
    return [index, len(data), hashlib.sha256(data).hexdigest()]


def crash_mutate(folder, index, metadata):
    if not metadata:
        write(folder / f"file-{index}", payload(index, 4096), "xb")
        return
    group, phase = divmod(index, len(META_OPS))
    temp = folder / f"temp-{group}"
    target = folder / f"target-{group}"
    op = META_OPS[phase]
    if op == "mkdir":
        temp.mkdir()
        crash_sync_dir(temp)
    elif op == "rmdir":
        temp.rmdir()
    elif op == "create":
        write(temp, b"", "xb")
    elif op == "unlink":
        temp.unlink()
    elif op == "link-old":
        os.link(folder / "old", target)
    elif op == "link-new":
        os.link(folder / "new", temp)
    elif op == "replace":
        temp.replace(target)
    else:
        (folder / f"kept-{group}").mkdir()
        crash_sync_dir(folder / f"kept-{group}")


def crash_stream(a):
    mds = req["id"] == "TC-FAULT-DUR-META-02"
    metadata = mds or req["id"] == "TC-FAULT-DUR-META-01"
    folder = base / "stream"
    folder.mkdir()
    crash_sync_dir(base)
    seeds = {}
    if metadata:
        for key in ("old", "new"):
            path = folder / key
            write(path, payload(key, 4096), "xb")
            seeds[key] = str(path.stat().st_ino)
        require(seeds["old"] != seeds["new"], "seed identity collision")
        crash_sync_dir(folder)
    client = load("client")
    header = {"run": req["run"], "case": req["id"], "seeds": seeds}
    # A single writer issues at most one mutation between two durable records.
    # Never treat a failure of the local journal as a client interruption.
    with (root / "confirmed.jsonl").open("x+") as journal:
        def commit(item):
            journal.write(json.dumps(item) + "\n")
            journal.flush()
            os.fsync(journal.fileno())
        def read_records(count):
            journal.seek(0)
            require(json.loads(journal.readline()) == header, "wrong journal owner")
            records = [json.loads(line) for line in journal]
            require(len(records) == count, "incomplete crash journal")
            return records
        commit(header)
        active_from = None
        for i in range(CRASH_LIMIT):
            require(not (root / "draining").exists(), "crash writer cancelled")
            # The controller releases only after confirming the MDS is down.
            # Count only operations started after that acknowledgement.
            if mds and active_from is None and (root / a["barrier"]).with_suffix(".release").exists():
                require(i >= CRASH_GATE, "premature MDS release")
                active_from = i
            record = crash_record(i, metadata)
            try:
                crash_mutate(folder, i, metadata)
                crash_sync_dir(folder)
            except OSError as exc:
                if mds or i <= CRASH_GATE or exc.errno not in (errno.EIO, errno.ENOTCONN, errno.ECONNABORTED, errno.EBADF):
                    raise
                if exc.errno in (errno.EIO, errno.EBADF) and running(client):
                    raise
                wait(lambda: not running(client), 5)
                return {"manifest": dict(header, records=read_records(i), confirmed=i,
                                         pending=record, interrupted_errno=exc.errno)}
            commit(record)
            if active_from is not None and i + 1 == active_from + len(META_OPS):
                require(running(client), "metadata writer exited")
                return {"manifest": dict(header, records=read_records(i + 1), confirmed=i + 1,
                                         active_from=active_from, pending=None)}
            if i + 1 == CRASH_GATE:
                marker(a, hold=False)
            time.sleep(.02)
    raise RuntimeError("writer completed before client interruption")


def metadata_state(count):
    # Independent model of a completed cycle and the last partial cycle.
    groups, phase = divmod(count, len(META_OPS))
    state = {"old": "old", "new": "new"}
    for i in range(groups):
        state[f"target-{i}"] = "new"
        state[f"kept-{i}"] = "directory"
    if phase in (1, 3, 6):
        state[f"temp-{groups}"] = {1: "directory", 3: "empty", 6: "new"}[phase]
    if phase >= 5:
        state[f"target-{groups}"] = "new" if phase == 7 else "old"
    return state


def verify_metadata_state(folder, seeds, count, allow_pending=True):
    require(set(seeds) == {"old", "new"} and seeds["old"] != seeds["new"], "invalid seed identities")
    names = set(os.listdir(folder))
    for applied in ((False, True) if allow_pending else (False,)):
        expected = metadata_state(count + int(applied))
        if names == set(expected):
            break
    else:
        raise RuntimeError(f"illegal recovered names at step {count}: {sorted(names ^ set(expected))[:4]}")
    rows = []
    for name, kind in sorted(expected.items()):
        path = folder / name
        info = path.lstat()
        if kind == "directory":
            require(stat.S_ISDIR(info.st_mode) and not os.listdir(path), f"invalid directory {name}")
        else:
            require(stat.S_ISREG(info.st_mode), f"wrong type {name}")
            if kind == "empty":
                require(info.st_nlink == 1 and info.st_size == 0, f"wrong empty file {name}")
            else:
                require(str(info.st_ino) == seeds[kind], f"wrong object {name}")
                require(info.st_nlink == list(expected.values()).count(kind), f"wrong nlink {name}")
                require(info.st_size == 4096, f"wrong length {name}")
                same(path, payload(kind, 4096))
        rows.append([name, info.st_ino, info.st_nlink, kind])
    return rows, applied


def verify_file_state(folder, records):
    names = set(os.listdir(folder))
    pending = f"file-{len(records)}"
    expected = {f"file-{i}" for i in range(len(records))}
    require(names - {pending} == expected, f"unexpected file set: {sorted((names - {pending}) ^ expected)[:4]}")
    rows = []
    for i, length, digest in records:
        path = folder / f"file-{i}"
        info = path.lstat()
        require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1 and info.st_size == length,
                f"wrong metadata {path.name}")
        data = path.read_bytes()
        require(len(data) == length and hashlib.sha256(data).hexdigest() == digest,
                f"wrong length or digest {path.name}")
        rows.append([path.name, info.st_ino, digest])
    # This create may have reached the namespace without completing its write.
    if pending in names:
        info = (folder / pending).lstat()
        require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1 and info.st_size <= 4096,
                f"invalid pending file {pending}")
        rows.append([pending, info.st_ino, info.st_size])
    return rows, pending in names


def verify_crash(m):
    mds = req["id"] == "TC-FAULT-DUR-META-02"
    metadata = mds or req["id"] == "TC-FAULT-DUR-META-01"
    require(m["run"] == req["run"] and m["case"] == req["id"], "foreign manifest")
    n = m["confirmed"]
    require(CRASH_GATE < n < CRASH_LIMIT and len(m["records"]) == n, "invalid confirmed count")
    if mds:
        require(m["pending"] is None and CRASH_GATE <= m["active_from"] == n - len(META_OPS),
                "missing confirmed MDS window")
    else:
        require(m["pending"] == crash_record(n, metadata), "invalid pending record")
    for i, record in enumerate(m["records"]):
        require(record == crash_record(i, metadata), f"bad manifest record {i}")
    folder = base / "stream"
    require(stat.S_ISDIR(folder.lstat().st_mode), "missing stream directory")
    if metadata:
        rows, applied = verify_metadata_state(folder, m["seeds"], n, allow_pending=not mds)
    else:
        rows, applied = verify_file_state(folder, m["records"])
    digest = hashlib.sha256(json.dumps(rows).encode()).hexdigest()
    outcomes = ("not_applied", "applied") if metadata else ("absent", "visible")
    return dict(digest=digest, confirmed=n, pending_result="none" if mds else outcomes[applied])
