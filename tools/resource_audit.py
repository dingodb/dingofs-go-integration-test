"""Reconcile every source task, including duplicates and blocked control groups."""
import csv
import io
from pathlib import Path


def resource_audit(plan):
    output = io.StringIO()
    writer = csv.writer(output, lineterminator="\n")
    fields = ("client", "cache", "cache_access", "group_access", "case_policy",
              "preconditions", "observations", "effects")
    keys = ("group", "case", "profile", "scenario_id", "disposition")
    writer.writerow(("batch", "config", "suite", *keys, *fields))
    count = 0
    for number, batch in enumerate(plan["batches"], 1):
        path = Path(batch["config"])
        short = path.relative_to(Path(__file__).resolve().parents[1]) if path.is_absolute() else path
        for task in batch["tasks"]:
            policy = task["isolation"]
            access = policy["cache_access"]
            cache = policy["cache"]
            if (any(not policy[k] for k in fields)
                    or access not in {"none", "shared", "exclusive"}
                    or cache not in {"none", "borrowed", "isolated", "dedicated"}
                    or (cache == "none") != (access == "none")
                    or (cache in {"isolated", "dedicated"} and access != "exclusive")
                    or (access == "shared" and "quiet-window" in policy["preconditions"])
                    or ("member-used-bytes" in policy["observations"] and cache != "isolated")
                    or (policy["client"] == "blocked") != bool(task.get("unsupported"))
                    or (("filesystem-control" in policy["effects"] or "disk-pressure" in policy["effects"])
                        and policy["group_access"] != "exclusive")):
                raise ValueError(f"invalid isolation for batch {number} {task['case']}: {policy}")
            writer.writerow((number, short.as_posix(), batch["suite"],
                             *(task[k] for k in keys), *(policy[k] for k in fields)))
            count += 1
    if count != plan["tasks"]:
        raise ValueError("incomplete resource audit")
    return output.getvalue().encode("utf-8-sig")
