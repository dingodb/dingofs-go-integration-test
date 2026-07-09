from pathlib import Path

from dingofs_scale_test.core.runner import Runner
from dingofs_scale_test.core.runner import ToolResolver
from dingofs_scale_test.executors.base import CommandResult


def test_runner_creates_artifacts(tmp_path):
    result = Runner(base_dir=tmp_path).run(
        suite_path=Path("suites/smoke/suite.yaml"),
        env_name="example",
        profile_name="smoke",
    )
    assert result.status.value == "passed"
    assert (tmp_path / result.id / "run.json").exists()
    assert (tmp_path / result.id / "junit.xml").exists()
    assert (tmp_path / result.id / "summary.md").exists()
    assert result.end_time is not None


def test_runner_uses_unique_run_ids(tmp_path):
    first = Runner(base_dir=tmp_path).run(
        suite_path=Path("suites/smoke/suite.yaml"),
        env_name="example",
        profile_name="smoke",
    )
    second = Runner(base_dir=tmp_path).run(
        suite_path=Path("suites/smoke/suite.yaml"),
        env_name="example",
        profile_name="smoke",
    )
    assert first.id != second.id
    assert (tmp_path / first.id / "events.jsonl").exists()
    assert (tmp_path / second.id / "events.jsonl").exists()


def test_runner_executes_case_function_and_records_event(tmp_path):
    result = Runner(base_dir=tmp_path).run(
        suite_path=Path("suites/smoke/suite.yaml"),
        env_name="example",
        profile_name="smoke",
    )
    events = (tmp_path / result.id / "events.jsonl").read_text(encoding="utf-8")
    assert "case_function_started" in events
    assert "suites.smoke.cases.basic" in events


class FailingExecutor:
    def run(self, target, command, timeout):
        return CommandResult(target=target, command=command, exit_code=1, stdout="", stderr="boom")


class UploadRecordingExecutor:
    def __init__(self):
        self.commands = []
        self.uploads = []

    def run(self, target, command, timeout):
        self.commands.append(command)
        return CommandResult(target=target, command=command, exit_code=0, stdout="", stderr="")

    def put_file(self, target, local, remote):
        self.uploads.append((target, local, remote))


def test_runner_marks_assertion_failure(tmp_path):
    result = Runner(base_dir=tmp_path, executor=FailingExecutor()).run(
        suite_path=Path("suites/smoke/suite.yaml"),
        env_name="example",
        profile_name="smoke",
    )
    task_json = (tmp_path / result.id / "tasks" / "smoke_basic.json").read_text(encoding="utf-8")
    assert result.status.value == "failed"
    assert "assertion_failure" in result.failures[0]["category"]
    assert '"status": "failed"' in task_json


def test_runner_inspect_and_rerun_failed(tmp_path):
    runner = Runner(base_dir=tmp_path, executor=FailingExecutor())
    result = runner.run(
        suite_path=Path("suites/smoke/suite.yaml"),
        env_name="example",
        profile_name="smoke",
    )
    inspected = runner.inspect(result.id)
    failed = runner.rerun_failed(result.id)
    assert inspected["status"] == "failed"
    assert [task.id for task in failed] == ["smoke_basic"]


def test_runner_passes_suite_params_to_case(tmp_path):
    suite_dir = tmp_path / "custom_suite"
    package_dir = tmp_path / "custom_cases"
    suite_dir.mkdir()
    package_dir.mkdir()
    (package_dir / "__init__.py").write_text("", encoding="utf-8")
    (package_dir / "case.py").write_text(
        """
def test_params(ctx):
    assert ctx.params == {'value': 7}
""",
        encoding="utf-8",
    )
    (suite_dir / "suite.yaml").write_text(
        """
name: custom
cases:
  - id: params_case
    module: custom_cases.case
    function: test_params
    params: {value: 7}
    resources: {roles: [client], count: 1}
""",
        encoding="utf-8",
    )

    import sys

    sys.path.insert(0, str(tmp_path))
    try:
        result = Runner(base_dir=tmp_path / "runs").run(
            suite_path=suite_dir / "suite.yaml",
            env_name="example",
            profile_name="smoke",
        )
    finally:
        sys.path.remove(str(tmp_path))
    assert result.status.value == "passed"


def test_tool_resolver_uploads_local_workload_binary(tmp_path):
    root = tmp_path / "root"
    binary = root / "workloads" / "fs_workload" / "bin" / "fs_workload"
    binary.parent.mkdir(parents=True)
    binary.write_text("binary", encoding="utf-8")
    executor = UploadRecordingExecutor()

    resolved = ToolResolver(root, executor, "10.0.0.1", "/tmp/dingo-test").ensure_workload_binary("fs_workload")

    assert resolved == "/tmp/dingo-test/bin/fs_workload"
    assert executor.uploads == [("10.0.0.1", str(binary), "/tmp/dingo-test/bin/fs_workload")]
    assert executor.commands == ["mkdir -p /tmp/dingo-test/bin", "chmod +x /tmp/dingo-test/bin/fs_workload"]
