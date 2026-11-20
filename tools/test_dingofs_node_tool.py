import importlib.util
import pathlib
import tempfile
import unittest
from unittest import mock
import subprocess

spec = importlib.util.spec_from_file_location('node_tool', pathlib.Path(__file__).with_name('dingofs_node_tool.py'))
node = importlib.util.module_from_spec(spec)
spec.loader.exec_module(node)

class ScopeTests(unittest.TestCase):
    def test_command_failure_retains_stdout_diagnostic(self):
        result = subprocess.CompletedProcess(['dingo'], 1, 'confirmation required', '')
        with mock.patch.object(node.subprocess, 'run', return_value=result):
            with self.assertRaisesRegex(RuntimeError, 'confirmation required'):
                node.command(['dingo'])

    def test_existing_cluster_upgrade_uses_noninteractive_mds_command(self):
        with tempfile.TemporaryDirectory() as d:
            p = pathlib.Path(d) / 'topology.yaml'
            source = 'container_image: harbor.zetyun.cn/dingofs/dingofs:abcdef0\n'
            p.write_text(source)
            plan = dict(runtime_user='dingofs', dingo='/opt/dingo', managed_cluster='qa',
                        topology=str(p), target_version='fe4384a', topology_hashes=[node.text_hash(source)])
            def run(argv, **kwargs):
                if argv[1:] == ['cluster', 'list']: return '* qa\n'
                if argv[1:] == ['config', 'show']: return source
                return ''
            with mock.patch.object(node, 'command', side_effect=run) as cmd, mock.patch.object(node, 'write_backup'):
                node.server_upgrade(plan)
            calls = [c.args[0] for c in cmd.call_args_list]
            self.assertIn(['/opt/dingo','config','commit',str(p),'-f'], calls)
            self.assertIn(['/opt/dingo','cluster','upgrade','--role','mds','--local','-f'], calls)
            self.assertFalse(any('deploy' in c for c in calls))

    def test_version_requires_real_commit(self):
        self.assertEqual(node.commit_version('main, ci/cd build-main:f018b8dc2 + relwithdebinfo'), 'f018b8d')
        self.assertEqual(node.commit_version('main-fe4384a0b [local]'), 'fe4384a')
        with self.assertRaises(ValueError): node.commit_version('latest')

    def test_config_matching_is_exact(self):
        self.assertTrue(node.matches_args(['/opt/dingo-cache','--conf=/srv/cache/config'], '/srv/cache/config'))
        self.assertFalse(node.matches_args(['/opt/dingo-cache','--conf=/srv/cache/config-other'], '/srv/cache/config'))
        self.assertTrue(node.matches_args(['/opt/dingo-cache','--conf','/srv/cache/config'], '/srv/cache/config'))

    def test_multiple_config_files_are_rejected(self):
        self.assertFalse(node.matches_args(['cache','--conf=/srv/a','--flagfile=/srv/b'], '/srv/a'))
        self.assertFalse(node.matches_args(['cache','--conf=/srv/a','-flagfile=/srv/b'], '/srv/a'))

    def test_cli_scope_overrides_are_rejected(self):
        for flag in ('--mds_addrs=other:6700', '-mds_addrs=other:6700', '-group_name'):
            with self.assertRaises(ValueError): node.check_cli_scope(['cache', flag])

    def test_script_scope_must_match_config_and_mount(self):
        r={'config':'/srv/a/client.conf','run_script':'/srv/a/run.sh','spec':{'kind':'client','mount':'/mnt/a'},'meta_url':'mds://host:1/fs'}
        text='g_conf="${CURRENT_DIR}/client.conf"\ng_mnt="/mnt/a"\ng_mdsaddr="mds://host:1"\ng_fsname="fs"\n'
        node.check_run_scope(r,text)
        with self.assertRaises(ValueError): node.check_run_scope(r,text.replace('/mnt/a','/mnt/b'))
        with self.assertRaises(ValueError): node.check_run_scope(r,text.replace('${CURRENT_DIR}/client.conf','/srv/b/client.conf'))

    def test_topology_scope_rejects_other_deployment(self):
        a='nodes: [a]\ncontainer_image: harbor.zetyun.cn/dingofs/dingofs:abcdef0\n'
        node.check_topology_scope(a,a,[node.text_hash(a)])
        with self.assertRaises(ValueError):node.check_topology_scope(a,a.replace('[a]','[b]'),[node.text_hash(a)])
        with self.assertRaises(ValueError):node.check_topology_scope(a,a,['wrong-hash'])

    def test_restart_script_changes_only_binary(self):
        old='#!/bin/bash\ng_bin="/opt/old"\ng_mount="/mnt/fs"\nexec "$g_bin" "$g_mount"\n'
        new=node.replace_run_binary(old,['/opt/old'],'/opt/new')
        self.assertEqual(new,old.replace('/opt/old','/opt/new'))
        with self.assertRaises(ValueError):node.replace_run_binary(old,['/opt/other'],'/opt/new')
        with self.assertRaises(ValueError):node.replace_run_binary(old+ 'g_bin=/opt/old\n',['/opt/old'],'/opt/new')

    def test_topology_replaces_only_dingofs_image(self):
        old='container_image: harbor.zetyun.cn/dingofs/dingofs:f018b8d\n  container_image: harbor.zetyun.cn/dingodb/dingo-store:old\n'
        new=node.replace_topology(old,'fe4384a')
        self.assertIn('dingofs:fe4384a',new)
        self.assertIn('dingo-store:old',new)
        with self.assertRaises(ValueError):node.replace_topology(old,'latest')
        with self.assertRaises(ValueError):node.replace_topology('other: value','fe4384a')

    def test_cache_scope_rejects_other_mds(self):
        r={'mds_addrs':['a:1','b:1'],'cache_group':'qa','endpoint':'a:20'}
        settings={'mds_addrs':'b:1,a:1','group_name':'qa','listen_ip':'a','listen_port':'20'}
        node.check_cache_scope(r,settings)
        settings['mds_addrs']='a:2,b:2'
        with self.assertRaises(ValueError):node.check_cache_scope(r,settings)

if __name__=='__main__':unittest.main()
