import json
from pathlib import Path

from dingofs_scale_test.core.models import Run, Task, TaskStatus


class RunStateStore:
    def __init__(self, run_dir: Path):
        self.run_dir = run_dir

    def write_run(self, run: Run) -> None:
        path = self.run_dir / "run.json"
        path.write_text(run.model_dump_json(indent=2), encoding="utf-8")

    def write_task(self, task: Task) -> None:
        path = self.run_dir / "tasks" / f"{task.id}.json"
        path.write_text(task.model_dump_json(indent=2), encoding="utf-8")

    def load_tasks(self, status: TaskStatus | None = None) -> list[Task]:
        tasks = []
        task_dir = self.run_dir / "tasks"
        if not task_dir.exists():
            return []
        for path in sorted(task_dir.glob("*.json")):
            task = Task.model_validate(json.loads(path.read_text(encoding="utf-8")))
            if status is None or task.status == status:
                tasks.append(task)
        return tasks
