from pathlib import Path

from dingofs_scale_test.core.models import TaskStatus
from dingofs_scale_test.core.scheduler import Scheduler
from dingofs_scale_test.suites.loader import load_suite


def test_load_smoke_suite_and_run_single_task():
    suite = load_suite(Path("suites/smoke/suite.yaml"))
    assert suite["name"] == "smoke"
    tasks = Scheduler().plan(suite)
    assert [task.id for task in tasks] == ["smoke_basic"]
    assert tasks[0].status == TaskStatus.PENDING


def test_scheduler_rejects_unsafe_case_id():
    suite = {"name": "bad", "cases": [{"id": "../bad"}]}
    try:
        Scheduler().plan(suite)
    except ValueError as exc:
        assert "unsafe characters" in str(exc)
    else:
        raise AssertionError("expected ValueError")
