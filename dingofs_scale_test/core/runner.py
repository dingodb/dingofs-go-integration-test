import importlib
import json
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path
from types import SimpleNamespace

from dingofs_scale_test.adapters.chaos import ChaosAdapter
from dingofs_scale_test.adapters.workload import WorkloadAdapter
from dingofs_scale_test.assertions.basic import BasicAssertions
from dingofs_scale_test.artifacts.manager import ArtifactManager
from dingofs_scale_test.config.loader import load_env, load_profile
from dingofs_scale_test.core.events import EventWriter
from dingofs_scale_test.core.models import Run, RunStatus, Task, TaskStatus
from dingofs_scale_test.core.scheduler import Scheduler
from dingofs_scale_test.core.state import RunStateStore
from dingofs_scale_test.executors.base import LocalExecutor
from dingofs_scale_test.reporters.allure import write_allure_results
from dingofs_scale_test.reporters.junit import write_junit
from dingofs_scale_test.reporters.summary import write_summary
from dingofs_scale_test.resources.inventory import Inventory
from dingofs_scale_test.scenarios.renderer import render
from dingofs_scale_test.scenarios.runner import ScenarioRunner
from dingofs_scale_test.suites.loader import load_suite
from dingofs_scale_test.utils.shell import quote


@dataclass
class CaseContext:
    executor: object
    target: str
    targets: list[dict]
    workdir: str
    mount: str
    logs: str
    timeout: object
    params: dict
    assertions: BasicAssertions
    workload: WorkloadAdapter
    chaos: ChaosAdapter
    tools: object
    run_dir: Path
    task_id: str
    case_id: str


class ToolResolver:
    def __init__(self, root: Path, executor, target: str, workdir: str):
        self.root = root
        self.executor = executor
        self.target = target
        self.workdir = workdir

    def ensure_workload_binary(self, name: str, target: str | None = None) -> str:
        target = target or self.target
        local_binary = self.root / "workloads" / name / "bin" / name
        if local_binary.exists():
            remote_binary = f"{self.workdir}/bin/{name}"
            put_file = getattr(self.executor, "put_file", None)
            if put_file:
                self.executor.run(target, f"mkdir -p {quote(self.workdir + '/bin')}", timeout=30)
                put_file(target, str(local_binary), remote_binary)
                self.executor.run(target, f"chmod +x {quote(remote_binary)}", timeout=30)
                return remote_binary
            return str(local_binary)
        return name


class Runner:
    def __init__(self, base_dir: Path = Path("runs"), root_dir: Path = Path("."), executor=None):
        self.base_dir = base_dir
        self.root_dir = root_dir
        self.executor = executor or LocalExecutor()

    def run(self, suite_path: Path, env_name: str, profile_name: str, only_task_ids: set[str] | None = None) -> Run:
        env = load_env(self.root_dir / "envs" / f"{env_name}.yaml")
        profile = load_profile(self.root_dir / "profiles" / f"{profile_name}.yaml")
        suite = load_suite(suite_path)
        run_id = f"{datetime.now(timezone.utc).strftime('%Y%m%d%H%M%S%f')}-{suite['name']}-{env_name}-{profile_name}"
        run_dir = ArtifactManager(self.base_dir).create_run_dir(run_id)
        store = RunStateStore(run_dir)
        events = EventWriter(run_dir)
        run = Run(
            id=run_id,
            suite=suite["name"],
            env=env_name,
            profile=profile_name,
            status=RunStatus.RUNNING,
            artifact_dir=run_dir,
        )
        store.write_run(run)
        tasks = Scheduler().plan(suite)
        if only_task_ids is not None:
            tasks = [task for task in tasks if task.id in only_task_ids]
        case_by_id = {case["id"]: case for case in suite.get("cases", [])}
        inventory = Inventory.from_env(env)
        for task in tasks:
            events.write("task_started", {"task_id": task.id})
            task.status = TaskStatus.RUNNING
            store.write_task(task)
            try:
                self._execute_case(case_by_id[task.case_id], inventory, profile, env, events, run_dir, task.id)
                task.status = TaskStatus.PASSED
            except AssertionError as exc:
                task.status = TaskStatus.FAILED
                run.failures.append({"task_id": task.id, "category": "assertion_failure", "message": str(exc)})
            except Exception as exc:
                task.status = TaskStatus.BROKEN
                run.failures.append({"task_id": task.id, "category": "test_error", "message": str(exc)})
            store.write_task(task)
            events.write("task_finished", {"task_id": task.id, "status": task.status.value})
        run.status = RunStatus.PASSED if tasks and all(task.status == TaskStatus.PASSED for task in tasks) else RunStatus.FAILED
        run.end_time = datetime.now(timezone.utc)
        store.write_run(run)
        write_junit(run_dir / "junit.xml", run, tasks)
        write_allure_results(run_dir / "allure-results", tasks)
        write_summary(run_dir / "summary.md", run, tasks)
        return run

    def _execute_case(self, case: dict, inventory: Inventory, profile, env, events: EventWriter, run_dir: Path, task_id: str) -> None:
        resources = case.get("resources", {})
        selected = inventory.select(resources.get("roles", ["client"]), int(resources.get("count", 1)))
        node = selected[0]
        chaos_command = env.tools.get("chaos").command if env.tools.get("chaos") else "/bin/true"
        targets = [
            {
                "host": selected_node.host,
                "mount": selected_node.paths.mount,
                "workdir": selected_node.paths.workdir,
                "logs": selected_node.paths.logs,
                "labels": selected_node.labels,
            }
            for selected_node in selected
        ]
        params = render(
            dict(case.get("params", {})),
            {
                "target": node.host,
                "targets": targets,
                "workdir": node.paths.workdir,
                "mount": node.paths.mount,
                "params": dict(case.get("params", {})),
            },
        )
        ctx = CaseContext(
            executor=self.executor,
            target=node.host,
            targets=targets,
            workdir=node.paths.workdir,
            mount=node.paths.mount,
            logs=node.paths.logs,
            timeout=SimpleNamespace(case=profile.timeouts.case_sec, command=profile.timeouts.command_sec),
            params=params,
            assertions=BasicAssertions(),
            workload=WorkloadAdapter(),
            chaos=ChaosAdapter(self.executor, chaos_command),
            tools=ToolResolver(self.root_dir, self.executor, node.host, node.paths.workdir),
            run_dir=run_dir,
            task_id=task_id,
            case_id=case["id"],
        )
        if "steps" in case:
            events.write("scenario_started", {"case_id": case["id"]})
            ScenarioRunner(ctx, events).run(case)
            return
        module = importlib.import_module(case["module"])
        function = getattr(module, case["function"])
        events.write("case_function_started", {"case_id": case["id"], "module": case["module"], "function": case["function"]})
        function(ctx)

    def inspect(self, run_id: str) -> dict:
        run_path = self.base_dir / run_id / "run.json"
        return json.loads(run_path.read_text(encoding="utf-8"))

    def resume(self, run_id: str) -> list[Task]:
        run = self.inspect(run_id)
        store = RunStateStore(self.base_dir / run_id)
        selected = store.load_tasks(status=TaskStatus.PENDING) + store.load_tasks(status=TaskStatus.RUNNING)
        if not selected:
            return []
        new_run = self.run(
            self.root_dir / "suites" / run["suite"] / "suite.yaml",
            run["env"],
            run["profile"],
            only_task_ids={task.id for task in selected},
        )
        return RunStateStore(Path(new_run.artifact_dir)).load_tasks()

    def rerun_failed(self, run_id: str) -> list[Task]:
        run = self.inspect(run_id)
        store = RunStateStore(self.base_dir / run_id)
        selected = store.load_tasks(status=TaskStatus.FAILED) + store.load_tasks(status=TaskStatus.BROKEN)
        if not selected:
            return []
        new_run = self.run(
            self.root_dir / "suites" / run["suite"] / "suite.yaml",
            run["env"],
            run["profile"],
            only_task_ids={task.id for task in selected},
        )
        return RunStateStore(Path(new_run.artifact_dir)).load_tasks()
