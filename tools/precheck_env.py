#!/usr/bin/env python3
from pathlib import Path
import argparse
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from dingofs_scale_test.cli.main import _build_executor
from dingofs_scale_test.config.loader import load_env
from dingofs_scale_test.executors.base import LocalExecutor
from dingofs_scale_test.precheck import EnvironmentPrechecker


def main() -> int:
    parser = argparse.ArgumentParser(description="Check that an environment is ready for DingoFS scale tests.")
    parser.add_argument("--env", required=True, help="Environment name without .yaml")
    parser.add_argument("--executor", default="ssh", choices=["local", "ssh"])
    parser.add_argument("--timeout", type=int, default=30)
    args = parser.parse_args()

    env = load_env(Path("envs") / f"{args.env}.yaml")
    executor = _build_executor(args.env, args.executor) or LocalExecutor()
    report = EnvironmentPrechecker(executor).check(env, timeout=args.timeout)
    if report.passed:
        print(f"precheck passed: {report.env}")
        return 0

    print(f"precheck failed: {report.env}")
    for issue in report.issues:
        print(f"- {issue.host} {issue.check}: {issue.message}; prepare with {issue.hint}")
    return 1


if __name__ == "__main__":
    sys.exit(main())
