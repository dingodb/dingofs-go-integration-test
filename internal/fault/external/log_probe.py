"""Read-only, bounded probe sent over SSH. Never return log lines or filenames."""
import collections
import datetime
import json
import os
from pathlib import Path
import re
import signal
import stat
import time

MAX_BYTES = 2 << 20
MAX_FILES = 12
ERROR = re.compile(r'\b(EIO|ENOENT|EEXIST|ESTALE|ENOSPC|ETIMEDOUT|ECONNRESET|ECONNREFUSED|'
                   r'IoError|NetError|CacheFull|StageBacklog|AWS_IO_SOCKET_TIMEOUT|'
                   r'ERROR|FATAL|timeout|timed out|failed|unavailable|checksum mismatch)\b', re.I)
# DingoFS glog and Dingo-store brpc use the local wall clock.
STAMP = re.compile(rb'^(?:([IWEF])|\[([IWEF])\d+\]\[)(\d{8} \d\d:\d\d:\d\d)')
CLIENT_FILES = (
    ('access', r'access_[\w.-]+\.log'),
    ('sdk', r'aws_sdk_[\w.-]+\.log'),
    ('error', r'(?:dingo-client|dingo-cache)\.error\.log\.[\d.-]+'),
    ('console', r'console\.log'),
)


def read_tail(path):
    flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
    fd = os.open(str(path), flags)
    try:
        st = os.fstat(fd)
        if not stat.S_ISREG(st.st_mode) or st.st_nlink != 1:
            raise ValueError('not a standalone file')
        start = max(0, st.st_size - MAX_BYTES)
        data = os.pread(fd, MAX_BYTES, start)
    finally:
        os.close(fd)
    return data.partition(b'\n')[2] if start else data, bool(start)


def scan(data, truncated, window):
    counts = collections.Counter()
    skipped = 0
    last = None
    for line in data.splitlines():
        stamp = STAMP.match(line)
        if window:
            if not stamp:
                skipped += 1
                continue
            try:
                wall = stamp[3].decode('ascii')
                if wall != last:
                    sec = datetime.datetime.strptime(wall, '%Y%m%d %H:%M:%S').timestamp()
                    last = wall
                if not window[0] <= sec <= window[1]:
                    continue
            except ValueError:
                skipped += 1
                continue
        match = ERROR.search(line[:8192].decode('utf-8', 'replace'))
        if match:
            counts[match[1].upper()] += 1
        elif stamp and (stamp[1] or stamp[2]) in (b'W', b'E', b'F'):
            counts['WARNING' if (stamp[1] or stamp[2]) == b'W' else 'ERROR'] += 1
    return dict(counts=counts, truncated=truncated, unparsed=skipped)


def stopped_writeslice(run, logs):
    """Join the writer's access and error logs locally. Export no raw identifiers."""
    creates, writes, flushes, failures = {}, {}, [], []
    for category, name, data in logs:
        if category == 'access':
            match = re.fullmatch(r'access_(\d+)_\d{4}-\d\d-\d\d\.log', name)
        else:
            match = re.fullmatch(r'dingo-client\.error\.log\.\d{8}-\d{6}\.(\d+)', name)
        if not match:
            continue
        pid = match[1]
        for raw in data.splitlines():
            if len(raw) > 8192:
                continue
            if category == 'error':
                if b'[WriteSlice]' not in raw or b'errcode: ESERVICE_STOPPED' not in raw:
                    continue
                m = re.match(r'E(\d{8} [\d:]{8}\.\d{6}) .*?\[meta\.rpc\.mds\]\[[^]]+\]'
                             r'\[WriteSlice\].*?fail, retry\(0\) request\(.*?retry_times: 1\b'
                             r'.*? ino: (\d+) delta_slices \{ slices \{ id: \d+ size: 4096 len: 4096 \} \}'
                             r'\) response\(.*?error \{ errcode: ESERVICE_STOPPED\b', raw.decode(errors='replace'))
                if m:
                    stamp = datetime.datetime.strptime(m[1], '%Y%m%d %H:%M:%S.%f')
                    failures.append((pid, m[2], int(stamp.timestamp() * 1000)))
                continue
            m = re.match(r'\[([\d-]{10} [\d:]{8}\.\d{3})\] \[fuse_access\] \[info\] \[[\d:]+\] '
                         r'(create|write|flush) (.+?)\s+\[fh:(\d+)\]', raw.decode(errors='replace'))
            if not m:
                continue
            detail, fh = m[3], m[4]
            if m[2] == 'create':
                item = re.match(r'\(\d+,([xyt])\): OK\s+\((\d+),', detail)
                if item:
                    creates[pid, item[2], fh] = 'xyt'.index(item[1])
            elif m[2] == 'write':
                item = re.fullmatch(r'\((\d+),4096,0\): OK \(4096\)', detail)
                if item:
                    writes[pid, item[1], fh] = m[1]
            else:
                item = re.fullmatch(r'\((\d+)\): Internal \(errno:10029\)', detail)
                if item:
                    flushes.append(((pid, item[1], fh), m[1]))
    if len(failures) != 1 or len(flushes) != 1:
        return None
    key, end = flushes[0]
    pid, ino, rpc_ms = failures[0]
    if key[:2] != (pid, ino) or key not in creates or key not in writes:
        return None
    start_ms, end_ms = (int(datetime.datetime.strptime(s, '%Y-%m-%d %H:%M:%S.%f').timestamp() * 1000)
                        for s in (writes[key], end))
    if start_ms <= rpc_ms <= end_ms:
        return dict(run=run, slot=creates[key], write_ms=start_ms, rpc_ms=rpc_ms, flush_ms=end_ms)


def probe(req):
    directory = Path(req['directory'])
    if not directory.is_absolute() or directory.resolve() != directory or not directory.is_dir():
        return dict(state='UNAVAILABLE')
    service = req.get('service')
    window = None
    candidates = []
    if service:
        if service not in ('mds', 'store', 'coordinator'):
            raise ValueError('unknown service')
        window = (int(req['since']), int(time.time()))
        patterns = [('error', service + r'\.error\.log\.[\d.-]+'),
                    ('warn', service + r'\.warn\.log\.[\d.-]+')]
    else:
        patterns = CLIENT_FILES
        if req.get('owner'):
            owner = directory.parent / 'owner'
            if owner.is_symlink() or not owner.is_file() or owner.stat().st_size > 100 or owner.read_text() != req['owner']:
                raise ValueError('wrong owner')
            for name in ('client', 'negative', 'cache'):
                file = directory.parent / (name + '.out')
                if file.is_file() and not file.is_symlink():
                    candidates.append((name, file))
    incomplete = False
    groups = collections.defaultdict(list)
    with os.scandir(str(directory)) as entries:
        for i, entry in enumerate(entries):
            if i >= 65536:
                incomplete = True
                break
            if service and not entry.name.startswith((service + ".error.", service + ".warn.")):
                continue
            for category, pattern in patterns:
                if re.fullmatch(pattern, entry.name) and entry.is_file(follow_symlinks=False):
                    modified = entry.stat(follow_symlinks=False).st_mtime
                    if not window or modified >= window[0]:
                        groups[category].append((modified, Path(entry.path)))
                    break
    for category, paths in groups.items():
        candidates.extend((category, path) for _, path in sorted(paths, reverse=True)[:3])
        incomplete |= len(paths) > 3
    summary, logs = [], []
    for category, path in candidates[:MAX_FILES]:
        try:
            data, truncated = read_tail(path)
            summary.append(dict(source=category, **scan(data, truncated, window)))
            if req.get('writeslice_run') and category in ('access', 'error'):
                logs.append((category, path.name, data))
        except (OSError, ValueError):
            incomplete = True
    incomplete |= len(candidates) > MAX_FILES
    result = dict(state='PARTIAL' if incomplete else ('OK' if summary else 'EMPTY'),
                  files=summary, window=window)
    run = req.get('writeslice_run')
    if logs and not incomplete and re.fullmatch('[A-Z2-7]{26}', run):
        evidence = stopped_writeslice(run, logs)
        if evidence:
            result['stopped_writeslice'] = evidence
    return result


def main(requests):
    signal.alarm(4)
    results = []
    for request in requests:
        try:
            results.append(probe(request))
        except Exception:
            results.append(dict(state='UNAVAILABLE'))
    print(json.dumps(results))
