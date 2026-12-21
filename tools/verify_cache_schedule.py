#!/usr/bin/env python3
"""Check a global two-slot cache run against the original v3 source plan."""
import argparse
from collections import Counter, defaultdict
from datetime import datetime
import json
from pathlib import Path


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def stamp(value):
    return datetime.fromisoformat(value.replace("Z", "+00:00"))


def check_samples(samples, member):
    require(len(samples) >= 3, "missing quiet window or post-write sample")
    for sample in samples:
        for key in ("GroupName", "SessionID", "Endpoint", "MemberID", "StartToken"):
            require(sample[key] and sample[key] == member[key], f"foreign sample {key}")
    for a, b in zip(samples, samples[1:]):
        require(stamp(a["CapturedAt"]) < stamp(b["CapturedAt"]), "stale sample")
    base = samples[0]["Bytes"]
    require(base and samples[1]["Bytes"] == base, "busy member before write")
    for sample in samples[2:]:
        values = sample["Bytes"]
        require(values.keys() == base.keys() and all(values[k] >= v for k, v in base.items()),
                "missing directory or unexpected eviction")
    require(samples[-1]["Bytes"] != base, "no member usage growth")


def verify(plan, report, directory):
    tasks = [(b["suite"], t) for b in plan["batches"] for t in b["tasks"]]
    expected = Counter((suite, t["case"], t["profile"], t["scenario_id"],
                        t["definition_sha256"], t["contract_sha256"]) for suite, t in tasks)
    actual = Counter((c["suite"], c["ID"], c["environment_profile"], c["scenario_id"],
                      c["case_definition_sha256"], c["case_contract_sha256"]) for c in report["Cases"])
    require(actual == expected and sum(actual.values()) == plan["tasks"], "source coverage drift")
    require(report["Environment"]["schedule"] == "global" and report["peak_group_jobs"] == 2,
            "expected two active slots")
    lock = report["environment_lock"]
    require(lock["status"] == "ready" and not lock["held"] and not report["CleanupErrors"]
            and not report["Errors"] and not report["Cancelled"], "run or release failed")
    groups = {g["GroupID"]: g for g in report["Groups"]}
    require(len(groups) == len(report["Groups"]) == len(tasks), "missing independent groups")
    slots, seen, windows = {}, set(), defaultdict(list)
    mounts = retries = measured = 0
    usage = {t["scenario_id"] for _, t in tasks
             if "member-used-bytes" in t["isolation"]["observations"]}
    journals = {p.stem: json.loads(p.read_text()) for p in (directory / "cache-sessions").glob("*.json")}
    require(len(journals) == len(tasks), "unexpected cache journal count")
    for case in report["Cases"]:
        require(case["Status"] == "PASS", f"{case['ID']} {case['Status']}")
        group = groups.pop(case["GroupID"])
        require(group["State"] == "Closed" and group["SessionID"] == case["SessionID"],
                "unverified client session")
        counts = group["client_lifecycle"]
        require(counts["ready_mounts"] == counts["released_mounts"] > 0 and
                counts["started_processes"] == counts["released_clients"] > 0, "client leak")
        mounts += counts["ready_mounts"]
        evidence = case["cache_session"]
        sid = evidence["SessionID"]
        journal = journals.pop(sid)
        require(journal["Closed"] and not evidence["Quarantined"] and
                journal["Evidence"]["GroupName"] == evidence["GroupName"], "unreleased cache")
        member, = evidence["Resources"]
        require(member["SessionID"] == sid and member["GroupName"] == evidence["GroupName"],
                "foreign member")
        for value in (sid, group["SessionID"], member["MemberID"], evidence["GroupName"], member["Directory"]):
            require(value and value not in seen, "reused session, group, member or directory")
            seen.add(value)
        slot, addr = group["slot_id"], member["Endpoint"]
        require(slot and addr and slots.setdefault(slot, addr) == addr, "slot changed endpoint")
        actions = evidence["Actions"]
        retries += sum(a["Phase"] == "retry" for a in actions)
        last = actions[-1]
        require(last["Action"] == "release" and last["Phase"] == "result" and not last.get("Error"),
                "release not confirmed")
        windows[addr].append((stamp(actions[0]["At"]), stamp(last["At"])))
        if case["scenario_id"] in usage:
            check_samples(case["cache_usage"], member)
            measured += 1
    require(len(slots) == len(windows) == 2, "slots not independent")
    for intervals in windows.values():
        intervals.sort()
        require(all(a < b for a, b in intervals) and
                all(a[1] < b[0] for a, b in zip(intervals, intervals[1:])), "overlapping lease")
    left, right = windows.values()
    require(any(max(a, c) < min(b, d) for a, b in left for c, d in right), "no actual overlap")
    return dict(tasks=len(tasks), mounts=mounts, measured=measured, retries=retries,
                per_slot=sorted(map(len, windows.values())),
                seconds=(stamp(report["finished_at"]) - stamp(report["started_at"])).total_seconds())


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("plan", type=Path, help="v3 dry run of the same three suites")
    parser.add_argument("report", type=Path, help="global run report.json")
    args = parser.parse_args()
    print(json.dumps(verify(json.loads(args.plan.read_text()), json.loads(args.report.read_text()),
                            args.report.parent)))
