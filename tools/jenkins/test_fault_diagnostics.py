"""Offline probes. All remote calls must be mocked."""
import datetime as dt
import json
from pathlib import Path
import runpy
import tempfile
import unittest
from unittest.mock import patch

import fault_diagnostics as diag
from fault_progress import FaultProgress

probe = runpy.run_path(str(diag.PROBE))['probe']
RUN = 'A' * 26
HOST = '10.0.0.1'


class DiagnosticTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.directory = self.root/RUN
        self.directory.mkdir()
        self.location = dict(Run=RUN, Role='fs1', Host=HOST, Port=11179, Kind='client',
                             Directory='/tmp/dingofs-'+RUN+'/logs')
        self.site = diag.Diagnostics(dict(work_root='/work', ssh_user='tester',
                                          nodes=[dict(host=HOST, client_port=11179)]), {})
        self.progress = FaultProgress('case', dict(ContractDigest='sha', Environment='site'), self.root)
        self.logs = diag.CaseLogs(self.site, self.progress)
        self.progress.diagnostics = self.logs
        self.row = dict(case='case', run_id=RUN, start='2026-12-29T11:49:00+08:00',
                        result='FAIL', released=True, health='HEALTHY')
        self.archive = self.root/'diagnostics'/'case'/RUN/'summary.json'
        self.journal = dict(OwnerRunID=RUN, Plan=dict(ID='case', ContractDigest='sha', Environment='site'))
        (self.directory/'fault.json').write_text(json.dumps(self.journal))
        (self.directory/'location-fs1-client.json').write_text(json.dumps(self.location))

    def test_client_probe_allowlist_owner_and_links(self):
        root = self.directory
        (root/'owner').write_text(RUN)
        logs = root/'logs'
        logs.mkdir()
        (root/'negative.out').write_text('timeout SECRET')
        (logs/'access_12.log').write_bytes(b'ENOENT\n' + b'X'*(2<<20) + b'\nEIO SECRET\n')
        (logs/'client.conf').write_text('ESTALE')
        (logs/'console.log').symlink_to(logs/'client.conf')
        sample = probe(dict(directory=str(logs), owner=RUN))
        text = json.dumps(sample)
        self.assertIn('EIO', text)
        self.assertIn('TIMEOUT', text)
        self.assertIn('negative', text)
        self.assertTrue(any(x['truncated'] for x in sample['files']))
        for value in ('SECRET', 'ESTALE', 'ENOENT'):
            self.assertNotIn(value, text)
        with self.assertRaises(ValueError):
            probe(dict(directory=str(logs), owner='other'))

    def test_stopped_writeslice_matches_one_process_inode_handle_and_flush(self):
        access = self.root/'access_111_2026-12-29.log'
        error = self.root/'dingo-client.error.log.20261229-182405.111'
        lines = ('[2026-12-29 18:24:05.496] [fuse_access] [info] [31:1:1] create (17,y): OK  (901,[]) [fh:6]\n'
                 '[2026-12-29 18:24:05.507] [fuse_access] [info] [31:1:1] write (901,4096,0): OK (4096) [fh:6]\n'
                 '[2026-12-29 18:24:05.516] [fuse_access] [info] [31:1:1] flush (901): Internal (errno:10029)  [fh:6]\n')
        rpc = ('E20261229 18:24:05.513947 123 rpc.h:402] [meta.rpc.mds][host:6900][WriteSlice][564us] '
               'fail, retry(0) request(info { request_id: "PRIVATE" retry_times: 1 } context { epoch: 90 } '
               'fs_id: 10056 ino: 901 delta_slices { slices { id: 222 size: 4096 len: 4096 } }) '
               'response(info {} error { errcode: ESERVICE_STOPPED errmsg: "service is stopped" })\n')
        access.write_text(lines)
        error.write_text(rpc)
        req = dict(directory=str(self.root), writeslice_run=RUN)
        key = 'stopped_writeslice'
        result = probe(req)
        evidence = result[key]
        self.assertEqual((evidence['run'], evidence['slot']), (RUN, 1))
        self.assertEqual(evidence['flush_ms'] - evidence['write_ms'], 9)
        self.assertNotIn('PRIVATE', json.dumps(result))
        self.assertNotIn(key, diag.validate_sample(result))
        self.assertNotIn(key, probe(dict(directory=str(self.root))))
        for old, new in [('901', '902'), ('retry(0)', 'retry(1)'), ('[WriteSlice]', '[Lookup]'),
                         ('ESERVICE_STOPPED', 'ETIMEOUT'), ('.513947', '.517000')]:
            error.write_text(rpc.replace(old, new))
            self.assertNotIn(key, probe(req), old)
        error.write_text(rpc)
        for invalid in (lines.replace('flush (901)', 'flush (920)'), lines.replace('4096) [fh:6]', '4096) [fh:9]'),
                        lines.replace('10029', '10016'), lines + lines):
            access.write_text(invalid)
            self.assertNotIn(key, probe(req))
        access.write_text(lines)
        error.rename(error.with_suffix('.222'))
        self.assertNotIn(key, probe(req))

    def test_server_window_formats(self):
        stamp = dt.datetime(2026, 1, 2, 3, 4, 5)
        (self.root/'store.error.log.20260102-030405.1').write_text(
            'E20260102 03:03:04.1111 SECRET ENOENT\nE20260102 03:04:05.123 SECRET EIO\n'
            '[E00][20260102 03:04:06.2345] SECRET ECONNRESET\n'
            '[W00][20260102 03:05:06.2345] ESTALE\nmalformed SECRET ENOSPC')
        with patch('time.time', return_value=stamp.timestamp()+60):
            sample = probe(dict(directory=str(self.root), service='store', since=stamp.timestamp()-60))
        self.assertEqual(sample['files'][0]['counts'], {'EIO': 1, 'ECONNRESET': 1})
        self.assertEqual(sample['files'][0]['unparsed'], 1)
        self.assertNotIn('SECRET', json.dumps(sample))

    def test_discovery_and_timeout(self):
        raw = ('cluster name : cluster\n'
               'a5f633b5772b coordinator node 1/1 id Up 18 hours 7500,6500 /logs/coordinator /data -\n'
               '458ab98d9dae mds other 1/1 id Up 5 days 6900 /logs/mds - -\n'
               '458ab98d9dae store node 1/1 id Up 5 days 6900 /logs/../store - -')
        self.site.services = diag.services(raw, 'cluster', {'node': HOST})
        self.assertEqual(len(self.site.services), 1)
        with self.assertRaises(ValueError):
            diag.services(raw, 'wrong', {'node': HOST})
        with patch.object(diag, 'ssh', side_effect=TimeoutError):
            self.assertEqual(self.site.server_samples(self.row['start'])[0]['state'], 'UNAVAILABLE')

    def test_managed_and_role_boundaries(self):
        loc = dict(self.location, Role='client2', Kind='managed', Directory='/work/'+RUN+'-client2/log')
        self.assertEqual(self.site.location(loc, RUN)['directory'], loc['Directory'])
        for edit in (dict(Host='other'), dict(Port=9), dict(Directory='/private'), dict(Run='other')):
            with self.assertRaises(ValueError):
                self.site.location(dict(loc, **edit), RUN)

    def test_fail_and_known_bug_archive_after_cleanup(self):
        sample = dict(state='OK', files=[dict(source='client', counts={'EIO': 3, 'SECRET': 1},
                                               unparsed=0, truncated=False, raw='SECRET')])
        (self.directory/'sample-fs1.json').write_text(json.dumps(sample))
        self.progress.poll(self.root)
        self.progress.poll(self.root)
        for result in ('FAIL','KNOWN_BUG'):
            with patch.object(self.site, 'server_samples', side_effect=TimeoutError):
                self.progress.finish(dict(self.row, result=result, note='SECRET'))
            data = json.loads(self.archive.read_text())
            self.assertEqual(data['result'], result)
            self.assertEqual(data['clients']['fs1']['files'][0]['counts'], {'EIO':3})
            self.assertNotIn('SECRET', self.archive.read_text())
        self.assertEqual(self.progress.path.read_text().count('[client] fs1'), 1)
        self.assertNotIn('SECRET', self.progress.path.read_text())

    def test_no_public_archive_for_pass(self):
        sample = self.directory/'sample-fs1.json'
        sample.write_text('{"state":"EMPTY"}')
        self.progress.poll(self.root)
        self.progress.finish(dict(self.row, result='PASS', health='CLEAN'))
        self.assertFalse(sample.exists())
        self.assertFalse(self.archive.exists())

    def test_interrupted_local_only_and_bad_input(self):
        (self.directory/'sample-fs1.json').write_text('SECRET bad json')
        self.progress.poll(self.root)
        with patch.object(self.site, 'server_samples') as fetch:
            self.progress.finish(dict(self.row, released=False, health='DIRTY'), interrupted=True)
            fetch.assert_not_called()
        self.assertEqual(json.loads(self.archive.read_text())['clients']['fs1']['state'], 'UNAVAILABLE')
        self.assertNotIn('SECRET', self.archive.read_text())

    def test_owner_mismatch_and_observer_error(self):
        self.journal['OwnerRunID'] = 'wrong'
        (self.directory/'fault.json').write_text(json.dumps(self.journal))
        self.progress.poll(self.root)
        self.assertIsNone(self.logs.directory)
        with patch.object(self.logs, 'finish', side_effect=OSError('SECRET')):
            self.progress.finish(dict(self.row, result='PASS'))
        self.assertIn('CASE END | PASS', self.progress.path.read_text())
        self.assertNotIn('SECRET', self.progress.path.read_text())


if __name__ == '__main__':
    unittest.main()
