from pathlib import Path

import pytest

from dingofs_scale_test.core.runner import Runner
from dingofs_scale_test.executors.base import CommandResult
from dingofs_scale_test.scenarios.renderer import RenderError, render
from dingofs_scale_test.scenarios.schema import ScenarioValidationError, validate_scenario


class RecordingExecutor:
    def __init__(self):
        self.commands = []

    def run(self, target, command, timeout):
        self.commands.append((target, command, timeout))
        return CommandResult(target=target, command=command, exit_code=0, stdout='{"success":true}\n', stderr="")


def test_render_resolves_nested_values():
    rendered = render("{workdir}/{params.name}", {"workdir": "/tmp/w", "params": {"name": "case"}})
    assert rendered == "/tmp/w/case"


def test_render_rejects_unknown_value():
    with pytest.raises(RenderError, match="unknown scenario variable"):
        render("{params.missing}", {"params": {}})


def test_validate_scenario_requires_one_action():
    with pytest.raises(ScenarioValidationError, match="exactly one action"):
        validate_scenario({"id": "bad", "steps": [{"name": "bad", "shell": "echo ok", "workload": "fs"}]})


def test_runner_executes_yaml_scenario(tmp_path):
    suite_dir = tmp_path / "scenario_suite"
    suite_dir.mkdir()
    (suite_dir / "suite.yaml").write_text(
        """
name: scenario
cases:
  - id: scenario_case
    params:
      files: 3
      dir: "{workdir}/scenario"
    resources:
      roles: [client]
      count: 1
    steps:
      - name: create files
        workload: fs_workload
        command: create
        args:
          dir: "{params.dir}"
          files: "{params.files}"
          json: true
    assertions:
      - type: workload_success
""",
        encoding="utf-8",
    )

    executor = RecordingExecutor()
    result = Runner(base_dir=tmp_path / "runs", executor=executor).run(
        suite_path=suite_dir / "suite.yaml",
        env_name="example",
        profile_name="smoke",
    )

    assert result.status.value == "passed"
    assert executor.commands[0][1].endswith("fs_workload create --dir /tmp/dingo-test/scenario --files 3 --json")
    events = next((tmp_path / "runs").glob("*/events.jsonl")).read_text(encoding="utf-8")
    assert "scenario_started" in events
    assert "scenario_step_started" in events


def test_scale_suite_is_yaml_scenario():
    from dingofs_scale_test.suites.loader import load_suite

    suite = load_suite(Path("suites/scale/suite.yaml"))
    case_ids = {case["id"] for case in suite["cases"]}
    assert case_ids == {
        "scale_create_small_files",
        "scale_large_directory_create_verify",
        "scale_create_medium_files",
        "scale_large_directory_5k_create_verify",
        "scale_mixed_io",
        "scale_mixed_io_high_concurrency",
        "scale_rename_consistency_serial",
        "scale_rename_consistency_concurrent",
        "scale_rename_consistency_stress",
        "scale_write_rename",
        "scale_write_read_rename",
        "scale_write_read_stat_rename",
        "scale_write_read_stat_rename_list",
        "scale_write_read_stat_rename_list_stress",
        "scale_multi_client_independent_dirs",
        "scale_multi_client_cross_visibility",
        "scale_multi_client_rename_visibility",
        "scale_create_verify_cleanup",
    }
    for case in suite["cases"]:
        assert "steps" in case
        assert case["steps"][0]["workload"] == "fs_workload"
        assert "module" not in case


def test_scale_suite_commands_are_rendered_from_yaml():
    from dingofs_scale_test.core.runner import Runner

    executor = RecordingExecutor()
    result = Runner(base_dir=Path("/tmp/dingo-scale-suite-test"), executor=executor).run(
        suite_path=Path("suites/scale/suite.yaml"),
        env_name="example",
        profile_name="smoke",
    )

    commands = [command for _, command, _ in executor.commands]
    assert result.status.value == "passed"
    assert any(command.endswith("fs_workload create --dir /mnt/dingofs/dingo-scale/scale-large-directory --files 500 --concurrency 8 --json") for command in commands)
    assert any(command.endswith("fs_workload create --dir /mnt/dingofs/dingo-scale/scale-create-medium --files 2000 --concurrency 16 --json") for command in commands)
    assert any(command.endswith("fs_workload create --dir /mnt/dingofs/dingo-scale/scale-large-directory-5k --files 5000 --concurrency 16 --json") for command in commands)
    assert any(command.endswith("fs_workload mixed --dir /mnt/dingofs/dingo-scale/scale-mixed-io --files 100 --concurrency 4 --json") for command in commands)
    assert any(command.endswith("fs_workload mixed --dir /mnt/dingofs/dingo-scale/scale-mixed-io-high-concurrency --files 1000 --concurrency 32 --json") for command in commands)
    assert any(command.endswith("fs_workload rename --dir /mnt/dingofs/dingo-scale/scale-rename-serial --files 100 --concurrency 1 --json") for command in commands)
    assert any(command.endswith("fs_workload rename --dir /mnt/dingofs/dingo-scale/scale-rename-concurrent --files 100 --concurrency 4 --json") for command in commands)
    assert any(command.endswith("fs_workload rename --dir /mnt/dingofs/dingo-scale/scale-rename-stress --files 1000 --concurrency 32 --trace-rename --json") for command in commands)
    assert any(command.endswith("fs_workload write_rename --dir /mnt/dingofs/dingo-scale/scale-write-rename --files 100 --concurrency 4 --json") for command in commands)
    assert any(command.endswith("fs_workload write_read_rename --dir /mnt/dingofs/dingo-scale/scale-write-read-rename --files 100 --concurrency 4 --json") for command in commands)
    assert any(command.endswith("fs_workload write_read_stat_rename --dir /mnt/dingofs/dingo-scale/scale-write-read-stat-rename --files 100 --concurrency 4 --json") for command in commands)
    assert any(command.endswith("fs_workload write_read_stat_rename_list --dir /mnt/dingofs/dingo-scale/scale-write-read-stat-rename-list --files 100 --concurrency 4 --trace-rename --json") for command in commands)
    assert any(command.endswith("fs_workload write_read_stat_rename_list --dir /mnt/dingofs/dingo-scale/scale-write-read-stat-rename-list-stress --files 1000 --concurrency 32 --trace-rename --rename-delay-seconds 5 --json") for command in commands)
    assert any(target == "127.0.0.2" and command.endswith("fs_workload verify --dir /mnt/dingofs/dingo-scale/scale-multi-client-cross-visibility --files 1000 --json") for target, command, _ in executor.commands)
    assert any(target == "127.0.0.3" and command.endswith("fs_workload verify --dir /mnt/dingofs/dingo-scale/scale-multi-client-rename-visibility --files 500 --json") for target, command, _ in executor.commands)
    assert any(command.endswith("fs_workload cleanup --dir /mnt/dingofs/dingo-scale/scale-cleanup --json") for command in commands)
    assert any("find /tmp/dingo-test/logs -type f -mmin -120" in command for command in commands)


def test_scenario_writes_step_artifacts(tmp_path):
    suite_dir = tmp_path / "scenario_suite"
    suite_dir.mkdir()
    (suite_dir / "suite.yaml").write_text(
        """
name: scenario
cases:
  - id: scenario_case
    resources: {roles: [client], count: 1}
    steps:
      - name: shell step
        shell: "echo ok"
    assertions:
      - type: exit_code_zero
""",
        encoding="utf-8",
    )
    result = Runner(base_dir=tmp_path / "runs").run(suite_dir / "suite.yaml", "example", "smoke")
    artifact = tmp_path / "runs" / result.id / "artifacts" / "scenario_case" / "shell_step"
    assert (artifact / "stdout.txt").read_text(encoding="utf-8") == "ok\n"
    assert '"exit_code": 0' in (artifact / "result.json").read_text(encoding="utf-8")
