from dingofs_scale_test.adapters.chaos import ChaosAdapter
from dingofs_scale_test.adapters.dingofs import DingoFSAdapter
from dingofs_scale_test.executors.base import CommandResult


class FakeExecutor:
    def run(self, target, command, timeout):
        return CommandResult(target=target, command=command, exit_code=0, stdout="ok", stderr="")


def test_dingofs_health_uses_executor():
    adapter = DingoFSAdapter(executor=FakeExecutor())
    result = adapter.health_check("127.0.0.1")
    assert result.exit_code == 0
    assert "dingo" in result.command


def test_chaos_adapter_invokes_external_command():
    adapter = ChaosAdapter(executor=FakeExecutor(), command="/bin/chaosctl")
    result = adapter.inject("kill_cache", "127.0.0.1", timeout=5)
    assert result.command == "/bin/chaosctl inject kill_cache --target 127.0.0.1"


def test_chaos_adapter_quotes_command_with_args():
    adapter = ChaosAdapter(executor=FakeExecutor(), command="/bin/chaosctl --config '/tmp/a b.yaml'")
    result = adapter.inject("kill cache", "127.0.0.1", timeout=5)
    assert result.command == "/bin/chaosctl --config '/tmp/a b.yaml' inject 'kill cache' --target 127.0.0.1"
