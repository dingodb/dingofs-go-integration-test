"""Build business ownership and navigation from the repository's reviewed inputs."""
from collections import defaultdict
import csv
import io
import re
import yaml


class UniqueLoader(yaml.SafeLoader):
    def construct_mapping(self, node, deep=False):
        result = super().construct_mapping(node, deep)
        if len(result) != len(node.value):
            raise ValueError(f"重复 YAML 键，第 {node.start_mark.line + 1} 行附近")
        return result


def read_yaml(path):
    try:
        return yaml.load(path.read_text(), Loader=UniqueLoader)
    except (ValueError, yaml.YAMLError) as ex:
        raise ValueError(f"{path} 解析失败，{ex}") from ex


def check(ok, message):
    if not ok:
        raise ValueError(message)


def csv_text(records):
    out = io.StringIO()
    writer = csv.DictWriter(out, fieldnames=list(records[0]), lineterminator="\n")
    writer.writeheader()
    writer.writerows(records)
    return out.getvalue()


def ownership(path, policies):
    doc = read_yaml(path)
    check(set(doc) == {"version", "domains"} and doc["version"] == 1, "模块清单版本错误")
    rules = {row["模块标识"]: row for row in policies}
    check(len(policies) == len(rules), "重复的抽样策略")
    aliases, modules = {}, []
    for alias, domain in doc["domains"].items():
        check(re.fullmatch("[a-z][a-z0-9-]*", alias) and set(domain) == {"name", "modules"}
              and domain["modules"] and domain["name"] and domain["name"] not in aliases.values(),
              f"功能域无效 {alias}")
        aliases[alias] = domain["name"]
        for key, module in domain["modules"].items():
            check(re.fullmatch("[a-z][a-z0-9-]*", key) and key in rules and
                  set(module) == {"name", "design_groups"} and module["name"],
                  f"重复模块、字段无效或缺少抽样策略 {key}")
            groups = module["design_groups"]
            check(isinstance(groups, list) and groups and all(isinstance(g, str) for g in groups),
                  f"设计组无效 {key}")
            rule = rules.pop(key)
            modules.append({"功能域": domain["name"], "测试模块": module["name"], "模块标识": key,
                            "基线用例数": rule["基线用例数"], "新增用例": rule["新增用例"],
                            "归属设计组": " ".join(groups), "默认抽样": rule["默认抽样"],
                            "验收重点": rule["验收重点"], "按风险追加": rule["按风险追加"]})
    check(not rules, f"未知模块的抽样策略 {list(rules)}")
    return modules, aliases


def publication_matrix(config):
    """Project the shared profiles without widening any existing profiles: all suite."""
    root = config / "profiles/topologies"
    dest = root / "publication.yaml"
    shared = {}
    paths = [*root.glob("*.yaml"), *(config / "suites/managed").glob("*/*.yaml")]
    for path in sorted(paths):
        if path == dest:
            continue
        for name, spec in read_yaml(path).get("environment_profiles", {}).items():
            check(shared.setdefault(name, spec) == spec, f"同名 Profile 内容不同 {name} ({path})")
    # Only this topology is local to the publication suite.
    local = "dual.no-cache.stage-off-reader-fuse-metadata-off"
    check(local not in shared, f"重复专用 Profile {local}")
    shared[local] = {"clients": {"client1": {"profile": "no-cache-stage-off"},
                                 "client2": {"profile": "fuse-metadata-off"}}}
    # Keep original profile order for stable batch scheduling.
    order = ["single.no-cache.stage-off", "dual.no-cache.stage-off", local,
             "dual.local-read.stage-off", "dual.local-read.stage-on", "dual.local-writeback.all-suffixes",
             "dual.shared-remote.fill-on-write", "dual.layered-cache", "triple.no-cache.stage-off"]
    check(all(k in shared for k in order), "缺少目录发布测试所需的公共拓扑")
    text = "# 目录发布、同名重建与清单首读。由 tools/check_dev_modules.py 生成。\n"
    text += yaml.safe_dump({"version": 1, "environment_profiles": {k: shared[k] for k in order}},
                           default_flow_style=None, sort_keys=False, width=110)
    return dest, text


def build_index(modules, cases, coverage, matches, selections):
    files = {c["Case"]: c["用例定义"] for c in coverage}
    by_case = defaultdict(list)
    for match in matches:
        by_case[match["case"]].append(match)
    check(set(by_case) == {c["Case"] for c in cases}, "正式套件和模块用例不一致")
    by_key = {(r["Case"], r["Profile"]): r for r in coverage}
    sample = {(r["case"], r["profile"], r["config"], r["suite"]) for r in selections if r["sample"]}
    planned = {(c["Case"], c["Profile"], route) for c in coverage for route in c["full套件来源"].split()}
    mapped = {(v["case"], v["profile"], v["config"] + "#" + v["suite"]) for v in matches if "full" in (v["runs"] or [])}
    check(planned == mapped, f"Full 入口与模块索引不一致 {planned ^ mapped}")
    lines = ["# DingoFS 业务模块与测试场景索引", "",
             "由 `tools/check_dev_modules.py --write` 生成。[交互查询](module-index.html) · [执行权限与资源](suite-index.md) · [模块配置](../../configs/modules.yaml)", "",
             f"共 {len(modules)} 个模块、{len(cases)} 个用例。40 环境 Full 包含 {len(coverage)} 个唯一场景。"
             f"下表按正式 Suite 展开 {len(matches)} 个实例，包含 16 环境及重复入口。默认列仅标记模块日常抽样的实际入口。", "",
             "| 功能域 | 模块 | 标识 | 用例 | 默认场景 | Full 必测 / 观察 / 受阻 |", "|---|---|---|---:|---:|---|"]
    for m in modules:
        key = m["模块标识"]
        owned = [c for c in cases if c["模块标识"] == key]
        counts = " / ".join(str(sum(c[k] for c in owned)) for k in ("必测场景", "观察场景", "受阻场景"))
        lines.append(f'| {m["功能域"]} | [{m["测试模块"]}](#{key}) | `{key}` | {len(owned)} | {len(m["默认抽样"].split())} | {counts} |')
    levels = {"required": "必测", "observation": "观察", "unsupported": "受阻"}
    for m in modules:
        key = m["模块标识"]
        lines += ["", f"## {key}", "", m["测试模块"] + " · " + m["验收重点"], "",
                  f'查询命令 `./bin/dingofs-test-runner suites find --module {key}`', "",
                  "| 用例与定义 | Suite 入口 | Profile | 默认 | Full | Run |", "|---|---|---|---|---|---|"]
        for case in cases:
            if case["模块标识"] != key:
                continue
            cid = case["Case"]
            for v in by_case[cid]:
                file, suite, profile = v["config"], v["suite"], v["profile"]
                default = "是" if (cid, profile, file, suite) in sample else "—"
                row = by_key.get((cid, profile)) if "full" in (v["runs"] or []) else None
                level = levels[row["计划分类"]] if row else "—"
                runs = ", ".join(v["runs"] or []) or "—"
                label = file.removeprefix("configs/suites/") + "#" + suite
                lines.append(f'| [`{cid}`](../../{files[cid]}) {case["名称"]} | [{label}](../../{file}) | `{profile}` | {default} | {level} | {runs} |')
    return "\n".join(lines) + "\n"
