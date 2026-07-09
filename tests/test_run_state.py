import json

from dingofs_scale_test.artifacts.manager import ArtifactManager
from dingofs_scale_test.core.events import EventWriter
from dingofs_scale_test.core.models import Run, RunStatus
from dingofs_scale_test.core.state import RunStateStore


def test_run_state_and_events_are_written(tmp_path):
    artifacts = ArtifactManager(base_dir=tmp_path)
    run_dir = artifacts.create_run_dir("run-1")
    store = RunStateStore(run_dir)
    run = Run(id="run-1", suite="smoke", env="example", profile="smoke", status=RunStatus.RUNNING)

    store.write_run(run)
    EventWriter(run_dir).write("task_started", {"task_id": "case-1"})

    run_json = json.loads((run_dir / "run.json").read_text(encoding="utf-8"))
    event_line = (run_dir / "events.jsonl").read_text(encoding="utf-8").strip()

    assert run_json["id"] == "run-1"
    assert run_json["status"] == "running"
    assert json.loads(event_line)["type"] == "task_started"


def test_artifact_manager_rejects_existing_run_dir(tmp_path):
    artifacts = ArtifactManager(base_dir=tmp_path)
    artifacts.create_run_dir("run-1")
    try:
        artifacts.create_run_dir("run-1")
    except FileExistsError:
        pass
    else:
        raise AssertionError("expected FileExistsError")
