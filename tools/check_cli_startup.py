#!/usr/bin/env python3
"""Node-local lifecycle probes for default ports, daemon processes and CLI rejection."""
import argparse
import json
import os
import resource
from pathlib import Path
import signal
import socket
import subprocess
import sys
import tempfile
import time
import uuid


def running(binary):
    for exe in Path("/proc").glob("[0-9]*/exe"):
        try:
            if exe.samefile(binary):
                yield int(exe.parent.name)
        except (FileNotFoundError, ProcessLookupError):
            pass


def wait_for(check, reason):
    for _ in range(300):
        if check():
            return
        time.sleep(.1)
    raise RuntimeError(reason)


def cache_daemon(args, uid):
    """Own exactly one random member, with a port picked on the execution host."""
    if not args.mds or not args.listen_ip:
        raise RuntimeError("--mds and --listen-ip required")
    group = "cli-probe-" + uid[:16]
    with socket.socket() as sock:
        sock.bind((args.listen_ip, 0))
        port = sock.getsockname()[1]

    def member(op, *params):
        argv = [args.dingo, "cache", "member", op, *params, "--mdsaddr", args.mds, "--format", "json"]
        data = json.loads(subprocess.check_output(argv, timeout=10))
        if data["error"]["code"] != 0:
            raise RuntimeError("member operation failed: " + op)
        return data.get("result", {})

    def lookup():
        rows = member("list").get("members", [])
        matches = [m for m in rows if m["member_id"] == uid]
        if not matches:
            return None
        m, = matches
        if (m["ip"], m["port"]) != (args.listen_ip, port) or m.get("group_name", "") not in ("", group):
            raise RuntimeError("unexpected member identity")
        return m

    if lookup():
        raise RuntimeError("member already exists")
    print(json.dumps(dict(member=uid, group=group, port=port)), flush=True)
    flags = [f"--id={uid}", f"--listen_ip={args.listen_ip}", f"--listen_port={port}",
             f"--group_name={group}", f"--mds_addrs={args.mds}", "--cache_size_mb=128",
             f"--cache_dir={Path.cwd()}/cache", f"--log_dir={Path.cwd()}/log"]
    Path("cache").mkdir()
    Path("log").mkdir()
    if args.case.endswith("-conf"):
        file = Path.cwd() / "cache.conf"
        file.write_text("\n".join(flags) + "\n")
        flags = ["--conf", str(file)]
    try:
        with open("console", "wb") as log:
            subprocess.run([args.dingo, "cache", "start", *flags, "--daemonize=true"],
                           check=True, stdout=log, stderr=log, timeout=25)
        wait_for(lambda: len(list(running(args.cache))) == 1, "missing cache process")
        def online():
            m = lookup()
            return m and m.get("state") == 1 and m.get("group_name") == group
        wait_for(online, "missing online registration")
    finally:
        # This PID namespace contains no pre-existing processes.
        for pid in running(args.cache):
            os.kill(pid, signal.SIGTERM)
        wait_for(lambda: not any(running(args.cache)), "cache failed to stop")
        for _ in range(140):
            row = lookup()
            if not row:
                break
            if row.get("state") == 3:
                common = ["--memberid", uid, "--ip", args.listen_ip, "--port", str(port), "--noconfirm"]
                if row.get("locked"):
                    member("unlock", *common)
                elif row.get("group_name") == group:
                    member("leave", "--group", group, *common)
                else:
                    member("delete", uid, "--noconfirm")
            time.sleep(1)
        else:
            raise RuntimeError(f"cleanup unconfirmed for member {uid}")


def probe(args):
    if os.getpid() != 1 or os.readlink("/proc/self") != "1":
        raise RuntimeError("private PID namespace required")
    mapping = Path("/proc/self/uid_map").read_text().split()
    if len(mapping) != 3 or mapping[0] != "0" or mapping[2] != "1":
        raise RuntimeError("private single-user mapping required")
    resource.setrlimit(resource.RLIMIT_CORE, (0, 0))
    subprocess.run(["mount", "-t", "tmpfs", "-o", "size=128M", "tmpfs", "/var"], check=True)
    mount = Path.cwd() / "mount"
    mount.mkdir()
    uid = str(uuid.uuid4())
    if args.case.startswith("cache-daemon-"):
        return cache_daemon(args, uid)
    cache = args.case.startswith("cache-")
    binary = args.cache if cache else args.client
    cmd = [args.dingo, "cache", "start"] if cache else [
        args.dingo, "fs", "mount", args.meta or "local://probe-" + uid, str(mount)]
    negative = args.case.endswith(("-unknown", "-missing", "-invalid"))
    if negative:
        if cache:
            cmd.extend(["--listen_ip=127.0.0.1", "--id="+uid, "--mds_addrs=127.0.0.1:1"])
        if args.case.endswith("-unknown"):
            cmd.append("--no_such_dingo_option=true")
            marker = "no_such_dingo_option"
        elif args.case.endswith("-missing"):
            cmd.append("--conf=" + str(Path.cwd() / "missing.conf"))
            marker = "missing.conf"
        else:
            cmd.append("--daemonize=invalid")
            marker = "daemonize"
        result = subprocess.run(cmd, capture_output=True, timeout=20)
        diagnostic = (result.stdout + result.stderr).decode(errors="replace")
        if result.returncode <= 0 or marker not in diagnostic or os.path.ismount(mount) or any(running(binary)):
            raise RuntimeError(f"unexpected rejection outcome ({result.returncode}): {diagnostic[:320]}")
        return
    with socket.socket() as sock:
        sock.bind(("", 10000))
    daemon = args.case == "client-daemon"
    if args.case != "client-default":
        cmd.append("--daemonize=" + str(daemon).lower())
    with open("console", "wb") as log:
        proc = subprocess.Popen(cmd, stdout=log, stderr=log)
        if daemon and proc.wait(timeout=20):
            raise RuntimeError("daemon launch failed")

        def ready():
            if not daemon and proc.poll() is not None:
                raise RuntimeError("client exited before mount")
            return os.path.ismount(mount) and len(list(running(binary))) == 1

        wait_for(ready, "mount or component identity unconfirmed")
        data = os.urandom(65536)
        file = mount / ("startup-" + uid)
        out = file.open("xb")
        try:
            with out:
                out.write(data)
                out.flush()
                os.fsync(out.fileno())
            if file.read_bytes() != data:
                raise RuntimeError("readback mismatch")
        finally:
            file.unlink()
        subprocess.run(["umount", str(mount)], check=True, timeout=10)
        if proc.wait(timeout=15):
            raise RuntimeError("launcher failed")
        wait_for(lambda: not any(running(binary)) and not os.path.ismount(mount), "residual client")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dingo", required=True)
    parser.add_argument("--client", required=True)
    parser.add_argument("--cache", required=True)
    parser.add_argument("--mds")
    parser.add_argument("--listen-ip")
    parser.add_argument("--meta", help="optional mds:// endpoint of a test filesystem")
    parser.add_argument("--case", required=True, choices=["client-basic", "client-default", "client-daemon", "cache-daemon-conf", "cache-daemon-args"] +
                        [c + "-" + m for c in ("client", "cache") for m in ("unknown", "missing", "invalid")])
    args = parser.parse_args()
    if os.environ.get("DINGO_CLI_PROBE") == "private" and os.getpid() == 1:
        probe(args)
        return
    for name in (args.dingo, args.client, args.cache):
        if not os.path.isabs(name) or not os.access(name, os.X_OK):
            parser.error("absolute executable required: " + name)
    with tempfile.TemporaryDirectory(prefix="dingofs-cli-") as directory:
        home = Path(directory)
        components = home / ".dingo/components"
        components.mkdir(parents=True)
        registry = json.loads((Path.home() / ".dingo/components/installed.json").read_text())
        for item in registry:
            if item.get("active") and item["name"] in ("dingo-client", "dingo-cache"):
                if item["version"] in ("", ".", "..") or "/" in item["version"]:
                    raise RuntimeError("invalid component version directory")
                local = components / item["name"] / item["version"]
                local.mkdir(parents=True)
                binary = args.client if item["name"] == "dingo-client" else args.cache
                (local / item["name"]).symlink_to(binary)
                item["path"] = str(local)
        (components / "installed.json").write_text(json.dumps(registry))
        cmd = ["unshare", "--user", "--map-root-user", "--mount", "--pid", "--fork",
               "--kill-child", "--mount-proc", sys.executable, str(Path(__file__).resolve()), *sys.argv[1:]]
        result = subprocess.run(cmd, cwd=directory, env=dict(os.environ, HOME=directory, DINGO_CLI_PROBE="private"), timeout=240 if args.case.startswith("cache-daemon-") else 90)
        print(json.dumps({"case": args.case, "status": "PASS" if result.returncode == 0 else "FAIL"}))
        if result.returncode:
            if (home / "console").exists():
                print((home / "console").read_text(errors="replace")[:900], file=sys.stderr)
            sys.exit(1)


if __name__ == "__main__":
    main()
