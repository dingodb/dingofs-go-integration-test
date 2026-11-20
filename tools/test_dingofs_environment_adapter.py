import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import tempfile
import time
import unittest

ADAPTER = Path(__file__).with_name('dingofs_environment_adapter.py')


class AdapterTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.spec = dict(id='client', kind='client', target_version='new', client_state='running', mount='/mnt/test')
        self.state = dict(id='client', version='old', healthy=True, state='running', mount='/mnt/test', runtime_id='boot:pid:start')
        self.statefile = self.root / 'state.json'
        self.statefile.write_text(json.dumps(self.state))
        self.marker = self.root / 'marker'
        self.inv = dict(version=1, cluster_id='test', lock_file=str(self.root/'lock'), journal_file=str(self.root/'journal'), timeout_seconds=2, components=[dict(spec=self.spec, inspect_argv=[sys.executable, '-c', 'import pathlib,sys;print(pathlib.Path(sys.argv[1]).read_text())', str(self.statefile)])], upgrade_steps=[dict(name='mark', argv=[sys.executable, '-c', 'import pathlib,sys;pathlib.Path(sys.argv[1]).touch()', str(self.marker)])])

    def run_adapter(self, action='inspect', specs=None):
        invfile = self.root/'inventory.json'
        invfile.write_text(json.dumps(self.inv))
        req = dict(version=1, action=action, cluster_id='test', components=specs if specs is not None else [self.spec])
        return subprocess.run([sys.executable, str(ADAPTER), '--inventory', str(invfile)], input=json.dumps(req), capture_output=True, text=True, timeout=6)

    def test_inspect_does_not_upgrade_or_claim_target(self):
        result = self.run_adapter()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout)['components'][0]['version'], 'old')
        self.assertFalse(self.marker.exists())

    def test_request_inventory_must_match(self):
        for specs in ([], [self.spec, self.spec], [dict(self.spec, target_version='other')], [dict(self.spec, mount='/other')]):
            self.assertNotEqual(self.run_adapter(specs=specs).returncode, 0)
        self.assertFalse(self.marker.exists())

    def test_failure_stops_steps_and_journals(self):
        self.inv['upgrade_steps'].insert(0, dict(name='fail', argv=[sys.executable, '-c', 'raise SystemExit(7)']))
        result = self.run_adapter('upgrade')
        self.assertNotEqual(result.returncode, 0)
        self.assertFalse(self.marker.exists())
        self.assertIn('failure', (self.root/'journal').read_text())

    def test_wrong_location_rejected_before_upgrade(self):
        self.statefile.write_text(json.dumps(dict(self.state, mount='/wrong')))
        self.assertNotEqual(self.run_adapter('upgrade').returncode, 0)
        self.assertFalse(self.marker.exists())

    def test_wrong_target_rejected_after_upgrade(self):
        self.assertNotEqual(self.run_adapter('upgrade').returncode, 0)
        self.assertTrue(self.marker.exists())

    def test_runtime_identity_required_to_change(self):
        self.inv['upgrade_steps'] = [dict(name='update', argv=[sys.executable, '-c', 'import pathlib,sys;pathlib.Path(sys.argv[1]).write_text(sys.argv[2])', str(self.statefile), json.dumps(dict(self.state, version='new'))])]
        self.assertNotEqual(self.run_adapter('upgrade').returncode, 0)
        self.inv['upgrade_steps'][0]['argv'][-1] = json.dumps(dict(self.state, version='new', runtime_id='boot:new:start'))
        self.assertEqual(self.run_adapter('upgrade').returncode, 0)

    def test_already_target_upgrade_preserves_runtime_identity(self):
        self.statefile.write_text(json.dumps(dict(self.state, version='new')))
        result = self.run_adapter('upgrade')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue(self.marker.exists())
        self.assertEqual(json.loads(result.stdout)['components'][0]['runtime_id'], self.state['runtime_id'])

    def test_timeout_and_background_cleanup(self):
        for wait in (True, False):
            marker = self.root / ('leaked'+str(wait))
            child = 'import time,pathlib;time.sleep(0.7);pathlib.Path('+repr(str(marker))+').touch()'
            code = 'import subprocess,sys,time;subprocess.Popen([sys.executable,"-c",'+repr(child)+']);' + ('time.sleep(5)' if wait else 'print('+repr(json.dumps(self.state))+')')
            self.inv['timeout_seconds'] = 0.2
            self.inv['components'][0]['inspect_argv'] = [sys.executable, '-c', code]
            result = self.run_adapter()
            self.assertEqual(result.returncode == 0, not wait, result.stderr)
            time.sleep(0.8)
            self.assertFalse(marker.exists())

    def test_sigterm_cleans_children_and_journals(self):
        ready = self.root / 'ready'
        leaked = self.root / 'signal-leak'
        child = 'import time,pathlib;time.sleep(0.7);pathlib.Path('+repr(str(leaked))+').touch()'
        code = 'import subprocess,sys,pathlib,time;subprocess.Popen([sys.executable,"-c",'+repr(child)+']);pathlib.Path('+repr(str(ready))+').touch();time.sleep(5)'
        self.inv['components'][0]['inspect_argv'] = [sys.executable, '-c', code]
        invfile = self.root / 'inventory.json'
        invfile.write_text(json.dumps(self.inv))
        proc = subprocess.Popen([sys.executable, str(ADAPTER), '--inventory', str(invfile)], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
        req = dict(version=1, action='inspect', cluster_id='test', components=[self.spec])
        proc.stdin.write(json.dumps(req))
        proc.stdin.close()
        proc.stdin = None
        deadline = time.monotonic()+2
        while not ready.exists() and time.monotonic() < deadline:
            time.sleep(0.01)
        self.assertTrue(ready.exists())
        proc.send_signal(signal.SIGTERM)
        proc.communicate(timeout=3)
        self.assertNotEqual(proc.returncode, 0)
        time.sleep(0.8)
        self.assertFalse(leaked.exists())
        self.assertIn('failure', (self.root/'journal').read_text())

    def test_member_order_does_not_matter(self):
        other = dict(id='server', kind='server', target_version='new')
        state = dict(id='server', version='old', healthy=True)
        self.inv['components'].append(dict(spec=other, inspect_argv=[sys.executable, '-c', 'print('+repr(json.dumps(state))+')']))
        self.assertEqual(self.run_adapter(specs=[other, self.spec]).returncode, 0)

    def test_output_limit(self):
        self.inv['components'][0]['inspect_argv'] = [sys.executable, '-c', 'print("x"*(1048577))']
        self.assertNotEqual(self.run_adapter().returncode, 0)


if __name__ == '__main__':
    unittest.main()
