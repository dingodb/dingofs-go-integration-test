"""Join reviewed design, compiled assertions, selection scope and historical evidence."""
from collections import Counter, defaultdict
import csv
import json
from pathlib import Path

from assertion_audit import audit_rows
from module_catalog import check, csv_text, read_yaml

ROOT = Path(__file__).resolve().parents[1]
ROUNDS = ("stage2", "weekend", "verified", "overlap", "wide", "integrated")
WEEKEND_MATRIX = "d924db395d8a1f423bada9da83a507aeda1061d4e4c6105b67fa0efa63951673"
RISK = ("六轮失败", "六轮无结论", "结果波动")


def rows(name):
    with (ROOT / "docs" / name).open(encoding="utf-8-sig", newline="") as src:
        return list(csv.DictReader(src))


def evidence(values):
    if len(set(values)) > 1:
        return RISK[2]
    return {"PASS": "六轮通过", "FAIL": RISK[0], "INCONCLUSIVE": RISK[1],
            "OBSERVED": "仅观察", "BLOCKED": "受阻"}[values[0]]


def summarize(items):
    return "、".join(f"{k} {n}" for k, n in sorted(Counter(items).items()))


def history(full):
    # scenario_id alone does not bind a definition, contract or source.
    if full["matrix_sha256"] != WEEKEND_MATRIX:
        return {}
    data = {}
    for r in rows("generated/cluster40-weekend.csv"):
        key = tuple(r[k] for k in ("source/suite", "case", "profile", "scenario_id"))
        check(key not in data, f"历史来源重复 {key}")
        values = tuple(r[k] for k in ROUNDS)
        data[key] = evidence(values), values
    check(len(data) == full["tasks"], "历史明细与矩阵不符")
    return data


def check_expectations(doc, registered):
    checks = [ch for step in doc["steps"] for ch in step.get("checks", [])]
    ids = [ch["id"] for ch in checks if isinstance(ch, dict)]
    if ids:
        check(len(ids) == len(checks) and Counter(ids) == Counter(registered),
              f"{doc['id']} 声明检查与注册检查不一致")
        return "逐项核对", " | ".join(f"{ch['id']} {ch['expect']}" for ch in checks)
    return "文本预期", " | ".join(checks)


def coverage_artifacts(report, full):
    cases = {c["case_id"]: c for c in report["cases"]}
    designs = {r["设计编号"]: r for r in rows("scenario-design/scenarios.csv")}
    owners = {r["Case"]: r for r in rows("dev-selftest-design/case-modules.csv")}
    catalog = json.loads((ROOT / "internal/testscope/catalog.json").read_text())
    dev = {(s["case"], s["profile"]) for s in catalog["selections"]}
    features = read_yaml(ROOT / "internal/cases/features.yaml")["features"]
    modules = read_yaml(ROOT / "configs/modules.yaml")["domains"]
    groups = {g: m for d in modules.values() for m, spec in d["modules"].items()
              for g in spec["design_groups"]}
    check(set(groups) == set(designs), "设计组与模块归属不一致")
    check(cases.keys() == owners.keys() and len(cases) == report["count"], "用例归属不完整")
    scenarios = rows("scenario-design/coverage.csv")
    by_id = {r["scenario_id"]: r for r in scenarios}
    check(len(by_id) == len(scenarios) == full["unique_scenarios"], "场景索引重复或缺失")
    matched = history(full)
    counts = Counter()
    statuses = defaultdict(list)
    risks = []
    for b in full["batches"]:
        source = Path(b["config"]).name + "/" + b["suite"]
        for t in b["tasks"]:
            cid, profile, sid = t["case"], t["profile"], t["scenario_id"]
            c, r = cases[cid], by_id[sid]
            check(all(c[k] == t[k] for k in ("contract_sha256", "definition_sha256")),
                  f"{cid} 用例或断言不一致")
            check((r["Case"], r["Profile"], r["计划分类"], r["设计编号"]) ==
                  (cid, profile, t["disposition"], owners[cid]["设计编号"]), f"场景归属漂移 {sid}")
            counts[sid] += 1
            if matched:
                state, values = matched.pop((source, cid, profile, sid))
                statuses[cid].append(state)
                if state in RISK:
                    risks.append((owners[cid]["模块标识"], cid, profile, source, state,
                                  " ".join(v[0] for v in values)))
    check(not matched and sum(counts.values()) == full["tasks"] and
          all(counts[sid] == int(r["full执行次数"]) for sid, r in by_id.items()), "来源次数不符")

    selected = defaultdict(list)
    for r in scenarios:
        selected[r["Case"]].append(r)
    detail, operations = [], {}
    for cid, c in sorted(cases.items()):
        doc = read_yaml(ROOT / "internal/cases" / c["source"])
        operations[cid] = " → ".join(step["operation"] for step in doc["steps"])
        owner = owners[cid]
        gid = owner["设计编号"]
        spec = designs[gid]
        check(doc["id"] == cid and groups[gid] == owner["模块标识"] and selected[cid],
              f"用例、设计或归属不符 {cid}")
        tags = doc.get("features", [])
        check(set(tags) <= features.keys(), f"未知功能 {cid}")
        mode, expectations = check_expectations(doc, c["required_checks"])
        plans = selected[cid]
        policy = Counter(r["计划分类"] for r in plans)
        results = statuses[cid]
        detail.append(dict(
            功能域=owner["功能域"], 模块=groups[gid], 设计编号=gid, 优先级=spec["优先级"],
            设计状态=spec["实现状态"], Case=cid, 名称=doc["name"], Feature=" ".join(tags),
            验证目标=doc.get("description") or spec["场景目标"], 拓扑=c["execution"]["clients"]["mode"],
            所需能力=" ".join(c["execution"].get("capabilities") or []),
            步骤=c["steps"], 检查项=len(c["required_checks"]), 检查ID=" ".join(c["required_checks"]),
            检查映射=mode, 声明预期=expectations,
            必测=policy["required"], 观察=policy["observation"], 受阻=policy["unsupported"],
            来源项=sum(counts[r["scenario_id"]] for r in plans),
            普通自测=sum((cid, r["Profile"]) in dev for r in plans),
            冒烟=sum(r["smoke"] == "是" for r in plans), 日常=sum(r["regular"] == "是" for r in plans),
            Profile=" ".join(sorted(r["Profile"] for r in plans)),
            历史来源结果=summarize(results) or "未关联", 异常来源=sum(v in RISK for v in results) if results else "",
            设计边界=spec["验证边界或待补能力"], 定义="internal/cases/" + c["source"]))
    check(sum(r["检查项"] for r in detail) == report["required_checks"], "检查项统计不符")
    check(sum(r["普通自测"] for r in detail) == len(dev), "自测选择与场景不符")
    md = render(detail, designs, groups, features, risks, full, report, statuses)
    return {"functional-coverage.csv": csv_text(detail).encode("utf-8-sig"),
            "assertion-audit.csv": audit_rows(detail, cases, full, operations),
            "functional-coverage.md": md.encode()}


def render(detail, designs, groups, features, risks, full, report, statuses):
    out = ["# 功能覆盖统计", "", "由 `tools/check_regression_quality.py --write-coverage-audit` 生成。"
           "查看[逐用例清单](functional-coverage.csv)、[断言与干扰风险](assertion-audit.csv)、[场景与来源](../scenario-design/coverage.csv)"
           "及[补测决策](../functional-coverage-audit.md)。", "",
           f"矩阵 `{full['matrix_sha256']}`。共 {len(detail)} 条用例，{report['required_checks']} 个注册检查项，"
           f"{full['unique_scenarios']} 个场景，{full['tasks']} 个来源执行项。"
           "同一场景跨套件执行时仅来源数和历史结果重复计数。检查项数不代表需求覆盖率。", "",
           "检查映射按用例统计，" + summarize(r["检查映射"] for r in detail) +
           "。逐项核对要求声明 ID 与编译注册 ID 完全一致。文本预期按原文保留，不假设与运行时检查一一对应。", "",
           "设计组按维护者给出的边界分类，" + summarize(d["实现状态"] for d in designs.values()) + "。"
           f"共 {len(features)} 个功能标签，{sum(not r['Feature'] for r in detail)} 条用例未标功能。"
           "多标签可重复计入功能行。普通自测统计 devtest 可选范围，冒烟和日常统计对应回归清单，均按场景计。", ""]
    for label, keys, field in (("模块", list(dict.fromkeys(groups.values())), "模块"),
                               ("功能", sorted(features), "Feature")):
        out += [f"## 按{label}统计", "",
                f"| {label} | 用例 | 检查项 | 必测 | 观察 | 受阻 | 普通自测 | 冒烟 | 日常 | 来源项 | 历史异常项 |",
                "|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|"]
        for k in keys + [None]:
            subset = [r for r in detail if not k or k in r[field].split()]
            name = k or "去重合计"
            if k and field == "Feature":
                name += " " + features[k]["name"]
            nums = [sum(r[col] or 0 for r in subset) for col in
                    ("检查项", "必测", "观察", "受阻", "普通自测", "冒烟", "日常", "来源项", "异常来源")]
            if full["matrix_sha256"] != WEEKEND_MATRIX:
                nums[-1] = "—"
            out.append("| " + " | ".join(map(str, [name, len(subset), *nums])) + " |")
        out.append("")
    out += ["## 待补或受限设计", "", "| 设计 | 模块 | 优先级 | 状态 | 用例 | 目标 | 边界 |",
            "|---|---|---|---|---:|---|---|"]
    for gid, d in designs.items():
        if d["实现状态"] != "已有":
            n = sum(r["设计编号"] == gid for r in detail)
            out.append(f'| {gid} | {groups[gid]} | {d["优先级"]} | {d["实现状态"]} | {n} | '
                       f'{d["场景目标"]} | {d["验证边界或待补能力"]} |')
    out += ["", "## 历史证据", ""]
    if full["matrix_sha256"] != WEEKEND_MATRIX:
        out.append("矩阵已变化，不将[历史六轮](../cluster40-weekend.md)结果移用于当前计划。")
    else:
        out += ["[历史六轮](../cluster40-weekend.md)来源结果为" +
                summarize(s for values in statuses.values() for s in values) + "。"
                f"异常涉及 {len(set(r[1] for r in risks))} 条用例。"
                f"共有 {sum(set(v) == {'六轮通过'} for v in statuses.values())} 条用例的所有来源六轮均通过。"
                "历史结果不代表当前构建已通过。", "",
                "按 " + " → ".join(ROUNDS) + " 排列，P 为通过，F 为失败，I 为无结论。", "",
                "| 模块 | Case | Profile | 来源 | 分类 | 六轮 |", "|---|---|---|---|---|---|"]
        out.extend("| " + " | ".join(r) + " |" for r in sorted(risks))
    return "\n".join(out) + "\n"
