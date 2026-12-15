#!/usr/bin/env python3
"""Inspect durable observations from one live or interrupted run. Never issues a verdict."""

import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import sys


def read_file(directory, name, limit, digest=None):
    # Callers supply constants or filenames derived from a validated instance ID.
    fd = os.open(name, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=directory)
    with os.fdopen(fd, "rb") as stream:
        info = os.fstat(fd)
        if not stat.S_ISREG(info.st_mode) or info.st_size > limit:
            raise ValueError(f"invalid file or size: {name}")
        raw = stream.read(limit + 1)
    if len(raw) != info.st_size:
        raise ValueError(f"size changed: {name}")
    if digest is not None and hashlib.sha256(raw).hexdigest() != digest:
        raise ValueError(f"SHA-256 mismatch: {name}")
    data = json.loads(raw)
    if not isinstance(data, dict):
        raise ValueError(f"expected JSON object: {name}")
    return data


def last_step(directory, run, task):
    name = task["instance_id"] + "-steps.jsonl"
    try:
        fd = os.open(name, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=directory)
    except FileNotFoundError:
        return {}
    with os.fdopen(fd, "rb") as stream:
        info = os.fstat(fd)
        if not stat.S_ISREG(info.st_mode) or info.st_size > 64 << 20:
            raise ValueError(f"invalid journal or size: {name}")
        # Read exactly the observed length. The writer may append another event
        # during inspection, or the controller may have died midway through one.
        data = stream.read(info.st_size)
    if len(data) != info.st_size:
        raise ValueError(f"truncated step journal: {name}")
    lines = data.split(b"\n")
    result = {"step_journal": name}
    if lines[-1]:
        result["partial_last_line"] = True
    if len(lines) > 1:
        event = json.loads(lines[-2])
        keys = ("group_id", "case_id", "instance_id", "session_id")
        if event["run_id"] != run or any(event[key] != task[key] for key in keys):
            raise ValueError(f"step identity mismatch: {name}")
        result.update(last_step=event["id"], last_step_status=event["status"])
    return result


def inspect_run(path):
    directory = os.open(path, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        return inspect_files(directory)
    finally:
        os.close(directory)


def inspect_files(directory):
    index = read_file(directory, "progress.json", 16 << 20)
    report = read_file(directory, "report.json", 256 << 20)
    run, selection = index["run_id"], index["selection_digest"]
    if (index["version"] != 1 or not re.fullmatch("[0-9a-f]{32}", run)
            or not re.fullmatch("[0-9a-f]{64}", selection)
            or report["RunID"] != run or report["selection_digest"] != selection
            or not isinstance(index["report_written"], bool)):
        raise ValueError("progress identity disagrees with report")
    if index["report_written"] and (not report.get("finished_at")
                                    or report["finished_at"].startswith("0001-")):
        raise ValueError("missing final report")
    selection_keys = [(case["GroupID"], case["ID"]) for case in report["Cases"]]
    tasks = index["tasks"]
    if (not tasks or len(set(selection_keys)) != len(selection_keys)
            or [(t["group_id"], t["case_id"]) for t in tasks] != selection_keys):
        raise ValueError("task list disagrees with report")
    seen = set()
    states = Counter()
    observations = Counter()
    details = []
    for t in tasks:
        state = t["state"]
        if state not in ("pending", "skipped", "running", "recorded", "not_dispatched"):
            raise ValueError("invalid task state")
        if index["report_written"] and state in ("pending", "running"):
            raise ValueError("unfinished task in completed index")
        states[state] += 1
        if state in ("recorded", "running"):
            instance = t["instance_id"]
            if (not re.fullmatch("[0-9a-f]{32}", instance) or instance in seen
                    or not t["session_id"] or not t["started_at"]):
                raise ValueError("invalid task identity")
            seen.add(instance)
        if state != "recorded":
            if any(k in t for k in ("result", "sha256", "observed_status", "recorded_at", "failure_step")):
                raise ValueError("unrecorded task claims a result")
            if state == "running":
                details.append({**t, **last_step(directory, run, t)})
            continue
        name = instance + "-result.json"
        if t["result"] != name or not t["recorded_at"] or not re.fullmatch("[0-9a-f]{64}", t["sha256"]):
            raise ValueError("invalid result reference")
        item = read_file(directory, name, 64 << 20, t["sha256"])
        case = item["case"]
        status = t["observed_status"]
        if (item["run_id"] != run or item["selection_digest"] != selection
                or case["ID"] != t["case_id"] or case["GroupID"] != t["group_id"]
                or case["SessionID"] != t["session_id"] or case["InstanceID"] != instance
                or not status or case["Status"] != status):
            raise ValueError(f"result identity mismatch: {name}")
        observations[status] += 1
        if status not in ("PASS", "SKIP", "OBSERVED"):
            details.append(t)
    return {"run_id": run, "report_written": index["report_written"],
            "observations_only": True, "states": dict(states),
            "observed_statuses": dict(observations), "attention": details}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("run_dir", type=Path)
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()
    try:
        result = inspect_run(args.run_dir)
    except (ValueError, KeyError, OSError, TypeError, AttributeError) as exc:
        print(f"进度证据校验失败 {exc}", file=sys.stderr)
        return 2
    if args.json:
        print(json.dumps(result, ensure_ascii=False, indent=2))
        return 0
    print("仅供诊断。正式结论请审计最终 report.json。")
    print(result["run_id"], "已写最终报告" if result["report_written"] else "未确认最终报告")
    print("任务状态", result["states"], "已记录的观察结果", result["observed_statuses"])
    for task in result["attention"]:
        print(task["group_id"], task["case_id"], task.get("observed_status", "running"),
              task.get("failure_step") or task.get("last_step", ""), task.get("last_step_status", ""),
              task.get("result") or task.get("step_journal", task["instance_id"]),
              "末行不完整" if task.get("partial_last_line") else "")
    return 0


if __name__ == "__main__":
    sys.exit(main())
