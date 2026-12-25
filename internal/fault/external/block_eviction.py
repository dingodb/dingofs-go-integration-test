def recover_eviction(root, cache, block, backup, state):
    # DingoFS drops unreadable cache blocks. Never recreate a discarded
    # entry or overwrite a replacement. Retain the backup until disk cleanup.
    if not re.fullmatch(r"/tmp/dingofs-client-disk-tests/[A-Z2-7]{26}", str(root)):
        raise ValueError("not an isolated disk run")
    owner = Path("/tmp/dingofs-" + root.name)
    mount = root / "mount"
    if (owner.resolve(strict=True) != owner or owner.stat().st_uid != os.getuid()
            or (owner / "owner").read_text() != root.name
            or not mount.is_mount() or mount not in cache.parents
            or block.parent.resolve(strict=True) != block.parent
            or cache / "blocks" not in block.parents or ".." in block.parts
            or block.parent.stat().st_dev != state["dev"]
            or mount.stat().st_dev != state["dev"]
            or str(backup) != state["backup"] or state.get("damaged_size") != 0
            or state.get("damaged_sha256") != hashlib.sha256(b"").hexdigest()):
        raise RuntimeError("cannot verify evicted block identity")
    with checked_open(backup, os.O_RDONLY) as copy:
        if (os.fstat(copy.fileno()).st_size != state["size"] or state["size"] <= 0
                or digest(copy) != state["sha256"]):
            raise RuntimeError("invalid recovery copy")
    try:
        block.lstat()
    except FileNotFoundError:
        return dict(status="recovered", state=dict(state, evicted=True))
    raise RuntimeError("block reappeared during recovery")
