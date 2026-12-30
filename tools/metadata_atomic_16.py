"""Plan or run the three-host metadata checks using the existing 16-tikv lock."""
import argparse
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
ENV = ROOT / 'configs/environments/16-tikv.yaml'
CASES = {
    'atomic': ('namespace', 'namespace-atomic', None),
    'subtree': ('file', 'regression', 'meta.cross_parent_subtree'),
    'xattr': ('file', 'integration', 'xattr.namespace_mutation_matrix'),
}


def inventory(swapped, dentry_zero):
    original = ENV.read_text(encoding='utf-8')
    prefix, sep, integration = original.partition('\n  integration:')
    host = '    node17: {node: 2, dingo_binary: /home/sunjj/pkg/dingofs_main/dingo}'
    clients = '      hosts: [node16, node17]'
    marker = '      # overrides:'
    if (not sep or prefix.count(host) != 1 or '    node18:' in prefix
            or integration.count(clients) != 1 or '      overrides:' in integration):
        raise ValueError('16-tikv inventory changed, recheck node and client bindings')
    third = host.replace('node17:', 'node18:').replace('node: 2', 'node: 3')
    prefix = prefix.replace(host, host + '\n' + third)
    order = 'node17, node16' if swapped else 'node16, node17'
    integration = integration.replace(clients, f'      hosts: [{order}, node18]')
    if dentry_zero:
        if integration.count(marker) != 1:
            raise ValueError('missing client override marker')
        override = '      overrides:\n        node17:\n          conf: {vfs_meta_dentry_cache_ttl_s: 0}'
        integration = integration.replace(marker, override)
    return prefix + sep + integration


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('group', choices=CASES)
    parser.add_argument('--runner', type=Path, default=ROOT / 'bin/dingofs-test-runner')
    parser.add_argument('--run', action='store_true', help='execute on 16-tikv (default is plan only)')
    parser.add_argument('--swapped', action='store_true', help='exchange the two participants')
    parser.add_argument('--case', help='one case in namespace-atomic')
    parser.add_argument('--dentry-zero', action='store_true', help='subtree control on node17 only')
    args = parser.parse_args()
    if (args.swapped or args.case) and args.group != 'atomic':
        parser.error('--swapped and --case are for atomic only')
    if args.dentry_zero and args.group != 'subtree':
        parser.error('--dentry-zero requires subtree')
    config, suite, case = CASES[args.group]
    action = ['run', '--keep-report', '--lock-wait', '3m'] if args.run else ['plan', '--dry-run']
    selection = ['--case', case or args.case] if case or args.case else ['--strict-coverage']
    # Relative deployment references and credentials resolve from the inventory directory.
    with tempfile.NamedTemporaryFile(mode='w', encoding='utf-8', dir=ENV.parent, suffix='.tmp') as f:
        f.write(inventory(args.swapped, args.dentry_zero))
        f.flush()
        cmd = [args.runner.resolve(), *action, '--environment', f.name, '--config',
               f'configs/suites/filesystem/{config}.yaml', '--suite', suite, *selection]
        return subprocess.run(cmd, cwd=ROOT).returncode


if __name__ == '__main__':
    raise SystemExit(main())
