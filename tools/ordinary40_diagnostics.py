"""Serial reader-cache controls using the same local snapshot as ordinary40."""
import argparse
from collections import Counter
import fcntl
import json
import os
from pathlib import Path
import shutil
import subprocess

from ordinary40 import ENV, fast, ready, require, load, write, digest, now

ROOT = fast.ROOT / "output/weekend-20261225"
ARGS = ["--config", "configs/suites/consistency/metadata.yaml", "--suite", "diagnostics", "--environment", ENV]
EFFECTS = {"namespace-io", "stage", "cache-traffic"}
CASES = {"meta.rename_recreate_old_visibility", "meta.batch_namespace_visibility",
         "meta.directory_tree_rename_visibility", "data.write_during_read_consistency",
         "metadata.tar_backup_restore"}


def verify(plan):
    items = plan["Items"]
    require(not plan.get("Errors") and plan["jobs"] == plan["group_jobs"] == 1 and
            not plan["filesystem_control_requested"] and not plan.get("uses_disk_fixture")
            and not plan.get("process_fault_cases"), "unexpected permissions or concurrency")
    require(len(items) == 18 and {i["CaseID"] for i in items} == CASES and
            all(i["Applicability"] == "PENDING_PROBE" and
                set(i["isolation"]["effects"].split(",")) <= EFFECTS for i in items), "scope changed")
    return Counter(fast.source_key(i, "CaseID") for i in items)


def run(root=ROOT):
    # Serialize with both the campaign wrapper and the individual phase driver.
    rounds = ("round-1", "round-2") if root == ROOT else ("round-2", "round-3")
    for name in rounds:
        require(load(root / name / "finished.json")["accounted"] == 370, "round incomplete")
    dest = root / "reader-controls"
    dest.mkdir()
    os.chdir(dest)
    shutil.copy2(root / "runner", "runner")
    shutil.copytree(root / "configs", "configs", ignore=shutil.ignore_patterns("credentials", "*.password", ".adapted"))
    for path, sha in load(root / rounds[0] / "inputs.json").items():
        if path == "runner" or (path.startswith("configs/") and not path.startswith("configs/runs/")):
            require(digest(path) == sha, "different build or config")
    plan = json.loads(subprocess.check_output(["./runner", "plan", "--dry-run", *ARGS]))
    expected = verify(plan)
    require(plan["Items"] == load(ROOT / "diagnostics.json")["Items"], "different controls")
    write("controls.json", plan)
    ready("controls.pre")
    Path("start").write_text(now())
    with open("controls.log", "wb") as f:
        rc = subprocess.call(["./runner", "run", *ARGS, "--lock-wait", "5m"], stdout=f, stderr=subprocess.STDOUT)
    ready("controls.final")
    report = fast.results("controls")
    require(rc in (0, 1, 2, 3) and not report.get("CleanupErrors") and
            report["environment_lock"]["status"] == "ready" and
            all(g["State"] != "Quarantined" for g in report["Groups"]), "review cleanup")
    require(Counter(fast.source_key(c, "ID") for c in report["Cases"]) == expected, "different cases")
    write("finished.json", dict(end=now(), results=[dict(case=c["ID"], profile=c["environment_profile"],
         status=c["Status"], instance=c["InstanceID"]) for c in report["Cases"]]))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--monday", action="store_true")
    options = parser.parse_args()
    os.umask(0o077)
    with open(ROOT / "campaign.lock", "a") as campaign, open(ROOT.parent / ".cluster40-fast.lock", "a") as local:
        fcntl.flock(campaign, fcntl.LOCK_EX)
        fcntl.flock(local, fcntl.LOCK_EX | fcntl.LOCK_NB)
        run(ROOT / "monday" if options.monday else ROOT)
