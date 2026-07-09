from pathlib import Path

from dingofs_scale_test.suites.loader import load_suite


def test_all_required_suites_load():
    for name in ["smoke", "scale", "chaos", "soak"]:
        suite = load_suite(Path("suites") / name / "suite.yaml")
        assert suite["name"] == name
        assert len(suite["cases"]) >= 1
