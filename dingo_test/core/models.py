from datetime import datetime, timezone
from dataclasses import asdict, dataclass, field
from enum import StrEnum
import json
from pathlib import Path
import re


class RunStatus(StrEnum):
    PENDING = "pending"
    RUNNING = "running"
    PASSED = "passed"
    FAILED = "failed"
    BLOCKED = "blocked"


class TaskStatus(StrEnum):
    PENDING = "pending"
    RUNNING = "running"
    PASSED = "passed"
    FAILED = "failed"
    SKIPPED = "skipped"
    BROKEN = "broken"


@dataclass
class Run:
    id: str
    suite: str
    env: str
    profile: str
    status: RunStatus = RunStatus.PENDING
    start_time: datetime = field(default_factory=lambda: datetime.now(timezone.utc))
    end_time: datetime | None = None
    artifact_dir: Path | None = None
    summary: dict = field(default_factory=dict)
    failures: list[dict] = field(default_factory=list)

    def to_dict(self) -> dict:
        data = asdict(self)
        data["status"] = self.status.value
        data["start_time"] = self.start_time.isoformat()
        data["end_time"] = self.end_time.isoformat() if self.end_time else None
        data["artifact_dir"] = str(self.artifact_dir) if self.artifact_dir else None
        return data

    def model_dump_json(self, indent: int = 2) -> str:
        return json.dumps(self.to_dict(), indent=indent)


@dataclass
class Task:
    id: str
    case_id: str
    status: TaskStatus = TaskStatus.PENDING
    attempt: int = 0
    artifacts: dict[str, str] = field(default_factory=dict)

    def __post_init__(self) -> None:
        for field_name, value in {"id": self.id, "case_id": self.case_id}.items():
            if not re.fullmatch(r"[A-Za-z0-9_.:-]+", value):
                raise ValueError(f"{field_name} contains unsafe characters: {value}")

    def to_dict(self) -> dict:
        data = asdict(self)
        data["status"] = self.status.value
        return data

    def model_dump_json(self, indent: int = 2) -> str:
        return json.dumps(self.to_dict(), indent=indent)

    @classmethod
    def model_validate(cls, data: dict) -> "Task":
        return cls(
            id=data["id"],
            case_id=data["case_id"],
            status=TaskStatus(data.get("status", TaskStatus.PENDING.value)),
            attempt=data.get("attempt", 0),
            artifacts=data.get("artifacts", {}),
        )
