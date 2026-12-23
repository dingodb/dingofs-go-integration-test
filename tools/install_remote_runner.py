#!/usr/bin/env python3
"""Install one runner binary into explicit preinstalled helper paths."""
import argparse
import hashlib
import os
from pathlib import Path
import re
import shlex
import shutil
import subprocess
import tempfile

import yaml

ROOT = Path(__file__).resolve().parents[1]
SAFE_HOST = re.compile(r"^[A-Za-z0-9_][A-Za-z0-9_.:@-]*$")
SAFE_PATH = re.compile(r"^/[A-Za-z0-9_./-]+$")


def inventory(path):
    data = yaml.safe_load(path.read_text())
    hosts = data.get("environment", data).get("hosts") or {}
    targets = []
    for name, host in sorted(hosts.items()):
        address, helper = host.get("address", ""), host.get("remote_helper", "")
        if not helper:
            raise ValueError(f"host {name} uses automatic helper deployment; run dingofs-test-runner plan/run directly")
        port = host.get("ssh_port", 22)
        if not SAFE_HOST.fullmatch(address) or not SAFE_PATH.fullmatch(helper) or not isinstance(port, int) or not 1 <= port <= 65535:
            raise ValueError(f"invalid SSH target in host {name}")
        targets.append((name, address, port, helper))
    if not targets:
        raise ValueError("environment has no remote hosts")
    return targets


def run(*args):
    subprocess.run(args, check=True, cwd=ROOT)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--environment", type=Path, required=True,
                        help="environment YAML whose hosts explicitly set remote_helper")
    parser.add_argument("--apply", action="store_true", help="build and deploy; default only lists targets")
    args = parser.parse_args()
    targets = inventory(args.environment)
    for name, address, port, helper in targets:
        print(f"{name}: {address}:{helper} (SSH port {port})", flush=True)
    if not args.apply:
        print("No changes made. Use --apply to build and deploy.")
        return
    target = ROOT / "bin/dingofs-test-runner"
    target.parent.mkdir(parents=True, exist_ok=True)
    go = shutil.which("go") or "/usr/local/go/bin/go"
    for name, address, port, helper in targets:
        ssh = ["ssh", "-T", "-o", "BatchMode=yes", "-p", str(port), address]
        print(f"preflight {name}", flush=True)
        run(*ssh, f"test -d {shlex.quote(str(Path(helper).parent))}")
    with tempfile.TemporaryDirectory(prefix="dingofs-helper-") as temp:
        built = Path(temp) / "dingofs-test-runner"
        run(go, "build", "-buildvcs=false", "-o", str(built), "./cmd/dingofs-test-runner")
        digest = hashlib.sha256(built.read_bytes()).hexdigest()
        for name, address, port, helper in targets:
            staged = f"{helper}.new-{os.getpid()}"
            ssh = ["ssh", "-T", "-o", "BatchMode=yes", "-p", str(port), address]
            run("scp", "-q", "-o", "BatchMode=yes", "-P", str(port), str(built), f"{address}:{staged}")
            try:
                command = f"chmod 755 {shlex.quote(staged)} && test $(sha256sum {shlex.quote(staged)} | cut -d ' ' -f 1) = {digest} && mv -f {shlex.quote(staged)} {shlex.quote(helper)}"
                run(*ssh, command)
            finally:
                subprocess.run([*ssh, f"rm -f {shlex.quote(staged)}"], cwd=ROOT, check=False)
            print(f"deployed {name}: sha256 {digest}", flush=True)
        controller_staged = target.with_name(f"{target.name}.new-{os.getpid()}")
        try:
            shutil.copy2(built, controller_staged)
            os.replace(controller_staged, target)
        finally:
            controller_staged.unlink(missing_ok=True)
    print(f"controller binary: {target}", flush=True)
    suite = ROOT / "configs/suites/filesystem/existing-mounts.yaml"
    if args.environment.resolve() == (ROOT / "configs/environments/16-tikv.yaml").resolve():
        for selected in ("single-client", "cross-client"):
            print(f"checking {selected}", flush=True)
            run(str(target), "plan", "--config", str(suite), "--environment", str(args.environment.resolve()), "--suite", "integration",
                "--environment-profile", selected)
    else:
        print("Run plan with the new controller binary for each selected suite.")


if __name__ == "__main__":
    main()
