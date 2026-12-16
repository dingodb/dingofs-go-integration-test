#!/usr/bin/env python3
"""把基础读写样例翻译成临时的 v4 配置，对照三个阶段的真实离线计划。"""

import json
from pathlib import Path
import shutil
import subprocess
import tempfile

import yaml

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
BASIC = Path("configs/suites/managed/filesystem/basic-operations.yaml")
ENV = "configs/environments/40-dingostore.yaml"


def build(work):
    go = shutil.which("go") or ROOT / ".tools/go1.24.13/bin/go"
    subprocess.run([go, "build", "-buildvcs=false", "-o", "runner", "./cmd/dingofs-test-runner"],
                   cwd=work, check=True)


def plans(work):
    def plan(*selection):
        command = ["./runner", "plan", "--dry-run", "--environment", ENV, *selection]
        return json.loads(subprocess.check_output(command, cwd=work))

    basic = plan("--config", BASIC, "--suite", "integration", "--strict-coverage")
    smoke, regular = [plan("--run-file", f"configs/runs/{name}.yaml", "--strict-coverage")
                      for name in ("smoke", "regular")]
    full = plan("--run-file", "configs/runs/full.yaml")
    return basic, smoke, regular, full


def add_case(work, suite):
    text = (HERE / "cases/filesystem/repeated_read.yaml").read_text()
    case = yaml.safe_load(text)
    profiles = case["profiles"]
    # 只剥离声明测试条件的字段。保留原步骤字节，交给现有严格解析器校验。
    keys = [k for k, _ in yaml.compose(text).value]
    index, = [i for i, k in enumerate(keys) if k.value == "profiles"]
    end = keys[index + 1].start_mark.index if index + 1 < len(keys) else len(text)
    definition = text[:keys[index].start_mark.index] + text[end:]
    with (work / "internal/cases/definitions/data/repeated_read.yaml").open("x") as f:
        f.write(definition)

    matrix = (work / BASIC).parent / suite["environment_profiles_file"]
    available = yaml.safe_load(matrix.read_text())["environment_profiles"]
    if not isinstance(profiles, list) or not profiles or not set(profiles) <= available.keys():
        raise ValueError("本试点只接入基础文件操作矩阵中已声明的 Profile")
    suite["suites"]["integration"]["coverage_rules"].append(
        {"profiles": profiles, "cases": [case["id"]]})
    build(work)
    return case


def add_regular(suite, case):
    scope = yaml.safe_load((HERE / "runs/regular.yaml").read_text())
    expected = []
    for row in scope["selections"]:
        if row["case"] != case["id"] or set(row) - {"case", "profiles"}:
            raise ValueError("日常增量只能引用试点用例及其条件")
        if "profiles" not in row and len(case["profiles"]) != 1:
            raise ValueError("多条件用例必须显式选择日常回归的 Profile")
        selected = row.get("profiles", case["profiles"])
        if not isinstance(selected, list) or not selected or not set(selected) <= set(case["profiles"]):
            raise ValueError("日常回归引用了用例未声明的条件")
        suite["suites"]["regression"]["coverage_rules"].append(
            {"profiles": list(selected), "cases": [case["id"]]})
        expected.extend(selected)
    return expected


def show(label, snapshot):
    basic, smoke, regular, full = snapshot
    b, s, r = [p["dry_run"] for p in (basic, smoke, regular)]
    print(f"{label}  基础 {b['selected_tasks']}  冒烟 {s['selected_tasks']}  "
          f"日常 {r['selected_tasks']}（{r['batches']} 批，初始挂载 {r['estimated_initial_managed_mounts']} 次）"
          f"  全量 {full['unique_cases']} 用例 / {full['unique_scenarios']} 场景 / {full['tasks']} 项",
          flush=True)


def preview(work):
    for file in ("go.mod", "go.sum"):
        shutil.copyfile(ROOT / file, work / file)
    for folder in ("cmd/dingofs-test-runner", "internal", "tools", "configs"):
        shutil.copytree(ROOT / folder, work / folder,
                        ignore=shutil.ignore_patterns(".archive", "__pycache__", "*_test.go"))
    build(work)
    before = plans(work)
    show("原有配置", before)

    suite = yaml.safe_load((work / BASIC).read_text())
    case = add_case(work, suite)
    (work / BASIC).write_text(yaml.safe_dump(suite, sort_keys=False))
    added = plans(work)
    show("只加用例", added)

    expected = add_regular(suite, case)
    (work / BASIC).write_text(yaml.safe_dump(suite, sort_keys=False))
    daily = plans(work)
    show("再选日常", daily)

    # 保留原有任务顺序、场景 ID、契约、来源、组和路由。只允许试点用例新增。
    def original_tasks(snapshot):
        return [(b["config"], b["suite"], b["route"], t)
                for b in snapshot[3]["batches"] for t in b["tasks"] if t["case"] != case["id"]]

    def coordinates(plan):
        # Suite 文件的内容摘要会变化，比较有序的用例、条件、场景和适用性。
        return [(t["CaseID"], t["environment_profile"], t.get("scenario_id"), t["Applicability"])
                for t in plan["Items"] if t["CaseID"] != case["id"]]

    if original_tasks(before) != original_tasks(added) or added[3]["matrix_sha256"] != daily[3]["matrix_sha256"]:
        raise RuntimeError("已有任务或全量矩阵发生了意外变化")
    for i in (0, 1, 2):
        if not coordinates(before[i]) == coordinates(added[i]) == coordinates(daily[i]):
            raise RuntimeError("已有用例的执行次序或条件变化")
    if any(t["CaseID"] == case["id"] for p in (added[1], added[2], daily[1]) for t in p["Items"]):
        raise RuntimeError("用例进入了未选择它的回归范围")
    actual = [t["environment_profile"] for t in daily[2]["Items"]
              if t["CaseID"] == case["id"] and t["Applicability"] == "PENDING_PROBE"]
    tasks = [t for b in daily[3]["batches"] for t in b["tasks"] if t["case"] == case["id"]]
    if sorted(actual) != sorted(expected) or sorted(t["profile"] for t in tasks) != sorted(case["profiles"]):
        raise RuntimeError("新增用例的日常或全量条件不符")
    for task in tasks:
        print(f"全量选入  {task['case']}  {task['profile']}  {task['disposition']}")
    # 发布仍由原 Runner 独立核验，不自动更新矩阵摘要。
    release = subprocess.run(["./runner", "plan", "--dry-run", "--environment", ENV,
                              "--run-file", "configs/runs/release.yaml"],
                             cwd=work, capture_output=True, text=True)
    if release.returncode and "release matrix changed" not in release.stderr:
        raise RuntimeError(release.stderr)
    print("发布范围  矩阵变化，等待复核" if release.returncode else "发布范围  摘要匹配")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(prefix="case-first-") as temp:
        preview(Path(temp))
