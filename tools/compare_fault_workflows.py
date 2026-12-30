"""Check full plan parity, optionally compare paired historical fault.json journals."""
import argparse
import csv
import json
from pathlib import Path


def require(condition, message):
    if not condition:
        raise ValueError(message)


def compare(old, new):
    rows = []
    require(len(old) == len(new) == len({p["ID"] for p in old}) == 110, "DingoStore plan size")
    require(not any(p["EnvironmentContract"] == "tikv_external_chaos_v1" for p in old),
            "TiKV case in DingoStore plan")
    for before, after in zip(old, new):
        plan = after.copy()
        if before.get("Workflow"):
            require(before == after and before["ID"] in {"TC-FAULT-CONSISTENCY-015", "TC-FAULT-CONSISTENCY-016", "TC-FAULT-CONSISTENCY-017", "TC-FAULT-DUR-META-01", "TC-FAULT-DUR-META-02"},
                    "native crash workflow drift")
            continue
        workflow = plan.pop("Workflow", None)
        name = plan["ID"]
        require(plan == before, f"plan drift {name}")
        require(bool(workflow) == bool(before.get("Reference")), f"engine mismatch {name}")
        if not workflow:
            continue
        bindings = workflow["Bindings"] or []
        stage = ("blocked" if plan.get("Blocked") else "baseline" if not bindings
                 else "composite" if len(bindings) > 1 else "single")
        rows.append((name, stage, len(plan["Steps"]), workflow["Source"],
                     "|".join(bindings), plan.get("Blocked", "")))
    require(len(rows) == 80 and sum(r[2] for r in rows) == 1041, "DingoStore workflow coverage")
    require(sum(r[1] == "blocked" for r in rows) == 2 and
            sum(r[1] == "baseline" for r in rows) == 3 and
            sum(r[2] for r in rows if r[1] != "blocked") == 1001, "restriction drift")
    return rows


def validate(j, plan, flag):
    name = plan["ID"]
    require(not plan.get("Blocked") and j["Status"] == "passed" and not j.get("Error")
            and j.get(flag) and j["OwnerRunID"], f"incomplete {name}")
    actual = j["Plan"].copy()
    expected = plan.copy()
    for item in (actual, expected):
        item.pop("Suite", None)
    require(actual == expected, f"journal plan mismatch {name}")
    steps = [(s["id"], s["checks"][0]) for s in plan["Steps"]]
    events = [(e["StepID"], e["Check"]) for e in j["Events"]
              if e["Action"] == "result" and e["Phase"] == "workload" and not e["Error"]]
    require(steps == events and all(c["Passed"] for c in j["Checks"])
            and sorted(c["Key"] for c in j["Checks"]) == sorted(k for _, k in steps),
            f"step or check mismatch {name}")
    if plan.get("Workflow"):
        actions = j.get("Actions", [])
        require(all(a["Status"] == "completed" or
                    (a["Status"] == "recovered" and a["ExecutionID"]) for a in actions),
                f"unresolved fault {name}")
        require({a["Plan"] + "#" + a["Scene"] for a in actions}
                == set(plan["Workflow"]["Bindings"] or []), f"fault coverage {name}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("legacy", type=Path)
    parser.add_argument("candidate", type=Path)
    parser.add_argument("--csv", type=Path)
    parser.add_argument("--journals", nargs=2, type=Path, action="append", default=[])
    parser.add_argument("--require-all", action="store_true")
    args = parser.parse_args()
    old, new = [json.loads(p.read_text()) for p in (args.legacy, args.candidate)]
    rows = compare(old, new)
    if args.csv:
        with args.csv.open("w", newline="") as output:
            writer = csv.writer(output, lineterminator="\n")
            writer.writerow(("id", "stage", "steps", "source", "bindings", "blocked"))
            writer.writerows(rows)
    matched = set()
    for pair in args.journals:
        before, after = [json.loads(p.read_text()) for p in pair]
        name = before["Plan"]["ID"]
        require(name not in matched and before["OwnerRunID"] != after["OwnerRunID"],
                f"duplicate journal {name}")
        for plans, j, flag in ((old, before, "ReferenceReleased"),
                               (new, after, "WorkflowReleased")):
            plan = next(p for p in plans if p["ID"] == name)
            require(plan.get("Reference"), "historical journals only")
            validate(j, plan, flag)
        matched.add(name)
    print(f"{len(new)} plans match, {len(rows)} workflows, 2 blocked, {len(matched)}/78 journal pairs")
    if args.require_all:
        require(len(matched) == 78, "missing paired executions")


if __name__ == "__main__":
    main()
