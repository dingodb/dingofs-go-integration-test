"""Trusted env79 source preparation and offline recovery. Use python3 -I -B."""
import argparse
from contextlib import contextmanager
import fcntl
import hashlib
from importlib import metadata
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import venv

import yaml

BASE = Path('/mnt/disk1/sunx-ai')
HOME = BASE / '.env79-ci'
SITE = BASE / 'dingofs-go-integration-test'
VAR = BASE / 'dingofs-chaos-tool/var'
RUNTIME = SITE / '.runtime/fault/cluster_10_220_70_79'
CAMPAIGNS = SITE / 'output/fault'
PENDING = 'cluster_10_220_70_79_external_chaos.lock.pending'
GO = 'git@github.com:dingodb/dingofs-go-integration-test.git'
TOOL = 'git@gitlab.datacanvas.com:dingofs/dingofs-chaos-tool.git'
CFG = Path('configs/environments/dedicated/79-dingostore.yaml')
LOCK = Path('configs/dependencies.yaml')
PACKAGES = {'PyYAML': 'yaml', 'requests': 'requests', 'urllib3': 'urllib3',
            'charset-normalizer': 'charset_normalizer', 'certifi': 'certifi', 'idna': 'idna'}
SHA = re.compile('[0-9a-f]{40}')


def require(ok, message):
    if not ok:
        raise SystemExit(message)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def fingerprint(obj):
    return hashlib.sha256(json.dumps(obj, sort_keys=True, separators=(',', ':')).encode()).hexdigest()


def write(path, data):
    temp = path.with_suffix('.tmp')
    temp.write_text(json.dumps(data, indent=2, ensure_ascii=False) + '\n')
    temp.replace(path)


def read(path):
    return json.loads(path.read_text())


def command(*args, cwd=None, timeout=120):
    return subprocess.run(args, cwd=cwd, check=True, stdout=subprocess.PIPE, text=True,
                          stdin=subprocess.DEVNULL, timeout=timeout).stdout.strip()


def git(repo, *args):
    return command('git', '-C', repo, *args)


@contextmanager
def exclusive(path):
    with path.open('a') as handle:
        fcntl.flock(handle, fcntl.LOCK_EX | fcntl.LOCK_NB)
        yield


def fetch(cache, url, branch):
    if not cache.exists():
        command('git', 'init', '--bare', '-q', '-b', branch, cache)
    ref = 'refs/heads/' + branch
    # No stale fallback and no forced updates if a release branch is rewritten.
    git(cache, 'fetch', '-q', '--no-tags', url, ref+':'+ref)
    return git(cache, 'rev-parse', '--verify', ref)


def checkout(cache, dest, revision, head):
    require(SHA.fullmatch(revision), 'expected full commit SHA')
    git(cache, 'merge-base', '--is-ancestor', revision, head)
    command('git', 'clone', '-q', '--no-hardlinks', '--no-checkout', cache, dest)
    git(dest, 'checkout', '-q', '--detach', revision)
    require(git(dest, 'rev-parse', 'HEAD') == revision and
            not git(dest, 'status', '--porcelain', '--ignored'), 'unclean source checkout')


def dependency(path):
    lock = yaml.safe_load(path.read_bytes())
    tool = lock['chaos_tool']
    require(lock['schema_version'] == 1 and tool['repository'] == TOOL and tool['branch'] == 'v5.2'
            and tool['protocol_version'] == 2 and SHA.fullmatch(tool['revision'])
            and set(lock['python']) == set(PACKAGES), 'invalid dependency lock')
    return tool['revision'], lock['python']


class RunnerEnv(venv.EnvBuilder):
    # All calls use the explicit interpreter/PATH. Activation scripts embed
    # stale absolute paths when copying a build for offline resume.
    def setup_scripts(self, context):
        pass

    def create_configuration(self, context):
        super().create_configuration(context)
        cfg = Path(context.env_dir)/'pyvenv.cfg'
        # Drop only the informational venv creation command, never "home".
        cfg.write_text(''.join(line for line in cfg.read_text().splitlines(True)
                               if not line.startswith('command = ')))


def python_env(dest, packages):
    # Copy only exact, preinstalled packages. No pip, user site or editable paths.
    RunnerEnv(symlinks=False, with_pip=False).create(dest)
    if (dest/'lib64').is_symlink():
        (dest/'lib64').unlink()  # redundant alias on Linux
    python = dest/'bin/python3'
    site = Path(command(python, '-IB', '-c', 'import sysconfig;print(sysconfig.get_path("purelib"))'))
    require(site.is_relative_to(dest), 'unexpected Python installation')
    for name, package in PACKAGES.items():
        dist = metadata.distribution(name)
        require(dist.version == packages[name], 'Python version mismatch: '+name)
        shutil.copytree(dist.locate_file(package), site/package,
                        ignore=shutil.ignore_patterns('__pycache__', '*.pyc'))
        info = next(f.parent for f in dist.files if f.name == 'METADATA' and f.parent.suffix == '.dist-info')
        shutil.copytree(dist.locate_file(info), site/info)
    command(python, '-IB', '-c', 'import yaml, requests, certifi, charset_normalizer, urllib3, idna')


def tree_hash(root, omit=()):
    files = {}
    for entry in root.iterdir():
        if entry.name in omit:
            continue
        require(not entry.is_symlink(), 'unexpected link: '+str(entry))
        files[entry.name] = tree_hash(entry) if entry.is_dir() else digest(entry)
    return fingerprint(files)


def identity(folder):
    go, tool = folder/'go', folder/'chaos'
    for path in (folder, go, tool, folder/'python', VAR, RUNTIME, CAMPAIGNS):
        require(path.is_dir() and path.resolve() == path, 'missing or redirected path: '+str(path))
    require((go/'.runtime').resolve(strict=True) == SITE/'.runtime' and
            (tool/'var').resolve(strict=True) == VAR and RUNTIME.is_dir()
            and CAMPAIGNS.is_dir(), 'shared runtime missing or replaced')
    return dict(go=git(go, 'rev-parse', 'HEAD'), chaos=git(tool, 'rev-parse', 'HEAD'),
                framework_sha256=tree_hash(go, ('.git', '.runtime', 'output', 'evidence', 'last-error.log',
                                              'baseline.log', 'precheck.log', 'storage-precheck.log')),
                tool_sha256=tree_hash(tool, ('.git', 'var', 'logs', 'runs', 'reports')),
                python_sha256=tree_hash(folder/'python'), python_version=sys.version.split()[0],
                lock_sha256=digest(go/LOCK), runner_sha256=digest(go/'bin/runner'),
                config_sha256=digest(go/CFG), launcher_sha256=digest(folder/'launcher.py'))


def verify(folder):
    manifest = read(folder/'versions.json')
    require(folder == build_path(manifest['build']), 'build path mismatch')
    require(manifest == read(folder/'go/evidence/source-versions.json'), 'version record mismatch')
    require(identity(folder) == manifest['identity'], 'MISMATCH: build or shared state changed')
    return manifest


def build_path(number):
    require(re.fullmatch('[1-9][0-9]*', number), 'bad build ID')
    return HOME/'builds'/('build-'+number)


def parents(value, number):
    if not value:
        return []
    ids = value.split(',')
    require(all(re.fullmatch('[1-9][0-9]*', x) for x in ids)
            and list(map(int, ids)) == sorted(set(map(int, ids))) and int(ids[-1]) < int(number),
            'invalid resume chain')
    return ids


def prepare(number):
    folder = build_path(number)
    go, tool = folder/'go', folder/'chaos'
    ids = parents(os.getenv('RESUME_FROM', '').strip(), number)
    pin = os.getenv('SOURCE_REVISION', '').strip()
    require(not pin or SHA.fullmatch(pin), 'SOURCE_REVISION must be a full SHA')
    if os.environ['ACTION'] != 'PLAN':
        for marker in (RUNTIME/PENDING, VAR/'locks'/PENDING):
            require(not os.path.lexists(marker), 'pending fault: use original recovery workspace, see '+str(marker))
    folder.mkdir(parents=True, mode=0o700, exist_ok=False)
    versions = dict(schema=1, build=number, action=os.environ['ACTION'], parents=ids,
                    pipeline=os.environ['ENV79_PIPELINE_VERSION'])
    if ids:
        require(not pin and versions['action'] in ('PLAN','RUN'), 'invalid resume parameters')
        prior = build_path(ids[-1])
        require((prior/'versions.json').is_file(), 'legacy build: use original protected recovery workspace')
        old = verify(prior)
        require(old['action']=='RUN' and old['parents']==ids[:-1], 'supply the complete RUN chain')
        expected = old['identity']
        checkout(prior/'go', go, expected['go'], expected['go'])
        checkout(prior/'chaos', tool, expected['chaos'], expected['chaos'])
        shutil.copytree(prior/'python', folder/'python')
        shutil.copy2(prior/'launcher.py', folder/'launcher.py')
        (go/'bin').mkdir()
        shutil.copy2(prior/'go/bin/runner', go/'bin/runner')
        versions.update(mode='RESUME', status='ORIGINAL', go_version=old['go_version'])
    else:
        cache = HOME/'cache'
        cache.mkdir(exist_ok=True)
        with exclusive(cache/'fetch.lock'):
            remote = fetch(cache/'go.git', GO, 'main')
            checkout(cache/'go.git', go, pin or remote, remote)
            required, packages = dependency(go/LOCK)
            latest = fetch(cache/'chaos.git', TOOL, 'v5.2')
            checkout(cache/'chaos.git', tool, required, latest)
        versions.update(mode='PINNED' if pin else 'LATEST', main=remote, v52=latest,
                        status='MATCH' if required == latest else 'UPDATE_PENDING',
                        go_version=command('go','version'))
        shutil.copy2(Path(__file__).resolve(), folder/'launcher.py')
        python_env(folder/'python', packages)
        command('go','build','-mod=readonly','-trimpath','-buildvcs=false','-o','bin/runner',
                './cmd/dingofs-test-runner', cwd=go, timeout=600)
    require((go/'tools/jenkins/env79_source.py').exists(), 'unsupported source version')
    (go/'.runtime').symlink_to(SITE/'.runtime', target_is_directory=True)
    (tool/'var').symlink_to(VAR, target_is_directory=True)
    cfg = (go/CFG).read_text()
    for port in (11079, 11098, 11036):
        require(cfg.count(f'client_port: {port}\n')==1, 'unexpected env79 client ports')
        cfg = cfg.replace(f'client_port: {port}\n', f'client_port: {port+100}\n')
    (go/CFG).write_text(cfg)
    evidence = go/'evidence'
    evidence.mkdir()
    actual = identity(folder)
    required, packages = dependency(go/LOCK)
    require(actual['go'] == (expected['go'] if ids else pin or remote), 'framework version mismatch')
    require(actual['chaos'] == required, 'tool version mismatch')
    if ids:
        require(actual == expected, 'original build cannot be reproduced')
    versions.update(identity=actual, required=required, python=packages)
    write(folder/'versions.json', versions)
    write(evidence/'source-versions.json', versions)
    (evidence/'revision.txt').write_text(actual['go']+'\n'+actual['runner_sha256']+'  bin/runner\n')
    print('========== SOURCE VERSION CHECK ==========', flush=True)
    print('Mode', versions['mode'], '| main', versions.get('main','offline'), '| actual', actual['go'])
    print('Chaos v5.2', versions.get('v52','offline'), '| required', required, '| actual', actual['chaos'])
    print(versions['status'], '| ISOLATED | SHARED |', versions['go_version'], '| Python', actual['python_version'])


def effective_plans(catalog, keys):
    # All serialized plan fields, including the rendered workflow and target.
    return {key: fingerprint(catalog[key]) for key in keys}


class Campaign:
    """Called by env79.py. Only write while holding the existing campaign flock."""
    def __init__(self, folder):
        self.folder = folder
        self.manifest = verify(folder)
        self.number = self.manifest['build']
        self.ids = self.manifest['parents']
        self.ledger = build_path((self.ids or [self.number])[0])/'campaign.json'
        self.record = None
        self.allowed = set()

    def select(self, catalog, keys, explicit):
        if not self.ids:
            return keys
        record = read(self.ledger)
        require(record['chain'] == self.ids, 'stale or incomplete resume chain')
        require(record['identity'] == self.manifest['identity'], 'resume version mismatch')
        require(record['remaining'] == [k for k in record['approved'] if k in record['remaining']],
                'invalid remaining scope')
        require(record['plans'] == effective_plans(catalog, record['approved']), 'resume plan changed')
        if explicit:
            require(set(keys) <= set(record['approved']), 'resume would expand original scope')
        # Preserve original order, including full-stop-last. Do not retry failures.
        selected = [k for k in record['remaining'] if k in keys]
        require(selected, 'nothing remaining in approved scope')
        self.record = record
        return selected

    def approve(self, catalog, todo):
        if self.ids:
            require(read(self.ledger) == self.record, 'resume chain advanced while waiting for lock')
            require(set(todo) <= set(self.record['remaining']), 'resume outside remaining scope')
            self.record['chain'].append(self.number)
        else:
            require(not self.ledger.exists(), 'campaign already exists')
            self.record = dict(identity=self.manifest['identity'], chain=[self.number], approved=todo,
                               plans=effective_plans(catalog, todo), remaining=list(todo))
        self.allowed = set(todo)
        write(self.ledger, self.record)

    def claim(self, key, plan):
        require(key in self.allowed and read(self.ledger) == self.record, 'dispatch scope changed')
        require(self.record['chain'][-1] == self.number and key in self.record['remaining']
                and self.record['plans'][key] == fingerprint(plan), 'unapproved dispatch')
        # At-most-once even if Jenkins is killed during a launch.
        self.record['remaining'].remove(key)
        write(self.ledger, self.record)


def environment(folder):
    env = {k:v for k,v in os.environ.items() if not k.startswith(('PYTHON','GIT_','DINGOFS_'))}
    env.update(SRC=str(SITE), ENV79_BUILD=str(folder), PYTHONDONTWRITEBYTECODE='1',
               PYTHONNOUSERSITE='1', PATH=str(folder/'python/bin')+':'+os.environ['PATH'],
               DINGOFS_CHAOS_TOOL_PATH=str(folder/'chaos'), DINGOFS_FAULT_RUNTIME_ROOT=str(RUNTIME),
               DINGOFS_SSH_KNOWN_HOSTS_FILE=str(Path.home()/'.ssh/known_hosts'),
               DINGOFS_SSH_IDENTITY_FILE=str(Path.home()/'.ssh/rocky_70'))
    return env


def control(folder, action):
    manifest = verify(folder)
    require(manifest['action'] == action or (action=='FINALIZE' and manifest['action']=='RUN'),
            'unexpected build action')
    env = environment(folder)
    os.chdir(folder/'go')
    python = folder/'python/bin/python3'
    os.execve(python, [str(python), '-B', '-u', 'tools/jenkins/env79.py', action], env)


def owner(folder, case, run):
    require(re.fullmatch('[A-Z2-7]{26}', run) and re.fullmatch('[A-Za-z0-9_-]+', case),
            'invalid recovery identity')
    directory = folder/'go/output/fault'/case/run
    marker = RUNTIME/PENDING
    require(directory.resolve() == directory and marker.read_text().strip() == str(directory), 'pending does not belong to this build')
    journal = read(directory/'fault.json')
    require(journal['OwnerRunID']==run and journal['Plan']['ID']==case
            and journal['Plan']['Revision']==read(folder/'versions.json')['identity']['chaos'],
            'recovery identity mismatch')


def recover(folder, args):
    with exclusive(CAMPAIGNS/'.env79-campaign.lock'):
        manifest = verify(folder)
        require(manifest['action']=='RUN', 'recovery requires the original RUN build')
        owner(folder, args.case, args.run_id)
        require(args.allow_external_fault, 'explicit recovery authorization required')
        cmd = ['bin/runner','fault','recover','--workflow-go','--environment',str(CFG),
               '--case',args.case,'--run-id',args.run_id,'--allow-external-fault']
        if args.allow_high_risk:
            cmd.append('--allow-high-risk')
        # The original runner still enforces site/owner, contract and pending checks.
        subprocess.run(cmd, cwd=folder/'go', env=environment(folder), check=True)


def main():
    os.umask(0o077)
    for key in list(os.environ):
        if key.startswith(('GIT_', 'PYTHON')):
            del os.environ[key]
    parser = argparse.ArgumentParser()
    parser.add_argument('operation', choices=('prepare','execute','finalize','verify','recover'))
    parser.add_argument('--build', default=os.getenv('BUILD_NUMBER'))
    parser.add_argument('--case', default='')
    parser.add_argument('--run-id', default='')
    parser.add_argument('--allow-external-fault', action='store_true')
    parser.add_argument('--allow-high-risk', action='store_true')
    args = parser.parse_args()
    folder = build_path(args.build)
    if args.operation == 'prepare':
        require(os.environ['ACTION'] in ('PLAN','PRECHECK','RUN'), 'bad action')
        os.environ.update(GIT_TERMINAL_PROMPT='0', GIT_SSH_COMMAND='ssh -oBatchMode=yes -oStrictHostKeyChecking=yes',
                          GOWORK='off', GOTOOLCHAIN='local', GOFLAGS='')
        prepare(args.build)
    elif args.operation == 'verify':
        print('verified', verify(folder)['identity']['go'])
    elif args.operation == 'recover':
        recover(folder, args)
    else:
        control(folder, 'FINALIZE' if args.operation=='finalize' else os.environ['ACTION'])


if __name__ == '__main__':
    main()
