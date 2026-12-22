#!/usr/bin/env python3
"""Build a pinned, MDS-only controller inventory. Generation is always offline."""
import argparse
import hashlib
import inspect
import json
import os
from pathlib import Path
import re
import shlex
import subprocess
import sys

import yaml

HERE = Path(__file__).resolve()
PRESETS = HERE.parents[1] / "configs/deployments"
DINGOSTORE_40 = "40-dingofs"
DEFAULT_CLUSTER = DINGOSTORE_40
ALIASES = {"16-tikv-rdma": "16-tikv"}
# Keep variants on the same physical site under one Runner lease and local lock.
SITES = {
    "cluster16": ("10.220.32.16", ("16", "16-dingofs", "16-tikv")),
    "cluster40": ("10.220.32.40", ("40", "40-tikv", "40-dingofs", "40-dingofs-tikv")),
    "cluster79": ("10.220.70.79", ("79-rocky", "79-rocky-tikv")),
    "clusterdb": ("172.30.14.15", ("db-dingofs", "db-dingofs-tikv")),
}
CLUSTERS = {name: site for site, (_, names) in SITES.items() for name in names}
REPO = "harbor.zetyun.cn/dingofs/dingofs:"
DEFAULT_TOOL = HERE.parents[2] / "auto/dingofs-integration-test/deployment/deploy.py"


def require(condition, message):
    if not condition:
        raise ValueError(message)


def load_preset(name):
    site = CLUSTERS[name]
    env = yaml.safe_load((PRESETS / (name + ".yaml")).read_text())
    nodes = env["nodes"]
    addresses = env.get("service_hosts", {h: h for h in nodes})
    endpoints = env["mds_addr"].split(",")
    require(env["name"] == name and "environment_id" not in env and "cluster_id" not in env
            and env["supported_components"] == ["dingofs"]
            and env["control_host"] == SITES[site][0] == nodes[0]
            and env["lock_key"] == "cluster-" + nodes[0]
            and set(addresses) == set(nodes) and len(set(addresses.values())) == len(nodes)
            and len(set(endpoints)) == len(endpoints)
            and {e.split(":")[0] for e in endpoints} == set(addresses.values())
            and all(re.fullmatch(r"[^:]+:[1-9][0-9]{0,4}", e) and int(e.split(":")[1]) <= 65535
                    for e in endpoints), "invalid MDS preset: " + name)
    return env


def component_id(env, endpoint):
    host = endpoint.split(":")[0]
    if sum(e.startswith(host + ":") for e in env["mds_addr"].split(",")) > 1:
        return "mds-" + endpoint.replace(":", "-")
    return "mds-" + host


def run(*argv):
    import subprocess
    return subprocess.check_output(argv, universal_newlines=True, timeout=20).strip()


def check_node(env, host):
    require(run("id", "-un") == env["deploy_user"], "unexpected deployment user")
    require(host in run("hostname", "-I").split(), "wrong node: " + host)


def remote_topology(env, node):
    """Resolve bind paths from the selected control node, never from a client config."""
    import json
    import os

    check_node(env, env.get("service_hosts", {}).get(env["control_host"], env["control_host"]))
    os.chdir(os.path.dirname(env["dingo"]))
    selected = [s.split()[1] for s in run(env["dingo"], "cluster", "list").splitlines()
                if s.split()[:1] == ["*"]]
    require(selected == [env["managed_cluster"]], "wrong active managed cluster, expected " + env["managed_cluster"])
    resolved = resolve_inventory(env, ["dingofs"])
    if "dependency_images" in env:
        require(set(resolved["dependency_images"]) == set(env["dependency_images"]),
                "unreviewed topology dependency changes")
    if "mds_container_paths" in env:
        for host in env["nodes"]:
            paths = resolved["node_overrides"][host]["mds_container_paths"]
            require(any(path == root or path.startswith(root + "/")
                        for path in paths for root in env["mds_container_paths"]),
                    "unexpected MDS topology paths")
    data = json.loads(run(env["tool"], "fs", "list", "--mdsaddr", env["mds_addr"], "--format", "json"))
    result = data.get("result", data)
    require(data.get("error", {}).get("code") == 0 and isinstance(result, dict)
            and any(fs.get("fs_name") == env["filesystem"] for fs in result.get("fs_infos", [])),
            "MDS cannot confirm existing filesystem: " + env["filesystem"])
    return resolved["node_overrides"][node]["mds_container_paths"]


def replica(engine, containers, ports, port):
    """Match host-network listeners to containers without relying on ps ordering."""
    import re
    require(len(containers) == len(ports), "MDS container count differs from topology")
    if len(ports) == 1:
        return containers[0]
    owners = {}
    for obj in containers:
        args = ["hpid"] if engine == "podman" else ["-eo", "pid"]
        for line in run(engine, "top", obj["Id"], *args).splitlines():
            if line.strip().isdigit():
                owners[line.strip()] = obj
    matched = {}
    for p in ports:
        listeners = run("ss", "-H", "-lntp", "sport = :" + p)
        pids = set(re.findall(r"pid=(\d+)", listeners))
        require(pids and pids.issubset(owners), "cannot identify MDS listener on " + p)
        ids = {owners[pid]["Id"] for pid in pids}
        require(len(ids) == 1, "ambiguous MDS listener on " + p)
        matched[p] = owners[next(iter(pids))]
    require(len({c["Id"] for c in matched.values()}) == len(ports), "MDS ports share a container")
    return matched[port]


def remote_probe(env, endpoint, roots):
    import json
    import re
    import shutil
    import socket

    host, port = endpoint.split(":")
    check_node(env, host)
    ports = [e.split(":")[1] for e in env["mds_addr"].split(",") if e.startswith(host + ":")]
    with socket.create_connection((host, int(port)), timeout=5):
        pass
    engine = env["container_engine"]
    if engine == "auto":
        engine = "podman" if shutil.which("podman") else "docker"
    ids = run(engine, "ps", "-aq", "--filter", "name=dingofs-mds-").split()
    require(ids, "no MDS containers")
    found = [obj for obj in json.loads(run(engine, "inspect", *ids))
             if re.fullmatch(r"/?dingofs-mds-[a-zA-Z0-9]+", obj.get("Name", ""))
             and any(m["Source"] == root or m["Source"].startswith(root + "/")
                     for m in obj["Mounts"] for root in roots)]
    obj = replica(engine, found, ports, port)
    image = obj.get("ImageName") or obj["Config"]["Image"]
    require(obj["State"]["Running"] and not obj["State"].get("Restarting"), "MDS not running")
    require(re.fullmatch(r"harbor\.zetyun\.cn/dingofs/dingofs(?::[A-Za-z0-9_.-]+|@sha256:[a-f0-9]{64})", image),
            "unexpected MDS repository or image reference")
    local = json.loads(run(engine, "image", "inspect", image))[0]["Id"]
    require(local.split(":")[-1] == obj["Image"].split(":")[-1], "running image ID differs from tag")
    print(json.dumps(dict(id=component_id(env, endpoint), host=endpoint, version=image, healthy=True,
                          runtime_id=obj["Id"] + ":" + obj["State"]["StartedAt"])))


def ssh_command(env, node):
    argv = ["ssh", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "-o", "ConnectTimeout=10"]
    if env.get("ssh_identity"):
        argv += ["-i", env["ssh_identity"], "-o", "IdentitiesOnly=yes"]
    command = [env["python"], "-"]
    if env["access_user"] != env["deploy_user"]:
        command = ["sudo", "-n", "-u", env["deploy_user"], "-H", "--"] + command
    return argv + [env["access_user"] + "@" + node, shlex.join(command)]


def probe(env, endpoint, tool):
    require(endpoint in env["mds_addr"].split(","), "unknown endpoint")
    service = endpoint.split(":")[0]
    node = next(h for h in env["nodes"] if env.get("service_hosts", {}).get(h, h) == service)
    common = "\n".join(map(inspect.getsource, (require, run, check_node)))
    program = tool.with_name("inventory.py").read_text() + "\n" + common + inspect.getsource(remote_topology)
    program += "\nimport json\nprint(json.dumps(remote_topology(%r, %r)))\n" % (env, node)
    paths = subprocess.run(ssh_command(env, env["control_host"]), input=program, text=True,
                           stdout=subprocess.PIPE, check=True, timeout=100)
    roots = json.loads(paths.stdout)
    require(isinstance(roots, list) and roots and all(isinstance(r, str) and r.startswith("/") and r != "/"
            for r in roots), "missing MDS bind paths")
    program = common + "\n".join(map(inspect.getsource, (component_id, replica, remote_probe)))
    program += "\nremote_probe(%r, %r, %r)\n" % (env, endpoint, roots)
    subprocess.run(ssh_command(env, node), input=program, text=True, check=True, timeout=150)


def fingerprint(tool, name):
    h = hashlib.sha256()
    for path in [HERE, HERE.with_name("dingofs_environment_adapter.py"), PRESETS / (name + ".yaml"),
                 *sorted(tool.parent.glob("*.py"))]:
        h.update(path.name.encode() + b"\0" + hashlib.sha256(path.read_bytes()).digest())
    return h.hexdigest()


def deploy_command(tool, image, execute, name=DEFAULT_CLUSTER):
    return [sys.executable, "-B", str(tool), "--config", str(PRESETS / (name + ".yaml")), "--components", "dingofs",
            "--cluster-mode", "upgrade", "--image", image, "--execute" if execute else "--dry-run"]


def inventory(env, tool, image, directory, allow_upgrade):
    endpoints = env["mds_addr"].split(",")
    site = CLUSTERS[env["name"]]
    cluster_id = env["name"]
    binding = dict(environment_id=cluster_id, filesystem=env["filesystem"], cluster_id=cluster_id,
                   managed_cluster=env["managed_cluster"], deploy_user=env["deploy_user"],
                   topology=env["topology"], endpoints=endpoints)
    base = [sys.executable, "-B", str(HERE), "--cluster", env["name"], "--deploy-tool", str(tool), "--image", image,
            "--fingerprint", fingerprint(tool, env["name"])]
    components = []
    for endpoint in endpoints:
        spec = dict(id=component_id(env, endpoint), kind="server",
                    host=endpoint, target_version=image)
        components.append(dict(spec=spec, inspect_argv=base + ["--probe", endpoint]))
    steps = [dict(name="upgrade-mds", argv=base + ["--apply"])] if allow_upgrade else []
    return dict(version=1, cluster_id=cluster_id, binding=binding,
                adapter=str(HERE.with_name("dingofs_environment_adapter.py")),
                lock_file=str(directory / (site + "-mds.lock")),
                journal_file=str(directory / (site + "-mds.jsonl")), timeout_seconds=1700,
                components=components, upgrade_steps=steps)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cluster", choices=sorted([*CLUSTERS, *ALIASES]), default=DEFAULT_CLUSTER,
                        help="MDS deployment preset (default: %(default)s)")
    parser.add_argument("--deploy-tool", type=Path, default=DEFAULT_TOOL)
    parser.add_argument("--image", required=True)
    parser.add_argument("--allow-upgrade", action="store_true", help="include the upgrade step in the inventory")
    parser.add_argument("--fingerprint", help=argparse.SUPPRESS)
    action = parser.add_mutually_exclusive_group(required=True)
    action.add_argument("--output", type=Path)
    action.add_argument("--probe", help=argparse.SUPPRESS)
    action.add_argument("--apply", action="store_true", help=argparse.SUPPRESS)
    args = parser.parse_args()
    tool = args.deploy_tool.resolve(strict=True)
    name = ALIASES.get(args.cluster, args.cluster)
    env = load_preset(name)
    require(re.fullmatch(re.escape(REPO) + r"(?:[A-Za-z0-9_.-]+-)?[a-f0-9]{7,40}", args.image),
            "expected full DingoFS image with an exact commit tag")
    if args.output:
        # Validate the exact server plan without SSH, image discovery or mutation.
        subprocess.run(deploy_command(tool, args.image, False, name), check=True)
        path = args.output.absolute()
        data = inventory(env, tool, args.image, path.parent, args.allow_upgrade)
        with path.open("x") as out:
            json.dump(data, out, indent=2)
            out.write("\n")
        return
    require(args.fingerprint == fingerprint(tool, name), "deployment program or preset changed")
    if args.probe:
        probe(env, args.probe, tool)
    else:
        command = deploy_command(tool, args.image, True, name)
        os.execv(command[0], command)


if __name__ == "__main__":
    main()
