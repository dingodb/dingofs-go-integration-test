#!/usr/bin/env python3
"""汇总离线计划，核对或导出覆盖矩阵。"""

import argparse
import json
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
RUNS = ROOT / "configs/runs/cache"
TIERS = ("pr", "daily", "full", "release")


def validate_targets(plans):
    goals = {tier: {row["scenario_id"] for row in plan["matrix_run"]["targets"]}
             for tier, plan in plans.items()}
    if not goals["pr"] <= goals["daily"] <= goals["full"] == goals["release"] == goals["all"]:
        raise ValueError("目标需满足 PR ⊆ 日常 ⊆ 全量 = 发布前 = 完整矩阵")


def review(runner, environment, details=False, write=False):
    plans = {}
    for tier in (*TIERS, "all"):
        command = [runner, "plan", "--dry-run", "--strict-coverage", "--environment", environment,
                   "--run-file", RUNS / (tier + ".yaml")]
        plans[tier] = json.loads(subprocess.check_output(command, cwd=ROOT))

    print("基线 + 补测 Run    目标内已有 / 目标    补测    合计执行项    预计初始挂载")
    for tier in TIERS:
        coverage = plans[tier]["matrix_run"]
        summary = plans[tier]["dry_run"]
        count, mounts = coverage["baseline_tasks"], coverage["baseline_mounts"]
        extra = summary["selected_tasks"]
        additional = summary["estimated_initial_managed_mounts"]
        print(f"{Path(coverage['baseline']).stem} + {tier}    {coverage['covered']}/{len(coverage['targets'])}"
              f"    +{extra}    {count} → {count + extra}    {mounts} → {mounts + additional}")
        if details:
            for row in sorted(coverage["targets"], key=lambda x: (x["case"], x["profile"])):
                print(f"  {'已有' if row['covered'] else '补测'}  {row['case']}  {row['profile']}")

    validate_targets(plans)
    outputs = {}
    for scope, filename, fmt in (("all", "coverage-matrix.html", "html"),
                                 ("all", "coverage-matrix.csv", "csv"),
                                 ("cache", "cache-coverage.md", "markdown"),
                                 ("cache", "cache-coverage.csv", "csv")):
        cmd = [runner, "coverage", "matrix", "--environment", environment, "--scope", scope, "--format", fmt]
        outputs[ROOT / "docs/generated" / filename] = subprocess.check_output(cmd, cwd=ROOT)
    changes = {dest: content for dest, content in outputs.items()
               if not dest.exists() or dest.read_bytes() != content}
    if changes and not write:
        raise ValueError("覆盖矩阵已过期，请复核后使用 --write 更新 "
                         + ", ".join(dest.name for dest in changes))
    for dest, content in changes.items():
        dest.parent.mkdir(parents=True, exist_ok=True)
        with tempfile.NamedTemporaryFile(dir=dest.parent, delete=False) as output:
            output.write(content)
        fresh = Path(output.name)
        fresh.chmod(0o644)
        fresh.replace(dest)
        print(f"已更新 {dest.name}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--runner", type=Path, default=ROOT / "bin/dingofs-test-runner")
    parser.add_argument("--environment", type=Path, default=ROOT / "configs/environments/40-dingofs-DingoStore.yaml")
    parser.add_argument("--details", action="store_true", help="逐项列出已有和补测的用例与配置")
    parser.add_argument("--write", action="store_true", help="核对全部计划后导出覆盖矩阵")
    options = parser.parse_args()
    try:
        review(options.runner.resolve(), options.environment.resolve(), options.details, options.write)
    except (KeyError, ValueError, TypeError, OSError, subprocess.CalledProcessError) as exc:
        sys.exit(f"缓存覆盖核对失败，{exc}")
