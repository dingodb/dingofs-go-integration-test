"""Compare quiet and active readers at the 10-second rewrite boundary.

Uses existing cluster16 mounts, fixed seed=1 and the same payload generations
as data.truncate_append_visibility. Does not change the registered case oracle.
"""
import argparse
import fcntl
import hashlib
import json
import shlex
import struct
import subprocess
import time
import uuid
from pathlib import Path

LOCK_DIR = Path('/mnt/disk3/sun-ai/go-auto/output/environment-locks')
KEY = hashlib.sha256(b'cluster16').hexdigest()
RUN = 'final10s-' + uuid.uuid4().hex
ROOT = '/home/sunjj/dingofs-tikv/dingofs-test-qa/' + RUN


def remote(node, source):
    result = subprocess.run(
        ['ssh', '-F', '/dev/null', '-o', 'BatchMode=yes', '-o',
         'ConnectTimeout=8', 'sunjj@10.220.32.' + node,
         'python3 -c ' + shlex.quote(source)],
        capture_output=True, text=True, timeout=45)
    if result.returncode:
        raise RuntimeError(result.stderr.strip())
    return json.loads(result.stdout)


def payload(generation, size):
    prefix = struct.pack('>QQ', 1, 7) + b'payload' + struct.pack('>Q', generation)
    return b''.join(hashlib.sha256(prefix + struct.pack('>Q', i)).digest()
                    for i in range((size + 31) // 32))[:size]


COMMON = '''import os,json,hashlib,struct
def payload(generation,size):
 p=struct.pack(">QQ",1,7)+b"payload"+struct.pack(">Q",generation)
 return b"".join(hashlib.sha256(p+struct.pack(">Q",i)).digest() for i in range((size+31)//32))[:size]
'''
READ = COMMON + f'''
p={ROOT + '/payload'!r}
try:
 with open(p,"rb") as f: data=f.read()
 s=os.stat(p)
 print(json.dumps(dict(exists=True,size=s.st_size,length=len(data),sha256=hashlib.sha256(data).hexdigest(),uid=os.getuid())))
except FileNotFoundError:
 print(json.dumps(dict(exists=False,uid=os.getuid())))
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rewrite-reader", choices=("quiet", "active"), default="quiet")
    args = parser.parse_args()
    with open(LOCK_DIR / (KEY + '.lock'), 'a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        state = json.loads((LOCK_DIR / (KEY + '.json')).read_text())
        if state['status'] != 'ready':
            raise RuntimeError('environment not ready: ' + state['status'])
        remote('16', COMMON + f'os.mkdir({ROOT!r},0o755); print(json.dumps(dict(root={ROOT!r})))')
        rows = []
        try:
            operations = [
                ('baseline', 'with open(p,"wb") as f: f.write(payload(1,65536))', payload(1,65536)),
                ('truncate', 'os.truncate(p,0)', b''),
                ('rewrite', 'with open(p,"wb") as f: f.write(payload(2,32768))', payload(2,32768)),
                ('append', 'with open(p,"ab") as f: f.write(payload(3,16384))', payload(2,32768)+payload(3,16384)),
                ('delete', 'os.unlink(p)', None),
            ]
            for phase, operation, expected in operations:
                remote('16', COMMON + f'p={ROOT + "/payload"!r}\n' + operation + '\nprint(json.dumps(dict(completed=True)))')
                started = time.monotonic()
                samples = []
                if phase == 'rewrite' and args.rewrite_reader == 'active':
                    while time.monotonic() - started < 10:
                        sample_started = time.monotonic() - started
                        sample = remote('17', READ)
                        samples.append(dict(started_after_s=sample_started,
                                            completed_after_s=time.monotonic()-started,
                                            observed=sample))
                        time.sleep(max(0, min(0.1, 10 - (time.monotonic() - started))))
                time.sleep(max(0, 10 - (time.monotonic() - started)))
                read_started = time.monotonic() - started
                observed = remote('17', READ)
                passed = not observed['exists'] if expected is None else (
                    observed['exists'] and observed['size'] == len(expected)
                    and observed['length'] == len(expected)
                    and observed['sha256'] == hashlib.sha256(expected).hexdigest())
                row = dict(run=RUN,phase=phase,rewrite_reader=args.rewrite_reader,
                           active_samples=samples,
                           final_read_started_after_s=read_started,
                           final_read_completed_after_s=time.monotonic()-started,
                           observed=observed,passed=passed)
                rows.append(row)
                print(json.dumps(row),flush=True)
                if not passed:
                    raise RuntimeError('final consistency failed: ' + phase)
            remote('16', COMMON + f'os.rmdir({ROOT!r}); print(json.dumps(dict(cleaned=True)))')
            print(json.dumps(dict(run=RUN,status='PASS',phases=len(rows),cleanup='complete')),flush=True)
        except Exception as e:
            print(json.dumps(dict(run=RUN,status='ERROR',error=str(e),retained_path=ROOT)),flush=True)
            raise


if __name__ == '__main__':
    main()
