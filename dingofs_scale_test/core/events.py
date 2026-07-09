import json
from datetime import datetime, timezone
from pathlib import Path


class EventWriter:
    def __init__(self, run_dir: Path):
        self.path = run_dir / "events.jsonl"

    def write(self, event_type: str, payload: dict) -> None:
        event = {
            "ts": datetime.now(timezone.utc).isoformat(),
            "type": event_type,
            **payload,
        }
        with self.path.open("a", encoding="utf-8") as file:
            file.write(json.dumps(event, sort_keys=True) + "\n")
