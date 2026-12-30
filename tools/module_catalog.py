"""Build business ownership and navigation from the repository's reviewed inputs."""
from collections import defaultdict
from pathlib import Path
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


def check_topologies(config):
    """Every public name has one owner, including historical aliases."""
    owners = {}
    for path in sorted((config / "profiles/topologies").glob("*.yaml")):
        doc = read_yaml(path)
        profiles = doc["environment_profiles"]
        aliases = doc.get("aliases", {})
        for name in [*profiles, *aliases]:
            if name in owners:
                raise ValueError(f"同名 Profile {name} ({path}, {owners[name]})")
            owners[name] = path
        for name, target in aliases.items():
            check(target in profiles, f"无效 Profile 别名 {name} -> {target} ({path})")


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


def suite_topics(suites, matches, cases, coverage):
    """Resolve navigation against complete Suite selections, including control cases."""
    from pathlib import PurePosixPath

    def label(row):
        path = PurePosixPath(row["config"]).relative_to("configs/suites")
        return f'{path.with_suffix("")}#{row["suite"]}'

    files = {r["Case"]: r["用例定义"] for r in coverage}
    names = {r["Case"]: r["名称"] for r in cases}
    available = {label(s): s for s in suites}
    grouped = defaultdict(list)
    for m in matches:
        grouped[label(m)].append([m["case"], names[m["case"]], files[m["case"]],
                                  m["profile"], m["runs"] or []])

    def resolve(key, title):
        check(key in available, f"Suite 导航重复或引用失效 {key}")
        s = available.pop(key)
        check(len(grouped[key]) == s["tasks"], f"Suite 展开数量不符 {key}")
        return dict(title=title, key=key, config=s["config"], env=s["environment"],
                    permissions=s.get("permissions", []), resources=s.get("resources", []),
                    observations=s["observations"], unsupported=s["unsupported"], rows=grouped[key])

    guide = (Path(__file__).resolve().parents[1] / "configs/suites/README.md").read_text()
    table = guide.partition("<!-- suite-topics:start -->")[2].partition("<!-- suite-topics:end -->")[0]
    titles = {}
    for row in table.splitlines():
        if row.startswith("| ["):
            key, title, goal, _ = (v.strip() for v in row.strip("|").split("|"))
            match = re.fullmatch(r"\[([a-z-]+)\]\(\1/\)", key)
            check(match and match[1] not in titles and title and goal, f"无效的 Suite 分类行 {row}")
            titles[match[1]] = (title, goal)
    topics = defaultdict(list)
    subsets = []
    for suite in suites:
        key = label(suite)
        topic = suite.get("topic")
        if topic:
            topics[topic].append(resolve(key, suite["goal"]))
        else:
            subsets.append(resolve(key, suite["suite"]))
    check(topics, "未找到测试目标，请检查 configs/suites 目录并重新构建 runner")
    check(set(topics) <= titles.keys(), f"Suite 分类表缺少 {topics.keys() - titles.keys()}")
    result = [dict(id=k, name=name, goal=goal, suites=topics[k])
              for k, (name, goal) in titles.items() if k in topics]
    return result, subsets
