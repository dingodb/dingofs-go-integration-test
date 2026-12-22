"""Compare the approved full plan with the independent dual-client suite."""

import csv
import io
from collections import defaultdict

# Minimum required behavior. Extensions are allowed, losing a reviewed pair is not.
CORE_CASES = ("data.overwrite_visibility", "data.truncate_visibility",
              "data.unlink_recreate_immediate", "meta.rename_visibility", "data.fsync_visibility")
CORE_PROFILES = ("dual.no-cache.stage-on", "dual.local-read.stage-off",
                 "dual.local-writeback.all-suffixes", "dual.shared-remote.fill-on-write",
                 "dual.layered-cache")
ASYMMETRIC = "dual.writer-no-cache.reader-shared-remote"


def case_matrix(full, core):
    required = {(case, profile) for case in CORE_CASES for profile in CORE_PROFILES}
    required.add(("data.overwrite_visibility", ASYMMETRIC))
    selected = set()
    for item in core["Items"]:
        pair = item["CaseID"], item["environment_profile"]
        if item["Applicability"] != "PENDING_PROBE" or pair in selected:
            raise ValueError(f"cross-client-visibility 配对不适用或重复 {pair}")
        selected.add(pair)
    if required - selected:
        raise ValueError(f"cross-client-visibility 缺少必测配对 {sorted(required - selected)}")

    cells = defaultdict(set)
    for batch in full["batches"]:
        for task in batch["tasks"]:
            cells[task["case"], task["profile"]].add("full/" + task["disposition"])
    for pair in selected:
        cells[pair].add("cross-client-visibility")
    columns = [*CORE_PROFILES, ASYMMETRIC]
    columns.extend(sorted({profile for _, profile in cells} - set(columns)))
    stream = io.StringIO()
    writer = csv.writer(stream, lineterminator="\n")
    writer.writerow(["Case", *columns])
    for case in sorted({case for case, _ in cells}):
        writer.writerow([case, *[" + ".join(sorted(cells.get((case, p), ()))) for p in columns]])
    return stream.getvalue().encode("utf-8-sig")
