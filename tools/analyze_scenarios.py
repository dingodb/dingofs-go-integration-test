#!/usr/bin/env python3
"""Inspect v3 regression plans and scenario trends offline. Never dispatch a task."""

import argparse
from collections import Counter, defaultdict
from datetime import datetime
from itertools import groupby
import json
from pathlib import Path
import re
import sys


def sha(value):
    if not isinstance(value, str) or not re.fullmatch("[a-f0-9]{64}", value):
        raise ValueError("缺少有效的 SHA-256 摘要")
    return value


def identity(task):
    return (task["scenario_id"], task["case"], sha(task["definition_sha256"]),
            sha(task["contract_sha256"]), task["disposition"], task["requires_isolation"])


def policy(batch):
    return (batch["route"], batch.get("controller"), batch["seed"], batch["jobs"],
            batch["group_jobs"], batch["timeout_ns"], grants(batch), sha(batch["environment_sha256"]))


def grants(batch):
    return tuple(batch.get(k, False) for k in ("requires_process_fault", "requires_filesystem_control",
                                                "privileged_disk_fixture"))


def sessions(plan):
    """Preserve each ordered client session within its suite selection."""
    seen = {}
    count = 0
    for index, batch in enumerate(plan["batches"], 1):
        groups = set()
        if not batch["tasks"]:
            raise ValueError("套件选择为空")
        for group, items in groupby(batch["tasks"], key=lambda t: t["group"]):
            tasks = list(items)
            if not group or group in groups or len({t["case"] for t in tasks}) != len(tasks):
                raise ValueError("会话顺序不连续或同一会话含重复用例")
            groups.add(group)
            for task in tasks:
                key = identity(task)
                if (not key[0] or not key[1] or not isinstance(task["requires_isolation"], bool)
                        or seen.setdefault(key[0], key[1:5]) != key[1:5]):
                    raise ValueError("场景标识缺失或同一场景的用例、定义、契约、分类不一致")
            count += len(tasks)
            yield index, batch, tasks
    if not count or count != plan["tasks"] or len(seen) != plan["unique_scenarios"]:
        raise ValueError("计划任务数或场景数不一致")


def exclusion(batch, tasks):
    if any(t["disposition"] != "required" for t in tasks):
        return "非必测任务"
    if any(t["requires_isolation"] for t in tasks):
        return "会话内有隔离要求"
    if batch["group_jobs"] != 1:
        return "允许多个批次并发"
    if (any(grants(batch)) or batch.get("controller") or batch["initial_mounts"] <= 0
            or batch["jobs"] <= 0 or batch["timeout_ns"] <= 0):
        return "特殊权限、节点本地执行或资源条件不足"
    return ""


def coverage(suite, plan):
    """Compare selected scenario IDs, keeping every source in the v3 plan."""
    name = suite["suite_name"]
    summary = suite["dry_run"]
    env = suite["resource_preview"]["environment_id"]
    if not env or env != plan["environment_id"]:
        raise ValueError("Suite 与 Run 需要同一环境 ID")
    if (not name or suite.get("Errors") or summary["unmet_required_selections"]
            or len(suite["Items"]) != summary["candidate_tasks"]):
        raise ValueError("需要成功且完整的单 Suite 离线计划")

    available = {}
    for _, batch, tasks in sessions(plan):
        for task in tasks:
            row = available.setdefault(task["scenario_id"], {
                "case": task["case"], "disposition": task["disposition"], "sources": []})
            row["sources"].append(f"{batch['config']}#{batch['suite']}")
    selected, skipped = {}, 0
    for item in suite["Items"]:
        if item["suite"] != name:
            raise ValueError("请用 --config 选择单个 Suite")
        if item["Applicability"] == "SKIP":
            skipped += 1
            continue
        sid = item["scenario_id"]
        if item["Applicability"] != "PENDING_PROBE" or not sid or sid in selected:
            raise ValueError("Suite 存在阻塞、缺失或重复的场景 ID")
        match = available.get(sid)
        if match and match["case"] != item["CaseID"]:
            raise ValueError("同一场景 ID 对应不同用例")
        selected[sid] = {"scenario_id": sid, "case": item["CaseID"], "profile": item["environment_profile"],
                         "disposition": match["disposition"] if match else "absent",
                         "sources": match["sources"] if match else []}
    if (not selected or len(selected) != summary["selected_tasks"]
            or len(selected) != summary["unique_scenarios"] or skipped != summary["inapplicable_tasks"]):
        raise ValueError("Suite 场景明细与汇总不符")
    counts = Counter(row["disposition"] for row in selected.values())
    return {"suite": name, "environment_id": env, "selected": len(selected), "skipped": skipped,
            "counts": dict(counts), "scenarios": list(selected.values())}


def duplicates(plan):
    """Only identical complete sessions qualify for manual review."""
    known, repeats = set(), set()
    earlier = defaultdict(dict)
    candidates, retained = [], []
    for index, batch, tasks in sessions(plan):
        sequence = tuple(map(identity, tasks))
        name = f"{index}/{batch['suite']}/{tasks[0]['group']}"
        options = policy(batch)
        ids = [task["scenario_id"] for task in tasks]
        repeats.update(known.intersection(ids))
        reason = exclusion(batch, tasks)
        previous = earlier[sequence]
        if not reason and options in previous and batch["suite"] != previous[options][0]:
            candidates.append({"source": previous[options][1], "duplicate": name, "scenarios": ids})
        else:
            if not reason:
                reason = ("路由、随机种子、并发、超时或授权不同" if previous
                          else "整组场景或顺序不同")
                if options in previous:
                    reason = "同套件显式分组"
                previous.setdefault(options, (batch["suite"], name))
            for task in tasks:
                if task["scenario_id"] in known:
                    retained.append({"scenario_id": task["scenario_id"], "case": task["case"],
                                     "duplicate": name, "reason": reason})
        known.update(ids)
    return {"tasks": plan["tasks"], "scenarios": len(known), "repeated_scenarios": len(repeats),
            "extra_sources": plan["tasks"] - len(known), "review_groups": candidates,
            "review_tasks": sum(len(c["scenarios"]) for c in candidates), "retain": retained}


def scope(plan):
    # Matrix digests include file names. Compare the actual ordered selection,
    # including scope and grouping, across different checkout directories.
    env = plan["environment_id"]
    if not env:
        raise ValueError("环境标识为空")
    source = sha(plan["input_sha256"][plan["environment"]])
    schedule = [(i, b["suite"], policy(b), tuple(map(identity, tasks)))
                for i, b, tasks in sessions(plan)]
    excluded = [identity(t) for t in plan.get("release", {}).get("excluded", [])]
    return env, source, "release" in plan, plan["startup_retries"], schedule, excluded


# Same order as report.WorstStatus. Pending and cancelled rounds are incomplete.
PRIORITY = {status: i for i, status in enumerate(
    ("PASS", "OBSERVED", "SKIP", "INCONCLUSIVE", "BLOCKED", "TIMEOUT", "ERROR", "FAIL"))}


def points(report):
    rows = report["tasks"]
    if len(rows) != report["plan"]["tasks"]:
        raise ValueError("报告缺失任务")
    indices = defaultdict(list)
    planned = [(i, t) for i, _, tasks in sessions(report["plan"]) for t in tasks]
    for index, ((i, task), row) in enumerate(zip(planned, rows)):
        if row["batch"] != i or any(row[k] != task[k] for k in ("case", "group", "profile", "scenario_id")):
            raise ValueError("任务坐标与计划不一致")
        if any(row[k] not in PRIORITY for k in ("first", "last", "verdict")):
            raise ValueError("存在未完成或未知判定")
        indices[task["scenario_id"]].append(index)

    result = {}
    for item in report["scenario_summary"]["items"]:
        sid = item["scenario_id"]
        if (not indices.get(sid) or item["indices"] != indices.pop(sid)
                or item["case"] != rows[item["indices"][0]]["case"]):
            raise ValueError("场景来源重复、缺失或错误")
        values = {key: item[key] for key in ("first", "verdict", "last")}
        if any(value != max((rows[i][k] for i in item["indices"]), key=PRIORITY.get)
               for k, value in values.items()):
            raise ValueError("场景状态与来源不一致")
        result[sid] = values
    if indices:
        raise ValueError("报告缺失场景")
    return result


def trend(reports):
    runs, series = [], defaultdict(list)
    used = set()
    reference = end = None
    for report in reports:
        rid, binary = report["run_id"], sha(report["runner_sha256"])
        if (not rid or report.get("cancelled") or report.get("controller_error")
                or report["unverified_cleanups"] or not report.get("finished_at")):
            raise ValueError("需要已结束、未取消且资源回收已确认的完整回归报告")
        ids = [rid] + [a["run_id"] for a in report["attempts"] or [] if a.get("run_id")]
        if len(ids) != len(set(ids)) or used.intersection(ids):
            raise ValueError("重复的回归或子运行 ID")
        used.update(ids)
        start = datetime.fromisoformat(report["started_at"].replace("Z", "+00:00"))
        finish = datetime.fromisoformat(report["finished_at"].replace("Z", "+00:00"))
        if not start.tzinfo or not finish.tzinfo or start > finish or (end and start < end):
            raise ValueError("请按时间顺序提供互不重叠的运行")
        end = finish
        current = scope(report["plan"])
        if reference is None:
            reference = current
        if reference != current:
            raise ValueError("环境、执行范围、顺序、配置、定义或契约发生变化，请分组比较")
        sample = points(report)
        counts = {k: dict(Counter(v[k] for v in sample.values())) for k in ("first", "verdict", "last")}
        runs.append({"run_id": rid, "runner_sha256": binary, "started_at": report["started_at"],
                     "runner_changed": len(runs) > 0 and runs[-1]["runner_sha256"] != binary,
                     "counts": counts})
        for sid, values in sample.items():
            series[sid].append(values)
    if len(runs) < 2:
        raise ValueError("至少需要两份独立回归报告")
    rows = []
    for item in report["scenario_summary"]["items"]:
        values = series[item["scenario_id"]]
        builds = defaultdict(set)
        for run, sample in zip(runs, values):
            builds[run["runner_sha256"]].add(sample["verdict"])
        mixed = [v for v, states in builds.items() if states >= {"PASS", "FAIL"}]
        rows.append({"scenario_id": item["scenario_id"], "case": item["case"], "profile": item["profile"],
                     "samples": values, "mixed_runners": mixed})
    return {"environment_id": reference[0], "runs": runs, "scenarios": rows}


def distribution(counts):
    return "、".join(f"{name} {value}" for name, value in sorted(counts.items()))


def display(kind, data):
    if kind == "coverage":
        counts = data["counts"]
        print(f"{data['suite']} · {data['environment_id']} · 入选 {data['selected']} · 不适用 {data['skipped']}")
        labels = {"required": "必测", "observation": "观察", "unsupported": "能力缺口", "absent": "未纳入"}
        print(" · ".join(f"{label} {counts.get(key, 0)}" for key, label in labels.items()))
        for row in data["scenarios"]:
            print(f"  {labels[row['disposition']]}  {row['case']}  {row['profile']}")
        return

    if kind == "duplicates":
        print(f"{data['tasks']} 条来源 · {data['scenarios']} 个场景 · "
              f"{data['repeated_scenarios']} 个多来源场景 · {data['extra_sources']} 条额外来源")
        print(f"可复核的合并候选 {data['review_tasks']} 项，保留独立执行 {len(data['retain'])} 项")
        for group in data["review_groups"]:
            print(f"  {group['source']} ↔ {group['duplicate']} · {len(group['scenarios'])} 项")
        for reason, count in Counter(item["reason"] for item in data["retain"]).items():
            print(f"  {reason} · {count} 项")
        return

    print(f"{data['environment_id']} · {len(data['runs'])} 轮 · 每轮 {len(data['scenarios'])} 个场景")
    for run in data["runs"]:
        changed = "（程序变化）" if run["runner_changed"] else ""
        counts = run["counts"]
        print(f"{run['run_id']} · Runner {run['runner_sha256'][:12]}{changed} · "
              f"首轮 {distribution(counts['first'])} · 最终 {distribution(counts['verdict'])}")
    print("判定发生变化的场景（首次 → 最新 → 最终）")
    for row in data["scenarios"]:
        if len({s for point in row["samples"] for s in point.values()}) > 1:
            steps = " | ".join(f"{p['first']} → {p['last']} → {p['verdict']}" for p in row["samples"])
            mixed = " · 同版本有通过和失败" if row["mixed_runners"] else ""
            print(f"  {row['case']} / {row['profile']} · {steps}{mixed}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("kind", choices=["coverage", "duplicates", "trend"], help="coverage 接受单 Suite 和 v3 Run 两份离线计划，按此顺序传入")
    parser.add_argument("files", nargs="+", type=Path)
    parser.add_argument("--json", action="store_true", help="write machine-readable analysis to stdout")
    args = parser.parse_args()
    if args.kind == "coverage" and len(args.files) != 2:
        parser.error("coverage 需要单 Suite 和 v3 Run 两份离线计划")
    if args.kind == "duplicates" and len(args.files) != 1:
        parser.error("duplicates 只接受一个 v3 计划")
    try:
        inputs = (json.loads(path.read_text(encoding="utf-8")) for path in args.files)
        if args.kind == "coverage":
            data = coverage(*inputs)
        elif args.kind == "duplicates":
            data = duplicates(next(inputs))
        else:
            data = trend(inputs)
        if args.json:
            print(json.dumps(data, ensure_ascii=False, indent=2))
        else:
            display(args.kind, data)
    except (OSError, ValueError, KeyError, TypeError, AttributeError, IndexError) as exc:
        print(f"场景分析失败，请核对 v3 输入和可比性。{exc}", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
