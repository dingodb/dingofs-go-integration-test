from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

import check_readme as check


class ReadmeChecks(unittest.TestCase):
    def setUp(self):
        tmp = TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()
        root = patch.object(check, "ROOT", self.root)
        root.start()
        self.addCleanup(root.stop)
        self.addCleanup(check.anchors.cache_clear)

    def file(self, name, data):
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(data)
        return path

    def test_links_ignore_code_and_check_incoming_headings(self):
        readme = self.file("README.md", "## 查 `Profile`\n```bash\n# 示例\n```\n")
        guide = self.file("docs/setup.md", "[入口](../README.md#查-profile)\n"
                          "[陈旧标题](../README.md#示例)\n[其他](unrelated.md)")
        errors = list(check.check_links(guide, {readme, guide}, set()))
        self.assertEqual([n for n, _ in errors], [2])

    def test_local_output_is_not_a_portable_link(self):
        readme = self.file("README.md", "[报告](output/index.html)\n[配置](configs/)")
        self.file("output/index.html", "")
        errors = list(check.check_links(readme, {readme}, {self.root / "configs"}))
        self.assertEqual([n for n, _ in errors], [1])

    def test_suite_must_belong_to_file(self):
        suite = self.file("configs/suites/test/a.yaml", "suites:\n  good: {}\n")
        text = '''```bash
cfg=configs/suites/test/a.yaml
"$runner" plan --config "$cfg" \\
  --suite bad --summary
./devtest plan --suite test/a#good --summary
```'''
        errors = list(check.check_commands(text, {suite}))
        self.assertEqual(len(errors), 1)
        self.assertIn("bad", errors[0][1])

    def test_strict_coverage_depends_on_run_version(self):
        text = '''```bash
./bin/dingofs-test-runner plan --summary --strict-coverage --run-file configs/runs/fault.yaml
```'''
        run = self.file("configs/runs/fault.yaml", "version: 3\n")
        errors = list(check.check_commands(text, {run}))
        self.assertIn("--strict-coverage", errors[0][1])
        run.write_text("version: 1\n")
        self.assertEqual(list(check.check_commands(text, {run})), [])

    def test_nested_run_and_copied_draft(self):
        draft = self.file("docs/example.yaml", "name: example\n")
        run = self.file("configs/runs/cache/full.yaml", "version: 4\n")
        text = '''`./devtest plan --run cache/missing --summary`
```bash
./devtest plan --run cache/full --summary
file=configs/suites/data/example.yaml
cp -n docs/example.yaml "$file"
"$runner" plan --config "$file" --summary
```'''
        errors = list(check.check_commands(text, {draft, run}))
        self.assertEqual(len(errors), 1)
        self.assertIn("cache/missing", errors[0][1])


if __name__ == "__main__":
    unittest.main()
