from dataclasses import dataclass, field
import re

from dingofs_scale_test.config.schema import EnvConfig, NodeConfig
from dingofs_scale_test.executors.base import CommandResult
from dingofs_scale_test.utils.shell import quote


CLIENT_PROCESS_PATTERN = "dingo-client|dingo-fuse"
CACHE_PROCESS_PATTERN = "dingo-cache"


@dataclass
class PrecheckIssue:
    host: str
    check: str
    message: str
    hint: str


@dataclass
class PrecheckReport:
    env: str
    issues: list[PrecheckIssue] = field(default_factory=list)

    @property
    def passed(self) -> bool:
        return not self.issues


class EnvironmentPrechecker:
    def __init__(self, executor):
        self.executor = executor

    def check(self, env: EnvConfig, timeout: int = 30) -> PrecheckReport:
        report = PrecheckReport(env=env.name)
        for cluster in env.clusters:
            for node in cluster.nodes:
                self._check_mountpoint(node, report, timeout)
                if "client" in node.roles:
                    self._check_process(node, CLIENT_PROCESS_PATTERN, "client_process", "deploy-distributed-client", report, timeout)
                if "cache" in node.roles:
                    self._check_process(node, CACHE_PROCESS_PATTERN, "cache_process", "deploy-distributed-cache", report, timeout)
        return report

    def _check_mountpoint(self, node: NodeConfig, report: PrecheckReport, timeout: int) -> None:
        mount = quote(node.paths.mount)
        result = self.executor.run(node.host, f"test -d {mount} && mountpoint -q {mount}", timeout=timeout)
        if result.exit_code != 0:
            report.issues.append(
                PrecheckIssue(
                    host=node.host,
                    check="mountpoint",
                    message=f"{node.paths.mount} is not a mounted filesystem",
                    hint="deploy-distributed-client",
                )
            )

    def _check_process(
        self,
        node: NodeConfig,
        pattern: str,
        check_name: str,
        hint: str,
        report: PrecheckReport,
        timeout: int,
    ) -> None:
        result = self.executor.run(node.host, f"pgrep -af {quote(pattern)}", timeout=timeout)
        if result.exit_code != 0 or not _has_process_match(result, pattern):
            report.issues.append(
                PrecheckIssue(
                    host=node.host,
                    check=check_name,
                    message=f"no running process matched {pattern}",
                    hint=hint,
                )
            )


def _has_process_match(result: CommandResult, pattern: str) -> bool:
    ignored = ("pgrep -af", "precheck_env.py")
    expression = re.compile(pattern)
    for line in result.stdout.splitlines():
        if expression.search(line) and not any(item in line for item in ignored):
            return True
    return False
