"""Isolated per-host fixtures for the Go workflow controller.

Input is a single embedded operation sent over the existing SSH transport.
The controller never supplies shell text. Faults are external tool executions.
"""
import errno
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import signal
import socket
import subprocess
import time
import urllib.request
import uuid


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def run(*cmd, timeout=30, check=True):
    result = subprocess.run(list(map(str, cmd)), stdin=subprocess.DEVNULL,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=timeout, pass_fds=worker_fds())
    if check:
        require(result.returncode == 0, "command failed: " + str(cmd[0]))
    return result.stdout.decode(errors="replace")


def wait(test, seconds=60):
    deadline = time.monotonic() + seconds
    while not test():
        if time.monotonic() >= deadline:
            raise TimeoutError("condition deadline")
        time.sleep(.2)


def save(name, data):
    path = root / name
    tmp = path.with_suffix(".new")
    tmp.write_text(json.dumps(data))
    tmp.replace(path)


def load(name):
    return json.loads((root / name).read_text())


def identity(pid):
    try:
        fields = Path(f"/proc/{pid}/stat").read_text().rsplit(")", 1)[1].split()
        if fields[0] != "Z":
            return int(fields[19])
    except (FileNotFoundError, ProcessLookupError):
        pass


def running(item):
    return identity(item["pid"]) == item["start_ticks"]


def mounted():
    for row in Path("/proc/self/mountinfo").read_text().splitlines():
        fields = row.split()
        if fields[4] == str(mount):
            require(fields[fields.index("-") + 2] == "DingoFS:" + req["fs"],
                    "foreign mount")
            return fields[0]
    return ""


def check_mount():
    item = load("client")
    require(running(item) and mounted() == item.get("mount_id") and item.get("mount_id"),
            "managed client unavailable")


def stop(kind):
    if not (root / kind).exists():
        if kind == "client":
            require(not mounted(), "unexpected mount")
        return
    info = load(kind)
    if kind in ("client","negative") and mounted():
        require(mounted() == info.get("mount_id"), "mount ownership changed")
        unmount_owned(info)
    if running(info):
        fd = os.pidfd_open(info["pid"])
        try:
            cmdline = Path(f"/proc/{info['pid']}/cmdline").read_bytes().split(b"\0")
            require(running(info) and os.fsencode(root / (kind + ".conf")) in cmdline,
                    "process identity changed")
            signal.pidfd_send_signal(fd, signal.SIGTERM)
        finally:
            os.close(fd)
        wait(lambda: not running(info), 30)


def flags(base, overrides, output):
    rows = {}
    for line in Path(base).read_text().splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        key, sep, value = line.partition("=")
        require(sep and re.fullmatch(r"--[a-zA-Z0-9_.-]+", key), "invalid base config")
        rows[key] = value
    rows.update(overrides)
    output.write_text("".join(f"{k}={str(v).lower() if isinstance(v,bool) else v}\n"
                              for k, v in rows.items()))


def component_pid(proc, binary, forwarded):
    # Only the owned foreground CLI and its verified direct child are eligible.
    deadline = time.monotonic() + 10
    while time.monotonic() < deadline and proc.poll() is None:
        for path in Path(f"/proc/{proc.pid}/task").glob("*/children"):
            try:
                for child in path.read_text().split():
                    pid = int(child)
                    base = Path("/proc") / child
                    if os.getpgid(pid) != proc.pid or not (base / "exe").samefile(binary):
                        continue
                    actual = (base / "cmdline").read_bytes().split(b"\0")[1:-1]
                    if actual == [os.fsencode(a) for a in forwarded]:
                        return pid
            except (FileNotFoundError, ProcessLookupError):
                continue
        time.sleep(.02)
    if proc.poll() is None:
        os.killpg(proc.pid, signal.SIGKILL)
        proc.wait(timeout=5)
    raise RuntimeError("cannot verify dingo child process")


def verify_mds_failure(code, message, endpoint):
    # FUSE may exit normally after its init callback rejects the only MDS.
    # Accept this only with evidence from this attempt and this exact endpoint.
    message = message.lower()
    no_mds = (endpoint and "check mds addr fail, addr(" + endpoint + ")" in message
              and "rpc init fail" in message and "no alive mds addr" in message)
    connection = re.search(
        r"(mds|rpc|connect).*(timeout|timed out|refused|unreachable|failed|no alive mds addr)",
        message)
    require((code > 0 and connection) or (code == 0 and no_mds),
            f"missing MDS connection failure evidence (exit={code}, init={bool(no_mds)})")


def start(kind, args, restart=False, negative=False):
    client = kind == "client"
    if restart:
        require(not running(load(kind)), "original process still running")
    stop(kind)
    conf = root / ("negative.conf" if negative else kind + ".conf")
    logs = root / "logs"
    logs.mkdir(exist_ok=True)
    if restart:
        old = load(kind)
        binary, tail, attrs, port = old["binary"], old["tail"], old["attrs"], old["port"]
    else:
        opts = args.get("override_args", {}).copy()
        opts.update(args.get("per_client_override_args", {}).get(role, {}))
        opts.update({"--log_dir": str(logs), "--daemonize": False})
        if client:
            binary = req["client_binary"]
            port = node["ClientPort"]
            opts["--vfs_dummy_server_port"] = port
            if req["id"].startswith("TC-FAULT-CACHE-CLUSTER-SMOKE-"):
                opts["--cache_group"] = group
            if args.get("disk_resource"):
                dirs = []
                for i in range(args.get("cache_dir_count", 1)):
                    path = disk / f"data{i}"
                    require(os.path.ismount(disk), "missing disk")
                    path.mkdir(exist_ok=True)
                    dirs.append(str(path) + ":" + str(args["cache_dir_size_mb"]))
                opts["--cache_dir"] = ",".join(dirs)
            else:
                path = root / "client-data"
                if args.get("cleanup_cache_dirs") and path.exists():
                    shutil.rmtree(path)
                path.mkdir(exist_ok=True)
                opts["--cache_dir"] = str(path)
            for old, new in (("upload", "put"), ("download", "get")):
                key = "--storage_" + old + "_max_tries"
                if key in opts:
                    helptext = subprocess.run([binary, "--help"], capture_output=True,
                                              timeout=15)
                    known = set(re.findall(rb"--[a-z_]+(?==)", helptext.stdout + helptext.stderr))
                    target = "--storage_" + new + "_max_tries"
                    if key.encode() not in known and target.encode() in known:
                        opts[target] = opts.pop(key)
                        opts.pop("--storage_" + old + "_retry_backoff_base_ms", None)
            mds = args.get("mds_addr") or ",".join(n["MDS"] for n in nodes)
            tail = ["mds://" + mds + "/" + req["fs"], str(mount)]
            attrs = {"mount_path": str(mount)}
            flags(req["client_config"], opts, conf)
        else:
            port = int(args.get("listen_port", isolated_port))
            binary = str(Path(req["client_binary"]).parents[2] / "dingo-cache/main/dingo-cache")
            data = root / "cache-data"
            data.mkdir(exist_ok=True)
            tail = ["--id=" + member] if req["id"] == "TC-FAULT-EXTERNAL-CHAOS-034" else []
            opts.update({"--id": member, "--listen_ip": node["Host"], "--listen_port": port,
                         "--cache_dir": str(data), "--group_name": group,
                         "--mds_addrs": ",".join(n["MDS"] for n in nodes)})
            attrs = dict(group_name=group, memberid=member, cache_dir=str(data))
            flags("/home/rocky/pkg/v52/dingo-cache.conf", opts, conf)
    require(not client or not mounted(), "existing mount")
    with socket.socket() as probe:
        if restart:
            probe.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        probe.bind(("", port))
    output = root / ("negative.out" if negative else kind + ".out")
    options = ["--conf", str(conf), "--daemonize=false"]
    cli = req.get("launcher") == "dingo"
    command = [binary] + options + tail
    if cli:
        command = ([req["dingo"], "fs", "mount"] + tail + options if client else
                   [req["dingo"], "cache", "start"] + options + tail)
    with open(output, "wb" if negative else "ab") as log:
        proc = subprocess.Popen(command,
                                cwd=root, stdin=subprocess.DEVNULL, stdout=log, stderr=log,
                                start_new_session=True)
    pid = component_pid(proc, binary, command[3:]) if cli else proc.pid
    ticks = identity(pid)
    require(ticks, "service failed at startup")
    info = dict(pid=pid, launcher_pid=proc.pid, start_ticks=ticks, attrs=attrs, binary=binary, tail=tail, port=port)
    save("negative" if negative else kind, info)
    def ready():
        if proc.poll() is not None:
            if negative:
                return True
            raise RuntimeError("managed service exited")
        if client:
            return mounted()
        return any(m["member_id"] == member and m.get("state", 0) == 1 for m in members(group))
    wait(ready, args.get("mount_ready_timeout", 90))
    if client and mounted():
        info["mount_id"] = mounted()
        save("negative" if negative else kind, info)
    if negative:
        # A FUSE mount can appear before MDS initialization has completed.
        if proc.poll() is None:
            try:
                proc.wait(timeout=args.get("mount_ready_timeout", 30))
            except subprocess.TimeoutExpired:
                stop("negative")
                raise RuntimeError("negative mount still running at deadline")
        if mounted():
            stop("negative")
            raise RuntimeError("negative mount left a live mount")
        verify_mds_failure(proc.returncode, output.read_text(errors="replace"),
                           args.get("mds_addr"))
        return {}
    if client:
        check_mount()
        base.mkdir(exist_ok=True)
    target = dict(attrs, pid=pid, start_ticks=ticks, config_path=str(conf),
                  host=node["Host"], run_root=str(root))
    return dict(target=target, path_root=str(root), path=attrs.get("cache_dir", ""))


def sudo(*argv):
    return run("sudo", "-n", *argv, timeout=45).strip()


def make_disk(a):
    size = int(a["size_mb"])
    require(128 <= size <= 1024, "disk size")
    parent = disk.parent.parent
    parent.mkdir(mode=0o700, exist_ok=True)
    require(parent.resolve() == parent and parent.stat().st_uid == os.getuid()
            and not parent.stat().st_mode & 0o022, "unsafe disk directory")
    disk.parent.mkdir(mode=0o700)
    disk.mkdir(mode=0o700)
    image = disk.parent / "disk.img"
    with image.open("xb") as stream:
        stream.truncate(size << 20)
    record = dict(image=str(image), root=str(disk.parent), mount=str(disk), dm="")
    dev = sudo("losetup", "--find", "--show", image)
    require(re.fullmatch(r"/dev/loop[0-9]+", dev), "not a loop device")
    record["loop"] = dev
    save("disk", record)
    if a.get("device_mapper"):
        dm = "dingofs-test-" + hashlib.sha256(req["run"].encode()).hexdigest()[:16]
        sudo("dmsetup", "create", dm, "--table", f"0 {size * 2048} linear {dev} 0")
        record["dm"] = dm
        dev = "/dev/mapper/" + dm
        save("disk", record)
    require(sudo("losetup", "-n", "-O", "BACK-FILE", record["loop"]) == str(image),
            "invalid disk backing")
    if record["dm"]:
        device = os.stat(record["loop"]).st_rdev
        table = sudo("dmsetup", "table", record["dm"]).split()
        require(table == ["0", str(size * 2048), "linear",
                          f"{os.major(device)}:{os.minor(device)}", "0"]
                and os.stat(dev).st_rdev == os.makedev(*map(int, sudo(
                    "dmsetup", "info", "-c", "--noheadings", "--separator", ":",
                    "-o", "major,minor", record["dm"]).split(":"))), "invalid disk mapping")
    sudo("mkfs.ext4", "-q", dev)
    sudo("mount", "-o", "nodev,nosuid,noexec", dev, disk)
    sudo("chown", str(os.getuid()), disk)
    return dict(record, path_root=str(disk.parent), path=str(disk / "data0"),
                block=dict(host=node["Host"], run_root=str(disk.parent),
                           cache_dir=str(disk / "data0/cache")))


def drop_disk():
    if not (root / "disk").exists():
        require(not disk.parent.exists(), "untracked test disk")
        return
    rec = load("disk")
    loop = rec["loop"]
    require(sudo("losetup", "-n", "-O", "BACK-FILE", loop) == rec["image"], "disk replaced")
    if rec["dm"]:
        table = sudo("dmsetup", "table", rec["dm"]).split()
        device = os.stat(loop).st_rdev
        require(table[2:4] == ["linear", f"{os.major(device)}:{os.minor(device)}"],
                "mapper not restored")
    if os.path.ismount(disk):
        expected = "/dev/mapper/" + rec["dm"] if rec["dm"] else loop
        require(run("findmnt", "-n", "-o", "SOURCE", "--target", disk).strip() == expected,
                "disk identity changed")
        sudo("umount", disk)
    if rec["dm"]:
        sudo("dmsetup", "remove", rec["dm"])
    sudo("losetup", "-d", loop)
    shutil.rmtree(disk.parent)
    (root / "disk").unlink()


def members(name):
    output = run(req["dingo"], "cache", "member", "list", "--mdsaddr", node["MDS"],
                 "--format", "json")
    doc = json.loads(output)
    require(doc["error"]["code"] == 0, "member list failed")
    return [m for m in doc["result"]["members"] if name is None or m.get("group_name") == name]


def metrics(ip, port, pattern):
    url = f"http://{ip}:{port}/vars/{pattern}?console=1"
    with urllib.request.build_opener(urllib.request.ProxyHandler({})).open(url, timeout=5) as res:
        return res.read().decode()


def sizes(isolated=False, selected=None):
    peers = [(node["Host"], load("cache")["port"])] if isolated else [
        (n["Host"], n["CachePort"]) for n in nodes]
    result = {}
    for i, (host, port) in enumerate(peers, 1):
        if selected and "cache" + str(i) not in selected:
            continue
        values = re.findall(r"used_bytes[^:\n]*:\s*(\d+)", metrics(host, port, "*used_bytes*"))
        require(values, "missing usage evidence")
        result["cache" + str(i)] = sum(map(int, values))
    return result


def isolated_cleanup():
    stop("cache")
    if not (root / "cache").exists():
        return
    saved = load("cache")
    require(saved["attrs"]["memberid"] == member and saved["attrs"]["group_name"] == group,
            "wrong isolated identity")
    def lookup():
        rows = members(None)
        require(not any(m.get("group_name") == group and m["member_id"] != member for m in rows),
                "foreign cache member")
        hits = [m for m in rows if m["member_id"] == member]
        if not hits:
            return None
        m = hits[0]
        require(len(hits) == 1 and m["ip"] == node["Host"] and m["port"] == saved["port"]
                and m.get("group_name", "") in ("", group), "cache identity mismatch")
        return m
    def offline():
        m = lookup()
        return not m or m.get("state", 0) == 3
    wait(offline, 180)
    for action in ("unlock", "leave", "delete"):
        m = lookup()
        if not m:
            return
        require(m.get("state", 0) == 3 and not running(saved), "cache still active")
        if action == "unlock" and m.get("locked", False) is False:
            continue
        if action == "leave" and not m.get("group_name"):
            continue
        args = ["--memberid", member, "--ip", node["Host"], "--port", str(saved["port"])]
        if action == "leave":
            args += ["--group", group]
        if action == "delete":
            require(m.get("locked", False) is False and not m.get("group_name"), "member not released")
            args = [member]
        reply = json.loads(run(req["dingo"], "cache", "member", action, *args,
                              "--noconfirm", "--mdsaddr", node["MDS"], "--format", "json"))
        require(reply["error"]["code"] == 0, "cache cleanup " + action)
    wait(lambda: lookup() is None, 60)


def isolated_offline(rows, saved):
    # A graceful leave drops group_name before heartbeat expiry. Track only the
    # original member and endpoint until MDS explicitly marks it offline.
    require(saved["attrs"]["memberid"] == member and saved["attrs"]["group_name"] == group,
            "wrong isolated cache identity")
    require(not any(m.get("group_name") == group and m["member_id"] != member for m in rows),
            "foreign cache member")
    hits = [m for m in rows if m["member_id"] == member]
    if not hits:
        return False
    item = hits[0]
    require(len(hits) == 1 and item["ip"] == node["Host"] and item["port"] == saved["port"]
            and item.get("group_name", "") in ("", group), "cache identity mismatch")
    return not running(saved) and item.get("state") == 3


def usage_growth(before, after):
    expected = {"cache1", "cache2", "cache3"}
    require(set(before) == set(after) == expected, "missing cache usage")
    growth = {k: after[k] - before[k] for k in sorted(expected)}
    require(min(growth.values()) >= 0, "cache usage fell during weight probe")
    return growth


def cache_step(op, a, v):
    isolated = (root / "cache").exists()
    name = group if isolated else req["cache_group"]
    timeout = a.get("timeout", 120)
    if op == "stop_isolated_cache":
        stop("cache")
    elif op == "cleanup_isolated_cache_members":
        isolated_cleanup()
    elif op == "verify_cache_eviction":
        wait(lambda: any(b"Delete block file success for cache full" in p.read_bytes()
                         for p in (root / "logs").rglob("*") if p.is_file()), timeout)
    elif op == "weight":
        peer = nodes[int(a["cache"][-1]) - 1]
        rows = [m for m in members(name) if m["member_id"] == peer["Member"]
                and m["ip"] == peer["Host"] and m["port"] == peer["CachePort"]]
        require(len(rows) == 1 and rows[0]["state"] == 1, "unavailable weight target")
        return {"weight": rows[0].get("weight", 0)}
    elif op in ("wait_cache_members_online", "verify_cache_member", "start_cache",
                "restore_cache_cluster"):
        def ready():
            if (isolated and op == "verify_cache_member" and a.get("member_id") == member
                    and a.get("group_name") == group and v == {"online_count": 0, "total_count": 1}):
                return isolated_offline(members(None), load("cache"))
            rows = members(name)
            ids = [member] if isolated else [n["Member"] for n in nodes]
            if any(m["member_id"] not in ids and m.get("state", 0) == 1 for m in rows):
                raise RuntimeError("unexpected online member")
            rows = [m for m in rows if m["member_id"] in ids]
            count = sum(m.get("state", 0) == 1 for m in rows)
            if "total_count" in v and len(rows) != int(v["total_count"]):
                return False
            if "member_weight" in v:
                return cache_step("weight", a, {})["weight"] == v["member_weight"]
            if op == "start_cache":
                return any(m["member_id"] == ids[int(a["cache"][-1])-1]
                           and m.get("state", 0) == 1 for m in rows)
            return count == int(v.get("online_count", a.get("online_count", len(ids))))
        wait(ready, timeout)
    elif op == "capture_cache_usage":
        return sizes(isolated, a.get("caches"))
    elif op == "verify_cache_usage_delta":
        deltas = {}
        def matches():
            nonlocal deltas
            now = sizes(isolated, a.get("caches"))
            names = a.get("caches", [a["cache"]] if "cache" in a else list(now))
            deltas = {k: now[k] - a["baseline"][k] for k in names}
            if "cache1_delta_le" in v:
                deltas = usage_growth({k: a["baseline"][k] for k in now}, now)
            deltas["total"] = sum(deltas.values())
            for key, value in v.items():
                label, condition = key.split("_delta_")
                if (deltas[label] > size(value)) != (condition == "gt"):
                    return False
            if "cache1_delta_le" in v:
                time.sleep(1)
                return now == sizes()
            return True
        wait(matches, timeout)
        return {"growth": deltas}
    elif op == "verify_cache_weight_ratio":
        usage = {}
        def matches():
            nonlocal usage
            now = sizes()
            usage = usage_growth(a["before"], now)
            weights = [cache_step("weight", {"cache": k}, {})["weight"] for k in usage]
            if sum(usage.values()) < size("1G") or weights != [600, 300, 300]:
                return False
            if not all(abs(n/sum(usage.values()) - w/sum(weights)) <= a["tolerance"]
                       for n, w in zip(usage.values(), weights)):
                return False
            time.sleep(1)
            return now == sizes()
        wait(matches, timeout)
        return {"growth": usage}
    elif op == "clear_remote_cache_via_api":
        # Never evict unrelated data to manufacture an empty starting point.
        # Unique run paths make prior content irrelevant. Require a quiet
        # baseline, then count only growth from the new writes.
        initial = {}
        def quiet():
            nonlocal initial
            initial = sizes()
            time.sleep(1)
            return initial == sizes()
        wait(quiet, timeout)
        return {"before": initial}
    else:
        raise ValueError("unsupported cache operation")
    return {}


def verify_connections(a):
    check_mount()
    pid = load("client")["pid"]
    endpoints = a.get("endpoints", [a.get("endpoint")])
    def connected():
        raw = run("ss", "-Hntp4", "state", "established")
        found = any(f"pid={pid}," in line and any(ep in line.split() for ep in endpoints)
                    for line in raw.splitlines())
        return found == a.get("connected", True)
    wait(connected, a.get("timeout", 15))


def prepare_cache_restore(execution):
    # Only the temporary cache can recreate its working directory while hidden.
    # Keep regenerated files separate. The chaos tool alone restores the backup.
    saved = load("cache")
    data = root / "cache-data"
    require(str(uuid.UUID(execution)) == execution and saved["attrs"]["memberid"] == member
            and saved["attrs"]["group_name"] == group and saved["attrs"]["cache_dir"] == str(data)
            and running(saved), "isolated cache ownership changed")
    tag = hashlib.sha256(execution.encode()).hexdigest()[:12]
    backup = root / ("cache-data.dingofs-chaos-" + tag)
    pending = root / ("cache-regenerated-" + tag)
    require(backup.is_dir() and not backup.is_symlink() and backup.stat().st_uid == os.getuid(),
            "missing owned cache backup")
    if os.path.lexists(data):
        require(data.is_dir() and not data.is_symlink() and data.stat().st_uid == os.getuid()
                and not os.path.lexists(pending) and not os.path.ismount(data)
                and all(p.name == member and p.is_dir() and not p.is_symlink()
                        for p in data.iterdir()), "unexpected regenerated cache contents")
        data.rename(pending)
    return {"inode": str(backup.stat().st_ino)}


# A separate SSH session may be cleaning up after a controller timeout.
# Keep leases on local storage, never on the FUSE mount under test.
worker_fd = None


def worker_fds():
    return () if worker_fd is None else (worker_fd,)


class RollingIOError(RuntimeError):
    """Bounded metadata from a failed rolling-restart operation."""


def metadata_errors(tail):
    # Only report the operation and status, never a name or an RPC payload.
    matches = re.findall(r"\b(lookup|getattr|readdir|rename|unlink|create|open) \([^\n)]{1,512}\): ([A-Za-z_][A-Za-z_0-9]{0,30}\b(?: \(errno:\d+\))?)", tail)
    return [op + " " + status for op, status in matches if status != "OK"][-20:]


def snapshot():
    workers = []
    for path in root.glob("worker-*.json"):
        try:
            info = json.loads(path.read_text())
            if running(info):
                proc = Path("/proc") / str(info["pid"])
                workers.append(dict(pid=info["pid"], op=info["op"],
                                    state=(proc / "stat").read_text().rsplit(")", 1)[1].split()[0],
                                    wchan=(proc / "wchan").read_text()[:64]))
        except (FileNotFoundError, ProcessLookupError):
            continue
    # Collect bounded, allowlisted diagnostics, not raw SDK logs or credentials.
    diagnostics = {}
    for pattern in ("access_*.log", "dingo-client.error.log.*", "dingo-client.warn.log.*", "aws_sdk_*.log"):
        files = sorted((root / "logs").glob(pattern))
        if not files:
            continue
        if files[-1].is_symlink() or not files[-1].is_file():
            continue
        with files[-1].open("rb") as stream:
            stream.seek(max(0, os.fstat(stream.fileno()).st_size - 65536))
            tail = stream.read(65536).decode(errors="replace")
        diagnostics[files[-1].name] = re.findall(
            r"CacheFull|IoError|NetError|AWS_IO_SOCKET_TIMEOUT|out of tries \d+/\d+|"
            r"Reached timeout=\d+ms|(?:read|write|fsync|release) \([0-9,]+\): \w+[^\n]{0,80}?<[0-9.]+>",
            tail)[-20:]
        if pattern.startswith("access_"):
            diagnostics[files[-1].name].extend(metadata_errors(tail))
        if pattern.startswith("dingo-client.warn"):
            missing = re.findall(r"Fail to upload stage BlockHandle\{[^}\n]{1,120} index=(\d+) "
                                 r"size=4194304\} that is already gone: NotFound: block not cached", tail)
            diagnostics[files[-1].name].extend("stage block already gone index=" + i for i in missing[-16:])
    state = load("reader-state") if (root / "reader-state").exists() else None
    return dict(workers=workers, mount_id=mounted(), diagnostics=diagnostics, reader=state)


STAGE_CASES = ("TC-FAULT-CLIENT-CACHE-002", "TC-FAULT-CLIENT-CACHE-003")


class StageBacklog(TimeoutError):
    """Only a completed status probe can report this specific evidence hold."""


def stage_counts():
    # urllib preserves CRLF from /vars. Keep the numeric and uniqueness checks strict.
    text = metrics(node["Host"], node["ClientPort"], "*stage_blocks*").replace("\r\n", "\n")
    rows = re.findall(r"disk_cache_(\d+)_stage_blocks[ \t]*:[ \t]*(\d+)[ \t]*$", text, re.M)
    require(sorted(i for i, _ in rows) == ["0", "1"], "missing or ambiguous stage counters")
    return [int(n) for _, n in sorted(rows)]


def wait_stage_empty(timeout):
    deadline = time.monotonic() + timeout
    while True:
        # Never turn a watchdog or HTTP timeout into a backlog observation.
        latest = stage_counts()
        if not any(latest):
            return
        if time.monotonic() >= deadline:
            save("stage-hold", dict(counts=latest, mount_id=mounted()))
            raise StageBacklog(f"stage blocks not drained: {latest}")
        time.sleep(.2)


def stage_identity():
    require(req["restoring"] and req["id"] in STAGE_CASES and role == "fs1",
            "unexpected stage recovery")
    check_mount()
    rec = load("disk")
    require(not rec["dm"] and rec["mount"] == str(disk) and disk.resolve() == disk
            and rec["image"] == str(disk.parent / "disk.img") and os.path.ismount(disk)
            and re.fullmatch(r"/dev/loop[0-9]+", rec["loop"])
            and sudo("losetup", "-n", "-O", "BACK-FILE", rec["loop"]) == rec["image"]
            and run("findmnt", "-n", "-o", "SOURCE", "--target", disk).strip() == rec["loop"],
            "unverified stage disk")
    hold = load("stage-hold")
    require(hold["mount_id"] == mounted() and any(hold["counts"]), "stage mount changed")
    states = metrics(node["Host"], node["ClientPort"], "*disk_cache_*")
    rows = re.findall(r'disk_cache_(\d+)_running_status\s*:\s*"?([A-Za-z]+)', states)
    require(sorted((i, s.upper()) for i, s in rows) == [("0","UP"),("1","UP")],
            "stage disks not healthy")
    counts = stage_counts()
    require(all(n <= prior for n, prior in zip(counts, hold["counts"])), "new stage writes")
    return counts


def stage_blocks():
    """Accept just the isolated fixture's single 64 MiB slice, never arbitrary files."""
    import stat
    entries = {}
    staged = [[], []]
    slices = set()
    device = disk.stat().st_dev
    locks = []
    for i in range(2):
        folder = disk / f"data{i}"
        require(folder.resolve() == folder and folder.is_dir(), "missing cache root")
        roots = list(folder.iterdir())
        require(len(roots) == 1 and str(uuid.UUID(roots[0].name)) == roots[0].name,
                "unexpected cache namespace")
        def visit(directory):
            for path in directory.iterdir():
                info = path.lstat()
                require(info.st_dev == device and not stat.S_ISLNK(info.st_mode), "unsafe cache path")
                if stat.S_ISDIR(info.st_mode):
                    visit(path)
                    continue
                name = str(path.relative_to(folder))
                if path == roots[0] / ".lock":
                    require(stat.S_ISREG(info.st_mode) and info.st_size == 36, "invalid disk lock")
                    locks.append((roots[0].name, str(uuid.UUID(path.read_text()))))
                    continue
                match = re.fullmatch(
                    r"[a-f0-9-]{36}/(cache|stage/\d+)/blocks/\d+/\d+/(\d+)_(\d+)_4194304", name)
                require(match and stat.S_ISREG(info.st_mode) and info.st_size == 4 << 20,
                        "unexpected cache block")
                slices.add(match[2])
                index = int(match[3])
                require(0 <= index < 16, "unexpected stage block index")
                if match[1] != "cache":
                    staged[i].append(index)
                # Cache and stage paths may be hard links to the same block.
                prior = entries.setdefault(index, (path, info.st_ino))
                require(prior[1] == info.st_ino, "conflicting stage copies")
        visit(folder)
    require(len(slices) == 1 and len(entries) == 16, "incomplete stage archive")
    require(len(locks) == 2 and locks[0][0] == locks[1][0] and locks[0][1] != locks[1][1],
            "ambiguous stage disks")
    return entries, [sorted(v) for v in staged], locks


def archive_stage(expected, out):
    before = stage_identity()
    entries, staged, locks = stage_blocks()
    require(all(len(v) >= n for v, n in zip(staged, before)), "missing staged data")
    digest = hashlib.sha256()
    for i in range(16):
        path, inode = entries[i]
        with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW), "rb") as stream:
            require(os.fstat(stream.fileno()).st_ino == inode, "stage inode changed")
            data = stream.read((4 << 20) + 1)
        require(len(data) == 4 << 20 and all(
            data[k << 20:(k+1) << 20] == payload(4*i+k, 1 << 20) for k in range(4)),
            f"stage block content mismatch index={i}")
        digest.update(data)
        require(out.write(data) == len(data), "short stage export")
    require(digest.hexdigest() == expected, "stage checksum mismatch")
    require(before == stage_identity() and (entries, staged, locks) == stage_blocks(),
            "stage changed during archive")
    return dict(sha256=expected, bytes=64 << 20, counts=before, staged=staged,
                mount_id=mounted(), owner=req["run"])


def read_only(op, args):
    if op in ("verify_local_disk_cache_status", "verify_client_endpoint_connection",
              "verify_client_any_endpoint_connection", "verify_mds_unavailable",
              "verify_thp_mode", "capture_cache_usage", "verify_cache_usage_delta",
              "verify_cache_weight_ratio", "wait_cache_members_online", "verify_cache_member"):
        # These probes only sample state. A previous write can still be in a
        # background queue, so require both modes explicitly disabled.
        if req.get("id") in STAGE_CASES:
            return False
        try:
            flags = (root / "client.conf").read_text().splitlines()
        except (OSError, UnicodeError):
            return False
        return all([line for line in flags if line.startswith(key + "=")] == [key + "=false"]
                   for key in ("--enable_stage", "--vfs_data_writeback"))

    return op in ("rebalance_reader", "rebalance_gate", "dd_read_with_verify", "fio_read", "verify_clients", "verify_mount") or (
        op == "dfs_cache_rebalance_update_consistency" and
        args.get("phase") in ("mark_shrunk", "mark_recovered", "verify_stop"))


def guarded_dispatch(op, args, verify):
    global worker_fd
    if op == "freeze":
        (root / "draining").touch()
        return snapshot()
    fd = os.open(root, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        if op in ("drain", "cleanup", "verify_recovered_read", "archive_stage"):
            require((root / "draining").is_file(), "missing drain fence")
            def idle():
                try:
                    fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    return True
                except BlockingIOError:
                    return False
            wait(idle, args.get("timeout", 90))
            if op == "archive_stage":
                import sys
                require(not list(root.glob("uncertain-*")) and not list(root.glob("worker-*.json")),
                        "unsafe stage archive")
                return archive_stage(args["expected"], sys.stdout.buffer)
            if op == "verify_recovered_read":
                require(req["restoring"] and not list(root.glob("uncertain-*"))
                        and not list(root.glob("worker-*.json")), "unsafe read recovery")
                check_mount()
                result = recovered_read(args)
                check_mount()
                return result
            if op == "drain":
                if not args.get("explicit"):
                    require(not list(root.glob("uncertain-*")) and not list(root.glob("worker-*.json")),
                            "worker exit or write completion unknown")
                if mounted():
                    if (root / "negative").exists() and running(load("negative")):
                        require(mounted() == load("negative").get("mount_id"), "wrong negative mount")
                        return dict(mounted=False)
                    check_mount()
                    return dict(mounted=True)
                return dict(mounted=False)
            if not args.get("explicit"):
                require(not list(root.glob("uncertain-*")) and not list(root.glob("worker-*.json")),
                        "worker exit or write completion unknown")
                if (root / "stage-hold").exists() or "stage_sha256" in args:
                    require(args.get("stage_sha256") and args["remove_data"], "stage evidence required")
                    with open(os.devnull, "wb") as sink:
                        archive_stage(args["stage_sha256"], sink)
            cleanup(args["remove_data"])
            return {}
        fcntl.flock(fd, fcntl.LOCK_SH | fcntl.LOCK_NB)
        if not req.get("restoring"):
            require(not (root / "draining").exists(), "workflow draining")
        worker_fd = fd
        pid = os.getpid()
        name = "worker-%d.json" % pid
        save(name, dict(pid=pid, start_ticks=identity(pid), op=op))
        try:
            stage_check = (op == "verify_local_disk_cache_status" and req.get("id") in STAGE_CASES
                           and not args.get("down_indexes"))
            if op == "fault_path_loss_during_write" and req.get("id") in STAGE_CASES:
                # Fence before writing, including loss of SSH between the writer
                # and its subsequent stage status check.
                (root / "stage-hold").touch(exist_ok=False)
            if stage_check:
                require((root / "stage-hold").is_file(), "missing stage writer fence")
            result = dispatch(op, args, verify)
            if stage_check:
                (root / "stage-hold").unlink()
            return result
        except StageBacklog:
            # stage-hold requires a durable archive before automatic cleanup.
            raise
        except (TimeoutError, InterruptedError, subprocess.TimeoutExpired):
            if not read_only(op, args):
                (root / ("uncertain-" + str(pid))).touch()
            raise
        finally:
            (root / name).unlink(missing_ok=True)
    finally:
        worker_fd = None
        os.close(fd)


def unmount_owned(info):
    for attempt in range(4):
        require(mounted() == info["mount_id"] and info["mount_id"], "mount ownership changed")
        result = subprocess.run([shutil.which("fusermount3") or "fusermount", "-u", str(mount)],
                                capture_output=True, timeout=10, env=dict(os.environ, LC_ALL="C"))
        if not result.returncode:
            wait(lambda: not mounted(), 15)
            return
        busy = b"device or resource busy" in result.stderr.lower()
        if not busy or attempt == 3:
            text = result.stderr.decode(errors="replace").lower()
            reason = next((s for s in ("device or resource busy", "permission denied",
                                      "operation not permitted", "not mounted", "invalid argument",
                                      "transport endpoint is not connected") if s in text), "unmount rejected")
            raise RuntimeError(f"fusermount exit={result.returncode} attempts={attempt+1}: {reason}")
        time.sleep(2 ** attempt)


def cleanup(remove_data):
    if (root / "negative").exists() and running(load("negative")):
        stop("negative")
    if remove_data and (root / "client").exists() and mounted():
        check_mount()
        # Another client may already have removed this shared run root. Ignore
        # ENOENT only for that root, never for children or the mount itself.
        try:
            shutil.rmtree(base)
        except FileNotFoundError as exc:
            if exc.filename not in (base, str(base)):
                raise
            check_mount()
            require(not base.exists(), "run directory reappeared")
    stop("client")
    isolated_cleanup()
    drop_disk()
    require(not mounted() and not any(
        row.split()[4].startswith(str(root) + "/")
        for row in Path("/proc/self/mountinfo").read_text().splitlines()), "residual mount")
    shutil.rmtree(root)


def dispatch(op, a, v):
    if op == "prepare_cache_restore":
        return prepare_cache_restore(a["execution"])
    elif op == "verify_cache_restore":
        path = root / "cache-data"
        require(path.is_dir() and not path.is_symlink() and str(path.stat().st_ino) == a["inode"]
                and running(load("cache")), "original cache directory or process changed")
    elif op == "set_isolated_client_mounts":
        require(role in a["mount_paths"] or a["mount_paths"], "missing isolated mount")
        require(not mounted(), "unexpected existing mount")
    elif op in ("start_isolated_cache", "restart_cache"):
        return start("cache", a, op == "restart_cache")
    elif op in ("mount_client", "mount_clients", "restart", "mount_client_expect_fail"):
        return start("client", a, op == "restart", op == "mount_client_expect_fail")
    elif op in ("stop_and_umount", "stop_and_umount_clients"):
        if a.get("require_live"):
            check_mount()
        if a.get("remove_data") and mounted() and running(load("client")):
            check_mount()
            if base.exists():
                shutil.rmtree(base)
        stop("client")
    elif op in ("verify_mount", "verify_clients"):
        check_mount()
        base.stat()
    elif op == "verify_client_exited":
        wait(lambda: not running(load("client")), a.get("timeout", 30))
        if a.get("require_unmount"):
            wait(lambda: not mounted(), a["timeout"])
    elif op.startswith("verify_client_"):
        verify_connections(a)
    elif op == "verify_thp_mode":
        mode = Path("/sys/kernel/mm/transparent_hugepage/enabled").read_text()
        require(any(f"[{k}]" in mode for k in a["allowed_modes"]), "unexpected THP mode")
    elif op == "verify_mds_unavailable":
        text = run(req["dingo"], "cluster", "status", "-sv", timeout=a.get("status_timeout", 30))
        rows = [line.split() for line in text.splitlines()
                if len(line.split()) >= 6 and line.split()[1] == "mds"]
        require(len(rows) == 3 and all(x[5] != "Up" for x in rows), "MDS outage not confirmed")
    elif op == "setup_test_disk":
        return make_disk(a)
    elif op == "locate_cache_block":
        check_mount()
        require(os.path.ismount(disk), "test disk lost")
        data_dir = disk / ("data" + str(int(a["cache_index"])))
        candidates = [x for x in [data_dir / "cache", *data_dir.glob("*/cache")]
                      if x.is_dir() and x.resolve() == x]
        require(len(candidates) == 1, "missing or ambiguous cache directory")
        return dict(host=node["Host"], run_root=str(disk.parent), cache_dir=str(candidates[0]))
    elif op == "cleanup_test_disk":
        drop_disk()
    elif op == "check_test_disk_usage":
        require(os.path.ismount(disk), "test disk lost")
        stats = shutil.disk_usage(disk)
        require(stats.free / stats.total <= v["available_ratio_max"], "disk not full")
    elif op == "verify_local_disk_cache_status":
        def disk_ok():
            text = metrics(node["Host"], node["ClientPort"], "*disk_cache_*")
            states = {index: state.upper() for index, state in re.findall(
                r'disk_cache_(\d+)_running_status\s*:\s*"?([A-Za-z]+)', text)}
            return (len(states) == a["expected_count"]
                    and all(states.get(str(i)) == "UP" for i in a.get("up_indexes", []))
                    and all(str(i) in states and states[str(i)] != "UP"
                            for i in a.get("down_indexes", [])))
        wait(disk_ok, a.get("timeout", 120))
        if not a.get("down_indexes") and req["id"] in STAGE_CASES:
            # Stage returns before the background PUT. Do not destroy the only
            # copy of pending data when staging disks are replaced on remount.
            wait_stage_empty(a.get("timeout", 120))
    elif op in ("wait_cache_members_online", "verify_cache_member", "start_cache",
                "restore_cache_cluster", "capture_cache_usage", "verify_cache_usage_delta",
                "verify_cache_weight_ratio", "verify_cache_eviction", "stop_isolated_cache",
                "cleanup_isolated_cache_members", "clear_remote_cache_via_api", "weight"):
        return cache_step(op, a, v)
    elif op in ("wait_boundary", "release_boundary"):
        gate = root / a["barrier"]
        if op == "wait_boundary":
            wait(gate.exists, a["timeout"])
        else:
            gate.with_suffix(".release").touch(exist_ok=False)
    else:
        return workload(op, a, v)
    return {}


def entry(raw):
    global req, root, mount, base, disk, group, member, isolated_port, nodes, node, role
    observations = {}
    try:
        os.umask(0o077)
        req = json.loads(raw)
        limit = int(req.get("budget", (req["params"] or {}).get("timeout", 600))) + 35
        deadline = time.monotonic() + limit
        def deadline_expired(*_):
            if time.monotonic() >= deadline:
                raise TimeoutError("remote operation exceeded watchdog deadline")
            if (root / "draining").exists():
                signal.setitimer(signal.ITIMER_REAL, 0)
                raise InterruptedError("reader cancelled by workflow cleanup")
        signal.signal(signal.SIGALRM, deadline_expired)
        signal.alarm(limit)
        role = req["role"]
        token = req["run"]
        require(re.fullmatch("[A-Z2-7]{26}", token), "invalid run identity")
        nodes = req["nodes"]
        node = nodes[int(role[-1])-1]
        group = "go-fault-" + token.lower()
        member = str(uuid.uuid5(uuid.NAMESPACE_DNS, group))
        isolated_port = 20000 + int(member[:4], 16) % 8000
        root = Path("/tmp/dingofs-" + token)
        disk = Path("/tmp/dingofs-client-disk-tests") / token / "mount"
        mount = root / "mount"
        base = mount / ("go-auto-fault-" + token)
        if req["op"] in ("freeze", "drain", "cleanup") and not root.exists():
            require(not mounted() and not disk.parent.exists(), "untracked resources")
            print(json.dumps(dict(ok=True, absent=True)))
            return
        if req["op"] in ("verify_recovered_read", "archive_stage"):
            require(root.exists(), "missing run directory")
        if not root.exists():
            root.mkdir(mode=0o700)
            (root / "owner").write_text(token)
            mount.mkdir()
        require(root.resolve() == root and root.stat().st_uid == os.getuid()
                and (root / "owner").read_text() == token, "invalid run directory")
        args = req["params"] or {}
        for key, val in dict(cache_group=req["cache_group"], isolated_cache_group=group,
                             isolated_cache_port=str(isolated_port),
                             isolated_cache_member_id=member, client_mount_parent=str(root),
                             run_id=token).items():
            args = json.loads(json.dumps(args).replace("$" + "{" + key + "}", val))
        if read_only(req["op"], args):
            signal.setitimer(signal.ITIMER_REAL, 1, 1)
        if "cohort" in args:
            args["_observations"] = observations
        result = guarded_dispatch(req["op"], args, req["verify"] or {})
        reply = dict(result or {}, ok=True)
    except Exception as exc:
        limit = 512 if isinstance(exc, RollingIOError) else 200
        reply = dict(ok=False, error=type(exc).__name__ + ": " + str(exc)[:limit])
        cause = exc.__cause__ or exc
        if isinstance(cause, OSError) and cause.errno:
            reply["errno"] = cause.errno
    finally:
        signal.alarm(0)
    if observations:
        reply["observations"] = observations
    print(json.dumps(reply))
