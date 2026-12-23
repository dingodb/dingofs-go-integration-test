"""Run the pinned fault executor. Only return structured, non-secret evidence."""
import contextlib
import hashlib
import json
import os
import re
import shlex
import shutil
from pathlib import Path
import sys
import tempfile
import time

import yaml


def alias_ports(output, pid, local_ip):
    ports = set()
    for line in output.splitlines():
        fields = line.split()
        if len(fields) < 5 or fields[3] != "10.225.10.249:6900":
            continue
        if set(re.findall(r"pid=(\d+)", line)) != {pid} or '"dingo-client"' not in line:
            continue
        match = re.fullmatch(r"10\.225\.10\.(?:124|170):(\d+)", fields[2])
        if match and fields[2].startswith(local_ip + ":") and 0 < int(match[1]) < 65536:
            ports.add(int(match[1]))
    return ports


def storage_options(args, flags):
    """Translate old retry flags only when the installed CLI advertises the new ones."""
    options = dict(args)
    changed = []
    for previous, current in (("upload", "put"), ("download", "get")):
        old = "--storage_" + previous + "_max_tries"
        new = "--storage_" + current + "_max_tries"
        backoff = "--storage_" + previous + "_retry_backoff_base_ms"
        if old not in options or old in flags or new not in flags:
            continue
        if new in options or (backoff in options and str(options[backoff]) != "100"):
            raise ValueError("conflicting storage options")
        options[new] = options.pop(old)
        if backoff in options and backoff not in flags:
            del options[backoff]
            changed.append(current + "_builtin_backoff")
        changed.append(current + "_max_tries")
    return options, changed


def verify(case, base, executor, tool):
    ref = case["Reference"]
    source = (base / ref["Source"]).resolve(strict=True)
    if base not in source.parents or hashlib.sha256(source.read_bytes()).hexdigest() != ref["SHA256"]:
        raise ValueError("source")
    raw = yaml.safe_load(source.read_text())
    steps = executor._expand_steps(raw["steps"])
    disabled = raw.get("real_execution_enabled") is False or raw.get("manual_execution_only")
    bindings = {}
    for step in steps:
        param = step.get("parameter") or {}
        if "plan_file" not in param:
            continue
        plan = (tool / param["plan_file"]).resolve(strict=True)
        if tool / "config/plans" not in plan.parents:
            raise ValueError("plan")
        names = [s["scene"]["name"] for s in yaml.safe_load(plan.read_text())["plan"]]
        if names.count(param["scene_name"]) != 1:
            raise ValueError("scene")
        bindings[param["plan_file"] + "#" + param["scene_name"]] = None
    expected = (raw["case_id"], raw["run_level"], raw.get("required_environment_contract", "env_79_dingofs"),
                raw.get("filesystem_profile", "default"), raw.get("chaos_profile", "default"),
                "validation" if disabled else "reference", " | ".join(bindings),
                [s["step_name"] for s in steps])
    actual = (case["ID"], case["RunLevel"], case["EnvironmentContract"], ref["FilesystemProfile"],
              ref["ChaosProfile"], ref["Mode"], ref["Bindings"], [s["operation"] for s in case["Steps"]])
    if actual != expected:
        raise ValueError("contract")
    return str(source)


def main(req, out):
    root = Path(req["Root"])
    tool = Path(req["Tool"])
    for name in ("src", "conf", "scripts", "testcases", "template"):
        Path(name).symlink_to(root / name)
    sys.path.insert(0, os.getcwd())
    from src.config.env_parser import parse_environment
    from src.fault_test.executor import FaultTestExecutor

    # Only the one-shot "run" command writes runs/, logs/ and var/history
    # relative to the tool modules. Keep the pinned checkout read-only.
    runtime_tool = tool
    if req["Run"] and any(s["operation"] == "chaos_run_during_dfs" for s in req["Cases"][0]["Steps"]):
        runtime_tool = Path.cwd() / "chaos-tool"
        for name in ("chaos_clients", "chaos_scripts", "common", "config"):
            shutil.copytree(tool / name, runtime_tool / name,
                            ignore=shutil.ignore_patterns("__pycache__", "*.pyc"))

    def progress(action, step, passed=None, **metrics):
        if req.get("Progress"):
            with open(req["Progress"], "a", encoding="utf-8") as log:
                print(json.dumps(dict(at=time.time(), action=action, step=step, passed=passed, **metrics)), file=log)

    class Executor(FaultTestExecutor):
        # A separate FUSE mount still exposes the same volume. Namespace the
        # reference client's data directory, including its recursive cleanup.
        def _get_client_data_subdir(self, client_name):
            return namespace + "/" + super()._get_client_data_subdir(client_name)

        def _resolve_isolated_mount_path(self, client, raw_path):
            # The alias workflows specify absolute names under the original
            # home directory. Keep the basename under this run's parent.
            if (req["Cases"][0]["EnvironmentContract"] == "env79_mds_alias_v1"
                    and re.fullmatch(r"/home/rocky/mount_dingofs_alias_249_[a-z]+", str(raw_path))):
                raw_path = work_root + "/" + Path(raw_path).name
            return super()._resolve_isolated_mount_path(client, raw_path)

        @contextlib.contextmanager
        def distribution_disk(self):
            # On env79 cache2 has less than the cache's reserved free space.
            # Isolate the two distribution workloads without lowering the limit.
            if req["Cases"][0]["ID"] not in ("TC-FAULT-CACHE-CLUSTER-002", "TC-FAULT-CACHE-CLUSTER-005"):
                yield
                return
            cache = self._get_cache_by_name("cache2")
            host = "10.220.70.98"
            conf = self._get_effective_remote_cache_conf(cache)
            member = "f8543ab1-e622-4acd-aba9-51a5a84b3783"
            original = "/mnt/disk2/dingofs-cache-data-sx"
            if (cache.host != host or conf.get("--id") != member or conf.get("--group_name") != "test_v52"
                    or conf.get("--cache_dir") != original or str(conf.get("--listen_port")) != "29000"
                    or not re.fullmatch("[A-Z2-7]{26}", req["Run"])):
                raise ValueError("unexpected cache2 definition")
            tmp = "/mnt/disk3/pkg/go-auto-cache-" + req["Run"]
            check = """import os, sys, shutil
src, tmp = sys.argv[1:]
usage = shutil.disk_usage(src)
if usage.free >= usage.total * 0.10:
    print('normal')
else:
    parent = os.path.dirname(tmp)
    target = shutil.disk_usage(parent)
    if (os.path.realpath(parent) != parent or os.stat(src).st_dev == os.stat(parent).st_dev
            or target.free < target.total * 0.15 + (8 << 30)):
        raise ValueError('no isolated cache space')
    os.mkdir(tmp, 0o700)
    print('isolated')
"""
            rc, out, _ = self.execute_command(host, f"python3 -c {shlex.quote(check)} {original} {tmp}")
            if rc or out.strip() not in ("normal", "isolated"):
                raise RuntimeError("cache disk probe failed")
            if out.strip() == "normal":
                yield
                return

            def switch(src, dest):
                # Match both the member UUID and its directory. A second
                # dingo-cache process on the same host belongs to another group.
                stop = """import os, sys, signal, time
from pathlib import Path
src, dest, member = sys.argv[1:]
pids = []
for path in Path('/proc').glob('[0-9]*/cmdline'):
    try:
        argv = path.read_bytes().decode(errors='replace').split(chr(0))
    except OSError:
        continue
    if os.path.basename(argv[0]) != 'dingo-cache' or member not in argv:
        continue
    flags = dict(zip(argv[1::2], argv[2::2]))
    if (flags.get('--id') != member or flags.get('--group_name') != 'test_v52'
            or flags.get('--listen_port') != '29000' or flags.get('--listen_ip') != '10.220.70.98'):
        raise ValueError('wrong member')
    if flags.get('--cache_dir') == dest:
        print('running')
        sys.exit(0)
    if flags.get('--cache_dir') != src:
        raise ValueError('wrong disk')
    pids.append(path)
if len(pids) != 1:
    raise ValueError('missing or multiple members')
os.kill(int(pids[0].parent.name), signal.SIGTERM)
for _ in range(60):
    if not pids[0].exists() or not pids[0].read_bytes():
        print('stopped')
        sys.exit(0)
    time.sleep(0.5)
raise TimeoutError('member not stopped')
"""
                rc, out, _ = self.execute_command(host, f"python3 -c {shlex.quote(stop)} {src} {dest} {member}")
                if rc or out.strip() not in ("stopped", "running"):
                    raise RuntimeError("cache disk switch not confirmed")
                if out.strip() == "stopped":
                    started = self._step_start_cache({"cache": "cache2", "override_args": {"--cache_dir": dest}})
                    if not started.get("success"):
                        raise RuntimeError("cache member start failed")
                rc, flags, _ = self.execute_command(host, "curl --noproxy '*' -fsS --max-time 5 http://10.220.70.98:29000/flags")
                if rc or not re.search(r"(?m)^cache_dir \| " + re.escape(dest) + r"(?: |$)", flags):
                    raise RuntimeError("cache directory unconfirmed")

            try:
                switch(original, tmp)
                progress("result", "cache2_test_disk", True)
                yield
            finally:
                switch(tmp, original)
                # tmp was made exclusively for this run. Only remove it after
                # the original member and its configured path are back.
                cleanup = "import shutil,sys;shutil.rmtree(sys.argv[1])"
                rc, _, _ = self.execute_command(host, f"python3 -c {shlex.quote(cleanup)} {tmp}")
                progress("result", "cache2_restore_disk", rc == 0)
                if rc:
                    raise RuntimeError("cache disk cleanup failed")

        def _alias_sockets(self, client):
            if (client.host not in req["Hosts"][1:] or not client.mount_path.startswith(
                    work_root + "/mount_dingofs_alias_249_")):
                return None
            probe = self._client_process_cmd(client.mount_path, pid_only=True)
            code, raw, _ = self.execute_command(client.host, probe, timeout=15)
            pid = raw.strip()
            if code or not pid.isdigit():
                return None
            code, raw, _ = self.execute_command(
                client.host, "ss -Hntp state established dst 10.225.10.249 dport = 6900", timeout=15)
            if code:
                return None
            local_ip = "10.225.10.124" if client.host == req["Hosts"][1] else "10.225.10.170"
            return pid, alias_ports(raw, pid, local_ip)

        def _step_verify_client_endpoint_connection(self, params, verify=None):
            if params.get("endpoint") != "10.225.10.249:6900":
                return super()._step_verify_client_endpoint_connection(params, verify)
            client = self.get_client_by_name(params["client"])
            result = self._alias_sockets(client)
            expected = self._as_bool(params.get("connected"), default=True)
            return dict(success=result is not None and bool(result[1]) == expected,
                        message="isolated client endpoint check")

        def _step_disconnect_client_endpoint_connection(self, params, verify=None):
            # Other mounts on this node can legitimately use the same alias.
            # Constrain each operation to an established, rechecked TCP tuple.
            if (req["Cases"][0]["ID"] not in ("FAULT-EXTERNAL-CHAOS-ALIAS-04",
                                               "FAULT-EXTERNAL-CHAOS-ALIAS-05",
                                               "FAULT-EXTERNAL-CHAOS-ALIAS-06",
                                               "FAULT-EXTERNAL-CHAOS-ALIAS-07")
                    or params.get("endpoint") != "10.225.10.249:6900" or params.get("client") != "fs2"):
                return dict(success=False, message="unexpected endpoint")
            client = self.get_client_by_name("fs2")
            owned = self._alias_sockets(client)
            if not owned or not owned[1] or client.host != "10.220.70.98":
                return dict(success=False, message="isolated connection not found")
            for port in owned[1]:
                current = self._alias_sockets(client)
                if not current or current[0] != owned[0] or port not in current[1]:
                    return dict(success=False, message="isolated connection changed")
                address = f"src 10.225.10.124 sport = {port} dst 10.225.10.249 dport = 6900"
                code, _, _ = self.execute_command(
                    client.host, "sudo -n ss -K state established " + address, timeout=15)
                if code:
                    return dict(success=False, message="isolated disconnect failed")
            remaining = self._alias_sockets(client)
            return dict(success=bool(remaining and remaining[0] == owned[0] and not remaining[1]),
                        message="isolated disconnect check")

        def _cleanup_dummy_server_port(self, host, port):
            # A listener on a shared host may belong to an unrelated mount.
            if port:
                if not str(port).isdigit():
                    raise ValueError("invalid dummy port")
                code, listeners, _ = self.execute_command(host, f"ss -H -ltn 'sport = :{port}'")
                if code or listeners.strip():
                    raise RuntimeError("dummy port not free")

        def execute_command(self, host, cmd, timeout=300):
            if " cache start " in cmd and cmd.endswith(" --daemonize true"):
                cmd = cmd.removesuffix(" --daemonize true") + " --daemonize=true"
            return super().execute_command(host, cmd, timeout)

        def _step_mount_client(self, params, verify=None):
            client = self.get_client_by_name(params.get("client", "fs1"))
            args = dict(params.get("override_args") or {})
            if (os.environ.get("DINGOFS_FAULT_RPC_60S") == "1"
                    and req["Cases"][0]["ID"] == "TC-FAULT-EXTERNAL-CHAOS-011"):
                args["--vfs_meta_rpc_timeout_ms"] = 60000
                progress("compat", "mount_client", metadata_rpc_ms=60000)
            if os.environ.get("DINGOFS_FAULT_STAGE_RETRY_1S") == "1" and req["Cases"][0]["ID"] in (
                    "TC-FAULT-CLIENT-CACHE-002", "TC-FAULT-CLIENT-CACHE-003"):
                args["--upload_stage_retry_delay_s"] = 1
                progress("compat", "mount_client", stage_retry_seconds=1)
            if (req["Cases"][0]["ID"] == "FAULT-EXTERNAL-CHAOS-ALIAS-06"
                    and str(args.get("--vfs_dummy_server_port")) == "12598"):
                # The original alias mount still uses 12598 on env79.
                # The usual free-port guard must pass on the new port too.
                args["--vfs_dummy_server_port"] = 22598
                progress("compat", "mount_client", dummy_port=22598)
            if any(key in args for key in ("--storage_upload_max_tries", "--storage_download_max_tries")):
                _, help_text, err = self.execute_command(
                    client.host, shlex.quote(client.client_bin_path) + " --help", timeout=15)
                flags = set(re.findall(r"--[a-z_]+(?==)", help_text + "\n" + err))
                args, changes = storage_options(args, flags)
                if changes:
                    progress("compat", "mount_client", options=changes)
            # Disk cases must keep the loop device and capacity selected by
            # the reference executor. A normal directory would miss the fault.
            if not (params.get("disk_resource") or params.get("use_disk_resource")):
                # The reference cleanup guard requires a Dingo test path.
                args.setdefault("--cache_dir", work_root + "/dingofs-cache")
            args["--log_dir"] = client.client_log_path
            code, _, _ = self.execute_command(client.host, "mkdir -p " + shlex.quote(client.client_log_path))
            if code:
                return dict(success=False, message="client log directory unavailable")
            return super()._step_mount_client(dict(params, override_args=args), verify)

        cleanup_ok = True
        checked_member = None
        checked_disk = None

        def disk_target(self, params):
            disk = self._disk_test_resources.get("fs1") or {}
            root = Path(self._disk_runtime_tmp_dir)
            if (root.parent != Path("/tmp/dingofs-client-disk-tests")
                    or not re.fullmatch(r"[0-9]{14}-[a-f0-9]{8}-[A-Za-z0-9._-]+", root.name)
                    or not disk.get("generated_paths") or disk.get("host") != req["Hosts"][0]):
                raise ValueError("unexpected test disk")
            expected = {"DISK_PATH": str(root / "fs1/disk/mount"), "ALLOWED_ROOT": str(root)}
            if req["Cases"][0]["ID"].endswith("-EIO"):
                if not re.fullmatch("dingofs-test-[a-f0-9]{16}", disk.get("dm_name") or ""):
                    raise ValueError("unexpected test mapper")
                expected["DM_NAME"] = disk["dm_name"]
            if self._substitute_fault_runtime_values(params["vars"]) != expected:
                raise ValueError("unexpected disk variables")
            return expected

        def _apply_disk_cleanup_result(self, result, cleanup):
            self.cleanup_ok = cleanup.get("success", True)
            super()._apply_disk_cleanup_result(result, cleanup)

        def execute_step(self, step_name, params, verify):
            self.starts.append(time.time_ns())
            progress("start", step_name)
            params = dict(params or {})
            disk = None
            if (req["Cases"][0]["ID"].startswith("TC-FAULT-DUR-DISK-")
                    and step_name in ("chaos_precheck", "chaos_inject")):
                disk = self.disk_target(params)
                if step_name == "chaos_inject" and disk != self.checked_disk:
                    raise ValueError("missing test disk precheck")
            if step_name == "setup_name_resolution_sandbox" and req["Cases"][0]["Reference"]["FilesystemProfile"] == "s3_dns_fault":
                params["hostname"] = "minio126.dingofs.test"
            if req["Cases"][0]["ID"] == "TC-FAULT-EXTERNAL-CHAOS-034":
                values = self._runtime_replacements()
                member = values["${isolated_cache_member_id}"]
                group = values["${isolated_cache_group}"]
                if step_name == "start_isolated_cache":
                    if params.get("member_id") != member or params.get("group_name") != group:
                        raise ValueError("unexpected isolated member")
                    params["cleanup_cache_dirs"] = True
                if step_name in ("chaos_precheck", "chaos_inject"):
                    if params.get("vars", {}).get("CACHE_MEMBER_ID") != member:
                        raise ValueError("pause target is not the isolated member")
                    if step_name == "chaos_inject" and self.checked_member != member:
                        raise ValueError("missing isolated member precheck")
            nested = ("workload", "readdir", "negative_dentry", "rename", "unlink")
            for scope in (params, *(params.get(key) for key in nested)):
                if not isinstance(scope, dict):
                    continue
                for field in ("scenario_root", "relative_root", "relative_path"):
                    value = scope.get(field)
                    if value and not value.startswith("/"):
                        scope[field] = namespace + "/" + value
            result = super().execute_step(step_name, params, verify)
            if step_name == "chaos_precheck" and result.get("success"):
                self.checked_member = params.get("vars", {}).get("CACHE_MEMBER_ID")
                self.checked_disk = disk
            # Only fixed-format observations are safe to publish. The raw
            # executor message can include a command or credentials.
            output = str(result.get("output") or "")
            metrics = {}
            if step_name == "verify_cache_usage_delta":
                metrics["cache_bytes"] = {
                    key: int(value) for key, value in re.findall(
                        r"\b(cache[123][a-z0-9_]+): actual=(-?\d+),", output)
                }
            if step_name == "chaos_run_during_dfs":
                files = list((runtime_tool / "runs").glob("*/summary.json"))
                summary = json.loads(files[0].read_text()) if len(files) == 1 else {}
                completed = (summary.get("status") == "finished"
                             and summary.get("selected_scenes") == [params["scene_name"]]
                             and summary.get("total_steps") == 3
                             and summary.get("failed_steps") == summary.get("recovery_failed_steps") == 0)
                metrics["rolling_completed"] = completed
                metrics["workload_passed"] = "workload=passed" in output
                if not completed:
                    result["success"] = False
            if not result.get("success"):
                diagnostic = str(result.get("message") or "") + " " + output
                signals = ("timeout", "timed out", "permission denied", "connection refused",
                           "no such file", "not found", "no space left", "input/output error",
                           "read-only file system", "not mounted", "invalid argument",
                           "no route to host", "unknown flag", "already exists", "not ready",
                           "mismatch", "unexpected", "assertion", "not online", "no such process")
                metrics["signals"] = [s for s in signals if s in diagnostic.lower()]
                metrics["errno"] = sorted(set(re.findall(r"\bE[A-Z]{2,14}\b", diagnostic))
                                            & {"EIO", "ENOENT", "ENOSPC", "EACCES", "EINVAL",
                                               "EROFS", "ETIMEDOUT", "ESTALE", "EEXIST"})
            if step_name == "dfs_cross_client_cache_invalidation":
                times = re.findall(r"cache invalidation (overwrite|truncate|recreate|rename) visible: converged_ms=(\d+)", output)
                metrics["converged_ms"] = {name: int(ms) for name, ms in times}
            if step_name == "chaos_metadata_operation_recovers":
                metrics["probe"] = re.findall(r"METADATA_PROBE_[A-Z_]+", output)
            if step_name == "chaos_status":
                for key, value in re.findall(r"\b(hit_count|min_hits|retries)=(\d+)", str(result.get("message") or "")):
                    metrics[key] = int(value)
            if step_name in ("s3_io_verify_error_or_valid_data", "s3_io_expect_error"):
                msg = str(result.get("message") or "")
                for key, value in re.findall(r"\b(errno|stat_size|transferred|elapsed|max_elapsed|hits)=([0-9.]+)", msg):
                    metrics[key] = value
                digests = dict(re.findall(r"\b(actual|expected)_sha256=([0-9a-f]{64})\b", msg))
                if len(digests) == 2:
                    metrics["checksum_match"] = digests["actual"] == digests["expected"]
            progress("result", step_name, bool(result.get("success")), **metrics)
            return result

        def _get_chaos_client(self):
            client = super()._get_chaos_client()
            client.owner = req["Owner"]
            client.owner_run_id = req["Run"]
            return client

    namespace = "go-auto-fault-" + req["Run"]
    work_root = req["WorkRoot"] + "/" + req["Run"]
    env = parse_environment("env_79_dingofs")
    env.chaos_tool_path = str(runtime_tool)
    env.external_chaos_enabled = True
    if [c.host for c in env.clients] != req["Hosts"] or env.ssh_user != req["User"]:
        raise ValueError("target")
    if env.mds_addr.split(",") != req["MDS"]:
        raise ValueError("MDS")
    # The Go precheck pins all dedicated volume IDs and endpoints. Refuse
    # provisioning if a volume disappears between precheck and mount.
    env.storage = None
    env.filesystem_profiles = {"default": {"fs_name": req["Filesystem"]}}
    for name, profile in (req.get("Profiles") or {}).items():
        env.filesystem_profiles[name] = {"fs_name": profile["Name"]}
    for i, client in enumerate(env.clients, 1):
        client.fs_name = req["Filesystem"]
        # Cross-client reads resolve the source mount path on the reader host.
        client.mount_path = work_root + "/mount"
        client.client_log_path = work_root + "/logs"
        # Evidence readers prefer client_conf over client_log_path.
        client.client_conf = {**(client.client_conf or {}), "--log_dir": client.client_log_path}
    if req["Run"]:
        env.allow_high_risk_chaos = True
        env.ssh_identity_file = req["Identity"] or env.ssh_identity_file
        env.chaos_environment_file = req["Inventory"]
        env.chaos_catalog_path = req["Catalog"]
        env.chaos_state_dir = req["State"]
        # Go already holds the cross-project lock for the whole serial batch.
        env.chaos_cluster_lock = str(Path(req["State"]).parent / "reference.lock")
        for profile in env.chaos_profiles.values():
            profile["state_dir"] = req["State"]
    executor = Executor(env)
    paths = []
    for case in req["Cases"]:
        out["Error"] = "source or contract mismatch for " + case["ID"]
        path = verify(case, root / "testcases/fault_test_cases", executor, tool)
        paths.append(path)
        ref = case["Reference"]
        reason = ""
        if (case["ID"] == "TC-FAULT-DUR-NODE-01" or ref["ChaosProfile"] == "node_fault"
                or ref["Source"].startswith("external_chaos/host/") or "reboot" in ref["Bindings"]):
            reason = "env79: machine reboot excluded"
        elif ref["Mode"] == "validation":
            reason = "real_execution_enabled=false"
        elif ref["FilesystemProfile"] not in env.filesystem_profiles:
            reason = "requires isolated S3 profile " + ref["FilesystemProfile"]
        elif ref["ChaosProfile"] not in env.chaos_profiles:
            reason = "missing chaos profile " + ref["ChaosProfile"]
        else:
            try:
                if executor.filter_runnable_cases([path], case_filter=path) != [path]:
                    reason = "excluded by reference executor"
            except ValueError:
                reason = "environment mismatch: " + case["EnvironmentContract"]
        if reason:
            out["Blocked"][case["ID"]] = reason
    out["Error"] = "reference workflow validation failed"
    summary = executor.validate_cases(paths)
    if not summary.success or summary.errors:
        return
    if not req["Run"]:
        out.update(Error="", Validated=len(paths))
        return
    if len(paths) != 1 or out["Blocked"]:
        return
    out["Error"] = "reference suite preparation failed"
    out["Started"] = True
    progress("start", "before_suite")
    if not executor.before_suite(paths).get("success"):
        progress("result", "before_suite", False)
        return
    progress("result", "before_suite", True)
    cleanup_ok = False
    try:
        out["Error"] = "reference workload failed"
        executor.starts = []
        with executor.distribution_disk():
            result = executor.run_test_case(paths[0])
        cleanup_ok = executor.cleanup_ok
        for s in result.step_results:
            if s.step_name.startswith("finalizer_"):
                progress("result", s.step_name, bool(s.success))
                cleanup_ok = cleanup_ok and s.success
                continue
            started = executor.starts[s.step_index - 1] if 0 < s.step_index <= len(executor.starts) else 0
            out["Results"].append(dict(Index=s.step_index, Name=s.step_name, Passed=s.success,
                                       Started=started, Duration=s.duration))
        if result.success and result.status == "PASS":
            out["Error"] = ""
    finally:
        progress("start", "after_suite")
        restored = bool(executor.after_suite().get("success"))
        progress("result", "after_suite", restored)
        if not restored:
            out["Error"] = "reference teardown failed"
        else:
            out["Released"] = cleanup_ok


response = dict(Error="reference initialization failed", Blocked={}, Results=[])
try:
    with tempfile.TemporaryDirectory() as work, contextlib.redirect_stdout(sys.stderr):
        os.chdir(work)
        os.environ["TMPDIR"] = tempfile.tempdir = work
        main(json.load(sys.stdin), response)
except Exception as exc:
    response["Error"] = (response["Error"] or "reference teardown failed") + " (" + type(exc).__name__ + ")"
print(json.dumps(response))
