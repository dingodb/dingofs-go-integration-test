"""Offline inventory of legacy fault definitions and their external scene references.

Only read case and Plan YAML. Never load inventories, import the chaos tool,
contact a host, or infer permission to run from a successful name match.
"""
import argparse
from collections import Counter
from pathlib import Path

import yaml

from module_catalog import check, csv_text


def native_workloads(root):
    # The metadata suite also selects historical definitions and some
    # data-integrity cases. Only add native managed-client workloads once.
    suites = root / "configs/specials/fault/suites"
    ids = list(yaml.safe_load((suites / "data-integrity.yaml").read_text())["cases"])
    for cid in yaml.safe_load((suites / "metadata.yaml").read_text())["cases"]:
        if cid in ids:
            continue
        path = root / "internal/cases/definitions/fault" / (cid.lower() + ".yaml")
        params = yaml.safe_load(path.read_text())["parameters"]
        if not params.get("source") and params.get("plan_file") == "config/plans/dingofs/managed_client.yaml":
            ids.append(cid)
    return ids


def inventory(legacy, tool):
    base = legacy / "testcases/fault_test_cases/external_chaos"
    plans = (tool / "config/plans").resolve(strict=True)
    cases = {}
    scenes = {}
    for source in sorted(base.rglob("*.yaml")):
        # Legacy cases use YAML merge keys with explicit per-step overrides.
        case = yaml.safe_load(source.read_text(encoding="utf-8"))
        cid = case["case_id"]
        check(cid and cid not in cases, f"{source} 用例编号为空或重复")
        check(case["requires_external_chaos"] is True and case["required_environment_contract"],
              f"{cid} 缺少外部故障声明或环境契约")
        refs = []
        for step in case["steps"]:
            params = step.get("parameter") or {}
            if "plan_file" not in params:
                continue
            plan, name = params["plan_file"], params["scene_name"]
            path = (tool / plan).resolve(strict=True)
            check(plans in path.parents, f"{cid} Plan 越过 config/plans 边界")
            if path not in scenes:
                doc = yaml.safe_load(path.read_text(encoding="utf-8"))
                scenes[path] = Counter(s["scene"]["name"] for s in doc["plan"])
            check(scenes[path][name] == 1, f"{cid} 缺失或重复的 Scene {plan}#{name}")
            ref = plan + "#" + name
            if ref not in refs:
                refs.append(ref)
        profile = case.get("external_fault_mode") == "configuration_profile"
        check(bool(refs) != profile, f"{cid} 配置类声明和 Plan 引用不符")
        cases[cid] = dict(
            分类=source.parent.name, Case=cid, 名称=case.get("case_name_cn") or case["case_name"],
            环境契约=case["required_environment_contract"], 指定环境=case.get("required_environment", ""),
            兼容环境=" ".join(case.get("compatible_environments", [])),
            文件系统配置=case["filesystem_profile"], 故障配置=case["chaos_profile"],
            原用例仅手工=case.get("manual_execution_only", ""),
            原用例允许真实执行=case.get("real_execution_enabled", ""),
            变更缓存=case.get("cache_mutating", ""),
            静态检查="配置异常" if profile else "引用存在",
            Plan及Scene=" | ".join(refs), 来源=source.relative_to(legacy).as_posix())
    # Native definitions own these workloads, including migrated legacy IDs.
    root = Path(__file__).resolve().parents[1]
    for cid in native_workloads(root):
        path = root / "internal/cases/definitions/fault" / (cid.lower() + ".yaml")
        item = yaml.safe_load(path.read_text())
        params = item["parameters"]
        plan, scene = params["plan_file"], params["scene_name"]
        location = (tool / plan).resolve(strict=True)
        check(plans in location.parents and item["id"] == cid, f"invalid native case {cid}")
        records = yaml.safe_load(location.read_text())["plan"]
        check(sum(r["scene"]["name"] == scene for r in records) == 1, f"invalid scene {scene}")
        ref = plan + "#" + scene
        if cid in cases:
            check(cases[cid]["Plan及Scene"] == ref, f"changed scene {cid}")
        profile = "s3_fault" if "s3" in item["tags"] else "default"
        category = "s3" if profile == "s3_fault" else "metadata_dingostore"
        if scene == "managed_client_sigkill":
            category = "managed_client"
        cases[cid] = dict(
            分类=category, Case=cid, 名称=item["name"],
            环境契约=params["environment_contract"], 指定环境="", 兼容环境="",
            文件系统配置=profile, 故障配置=profile, 原用例仅手工="", 原用例允许真实执行="",
            变更缓存="", 静态检查="引用存在", Plan及Scene=ref, 来源=path.relative_to(root).as_posix())
    check(cases, f"{base} 未找到外部故障用例")
    return list(cases.values())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--legacy", required=True, type=Path)
    parser.add_argument("--chaos-tool", required=True, type=Path)
    parser.add_argument("--write", action="store_true", help="刷新仓库审计快照，默认只比对")
    opts = parser.parse_args()
    records = inventory(opts.legacy, opts.chaos_tool)
    data = csv_text(records).encode("utf-8-sig")
    target = Path(__file__).resolve().parents[1] / "docs/generated/external-chaos-inventory.csv"
    if opts.write:
        target.write_bytes(data)
    elif not target.exists() or target.read_bytes() != data:
        raise SystemExit("外部用例清单有变动，复核后用 --write 更新")
    print(len(records), "条外部故障定义", dict(Counter(r["静态检查"] for r in records)))


if __name__ == "__main__":
    main()
