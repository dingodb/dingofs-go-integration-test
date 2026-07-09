from typer.testing import CliRunner

from dingofs_scale_test.cli.main import app


def test_cli_lists_commands():
    result = CliRunner().invoke(app, ["--help"])
    assert result.exit_code == 0
    assert "run" in result.output
    assert "list" in result.output
    assert "inspect" in result.output
    assert "resume" in result.output
    assert "rerun" in result.output
    assert "precheck" in result.output


def test_cli_run_defaults_to_local_executor():
    result = CliRunner().invoke(app, ["run", "--suite", "smoke", "--env", "example", "--profile", "smoke"])
    assert result.exit_code == 0
    assert "Status: passed" in result.output


def test_cli_precheck_reports_local_failure():
    result = CliRunner().invoke(app, ["precheck", "--env", "example", "--executor", "local"])
    assert result.exit_code == 1
    assert "precheck failed: example" in result.output
    assert "mountpoint" in result.output
