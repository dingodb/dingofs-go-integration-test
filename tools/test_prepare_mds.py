import contextlib
import io
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parent))
import prepare_mds as mds

IMAGE = mds.REPO + 'v5.1-4efd80d'


class InventoryTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.tool = self.root / 'deploy.py'
        self.tool.write_text('raise AssertionError("not a real deployment")')
        self.env = mds.load_preset(mds.DEFAULT_CLUSTER)

    def generate(self, *extra, image=IMAGE, cluster=None):
        out = self.root / ((cluster or 'mds') + '.json')
        if cluster:
            extra = (*extra, '--cluster', cluster)
        name = mds.ALIASES.get(cluster, cluster or mds.DEFAULT_CLUSTER)
        argv = ['prepare_mds', '--deploy-tool', str(self.tool), '--image', image, '--output', str(out), *extra]
        with patch.object(sys, 'argv', argv), patch.object(mds.subprocess, 'run') as run:
            mds.main()
            run.assert_called_once_with(mds.deploy_command(self.tool, image, False, name), check=True)
        return json.loads(out.read_text())

    def test_read_only_is_default(self):
        inv = self.generate()
        self.assertEqual(inv['upgrade_steps'], [])
        self.assertEqual(len(inv['components']), 3)
        self.assertEqual(inv['binding']['managed_cluster'], 'v5.1')
        for item in inv['components']:
            self.assertEqual(item['spec']['target_version'], IMAGE)
            self.assertIn('--probe', item['inspect_argv'])

    def test_only_mds_and_pinned_code(self):
        inv = self.generate('--allow-upgrade')
        cmd = inv['upgrade_steps'][0]['argv']
        with patch.object(sys, 'argv', cmd[2:]), patch.object(mds.os, 'execv') as execute:
            mds.main()
            actual = execute.call_args.args[1]
            self.assertEqual(actual[actual.index('--components')+1], 'dingofs')
            self.assertEqual(actual[actual.index('--cluster-mode')+1], 'upgrade')
            self.assertIn('--execute', actual)
            self.tool.write_text('changed')
            with self.assertRaisesRegex(ValueError, 'changed'):
                mds.main()
            execute.assert_called_once()

    def test_all_presets_match_runner_and_upgrade_command(self):
        names = {"16", "16-tikv", "16-dingofs", "40", "40-dingofs", "40-tikv", "40-dingofs-tikv",
                 "79-rocky", "79-rocky-tikv", "db-dingofs", "db-dingofs-tikv"}
        self.assertEqual(set(mds.CLUSTERS), names)
        for name in sorted(names):
            with self.subTest(cluster=name):
                inv = self.generate('--allow-upgrade', cluster=name)
                filename = name.removesuffix("-tikv") + ("-TiKV" if name.endswith("-tikv") else "-DingoStore")
                if name not in {"40-dingofs", "16-tikv"}:
                    filename = "managed/" + filename
                path = mds.PRESETS.parent / "environments" / (filename + ".yaml")
                env = mds.yaml.safe_load(path.read_text())["environment"]
                self.assertEqual(env["deployment_ref"], name)
                preset = mds.load_preset(name)
                binding = dict(environment_id=name, cluster_id=name, endpoints=preset["mds_addr"].split(","),
                               **{key: preset[key] for key in ("filesystem", "managed_cluster", "topology", "deploy_user")})
                self.assertEqual(inv["binding"], binding)
                self.assertEqual(inv["cluster_id"], name)
                self.assertEqual(inv["lock_file"], str(self.root / (mds.CLUSTERS[name] + "-mds.lock")))
                count = 9 if name in {"16-tikv", "db-dingofs", "db-dingofs-tikv"} else 3
                self.assertEqual(len(set(item["spec"]["id"] for item in inv["components"])), count)
                self.assertEqual([item["spec"]["host"] for item in inv["components"]], binding["endpoints"])
                for item in inv["components"]:
                    args = item["inspect_argv"]
                    self.assertEqual(args[args.index("--cluster") + 1], name)
                    self.assertEqual(args[-1], item["spec"]["host"])
                cmd = inv["upgrade_steps"][0]["argv"]
                with patch.object(sys, "argv", cmd[2:]), patch.object(mds.os, "execv") as execute:
                    mds.main()
                    execute.assert_called_once_with(sys.executable, mds.deploy_command(self.tool, IMAGE, True, name))
        alias = self.generate('--allow-upgrade', cluster='16-tikv-rdma')
        self.assertEqual(alias, json.loads((self.root / '16-tikv.json').read_text()))

    def test_excluded_clusters_and_foreign_fingerprint(self):
        for name in ("29", "29-tikv", "../40"):
            with self.subTest(name=name), contextlib.redirect_stderr(io.StringIO()), self.assertRaises(SystemExit):
                self.generate(cluster=name)
        args = self.generate("--allow-upgrade", cluster="40")["upgrade_steps"][0]["argv"][2:]
        args[args.index("--cluster") + 1] = "40-tikv"
        with patch.object(sys, "argv", args), patch.object(mds.os, "execv") as execute:
            with self.assertRaisesRegex(ValueError, "changed"):
                mds.main()
            execute.assert_not_called()

    def test_service_routing_and_users(self):
        self.tool.with_name("inventory.py").write_text("")
        env = mds.load_preset("79-rocky")
        with patch.object(mds.subprocess, "run") as run:
            run.return_value.stdout = '["/logs/mds"]'
            mds.probe(env, "10.225.10.124:6900", self.tool)
            control, node = run.call_args_list
            self.assertIn("rocky@10.220.70.79", control.args[0])
            self.assertIn("rocky@10.220.70.98", node.args[0])
            self.assertIn(env["ssh_identity"], node.args[0])
            for call in (control, node):
                compile(call.kwargs["input"], "<ssh>", "exec")
            with self.assertRaisesRegex(ValueError, "unknown endpoint"):
                mds.probe(env, "10.220.70.98:6900", self.tool)
            self.assertEqual(run.call_count, 2)
        for name, user in [("16-tikv", "root"), ("16-dingofs", "dingofs")]:
            env = mds.load_preset(name)
            argv = mds.ssh_command(env, env["control_host"])
            self.assertIn("sunjj@10.220.32.16", argv)
            self.assertIn("sudo -n -u " + user + " -H --", argv[-1])

    def test_replicas_must_match_distinct_listeners(self):
        containers = [dict(Id="c2"), dict(Id="c1"), dict(Id="c3")]
        ports = ["6910", "6911", "6912"]
        mapping = dict(zip(ports, ("101", "102", "103")))

        def reply(engine, *argv):
            if engine == "ss":
                return "users:((mds,pid=" + mapping[argv[-1][-4:]] + ",fd=42))"
            return "PID\n  10" + argv[1][1]

        with patch.object(mds, "run", side_effect=reply):
            for engine in ("podman", "docker"):
                self.assertEqual(mds.replica(engine, containers, ports, "6910")["Id"], "c1")
                for pid in ("101", "999"):
                    with patch.dict(mapping, {"6912": pid}), self.assertRaises(ValueError):
                        mds.replica(engine, containers, ports, "6910")
                with self.assertRaises(ValueError):
                    mds.replica(engine, containers[:2], ports, "6910")

    def test_no_latest(self):
        with self.assertRaises(ValueError):
            self.generate(image=mds.REPO + 'latest')

    def test_probe_checks_topology_and_live_image(self):
        env = self.env
        host = env['control_host']
        endpoint = env['mds_addr'].split(',')[0]
        container = dict(Name='dingofs-mds-abc', Id='abc', Image='sha256:1',
                         ImageName=IMAGE, State=dict(Running=True, StartedAt='time'),
                         Mounts=[dict(Source=env['mds_container_paths'][0])])
        replies = {'id': env['deploy_user'], 'hostname': host, 'list': '* v5.1',
                   'fs': json.dumps(dict(error=dict(code=0),fs_infos=[dict(fs_name=env['filesystem'])])),
                   'ps': 'abc', 'inspect': json.dumps([container]), 'image': '[{"Id":"1"}]'}
        resolved = dict(dependency_images=env['dependency_images'],node_overrides={
            n:dict(mds_container_paths=env['mds_container_paths']) for n in env['nodes']})

        def respond(argv, **kwargs):
            key = argv[2] if argv[0] == env['dingo'] else argv[1] if argv[0] in (env['tool'], 'podman') else argv[0]
            return replies[key]

        def probe():
            mds.remote_probe(env, endpoint, mds.remote_topology(env, host))

        with patch.object(mds, 'resolve_inventory', return_value=resolved, create=True), \
             patch('subprocess.check_output', side_effect=respond), patch('os.chdir'), \
             patch('socket.create_connection'), contextlib.redirect_stdout(io.StringIO()) as buf:
            probe()
            self.assertEqual(json.loads(buf.getvalue())['version'], IMAGE)
            digest = mds.REPO[:-1] + '@sha256:' + 'a' * 64
            with patch.dict(replies, inspect=json.dumps([dict(container, ImageName=digest)])):
                probe()
                self.assertEqual(json.loads(buf.getvalue().splitlines()[-1])['version'], digest)
            nested = dict(error=dict(code=0), result=dict(fs_infos=[dict(fs_name=env['filesystem'])]))
            with patch.dict(replies, fs=json.dumps(nested)):
                probe()
            for key, bad in [('fs', json.dumps(dict(nested, error=dict(code=1)))),
                             ('fs', json.dumps(dict(nested, result=dict(fs_infos=[dict(fs_name='other')])))),
                             ('id', 'root'), ('hostname', '10.220.32.16'),
                             ('list', '* mds-tikv'), ('image', '[{"Id":"2"}]'),
                             ('inspect', '[]'), ('fs', '{}')]:
                with self.subTest(key=key), patch.dict(replies, {key: bad}), self.assertRaises(ValueError):
                    probe()


if __name__ == '__main__':
    unittest.main()
