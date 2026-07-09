from dingofs_scale_test.core.models import Task


class Scheduler:
    def plan(self, suite: dict) -> list[Task]:
        return [
            Task(id=case["id"], case_id=case["id"])
            for case in suite.get("cases", [])
        ]
