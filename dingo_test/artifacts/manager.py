from pathlib import Path


class ArtifactManager:
    def __init__(self, base_dir: Path):
        self.base_dir = base_dir

    def create_run_dir(self, run_id: str) -> Path:
        run_dir = self.base_dir / run_id
        run_dir.mkdir(parents=True, exist_ok=False)
        for relative in [
            "tasks",
            "logs/by_task",
            "logs/by_node",
            "metrics/prometheus",
            "chaos",
            "workload",
            "artifacts",
        ]:
            (run_dir / relative).mkdir(parents=True, exist_ok=True)
        return run_dir
