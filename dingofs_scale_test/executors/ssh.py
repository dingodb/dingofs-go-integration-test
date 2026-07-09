from collections.abc import Callable
from pathlib import Path

from dingofs_scale_test.executors.base import CommandResult
from dingofs_scale_test.utils.shell import quote


class ParamikoClientFactory:
    def __init__(self, user: str, key_file: str | None = None, password: str | None = None, timeout: int = 20):
        self.user = user
        self.key_file = key_file
        self.password = password
        self.timeout = timeout

    def __call__(self, target: str):
        import paramiko

        client = paramiko.SSHClient()
        client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
        client.connect(
            hostname=target,
            username=self.user,
            key_filename=self.key_file,
            password=self.password,
            timeout=self.timeout,
        )
        return client


class SSHExecutor:
    def __init__(self, client_factory: Callable[[str], object]):
        self.client_factory = client_factory

    def run(self, target: str, command: str, timeout: int) -> CommandResult:
        client = self.client_factory(target)
        try:
            _, stdout, stderr = client.exec_command(command, timeout=timeout)
            exit_code = stdout.channel.recv_exit_status()
            return CommandResult(
                target=target,
                command=command,
                exit_code=exit_code,
                stdout=stdout.read().decode("utf-8", errors="replace"),
                stderr=stderr.read().decode("utf-8", errors="replace"),
            )
        except Exception as exc:
            raise RuntimeError(f"ssh command failed on {target}: {command}: {exc}") from exc
        finally:
            close = getattr(client, "close", None)
            if close:
                close()

    def run_parallel(self, commands: list[tuple[str, str]], timeout: int) -> list[CommandResult]:
        return [self.run(target, command, timeout) for target, command in commands]

    def put_file(self, target: str, local: str, remote: str) -> None:
        client = self.client_factory(target)
        try:
            sftp = client.open_sftp()
            try:
                parent = str(Path(remote).parent)
                self.run(target, f"mkdir -p {quote(parent)}", timeout=30)
                sftp.put(local, remote)
            finally:
                sftp.close()
        except Exception as exc:
            raise RuntimeError(f"ssh upload failed to {target}: {local} -> {remote}: {exc}") from exc
        finally:
            close = getattr(client, "close", None)
            if close:
                close()
