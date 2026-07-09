from dingofs_scale_test.core.models import Task, TaskStatus
from dingofs_scale_test.core.state import RunStateStore


def test_state_store_loads_failed_tasks(tmp_path):
    (tmp_path / "tasks").mkdir()
    store = RunStateStore(tmp_path)
    store.write_task(Task(id="a", case_id="a", status=TaskStatus.PASSED))
    store.write_task(Task(id="b", case_id="b", status=TaskStatus.FAILED))

    failed = store.load_tasks(status=TaskStatus.FAILED)
    assert [task.id for task in failed] == ["b"]
