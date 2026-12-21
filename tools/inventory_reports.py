#!/usr/bin/env python3
"""Inventory existing local test results. Never modify or follow source trees."""
import collections
import datetime
import json
import os
from pathlib import Path
import stat
import tempfile

ROOT = Path(__file__).resolve().parents[1]
OUTPUT = ROOT / 'output'
GENERATED = {'executions', '.index', 'latest'}
MOUNTS = {Path(line.split()[4].replace(r'\040', ' '))
          for line in Path('/proc/self/mountinfo').read_text().splitlines()}


def group(path):
    parts = path.relative_to(ROOT).parts
    return '/'.join(parts[:2])


def read_json(path):
    if not stat.S_ISREG(path.lstat().st_mode):
        raise ValueError("not a regular file")
    with path.open('rb') as src:
        return json.load(src)


def note(row):
    if row['skipped'] or row['errors']:
        return '有未扫描项，人工核查'
    if row['name'] in ('output/environment-locks', 'output/by-name', 'output/daily'):
        return '框架运行或导航目录，保留'
    if row['unresolved'] or row['state_files']:
        return '含未定稿记录或状态文件，保留核查'
    if row['references'] or row['failures']:
        return '含被引用证据或非通过记录，保留'
    if row['reports']:
        return '测试记录，保留原路径'
    return '未识别到报告，逐项确认用途'


def collect():
    rows, refs = {}, collections.Counter()
    for parent in (OUTPUT, ROOT / 'results'):
        if parent.is_symlink() or parent in MOUNTS:
            raise ValueError(f'请核对根目录 {parent.name}')
        if not parent.exists():
            continue
        for top in sorted(parent.iterdir()):
            if parent == OUTPUT and top.name in GENERATED:
                continue
            row = dict(name=group(top), files=0, bytes=0, reports=0, passes=0,
                       failures=0, unresolved=0, state_files=0, references=0,
                       links=0, errors=0, skipped=0)
            rows[row['name']] = row
            todo = [top]
            while todo:
                p = todo.pop()
                try:
                    st = p.lstat()
                    if stat.S_ISLNK(st.st_mode):
                        row['links'] += 1
                        dest = Path(os.path.normpath(p.parent / os.readlink(p)))
                        if dest.is_relative_to(ROOT):
                            refs[group(dest)] += 1
                        continue
                    if stat.S_ISDIR(st.st_mode):
                        if p in MOUNTS or p.name in ('mount', '.git', 'cache', 'credentials'):
                            row['skipped'] += 1
                            continue
                        todo.extend(p.iterdir())
                        continue
                    if not stat.S_ISREG(st.st_mode):
                        row['skipped'] += 1
                        continue
                    row['files'] += 1
                    row['bytes'] += st.st_size
                    if p.name == 'state.json':
                        row['state_files'] += 1
                    if p.name != 'report.json':
                        continue
                    r = read_json(p)
                    if not isinstance(r, dict) or not (r.get('RunID') or r.get('ID') or r.get('run_id')):
                        row['errors'] += 1
                        continue
                    row['reports'] += 1
                    if 'ID' in r:
                        verdict = r.get('State')
                        finished = r.get('Finished')
                        for b in r.get('Batches') or []:
                            if b.get('HTML'):
                                dst = Path(os.path.normpath(p.parent / b['HTML']))
                                if dst.is_relative_to(ROOT):
                                    refs[group(dst)] += 1
                    elif 'run_id' in r:
                        verdict = 'PASS' if r.get('exit_code') == 0 else 'OTHER'
                        finished = r.get('finished_at')
                        for a in r.get('attempts') or []:
                            if a.get('report'):
                                dst = Path(os.path.normpath(p.parent / a['report']))
                                if dst.is_relative_to(ROOT):
                                    refs[group(dst)] += 1
                    else:
                        finished = r.get('finished_at')
                        summary = p.with_name('summary.json')
                        verdict = read_json(summary).get('verdict') if summary.exists() else None
                    if not finished or str(finished).startswith('0001') or not verdict or verdict == 'UNFINISHED':
                        row['unresolved'] += 1
                    elif verdict == 'PASS':
                        row['passes'] += 1
                    else:
                        row['failures'] += 1
                except (OSError, ValueError, TypeError, AttributeError):
                    row['errors'] += 1
    for name, row in rows.items():
        row['references'] = refs[name]
        row['advice'] = note(row)
    return sorted(rows.values(), key=lambda x: -x['bytes'])


def main():
    rows = collect()
    now = datetime.datetime.now().astimezone().isoformat(timespec='seconds')
    text = ['# 测试结果目录盘点', '', f'盘点时间 {now}', '',
            '只读扫描 output 和 results 的原有一级目录及文件。跳过新生成的 executions、latest、.index、挂载目录和缓存树，符号链接只统计引用。大小按普通文件逻辑字节数求和。',
            '报告数按 report.json 文件统计，可能同时包含执行总报告与批次。引用数包含名称链接、自测批次链接及回归尝试路径，不保证覆盖外部引用。未定包含缺少结束时间或判定依据的记录。表中建议不授权删除。', '']
    for root in ('output', 'results'):
        subset = [x for x in rows if x['name'].startswith(root + '/')]
        text.append(f"- `{root}` 共 {len(subset)} 个一级条目，{sum(x['bytes'] for x in subset)/2**30:.2f} GiB，{sum(x['reports'] for x in subset)} 份报告。")
    text += ['', '| 路径 | MiB | 报告 | 通过 | 非通过 | 未定 | 引用 | 状态文件 | 跳过 / 异常 | 建议 |',
             '|---|---:|---:|---:|---:|---:|---:|---:|---:|---|']
    for r in rows:
        name = r['name'].replace('|', '｜').replace(chr(10), ' ')
        text.append(f"| `{name}` | {r['bytes']/2**20:.2f} | {r['reports']} | {r['passes']} | {r['failures']} | {r['unresolved']} | {r['references']} | {r['state_files']} | {r['skipped']} / {r['errors']} | {r['advice']} |")
    dest = OUTPUT / '.index'
    dest.mkdir(mode=0o700, exist_ok=True)
    if dest.is_symlink():
        raise ValueError("索引目录不能是符号链接")
    for file, data in [('inventory.md', '\n'.join(text)), ('inventory.json', json.dumps({'created': now, 'entries': rows}, ensure_ascii=False, indent=2))]:
        with tempfile.NamedTemporaryFile('w', dir=dest, delete=False, encoding='utf-8') as f:
            f.write(data + '\n')
        os.replace(f.name, dest / file)
    print(dest / 'inventory.md')


if __name__ == '__main__':
    main()
