from pathlib import Path

import yaml


def load_suite(path: Path) -> dict:
    with path.open("r", encoding="utf-8") as file:
        data = yaml.safe_load(file) or {}
    if "name" not in data:
        raise ValueError(f"invalid suite file: {path}")
    data["cases"] = list(data.get("cases", []))
    for include in data.get("includes", []):
        include_path = path.parent / include
        with include_path.open("r", encoding="utf-8") as file:
            included = yaml.safe_load(file) or {}
        if "cases" not in included:
            raise ValueError(f"invalid suite include file: {include_path}")
        data["cases"].extend(included["cases"])
    if not data["cases"]:
        raise ValueError(f"invalid suite file: {path}")
    return data
