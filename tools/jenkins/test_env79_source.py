"""Local Git repositories, fake runner and synthetic journals. No site access."""
from pathlib import Path
from types import SimpleNamespace
import os
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import yaml
import env79_source as ci
from install_env79 import render


class BuildTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.base = Path(tmp.name).resolve()
        site = self.base/'site'
        source = self.base/'framework'
        tool = self.base/'tool'
        self.enterContext(patch.multiple(ci, HOME=self.base/'ci', SITE=site, VAR=tool/'var',
                       CAMPAIGNS=site/'output/fault', RUNTIME=site/'.runtime/fault/env79',
                       GO=str(source), TOOL=str(tool)))
        self.enterContext(patch.dict(os.environ, ACTION='RUN', ENV79_PIPELINE_VERSION='v1',
                                     SOURCE_REVISION='', RESUME_FROM='', GIT_ALLOW_PROTOCOL='file'))
        for path in [ci.RUNTIME, ci.CAMPAIGNS, ci.VAR, source/ci.CFG.parent, source/'tools/jenkins']:
            path.mkdir(parents=True)
        ci.command('git','init','-q','-b','v5.2',tool)
        ci.command('git','init','-q','-b','main',source)
        self.rev = self.commit(tool, 'one')
        lock = yaml.safe_load((Path(__file__).resolve().parents[2]/ci.LOCK).read_text())
        lock['chaos_tool'].update(repository=ci.TOOL, revision=self.rev)
        (source/ci.LOCK).write_text(yaml.safe_dump(lock))
        (source/ci.CFG).write_text(''.join(f'client_port: {port}\n' for port in [11079,11098,11036]))
        (source/'tools/jenkins/env79_source.py').touch()
        self.head = self.commit(source, 'one')
        self.first = ci.build_path('1')
        self.second = ci.build_path('2')
        self.enterContext(patch.object(ci, 'python_env', lambda p, _: p.mkdir()))
        original = ci.command

        def command(*args, **kwargs):
            if args[:2] == ('go','build'):
                binary = kwargs['cwd']/'bin/runner'
                binary.parent.mkdir()
                binary.write_bytes(b'original')
            elif args[0]=='go':
                return 'fixture'
            else:
                return original(*args, **kwargs)
        self.enterContext(patch.object(ci, 'command', command))

    def commit(self, repo, message):
        (repo/'version').write_text(message)
        ci.git(repo,'add','.')
        ci.git(repo,'-c','user.name=test','-c','user.email=t@example.org','commit','-qm',message)
        return ci.git(repo,'rev-parse','HEAD')

    def test_fresh_main_pinned_tool_and_shared_state(self):
        ci.prepare('1')
        latest = self.commit(Path(ci.GO), 'two')
        self.commit(Path(ci.TOOL), 'two')
        ci.prepare('2')
        self.assertEqual(ci.verify(self.first)['identity']['go'], self.head)
        info = ci.verify(self.second)
        self.assertEqual(info['identity']['go'], latest)
        self.assertEqual(info['status'], 'UPDATE_PENDING')
        self.assertEqual(info['identity']['chaos'], self.rev)
        for path in ('go/.runtime','chaos/var'):
            self.assertTrue((self.first/path).samefile(self.second/path))
        (self.first/'chaos/extra.py').touch()
        with self.assertRaises(SystemExit):
            ci.verify(self.first)
        ci.verify(self.second)
        (self.second/'go/bin/runner').write_bytes(b'changed')
        with self.assertRaises(SystemExit):
            ci.verify(self.second)

    def test_no_stale_fallback_or_untrusted_pin(self):
        ci.prepare('1')
        os.environ['SOURCE_REVISION'] = self.rev
        with self.assertRaises(subprocess.CalledProcessError):
            ci.prepare('2')
        os.environ['SOURCE_REVISION'] = ''
        Path(ci.GO).rename(self.base/'offline')
        with self.assertRaises(subprocess.CalledProcessError):
            ci.prepare('3')

    def test_resume_offline_does_not_expand_or_repeat(self):
        ci.prepare('1')
        catalog = {k:dict(ID=k) for k in 'abcd'}
        first = ci.Campaign(self.first)
        first.approve(catalog, list('abc'))
        first.claim('a', catalog['a'])
        os.environ['RESUME_FROM'] = '1'
        with patch.object(ci,'fetch',side_effect=AssertionError), patch.object(ci,'python_env',side_effect=AssertionError):
            ci.prepare('2')
        self.assertEqual(ci.verify(self.second)['identity'], ci.verify(self.first)['identity'])
        new = ci.Campaign(self.second)
        with self.assertRaises(SystemExit):
            new.select(catalog, ['d'], True)
        with self.assertRaises(SystemExit):
            new.select(dict(catalog, c={}), list(catalog), False)
        self.assertEqual(new.select(catalog, list('dcba'), False), list('bc'))
        new.approve(catalog, ['b'])
        with self.assertRaises(SystemExit):
            new.claim('c', catalog['c'])
        new.claim('b', catalog['b'])
        with self.assertRaises(SystemExit):
            new.claim('b', catalog['b'])
        with self.assertRaises(SystemExit):
            ci.Campaign(self.second).select(catalog, list(catalog), False)
        for chain in ['1,1','2,1','1,3','-1','../1']:
            with self.assertRaises(SystemExit):
                ci.parents(chain,'3')

    def test_recovery_only_original_owner_without_fetch(self):
        ci.prepare('1')
        args = SimpleNamespace(case='case', run_id='A'*26, allow_external_fault=True, allow_high_risk=False)
        path = self.first/'go/output/fault'/args.case/args.run_id
        path.mkdir(parents=True)
        journal = dict(OwnerRunID=args.run_id, Plan=dict(ID=args.case, Revision=self.rev))
        ci.write(path/'fault.json', journal)
        marker = ci.RUNTIME/ci.PENDING
        marker.write_text(str(path))
        with self.assertRaises(SystemExit):
            ci.prepare('2')
        verify = ci.verify(self.first)
        with patch.object(ci,'verify',return_value=verify), patch.object(ci,'fetch',side_effect=AssertionError), \
                patch.object(subprocess,'run') as run:
            ci.recover(self.first, args)
            run.assert_called_once()
            self.assertEqual(run.call_args.kwargs['cwd'], self.first/'go')
            self.assertEqual(run.call_args.kwargs['env']['DINGOFS_CHAOS_TOOL_PATH'], str(self.first/'chaos'))
            journal['OwnerRunID']='B'*26
            ci.write(path/'fault.json', journal)
            with self.assertRaises(SystemExit):
                ci.recover(self.first, args)
            self.assertEqual(run.call_count, 1)
        self.assertEqual(marker.read_text(), str(path))

    def test_independent_python_copies_have_stable_content(self):
        env = ci.RunnerEnv(symlinks=False, with_pip=False)
        for dest in (self.first, self.second):
            env.create(dest)
            self.assertFalse((dest/'bin/activate').exists())
            self.assertNotIn(str(dest), (dest/'pyvenv.cfg').read_text())
            self.assertEqual(ci.command(dest/'bin/python3', '-IB', '-c', 'import sys;print(sys.prefix)'), str(dest))
        self.assertEqual(ci.tree_hash(self.first, ('lib64',)), ci.tree_hash(self.second, ('lib64',)))

    def test_render_installs_by_digest(self):
        launchers = self.base/'launchers'
        source = Path(__file__).resolve().parent
        text = render(source, launchers)
        self.assertIn(ci.digest(source/'env79_source.py'), text)
        self.assertEqual(render(source, launchers), text)
        self.assertNotIn('@PIPELINE_VERSION@', text)
