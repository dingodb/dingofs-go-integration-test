from pathlib import Path

from dingofs_scale_test.core.models import Run, Task


def write_summary(path: Path, run: Run, tasks: list[Task]) -> None:
    lines = [
        f"# Run {run.id}",
        "",
        f"- Suite: {run.suite}",
        f"- Environment: {run.env}",
        f"- Profile: {run.profile}",
        f"- Status: {run.status.value}",
        "",
        "## Tasks",
    ]
    lines.extend(f"- {task.id}: {task.status.value}" for task in tasks)
    path.write_text("\n".join(lines) + "\n", encoding="utf-8")
