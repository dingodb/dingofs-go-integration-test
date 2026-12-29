"""Export the two reviewed fault profiles without opening a live environment."""
import argparse
import csv
import json
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parents[1]
SCOPES = {"dingostore": "DingoStore 专属", "tikv": "TiKV 专属",
          "common": "通用", "cluster": "指定集群"}


def matrix(runner, profile):
    inventory = ROOT / "configs/environments/dedicated" / (profile + ".yaml")
    data = subprocess.check_output(
        [runner, "fault", "matrix", "--environment", inventory,
         "--suite", "configs/specials/fault/suites/all.yaml"], cwd=ROOT)
    return json.loads(data)


def status(row):
    if not row["Applicable"]:
        return "不适用"
    if row.get("Blocked"):
        return "受限"
    return "仅计划" if row["PlanOnly"] else "待预检"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--runner", type=Path, default=ROOT / "bin/dingofs-test-runner")
    parser.add_argument("--output", type=Path, default=ROOT / "docs/generated/fault-applicability.csv")
    args = parser.parse_args()
    store, tikv = [matrix(args.runner.resolve(), name)
                   for name in ("79-dingostore", "40-tikv-plan")]
    if [r["ID"] for r in store] != [r["ID"] for r in tikv]:
        raise ValueError("inconsistent fault catalogs")
    with args.output.open("w", encoding="utf-8", newline="") as out:
        writer = csv.writer(out, lineterminator="\n")
        writer.writerow(["用例 ID", "名称", "归属", "所需能力", "依赖", "env79 DingoStore",
                         "env40 TiKV 离线", "静态限制"])
        for a, b in zip(store, tikv):
            writer.writerow([a["ID"], a["Name"], SCOPES[a["Scope"]], a["Capability"],
                             a["Dependency"], status(a), status(b),
                             a.get("Blocked") or b.get("Blocked", "")])


if __name__ == "__main__":
    main()
