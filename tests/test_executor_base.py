from dingofs_scale_test.executors.base import CommandResult
from dingofs_scale_test.executors.ssh import SSHExecutor


class FakeSSHClient:
    def exec_command(self, command, timeout=None):
        class Stream:
            def __init__(self, value):
                self.value = value

            def read(self):
                return self.value

        class Channel:
            def recv_exit_status(self):
                return 0

        stdout = Stream(b"ok\n")
        stderr = Stream(b"")
        stdout.channel = Channel()
        return None, stdout, stderr


def test_ssh_executor_returns_command_result():
    executor = SSHExecutor(client_factory=lambda target: FakeSSHClient())
    result = executor.run("127.0.0.1", "echo ok", timeout=3)
    assert result == CommandResult(target="127.0.0.1", command="echo ok", exit_code=0, stdout="ok\n", stderr="")
