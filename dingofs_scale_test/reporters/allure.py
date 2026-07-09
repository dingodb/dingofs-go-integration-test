import json
import uuid
from pathlib import Path

from dingofs_scale_test.core.models import Task


def write_allure_results(path: Path, tasks: list[Task]) -> None:
    path.mkdir(parents=True, exist_ok=True)
    for task in tasks:
        status = "passed"
        if task.status.value == "failed":
            status = "failed"
        elif task.status.value == "broken":
            status = "broken"
        elif task.status.value == "skipped":
            status = "skipped"
        result = {
            "uuid": str(uuid.uuid4()),
            "name": task.id,
            "status": status,
        }
        (path / f"{task.id}-result.json").write_text(json.dumps(result), encoding="utf-8")
