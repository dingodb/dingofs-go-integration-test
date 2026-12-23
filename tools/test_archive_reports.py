import datetime as dt
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from tools import archive_reports as ar


NOW = dt.datetime(2026, 12, 14, 9, tzinfo=ar.ZONE)


def ledger_row(path="output/runs/old/report.json", status="PASS"):
    return {"generated_at": "today", "summary": {"total": 1},
            "cases": [{"status": status, "evidence": [{"report_path": path, "run_id": "old"}]}]}


class ArchiveTests(unittest.TestCase):
    @patch.object(ar, "rebuild", return_value=[])
    @patch.object(ar, "ledger", side_effect=lambda: ledger_row())
    def test_controller_archived_as_one_unit(self, ledger, rebuild):
        eid = "a" * 32
        runs = [self.run_dir(), self.run_dir()]
        for batch, path in enumerate(runs, 1):
            for name in ("manifest.json", "summary.json", "report.json"):
                data = ar.load(path / name)
                (path / name).unlink()
                ar.save(path / name, dict(data, execution_id=eid, batch=batch, batch_count=2))
        folder = self.root / "executions/2026-01-01" / ("dev-" + eid)
        checkpoint = self.root / "devtest" / eid
        folder.mkdir(parents=True)
        checkpoint.mkdir(parents=True)
        end = (NOW - dt.timedelta(days=20)).isoformat()
        row = dict(kind="devtest", execution_id=eid, run_ids=[p.name for p in runs],
                   planned_batches=2, exit_code=0, verdict="PASS", execution_state="COMPLETED",
                   resource_state="RELEASED", finished_at=end,
                   report=str(folder.relative_to(self.root.parent) / "report.html"))
        ar.save(folder / "summary.json", row)
        ar.save(folder / "execution.json", dict(row, source=f"output/devtest/{eid}/report.html"))
        ar.save(checkpoint / "report.json", dict(ID=eid, State="PASS", Finished=end))
        paths = [str(p.relative_to(self.root)) for p in runs + [folder, checkpoint]]
        self.assertCountEqual(ar.execute(self.root, NOW)["paths"], paths)
        manifest = runs[1] / "manifest.json"
        before = ar.load(manifest)
        manifest.unlink()
        ar.save(manifest, dict(before, keep_report=True))
        self.assertEqual(ar.execute(self.root, NOW)["paths"], [])
        manifest.unlink()
        ar.save(manifest, before)
        latest = self.root / "latest"
        latest.mkdir()
        shortcut = latest / "test.html"
        shortcut.write_text(f'<a id="next" href="./../{folder.relative_to(self.root)}/report.html">'
                            'location.replace(document.getElementById("next").href)')
        archive = Path(ar.execute(self.root, NOW, apply=True)["archive"])
        self.assertFalse(shortcut.exists())
        restore = self.root.parent / "restore"
        ar.verify(archive, restore)
        for p in paths:
            self.assertFalse((self.root / p).exists())
            self.assertTrue((restore / p).is_dir())

    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve() / "output"
        self.root.mkdir()
        # Do not probe the operator's active cluster locks from a fixture.
        self.external_locks = self.root.parent / "external-locks"
        override = patch.dict(os.environ, DINGOFS_ENV_LOCK_DIR=str(self.external_locks))
        override.start()
        self.addCleanup(override.stop)
        self.seq = 0

    def test_configured_lock_directory_blocks_archiving(self):
        self.external_locks.mkdir()
        with (self.external_locks / "cluster.lock").open("wb") as f:
            ar.locked(f)
            with self.assertRaisesRegex(ValueError, "holds a lock"):
                ar.execute(self.root, NOW)

    def run_dir(self, kind="dev", age=200, **overrides):
        self.seq += 1
        rid = f"{self.seq:032x}"
        path = self.root / "runs" / rid
        path.mkdir(parents=True)
        end = NOW - dt.timedelta(days=age)
        common = {"execution_id": rid, "run_type": kind, "run_name": "example",
                  "finished_at": end.isoformat(), "started_at": (end - dt.timedelta(hours=1)).isoformat()}
        ar.save(path / "manifest.json", dict(common, run_id=rid, version=1, tasks=1, passed=1, status="PASS"))
        ar.save(path / "summary.json", dict(common, run_id=rid, tasks=1, statuses={"PASS": 1},
                                             verdict="PASS", exit_code=0))
        report = dict(common, RunID=rid, environment_lock={"status": "ready"}, Cases=[{"Status": "PASS"}])
        report.update(overrides)
        ar.save(path / "report.json", report)
        (path / "events.json").write_bytes(b"event data")
        return path

    def test_retention_uses_type_and_completion_time(self):
        expected = []
        for kind, days in ar.DAYS.items():
            self.run_dir(kind, days - 1)
            path = self.run_dir(kind, days)
            expected.append(str(path.relative_to(self.root)))
        self.run_dir("acceptance")
        self.run_dir("custom")
        self.run_dir(Cases=[{"Status": "FAIL"}])
        self.run_dir(parent_run="p")
        self.run_dir(selection_scope="suite", suite_complete=False)
        self.run_dir(environment_lock={"status": "quarantined"})
        self.run_dir(finished_at=None)
        self.run_dir(started_at=None)
        self.run_dir(run_name="inconsistent")
        self.run_dir(batch_count=2)
        self.run_dir(execution_id="another-batch")
        self.run_dir(CleanupErrors=["failed to clean"])
        old = self.run_dir()
        (old / "manifest.json").unlink()
        preview = ar.execute(self.root, NOW)
        self.assertEqual(sorted(expected), preview["paths"])
        self.assertFalse((self.root / ".archive").exists())
        self.assertTrue(all((self.root / p / "events.json").exists() for p in expected))

    def test_retention_flag_protects_even_when_artifacts_disagree(self):
        for name in ("manifest.json", "summary.json", "report.json"):
            path = self.run_dir("integration", age=500)
            record = ar.load(path / name)
            record["keep_report"] = True
            (path / name).unlink()
            ar.save(path / name, record)
        self.run_dir("fault", age=500, keep_report="invalid")
        preview = ar.execute(self.root, NOW)
        self.assertEqual(preview["paths"], [])
        self.assertEqual(preview["skipped"], {"keep-report": 4})

    def test_busy_or_quarantined_environment(self):
        locks = self.root / "environment-locks"
        locks.mkdir()
        with (locks / "env.lock").open("wb") as f:
            ar.locked(f)
            with self.assertRaisesRegex(ValueError, "holds a lock"):
                ar.execute(self.root, NOW)
        ar.save(locks / "env.json", {"status": "quarantined"})
        with self.assertRaisesRegex(ValueError, "requires review"):
            ar.execute(self.root, NOW)

    def test_explicit_legacy_list_safety(self):
        selection = self.root.parent / "list.json"
        old = self.run_dir("old")
        old.rename(self.root / "old")
        for name in ("../output", "environment-locks", "by-name", "dev", "old", "runs", "daily"):
            selection.unlink(missing_ok=True)
            ar.save(selection, [name])
            with self.assertRaises(ValueError):
                ar.execute(self.root, NOW, selection)
        path = self.run_dir()
        (path / "link").symlink_to(self.root)
        with self.assertRaisesRegex(ValueError, "symlink"):
            ar.execute(self.root, NOW)
        for name in ("/abc", "../file", "dir/../../file", "./file", "."):
            with self.assertRaises(ValueError):
                ar.valid_path(name)

    def test_retention_never_follows_exports_or_aliases(self):
        path = self.run_dir()
        external = self.root / "export" / path.name
        external.parent.mkdir()
        path.rename(external)
        path.symlink_to(external)
        self.assertEqual(ar.execute(self.root, NOW)["paths"], [])
        path.unlink()
        path.parent.rmdir()
        path.parent.symlink_to(external.parent)
        with self.assertRaisesRegex(ValueError, "symlink"):
            ar.execute(self.root, NOW)

    @patch.object(ar, "rebuild", return_value=[])
    def test_restore_preserves_legacy_links_and_detects_corruption(self, rebuild):
        path = self.run_dir()
        relative = path.relative_to(self.root)
        alias = self.root / "by-name/dev/day/run"
        alias.parent.mkdir(parents=True)
        alias.symlink_to(os.path.relpath(path, alias.parent))
        other = alias.parent / "unrelated"
        other.symlink_to("missing")
        config = path / "configs/cases/example.json"
        config.parent.mkdir(parents=True)
        config.write_text("{}")
        original = f"output/{relative}/report.json"
        archived = "output/.archive/retention-20261214-090000/evidence/" + str(relative) + "/report.json"
        with patch.object(ar, "ledger", side_effect=[ledger_row(original), ledger_row(archived)]):
            batch = Path(ar.execute(self.root, NOW, apply=True)["archive"])
        rebuild.assert_called_once()
        self.assertFalse(path.exists())
        self.assertTrue(alias.is_symlink())
        self.assertTrue(other.is_symlink())
        evidence = batch / "evidence" / relative
        self.assertTrue((evidence / "report.json").exists())
        self.assertTrue((evidence / "configs/cases/example.json").exists())
        self.assertFalse((evidence / "events.json").exists())
        restore = self.root.parent / "restored"
        ar.verify(batch, restore)
        self.assertEqual((restore / relative / "events.json").read_bytes(), b"event data")
        with self.assertRaises(FileExistsError):
            ar.verify(batch, restore)
        with self.assertRaises(ValueError):
            ar.verify(batch, ar.REPO / "output/new-restore")
        with (batch / ar.TARBALL).open("ab") as f:
            f.write(b"changed")
        with self.assertRaisesRegex(ValueError, "checksum"):
            ar.verify(batch)

    def test_ledger_drift_rolls_back(self):
        path = self.run_dir()
        with patch.object(ar, "ledger", side_effect=[ledger_row(), ledger_row(status="FAIL")]):
            with self.assertRaisesRegex(ValueError, "Acceptance evidence changed"):
                ar.execute(self.root, NOW, apply=True)
        self.assertTrue((path / "events.json").exists())
        self.assertFalse(any((self.root / ".archive").rglob("report.json")))

    def test_new_files_during_compression_are_not_deleted(self):
        path = self.run_dir()
        pack = ar.pack

        def changed_source(*args):
            pack(*args)
            (path / "pending.log").write_text("still running")

        with patch.object(ar, "ledger", return_value=ledger_row()), patch.object(ar, "pack", changed_source):
            with self.assertRaisesRegex(ValueError, "Source changed|New path"):
                ar.execute(self.root, NOW, apply=True)
        self.assertEqual((path / "pending.log").read_text(), "still running")
        self.assertTrue((path / "events.json").is_file())

    @patch.object(ar, "ledger", side_effect=lambda: ledger_row())
    def test_publish_failure_rolls_back(self, _):
        path = self.run_dir()
        with patch.object(ar, "rebuild", side_effect=[ValueError("index failure"), []]):
            with self.assertRaisesRegex(ValueError, "index failure"):
                ar.execute(self.root, NOW, apply=True)
        self.assertTrue((path / "events.json").exists())
        self.assertFalse(any((self.root / ".archive").rglob("SHA256SUMS")))

    @patch.object(ar, "rebuild", return_value=[])
    @patch.object(ar, "ledger", side_effect=lambda: ledger_row())
    def test_legacy_quarantine_keeps_full_directory(self, *_):
        path = self.root / "legacy/test"
        path.mkdir(parents=True)
        ar.save(path / "report.json", {"RunID": "old", "environment_lock": {"status": "quarantined"}})
        (path / "events.json").write_bytes(b"evidence")
        selection = self.root.parent / "list.json"
        ar.save(selection, ["legacy"])
        result = ar.execute(self.root, NOW, selection, apply=True)
        self.assertEqual(result["protected_full_runs"], 1)
        event = Path(result["archive"]) / "evidence/legacy/test/events.json"
        self.assertEqual(event.read_bytes(), b"evidence")


if __name__ == "__main__":
    unittest.main()
