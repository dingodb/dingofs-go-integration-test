"""Inspect one isolated run over an already verified client mount."""
import hashlib
import json
import os
from pathlib import Path
import re
import stat


def require(condition):
    if not condition:
        raise RuntimeError("unexpected fault probe identity or contents")


def inspect(mount, mid, token, digest, phase, pinned):
    require(re.fullmatch("[A-Z2-7]{26}", token))
    require(any(line.split()[0] == str(mid) and line.split()[4] == mount
                for line in Path("/proc/self/mountinfo").read_text().splitlines()))
    root = Path(mount) / ".dingofs-test-cross-host" / token
    folder = root / "fault"
    require(folder.resolve(strict=True) == folder and set(os.listdir(root)) == {"fault"})
    require(root.stat().st_uid == folder.stat().st_uid == os.getuid())
    ids = [root.stat().st_ino, folder.stat().st_ino]
    names = ["baseline"]
    if phase in ("inspect", "remove"):
        names.append("active")
    require(set(os.listdir(folder)) == set(names))
    for name in names:
        path = folder / name
        info = path.lstat()
        require(stat.S_ISREG(info.st_mode) and info.st_uid == os.getuid() and info.st_nlink == 1)
        require(info.st_size == (4194304 if name == "baseline" else 0))
        with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as stream:
            require(os.fstat(stream.fileno()).st_ino == info.st_ino)
            data = stream.read(info.st_size + 1)
            require(hashlib.sha256(data).hexdigest() == digest if name == "baseline" else data == b"")
        ids.append(info.st_ino)
    if phase != "before":
        require(ids[:len(pinned)] == pinned and len(pinned) >= 3)
    if phase == "remove":
        require(len(pinned) == 4 and (folder / "active").lstat().st_ino == pinned[-1])
        (folder / "active").unlink()
    print(json.dumps(ids))
