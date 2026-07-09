from pathlib import Path
from xml.sax.saxutils import quoteattr

from dingofs_scale_test.core.models import Run, Task, TaskStatus


def write_junit(path: Path, run: Run, tasks: list[Task]) -> None:
    failures = sum(1 for task in tasks if task.status == TaskStatus.FAILED)
    errors = sum(1 for task in tasks if task.status == TaskStatus.BROKEN)
    cases = []
    for task in tasks:
        failure = "<failure />" if task.status == TaskStatus.FAILED else ""
        error = "<error />" if task.status == TaskStatus.BROKEN else ""
        cases.append(f"<testcase classname={quoteattr(run.suite)} name={quoteattr(task.id)}>{failure}{error}</testcase>")
    path.write_text(
        f"<testsuite name={quoteattr(run.id)} tests={quoteattr(str(len(tasks)))} failures={quoteattr(str(failures))} errors={quoteattr(str(errors))}>"
        + "".join(cases)
        + "</testsuite>\n",
        encoding="utf-8",
    )
