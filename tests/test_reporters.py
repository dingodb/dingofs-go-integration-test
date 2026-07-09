from dingofs_scale_test.core.models import Run, RunStatus, Task, TaskStatus
from dingofs_scale_test.reporters.junit import write_junit
from dingofs_scale_test.reporters.summary import write_summary


def test_write_junit_and_summary(tmp_path):
    run = Run(id="run-1", suite="smoke", env="example", profile="smoke", status=RunStatus.FAILED)
    tasks = [Task(id="case-1", case_id="case-1", status=TaskStatus.FAILED)]

    write_junit(tmp_path / "junit.xml", run, tasks)
    write_summary(tmp_path / "summary.md", run, tasks)

    assert "<testsuite" in (tmp_path / "junit.xml").read_text(encoding="utf-8")
    assert "case-1" in (tmp_path / "summary.md").read_text(encoding="utf-8")


def test_reporters_preserve_broken_status(tmp_path):
    run = Run(id='run"1', suite='smoke"suite', env="example", profile="smoke", status=RunStatus.FAILED)
    tasks = [Task(id="case-1", case_id="case-1", status=TaskStatus.BROKEN)]

    from dingofs_scale_test.reporters.allure import write_allure_results

    write_junit(tmp_path / "junit.xml", run, tasks)
    write_allure_results(tmp_path / "allure-results", tasks)

    junit = (tmp_path / "junit.xml").read_text(encoding="utf-8")
    allure = (tmp_path / "allure-results" / "case-1-result.json").read_text(encoding="utf-8")
    assert "errors=\"1\"" in junit
    assert "name='run\"1'" in junit
    assert "classname='smoke\"suite'" in junit
    assert '"status": "broken"' in allure
