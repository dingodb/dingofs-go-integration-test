import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
import yaml

ROOT = Path(__file__).resolve().parents[1]

class RenderCIEnvironmentTest(unittest.TestCase):
    def test_render_pins_inputs_and_refuses_overwrite(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'environment.yaml'
            command = [sys.executable, str(ROOT/'tools/render_ci_environment.py'),
                       '--filesystem', 'ci-test-123', '--work-root', '/tmp/ci-test-123',
                       '--output', str(output)]
            run = subprocess.run(command, capture_output=True, text=True)
            self.assertEqual(run.returncode, 0, run.stderr)
            doc = yaml.safe_load(output.read_text())
            self.assertEqual(doc['environment']['id'], '40-dingofs')
            self.assertEqual(doc['environment']['filesystem']['mode'], 'existing')
            self.assertEqual(doc['environment']['filesystem']['name'], 'ci-test-123')
            settings = doc['environment']['clients']['settings']
            self.assertEqual(settings['work_root'], '/tmp/ci-test-123/client')
            self.assertEqual(settings['runtime']['ports']['range'], [12000, 12100])
            self.assertEqual(doc['environment']['clients']['instances'], {'client1': {}, 'client2': {}, 'client3': {}})
            self.assertNotIn('clients', doc)
            self.assertNotIn('cache', doc)
            self.assertNotIn('remote_cache', doc)
            self.assertEqual(doc['environment']['remote_cache']['isolated_pools']['lifecycle-tests']['nodes']['slot1']['work_root'], '/tmp/ci-test-123/cache-slot1')
            self.assertNotIn('__CI_', output.read_text())
            original = output.read_bytes()
            self.assertNotEqual(subprocess.run(command, capture_output=True).returncode, 0)
            self.assertEqual(output.read_bytes(), original)
            self.assertEqual(output.stat().st_mode & 0o777, 0o600)

    def test_rejects_placeholder_and_relative_root(self):
        with tempfile.TemporaryDirectory() as directory:
            for fs, root in [('__CI_FILESYSTEM__', '/tmp/test'), ('ci-test', 'relative')]:
                output = Path(directory)/'bad.yaml'
                run = subprocess.run([sys.executable, str(ROOT/'tools/render_ci_environment.py'),
                                      '--filesystem', fs, '--work-root', root, '--output', str(output)],
                                     capture_output=True)
                self.assertNotEqual(run.returncode, 0)
                self.assertFalse(output.exists())

if __name__ == '__main__':
    unittest.main()
