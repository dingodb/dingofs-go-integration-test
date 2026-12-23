#!/usr/bin/env python3
"""Preview, archive, verify or restore DingoFS test results. No archive expires."""

import argparse
import collections
import datetime as dt
import fcntl
import gzip
import hashlib
from html import escape
import json
import os
from pathlib import Path, PurePosixPath
import re
import stat
import subprocess
import sys
import tarfile
import tempfile
from urllib.parse import quote, unquote

REPO = Path(__file__).resolve().parents[1]
DAYS = {"dev": 7, "smoke": 30, "integration": 90, "fault": 180}
PINNED = {"devtest", "executions", "regressions", "full-matrix", "latest", "environment-locks", "git-bundles", "by-name", "daily", "40-step-acceptance",
          "acceptance", "execution-verification"}
RUN_ID = re.compile(r"[0-9a-f]{32}")
TARBALL = "historical-results.tar.gz"
CHECKED = (TARBALL, "manifest.json", "ledger-before.json", "ledger-after.json",
           "ledger-check.json", "index.html")
ZONE = dt.timezone(dt.timedelta(hours=8))
BLOCK = 1024 * 1024


def require(value, message):
    if not value:
        raise ValueError(message)


def load(path):
    require(not path.is_symlink() and path.is_file(), f"Expected regular file: {path}")
    return json.loads(path.read_bytes())


def save(path, obj):
    with path.open("x", encoding="utf-8") as f:
        json.dump(obj, f, ensure_ascii=False, indent=2)
        f.write("\n")
        f.flush()
        os.fsync(f.fileno())


def digest(stream, out=None):
    result = hashlib.sha256()
    while data := stream.read(BLOCK):
        result.update(data)
        if out is not None:
            out.write(data)
    return result.hexdigest()


def sha(path):
    require(not path.is_symlink() and path.is_file(), f"Expected regular file: {path}")
    with path.open("rb") as f:
        return digest(f)


def valid_path(name):
    path = PurePosixPath(name)
    require(path.parts and not path.is_absolute() and ".." not in path.parts
            and str(path) == name and "\x00" not in name, f"Unsafe archive member: {name}")
    return path


def locked(fd):
    try:
        fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except BlockingIOError as exc:
        raise ValueError("Another run or archive operation holds a lock") from exc


def check_locks(root):
    if root.resolve() == (REPO / "output").resolve():
        for env in sorted((REPO / "configs/environments").glob("*.yaml")):
            if env.name == "storage.yaml":
                continue
            result = subprocess.run([str(REPO / "bin/dingofs-test-runner"), "environment",
                                     "status", "--environment", str(env)], cwd=REPO,
                                    capture_output=True, timeout=180)
            require(result.returncode == 0, f"Cannot verify environment: {env.name}")
            state = json.loads(result.stdout)
            require(state.get("status") == "ready" and not state.get("held"),
                    f"Environment busy or requires review: {env.name}")
    check_lock_dir(root / "environment-locks")
    if os.environ.get("DINGOFS_ENV_LOCK_DIR"):
        check_lock_dir(Path(os.environ["DINGOFS_ENV_LOCK_DIR"]))


def check_lock_dir(directory):
    require(not directory.is_symlink(), f"Environment lock directory is a symlink: {directory}")
    for path in directory.glob("*.lock"):
        require(not path.is_symlink() and path.is_file(), f"Invalid lock: {path}")
        with path.open("rb") as f:
            locked(f)
    for path in directory.glob("*.json"):
        record = load(path)
        require(record.get("status") in ("ready", "migrated") and not record.get("held"),
                f"Environment requires review: {path}")


def children(path):
    return sorted(path.iterdir(), key=lambda p: p.name)


def report_dirs(root):
    # The renderer can read old or external exports, but retention only owns
    # direct children of the shared RunID directory.
    runs = root / "runs"
    require(not runs.is_symlink(), "Run directory is a symlink")
    if runs.exists():
        for path in children(runs):
            if not path.is_symlink() and path.is_dir() and RUN_ID.fullmatch(path.name):
                yield path


def eligible(path, now, days, owner=None):
    """Select a whole completed run. A timestamp on the directory is not evidence."""
    if not RUN_ID.fullmatch(path.name):
        return "legacy-or-unknown"
    if not (path / "manifest.json").exists():
        return "legacy-or-unknown"
    m = load(path / "manifest.json")
    if m.get("keep_report", False) is not False:
        return "keep-report"
    kind = m.get("run_type")
    if kind not in days or m.get("version") != 1 or m.get("migrated_from"):
        return "permanent-or-unknown"
    r, s = [load(path / name) for name in ("report.json", "summary.json")]
    # A mismatched or malformed retention flag must never cause evidence loss.
    if any(x.get("keep_report", False) is not False for x in (r, s)):
        return "keep-report"
    if owner:
        if (any(x.get("batch_count", 1) != len(owner["run_ids"]) for x in (m, r, s))
                or any(x.get("batch", 1) != owner["run_ids"].index(path.name) + 1 for x in (m, r, s))):
            return "incomplete-batch-set"
    elif any(x.get("batch_count") or x.get("batch") for x in (m, r, s)):
        return "multi-batch"
    if (not all(value == path.name for value in (m.get("run_id"), r.get("RunID"), s.get("run_id")))
            or any(x.get("execution_id") != (owner["execution_id"] if owner else path.name) for x in (m, r, s))):
        return "identity-mismatch"
    count = len(r.get("Cases") or [])
    lock = r.get("environment_lock") or {}
    if (m.get("status") != "PASS" or s.get("verdict") != "PASS" or s.get("exit_code") != 0
            or not count or any(c.get("Status") != "PASS" for c in r["Cases"])
            or m.get("passed") != count or m.get("tasks") != count
            or s.get("statuses") != {"PASS": count} or s.get("tasks") != count
            or (r.get("selection_scope") in ("run-file", "suite") and not r.get("suite_complete"))
            or r.get("CleanupErrors") or r.get("Errors") or r.get("Cancelled")
            or s.get("infrastructure_errors") or s.get("strict_coverage_gaps")
            or any(x.get("parent_run") or x.get("root_run") for x in (m, r, s))
            or lock.get("status") != "ready" or lock.get("held")):
        return "failed-incomplete-or-retest"
    for field in ("started_at", "finished_at", "run_name", "run_type"):
        if not m.get(field) or any(x.get(field) != m[field] for x in (r, s)):
            return "unfinished-or-inconsistent"
    start, end = (dt.datetime.fromisoformat(m[k].replace("Z", "+00:00"))
                  for k in ("started_at", "finished_at"))
    if not start.tzinfo or not end.tzinfo or start > end or end > now:
        return "unfinished-or-inconsistent"
    if owner:
        end = max(end, dt.datetime.fromisoformat(owner["finished_at"].replace("Z", "+00:00")))
    if now - end < dt.timedelta(days=days[kind]):
        return "within-retention"
    return ""


def legacy_paths(root, path):
    """A one-time migration takes an explicit list, never a glob of old directories."""
    names = load(path)
    require(isinstance(names, list) and names and all(isinstance(k, str) for k in names)
            and len(set(names)) == len(names), "Invalid or duplicate legacy directory names")
    result = []
    for name in sorted(names):
        require(re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", name)
                and name != "runs" and name not in PINNED and name not in DAYS,
                f"Protected legacy path: {name}")
        directory = root / name
        require(directory.is_dir() and not directory.is_symlink(), f"Invalid legacy path: {name}")
        result.append(directory)
    return result


def execution_groups(root):
    """Do not let the single-run policy split a controller or shared evidence."""
    base = root / "executions"
    require(not base.is_symlink(), "Linked execution index")
    groups, owners = [], collections.Counter()
    for summary in sorted(base.glob("*/*/summary.json")):
        require(summary.resolve(strict=True) == summary, "Linked execution summary")
        row = load(summary)
        ids = row.get("run_ids") or []
        require(isinstance(ids, list) and all(isinstance(x, str) and RUN_ID.fullmatch(x) for x in ids),
                f"Invalid RunID list: {summary}")
        owners.update(ids)
        groups.append((summary.parent, row))
    return groups, owners


def execution_paths(root, folder, row, runs, owners, now, days):
    eid, ids = row["execution_id"], row.get("run_ids") or []
    if (not RUN_ID.fullmatch(eid) or not folder.name.endswith(eid) or row.get("imported")
            or row.get("kind") not in ("suite", "dev", "devtest") or row.get("exit_code") != 0
            or row.get("verdict") != "PASS" or row.get("execution_state") != "COMPLETED"
            or row.get("resource_state") != "RELEASED" or not row.get("finished_at")
            or not ids or len(ids) != row.get("planned_batches")
            or any(owners[id_] != 1 or id_ not in runs for id_ in ids)
            or (root / ".index/active" / (eid + ".json")).exists()):
        return [], "protected-execution"
    detail = load(folder / "execution.json")
    if (any(detail.get(k) != row.get(k) for k in ("execution_id", "run_ids", "kind", "planned_batches",
                                                 "execution_state", "exit_code", "report")) or detail.get("retry_of")
            or detail.get("verdict") != "PASS" or detail.get("finished_at") != row["finished_at"]
            or detail.get("resource_state") != "RELEASED" or detail.get("imported")
            or row.get("report") != str(folder.relative_to(root.parent) / "report.html")):
        return [], "inconsistent-execution"
    paths = [folder]
    if row["kind"] == "devtest":
        checkpoint = root / "devtest" / eid
        if (checkpoint.resolve() != checkpoint or detail.get("source") != str(checkpoint.relative_to(root.parent) / "report.html")
                or (root / "devtest/.rerun" / (eid + ".json")).exists()):
            return [], "protected-checkpoint"
        dev = load(checkpoint / "report.json")
        if dev.get("ID") != eid or dev.get("State") != "PASS" or not dev.get("Finished") or dev.get("RetryOf"):
            return [], "incomplete-checkpoint"
        paths.append(checkpoint)
    for rid in ids:
        reason = eligible(runs[rid], now, days, row)
        if reason:
            return [], reason
        paths.append(runs[rid])
    return paths, ""


def select(root, legacy, now, days):
    check_locks(root)
    kept = collections.Counter()
    selected = []
    if legacy:
        selected = legacy_paths(root, legacy)
    else:
        groups, owners = execution_groups(root)
        runs = {p.name: p for p in report_dirs(root)}
        for folder, row in groups:
            try:
                paths, reason = execution_paths(root, folder, row, runs, owners, now, days)
            except (OSError, ValueError, TypeError, AttributeError, KeyError):
                paths, reason = [], "invalid-execution"
            if reason:
                kept[reason] += 1
            selected.extend(paths)
        for rid, path in runs.items():
            if rid in owners:
                continue
            try:
                reason = eligible(path, now, days)
                if (root / ".index/active" / (rid + ".json")).exists():
                    reason = "active"
            except (OSError, ValueError, TypeError, AttributeError, KeyError):
                reason = "invalid"
            if reason:
                kept[reason] += 1
            else:
                selected.append(path)
    return [p.relative_to(root).as_posix() for p in selected], dict(kept)


def walk_tree(root, names):
    def visit(path):
        st = path.lstat()
        require(st.st_dev == device and not path.is_symlink(), f"Mount or symlink: {path}")
        if stat.S_ISDIR(st.st_mode):
            require(not os.path.ismount(path), f"Refusing mount: {path}")
            yield path, st
            for child in children(path):
                require(child.name not in PINNED | {".archive", ".git"}, f"Protected path: {child}")
                yield from visit(child)
        else:
            require(stat.S_ISREG(st.st_mode) and st.st_nlink == 1, f"Special file or hardlink: {path}")
            if path.name == "lock" or path.suffix == ".lock":
                with path.open("rb") as f:
                    locked(f)
            yield path, st
    device = root.stat().st_dev
    for name in names:
        path = root / valid_path(name)
        require(path.resolve(strict=True) == path, f"Symlink ancestor: {path}")
        yield from visit(path)


def inventory(root, names, legacy):
    entries, reports, preserve = {}, [], set()
    for path, st in walk_tree(root, names):
        rel = path.relative_to(root).as_posix()
        isdir = path.is_dir()
        attrs = {"mode": stat.S_IMODE(st.st_mode), "mtime_ns": st.st_mtime_ns,
                 "dir": isdir, "size": 0 if isdir else st.st_size}
        entries[rel] = attrs
        if isdir:
            continue
        if path.name == "manifest.json" and legacy:
            raise ValueError(f"Named execution found in legacy migration: {rel}")
        if not legacy and Path(rel).parts[0] in ("devtest", "executions"):
            continue
        if path.name != "report.json":
            continue
        r = load(path)
        require(isinstance(r.get("RunID"), str) and r["RunID"], f"Missing run ID: {rel}")
        require(not r.get("started_at") or r.get("finished_at"), f"Unfinished run: {rel}")
        require(not legacy or not r.get("run_name"), f"New execution in legacy tree: {rel}")
        if not legacy:
            require(str(Path(rel).parent) in names, f"Nested run: {rel}")
        full = (r.get("environment_lock") or {}).get("status") == "quarantined"
        if full:
            preserve.add(Path(rel).parent)
        reports.append({"run_id": r["RunID"], "path": rel, "keep_full": full,
                        "run_name": r.get("run_name", ""), "suite": r.get("suite_name", ""),
                        "statuses": dict(collections.Counter(c.get("Status") for c in r.get("Cases") or []))})
    for rel, info in entries.items():
        p = Path(rel)
        info["keep"] = not info["dir"] and (
            p.parts[0] in ("devtest", "executions") or p.name in {"report.json", "report.md", "report.html", "junit.xml", "summary.json",
                       "manifest.json", "diagnostics.json", "command.txt"}
            or "configs" in p.parts
            or p.name.endswith("-resources.json") or "cache-sessions" in p.parts
            or any(parent in preserve for parent in p.parents))
    return entries, reports


def pack(root, dest, entries):
    with dest.open("xb") as output:
        with tarfile.open(fileobj=output, mode="w:gz", compresslevel=3) as tar:
            for rel, info in entries.items():
                path = root / rel
                member = tar.gettarinfo(str(path), arcname=rel)
                require((member.isdir() if info["dir"] else member.isreg())
                        and member.size == info["size"], f"Source changed: {rel}")
                if info["dir"]:
                    tar.addfile(member)
                    continue
                with path.open("rb") as f:
                    info["sha256"] = digest(f)
                    f.seek(0)
                    tar.addfile(member, f)
        output.flush()
        os.fsync(output.fileno())


def check_tar(folder, entries, restore=None):
    """Compare every member with the inventory, optionally unpack into a fresh directory."""
    seen = set()
    with gzip.open(folder / TARBALL, "rb") as stream:
        with tarfile.open(fileobj=stream, mode="r|", bufsize=BLOCK) as tar:
            for member in tar:
                rel = member.name
                valid_path(rel)
                require(rel in entries and rel not in seen, f"Unlisted or duplicate entry: {rel}")
                seen.add(rel)
                info = entries[rel]
                require(member.size == info["size"] and
                        (member.isdir() if info["dir"] else member.isreg()), f"Bad entry: {rel}")
                target = restore / rel if restore else None
                if target:
                    target.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
                if member.isdir():
                    if target:
                        target.mkdir(mode=0o700, exist_ok=True)
                    continue
                with tar.extractfile(member) as f:
                    if target:
                        with target.open("xb") as dest:
                            checksum = digest(f, dest)
                        target.chmod(info["mode"] & 0o700)
                        os.utime(target, ns=(info["mtime_ns"], info["mtime_ns"]))
                    else:
                        checksum = digest(f)
                require(checksum == info["sha256"], f"Member checksum mismatch: {rel}")
        # Read the gzip trailer too, even if tarfile already saw the end marker.
        while stream.read(BLOCK):
            pass
    require(seen == set(entries), "Missing archive members")



def run_tool(name, *args):
    program = "dingofs-test-runner-" + name
    binary = REPO / "bin" / program
    command = [binary] if binary.is_file() else ["go", "run", "-buildvcs=false", "./cmd/" + program]
    subprocess.run([*command, *args], cwd=REPO, stdout=subprocess.DEVNULL, check=True)


def ledger():
    # Always produce a fresh ledger without replacing any official acceptance artifacts.
    with tempfile.TemporaryDirectory(prefix="report-ledger-") as temp:
        run_tool("acceptance-ledger", "--root", REPO, "--output", temp)
        return load(Path(temp) / "ledger.json")


def canonical(obj):
    return json.dumps(obj, sort_keys=True, ensure_ascii=False, separators=(",", ":"))


def ledger_fingerprint(data, mapping):
    data = {k: v for k, v in data.items() if k != "generated_at"}
    require(data.get("cases") and not data.get("scan_issues"), "Empty ledger or report scan issues")
    paths = set()
    for case in data["cases"]:
        evidence = case.get("evidence") or []
        for item in evidence:
            name = item["report_path"]
            paths.add(name)
            item["report_path"] = mapping.get(name, name)
        evidence.sort(key=canonical)
    return hashlib.sha256(canonical(data).encode()).hexdigest(), len(paths)


def audit(folder, before, after, reports):
    save(folder / "ledger-after.json", after)
    moved = {f"output/.archive/{folder.name}/evidence/{r['path']}": "output/" + r["path"]
             for r in reports}
    previous, count = ledger_fingerprint(before, {})
    current, total = ledger_fingerprint(after, moved)
    require(previous == current and count == total, "Acceptance evidence changed, rolling back")
    check = {"verified": True, "summary": after["summary"], "evidence_reports": count,
             "normalized_before_sha256": previous, "normalized_after_sha256": current}
    save(folder / "ledger-check.json", check)
    return check


def write_index(folder, reports):
    rows = []
    for run in reports:
        path = run["path"]
        status = " · ".join(f"{k} {n}" for k, n in run["statuses"].items()) or "无用例记录"
        extra = " · 保留完整现场" if run["keep_full"] else ""
        links = []
        for name in ("report.html", "report.md", "junit.xml"):
            rel = Path(path).with_name(name)
            if (folder / "evidence" / rel).is_file():
                links.append(f'<a href="evidence/{quote(str(rel))}">{name}</a>')
        label = escape(run["run_name"] or run["suite"] or "")
        rows.append(f'<tr><td><a href="evidence/{quote(path)}">{escape(path)}</a><br>{"　".join(links)}</td>'
                    f'<td>{label}<br>{escape(run["run_id"])}</td><td>{escape(status)}{extra}</td></tr>')
    for path in sorted((folder / "evidence/executions").glob("*/*/report.html")):
        rel = path.relative_to(folder).as_posix()
        rows.append(f'<tr><td colspan="3"><a href="{quote(rel)}">执行报告 · {escape(path.parent.name)}</a></td></tr>')
    page = f"""<!doctype html><html lang="zh-CN"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>DingoFS · 历史归档</title>
<style>body{{margin:3% auto;width:94%;max-width:1220px;color:#16334d;font:15px/1.6 system-ui}}
a{{color:#155d9a}}table{{width:100%;table-layout:fixed;text-align:left;border-collapse:collapse}}
td,th{{padding:10px;border-bottom:1px solid #d4dce4;overflow-wrap:anywhere}}th{{background:#eff5f9}}
th:first-child{{width:44%}}td:nth-child(2){{font:14px monospace}}</style>
<a href="../../index.html">返回回归历史</a><h1>历史归档 · {folder.name}</h1>
<p>共 {len(rows)} 次运行。表中列出各次运行的用例状态，点击原路径可查看报告。完整日志见压缩包。</p>
<p><a href="manifest.json">文件清单</a>　<a href="ledger-check.json">验收核对</a>　
<a href="SHA256SUMS">校验值</a>　<a href="{TARBALL}">完整压缩包</a></p>
<table><thead><tr><th>原报告路径</th><th>运行名称或套件及 RunID</th><th>用例状态</th></tr></thead>
<tbody>{''.join(rows)}</tbody></table></html>"""
    (folder / "index.html").write_text(page, encoding="utf-8")


def checksums(folder):
    return "".join(f"{sha(folder / name)}  {name}\n" for name in CHECKED)


def verify(folder, restore=None):
    sums = folder / "SHA256SUMS"
    require(not sums.is_symlink() and sums.read_text() == checksums(folder), "Archive checksum mismatch")
    manifest = load(folder / "manifest.json")
    require(manifest["version"] == 1 and load(folder / "ledger-check.json")["verified"] is True,
            "Incomplete archive")
    entries = manifest["entries"]
    for rel, info in entries.items():
        path = folder / "evidence" / valid_path(rel)
        if info["keep"]:
            require(path.resolve(strict=True) == path and sha(path) == info["sha256"],
                    f"Evidence changed: {rel}")
    if restore:
        require(not restore.is_symlink(), "Refusing symlink destination")
        restore = restore.resolve()
        require(restore != REPO and REPO not in restore.parents, "Restore outside the repo to avoid duplicate evidence")
        restore.mkdir(mode=0o700, exist_ok=False)
    check_tar(folder, entries, restore)
    return {"verified": True, "archive": str(folder), "members": len(entries),
            "reports": len(manifest["reports"]), "restored_to": str(restore) if restore else None}


def unchanged(root, names, entries):
    remaining = set(entries)
    for path, st in walk_tree(root, names):
        rel = path.relative_to(root).as_posix()
        require(rel in remaining, f"New path: {rel}")
        remaining.remove(rel)
        info = entries[rel]
        require(stat.S_ISDIR(st.st_mode) == info["dir"] and st.st_mtime_ns == info["mtime_ns"]
                and stat.S_IMODE(st.st_mode) == info["mode"]
                and (info["dir"] or (st.st_size == info["size"] and sha(path) == info["sha256"])),
                f"Source changed: {rel}")
    require(not remaining, "Source files disappeared")


def remove_stale_latest(root, names):
    # Rebuild rewrites shortcuts with a surviving target. Only remove generated
    # shortcuts still pointing at this batch when no execution remains.
    latest = root / "latest"
    moved_pages = {root / name / "report.html" for name in names if name.startswith("executions/")}
    if moved_pages and latest.is_dir() and not latest.is_symlink():
        for shortcut in latest.glob("*.html"):
            if shortcut.is_symlink() or not shortcut.is_file():
                continue
            page = shortcut.read_bytes()
            link = re.search(rb'<a id="next" href="([^"]+)">', page)
            if link and b'location.replace(document.getElementById("next").href)' in page:
                target = Path(os.path.normpath(latest / unquote(link[1])))
                if target in moved_pages:
                    shortcut.unlink()


def prune(evidence, entries):
    # Only remove verified copies in the private archive. Never recursively delete a result tree.
    for rel, info in reversed(entries.items()):
        path = evidence / rel
        if info["dir"]:
            if not any(path.iterdir()):
                path.rmdir()
        elif not info["keep"]:
            require(path.resolve(strict=True) == path and sha(path) == info["sha256"],
                    f"New data in archive, keeping: {rel}")
            path.unlink()



def rebuild(root):
    if root == REPO / "output" and (root / "executions").exists():
        subprocess.run([str(REPO / "bin/dingofs-test-runner"), "devtest", "history", "--refresh-index"],
                       cwd=REPO, stdout=subprocess.DEVNULL, check=True)
    run_tool("report", "--history", root)
    return load(root / "history.json").get("runs") or []


def archive(root, manifest, name):
    folders = root / ".archive"
    folders.mkdir(mode=0o700, exist_ok=True)
    require(not folders.is_symlink() and folders.stat().st_dev == root.stat().st_dev,
            "Unsafe .archive directory")
    folder = folders / name
    require(not os.path.lexists(folder), f"Archive exists: {folder}")
    names, entries, reports = (manifest[k] for k in ("paths", "entries", "reports"))
    before = ledger()
    folder.mkdir(mode=0o700)
    evidence = folder / "evidence"
    moved = []
    publishing = False
    try:
        save(folder / "ledger-before.json", before)
        pack(root, folder / TARBALL, entries)
        save(folder / "manifest.json", manifest)
        check_tar(folder, entries)
        unchanged(root, names, entries)
        check_locks(root)
        evidence.mkdir(mode=0o700)
        for rel in names:
            target = evidence / rel
            target.parent.mkdir(parents=True, mode=0o700, exist_ok=True)
            (root / rel).rename(target)
            moved.append(rel)
        unchanged(evidence, names, entries)
        audit_result = audit(folder, before, ledger(), reports)
        write_index(folder, reports)
        with (folder / "SHA256SUMS").open("x") as sums:
            sums.write(checksums(folder))
            sums.flush()
            os.fsync(sums.fileno())
        verify(folder)
        check_locks(root)
        publishing = True
        runs = rebuild(root)
        removed = {r["run_id"] for r in reports}
        require(not any(r["run_id"] in removed for r in runs), "Archived run also exists in live results")
        require(not any(os.path.lexists(root / p) for p in names), "New results at original path")
    except BaseException:
        # Before pruning, rollback is a rename only. Never overwrite a newly created run.
        marker = folder / "SHA256SUMS"
        if marker.exists():
            marker.rename(folder / "INCOMPLETE")
        for rel in reversed(moved):
            require(not os.path.lexists(root / rel), f"Rollback conflict, original saved under {evidence / rel}")
            (evidence / rel).rename(root / rel)
        folder.rename(folders / (".aborted-" + name + "-" + os.urandom(4).hex()))
        if publishing:
            rebuild(root)
        raise
    # After this point the verified tar and the complete evidence set are committed.
    remove_stale_latest(root, names)
    prune(evidence, entries)
    return {"archive": str(folder), "compressed_bytes": (folder / TARBALL).stat().st_size,
            "active_reports": len(runs), "ledger": audit_result}


def execute(root, now, legacy=None, apply=False):
    names, kept = select(root, legacy, now, DAYS)
    entries, reports = inventory(root, names, bool(legacy))
    name = now.strftime("legacy-%Y%m%d" if legacy else "retention-%Y%m%d-%H%M%S")
    result = {"mode": "apply" if apply else "preview", "batch": name, "paths": names,
              "reports": len(reports), "protected_full_runs": sum(r["keep_full"] for r in reports),
              "files": sum(not v["dir"] for v in entries.values()),
              "original_bytes": sum(v["size"] for v in entries.values()),
              "evidence_bytes": sum(v["size"] for v in entries.values() if v["keep"]),
              "retention_days": DAYS, "skipped": kept, "pinned": sorted(n for n in PINNED if os.path.lexists(root / n))}
    if apply and names:
        manifest = {**result, "version": 1, "created_at": now.isoformat(), "reports": reports,
                    "entries": entries}
        result.update(archive(root, manifest, name))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--apply", action="store_true", help="archive selected runs and refresh output/index.html")
    mode.add_argument("--dry-run", action="store_true", help="preview only (default)")
    mode.add_argument("--verify", type=Path, metavar="ARCHIVE", help="verify a complete archive directory")
    parser.add_argument("--restore-to", type=Path, help="with --verify, restore into a new directory outside the repo")
    parser.add_argument("--legacy-list", type=Path, help="one-time migration of listed pre-manifest directories (JSON array)")
    args = parser.parse_args()
    if (args.restore_to and not args.verify) or (args.legacy_list and args.verify):
        parser.error("--restore-to needs --verify, --legacy-list cannot be used with --verify")
    os.umask(0o077)
    if args.verify:
        result = verify(args.verify.resolve(strict=True), args.restore_to)
    else:
        root = REPO / "output"
        fd = os.open(root, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            locked(fd)
            result = execute(root, dt.datetime.now(ZONE), args.legacy_list, args.apply)
        finally:
            os.close(fd)
    print(json.dumps(result, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, AttributeError, EOFError,
            tarfile.TarError, subprocess.CalledProcessError) as exc:
        sys.exit(f"archive_reports: {exc}")
