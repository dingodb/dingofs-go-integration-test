from dingofs_scale_test.config.schema import ClusterConfig, EnvConfig, NodeConfig, NodePaths, SshConfig
from dingofs_scale_test.executors.base import CommandResult
from dingofs_scale_test.precheck import EnvironmentPrechecker


class FakeExecutor:
    def __init__(self, results):
        self.results = list(results)
        self.commands = []

    def run(self, target, command, timeout):
        self.commands.append((target, command, timeout))
        return self.results.pop(0)


def _env():
    return EnvConfig(
        name="test-env",
        ssh=SshConfig(user="dingofs"),
        clusters=[
            ClusterConfig(
                name="c1",
                nodes=[
                    NodeConfig(
                        host="10.0.0.1",
                        roles=["client", "cache"],
                        paths=NodePaths(mount="/mnt/dingofs", workdir="/tmp/dingo-test", logs="/tmp/logs"),
                    )
                ],
            )
        ],
    )


def test_precheck_passes_when_mount_client_and_cache_exist():
    executor = FakeExecutor(
        [
            CommandResult("10.0.0.1", "mount", 0, "", ""),
            CommandResult("10.0.0.1", "client", 0, "123 /bin/dingo-client\n", ""),
            CommandResult("10.0.0.1", "cache", 0, "456 /bin/dingo-cache\n", ""),
        ]
    )

    report = EnvironmentPrechecker(executor).check(_env())

    assert report.passed
    assert executor.commands[0][1] == "test -d /mnt/dingofs && mountpoint -q /mnt/dingofs"


def test_precheck_reports_deployment_skill_hints():
    executor = FakeExecutor(
        [
            CommandResult("10.0.0.1", "mount", 1, "", ""),
            CommandResult("10.0.0.1", "client", 1, "", ""),
            CommandResult("10.0.0.1", "cache", 1, "", ""),
        ]
    )

    report = EnvironmentPrechecker(executor).check(_env())

    assert not report.passed
    assert [issue.hint for issue in report.issues] == [
        "deploy-distributed-client",
        "deploy-distributed-client",
        "deploy-distributed-cache",
    ]
