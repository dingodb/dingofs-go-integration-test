"""Opt-in Client3 routing probe. Only normalized RPC evidence leaves the worker."""


def switch_records(folder):
    # Only read this run's client logs. Do not mix stderr replicas or raw logs
    # into a report. Names contain a random run-specific prefix.
    paths = sorted((folder / "logs").glob("dingo-client.info.log.*"))[-3:]
    header = re.compile(r"\[meta\.rpc\.[^\]]+\]\[([^\]]+)\]\[(\w+)\]\[\d+us\] (success|fail), ")
    for path in paths:
        if path.is_symlink() or not path.is_file():
            continue
        with path.open("rb") as stream:
            stream.seek(max(0, os.fstat(stream.fileno()).st_size - 8*1024*1024))
            for raw in stream:
                if b"[meta.rpc." not in raw or not raw.endswith(b"\n"):
                    continue
                line = raw.decode(errors="replace")
                match = header.search(line)
                if not match:
                    continue
                endpoint, api, result = match.groups()
                tail = line[match.end():]
                # Transport errors include the brpc log ID before retry().
                # Application-level "fail, retry(...)" is not a network failure.
                if result == "fail" and not re.match(r"\d+ retry\(\d+\) ", tail):
                    continue
                body = tail.partition(" request(")[2].partition(") response(")[0]
                rid = re.search(r'\brequest_id: "([A-Za-z0-9_.:-]{1,128})"', body)
                if rid:
                    yield endpoint, api, result, rid[1], body


def switch_rpc(records, apis, fields, allowed, failed_endpoint=None):
    failed = set()
    for endpoint, api, result, rid, body in records:
        if api not in apis or not all(re.search(r"\b" + key + ": " + re.escape(str(value)) + r"(?=\s|$|\))", body)
                                      for key, value in fields.items()):
            continue
        if endpoint == failed_endpoint and result == "fail":
            failed.add((api, rid))
        if result == "success" and endpoint in allowed and (not failed_endpoint or (api, rid) in failed):
            receipt = dict(endpoint=endpoint, api=api, request_id=rid)
            if failed_endpoint:
                receipt["failed_endpoint"] = failed_endpoint
            return receipt
    return None


def switch_wait(probe, reason):
    # INFO output can be buffered for 10s. Poll logs only, never replay a mutation.
    deadline = time.monotonic() + 15
    while True:
        value = probe(list(switch_records(root)))
        if value:
            return value
        if time.monotonic() >= deadline:
            raise RuntimeError("insufficient MDS routing evidence: " + reason)
        time.sleep(0.5)


def switch_sync(folder):
    fd = os.open(folder, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def switch_prepare(folder, endpoint):
    folder.mkdir(parents=True)
    candidates = []
    for i in range(8):
        parent = folder / ("p%d" % i)
        parent.mkdir()
        prefix = uuid.uuid4().hex[:16] + "-"
        (parent / (prefix+"before")).mkdir()
        candidates.append((parent, prefix))

    def original(records):
        for parent, prefix in candidates:
            ino = str(parent.stat().st_ino)
            hit = switch_rpc(records, ("MkDir", "BatchMkDir"),
                             {"parent": ino, "name": json.dumps(prefix+"before")}, [endpoint])
            if hit:
                return dict(parent=parent.name, prefix=prefix, parent_inode=ino, original=hit)

    state = switch_wait(original, "no successful baseline MkDir on MDS1")
    parent, prefix = folder / state["parent"], state["prefix"]
    (parent / (prefix+"empty")).mkdir()
    other = parent / (prefix+"other")
    other.mkdir()
    write(other / (prefix+"replace"), payload("replace",64), "xb")
    for key in ("victim", "source", "target", "short"):
        write(parent / (prefix+key), payload(key, 64), "xb")
    os.link(parent / (prefix+"target"), other / (prefix+"previous"))
    switch_sync(other)
    switch_sync(parent)
    state["before_mode"] = (parent / (prefix+"before")).lstat().st_mode
    state["inodes"] = {key: str((parent / (prefix+key)).lstat().st_ino)
                       for key in ("before", "source", "other", "target", "short")}
    state["inodes"]["replace"] = str((other / (prefix+"replace")).lstat().st_ino)
    require((parent / (prefix+"target")).stat().st_nlink == 2, "missing initial alias")
    return state


def switch_route(parent, state, endpoints):
    name = state["prefix"]+"dir"
    started = time.monotonic_ns()
    fd = os.open(parent, os.O_DIRECTORY | os.O_RDONLY | os.O_NOFOLLOW)
    try:
        require(str(os.fstat(fd).st_ino) == state["parent_inode"], "switch parent changed")
        routed = time.monotonic_ns()
        os.mkdir(name, dir_fd=fd)
        done = time.monotonic_ns()
    finally:
        os.close(fd)
    state["lookup_ms"] = (routed-started)/1e6
    state["mkdir_ms"] = (done-routed)/1e6
    fields = {"parent":state["parent_inode"], "name":json.dumps(name)}
    state["active"] = {"mkdir": switch_wait(
        lambda records: switch_rpc(records, ("MkDir", "BatchMkDir"), fields, endpoints[1:], endpoints[0]),
        "no paired MkDir retry on an alternate MDS")}


def switch_apply(parent, state, endpoints):
    prefix = state["prefix"]
    def item(key):
        return parent / (prefix+key)
    require("mkdir" in state["active"], "missing MkDir transfer")
    write(item("created"), payload("created", 64), "xb")
    item("victim").unlink()
    item("empty").rmdir()
    item("source").rename(item("moved"))
    (item("other") / (prefix+"replace")).replace(item("target"))
    switch_sync(item("other"))
    with item("short").open("r+b") as stream:
        stream.truncate(5)
        os.fsync(stream.fileno())
    switch_sync(parent)
    state["dir_mode"] = item("dir").lstat().st_mode
    state["inodes"].update({k: str(item(k).lstat().st_ino) for k in ("dir", "created")})
    ino = state["parent_inode"]
    def named(key):
        return {"parent": ino, "name": json.dumps(prefix+key)}
    def renamed(old, new):
        return {"old_parent": state["inodes"]["other"] if old=="replace" else ino, "new_parent": ino, "old_name": json.dumps(prefix+old),
                "new_name": json.dumps(prefix+new)}
    specs = {
        "create": (("Create", "BatchCreate", "MkNod", "BatchMkNod"), named("created")),
        "unlink": (("UnLink",), named("victim")),
        "rmdir": (("RmDir",), named("empty")),
        "rename": (("Rename",), renamed("source", "moved")),
        "overwrite": (("Rename",), renamed("replace", "target")),
        "truncate": (("SetAttr",), {"ino": state["inodes"]["short"], "length": 5}),
    }
    missing = set(specs)
    def observed(records):
        hits = {op: switch_rpc(records, apis, fields, endpoints[1:])
                for op, (apis, fields) in specs.items()}
        missing.clear()
        missing.update(op for op in hits if not hits[op])
        return hits if not missing else None
    try:
        state["active"].update(switch_wait(observed, "missing mutation"))
    except RuntimeError as exc:
        raise RuntimeError(str(exc) + ": " + ", ".join(sorted(missing))) from exc


def switch_verify(parent, state):
    import stat
    expected = {"before":"before", "dir":"dir", "created":"created",
                "moved":"source", "target":"replace", "short":"short"}
    prefix, ids = state["prefix"], state["inodes"]
    require(str(parent.lstat().st_ino) == state["parent_inode"], "switch parent replaced")
    require({p.name for p in parent.iterdir()} == {prefix+k for k in expected} | {prefix+"other"}, "switch entries differ")
    other = parent / (prefix+"other")
    require(stat.S_ISDIR(other.lstat().st_mode) and str(other.stat().st_ino)==ids["other"]
            and {p.name for p in other.iterdir()} == {prefix+"previous"}, "bad source parent")
    previous = other / (prefix+"previous")
    info = previous.lstat()
    observed = dict(regular=stat.S_ISREG(info.st_mode), inode=str(info.st_ino), nlink=info.st_nlink)
    expected_alias = dict(regular=True, inode=ids["target"], nlink=1)
    changed = [k for k in expected_alias if observed[k] != expected_alias[k]]
    require(not changed, f"previous mismatch {','.join(changed)}: expected regular=True inode={ids['target']} nlink=1, "
            f"got regular={observed['regular']} inode={info.st_ino} nlink={info.st_nlink}")
    state[role+"_previous"] = observed
    same(previous,payload("target",64))
    for name in ("victim", "empty", "source", "replace"):
        try:
            ((other if name=="replace" else parent) / (prefix+name)).lstat()
        except FileNotFoundError:
            continue
        raise RuntimeError("stale switch path: " + name)
    for name, original in expected.items():
        path = parent / (prefix+name)
        info = path.lstat()
        require(str(info.st_ino) == ids[original], "wrong recovered inode: "+name)
        if name in ("before", "dir"):
            require(stat.S_ISDIR(info.st_mode) and info.st_mode == state[name+"_mode"] and not any(path.iterdir()), "bad directory: "+name)
        else:
            data = payload(original, 64)
            if name == "short":
                data = data[:5]
            require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1 and info.st_size == len(data),
                    "wrong file attributes: "+name)
            same(path, data)
    require(ids["target"] != ids["replace"], "indistinguishable replacement")


def switch_workload(op, args):
    folder = base / "external_chaos/mds_failover/switch"
    endpoints = [n["MDS"] for n in nodes]
    if op == "mds_switch_prepare":
        state = switch_prepare(folder, endpoints[0])
    else:
        state = args["evidence"]
        require(re.fullmatch(r"p[0-7]", state["parent"]) and re.fullmatch(r"[0-9a-f]{16}-", state["prefix"]),
                "unexpected switch fixture")
        parent = folder / state["parent"]
        if op == "mds_switch_active":
            # This worker is a separate process. Resolve the ancestor path once
            # so its lookup retries are not charged to every mutation.
            previous = os.open(".", os.O_DIRECTORY | os.O_RDONLY)
            try:
                os.chdir(parent)
                require(str(os.stat(".").st_ino) == state["parent_inode"], "switch parent changed")
                started = time.monotonic_ns()
                switch_apply(Path("."), state, endpoints)
                switch_verify(Path("."), state)
                state["business_ms"] = (time.monotonic_ns()-started)/1e6
            finally:
                os.fchdir(previous)
                os.close(previous)
        elif op == "mds_switch_route":
            switch_route(parent, state, endpoints)
            return {"switch_evidence": state}
        else:
            require(op == "mds_switch_verify" and len(state["active"]) == 7, "missing active phase")
            switch_verify(parent, state)
            short = parent / (state["prefix"]+"short")
            with short.open("r+b") as stream:
                require(str(os.fstat(stream.fileno()).st_ino)==state["inodes"]["short"], "cut identity changed")
                stream.truncate(64)
                os.fsync(stream.fileno())
            same(short, payload("short",64)[:5] + bytes(59))
            state["zero_tail"] = True
        state[role+"_verified"] = True
    return {"switch_evidence": state}
