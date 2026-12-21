"""Validate normal rsync import and incremental sync across two DingoFS mounts."""

import argparse
import hashlib
import json
import os
import stat
import subprocess
import tempfile
from concurrent.futures import ThreadPoolExecutor
from time import monotonic, sleep
from pathlib import Path


def digest_file(path):
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(65536), b""):
            digest.update(block)
    return digest.hexdigest()


def manifest(root, pool=None):
    entries = {}
    hardlinks = {}
    pending = []
    for path in sorted(root.rglob("*")):
        name = path.relative_to(root).as_posix()
        info = path.lstat()
        entry = {
            "type": stat.S_IFMT(info.st_mode),
            "mode": stat.S_IMODE(info.st_mode),
            "mtime": info.st_mtime_ns // 1_000_000_000,
            "xattrs": {
                key: os.getxattr(path, key, follow_symlinks=False).hex()
                for key in sorted(os.listxattr(path, follow_symlinks=False))
                if key.startswith("user.")
            },
        }
        if stat.S_ISREG(info.st_mode):
            if pool is None:
                entry["sha256"] = digest_file(path)
            else:
                pending.append((entry, pool.submit(digest_file, path)))
            entry["hardlink"] = hardlinks.setdefault((info.st_dev, info.st_ino), name)
        if stat.S_ISLNK(info.st_mode):
            entry["target"] = os.readlink(path)
        entries[name] = entry
    for entry, future in pending:
        entry["sha256"] = future.result()
    return entries


def compare(phase, expected, actual):
    for name in sorted(expected.keys() | actual.keys()):
        if name not in actual:
            raise AssertionError(f"{phase}: {name}: missing")
        if name not in expected:
            raise AssertionError(f"{phase}: {name}: unexpected")
        for field, value in expected[name].items():
            if actual[name].get(field) != value:
                raise AssertionError(
                    f"{phase}: {name}: {field}: expected {value!r}, "
                    f"got {actual[name].get(field)!r}"
                )


def fixture(source, incremental):
    source.chmod(0o755)
    (source / "empty").mkdir()
    (source / "empty").chmod(0o755)
    (source / "payload").write_bytes(b"updated payload" if incremental else b"original payload")
    (source / "payload").chmod(0o640 if incremental else 0o644)
    os.link(source / "payload", source / "hardlink")
    (source / "symlink").symlink_to("payload")
    os.setxattr(source / "payload", "user.sync_generation", b"2" if incremental else b"1")
    timestamp = 1_700_000_020 if incremental else 1_700_000_000
    for path in (source / "empty", source / "payload", source / "symlink"):
        os.utime(path, (timestamp, timestamp), follow_symlinks=False)
    name = "added" if incremental else "obsolete"
    (source / name).write_bytes(name.encode())
    (source / name).chmod(0o644)
    os.utime(source / name, (timestamp, timestamp))


def dataset_fixture(source):
    source.chmod(0o755)
    timestamp = 1_700_000_000
    for group in range(8):
        directory = source / f"group-{group:02d}" / "samples"
        directory.mkdir(parents=True)
        for index in range(128):
            path = directory / f"sample-{index:03d}.bin"
            path.write_bytes(hashlib.sha256(f"{group}/{index}".encode()).digest())
            path.chmod(0o644)
            os.utime(path, (timestamp, timestamp))
        for part in (directory, directory.parent):
            part.chmod(0o755)
            os.utime(part, (timestamp, timestamp))


def received_files(target, groups=range(8)):
    # Observe final names on the receiver. The sender can buffer all 1024
    # payloads before the first remote close has completed.
    flags = os.O_DIRECTORY | os.O_NOFOLLOW | os.O_RDONLY
    count = 0
    for group in groups:
        try:
            parent = os.open(target / f"group-{group:02d}", flags)
            try:
                samples = os.open("samples", flags, dir_fd=parent)
            finally:
                os.close(parent)
        except FileNotFoundError:
            continue
        try:
            count += sum(name.startswith("sample-") and name.endswith(".bin")
                         for name in os.listdir(samples))
        finally:
            os.close(samples)
    return count


def transfer_dataset(command, target, idle=60, budget=240, interval=5, groups=range(8)):
    started = last = monotonic()
    files = 0
    with subprocess.Popen(command) as proc:
        try:
            while True:
                deadline = min(started + budget, last + idle)
                try:
                    status = proc.wait(timeout=min(interval, deadline - monotonic()))
                except subprocess.TimeoutExpired:
                    current = received_files(target, groups)
                    now = monotonic()
                    if current > files:
                        files, last = current, now
                    if now >= started + budget or now >= last + idle:
                        raise subprocess.TimeoutExpired(
                            command, budget if now >= started + budget else idle
                        ) from None
                    continue
                if status:
                    raise subprocess.CalledProcessError(status, command)
                files = received_files(target, groups)
                return
        except BaseException:
            proc.terminate()
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait()
            raise
        finally:
            elapsed = monotonic() - started
            print(f"dataset groups={list(groups)} files={files} elapsed={elapsed:.2f}s "
                  f"files_per_s={files / max(elapsed, .001):.2f}", flush=True)


def sync(source, target, scoped=False, dataset=False):
    filters = ["--filter=R /obsolete", "--filter=P /**"] if scoped else []
    command = ["rsync", "-aXH", "--delete", *filters]
    command.extend(["--", str(source) + "/", str(target) + "/"])
    if not dataset:
        subprocess.run(command, check=True, timeout=60)
        return

    # Dataset import owns a fresh destination. Each rsync copies a distinct
    # directory (no trailing slash) with its own metadata. Never run a delete
    # pass against the shared parent. The incremental fixture stays serial.
    def import_group(group):
        directory = source / f"group-{group:02d}"
        transfer_dataset(["rsync", "-aXH", "--", str(directory), str(target) + "/"],
                         target, groups=(group,))

    with ThreadPoolExecutor(max_workers=8) as pool:
        list(pool.map(import_group, range(8)))


def run(writer_parent, reader_parent):
    with tempfile.TemporaryDirectory(prefix="dingofs-rsync-", dir=writer_parent) as remote:
        target = Path(remote)
        reader = reader_parent / target.name
        for phase in ("initial", "incremental"):
            with tempfile.TemporaryDirectory(prefix="rsync-source-") as local:
                source = Path(local)
                fixture(source, phase == "incremental")
                sync(source, target)
                sleep(10)
                expected = manifest(source)
                compare(phase, expected, manifest(reader))
                print(json.dumps({"phase": phase, "result": "PASS", "entries": len(expected)}))


def directory_mtime(source):
    # The destination is the pinned case directory selected by the Go helper.
    for name in ("alpha", "beta"):
        (source / name).write_bytes(name.encode())
    fixed = 1704164645_000000000
    os.utime(source, ns=(fixed, fixed))
    expected = source.stat().st_mtime_ns
    subprocess.run(["rsync", "-a", "--", str(source) + "/", "./"], check=True, timeout=60)
    first = os.stat(".").st_mtime_ns
    print(expected, first)


def helper(action, phase):
    os.fchdir(3)
    with tempfile.TemporaryDirectory(prefix="rsync-source-") as local:
        source = Path(local)
        if phase == "directory-mtime" and action == "write":
            directory_mtime(source)
            return
        if phase == "dataset":
            dataset_fixture(source)
        else:
            fixture(source, phase == "incremental")
        target = Path(".")
        if action == "write":
            if phase == "archive":
                with tempfile.TemporaryDirectory(prefix="tar-archive-") as work:
                    archive = str(Path(work) / "backup.tar")
                    subprocess.run(
                        ["tar", "--xattrs", "-cf", archive, "-C", str(source), "."],
                        check=True,
                        timeout=30,
                    )
                    subprocess.run(
                        ["tar", "--xattrs", "-xpf", archive, "-C", str(target)],
                        check=True,
                        timeout=30,
                    )
            else:
                sync(source, target, scoped=True, dataset=phase == "dataset")
        else:
            try:
                expected = manifest(source)
                if phase == "dataset":
                    with ThreadPoolExecutor(max_workers=8) as pool:
                        actual = manifest(target, pool)
                else:
                    actual = manifest(target)
                compare(phase, expected, actual)
            except AssertionError as error:
                print(error)
                raise SystemExit(3) from None


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("writer", type=Path, help="Existing writer test directory")
    parser.add_argument("reader", type=Path, help="Same directory on an independent reader mount")
    args = parser.parse_args()
    writer, reader = args.writer.resolve(), args.reader.resolve()
    if writer == reader or not writer.is_dir() or not reader.is_dir():
        parser.error("provide two distinct existing directories on the same filesystem")
    run(writer, reader)


if __name__ == "__main__":
    import sys

    if len(sys.argv) == 4 and sys.argv[1] == "--helper":
        helper(sys.argv[2], sys.argv[3])
    else:
        main()
