#!/usr/bin/env python3
"""Explicit node probes and scoped restarts for a reviewed DingoFS inventory.

Run as root for /proc identity and unmount access. Container operations retain
runtime_user ownership. This helper never discovers upgrade targets implicitly.
"""
import argparse
import ctypes
import hashlib
import json
import os
import pathlib
import pwd
import re
import select
import signal
import socket
import subprocess
import sys
import time


def command(argv, cwd=None, timeout=30, user=None):
    if user:
        argv = ['sudo', '-n', '-H', '-u', user] + argv
    p = subprocess.run(argv, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                       universal_newlines=True, timeout=timeout)
    if p.returncode:
        raise RuntimeError('command {} exited {}: {}'.format(argv[0], p.returncode, (p.stdout + p.stderr)[-3000:]))
    return p.stdout


def commit_version(text):
    m = re.search(r'(?:build-[^\s:]+:|^main-)([a-f0-9]{7,40})\b', text)
    if not m:
        raise ValueError('binary did not report a commit version')
    return m.group(1)[:7]


def binary_version(binary):
    p = subprocess.run([binary, '--version'], stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                       universal_newlines=True, timeout=15)
    # Several supported clients exit 1 even when printing a valid version.
    return commit_version(p.stdout + p.stderr)


def matches_args(argv, config):
    found = []
    for i, a in enumerate(argv):
        a = a.lstrip('-') if a.startswith('-') else ''
        if a in ('conf', 'config', 'flagfile'):
            found.append(argv[i + 1] if i + 1 < len(argv) else '')
        for flag in ('conf', 'config', 'flagfile'):
            if a.startswith(flag + '='):
                found.append(a.split('=', 1)[1])
    return found == [config]


def check_cli_scope(argv):
    # Scope is derived from the one explicit config and client meta URL. Do not
    # guess precedence between config files and command-line overrides.
    forbidden = ('mds_addrs', 'mds.addr', 'remote_cache.mds_rpc_addrs',
                 'mdsv2_rpc_addr', 'group_name', 'cache_group', 'listen_ip', 'listen_port')
    for a in argv:
        if a.startswith('-') and a.lstrip('-').split('=', 1)[0] in forbidden:
            raise ValueError('command-line scope override requires explicit review')


def check_run_scope(resource, text):
    def value(name):
        matches = re.findall(r'(?m)^\s*' + name + r'=(.+)$', text)
        if len(matches) != 1:
            raise ValueError('missing or ambiguous run script ' + name)
        return matches[0].rstrip().rstrip('\\').strip().strip('"\'')
    conf = value('g_conf').replace('${CURRENT_DIR}', str(pathlib.Path(resource['run_script']).parent))
    if conf != resource['config']:
        raise ValueError('run script belongs to another config')
    if resource['spec']['kind'] == 'client':
        if value('g_mnt') != resource['spec']['mount'] or value('g_mdsaddr').rstrip('/') + '/' + value('g_fsname') != resource['meta_url']:
            raise ValueError('run script belongs to another mount or MDS')


def text_hash(text):
    return hashlib.sha256(text.strip().encode()).hexdigest()


def check_topology_scope(source, committed, allowed_hashes):
    if text_hash(source) not in allowed_hashes:
        raise ValueError('topology content differs from reviewed inventory')
    if replace_topology(source, '0000000').strip() != replace_topology(committed, '0000000').strip():
        raise ValueError('topology nodes/roles/paths differ from active managed cluster')


def check_cache_scope(resource, settings):
    if (set(settings.get('mds_addrs', '').split(',')) != set(resource['mds_addrs']) or
            settings.get('group_name') != resource['cache_group'] or
            settings.get('listen_ip', '') + ':' + settings.get('listen_port', '') != resource['endpoint']):
        raise ValueError('cache MDS/group/endpoint differs from inventory')


def settings_at(path):
    settings = {}
    for line in pathlib.Path(path).read_text().splitlines():
        line = line.strip()
        if line.startswith('--') and '=' in line:
            k, v = line[2:].split('=', 1)
            if k in settings:
                raise ValueError('duplicate configuration flag: ' + k)
            settings[k] = v
    return settings


def process_identity(pid):
    raw = pathlib.Path('/proc/{}/stat'.format(pid)).read_text()
    return raw[raw.rfind(')') + 2:].split()[19]


def process_for(resource):
    candidates = []
    for p in pathlib.Path('/proc').iterdir():
        if not p.name.isdigit():
            continue
        try:
            argv = (p / 'cmdline').read_bytes().decode().rstrip('\0').split('\0')
            if not matches_args(argv, resource['config']):
                continue
            exe = os.readlink(str(p / 'exe')).removesuffix(' (deleted)') if hasattr(str, 'removesuffix') else os.readlink(str(p / 'exe')).replace(' (deleted)', '')
            if exe not in resource['executables']:
                continue
            check_cli_scope(argv)
            if resource['spec']['kind'] == 'client':
                if argv[-1] != resource['spec']['mount'] or [a for a in argv if a.startswith('mds://')] != [resource['meta_url']]:
                    continue
            else:
                check_cache_scope(resource, settings_at(resource['config']))
            candidates.append({'pid': int(p.name), 'argv': argv, 'exe': exe,
                               'cwd': os.readlink(str(p / 'cwd')), 'token': process_identity(p.name),
                               'uid': p.stat().st_uid})
        except (FileNotFoundError, ProcessLookupError):
            continue
    if len(candidates) != 1:
        raise ValueError('expected exactly one inventory-matched process, found {}'.format(len(candidates)))
    return candidates[0]


def mount_id(mount):
    for line in pathlib.Path('/proc/self/mountinfo').read_text().splitlines():
        cols = line.split()
        if cols[4] == mount and ' - fuse.dingofs ' in line:
            return cols[0]
    raise ValueError('expected DingoFS mount missing: ' + mount)


def tcp_ready(endpoint):
    host, port = endpoint.rsplit(':', 1)
    with socket.create_connection((host, int(port)), timeout=3):
        return True


def inspect(resource):
    spec = resource['spec']
    out = {'id': spec['id'], 'version': '', 'healthy': False}
    for key in ('host', 'binary', 'mount'):
        if key in spec:
            out[key] = spec[key]
    if spec['kind'] == 'client':
        out['state'] = spec['client_state']
    try:
        if spec['kind'] == 'server':
            data = json.loads(command(['podman', 'inspect', resource['container']],
                                     cwd='/home/' + resource['runtime_user'], user=resource['runtime_user']))[0]
            image = data.get('ImageName') or data['Config']['Image']
            tag = image.rsplit(':', 1)[-1]
            if not re.fullmatch('[a-f0-9]{7,40}', tag):
                raise ValueError('container image is not an immutable main commit tag')
            out['version'] = tag[:7]
            out['runtime_id'] = data['Id']
            out['healthy'] = data['State']['Running'] and tcp_ready(resource['endpoint'])
        elif spec.get('client_state') == 'prepared':
            out['version'] = binary_version(spec['binary'])
            out['healthy'] = os.access(spec['binary'], os.X_OK)
        else:
            p = process_for(resource)
            out['version'] = binary_version('/proc/{}/exe'.format(p['pid']))
            boot = pathlib.Path('/proc/sys/kernel/random/boot_id').read_text().strip()
            out['runtime_id'] = '{}:{}:{}'.format(boot, p['pid'], p['token'])
            if spec['kind'] == 'client':
                out['runtime_id'] += ':' + mount_id(spec['mount'])
                out['healthy'] = tcp_ready(resource['endpoint'])
            else:
                out['healthy'] = tcp_ready(resource['endpoint'])
            if process_identity(p['pid']) != p['token']:
                raise ValueError('process identity changed during probe')
    except Exception as e:
        out['healthy'] = False
        print('{}: {}'.format(spec['id'], e), file=sys.stderr)
    return out


def replace_run_binary(text, allowed, target):
    pattern = r'(?m)^(\s*g_bin=)([^\n]+)$'
    matches = list(re.finditer(pattern, text))
    if len(matches) != 1 or matches[0].group(2).strip().strip('\"\'') not in allowed:
        raise ValueError('run script binary identity differs from inventory')
    if not re.fullmatch(r'/[A-Za-z0-9_./-]+', target):
        raise ValueError('invalid replacement path')
    return re.sub(pattern, lambda m: m.group(1) + '"' + target + '"', text)


def replace_topology(text, tag):
    if not re.fullmatch('[a-f0-9]{7,40}', tag):
        raise ValueError('explicit commit image tag required')
    pattern = r'(container_image:\s*[\"\']?harbor\.zetyun\.cn/dingofs/dingofs:)[A-Za-z0-9_.-]+'
    result, n = re.subn(pattern, lambda m: m.group(1) + tag, text)
    if not n:
        raise ValueError('no DingoFS image found in topology')
    return result


def pidfd_open(pid):
    if hasattr(os, 'pidfd_open'):
        return os.pidfd_open(pid)
    # Supported DingoFS test hosts are Linux x86_64/aarch64, with these syscall IDs.
    if os.uname().machine not in ('x86_64', 'aarch64'):
        raise RuntimeError('pidfd syscall mapping unsupported')
    libc = ctypes.CDLL(None, use_errno=True)
    fd = libc.syscall(434, pid, 0)
    if fd < 0:
        raise OSError(ctypes.get_errno(), 'pidfd_open')
    return fd


def send_term(fd):
    libc = ctypes.CDLL(None, use_errno=True)
    if libc.syscall(424, fd, signal.SIGTERM, 0, 0) != 0:
        raise OSError(ctypes.get_errno(), 'pidfd_send_signal')


def write_backup(path, text):
    p = pathlib.Path(path)
    stat = p.stat()
    backup = p.with_name(p.name + '.before-upgrade-' + str(time.time_ns()))
    backup.write_bytes(p.read_bytes())
    os.chmod(str(backup), stat.st_mode & 0o777)
    os.chown(str(backup), stat.st_uid, stat.st_gid)
    # Preserve owner/mode of the existing configuration file.
    p.write_text(text)
    return str(backup)


def restart(resource):
    spec = resource['spec']
    if spec['kind'] not in ('cache', 'client') or spec.get('client_state') == 'prepared':
        raise ValueError('restart requires a running cache or client')
    target = resource['replacement_binary']
    if binary_version(target) != spec['target_version']:
        raise ValueError('staged binary version does not match pinned target')
    p = process_for(resource)
    current = inspect(resource)
    if not current['healthy']:
        raise ValueError('refusing restart of an unhealthy/ambiguous resource')
    if current['version'] == spec['target_version']:
        return current
    script = pathlib.Path(resource['run_script'])
    script_text = script.read_text()
    check_run_scope(resource, script_text)
    rewritten = replace_run_binary(script_text, resource['executables'], target)
    old_env = pathlib.Path('/proc/{}/environ'.format(p['pid'])).read_bytes().split(b'\0')
    env = dict(x.decode().split('=', 1) for x in old_env if b'=' in x)
    fd = pidfd_open(p['pid'])
    poll = select.poll()
    poll.register(fd, select.POLLIN)
    try:
        if process_identity(p['pid']) != p['token'] or process_for(resource)['pid'] != p['pid']:
            raise ValueError('process changed before restart')
        if spec['kind'] == 'client':
            # Normal unmount only: busy or uncertain state aborts without SIGKILL.
            command(['umount', '--', spec['mount']], timeout=15)
        if not poll.poll(200):
            send_term(fd)
        if not poll.poll(20000):
            raise RuntimeError('owned process did not exit after SIGTERM; no forced kill')
    finally:
        os.close(fd)
    write_backup(str(script), rewritten)
    args = list(p['argv'])
    args[0] = target
    account = pwd.getpwuid(p['uid'])
    def drop_user():
        os.initgroups(account.pw_name, account.pw_gid)
        os.setgid(account.pw_gid)
        os.setuid(account.pw_uid)
    log = pathlib.Path(p['cwd']) / ('framework-upgrade-' + str(time.time_ns()) + '.log')
    with log.open('ab') as output:
        subprocess.Popen(args, cwd=p['cwd'], env=env, stdin=subprocess.DEVNULL,
                         stdout=output, stderr=output, start_new_session=True,
                         preexec_fn=drop_user)
    deadline = time.monotonic() + 60
    while time.monotonic() < deadline:
        result = inspect(resource)
        if result['healthy'] and result['version'] == spec['target_version']:
            if result.get('runtime_id') == current.get('runtime_id'):
                raise ValueError('runtime identity did not change')
            return result
        time.sleep(1)
    raise RuntimeError('replacement failed readiness; preserve logs at ' + str(log))


def server_upgrade(plan):
    user, dingo, cluster = plan['runtime_user'], plan['dingo'], plan['managed_cluster']
    cwd = '/home/' + user
    def active():
        listing = command([dingo, 'cluster', 'list'], cwd=cwd, user=user)
        if not re.search(r'(?m)^\s*\*\s+' + re.escape(cluster) + r'\s*$', listing):
            raise ValueError('selected managed cluster differs from inventory')
    active()
    topology = pathlib.Path(plan['topology'])
    source = topology.read_text()
    committed = command([dingo, 'config', 'show'], cwd=cwd, user=user)
    check_topology_scope(source, committed, plan['topology_hashes'])
    updated = replace_topology(source, plan['target_version'])
    write_backup(str(topology), updated)
    command([dingo, 'config', 'commit', str(topology), '-f'], cwd=cwd, user=user, timeout=60)
    active()
    command([dingo, 'cluster', 'upgrade', '--role', 'mds', '--local', '-f'], cwd=cwd, user=user, timeout=900)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('action', choices=['inspect', 'restart', 'server-upgrade'])
    parser.add_argument('resource', help='JSON object from the reviewed inventory')
    args = parser.parse_args()
    resource = json.loads(args.resource)
    if args.action == 'inspect':
        print(json.dumps(inspect(resource)))
    elif args.action == 'restart':
        print(json.dumps(restart(resource)))
    else:
        server_upgrade(resource)
        print('{}')

if __name__ == '__main__':
    try:
        main()
    except Exception as error:
        print(str(error), file=sys.stderr)
        sys.exit(2)
