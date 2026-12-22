#!/usr/bin/env python3
"""Inventory-bound protocol-v1 adapter; all deployment commands are site supplied.

Usage: /usr/bin/python3 tools/dingofs_environment_adapter.py --inventory FILE
Each inspect command emits one ComponentState JSON. The journal is fsynced JSONL.
The timeout covers lock acquisition and all commands in this invocation. Commands
must stay in their process group; detached/remote jobs require site-side cleanup.
"""
import argparse
import fcntl
import hashlib
import json
import math
import os
import selectors
import signal
import subprocess
import sys
import time

LIMIT = 1 << 20
SPEC_FIELDS = {'id', 'kind', 'target_version', 'client_state', 'host', 'binary', 'mount'}
STATE_FIELDS = {'id', 'version', 'healthy', 'state', 'runtime_id', 'host', 'binary', 'mount'}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, 'duplicate JSON key: '+key)
        result[key] = value
    return result


def decode(data):
    return json.loads(data, object_pairs_hook=unique_object)


def argv_valid(argv):
    require(isinstance(argv, list) and argv and all(isinstance(x, str) and '\0' not in x for x in argv) and os.path.isabs(argv[0]), 'command requires absolute executable argv')


def inventory_valid(inv):
    require(type(inv.get('version')) is int and inv['version'] == 1, 'unsupported inventory version')
    require(isinstance(inv.get('cluster_id'), str) and inv['cluster_id'].strip(), 'missing cluster_id')
    for field in ('lock_file', 'journal_file'):
        require(isinstance(inv.get(field), str) and os.path.isabs(inv[field]), field+' must be absolute')
    require(inv['lock_file'] != inv['journal_file'], 'lock and journal must differ')
    timeout = inv.get('timeout_seconds')
    require(type(timeout) in (int, float) and math.isfinite(timeout) and timeout > 0, 'timeout_seconds must be positive')
    require(isinstance(inv.get('components'), list) and inv['components'], 'empty inventory')
    specs = {}
    for item in inv['components']:
        spec = item['spec']
        require(isinstance(spec, dict) and set(spec) <= SPEC_FIELDS and all(isinstance(v, str) for v in spec.values()), 'invalid component spec')
        require(spec.get('id', '').strip() and spec['id'] not in specs and spec.get('target_version', '').strip(), 'duplicate id or missing target')
        require(spec.get('kind') in ('server', 'cache', 'client'), 'invalid kind')
        if spec['kind'] == 'client':
            require(spec.get('client_state') in ('running', 'prepared'), 'invalid client state')
            path = spec.get('mount' if spec['client_state'] == 'running' else 'binary', '')
            require(os.path.isabs(path) and os.path.normpath(path) == path, 'invalid client location')
        else:
            require(not spec.get('client_state'), 'non-client client_state')
        specs[spec['id']] = spec
        argv_valid(item['inspect_argv'])
    require(isinstance(inv.get('upgrade_steps'), list), 'upgrade_steps must be a list')
    names = set()
    for step in inv['upgrade_steps']:
        require(isinstance(step.get('name'), str) and step['name'].strip() and step['name'] not in names, 'invalid or duplicate step name')
        names.add(step['name'])
        argv_valid(step['argv'])
    return specs


def request_valid(req, inv, specs):
    require(set(req) == {'version', 'action', 'cluster_id', 'components'}, 'invalid request fields')
    require(type(req['version']) is int and req['version'] == 1 and req['cluster_id'] == inv['cluster_id'], 'protocol or cluster mismatch')
    require(req['action'] in ('inspect', 'upgrade'), 'invalid action')
    require(isinstance(req['components'], list), 'invalid components')
    seen = {}
    for spec in req['components']:
        require(isinstance(spec, dict) and isinstance(spec.get('id'), str) and spec['id'] not in seen, 'invalid or duplicate requested component')
        seen[spec['id']] = spec
    require(seen == specs, 'request inventory differs from authorized inventory')


class Adapter:
    def __init__(self, inv):
        self.inv = inv
        self.deadline = time.monotonic() + inv['timeout_seconds']
        self.log = None

    def remaining(self):
        remaining = self.deadline - time.monotonic()
        require(remaining > 0, 'adapter timeout')
        return remaining

    def journal(self, event, **values):
        if self.log is not None:
            self.log.write(json.dumps(dict(time=time.time(), event=event, **values))+'\n')
            self.log.flush()
            os.fsync(self.log.fileno())

    def command(self, argv, name):
        self.remaining()
        self.journal('command_intent', name=name, argv=argv)
        proc = None
        output = [bytearray(), bytearray()]
        try:
            proc = subprocess.Popen(argv, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
            with selectors.DefaultSelector() as selector:
                for i, pipe in enumerate((proc.stdout, proc.stderr)):
                    os.set_blocking(pipe.fileno(), False)
                    selector.register(pipe, selectors.EVENT_READ, i)
                while selector.get_map():
                    if proc.poll() is not None:
                        self.kill_group(proc)
                    for key, _ in selector.select(min(0.03, self.remaining())):
                        data = os.read(key.fileobj.fileno(), 65536)
                        if not data:
                            selector.unregister(key.fileobj)
                        else:
                            output[key.data].extend(data)
                            require(len(output[key.data]) <= LIMIT, 'command output exceeds 1 MiB')
                proc.wait(timeout=self.remaining())
            require(proc.returncode == 0, 'command '+name+' exited '+str(proc.returncode))
            self.journal('command_success', name=name)
            return bytes(output[0])
        except BaseException as exc:
            self.journal('command_failure', name=name, error=str(exc))
            raise
        finally:
            if proc is not None:
                self.kill_group(proc)
                proc.wait()
                proc.stdout.close()
                proc.stderr.close()
            if output[1]:
                # Bound aggregate protocol stderr, independent of command count.
                self.journal('command_stderr', name=name, stderr=bytes(output[1][:LIMIT]).decode('utf-8', 'replace'))

    @staticmethod
    def kill_group(proc):
        try:
            os.killpg(proc.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass

    def inspect(self):
        states = []
        for item in self.inv['components']:
            spec = item['spec']
            state = decode(self.command(item['inspect_argv'], 'inspect:'+spec['id']))
            require(isinstance(state, dict) and set(state) <= STATE_FIELDS, 'invalid ComponentState')
            require(state.get('id') == spec['id'] and isinstance(state.get('version'), str) and state['version'].strip() and type(state.get('healthy')) is bool, 'invalid observed identity/version/health')
            require(all(isinstance(value, str) for key, value in state.items() if key != 'healthy'), 'invalid observed field types')
            for field in ('host', 'binary', 'mount'):
                require(state.get(field, '') == spec.get(field, ''), 'observed location mismatch: '+field)
            require(state.get('state', '') == spec.get('client_state', ''), 'observed state mismatch')
            if spec.get('client_state') == 'running':
                require(state.get('runtime_id', '').strip(), 'missing runtime identity')
            states.append(state)
        return dict(version=1, cluster_id=self.inv['cluster_id'], components=states)

    def execute(self, req):
        with open(self.inv['lock_file'], 'a') as lock:
            while True:
                self.remaining()
                try:
                    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    break
                except BlockingIOError:
                    time.sleep(min(0.03, self.remaining()))
            with open(self.inv['journal_file'], 'a', encoding='utf-8') as log:
                self.log = log
                try:
                    self.journal('intent', request=req)
                    before = self.inspect()
                    result = before
                    if req['action'] == 'upgrade':
                        require(all(s['healthy'] for s in before['components']), 'unhealthy component before upgrade')
                        require(self.inv['upgrade_steps'], 'no upgrade steps configured')
                        for step in self.inv['upgrade_steps']:
                            self.command(step['argv'], step['name'])
                        result = self.inspect()
                        for item, old, new in zip(self.inv['components'], before['components'], result['components']):
                            require(new['healthy'] and new['version'] == item['spec']['target_version'], 'upgrade target or health mismatch: '+new['id'])
                            if new.get('state') == 'running' and old['version'] != new['version']:
                                require(new['runtime_id'] != old['runtime_id'], 'running client identity did not change')
                    payload = json.dumps(result)
                    require(len(payload.encode()) <= LIMIT, 'observation exceeds 1 MiB')
                    self.journal('success', observation=result)
                    return payload
                except BaseException as exc:
                    self.journal('failure', error=str(exc))
                    raise
                finally:
                    self.log = None


def cancelled(signum, frame):
    raise RuntimeError('cancelled by signal '+str(signum))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--inventory', required=True)
    parser.add_argument('--sha256', help='inventory digest pinned by the runner')
    args = parser.parse_args()
    signal.signal(signal.SIGTERM, cancelled)
    signal.signal(signal.SIGINT, cancelled)
    try:
        with open(args.inventory, 'rb') as source:
            raw = source.read(LIMIT+1)
        require(len(raw) <= LIMIT, 'inventory exceeds 1 MiB')
        if args.sha256 is not None:
            require(hashlib.sha256(raw).hexdigest() == args.sha256, 'inventory changed since planning')
        inv = decode(raw)
        specs = inventory_valid(inv)
        raw = sys.stdin.buffer.read(LIMIT+1)
        require(len(raw) <= LIMIT, 'request exceeds 1 MiB')
        req = decode(raw)
        request_valid(req, inv, specs)
        print(Adapter(inv).execute(req))
        return 0
    except (Exception, KeyboardInterrupt) as exc:
        print('adapter: '+str(exc), file=sys.stderr)
        return 1


if __name__ == '__main__':
    sys.exit(main())
