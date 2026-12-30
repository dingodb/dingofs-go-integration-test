#!/usr/bin/env python3
"""Verify the compiled catalog, historical selections and release scope offline."""

import argparse
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

from assertion_audit import NEGATIVE
from case_matrix import case_matrix
from functional_coverage import coverage_artifacts
from resource_audit import resource_audit


ROOT = Path(__file__).resolve().parents[1]


def run(*args, capture=False):
    return subprocess.run(args, cwd=ROOT, check=True, text=True,
                          stdout=subprocess.PIPE if capture else None).stdout


def check_negative_tests(go):
    # Go exits successfully even if -run matches no tests.
    required = set(NEGATIVE.values())
    pattern = "^(" + "|".join(sorted(required)) + ")$"
    proc = subprocess.run([go, "test", "-json", "-buildvcs=false", "-count=1", "-run", pattern,
                           "./internal/cases", "./internal/runner"],
                          cwd=ROOT, text=True, stdout=subprocess.PIPE)
    if proc.returncode:
        print(proc.stdout, file=sys.stderr)
        proc.check_returncode()
    events = (json.loads(line) for line in proc.stdout.splitlines())
    passed = {e.get("Test") for e in events if e["Action"] == "pass"}
    if required - passed:
        raise SystemExit(f"反例测试缺失或跳过 {sorted(required - passed)}")
    print(f"已运行 {len(required)} 个具名反例测试，关联 {len(NEGATIVE)} 条用例")


def check_plan_counts(doc, plans):
    for name in ("full", "release"):
        plan = plans[name]
        cells = [line.split("|")[3].strip() for line in doc.splitlines()
                 if line.startswith("|") and f"[{name}](../configs/runs/{name}.yaml)" in line
                 and line.count("|") >= 5]
        expected = (f"{plan['unique_cases']} 个用例，{plan['unique_scenarios']} 个场景，"
                    f"{plan['tasks']} 个计划执行项")
        if name == "release":
            expected += f"，{len(plan['batches'])} 个套件选择"
        if cells != [expected]:
            raise SystemExit(f"docs/regression-quality.md 的 {name} 计划统计已变化，应为 {expected}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, help="new directory for the reviewed plans")
    parser.add_argument("--write-case-matrix", action="store_true", help="更新 Case × Profile 计划表")
    parser.add_argument("--write-resource-audit", action="store_true", help="更新资源隔离审计表")
    parser.add_argument("--write-coverage-audit", action="store_true", help="更新逐用例审计和覆盖汇总")
    args = parser.parse_args()
    run(sys.executable, "-m", "unittest", "discover", "-s", "tools", "-p", "test_check_scenario_design.py")
    run(sys.executable, "-m", "unittest", "discover", "-s", "tools", "-p", "test_functional_coverage.py")
    run(sys.executable, "-m", "unittest", "discover", "-s", "tools",
        "-p", "test_analyze*.py")
    run(sys.executable, "-m", "unittest", "discover", "-s", "tools",
        "-p", "test_check_dev*.py")
    for test in ("test_domain_runs.py", "test_review_test_matrix.py"):
        run(sys.executable, "-m", "unittest", "discover", "-s", "tools", "-p", test)
    go = shutil.which("go") or ROOT / ".tools/go1.24.13/bin/go"
    check_negative_tests(go)
    run(go, "test", "-buildvcs=false", "-count=1", "-run",
        "^Test(BasicIO.*|ClientIO.*|RequestSize.*|FilePattern.*|BoundaryIO.*|RangeIO.*|MappedIO.*|RandomMutation.*|PublicationReads.*|TargetCoverage.*|TargetProfile.*|ModuleDetail.*|CaseIntegrationCheck|SevenDirectoryMigration|SuiteTopics|PeerPublication.*|FunctionalCases|FunctionalCoverage.*|Feature.*|BusinessCatalog|BusinessSelection|PublicationExplicitOnly|PolicyForCatalog|"
        "DevDiagnosis.*|DevInspectAndCompatibleCases|RetryMultipleProfilesAndComponents|"
        "CheckedInProjections|CaseProfiles|SharedConfigsHaveNoInlineSSHPasswords|OneSharedInventoryPerCluster|SharedRoutePlans|"
        "WorkerProjectionIsLocalAndRestricted|SharedInventoryChecksUnselectedResources|"
        "InventoryOwnershipAndPlacement|SharedInventoryNeverRunsDiskFixtureOnController|RunSequenceSharedEnvironment|"
        "WorkerRoundTripAndDroppedResponse|"
        "CatalogRejectsEveryMissingOrFailedCheck|SiblingPayloadCannotPass|ParallelApprovalCannotCoverSharedObservations|"
        "IsolationRejects.*|LocalActivityMustMatchReadSize|CacheReadAttribution.*|JointNormalRemountWithRealHelper|ReadCacheStatsIncludesRemoteWriteFillCounters|"
        "MetadataP0Extensions|PinnedChildProbe|LinkAndChmodProbeGuards|MetadataProbeHelpers|MetadataP0WithHelpers|"
        "DirectoryBoundaryRejectsIncompleteRecovery|DirectoryEvidenceRequiresOriginalIdentity|"
        "NoOverlapDoesNotClaimProductFailure|DirStatAccounting.*|DisjointPwrite.*|"
        "CatalogAuditAndHistoricalRegressionCoordinates|ResolvedSuiteSubsets|"
        "FlatSingleSuiteUsesExistingMatrix|SingleSuite.*|Visibility.*|Matrix.*|FormalIndex|IndexCommands|ReadSavedPlans|DiffCountsDuplicatesAndOrder|DiffManagedSuiteMoves|"
        "FormalSuiteInventoryIgnoresHiddenFiles|FormalSuitesRequireExplicitEnvironment|"
        "ProfileLibrariesAndSuiteDescriptions|PublicTopologyNames|"
        "CacheCapacityTopologyGroupsByResourceConfiguration|PermissionFollowsBoundDiskFixture|"
        "CatalogAuditRequiresReviewForCustomWorkflows|ManagedGroupRunsAuditedCasesWithJobsTwo|OverwriteVisibilityHelperEvidence|"
        "RunSnapshotRedaction|FailureLogsBoundedOwnedOnly|FailureLogsKeepCompletedPeersOnTimeout|"
        "ConsoleCollectionVerifiesGeneratedConfigurationAndRedactsAtSource|SSHCommandRejectsInsecurePasswordFile|"
        "DiskAuthorizationBeforeRunDirectoryAndAcquire|ReleaseIsFrozenSubsetOfFull|"
        "ScenarioRollupDoesNotRelaxRelease|ScenarioVerdictsAndDenominator|RejectScenarioEvidenceDrift|"
        "DiagnosticOnlyRates|FullPlan|WorkerInputs|ScenarioStartsUseStepsAndAttemptKind|"
        "ReleaseRequiresExecutedPassAndConfirmedRelease|ChildCannotRewriteCheckListOrClaimAnotherLease)$",
        "./internal/cases", "./internal/config", "./internal/cli", "./internal/suiteindex", "./internal/runner", "./internal/regression",
        "./internal/report", "./internal/evidence", "./internal/cachepath", "./internal/executor", "./internal/drivers/posix",
        "./internal/fault/external")
    run(go, "test", "-buildvcs=false", "-count=1", "-run",
        "^Test(Recovery|RecoverAbandonedPort|AutoRecovery|ProgressSurvivesControllerKill|"
        "ConcurrentProgressAndPersistenceFailure|FinalProgressFailure|TimeoutRetainsProof|PureCachePilot)",
        "./internal/envlock", "./internal/portlease", "./internal/drivers/dingofs",
        "./internal/runner", "./internal/cli")
    run(go, "run", "-buildvcs=false", "./cmd/dingofs-test-runner-suite-doc", "--check")
    with tempfile.TemporaryDirectory(prefix="dingofs-quality-") as temp:
        binary = Path(temp) / "runner"
        run(go, "build", "-buildvcs=false", "-o", binary, "./cmd/dingofs-test-runner")
        run(sys.executable, "tools/test_cluster40_fast.py", "--runner", binary)
        run(sys.executable, "tools/check_scenario_design.py", "--runner", binary)
        run(sys.executable, "tools/review_test_matrix.py", "--runner", binary, "--verify-retests")
        run(sys.executable, "tools/check_dev_modules.py", "--runner", binary)
        for inventory in ("16-tikv", "40-dingofs"):
            run(binary, "validate", "--environment", f"configs/environments/{inventory}.yaml")
        run(binary, "validate", "--run-file", "configs/runs/client/integration.yaml", capture=True)
        reports = {"cases": json.loads(run(binary, "cases", "audit", capture=True))}
        for name in ("regular", "full", "release", "cluster40-process-fault"):
            manifest = "fault/worker-process-fault" if name == "cluster40-process-fault" else name
            flags = ["--strict-coverage"] if name == "regular" else []
            reports[name] = json.loads(run(
                binary, "plan", "--dry-run", "--run-file", f"configs/runs/{manifest}.yaml",
                "--environment", "configs/environments/40-dingofs.yaml", *flags, capture=True))
        reports["cross-client-visibility"] = json.loads(run(
            binary, "plan", "--dry-run", "--strict-coverage",
            "--config", "configs/suites/consistency/visibility.yaml", "--suite", "cross-client-visibility",
            "--environment", "configs/environments/40-dingofs.yaml", capture=True))
    full, required = reports["full"], reports["release"]
    check_plan_counts((ROOT / "docs/regression-quality.md").read_text(encoding="utf-8"), reports)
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
    audit = resource_audit(full)
    audit_file = ROOT / "docs/generated/resource-audit.csv"
    if args.write_resource_audit:
        audit_file.write_bytes(audit)
    elif not audit_file.exists() or audit_file.read_bytes() != audit:
        raise SystemExit("资源隔离计划变化，请核对后用 --write-resource-audit 更新")
    matrix = case_matrix(full, reports["cross-client-visibility"])
    target = ROOT / "docs/generated/case-profile-matrix.csv"
    if args.write_case_matrix:
        target.write_bytes(matrix)
    elif not target.exists() or target.read_bytes() != matrix:
        raise SystemExit("Case × Profile 计划变化，请核对后用 --write-case-matrix 更新")
    for name, content in coverage_artifacts(reports["cases"], full).items():
        target = ROOT / "docs/generated" / name
        if args.write_coverage_audit:
            target.write_bytes(content)
        elif not target.exists() or target.read_bytes() != content:
            raise SystemExit(f"{name} 变化，请核对后用 --write-coverage-audit 更新")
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
