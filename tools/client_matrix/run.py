"""Run additional client scenarios against the 40-dingofs integration cluster."""

import argparse, errno, json, shlex, subprocess, sys, time, traceback, uuid, select
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from scenarios import cases, RaceFailure

# Keep one worker version for the entire matrix, even across long remounts.
WORKER_CODE = Path(__file__).with_name("worker.py").read_text() + "\nserve()"
PRIVATE_DISK = Path(__file__).with_name("private_disk.sh").read_text()


def emit(**data):
    print(json.dumps(dict(time=time.time(), **data), ensure_ascii=False), flush=True)


class Node:
    def __init__(self, host, pressure=False):
        if host.startswith("-") or not host.strip():
            raise ValueError("invalid SSH destination")
        self.host = host
        self.broken = False
        code = WORKER_CODE
        command = "python3 -u -c " + shlex.quote(code)
        if pressure:
            script = PRIVATE_DISK
            command = "sh -c " + shlex.quote(script) + " sh " + shlex.quote(code)
        self.ssh = subprocess.Popen(
            [
                "ssh",
                "-oBatchMode=yes",
                "-oConnectTimeout=10",
                "-oServerAliveInterval=15",
                host,
                command,
            ],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            text=True,
        )

    def __call__(self, op, *args, expect=None):
        if self.broken:
            raise RuntimeError("unusable SSH stream")
        self.ssh.stdin.write(json.dumps([op, args]) + "\n")
        self.ssh.stdin.flush()
        if not select.select([self.ssh.stdout], [], [], 480)[0]:
            self.broken = True
            raise TimeoutError((self.host, op))
        err, val = json.loads(self.ssh.stdout.readline())
        if err != expect:
            raise AssertionError((self.host, op, args, expect, err, val))
        if op in ("start", "stop"):
            emit(host=self.host, op=op, args=args, value=val)
        return val

    def close(self):
        self.ssh.stdin.close()
        assert self.ssh.wait(timeout=210) == 0, self.host


def parallel(*jobs):
    with ThreadPoolExecutor(len(jobs)) as pool:
        return list(pool.map(lambda f: f(), jobs))


def run_case(nodes, profile, name, level, fn):
    folder = "gap40_" + uuid.uuid4().hex
    emit(case=name, profile=profile, folder=folder, level=level, status="START")
    ino = None
    result = {}
    try:
        if name == "root_visibility":
            for n in nodes[1:]:
                n("enter")
                n("meta", folder, expect=errno.ENOENT)
                assert folder not in n("action", "listdir", ".")
        created = time.monotonic()
        ino = nodes[0]("enter", folder, True)
        for n in nodes[1:]:
            assert n("enter", folder) == ino
        result["details"] = fn(*nodes, profile=profile, folder=folder)
        if name == "root_visibility":
            assert time.monotonic() - created <= 10
    except RaceFailure as exc:
        result["details"] = exc.evidence
        result["error"] = str(exc)
    except Exception:
        result["error"] = traceback.format_exc()[-1400:]
    finally:
        try:
            try:
                for n in nodes:
                    n("closefd")
                    n("enter")
            finally:
                if ino is not None:
                    nodes[0]("remove", folder, ino)
            for n in nodes:
                n("meta", folder, expect=errno.ENOENT)
            result["cleanup"] = "ok"
        except Exception:
            result["cleanup"] = traceback.format_exc()[-700:]
    ok = "error" not in result and result["cleanup"] == "ok"
    completed = "OBSERVED" if name == "mapped_truncate" else "PASS"
    emit(case=name, level=level, profile=profile, status=completed if ok else "FAIL", **result)
    if result["cleanup"] != "ok":
        raise RuntimeError("cleanup failed for " + folder)
    return ok


def main():
    if not __debug__:
        raise SystemExit("assertions must be enabled")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--hosts", nargs=3, default=["10.220.32.40", "dingofs-41", "10.220.32.42"])
    parser.add_argument("--profiles", nargs="+", default=["none"])
    parser.add_argument("--cases", nargs="+", choices=list(cases))
    parser.add_argument(
        "--repeat", type=int, default=1, help="rounds per profile, each in a fresh directory"
    )
    parser.add_argument("--run-40-dingofs", action="store_true")
    args = parser.parse_args()
    if args.repeat < 1:
        parser.error("--repeat must be positive")
    if args.cases:
        for name in args.cases:
            if not set(cases[name][1]).intersection(args.profiles):
                parser.error("no applicable profile for " + name)
    failed = 0
    for profile in args.profiles:
        selected = [
            (name, level, fn)
            for name, (level, profiles, fn) in cases.items()
            if profile in profiles and (not args.cases or name in args.cases)
        ]
        if not selected:
            parser.error("no cases for " + profile)
        selected = selected * args.repeat
        if not args.run_40_dingofs:
            for name, level, _ in selected:
                print(profile, level, name)
            continue
        nodes = []
        try:
            for idx, host in enumerate(args.hosts):
                nodes.append(Node(host, profile == "pressure" and idx == 2))
            identities = parallel(*(lambda n=n: n("start", profile) for n in nodes))
            assert len({x[0] for x in identities}) == 3
            for name, level, fn in selected:
                failed += not run_case(nodes, profile, name, level, fn)
        except Exception:
            failed += 1
            emit(status="ERROR", profile=profile, error=traceback.format_exc()[-1200:])
        finally:
            try:
                if nodes:
                    parallel(*(n.close for n in nodes))
                emit(status="CLOSED", profile=profile)
            except Exception:
                failed += 1
                emit(status="CLEANUP_ERROR", profile=profile, error=traceback.format_exc()[-800:])
    return int(bool(failed))


if __name__ == "__main__":
    sys.exit(main())
