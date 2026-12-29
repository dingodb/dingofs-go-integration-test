"""Best-effort Jenkins diagnostics. Never use these observations for fault decisions."""
import concurrent.futures
import datetime as dt
import ipaddress
import json
import os
from pathlib import Path
import re
import subprocess

import yaml

PROBE = Path(__file__).resolve().parents[2] / 'internal/fault/external/log_probe.py'
LIMIT = 20 << 20
ROLES = ('mds', 'coordinator', 'store')
CODES = set(('EIO ENOENT EEXIST ESTALE ENOSPC ETIMEDOUT ECONNRESET ECONNREFUSED IOERROR NETERROR '
             'CACHEFULL STAGEBACKLOG AWS_IO_SOCKET_TIMEOUT ERROR FATAL TIMEOUT FAILED UNAVAILABLE WARNING').split())
CODES.update(('TIMED OUT', 'CHECKSUM MISMATCH'))


def validate_sample(sample):
    """Only the bounded vocabulary below may cross the artifact boundary."""
    state = sample['state']
    if state not in ('OK', 'PARTIAL', 'EMPTY', 'UNAVAILABLE'):
        raise ValueError()
    files = []
    for item in sample.get('files', [])[:12]:
        source = item['source']
        if source not in ('access', 'sdk', 'console', 'negative', 'client', 'cache', 'error', 'warn'):
            raise ValueError()
        counts = {k: v for k, v in item['counts'].items() if k in CODES and type(v) is int and 0 < v <= 2**21}
        files.append(dict(source=source, counts=counts, truncated=bool(item['truncated']),
                          unparsed=int(item['unparsed'])))
    window = sample.get('window')
    if window is not None and (len(window) != 2 or not all(type(v) is int for v in window)):
        raise ValueError()
    return dict(state=state, files=files, window=window)


def services(text, cluster, hosts):
    if not re.search(r'^cluster\s+name\s*:\s*' + re.escape(cluster) + r'\s*$', text, re.M):
        raise ValueError('cluster mismatch')
    entries = []
    for line in text.splitlines():
        fields = line.split()
        if len(fields) < 8 or fields[1] not in ROLES or fields[2] not in hosts:
            continue
        # Status can contain spaces. Find the first absolute path after Ports.
        directory = next((x for x in fields[5:] if x.startswith('/')), '')
        if (not re.fullmatch(r'/[a-zA-Z0-9_./-]+', directory) or '..' in Path(directory).parts
                or Path(directory).name != fields[1] or not re.fullmatch('[a-f0-9]{6,64}', fields[0])):
            continue
        entries.append(dict(host=hosts[fields[2]], service=fields[1], instance=fields[0], directory=directory))
    return entries


def ssh(host, user, command, script=None):
    args = ['ssh', '-T', '-oBatchMode=yes', '-oIdentitiesOnly=yes', '-oStrictHostKeyChecking=yes',
            '-oConnectTimeout=3', '-oUserKnownHostsFile=' + os.environ['DINGOFS_SSH_KNOWN_HOSTS_FILE'],
            '-i', os.environ['DINGOFS_SSH_IDENTITY_FILE'], user+'@'+host, command]
    return subprocess.run(args, input=script or '', text=True, timeout=8, check=True,
                          stderr=subprocess.DEVNULL, stdout=subprocess.PIPE).stdout


class Diagnostics:
    def __init__(self, config, targets):
        self.config = config
        self.user = config['ssh_user']
        self.nodes = {str(ipaddress.ip_address(n['host'])): n for n in config['nodes']}
        self.hosts = {t['target_host']: t['ssh_host'] for t in targets.values()
                      if isinstance(t, dict) and t.get('ssh_host') in self.nodes and t.get('target_host')}
        self.alias = targets.get('mds_alias_249', {})
        self.services = []

    @classmethod
    def load(cls, path):
        cfg = yaml.safe_load(path.read_text())
        try:
            inventory = Path(os.environ['DINGOFS_CHAOS_TOOL_PATH']) / cfg['chaos']['environment']
            targets = yaml.safe_load(inventory.read_text())['targets']
        except (KeyError, OSError, yaml.YAMLError):
            targets = {}
        return cls(cfg, targets)

    @classmethod
    def discover(cls, path):
        obj = cls.load(path)
        cfg = obj.config
        if not re.fullmatch('[a-z_][a-z0-9_-]*', obj.user) or cfg['dingo'] != '/usr/bin/dingo':
            raise ValueError('unsupported site')
        print(f'========== TEST ENVIRONMENT | {cfg["id"]} | {cfg["cluster"]} ==========', flush=True)
        try:
            text = ssh(next(iter(obj.nodes)), obj.user, '/usr/bin/dingo cluster status -sv')
            obj.services = services(text, cfg['cluster'], obj.hosts)
            for info in obj.services:
                print('[SERVICE] {service} {host} | 实例 {instance} | {directory}'.format(**info), flush=True)
        except Exception:
            pass
        if not obj.services or len(obj.services) < len(obj.nodes)*len(ROLES):
            print('[日志定位] 部分服务端目录未确认，保留客户端采集', flush=True)
        return obj

    def server_samples(self, start):
        since = int(dt.datetime.fromisoformat(start).timestamp()) - 60
        def collect(group):
            try:
                requests = [dict(directory=x['directory'], service=x['service'], since=since) for x in group]
                script = PROBE.read_text() + '\nmain(' + repr(requests) + ')\n'
                raw = ssh(group[0]['host'], self.user, '/usr/bin/python3 -', script)
                samples = json.loads(raw)
                if len(samples) == len(group):
                    return [dict(meta, **validate_sample(sample)) for meta, sample in zip(group, samples)]
            except Exception:
                pass
            return [dict(meta, state='UNAVAILABLE') for meta in group]
        groups = [[v for v in self.services if v['host'] == h] for h in self.nodes]
        with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
            return [v for batch in pool.map(collect, filter(bool, groups)) for v in batch]

    def location(self, loc, run):
        role, host, kind = loc['Role'], loc['Host'], loc['Kind']
        port, path = loc['Port'], loc['Directory']
        if host not in self.nodes or loc['Run'] != run or type(port) is not int:
            raise ValueError()
        if kind == 'managed':
            base = Path(self.config['work_root'])
            parent = Path(path).parent
            if (role not in ('client1', 'client2') or parent.parent != base or Path(path).name != 'log'
                    or not re.fullmatch(re.escape(run) + r'(?:-r\d+)?-' + role, parent.name)):
                raise ValueError()
        else:
            if kind not in ('client', 'negative', 'cache') or role not in ('fs1','fs2','fs3'):
                raise ValueError()
            if path != '/tmp/dingofs-'+run+'/logs' or self.config['nodes'][int(role[-1])-1]['host'] != host:
                raise ValueError()
        if kind == 'cache':
            if not 1 <= port <= 65535:
                raise ValueError()
        elif port != self.nodes[host]['client_port']:
            raise ValueError()
        return dict(role=role, host=host, port=port, directory=path, kind=kind)


class CaseLogs:
    def __init__(self, site, progress):
        self.site = site
        self.progress = progress
        self.directory = None
        self.locations = {}
        self.actions = []

    def observe(self, directory, journal):
        # Called only after FaultProgress validated owner, case, site and plan.
        run = directory.name
        if not re.fullmatch('[A-Z2-7]{26}', run):
            return
        if self.directory is None:
            self.directory = directory
            base = f'output/fault/{self.progress.key}'
            self.progress.emit(f'[日志定位] Run ID {run} | 私有记录 {base}/runner.log')
            self.progress.emit(f'[日志定位] {base}/{run}/fault.json | 步骤 evidence/steps/{self.progress.key}.log')
        if self.directory != directory:
            return
        for file in sorted(directory.glob('location-*.json')):
            if file.is_symlink() or file.stat().st_size > 4096:
                continue
            try:
                item = self.site.location(json.loads(file.read_bytes()), run)
            except (OSError, ValueError, IndexError, TypeError, KeyError):
                self.progress.emit('[COLLECT] 忽略不匹配的日志路径')
                continue
            if self.locations.get(file.name) == item:
                continue
            self.locations[file.name] = item
            kind = item['kind']
            logs = Path(item['directory'])
            output = logs/'console.log' if kind == 'managed' else logs.parent/(kind+'.out')
            self.progress.emit('[{kind}] {role} {host}:{port} | {directory} | 临时目录'.format(**item))
            self.progress.emit(f'[启动输出] {item["role"]} {output}')
        for action in journal.get('Actions') or []:
            execution = action.get('ExecutionID') or ''
            if not re.fullmatch('[a-zA-Z0-9_-]{1,80}', execution) or execution in self.actions:
                continue
            self.actions.append(execution)
            self.progress.emit('[CHAOS ID] ' + execution)
            alias = self.site.alias
            if action.get('Scene') == 'mds_alias_249_loss' and alias.get('host') in self.site.nodes:
                host = alias['host']
                for info in self.site.services:
                    if info['host'] == host and info['service'] == 'mds':
                        self.progress.emit(f'[故障目标] MDS {host} | 辅助地址 {ipaddress.ip_address(alias["address"])}'
                                           f' | {info["directory"]}')

    def finish(self, row, interrupted=False):
        if not self.directory:
            self.progress.emit('[日志定位] 未获得可核实的执行目录，仅保留步骤记录')
            return
        run = self.directory.name
        if row.get('run_id') and row['run_id'] != run:
            raise ValueError('owner mismatch')
        temporary = '已完成回收' if row.get('released') else '回收未确认'
        self.progress.emit('[日志保留] 客户端临时目录 ' + temporary)
        samples = list(self.directory.glob('sample-*.json'))
        clients = {}
        for file in samples:
            role = file.stem[7:]
            if role not in ('client1','client2','fs1','fs2','fs3') or file.is_symlink() or file.stat().st_size > 65536:
                continue
            try:
                sample = validate_sample(json.loads(file.read_bytes()))
            except (OSError, ValueError, TypeError, KeyError, AttributeError):
                sample = dict(state='UNAVAILABLE')
            if role in ('fs1','fs2','fs3') and not any(v['role'] == role for v in self.locations.values()):
                # A failed startup may leave output without a successful RPC.
                for category in {v['source'] for v in sample.get('files', [])} & {'client', 'negative'}:
                    node = self.site.config['nodes'][int(role[-1])-1]
                    path = '/tmp/dingofs-' + run + '/logs'
                    self.locations[role+category] = dict(role=role, host=node['host'], port=node['client_port'],
                                                         directory=path, kind=category)
                    self.progress.emit(f'[启动输出] {role} {node["host"]} | {path}/../{category}.out')
            if sample['state'] != 'UNAVAILABLE' or any(v['role'] == role for v in self.locations.values()):
                clients[role] = sample
        for loc in self.locations.values():
            clients.setdefault(loc['role'], dict(state='UNAVAILABLE'))
        if row['result'] == 'PASS' and not interrupted:
            for file in samples:
                file.unlink()
            for role, sample in clients.items():
                self.progress.emit(f'[COLLECT] {role} {sample["state"]} | PASS 不归档诊断摘要')
            return
        servers = []
        if not interrupted and row.get('released') and row.get('health') == 'HEALTHY':
            try:
                servers = self.site.server_samples(row['start'])
            except Exception:
                self.progress.emit('[COLLECT] 服务端采集失败，仍保留客户端摘要')
        key = self.progress.key
        if not re.fullmatch('[A-Za-z0-9_-]+', key):
            raise ValueError('unsafe id')
        target = self.progress.path.parent.parent/'diagnostics'/key/run
        target.mkdir(parents=True, exist_ok=True)
        result = row.get('result')
        if result not in ('FAIL', 'KNOWN_BUG', 'BLOCKED'):
            result = 'FAIL'
        record = dict(case=key, run=run, start=row.get('start'), end=row.get('end'), result=result,
                      recovery=row.get('recovery'), health=row.get('health'), interrupted=interrupted,
                      locations=list(self.locations.values()), clients=clients, chaos=self.actions,
                      servers=servers, scope='Shared server events are time-correlated only')
        data = json.dumps(record, ensure_ascii=False, indent=2).encode()
        if len(data) > LIMIT:
            raise ValueError('artifact limit')
        temp = target/'summary.tmp'
        temp.write_bytes(data)
        temp.replace(target/'summary.json')
        for role, sample in clients.items():
            self.progress.emit(f'[COLLECT] {role} {sample["state"]}')
        for service in servers:
            self.progress.emit('[COLLECT] {service} {host} {state}'.format(**service))
        if not servers:
            self.progress.emit('[COLLECT] 服务端未采集，环境尚未确认或目录不可用')
        self.progress.emit(f'[ARCHIVE] {target}/summary.json')
        if not clients:
            self.progress.emit('[COLLECT] 未获得可核实的客户端日志')
