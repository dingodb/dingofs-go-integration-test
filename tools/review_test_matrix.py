#!/usr/bin/env python3
"""Validate six-level domain reviews and join their bindings to the offline Go plans."""
import argparse
import csv
from collections import Counter, defaultdict
from datetime import datetime
import io
import json
from pathlib import Path
import re
import shlex
import subprocess

from domain_runs import check_runs, overview

ROOT = Path(__file__).resolve().parents[1]
DESIGN = ROOT / 'docs/scenario-design'
CELLS = ['单元', '操作', '层级', '优先级', '实现状态', '操作与验收判据', '缺口或必须检出的反例']
BINDINGS = ['Case', '核查入口', '关联单元', '独立入口', '专项证据']
HISTORY = ['场景ID', 'Case', 'Profile', '环境', '定义SHA256', '契约SHA256', '完成时间UTC', 'RunID', '实例', '结果', '检查数']
MAP = ['关联单元', 'Case', 'Profile', '模块', '设计编号', '拓扑', '检查ID', '定义', '核查入口',
       '套件来源', 'smoke', 'regular', 'full', 'release', '场景ID', '契约SHA256',
       '实测环境', '最近匹配结果', 'RunID', '历史失败RunID']


def require(condition, message):
    if not condition:
        raise ValueError(message)


def read(path, headers=None):
    with path.open(encoding='utf-8-sig', newline='') as f:
        reader = csv.DictReader(f)
        require(not headers or reader.fieldnames == headers, f'{path}: unexpected header')
        rows = list(reader)
        require(all(None not in r and None not in r.values() for r in rows), f'{path}: malformed row')
        return rows


def encode(header, rows):
    f = io.StringIO(newline='')
    writer = csv.writer(f, lineterminator='\n')
    writer.writerow(header)
    writer.writerows(rows)
    return f.getvalue().encode('utf-8-sig')


def targets(domain):
    result = {}
    for row in read(DESIGN / 'dfs-test-matrix.csv'):
        if row['测试域'] != domain:
            continue
        for level in range(1, 7):
            label = f'L{level}'
            priority, = [v for k, v in row.items() if k.startswith(label + ' ')]
            key = (row['目标场景'], label)
            require(key not in result and priority in ('P0', 'P1', 'P2'), str(key))
            result[key] = priority
    require(result, f'unknown domain: {domain}')
    return result


def validate(cells, links, expected):
    ids, pairs, linked, names = set(), set(), set(), set()
    for c in cells:
        key, pair = c['单元'], (c['操作'], c['层级'])
        require(key not in ids and pair not in pairs and all(v.strip() for v in c.values()), f'incomplete or duplicate: {key}')
        require(expected.get(pair) == c['优先级'], f'{key}: invalid target or priority')
        require(c['实现状态'] in ('已覆盖', '部分', '缺失'), f'{key}: needs review')
        ids.add(key)
        pairs.add(pair)
    require(pairs == set(expected), f'missing cells: {set(expected) - pairs}')
    for b in links:
        name = b['Case']
        require(name and name not in names and b['关联单元'].split(), f'invalid binding: {name}')
        names.add(name)
        path, symbol = b['核查入口'].split(':')
        source = (ROOT / path).read_text()
        pattern = r'^(?:func (?:\([^)]*\) )?|def )' + re.escape(symbol) + r'\('
        require(re.search(pattern, source, re.M), f'{name}: missing {symbol}')
        for cell in b['关联单元'].split():
            require(cell.removeprefix('~') in ids, f'{name}: unknown {cell}')
            if not cell.startswith('~'):
                linked.add(cell)
    for c in cells:
        require((c['单元'] in linked) == (c['实现状态'] != '缺失'), f"{c['单元']}: status disagrees with direct bindings")


def plans(runner, environment):
    tasks, selected = {}, {}
    for name in ('full', 'release', 'smoke', 'regular'):
        p = json.loads(subprocess.check_output(
            [str(runner), 'plan', '--dry-run', '--environment', environment,
             '--run-file', f'configs/runs/{name}.yaml'], cwd=ROOT))
        if name in ('smoke', 'regular'):
            selected[name] = {x['scenario_id'] for x in p['Items'] if x['Applicability'] != 'SKIP'}
            continue
        jobs = [t for b in p['batches'] for t in b['tasks']]
        selected[name] = {t['scenario_id'] for t in jobs}
        if name == 'full':
            batches = p['batches']
            env = p['environment_id']
            for task in jobs:
                key = task['scenario_id']
                previous = tasks.setdefault(key, task)
                require(all(previous[k] == task[k] for k in ('case', 'profile', 'contract_sha256', 'definition_sha256')),
                        f'conflicting sources for {key}')
    return env, tasks, selected, batches


def matches(row, task, env):
    return (row['环境'] == env and row['Case'] == task['case'] and row['Profile'] == task['profile']
            and row['定义SHA256'] == task['definition_sha256'] and row['契约SHA256'] == task['contract_sha256'])


def collect(folder, tasks, env):
    """Only store non-sensitive identifiers from completed reports. No raw command lines."""
    reports = sorted(folder.glob('*/report.json' if folder.name == 'runs' else '**/runs/*/report.json'))
    require(reports, f'no reports: {folder}')
    rows = []
    for path in reports:
        d = json.loads(path.read_bytes())
        if d.get('run_environment') != env or not d.get('finished_at') or d.get('Cancelled'):
            continue
        for c in d.get('Cases') or []:
            key = c.get('scenario_id')
            if key not in tasks or c['Status'] not in ('PASS', 'FAIL'):
                continue
            row = [key, c['ID'], c['environment_profile'], env, c.get('case_definition_sha256', ''),
                   c.get('case_contract_sha256', ''), d['finished_at'], d['RunID'], c['InstanceID'],
                   c['Status'], len(c.get('Checks') or [])]
            if matches(dict(zip(HISTORY, row)), tasks[key], env):
                rows.append(row)
    return rows


def latest(rows):
    # Preserve all instances in a run. A second suite executing the same scenario
    # successfully must not hide another source's failure.
    if not rows:
        return ['', '无匹配记录', '', '']
    recent = max(rows, key=lambda r: datetime.fromisoformat(r['完成时间UTC'].replace('Z', '+00:00')))
    run = recent['RunID']
    failed = sorted({r['RunID'] for r in rows if r['结果'] == 'FAIL'})
    return [recent['环境'], 'FAIL' if run in failed else 'PASS', run, ' '.join(failed)]


def retests(rows, runner, environment, verify):
    """Keep the source suite's topology and resource bindings for each retest."""
    for values in rows:
        row = dict(zip(MAP, values))
        if row['full'] != '是' or row['最近匹配结果'] == 'PASS':
            continue
        config, suite = row['套件来源'].split()[-1].split('#')
        args = ['plan', '--dry-run', '--environment', environment, '--config', config,
                '--suite', suite, '--case', row['Case'], '--environment-profile', row['Profile']]
        if verify:
            plan = json.loads(subprocess.check_output([str(runner), *args], cwd=ROOT))
            ids = [t['scenario_id'] for t in plan['Items'] if t['Applicability'] == 'PENDING_PROBE']
            require(ids == [row['场景ID']], f"incorrect retest selection: {row['Case']} {ids}")
        yield [row[k] for k in ('最近匹配结果', 'Case', 'Profile', '场景ID', 'RunID')] + [shlex.join(args)]


def mapping(links, tasks, selected, history, modules):
    catalog = {r['Case']: r for r in read(ROOT / 'docs/generated/functional-coverage.csv')}
    coverage = read(DESIGN / 'coverage.csv')
    names = {b['Case'] for b in links}
    omitted = {n for n, c in catalog.items() if c['模块'] in modules} - names
    require(not omitted, f'unreviewed module cases: {omitted}')
    # A global full case can be an independent fault/control entry for this
    # domain. Only ordinary bindings have tasks in the filtered dry-run plan.
    ordinary = {b['Case'] for b in links if not b['独立入口']}
    by_case = defaultdict(list)
    for c in coverage:
        key = c['scenario_id']
        if c['Case'] not in ordinary:
            continue
        require(key in tasks, f"{c['Case']}: missing planned scenario {key}")
        t = tasks[key]
        require((c['Case'], c['Profile']) == (t['case'], t['profile']), key)
        for n in ('smoke', 'regular', 'release'):
            require((c[n] == '是') == (key in selected[n]), f'{n} drift: {key}')
        by_case[c['Case']].append(c)
    rows = []
    for b in links:
        name = b['Case']
        refs = b['关联单元']
        if b['独立入口']:
            require(name not in by_case and (ROOT / b['独立入口']).is_file(), name)
            evidence = ['', '无匹配记录', '', '']
            if b['专项证据']:
                record, = [r for r in read(ROOT / b['专项证据']) if r['用例'] == name]
                evidence = [record['环境配置'], record['状态'], record['RunID'], '']
            rows.append([refs, name, '', '独立专项', '', '', '', b['独立入口'], b['核查入口'],
                         b['专项证据'], '否', '否', '否', '否', '', '', *evidence])
            continue
        require(by_case[name], f'no scenarios for {name}')
        info = catalog[name]
        for c in by_case[name]:
            key = c['scenario_id']
            rows.append([refs, name, c['Profile'], info['模块'], c['设计编号'], info['拓扑'], info['检查ID'],
                         c['用例定义'], b['核查入口'], c['full套件来源'], c['smoke'], c['regular'], '是',
                         c['release'], key, tasks[key]['contract_sha256'], *latest(history[key])])
    ids = [r[14] for r in rows if r[14]]
    require(len(set(ids)) == len(ids) == len(tasks), 'full scenario set drift')
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--runner', type=Path, default=ROOT / 'bin/dingofs-test-runner')
    parser.add_argument('--environment', default='configs/environments/40-dingofs.yaml')
    parser.add_argument('--prefix', default='metadata')
    parser.add_argument('--init', metavar='DOMAIN')
    parser.add_argument('--refresh-from', type=Path)
    parser.add_argument('--write', action='store_true')
    parser.add_argument('--verify-retests', action='store_true')
    args = parser.parse_args()
    prefix = args.prefix
    require(re.fullmatch('[a-z][a-z0-9-]*', prefix), 'invalid prefix')
    base = DESIGN / prefix
    config = base / 'review.json'
    matrix, bindings, evidence, output = [base / f'{prefix}-{part}.csv' for part in
                                          ('coverage-matrix', 'bindings', 'history', 'case-mapping')]
    if args.init:
        expected = targets(args.init)
        base.mkdir()
        config.write_text(json.dumps({'domain': args.init, 'modules': []}, ensure_ascii=False) + '\n')
        matrix.write_bytes(encode(CELLS, [[f'{prefix}-{i//6+1:02}-{level}', op, level, priority, '待审', '', '']
                                         for i, ((op, level), priority) in enumerate(expected.items())]))
        bindings.write_bytes(encode(BINDINGS, []))
        evidence.write_bytes(encode(HISTORY, []))
        return
    settings = json.loads(config.read_text())
    cells, links = read(matrix, CELLS), read(bindings, BINDINGS)
    validate(cells, links, targets(settings['domain']))
    env, all_tasks, selected, batches = plans(args.runner.resolve(), args.environment)
    names = {b['Case'] for b in links if not b['独立入口']}
    tasks = {k: v for k, v in all_tasks.items() if v['case'] in names}
    require(not args.refresh_from or args.write, 'refresh requires --write')
    stored = read(evidence, HISTORY)
    if args.refresh_from:
        stored += [dict(zip(HISTORY, map(str, row))) for row in collect(args.refresh_from, tasks, env)]
    history = defaultdict(list)
    unique = {}
    for r in stored:
        key = r['场景ID']
        identity = (key, r['RunID'], r['实例'])
        require(r['结果'] in ('PASS', 'FAIL') and r == unique.setdefault(identity, r), f'conflicting evidence: {identity}')
    for (key, _, _), r in sorted(unique.items()):
        if key in tasks and matches(r, tasks[key], env):
            history[key].append(r)
    rows = mapping(links, tasks, selected, history, settings['modules'])
    if settings.get('generate_runs'):
        require(env == '40-dingofs', 'generated runs require the 40-dingofs reference inventory')
        check_runs(ROOT, args.runner.resolve(), args.environment, prefix, cells, links, batches, tasks, args.write,
                   pin_profiles=settings.get("pin_profiles", False))
        summary = base / f'{prefix}-overview.md'
        content = overview(prefix, settings['domain'], cells, links, [dict(zip(MAP, row)) for row in rows])
        if args.write:
            summary.write_text(content)
        else:
            require(summary.read_text() == content, f'{summary} stale, review with --write')
    result = encode(MAP, rows)
    replay = base / f'{prefix}-retest.csv'
    checks = encode(['最近匹配结果', 'Case', 'Profile', '场景ID', 'RunID', 'Runner 离线预演参数'],
                    retests(rows, args.runner.resolve(), args.environment, args.verify_retests))
    if args.write:
        if args.refresh_from:
            evidence.write_bytes(encode(HISTORY, [list(unique[k].values()) for k in sorted(unique)]))
        output.write_bytes(result)
        replay.write_bytes(checks)
    else:
        require(output.read_bytes() == result, f'{output} stale, review with --write')
        require(replay.read_bytes() == checks, f'{replay} stale, review with --write')
    print('cells', len(cells), Counter(c['实现状态'] for c in cells))
    print('cases', len(names), 'scenarios', len(tasks), 'separate', len(links)-len(names))
    print('last matched', Counter(r[17] for r in rows if r[14]))


if __name__ == '__main__':
    main()
