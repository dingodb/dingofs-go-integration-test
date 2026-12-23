#!/usr/bin/env python3
"""Check the design register against the compiled cases and offline cluster40 plans."""

import argparse
from collections import Counter, defaultdict
import csv
import io
import json
from pathlib import Path
import re
import subprocess

from analyze_scenarios import sessions


ROOT = Path(__file__).resolve().parents[1]
DESIGN = ROOT / "docs/scenario-design"
DOMAINS = {"F": "功能", "D": "数据一致性", "M": "元数据一致性", "S": "缓存基础设施"}
DISPOSITIONS = {"已有": "required", "部分": "required", "待适配": "unsupported",
                "仅观察": "observation", "待新增": None, "产品不支持": None}
FIELDS = ("设计编号 领域 优先级 实现状态 场景目标 客户端拓扑 缓存与前提 检查时机 关键步骤 预期结果 "
          "验证边界或待补能力 现有Case 旧P0来源").split()


def register():
    with (DESIGN.parent / "client-test-migration/cases.csv").open(encoding="utf-8-sig") as f:
        expected = Counter(r["旧用例 ID"] for r in csv.DictReader(f) if r["优先级"] == "P0")
    owners, ids, legacy = {}, set(), Counter()
    with (DESIGN / "scenarios.csv").open(encoding="utf-8-sig") as f:
        reader = csv.DictReader(f)
        if reader.fieldnames != FIELDS:
            raise ValueError("scenarios.csv 表头与场景字段不匹配")
        rows = list(reader)
    for line, row in enumerate(rows, 2):
        if None in row or None in row.values() or not all(row[field].strip() for field in FIELDS[:-2]):
            raise ValueError(f"scenarios.csv 第 {line} 行列数异常或缺少必填字段")
        key, status = row["设计编号"], row["实现状态"]
        if (not re.fullmatch(r"[FDMS]\d{2}", key) or key in ids or DOMAINS[key[0]] != row["领域"]
                or row["优先级"] not in {"P0", "P1", "P2"} or status not in DISPOSITIONS):
            raise ValueError(f"场景字段缺失、无效或重复 {key}")
        ids.add(key)
        cases = row["现有Case"].split()
        if bool(cases) != bool(DISPOSITIONS[status]):
            raise ValueError(f"{key} 的实现状态和现有 Case 不符")
        for case in cases:
            if case in owners:
                raise ValueError(f"重复的 Case 主归属 {case}")
            owners[case] = row
        legacy.update(row["旧P0来源"].split())
    if legacy != expected:
        raise ValueError(f"旧 P0 来源缺少 {expected - legacy}，多出 {legacy - expected}")
    return rows, owners


def selected(plan, full):
    """A skipped v1 candidate may have a scenario_id even when never selected."""
    chosen = set()
    for item in plan["Items"]:
        if item["Applicability"] == "SKIP":
            continue
        sid = item["scenario_id"]
        if full.get(sid) != (item["CaseID"], item["environment_profile"]):
            raise ValueError(f"子集与 full 的场景不符 {sid}")
        chosen.add(sid)
    if len(chosen) != plan["dry_run"]["unique_scenarios"]:
        raise ValueError("子集场景数量不符")
    return chosen


def check_tiers(smoke, regular, released, pairs):
    for name, tasks, parent in (("smoke", smoke, regular), ("regular", regular, released)):
        missing = sorted(pairs[sid] for sid in tasks if sid not in parent)
        if not tasks or missing:
            raise ValueError(f"{name} 为空或上一级未覆盖这些场景 {missing}")


def coverage(runner, owners):
    def query(*args):
        return json.loads(subprocess.check_output([runner, *args], cwd=ROOT))

    def plan(name, *opts):
        return query("plan", "--dry-run", "--run-file", f"configs/runs/{name}.yaml",
                     "--environment", "configs/environments/40-dingofs.yaml", *opts)

    audit = query("cases", "audit")
    cases = {c["case_id"]: c for c in audit["cases"]}
    if audit["invalid_cases"] or len(cases) != audit["count"] or cases.keys() != owners.keys():
        raise ValueError(f"请核对 Case 主归属，未分配 {cases.keys() - owners.keys()}，"
                         f"未注册 {owners.keys() - cases.keys()}")
    full, release = plan("full"), plan("release")
    sources, pairs = defaultdict(list), {}
    for _, batch, tasks in sessions(full):
        path = Path(batch["config"]).relative_to(ROOT)
        for task in tasks:
            case, sid = task["case"], task["scenario_id"]
            if (task["disposition"] != DISPOSITIONS[owners[case]["实现状态"]]
                    or any(task[k] != cases[case][k] for k in ("definition_sha256", "contract_sha256"))):
                raise ValueError(f"计划分类或定义与场景表不符 {case}")
            pair = (case, task["profile"])
            if pairs.setdefault(sid, pair) != pair:
                raise ValueError(f"同一场景出现不同 Case 或 Profile {sid}")
            sources[sid].append(f"{path}#{batch['suite']}")
    if {case for case, _ in pairs.values()} != cases.keys():
        raise ValueError("full 未选择全部注册用例")
    required = Counter(t["scenario_id"] for b in full["batches"] for t in b["tasks"]
                       if t["disposition"] == "required")
    released = Counter(t["scenario_id"] for _, _, tasks in sessions(release) for t in tasks)
    if full["matrix_sha256"] != release["matrix_sha256"] or required != released:
        raise ValueError("release 与 full 的必测集合或执行次数不一致")
    smoke = selected(plan("smoke", "--strict-coverage"), pairs)
    regular = selected(plan("regular", "--strict-coverage"), pairs)
    check_tiers(smoke, regular, released, pairs)
    baseline = selected(plan("client/baseline", "--strict-coverage"), pairs)
    supplement = selected(plan("client/supplement", "--strict-coverage"), pairs)
    if supplement != baseline - regular:
        raise ValueError("客户端补测与基线减日常的场景差集不符")
    def selected_dev(report):
        return {item["scenario_id"] for item in report["Items"] if item["Applicability"] != "SKIP"}

    dev = {name: selected_dev(plan(f"dev/{name}", "--strict-coverage"))
           for name in ("smoke", "quick", "standard", "recovery", "full")}
    if not dev["quick"] <= dev["standard"] or dev["full"] != dev["standard"] | dev["smoke"] | dev["recovery"]:
        raise ValueError("同机自测 quick、standard 或 full 范围漂移")

    output = io.StringIO()
    writer = csv.writer(output, lineterminator="\n")
    writer.writerow("设计编号 场景目标 优先级 实现状态 Case Profile 计划分类 smoke regular release full执行次数 "
                    "full套件来源 用例定义 scenario_id".split())
    for sid in sorted(pairs, key=lambda s: (owners[pairs[s][0]]["设计编号"], pairs[s], s)):
        case, profile = pairs[sid]
        row = owners[case]
        writer.writerow([row["设计编号"], row["场景目标"], row["优先级"], row["实现状态"], case, profile,
                         DISPOSITIONS[row["实现状态"]], *("是" if sid in p else "否" for p in (smoke, regular, released)),
                         len(sources[sid]), " ".join(sources[sid]), "internal/cases/" + cases[case]["source"], sid])
    print(f"{len(cases)} 个 Case，smoke {len(smoke)}，regular {len(regular)}，"
          f"full {len(pairs)}，release {len(released)}，全量执行项 {full['tasks']}")
    return output.getvalue().encode("utf-8-sig")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--runner", type=Path, default=ROOT / "bin/dingofs-test-runner")
    parser.add_argument("--write", action="store_true", help="刷新 coverage.csv，默认只检查")
    args = parser.parse_args()
    rows, owners = register()
    for domain in DOMAINS.values():
        group = [r for r in rows if r["领域"] == domain]
        print(domain, len(group), dict(Counter(r["实现状态"] for r in group)))
    result = coverage(args.runner.resolve(), owners)
    target = DESIGN / "coverage.csv"
    if args.write:
        target.write_bytes(result)
    elif not target.exists() or target.read_bytes() != result:
        raise SystemExit("coverage.csv 与离线计划不一致，请核对场景表后用 --write 刷新")


if __name__ == "__main__":
    main()
