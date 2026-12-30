import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from audit_external_chaos import inventory


class ExternalInventoryTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.case = self.root / "testcases/fault_test_cases/external_chaos/cache/example.yaml"
        self.plan = self.root / "config/plans/example.yaml"
        for path in (self.case, self.plan):
            path.parent.mkdir(parents=True)
        self.header = """case_id: example
case_name: test
requires_external_chaos: true
required_environment_contract: example_v1
filesystem_profile: basic
chaos_profile: cache
manual_execution_only: true
real_execution_enabled: false
"""
        self.steps = """steps:
  - parameter: &base {plan_file: config/plans/example.yaml, scene_name: offline}
  - parameter: {<<: *base, scene_name: online}
"""
        self.case.write_text(self.header + self.steps)
        self.plan.write_text("plan: [{scene: {name: offline}}, {scene: {name: online}}]")
        # Keep both inventory sources in the same isolated fixture.
        module = self.root / "tools/audit_external_chaos.py"
        location = patch("audit_external_chaos.__file__", str(module))
        location.start()
        self.addCleanup(location.stop)
        suite = self.root / "configs/specials/fault/suites/data-integrity.yaml"
        definition = self.root / "internal/cases/definitions/fault/integrity.yaml"
        for path in (suite, definition):
            path.parent.mkdir(parents=True)
        suite.write_text("cases: [INTEGRITY]")
        suite.with_name("metadata.yaml").write_text("cases: [INTEGRITY, CRASH, LEGACY]")
        definition.with_name("legacy.yaml").write_text("parameters: {source: example}")
        plan = self.root / "config/plans/dingofs/managed_client.yaml"
        plan.parent.mkdir()
        plan.write_text("plan: [{scene: {name: managed_client_sigkill}}]")
        definition.with_name("crash.yaml").write_text("""id: CRASH
name: crash
tags: [metadata]
parameters:
  environment_contract: example_v1
  plan_file: config/plans/dingofs/managed_client.yaml
  scene_name: managed_client_sigkill
""")
        definition.write_text("""id: INTEGRITY
name: integrity
tags: [s3]
parameters:
  environment_contract: integrity_v1
  plan_file: config/plans/example.yaml
  scene_name: online
""")

    def legacy_row(self):
        rows = inventory(self.root, self.root)
        self.assertCountEqual([r["Case"] for r in rows], ["example", "INTEGRITY", "CRASH"])
        by_id = {r["Case"]: r for r in rows}
        self.assertEqual(by_id["INTEGRITY"]["Plan及Scene"], "config/plans/example.yaml#online")
        self.assertEqual(by_id["CRASH"]["分类"], "managed_client")
        return by_id["example"]

    def test_keeps_multiple_scenes_and_execution_restrictions(self):
        row = self.legacy_row()
        self.assertEqual(row["Plan及Scene"].count("#"), 2)
        self.assertIs(row["原用例仅手工"], True)
        self.assertIs(row["原用例允许真实执行"], False)

    def test_rejects_missing_or_duplicate_scene_and_outside_plan(self):
        for names in (["offline"], ["offline", "online", "online"]):
            self.plan.write_text(str({"plan": [{"scene": {"name": n}} for n in names]}))
            with self.assertRaisesRegex(ValueError, "Scene"):
                inventory(self.root, self.root)
        self.case.write_text(self.header + self.steps.replace("config/plans/example.yaml", "config"))
        with self.assertRaisesRegex(ValueError, "越过"):
            inventory(self.root, self.root)

    def test_configuration_faults_have_no_injection_plan(self):
        self.case.write_text(self.header + "external_fault_mode: configuration_profile\nsteps: []")
        row = self.legacy_row()
        self.assertEqual("配置异常", row["静态检查"])
        self.case.write_text(self.header + "steps: []")
        with self.assertRaisesRegex(ValueError, "Plan"):
            inventory(self.root, self.root)
