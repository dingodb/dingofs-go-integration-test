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


def test_cli_run_defaults_to_local_executor():
    result = CliRunner().invoke(app, ["run", "--suite", "smoke", "--env", "example", "--profile", "smoke"])
    assert result.exit_code == 0
    assert "Status: passed" in result.output
