"""Proof of local stage handoff across a managed writeback client crash."""
import stat

WB_BLOCK = 4 << 20
WB_SIZE = 4 * WB_BLOCK


def wb_stage():
    cache = root / "client-data"
    require(cache.resolve() == cache and cache.is_dir(), "invalid writer cache")
    stages = list(cache.glob("*/stage"))
    require(len(stages) == 1, "missing or ambiguous stage directory")
    directory = stages[0]
    require(directory.resolve() == directory and directory.is_dir(), "invalid stage directory")
    info = directory.stat()
    identity = [directory.parent.name, str(info.st_dev), str(info.st_ino)]
    return directory, identity


def wb_blocks(directory):
    # Accept only finalized files belonging to the isolated writer. A missing
    # directory or a failed scan must never be interpreted as a drained stage.
    blocks = {}
    def scan(folder):
        for path in folder.iterdir():
            try:
                info = path.lstat()
            except FileNotFoundError:
                continue  # Concurrent successful uploads remove entries.
            if stat.S_ISDIR(info.st_mode):
                scan(path)
                continue
            match = re.fullmatch(r"\d+/(blocks/\d+/\d+/\d+_\d+_\d+)", str(path.relative_to(directory)))
            require(match and stat.S_ISREG(info.st_mode) and info.st_size == WB_BLOCK
                    and match[1].endswith("_" + str(WB_BLOCK)), "unexpected writeback stage file")
            require(match[1] not in blocks, "duplicate stage block")
            blocks[match[1]] = path
    scan(directory)
    return blocks


def wb_uploaded(pid):
    # Same block keys as internal/drivers/dingofs/stage_files.go. No prior PID,
    # partial PUT or failed attempt can discharge the replacement's obligation.
    pattern = re.compile(r"async_put_block \([^ ,]*/(blocks/\d+/\d+/\d+_\d+_\d+), (\d+)\) : OK <")
    uploaded = set()
    for path in (root / "logs").glob(f"block_access_{pid}*.log"):
        if not re.fullmatch(rf"block_access_{pid}(?:_.*)?\.log", path.name):
            continue
        require(stat.S_ISREG(path.lstat().st_mode), "invalid block access log")
        with path.open(errors="replace") as stream:
            for line in stream:
                match = pattern.search(line)
                if match and int(match[2]) == WB_BLOCK:
                    uploaded.add(match[1])
    return uploaded


def wb_progress(manifest, client, timeout):
    require(client["pid"] != manifest["writer_pid"] and client["start_ticks"] > manifest["writer_start"],
            "first replay writer was not replaced")
    keys = set(manifest["retained"])
    require(len(keys) >= 2, "need at least two retained blocks for interrupted replay")
    deadline = time.monotonic() + timeout
    while True:
        check_mount()
        directory, identity = wb_stage()
        require(identity == manifest["stage"], "stage directory changed")
        uploaded = wb_uploaded(client["pid"]) & keys
        pending = set(wb_blocks(directory))
        require(pending and pending <= keys, "replay drained or changed before second SIGKILL")
        # A successful PUT can briefly precede removal of its stage file.
        if uploaded and pending - uploaded and keys - pending <= uploaded:
            return dict(manifest, replay_pid=client["pid"], replay_start=client["start_ticks"],
                        progress_uploaded=sorted(uploaded), progress_pending=sorted(pending))
        require(time.monotonic() < deadline, "no verified partial writeback replay")
        time.sleep(.2)


def wb_remainder(m, client):
    require(client["pid"] == m["replay_pid"] and client["start_ticks"] == m["replay_start"]
            and not running(client), "first replay writer exit unverified")
    directory, identity = wb_stage()
    require(identity == m["stage"], "stage directory changed")
    blocks = wb_blocks(directory)
    keys = set(m["retained"])
    uploaded = wb_uploaded(client["pid"]) & keys
    require(blocks and set(blocks) <= set(m["progress_pending"]) <= keys,
            "no matching second handoff")
    require(set(m["progress_uploaded"]) <= uploaded and set(blocks) - uploaded,
            "no unfinished PUT at second SIGKILL")
    completed = keys - set(blocks)
    require(completed and completed <= uploaded, "missing first replay PUT")
    remaining = {}
    for key, path in blocks.items():
        sha = hashlib.sha256(path.read_bytes()).hexdigest()
        require(sha == m["retained"][key], "changed second handoff block " + key)
        remaining[key] = sha
    return dict(m, first_completed=sorted(completed), second_retained=remaining)


def wb_replayed(manifest, client, timeout):
    require(client["pid"] != manifest["writer_pid"] and client["start_ticks"] > manifest["writer_start"],
            "writer was not replaced")
    keys = set(manifest["retained"])
    if req["id"] == "TC-FAULT-CONSISTENCY-017":
        require(client["pid"] != manifest["replay_pid"] and client["start_ticks"] > manifest["replay_start"],
                "second replay writer was not replaced")
        keys = set(manifest["second_retained"])
        require(keys < set(manifest["retained"]) and
                set(manifest["first_completed"]) == set(manifest["retained"]) - keys,
                "invalid second handoff")
    require(keys and keys <= set(manifest["before"]), "missing writeback handoff")
    deadline = time.monotonic() + timeout
    while True:
        check_mount()
        directory, identity = wb_stage()
        require(identity == manifest["stage"], "stage directory changed")
        pending = set(wb_blocks(directory))
        require(pending <= keys, "untracked stage block after restart")
        missing = keys - wb_uploaded(client["pid"])
        if not pending and not missing:
            return dict(manifest, uploaded=sorted(keys), pending=0, replacement_pid=client["pid"])
        require(time.monotonic() < deadline,
                f"replay incomplete: pending={sorted(pending)} missing_PUT={sorted(missing)}")
        time.sleep(1)


def writeback_probe(op, args):
    # The handoff is observed while the old FUSE connection is dead. Never
    # access the test mount in this phase.
    if op not in ("capture_writeback", "capture_replay_remainder"):
        check_mount()
    client = load("client")
    path = base / "writeback"
    expected = payload("writeback", WB_SIZE)
    digest = hashlib.sha256(expected).hexdigest()
    header = dict(run=req["run"], case=req["id"], length=WB_SIZE, sha256=digest)
    if op == "prepare_writeback":
        require(role == "fs1", "unexpected writer")
        directory, identity = wb_stage()
        require(not wb_blocks(directory), "stage not initially empty")
        write(path, expected, "xb")
        fd = os.open(base, os.O_DIRECTORY | os.O_RDONLY)
        try:
            os.fsync(fd)
        finally:
            os.close(fd)
        keys = sorted(wb_blocks(directory))
        require(keys, "no staged blocks before SIGKILL")
        return dict(manifest=dict(header, before=keys, stage=identity,
                                  writer_pid=client["pid"], writer_start=client["start_ticks"]))
    m = args["manifest"]
    require(all(m.get(k) == v for k, v in header.items()), "foreign writeback manifest")
    if op == "capture_writeback":
        require(role == "fs1" and client["pid"] == m["writer_pid"]
                and client["start_ticks"] == m["writer_start"] and not running(client),
                "old writer exit unverified")
        directory, identity = wb_stage()
        require(identity == m["stage"], "stage directory changed")
        blocks = wb_blocks(directory)
        require(blocks and set(blocks) <= set(m["before"]), "no matching retained stage blocks")
        chunks = {hashlib.sha256(expected[i:i+WB_BLOCK]).hexdigest() for i in range(0, WB_SIZE, WB_BLOCK)}
        retained = {}
        for key, block in blocks.items():
            sha = hashlib.sha256(block.read_bytes()).hexdigest()
            require(sha in chunks, "unexpected retained block content " + key)
            chunks.remove(sha)
            retained[key] = sha
        return dict(manifest=dict(m, retained=retained))
    if op in ("wait_writeback_progress", "capture_replay_remainder"):
        require(req["id"] == "TC-FAULT-CONSISTENCY-017" and role == "fs1", "unexpected second crash")
        if op == "wait_writeback_progress":
            return dict(manifest=wb_progress(m, client, args["timeout"]))
        return dict(manifest=wb_remainder(m, client))
    if op == "verify_writeback_replay":
        require(role == "fs1", "unexpected replay client")
        return dict(manifest=wb_replayed(m, client, args["timeout"]))
    remaining = m["second_retained"] if req["id"] == "TC-FAULT-CONSISTENCY-017" else m["retained"]
    require(op == "verify_writeback_file" and remaining and m["pending"] == 0
            and sorted(remaining) == m["uploaded"], "replay not confirmed")
    if role == "fs2":
        flags = set((root / "client.conf").read_text().splitlines())
        require({"--enable_cache=false", "--enable_stage=false", "--cache_store=none",
                 "--cache_group=", "--fuse_enable_direct_io=true"} <= flags, "reader cache enabled")
    else:
        require(role == "fs1" and client["pid"] == m["replacement_pid"], "wrong replacement writer")
    info = path.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_size == WB_SIZE, "wrong recovered writeback size")
    with path.open("rb") as stream:
        data = stream.read(WB_SIZE + 1)
    actual = hashlib.sha256(data).hexdigest()
    require(len(data) == WB_SIZE and actual == digest, "wrong recovered writeback content")
    return dict(manifest=m, client=role, digest=actual)
