"""Check the reviewed legacy inventory against current code, profiles and archived runs."""
import argparse
import collections
import csv
import hashlib
import json
from pathlib import Path
import subprocess

import yaml

ROOT = Path(__file__).resolve().parents[1]
REVIEW = ROOT / "docs/client-test-migration"
STATUS = ("已完整迁移", "已合并覆盖", "部分覆盖", "待补充", "转入专项", "确认废弃")


def rows(path):
    with path.open(encoding="utf-8-sig", newline="") as stream:
        return list(csv.DictReader(stream))


def index(items, key):
    result = {}
    for row in items:
        value = row[key]
        if not value or value in result:
            raise ValueError(f"{key} 为空或重复 {value}")
        result[value] = row
    return result


def check_reviews(originals, reviews, cases):
    if originals.keys() != reviews.keys():
        raise ValueError(f"复审清单有遗漏或多余 {originals.keys() ^ reviews.keys()}")
    for key, item in reviews.items():
        old = originals[key]
        for field, source in (("旧路径", "旧路径（相对 client_test_cases）"), ("主题", "主题"),
                              ("原优先级", "优先级"), ("原建议", "建议")):
            if item[field] != old[source]:
                raise ValueError(f"{key} 历史信息不符 {field}")
        ids = item["当前 Go Case"].split()
        status = item["复审状态"]
        if status not in STATUS or not item["复审依据或剩余差异"].strip():
            raise ValueError(f"{key} 缺复审结论")
        if (not ids and status in STATUS[:3]) or set(ids) - cases or len(ids) != len(set(ids)):
            raise ValueError(f"{key} 缺少或重复的正式用例 {ids}")
        if status in ("已完整迁移", "确认废弃") and not item.get("配对或退役依据", "").strip():
            raise ValueError(f"{key} 尚未登记新旧配对或退役证据")


def check_files(root, reviews):
    found = {str(p.relative_to(root)): p for p in root.rglob("*.y*ml")
             if p.is_file() and p.suffix in {".yaml", ".yml"}
             and not any(v == "common" or v.startswith(".") for v in p.relative_to(root).parts)}
    expected = index(reviews.values(), "旧路径")
    if found.keys() != expected.keys():
        raise ValueError(f"旧项目入口变化 {found.keys() ^ expected.keys()}")
    for path, file in found.items():
        raw = file.read_bytes()
        if (yaml.safe_load(raw)["case_id"] != expected[path]["旧用例 ID"] or
                hashlib.sha256(raw).hexdigest() != expected[path]["旧文件 SHA256"]):
            raise ValueError(f"请重新复审已变更的旧文件 {path}")


def check_catalog(runner, coverage, assertions):
    registry = json.loads(subprocess.check_output([runner, "cases", "audit"], cwd=ROOT))
    catalog = index(registry["cases"], "case_id")
    if catalog.keys() != assertions.keys() or set(catalog) != {r["Case"] for r in coverage}:
        raise ValueError("正式用例、断言或配置清单不一致")
    for row in coverage:
        name = row["Case"]
        case = catalog[name]
        path = ROOT / row["用例定义"]
        if (not row["Profile"] or not case["required_checks"] or
                len(case["required_checks"]) != int(assertions[name]["断言数"]) or
                case["required_checks"] != assertions[name]["检查ID"].split() or
                hashlib.sha256(path.read_bytes()).hexdigest() != case["definition_sha256"]):
            raise ValueError(f"定义、配置或断言变化 {name}")
    return catalog


def historical(reviews):
    runs = {(r["profile"], r["case"]): r["result"] for r in rows(REVIEW / "40-dingofs-results.csv")}
    records = {}
    for key, item in index(rows(ROOT / "tools/client_matrix/legacy.csv"), "legacy_id").items():
        if item["source"] != reviews[key]["旧路径"]:
            raise ValueError(f"历史专项路径不匹配 {key}")
        records[key] = {(item["profile"], name): runs[item["profile"], name]
                        for name in item["cases"].split()}
    return records


def workbook(path, originals, reviews, coverage, assertions, history):
    import xlsxwriter

    path.parent.mkdir(parents=True, exist_ok=True)
    with xlsxwriter.Workbook(path, {"strings_to_formulas": False, "strings_to_urls": False}) as book:
        heading = book.add_format({"bg_color": "#183653", "font_color": "white", "bold": True,
                                   "valign": "vcenter", "text_wrap": True})
        body = [book.add_format({"valign": "vcenter", "text_wrap": True, "bg_color": color})
                for color in ("#FFFFFF", "#EFF5FB")]
        colors = {"部分覆盖": "#FFEAC5", "待补充": "#FFD9D4", "已合并覆盖": "#D3F4E6",
                  "转入专项": "#DDE5FA", "FAIL": "#FFD9D4", "PASS": "#D3F4E6"}
        marks = {k: book.add_format({"bg_color": v, "valign": "vcenter"}) for k, v in colors.items()}

        def sheet(name, headings, widths, data, height=64):
            tab = book.add_worksheet(name)
            tab.freeze_panes(1, 2)
            tab.hide_gridlines(2)
            tab.set_zoom(85)
            tab.set_row(0, 31)
            for col, (title, width) in enumerate(zip(headings, widths, strict=True)):
                tab.set_column(col, col, width)
                tab.write(0, col, title, heading)
            count = 0
            for count, record in enumerate(data, 1):
                tab.set_row(count, height)
                for col, value in enumerate(record):
                    tab.write(count, col, value, marks.get(value, body[count % 2]))
            tab.autofilter(0, 0, count, len(widths) - 1)

        summary = collections.Counter(r["复审状态"] for r in reviews.values())
        meanings = ["待同版新旧配对验收", "核心判据有正式入口，原参数和退役仍需核对",
                    "保留未覆盖的时序、配置或工具条件", "按独立风险设计，优先保留历史失败样本",
                    "保留专用环境、工具或规模，不自动视为通过", "须另有退役证据"]
        sheet("复审口径", ["结论", "旧入口数", "判定边界"], [22, 15, 76],
              [(s, summary[s], note) for s, note in zip(STATUS, meanings)], 36)
        links = collections.defaultdict(list)
        details = []
        for key, item in reviews.items():
            old = originals[key]
            for case in item["当前 Go Case"].split():
                links[case].append(key)
            past = "\n".join(f"{p}/{n} {s}" for (p, n), s in history.get(key, {}).items())
            details.append([key, item["复审状态"], item["原优先级"], item["原建议"], item["主题"],
                            old["旧用例名"], item["当前 Go Case"].replace(" ", "\n"),
                            item["复审依据或剩余差异"], past, old["取舍与验收要点"], item["旧路径"]])
        sheet("旧入口", ["旧 ID", "复审状态", "原优先级", "原建议", "主题", "旧名称", "Go 用例",
                       "现状与差异", "历史专项记录", "历史验收提示", "相对路径"],
              [42, 16, 12, 13, 22, 39, 47, 55, 38, 58, 56], details, 95)
        sheet("正式配置", ["Case", "Profile", "设计", "发布分类", "日常", "来源执行数", "套件", "定义"],
              [47, 48, 10, 15, 10, 13, 54, 65],
              ([r[k] for k in ("Case", "Profile", "设计编号", "计划分类", "regular", "full执行次数",
                                "full套件来源", "用例定义")] for r in coverage), 42)
        sheet("正式断言", ["Case", "名称", "检查数", "验证目标", "检查项", "关联旧 ID", "反例测试"],
              [47, 32, 11, 65, 74, 49, 45],
              ([k, r["名称"], r["断言数"], r["验证目标"], r["检查ID"], "\n".join(links[k]),
                r["已关联反例测试"]] for k, r in assertions.items()), 102)
        for name, filename in [("实机记录", "validation-40.csv"), ("五代首开", "first-open-40.csv")]:
            source = REVIEW / filename
            if source.exists():
                items = rows(source)
                sheet(name, list(items[0]), [max(16, min(58, max(len(r[k]) for r in items) + 3))
                                            for k in items[0]], (r.values() for r in items), 56)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--reference", type=Path, required=True)
    parser.add_argument("--runner", type=Path, default=ROOT / "bin/dingofs-test-runner")
    parser.add_argument("--workbook", type=Path)
    args = parser.parse_args()
    originals = index(rows(REVIEW / "cases.csv"), "旧用例 ID")
    reviews = index(rows(REVIEW / "review.csv"), "旧用例 ID")
    coverage = rows(ROOT / "docs/scenario-design/coverage.csv")
    assertions = index(rows(ROOT / "docs/generated/assertion-audit.csv"), "Case")
    catalog = check_catalog(args.runner.resolve(), coverage, assertions)
    check_reviews(originals, reviews, set(catalog))
    check_files(args.reference, reviews)
    history = historical(reviews)
    if args.workbook:
        workbook(args.workbook, originals, reviews, coverage, assertions, history)
    results = collections.Counter(r["复审状态"] for r in reviews.values())
    print(f"旧入口 {len(reviews)}，正式用例 {len(catalog)}，配置组合 {len(coverage)}，历史专项关联 {len(history)}")
    print("，".join(f"{s} {results[s]}" for s in STATUS))


if __name__ == "__main__":
    main()
