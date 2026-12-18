#!/usr/bin/env python3
"""Verify the compiled catalog, historical selections and release scope offline."""

import argparse
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

from case_matrix import case_matrix


ROOT = Path(__file__).resolve().parents[1]


def run(*args, capture=False):
    return subprocess.run(args, cwd=ROOT, check=True, text=True,
                          stdout=subprocess.PIPE if capture else None).stdout


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, help="new directory for the reviewed plans")
    parser.add_argument("--write-case-matrix", action="store_true", help="更新 Case × Profile 计划表")
    args = parser.parse_args()
    run(sys.executable, "-m", "unittest", "discover", "-s", "tools",
        "-p", "test_analyze*.py")
    run(sys.executable, "-m", "unittest", "discover", "-s", "tools",
        "-p", "test_check_dev*.py")
    go = shutil.which("go") or ROOT / ".tools/go1.24.13/bin/go"
    run(go, "test", "-buildvcs=false", "-count=1", "-run",
        "^Test(Feature.*|BusinessCatalog|BusinessSelection|PublicationExplicitOnly|PolicyForCatalog|"
        "DevDiagnosis.*|DevInspectAndCompatibleCases|RetryMultipleProfilesAndComponents|"
        "CheckedInProjections|CaseProfiles|SharedConfigsHaveNoInlineSSHPasswords|OneSharedInventoryPerCluster|SharedRoutePlans|"
        "WorkerProjectionIsLocalAndRestricted|SharedInventoryChecksUnselectedResources|"
        "InventoryOwnershipAndPlacement|SharedInventoryNeverRunsDiskFixtureOnController|RunSequenceSharedEnvironment|"
        "WorkerRoundTripAndDroppedResponse|"
        "CatalogAuditAndHistoricalRegressionCoordinates|ResolvedSuiteSubsets|"
        "FormalIndex|IndexCommands|ReadSavedPlans|DiffCountsDuplicatesAndOrder|DiffManagedSuiteMoves|"
        "FormalSuiteInventoryIgnoresHiddenFiles|FormalSuitesRequireExplicitEnvironment|"
        "ProfileLibrariesAndSuiteDescriptions|PublicTopologyNames|"
        "CacheCapacityTopologyGroupsByResourceConfiguration|PermissionFollowsBoundDiskFixture|"
        "CatalogAuditRequiresReviewForCustomWorkflows|OverwriteVisibilityHelperEvidence|"
        "RunSnapshotRedaction|FailureLogsBoundedOwnedOnly|FailureLogsKeepCompletedPeersOnTimeout|"
        "ConsoleCollectionVerifiesGeneratedConfigurationAndRedactsAtSource|SSHCommandRejectsInsecurePasswordFile|"
        "DiskAuthorizationBeforeRunDirectoryAndAcquire|ReleaseIsFrozenSubsetOfFull|"
        "ScenarioRollupDoesNotRelaxRelease|ScenarioVerdictsAndDenominator|RejectScenarioEvidenceDrift|"
        "DiagnosticOnlyRates|FullPlan|WorkerInputs|ScenarioStartsUseStepsAndAttemptKind|"
        "ReleaseRequiresExecutedPassAndConfirmedRelease|ChildCannotRewriteCheckListOrClaimAnotherLease)$",
        "./internal/cases", "./internal/config", "./internal/cli", "./internal/suiteindex", "./internal/runner", "./internal/regression",
        "./internal/report", "./internal/executor")
    run(go, "test", "-buildvcs=false", "-count=1", "-run",
        "^Test(Recovery|RecoverAbandonedPort|AutoRecovery|ProgressSurvivesControllerKill|"
        "ConcurrentProgressAndPersistenceFailure|FinalProgressFailure|TimeoutRetainsProof|PureCachePilot)",
        "./internal/envlock", "./internal/portlease", "./internal/drivers/dingofs",
        "./internal/runner", "./internal/cli")
    run(go, "run", "-buildvcs=false", "./cmd/dingofs-test-runner-suite-doc", "--check")
    with tempfile.TemporaryDirectory(prefix="dingofs-quality-") as temp:
        binary = Path(temp) / "runner"
        run(go, "build", "-buildvcs=false", "-o", binary, "./cmd/dingofs-test-runner")
        run(sys.executable, "tools/check_scenario_design.py", "--runner", binary)
        run(sys.executable, "tools/check_dev_modules.py", "--runner", binary)
        for inventory in ("16-tikv", "40-dingostore"):
            run(binary, "validate", "--environment", f"configs/environments/{inventory}.yaml")
        run(binary, "validate", "--run-file", "configs/runs/16-tikv-regression.yaml", capture=True)
        reports = {"cases": json.loads(run(binary, "cases", "audit", capture=True))}
        for name in ("regular", "full", "release", "cluster40-process-fault"):
            flags = ["--strict-coverage"] if name == "regular" else []
            reports[name] = json.loads(run(
                binary, "plan", "--dry-run", "--run-file", f"configs/runs/{name}.yaml",
                "--environment", "configs/environments/40-dingostore.yaml", *flags, capture=True))
        reports["core-matrix"] = json.loads(run(
            binary, "plan", "--dry-run", "--strict-coverage",
            "--config", "configs/suites/managed/client/core-matrix.yaml", "--suite", "core-matrix",
            "--environment", "configs/environments/40-dingostore.yaml", capture=True))
    full, required = reports["full"], reports["release"]
    scope = required["release"]
    if (full["matrix_sha256"] != required["matrix_sha256"] or
            full["tasks"] != required["tasks"] + scope["observations"] + scope["unsupported"]):
        raise SystemExit("release selection does not reconcile with the full plan")
    for plan in (full, required):
        tasks = [t for b in plan["batches"] for t in b["tasks"]]
        scenarios = {t["scenario_id"] for t in tasks}
        observations = {t["scenario_id"] for t in tasks if t["disposition"] == "observation"}
        if (len(scenarios) != plan["unique_scenarios"] or len(observations) != plan["observation_scenarios"]
                or len(scenarios - observations) != plan["assertion_scenarios"]
                or any(not sid.startswith("v1-") for sid in scenarios)):
            raise SystemExit("scenario counts do not reconcile with plan")
    faults = reports["cluster40-process-fault"]
    if (faults["batches"] != [b for b in full["batches"] if b["suite"] == "fault"]
            or faults["tasks"] != 7 or faults["unsupported"] or faults["startup_retries"]
            or not all(b.get("requires_process_fault") for b in faults["batches"])):
        raise SystemExit("process fault plan differs from the reviewed full regression batches")
    matrix = case_matrix(full, reports["core-matrix"])
    target = ROOT / "docs/generated/case-profile-matrix.csv"
    if args.write_case_matrix:
        target.write_bytes(matrix)
    elif not target.exists() or target.read_bytes() != matrix:
        raise SystemExit("Case × Profile 计划变化，请核对后用 --write-case-matrix 更新")
    if args.output:
        args.output.mkdir(mode=0o700, parents=True, exist_ok=False)
        for name, data in reports.items():
            with (args.output / f"{name}.json").open("x", encoding="utf-8") as f:
                json.dump(data, f, ensure_ascii=False, indent=2)
                f.write("\n")
    print(f"离线核对通过 · {reports['cases']['count']} 个用例 · "
          f"{reports['cases']['required_checks']} 个检查项 · "
          f"日常 {reports['regular']['dry_run']['selected_tasks']} 项")
    print(f"全量 {full['unique_scenarios']} 个场景，{full['tasks']} 个计划执行项 · "
          f"必测 {required['unique_scenarios']} 个场景，{required['tasks']} 个计划执行项 · "
          f"仅观察 {scope['observations']} 项 · 能力缺口 {scope['unsupported']} 项 · "
          f"进程故障专项 {faults['tasks']} 项")


if __name__ == "__main__":
    main()
