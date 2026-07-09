from dataclasses import dataclass
import subprocess
from typing import Protocol


@dataclass(frozen=True)
class CommandResult:
    target: str
    command: str
    exit_code: int
    stdout: str
    stderr: str


class Executor(Protocol):
    def run(self, target: str, command: str, timeout: int) -> CommandResult:
        ...

    def put_file(self, target: str, local: str, remote: str) -> None:
        ...


class LocalExecutor:
    def run(self, target: str, command: str, timeout: int) -> CommandResult:
        completed = subprocess.run(
            command,
            shell=True,
            check=False,
            capture_output=True,
            text=True,
            timeout=timeout,
        )
        return CommandResult(
            target=target,
            command=command,
            exit_code=completed.returncode,
            stdout=completed.stdout,
            stderr=completed.stderr,
        )

    def run_parallel(self, commands: list[tuple[str, str]], timeout: int) -> list[CommandResult]:
        return [self.run(target, command, timeout) for target, command in commands]

    def put_file(self, target: str, local: str, remote: str) -> None:
        import shutil

        shutil.copyfile(local, remote)
