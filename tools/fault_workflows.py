"""Rebuild/check the self-contained Go fault workflow inputs against the pinned tree."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess

import yaml

ROOT = Path(__file__).resolve().parents[1]
DEFS = ROOT / "internal/cases/definitions/fault"
OUT = ROOT / "internal/fault/external/workflows.json"
PIN = "0b6204d87de15086e92bc9e9309d4f609ba04abd"


def compile_workflows(repo):
    def read(path):
        if not re.fullmatch(r"[a-zA-Z0-9_/-]+\.yaml", path):
            raise ValueError(path)
        return subprocess.check_output(["git", "--no-replace-objects", "-C", str(repo),
                                        "show", PIN + ":testcases/fault_test_cases/" + path])

    workflows = {}
    for definition in sorted(DEFS.glob("*.yaml")):
        case = yaml.safe_load(definition.read_text())
        params = case["parameters"]
        if "source" not in params:
            continue
        raw = read(params["source"])
        original = yaml.safe_load(raw)
        if (original["case_id"] != case["id"] or case["id"] in workflows
                or hashlib.sha256(raw).hexdigest() != params["source_sha256"]):
            raise ValueError(definition)
        steps = []
        for step in original["steps"]:
            if "include" in step:
                steps.extend(yaml.safe_load(read(step["include"])))
            else:
                steps.append(step)
        if [s["step_name"] for s in steps] != [s["operation"] for s in case["steps"]]:
            raise ValueError("step drift " + case["id"])
        data = dict(source_sha256=params["source_sha256"], steps=[
            dict(operation=s["step_name"], parameter=s["parameter"], verify=s.get("verify"))
            for s in steps])
        # Mirror reference.py's site override after verifying the original SHA.
        if params.get("filesystem_profile") == "s3_dns_fault":
            for step in data["steps"]:
                if step["operation"] == "setup_name_resolution_sandbox":
                    step["parameter"]["hostname"] = "minio-bj.dingofs.test"
        for key in ("expected_failure", "manual_execution_only", "real_execution_enabled",
                    "requires_external_chaos", "shared_cache_group", "cache_lifecycle",
                    "required_environment", "compatible_environments", "cache_mutating"):
            if key in original:
                data[key] = original[key]
        workflows[case["id"]] = data
    if len(workflows) != 84:
        raise ValueError("incomplete historical catalog")
    return workflows


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--legacy", type=Path, default=ROOT.parent / "auto/dingofs-integration-test")
    parser.add_argument("--write", action="store_true")
    args = parser.parse_args()
    data = compile_workflows(args.legacy)
    text = json.dumps(data, sort_keys=True, ensure_ascii=False, indent=2) + "\n"
    if args.write:
        OUT.write_text(text)
    if OUT.read_text() != text:
        raise SystemExit("workflow snapshot drift")
    print(len(data), "workflows,", sum(len(w["steps"]) for w in data.values()), "steps")
