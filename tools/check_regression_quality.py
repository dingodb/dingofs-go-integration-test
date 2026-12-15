#!/usr/bin/env python3
"""Verify the compiled catalog, historical selections and release scope offline."""

import argparse
import json
from pathlib import Path
import shutil
import subprocess
import tempfile


ROOT = Path(__file__).resolve().parents[1]


def run(*args, capture=False):
    return subprocess.run(args, cwd=ROOT, check=True, text=True,
                          stdout=subprocess.PIPE if capture else None).stdout


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, help="new directory for the reviewed plans")
    args = parser.parse_args()
    go = shutil.which("go") or ROOT / ".tools/go1.24.13/bin/go"
    run(go, "test", "-buildvcs=false", "-count=1", "-run",
        "^Test(SharedConfigsHaveNoInlineSSHPasswords|CatalogAuditAndHistoricalRegressionCoordinates|"
        "RunSnapshotRedaction|FailureLogsBoundedOwnedOnly|"
        "ConsoleCollectionVerifiesGeneratedConfigurationAndRedactsAtSource|"
        "DiskAuthorizationBeforeRunDirectoryAndAcquire|ReleaseIsFrozenSubsetOfFull|"
        "ReleaseRequiresExecutedPassAndConfirmedRelease|ChildCannotRewriteCheckListOrClaimAnotherLease)$",
        "./internal/config", "./internal/runner", "./internal/regression",
        "./internal/report", "./internal/executor")
    run(go, "run", "-buildvcs=false", "./cmd/dingofs-test-runner-suite-doc", "--check")
    with tempfile.TemporaryDirectory(prefix="dingofs-quality-") as temp:
        binary = Path(temp) / "runner"
        run(go, "build", "-buildvcs=false", "-o", binary, "./cmd/dingofs-test-runner")
        reports = {"cases": json.loads(run(binary, "cases", "audit", capture=True))}
        for name in ("regular", "full", "release"):
            flags = ["--strict-coverage"] if name == "regular" else []
            reports[name] = json.loads(run(
                binary, "plan", "--dry-run", "--run-file", f"configs/runs/{name}.yaml",
                "--environment", "configs/environments/40-dingostore.yaml", *flags, capture=True))
    full, required = reports["full"], reports["release"]
    scope = required["release"]
    if (full["matrix_sha256"] != required["matrix_sha256"] or
            full["tasks"] != required["tasks"] + scope["observations"] + scope["unsupported"]):
        raise SystemExit("release selection does not reconcile with the full plan")
    if args.output:
        args.output.mkdir(mode=0o700, parents=True, exist_ok=False)
        for name, data in reports.items():
            with (args.output / f"{name}.json").open("x", encoding="utf-8") as f:
                json.dump(data, f, ensure_ascii=False, indent=2)
                f.write("\n")
    print(f"离线核对通过 · {reports['cases']['count']} 个用例 · "
          f"{reports['cases']['required_checks']} 个检查项 · "
          f"日常 {reports['regular']['dry_run']['selected_tasks']} 项")
    print(f"全量 {full['tasks']} 项 · 必测 {required['tasks']} 项 · "
          f"仅观察 {scope['observations']} 项 · 能力缺口 {scope['unsupported']} 项")


if __name__ == "__main__":
    main()
