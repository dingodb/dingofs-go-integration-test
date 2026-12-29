"""Read-only, bounded probe sent over SSH. Never return log lines or filenames."""
import collections
import datetime
import itertools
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


def scan(path, window):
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
    counts = collections.Counter()
    skipped = 0
    last = None
    for line in itertools.islice(data.splitlines(), int(start > 0), None):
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
    return dict(counts=counts, truncated=bool(start), unparsed=skipped)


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
    summary = []
    for category, path in candidates[:MAX_FILES]:
        try:
            summary.append(dict(source=category, **scan(path, window)))
        except (OSError, ValueError):
            incomplete = True
    incomplete |= len(candidates) > MAX_FILES
    return dict(state='PARTIAL' if incomplete else ('OK' if summary else 'EMPTY'),
                files=summary, window=window)


def main(requests):
    signal.alarm(4)
    results = []
    for request in requests:
        try:
            results.append(probe(request))
        except Exception:
            results.append(dict(state='UNAVAILABLE'))
    print(json.dumps(results))
