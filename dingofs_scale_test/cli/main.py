from pathlib import Path
import json

import typer

from dingofs_scale_test.core.runner import Runner
from dingofs_scale_test.config.loader import load_env
from dingofs_scale_test.executors.base import LocalExecutor
from dingofs_scale_test.executors.ssh import ParamikoClientFactory, SSHExecutor
from dingofs_scale_test.precheck import EnvironmentPrechecker

app = typer.Typer(help="DingoFS special test automation framework")


@app.command()
def run(
    suite: str = typer.Option(..., "--suite"),
    env: str = typer.Option(..., "--env"),
    profile: str = typer.Option(..., "--profile"),
    executor: str = typer.Option("local", "--executor"),
) -> None:
    runner = Runner(executor=_build_executor(env, executor))
    result = runner.run(Path("suites") / suite / "suite.yaml", env, profile)
    typer.echo(f"Run: {result.id}")
    typer.echo(f"Status: {result.status.value}")
    typer.echo(f"Artifacts: {result.artifact_dir}")


@app.command("list")
def list_suites() -> None:
    typer.echo("suites: smoke, scale, chaos, soak")


@app.command()
def inspect(run_id: str) -> None:
    typer.echo(json.dumps(Runner().inspect(run_id), indent=2))


@app.command()
def resume(run_id: str) -> None:
    tasks = Runner().resume(run_id)
    typer.echo(f"resume {run_id}: {len(tasks)} pending/running tasks")
    for task in tasks:
        typer.echo(f"{task.id}: {task.status.value}")


@app.command()
def rerun(run_id: str, failed: bool = typer.Option(False, "--failed")) -> None:
    tasks = Runner().rerun_failed(run_id) if failed else []
    typer.echo(f"rerun {run_id}: {len(tasks)} selected tasks")
    for task in tasks:
        typer.echo(f"{task.id}: {task.status.value}")


@app.command()
def precheck(
    env: str = typer.Option(..., "--env"),
    executor: str = typer.Option("ssh", "--executor"),
    timeout: int = typer.Option(30, "--timeout"),
) -> None:
    config = load_env(Path("envs") / f"{env}.yaml")
    selected_executor = _build_executor(env, executor) or LocalExecutor()
    report = EnvironmentPrechecker(selected_executor).check(config, timeout=timeout)
    if report.passed:
        typer.echo(f"precheck passed: {report.env}")
        raise typer.Exit(0)

    typer.echo(f"precheck failed: {report.env}")
    for issue in report.issues:
        typer.echo(f"- {issue.host} {issue.check}: {issue.message}; prepare with {issue.hint}")
    raise typer.Exit(1)


def _build_executor(env_name: str, executor_name: str):
    if executor_name == "local":
        return None
    if executor_name != "ssh":
        raise ValueError(f"unknown executor: {executor_name}")
    env = load_env(Path("envs") / f"{env_name}.yaml")
    password = None
    if "/" in env.ssh.user:
        user, password = env.ssh.user.split("/", 1)
    else:
        user = env.ssh.user
    return SSHExecutor(
        ParamikoClientFactory(
            user=user,
            key_file=env.ssh.key_file,
            password=password,
            timeout=env.ssh.timeout_sec,
        )
    )
