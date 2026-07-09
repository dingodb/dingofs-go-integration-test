import json


class WorkloadAdapter:
    def parse_summary(self, stdout: str) -> dict:
        lines = [line for line in stdout.splitlines() if line.strip()]
        if not lines:
            raise ValueError("workload produced no JSON summary")
        summary = json.loads(lines[-1])
        if summary.get("success") is not True:
            raise ValueError(f"workload failed: {summary}")
        return summary
