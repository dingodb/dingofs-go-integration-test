#!/usr/bin/env python3
"""Validate and generate the business module catalog against offline cluster40 plans. Never run a suite."""

import argparse
from collections import Counter
import csv
import json
from pathlib import Path
import subprocess

from module_catalog import build_index, csv_text, ownership, check_topologies, read_yaml, suite_topics

ROOT = Path(__file__).resolve().parents[1]
DESIGN = ROOT / "docs/dev-selftest-design"
SCENARIOS = ROOT / "docs/scenario-design"
ENV = "configs/environments/40-dingofs.yaml"
COMBO = "configs/runs/selftest/smoke-distributed-cache.yaml"
EXTENDED = "configs/runs/selftest/smoke-cache-consistency.yaml"
EXTRAS = ("node-read", "isolated-clients", "remote-metadata")
CACHE = ("无远端", "借用共享组", "独立成员")


def rows(path):
    with path.open(encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


def require(valid, reason):
    if not valid:
        raise ValueError(reason)


def load_maps(source):
    modules, aliases = ownership(ROOT / "configs/modules.yaml", rows(DESIGN / "module-policy.csv"))
    ids = [m["模块标识"] for m in modules]
    require(ids and len(ids) == len(set(ids)) and all(ids) and not set(ids).intersection(("smoke", "joint", *EXTRAS)),
            "模块名称为空、重复或保留")
    groups = Counter(g for m in modules for g in m["归属设计组"].split())
    actual = Counter(r["设计编号"] for r in rows(SCENARIOS / "scenarios.csv"))
    require(actual and all(actual) and all(n == 1 for n in actual.values()), "设计编号为空或重复")
    require(groups == actual, f"设计组归属有误，遗漏 {actual-groups}，多出 {groups-actual}")
    rules = rows(DESIGN / "source-map.csv")
    paths = set()
    for rule in rules:
        require(rule["路径"].split(), "路径为空")
        require(set(rule["联动模块"].split()) <= set(ids), f"未知模块 {rule}")
        for p in rule["路径"].split():
            require(p not in paths and not Path(p).is_absolute() and ".." not in Path(p).parts,
                    f"路径重复或无效 {p}")
            if source:
                item = source / p
                require(item.is_dir() if p.endswith("/") else item.is_file(), f"源码路径不存在 {p}")
            paths.add(p)
    return modules, rules, aliases


def case_catalog(modules, definitions, coverage):
    """Count a registered case once, irrespective of profiles or suite membership."""
    names = {d["id"]: d["name"] for d in definitions}
    groups, counts = {}, Counter()
    for r in coverage:
        cid, group = r["Case"], r["设计编号"]
        require(groups.setdefault(cid, group) == group, f"同一用例被分配到不同设计组 {cid}")
        counts[cid, r["计划分类"]] += 1
    require(len(names) == len(definitions) and names.keys() == groups.keys(), "注册用例与覆盖清单不一致")
    result = []
    for m in modules:
        key = m["模块标识"]
        owned = set(m["归属设计组"].split())
        ids = {cid for cid, group in groups.items() if group in owned}
        additions = m["新增用例"].split()
        require(len(additions) == len(set(additions)) and set(additions) <= ids, f"新增归属错误 {key}")
        require(len(ids) - len(additions) == int(m["基线用例数"]), f"基线用例数不符 {key}")
        for cid in sorted(ids):
            result.append({"功能域": m["功能域"], "测试模块": m["测试模块"], "模块标识": key,
                           "Case": cid, "名称": names[cid], "设计编号": groups[cid],
                           "来源": "新增" if cid in additions else "d3e4251",
                           "必测场景": counts[cid, "required"], "观察场景": counts[cid, "observation"],
                           "受阻场景": counts[cid, "unsupported"]})
    require(len(result) == len(definitions), "存在未归类或重复计数的用例")
    return result


def plan(runner, path, *flags):
    cmd = [runner, "plan", "--dry-run", "--run-file", path, *flags]
    return json.loads(subprocess.check_output(cmd, cwd=ROOT))


def selected(plan):
    return [t for t in plan["Items"] if t["Applicability"] != "SKIP"]


def cache_kind(binding):
    isolated, shared = bool(binding.get("isolated_pools")), bool(binding.get("borrowed_groups"))
    require(not (isolated and shared), "混合缓存归属需要逐角色评审")
    require(isolated == bool(binding.get("cache_members")), "独立缓存池与实际成员计划不对应")
    return CACHE[2 if isolated else int(shared)]


def group_bindings(batch):
    index = {}
    for binding in batch.get("resource_preview", {}).get("bindings", []):
        for group in binding["groups"]:
            require(group not in index, f"重复资源绑定 {group}")
            index[group] = binding
    return index


def resource(bindings, group):
    b = bindings.get(group, {})
    require(b.get("clients") and b.get("mode") == "managed", f"需核实管理边界 {group}")
    return cache_kind(b), len(b["clients"])


def check_sequence(sequence, resources, expected, dual_owned):
    summary = sequence["dry_run"]
    counts = tuple(summary[k] for k in ("selected_cases", "unique_scenarios", "selected_tasks",
                                       "batches", "estimated_initial_managed_mounts", "unmet_required_selections"))
    require(counts == expected, f"评审基线变化，请核对 {counts}")
    split, pairs, groups = Counter(), Counter(), []
    for i, row in enumerate(sequence["batches"]):
        p = row["plan"]
        require(row["environment"] == ENV and p["jobs"] == (2 if i < 2 else 1), "环境或并发设置已变化")
        bindings = group_bindings(p)
        group = []
        for t in selected(p):
            sid = t["scenario_id"]
            kind, clients = resource(bindings, t["GroupID"])
            require(resources.get(sid) == (kind, clients), f"资源归属或客户端数发生变化 {sid}")
            require((kind == CACHE[2]) == (i >= 2), "缓存专项和通用冒烟的独立成员归属已变化")
            split[kind] += 1
            if kind == CACHE[2] and clients == 2:
                pairs[sid] += 1
            group.append(sid)
        groups.append(group)
    require([split[k] for k in CACHE] == [10, 6, counts[1]-16] and len(pairs) == dual_owned,
            f"需复查借用与独立资源 {split}，双端独立 {len(pairs)}")
    print(f"40 环境组合预演，{counts[0]} 个用例、{counts[1]} 个场景、{counts[3]} 个批次、"
          f"{counts[4]} 次初始挂载，{dict(split)}，双端独立 {len(pairs)}")
    return groups


def collect(runner, modules):
    full = plan(runner, "configs/runs/full.yaml", "--environment", ENV)
    general = plan(runner, "configs/runs/smoke.yaml", "--environment", ENV, "--strict-coverage")
    combined = plan(runner, COMBO, "--strict-coverage")
    extended = plan(runner, EXTENDED, "--strict-coverage")
    coverage = rows(SCENARIOS / "coverage.csv")
    by_key = {r["Case"] + "@" + r["Profile"]: r for r in coverage}
    by_id = {r["scenario_id"]: r for r in coverage}
    require(len(by_key) == len(by_id) == len(coverage) == full["unique_scenarios"],
            "Case、Profile 或场景身份有歧义，请先检查 coverage.csv")
    picks = {}
    for m in modules:
        keys = m["默认抽样"].split()
        require(len(keys) == len(set(keys)), f"重复抽样 {m['模块标识']}")
        for key in keys:
            require(key in by_key, f"抽样不存在 {key}")
            require(by_key[key]["设计编号"] in m["归属设计组"].split(), f"抽样归属不一致 {key}")
            picks.setdefault(by_key[key]["scenario_id"], []).append(m["模块标识"])
    smoke = {t["scenario_id"] for t in selected(general)}
    require(smoke == {k for k, r in by_id.items() if r["smoke"] == "是"}, "通用冒烟已变化")
    for sid in smoke:
        picks.setdefault(sid, []).insert(0, "smoke")
    tail = extended["batches"][3:]
    require(tuple(b["suite"] for b in tail) == EXTRAS, "扩展套件来源已变化")
    for row in tail:
        for t in selected(row["plan"]):
            sid = t["scenario_id"]
            require(sid not in picks, f"扩展项与默认范围或其他专项重复 {sid}")
            picks[sid] = [row["suite"]]

    # Freeze only the routing information. Runtime still loads the original suites.
    routes = {}
    for row in combined["batches"]:
        for t in selected(row["plan"]):
            routes[t["scenario_id"]] = (row["config"], row["suite"])
    resources = {}
    cto_modes = {}
    for batch in full["batches"]:
        bindings = group_bindings(batch)
        for t in batch["tasks"]:
            sid = t["scenario_id"]
            require(sid in by_id and (t["case"], t["profile"], t["disposition"]) ==
                    tuple(by_id[sid][k] for k in ("Case", "Profile", "计划分类")),
                    f"全量清单与 coverage.csv 不符 {sid}")
            if (t["disposition"] == "required" and not batch.get("controller")
                    and not any(batch.get(k) for k in ("requires_process_fault", "privileged_disk_fixture",
                                                       "requires_filesystem_control"))):
                if sid not in routes and batch.get("cto_mode"):
                    cto_modes[sid] = batch["cto_mode"]
                routes.setdefault(sid, (str(Path(batch["config"]).relative_to(ROOT)), batch["suite"]))
            if sid not in picks:
                continue
            require(t["disposition"] == "required" and not batch.get("controller") and not any(batch.get(flag) for flag in
                    ("requires_process_fault", "privileged_disk_fixture", "requires_filesystem_control")),
                    f"默认范围包含非断言、受阻或需授权场景 {sid}")
            res = resource(bindings, t["group"])
            require(resources.setdefault(sid, res) == res, f"资源归属不一致 {sid}")
    require(resources.keys() == picks.keys(), "有抽样未出现在当前全量计划")

    ids = check_sequence(combined, resources, (15, 20, 20, 9, 14, 0), 0)
    cache = {sid for sid, names in picks.items()
             if "distributed-cache" in names and resources[sid][0] == CACHE[2]}
    require([len(group) for group in ids] == [4, 12, 4] and
            set(ids[0] + ids[1]) == smoke and set(ids[2]) == cache and not smoke & cache,
            "顺序组合与通用冒烟或独立缓存抽样不一致")
    for sid in cache:
        picks[sid].append("joint")
    more = check_sequence(extended, resources, (21, 29, 29, 18, 27, 0), 4)
    require(more[:3] == ids and [len(group) for group in more[3:]] == [1, 7, 1],
            "扩展组合应保留基础三段并追加独立节点与双端验证")
    records = []
    for sid, r in by_id.items():
        if sid in picks:
            kind, clients = resources[sid]
            records.append(dict(group=r["设计编号"], case=r["Case"], profile=r["Profile"],
                                cache=kind, clients=clients, sources=picks[sid]))
    definitions = json.loads(subprocess.check_output([runner, "cases", "list", "--format", "json"], cwd=ROOT))
    # External chaos is visible in cases list but has no ordinary module route.
    definitions = [d for d in definitions if d["category"] != "fault"]
    selections = []
    for sid, (config, suite) in routes.items():
        r = by_id[sid]
        selections.append(dict(config=config, suite=suite, profile=r["Profile"], case=r["Case"],
                               **({"cto_mode": cto_modes[sid]} if sid in cto_modes else {}),
                               smoke=sid in smoke, sample=any(s not in (*EXTRAS, "joint", "smoke")
                                                             for s in picks.get(sid, []))))
    require(all(sid in routes for sid in picks), "开发抽样缺少可用的非故障路由")
    tags = {d["id"]: [t for t in d.get("tags", []) if t in ("concurrency", "exception")]
            for d in definitions}
    return records, case_catalog(modules, definitions, coverage), selections, tags, definitions, coverage, full


def compare_routes(label, expected, actual):
    # Count as well as compare identities: a duplicate must not hide a lost profile.
    missing = Counter(expected)
    extra = Counter(actual)
    if missing != extra:
        raise ValueError(f"{label} 路由不一致，缺少 {list((missing-extra).elements())}，"
                         f"多出 {list((extra-missing).elements())}")


def check_runtime_routes(runner, registry, selections, coverage):
    """Verify the compiled selector, independently of the generated files on disk."""
    def query(command, *flags):
        cmd = [runner, "devtest", command, "--environment", ENV, "--managed", *flags]
        p = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True)
        require(p.returncode == 0, f"开发自测离线检查失败 {flags}: {p.stderr[-1000:]}")
        return json.loads(p.stdout)

    def check_plan(label, routes, *flags):
        result = query("plan", "--dry-run", *flags)
        required = result["request_coverage"]["required"]
        expected = [(r["case"], r["profile"], identities[r["case"], r["profile"]],
                     r["config"], r["suite"]) for r in routes]
        compare_routes(label + " 请求", [row[:3] for row in expected],
                       [(r["case"], r["profile"], r["scenario"]) for r in required])
        actual = [(item["CaseID"], item["environment_profile"], item["scenario_id"],
                   batch["config"], batch["suite"])
                  for batch in result["batches"] for item in selected(batch["plan"])]
        compare_routes(label + " 计划", expected, actual)

    identities = {(r["Case"], r["Profile"]): r["scenario_id"] for r in coverage}
    available = {r["case"] for r in selections}
    rows = query("cases", "--format", "json")["cases"]
    expected = [(m["id"], cid, "READY" if cid in available else "BLOCKED")
                for m in registry for cid in m["cases"]]
    compare_routes("按环境发现用例", expected,
                   [(r["module"], r["case"], r["status"]) for r in rows])
    for r in rows:
        require(r["status"] != "BLOCKED" or r.get("reason"), f"缺少受阻原因 {r['case']}")

    for module in registry:
        name = module["id"]
        routes = [r for r in selections if r["case"] in module["cases"]]
        if not routes:
            continue
        ids = sorted({r["case"] for r in routes})
        check_plan(name + " 指定用例", routes, "--module", name,
                   *(arg for cid in ids for arg in ("--case", cid)))
        samples = [r for r in routes if r["sample"]]
        if samples:
            check_plan(name + " 默认抽样", samples, "--module", name)
    check_plan("通用冒烟", [r for r in selections if r["smoke"]], "--smoke")
    print(f"已核对编译后入口，{len(rows)} 个用例，{len(available)} 个可点选，"
          f"{len(rows)-len(available)} 个受阻，{len(selections)} 条场景路由")


def feature_routes(policies, cases, selections, full):
    """Annotate only reviewed ordinary routes. Keep excluded scenarios for explanations."""
    owner = {row["Case"]: row["模块标识"] for row in cases}
    ordinary = {(r["case"], r["profile"]): r for r in selections}
    for row in policies:
        for item in row["快测候选"].split():
            rank, ref = item.split(":", 1)
            key = tuple(ref.split("@"))
            require(key in ordinary and rank in ("1", "2", "3", "4")
                    and owner[key[0]] == row["模块标识"] and "quick" not in ordinary[key],
                    f"快测候选重复、归属错误或非常规路由 {item}")
            ordinary[key]["quick"] = int(rank)
    excluded = {}
    for batch in full["batches"]:
        bindings = group_bindings(batch)
        for t in batch["tasks"]:
            key = (t["case"], t["profile"])
            if key in ordinary:
                if bindings[t["group"]].get("isolated_pools"):
                    ordinary[key]["isolated"] = True
                continue
            reasons = [t["disposition"]] if t["disposition"] != "required" else []
            for field, flag in (("requires_process_fault", "--allow-process-fault"),
                                ("privileged_disk_fixture", "--allow-disk-fixture"),
                                ("requires_filesystem_control", "--allow-filesystem-control"),
                                ("controller", "node-local")):
                if batch.get(field):
                    reasons.append(flag)
            source = str(Path(batch["config"]).relative_to(ROOT)) + "#" + batch["suite"]
            excluded.setdefault(key, dict(case=key[0], profile=key[1], source=source,
                                          reason=" ".join(reasons) or "dedicated"))
    require(len(ordinary) + len(excluded) == full["unique_scenarios"], "功能场景数量不符")
    return list(excluded.values())


def feature_index(cases, definitions, coverage, selections, excluded):
    """Project reviewed Case metadata and all formal pairings, including blocked routes."""
    dictionary = read_yaml(ROOT / "internal/cases/features.yaml")["features"]
    owners = {r["Case"]: r["模块标识"] for r in cases}
    tags = {d["id"]: d.get("features", []) for d in definitions}
    ordinary = {(r["case"], r["profile"]): r for r in selections}
    other = {(r["case"], r["profile"]): r for r in excluded}
    require({f for fs in tags.values() for f in fs} == set(dictionary),
            "功能词典与 Runner 不一致，检查引用并重新编译")
    lines = ["# 功能、用例与挂载组合", "",
             "由 `tools/check_dev_modules.py --write` 生成。统计 40 全量清单的去重场景。一个用例可以属于多个功能，各行不能相加。"
             "快测候选需继续匹配环境，同一功能默认只选一个可用候选。详见[选测说明](../dev-selftest.md#按功能选测)。", "",
             "| 功能 | 名称 | 用例 | 场景 | 常规 | 快测候选 |", "|---|---|---:|---:|---:|---:|"]
    details = []
    for key, spec in sorted(dictionary.items()):
        ids = {cid for cid, features in tags.items() if key in features}
        matched = [row for row in coverage if row["Case"] in ids]
        normal = quick = 0
        details.extend(["", f"## {key}", "", spec["name"] + "。 " + spec["description"] + "。", "",
                        "| 主模块 | 用例 | 挂载组合 | 选测范围 |", "|---|---|---|---|"])
        for row in sorted(matched, key=lambda r: (r["Case"], r["Profile"])):
            cid, profile = pair = row["Case"], row["Profile"]
            if pair in ordinary:
                normal += 1
                rank = ordinary[pair].get("quick")
                quick += int(bool(rank))
                scope = f"快测候选 {rank}" if rank else "常规"
            else:
                scope = "专项或受限 " + other[pair]["reason"]
            details.append(f'| {owners[cid]} | [`{cid}`](../../{row["用例定义"]}) | `{profile}` | {scope} |')
        lines.append(f'| [{key}](#{key}) | {spec["name"]} | {len(ids)} | {len(matched)} | {normal} | {quick} |')
    return "\n".join(lines + details) + "\n"


def suite_overview(topics):
    """Keep the root README overview in sync with the Suite guide."""
    directories = {p.name for p in (ROOT / "configs/suites").glob("*/") if p.is_dir()}
    require(directories == {t["id"] for t in topics}, "Suite 目录和导航分类不一致")
    text = (ROOT / "README.md").read_text()
    start, end = "<!-- suite-tree:start -->", "<!-- suite-tree:end -->"
    require(text.count(start) == text.count(end) == 1 and text.index(start) < text.index(end),
            "README 的 Suite 目录树标记异常")
    lines = ["```text", "configs/suites/"]
    for i, topic in enumerate(topics):
        branch = "└── " if i == len(topics) - 1 else "├── "
        lines.append(branch + (topic["id"] + "/").ljust(17) + topic["name"])
    lines.append("```")
    return text.split(start)[0] + start + "\n" + "\n".join(lines) + "\n" + end + text.split(end)[1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--runner", type=Path, default=ROOT / "bin/dingofs-test-runner")
    parser.add_argument("--source-root", type=Path, help="可选，检查本地 DingoFS 源码路径")
    parser.add_argument("--write", action="store_true", help="生成模块注册表、归属明细、Suite 索引及交互页")
    args = parser.parse_args()
    modules, rules, aliases = load_maps(args.source_root)
    check_topologies(ROOT / "configs")
    items, cases, selections, tags, definitions, coverage, full = collect(args.runner.resolve(), modules)
    matches = json.loads(subprocess.check_output(
        [args.runner.resolve(), "suites", "find", "--all", "--format", "json"], cwd=ROOT))
    suites = json.loads(subprocess.check_output(
        [args.runner.resolve(), "suites", "list", "--format", "json"], cwd=ROOT))
    topics = suite_topics(suites, matches, cases, coverage)
    template = (ROOT / "tools/suite-topics.html.tmpl").read_text()
    topic_data = json.dumps(topics, ensure_ascii=False, separators=(",", ":")).replace("<", r"\u003c")
    index = build_index(modules, cases, coverage, matches, selections)
    defaults = [t for t in items if t["sources"][0] not in EXTRAS]
    domains = Counter(t["group"][0] for t in defaults)
    print(f"冒烟与全部默认抽样，共 {len({t['case'] for t in defaults})} 个用例、{len(defaults)} 个场景、"
          f"{len({t['group'] for t in defaults})} 个设计组，按主目标 {dict(domains)}")
    print(f"注册用例 {len(cases)}，功能域分布 {dict(Counter(c['功能域'] for c in cases))}")
    for m in modules:
        name = m["模块标识"]
        count = sum(name in t["sources"] for t in items)
        total = sum(name in t["sources"] or "smoke" in t["sources"] for t in items)
        print(f"{name:<20} 默认 {count}，加通用冒烟 {total}" if count else f"{name:<20} 待专项验收")
    catalog_path = DESIGN / "case-modules.csv"
    scope_dir = ROOT / "internal/testscope"
    pending = json.loads((scope_dir / "pending.json").read_text())
    owners = {m["模块标识"] for m in modules}
    seen = set()
    for entry in pending:
        key = entry["id"]
        require(key and key not in seen | owners and entry["module"] in owners
                and entry["status"] == "planned", f"无效预留入口 {key}")
        seen.add(key)
    registry = [dict(domain=m["功能域"], name=m["测试模块"], id=m["模块标识"],
                     cases=[r["Case"] for r in cases if r["模块标识"] == m["模块标识"]])
                for m in modules]
    registry_path = scope_dir / "catalog.json"
    special = [dict(id=f.parent.name, **read_yaml(f))
               for f in sorted((ROOT / "configs/specials").glob("*/index.yaml"))]
    require({s["id"] for s in special} == {"fault", "performance", "stability", "scale"}
            and len(special) == 4 and all(s["status"] == ("available" if s["id"] in {"fault", "scale", "stability"} else "planned")
                                          for s in special), "专项入口异常")
    excluded = feature_routes(rows(DESIGN / "module-policy.csv"), cases, selections, full)
    registry_data = json.dumps(dict(modules=registry, selections=selections, aliases=aliases, excluded=excluded), ensure_ascii=False, indent=2) + "\n"
    payload = json.dumps(dict(tags=tags, special=special, pending=pending, cases=cases, modules=modules, rules=rules, items=items), ensure_ascii=False,
                         separators=(",", ":")).replace("<", r"\u003c")
    path = DESIGN / "preview.html"
    page = path.read_text()
    start = '<script type="application/json" id="catalog">'
    require(page.count(start) == 1, "预览页数据标记缺失或重复")
    prefix, data = page.split(start)
    _, end, suffix = data.partition("</script>")
    require(end, "预览页脚本未闭合")
    refreshed = prefix + start + payload + end + suffix
    generated = ROOT / "docs/generated"
    outputs = {
        ROOT / "README.md": suite_overview(topics[0]),
        registry_path: registry_data,
        generated / "feature-index.md": feature_index(cases, definitions, coverage, selections, excluded),
        scope_dir / "special.json": json.dumps(special, ensure_ascii=False, indent=2) + "\n",
        catalog_path: "\ufeff" + csv_text(cases),
        DESIGN / "modules.csv": csv_text(modules),
        path: refreshed,
        generated / "suite-topics.html": template.replace("@@DATA@@", topic_data),
        generated / "module-index.md": index,
        generated / "module-index.html": interactive_index(registry, definitions, coverage, selections),
    }
    for dest, content in outputs.items():
        if args.write:
            dest.write_text(content)
        else:
            require(dest.exists() and dest.read_text() == content, f"{dest} 已过期，请复核后用 --write 生成")
    if not args.write:
        check_runtime_routes(args.runner.resolve(), registry, selections, coverage)


def interactive_index(registry, definitions, coverage, selections):
    definitions = {d["id"]: d for d in definitions}
    samples = {(r["case"], r["profile"]) for r in selections if r["sample"]}
    cases = {}
    levels = {"required": "必测", "observation": "观察", "unsupported": "受阻"}
    for row in coverage:
        key = row["Case"]
        d = definitions[key]
        if key not in cases:
            steps = [[s.get("operation", s.get("id")), s.get("description", ""),
                      list(s.get("expectations", {}).values())] for s in d["steps"]]
            cases[key] = dict(n=d["name"], d=d.get("description", ""), t=d.get("tags", []),
                              file=row["用例定义"], steps=steps, rows=[])
        cases[key]["rows"].append(dict(
            p=row["Profile"], level=levels[row["计划分类"]], routes=row["full套件来源"].split(),
            sample=(key, row["Profile"]) in samples, id=row["scenario_id"],
            runs=[k for k in ("smoke", "regular", "release") if row[k] == "是"]))
    payload = json.dumps([registry, cases], ensure_ascii=False, separators=(",", ":")).replace("<", r"\u003c")
    template = (ROOT / "tools/module-index.html.tmpl").read_text()
    return (template.replace("@@CASES@@", str(len(cases))).replace("@@SCENARIOS@@", str(len(coverage)))
            .replace("@@MODULES@@", str(len(registry))).replace("@@DATA@@", payload))


if __name__ == "__main__":
    main()
