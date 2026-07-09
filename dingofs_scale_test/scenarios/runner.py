import json
import re

from dingofs_scale_test.scenarios.renderer import render
from dingofs_scale_test.scenarios.schema import validate_scenario
from dingofs_scale_test.utils.shell import quote


class ScenarioRunner:
    def __init__(self, ctx, events):
        self.ctx = ctx
        self.events = events
        self.results = []

    def run(self, case: dict) -> None:
        validate_scenario(case)
        for step in case["steps"]:
            step_result = self._run_step(step)
            if step_result is not None:
                self.results.append(step_result)
        self._run_assertions(case.get("assertions", []))

    def _run_step(self, step: dict):
        self.events.write("scenario_step_started", {"name": step["name"]})
        rendered = render(step, self._render_context())
        target = self._step_target(rendered)
        if "shell" in rendered:
            action_type = "shell"
            result = self.ctx.executor.run(target, rendered["shell"], timeout=self.ctx.timeout.command)
        elif "workload" in rendered:
            action_type = "workload"
            result = self._run_workload(rendered, target)
        else:
            action_type = "chaos"
            result = self._run_chaos(rendered, target)
        self._write_step_artifacts(step["name"], rendered, result)
        self.events.write("scenario_step_finished", {"name": step["name"], "exit_code": getattr(result, "exit_code", 0)})
        return {"action_type": action_type, "result": result}

    def _run_workload(self, step: dict, target: str):
        binary = self.ctx.tools.ensure_workload_binary(step["workload"], target=target)
        args = step.get("args", {})
        parts = [quote(binary), quote(step["command"])]
        for key, value in args.items():
            if isinstance(value, bool):
                if value:
                    parts.append(f"--{key.replace('_', '-')}")
            else:
                parts.append(f"--{key.replace('_', '-')}")
                parts.append(quote(value))
        command = " ".join(parts)
        return self.ctx.executor.run(target, command, timeout=self.ctx.timeout.case)

    def _run_chaos(self, step: dict, target: str):
        action = step["chaos"]["action"]
        result = self.ctx.chaos.inject(action, target, timeout=self.ctx.timeout.command)
        if step["chaos"].get("recover", False):
            self.ctx.assertions.exit_code_zero(result)
            result = self.ctx.chaos.recover(target, timeout=self.ctx.timeout.command)
        return result

    def _step_target(self, step: dict) -> str:
        target_index = int(step.get("target_index", 0))
        if target_index < 0 or target_index >= len(self.ctx.targets):
            raise AssertionError(f"target_index {target_index} is out of range")
        return self.ctx.targets[target_index]["host"]

    def _run_assertions(self, assertions: list[dict | str]) -> None:
        for assertion in assertions:
            assertion_type = assertion if isinstance(assertion, str) else assertion.get("type")
            if assertion_type == "exit_code_zero":
                self.ctx.assertions.all_success([item["result"] for item in self.results])
            elif assertion_type == "workload_success":
                for item in self.results:
                    if item["action_type"] != "workload":
                        continue
                    result = item["result"]
                    self.ctx.assertions.exit_code_zero(result)
                    self.ctx.workload.parse_summary(result.stdout)
            elif assertion_type == "no_error_logs":
                continue
            else:
                raise AssertionError(f"unknown assertion type: {assertion_type}")

    def _render_context(self) -> dict:
        return {
            "target": self.ctx.target,
            "targets": self.ctx.targets,
            "workdir": self.ctx.workdir,
            "mount": self.ctx.mount,
            "logs": self.ctx.logs,
            "params": self.ctx.params,
        }

    def _write_step_artifacts(self, step_name: str, step: dict, result) -> None:
        artifact_dir = self.ctx.run_dir / "artifacts" / self.ctx.case_id / _safe_name(step_name)
        artifact_dir.mkdir(parents=True, exist_ok=True)
        (artifact_dir / "stdout.txt").write_text(getattr(result, "stdout", ""), encoding="utf-8")
        (artifact_dir / "stderr.txt").write_text(getattr(result, "stderr", ""), encoding="utf-8")
        metadata = {
            "case_id": self.ctx.case_id,
            "task_id": self.ctx.task_id,
            "step": step_name,
            "target": getattr(result, "target", self.ctx.target),
            "command": getattr(result, "command", ""),
            "exit_code": getattr(result, "exit_code", None),
            "rendered_step": step,
        }
        (artifact_dir / "result.json").write_text(json.dumps(metadata, indent=2, sort_keys=True), encoding="utf-8")


def _safe_name(value: str) -> str:
    safe = re.sub(r"[^A-Za-z0-9_.:-]+", "_", value.strip())
    return safe.strip("_") or "step"
