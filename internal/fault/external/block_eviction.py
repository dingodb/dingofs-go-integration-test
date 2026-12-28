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
        observed = block.lstat()
    except FileNotFoundError:
        return dict(status="recovered", state=dict(state, evicted=True))
    # A client may immediately refill the evicted block from the backend.
    # Only attest an identical private replacement. Never write to it.
    with checked_open(block, os.O_RDONLY) as current:
        before = os.fstat(current.fileno())
        if (before.st_dev != state["dev"] or before.st_ino == state["inode"]
                or not os.path.samestat(observed, before)
                or before.st_size != state["size"] or digest(current) != state["sha256"]):
            raise RuntimeError("unexpected replacement block")
        after = block.lstat()
        if (not os.path.samestat(before, after) or after.st_nlink != 1
                or before.st_ctime_ns != after.st_ctime_ns or before.st_size != after.st_size):
            raise RuntimeError("replacement changed during verification")
        return dict(status="recovered", state=dict(state, refilled_inode=before.st_ino))
