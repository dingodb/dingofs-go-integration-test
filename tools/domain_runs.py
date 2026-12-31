"""Project reviewed Case bindings onto existing suites without copying profiles."""
from collections import Counter, defaultdict
import json
from pathlib import Path
import subprocess
from contextlib import ExitStack
from tempfile import NamedTemporaryFile


def selected_cases(cells, links, scope):
    p0 = {c['单元'] for c in cells if c['优先级'] == 'P0'}
    return {b['Case'] for b in links if not b['独立入口']
            and (scope == 'full' or p0.intersection(b['关联单元'].split()))}


def selections(root, batches, names):
    # v2 selects a whole Case in a Suite. Prefer a superset to a duplicate
    # source (e.g. metadata-cache over the single visibility control).
    groups = {}
    for batch in batches:
        for task in batch['tasks']:
            if task['case'] not in names:
                continue
            if batch['route'] not in ('main', 'same-host') or batch.get('cto_mode'):
                raise ValueError(f"requires a dedicated route: {batch['suite']}")
            src = (Path(batch['config']).relative_to(root / 'configs/suites').as_posix(), batch['suite'])
            cases = groups.setdefault(src, {})
            cases.setdefault(task['case'], set()).add(task['scenario_id'])
    chosen = set()
    result = defaultdict(list)
    candidates = [(src, name, ids) for src, cases in groups.items() for name, ids in cases.items()]
    for src, name, ids in sorted(candidates, key=lambda x: -len(x[2])):
        if ids <= chosen:
            continue
        if ids & chosen:
            raise ValueError(f'partially overlapping sources for {name}: {src}')
        result[src].append(name)
        chosen.update(ids)
    missing = names - {name for cases in result.values() for name in cases}
    if missing or not chosen:
        raise ValueError(f'empty or incomplete selection: {missing}')
    return {src: [name for name in cases if name in result[src]]
            for src, cases in groups.items() if src in result}


def manifest(groups, batches=()):
    lines = ['# 由 tools/review_test_matrix.py --write 生成。只选常规场景，故障和规模专项单独验收。',
             'version: 2', 'default_environment: ../../environments/40-dingofs.yaml', 'selections:']
    for (path, suite), names in groups.items():
        # Preserve profile restrictions of the source run. A single Suite
        # may also define larger matrices outside the reviewed full baseline.
        scoped = [b for b in batches if b['suite'] == suite
                  and Path(b['config']).as_posix().endswith('/configs/suites/' + path)]
        profiles = dict.fromkeys(b.get('profile') for b in scoped)
        for profile in profiles if profiles and all(profiles) else [None]:
            selected = names
            if profile:
                allowed = {t['case'] for b in scoped if b.get('profile') == profile for t in b['tasks']}
                selected = [name for name in names if name in allowed]
            if not selected:
                continue
            lines += [f'  - config: ../../suites/{path}', f'    suite: {suite}']
            if profile:
                lines.append(f'    environment_profile: {profile}')
            lines.append('    cases:')
            lines.extend(f'      - {name}' for name in selected)
    return '\n'.join(lines) + '\n'


def compatible_isolation(actual, source):
    # A filtered group may run exclusively when the remaining case runs alone.
    if source.get('group_access') == 'resource' and actual.get('group_access') == 'exclusive':
        source = dict(source, group_access='exclusive')
    return actual == source


def verify(plan, expected):
    actual = Counter()
    for batch in plan['batches']:
        if batch['exit_code']:
            raise ValueError(f"invalid batch: {batch['suite']}")
        for item in batch['plan']['Items']:
            sid = item['scenario_id']
            task = expected.get(sid)
            if (not task or item['Applicability'] != 'PENDING_PROBE' or
                    (item['CaseID'], item['environment_profile']) != (task['case'], task['profile']) or
                    not compatible_isolation(item['isolation'], task['isolation'])):
                raise ValueError(f"unexpected scenario or changed execution requirements: {sid}")
            actual[sid] += 1
    if actual != Counter(expected.keys()) or plan['target_coverage']['gaps']:
        raise ValueError(f"missing or repeated scenarios: {set(expected) - actual.keys()}, "
                         f"{[k for k, v in actual.items() if v > 1]}")


def check_runs(root, runner, environment, prefix, cells, links, batches, tasks, write, *, pin_profiles=False):
    folder = root / 'configs/runs' / prefix
    if write:
        folder.mkdir(exist_ok=True)
    outputs = {}
    with ExitStack() as stack:
        for scope in ('p0', 'full'):
            names = selected_cases(cells, links, scope)
            groups = selections(root, batches, names)
            expected = {}
            for batch in batches:
                src = (Path(batch['config']).relative_to(root / 'configs/suites').as_posix(), batch['suite'])
                for t in batch['tasks']:
                    if t['case'] in groups.get(src, []):
                        expected[t['scenario_id']] = t
            if set(expected) != {sid for sid, t in tasks.items() if t['case'] in names}:
                raise ValueError(f'{scope} does not match the full scenario set')
            path = folder / f'{scope}.yaml'
            content = manifest(groups, batches if pin_profiles else ())
            if write:
                if path.exists() and not path.read_text().startswith('# 由 tools/review_test_matrix.py --write 生成。'):
                    raise ValueError(f'will not replace a manually maintained Run: {path}')
                draft = stack.enter_context(NamedTemporaryFile(mode='w', dir=folder, suffix='.tmp'))
                draft.write(content)
                draft.flush()
                outputs[path] = content
                path = Path(draft.name)
            elif path.read_text() != content:
                raise ValueError(f'{path} stale, review with --write')
            plan = json.loads(subprocess.check_output(
                [str(runner), 'plan', '--dry-run', '--strict-coverage', '--environment', environment,
                 '--run-file', str(path.relative_to(root))], cwd=root))
            verify(plan, expected)
            print(f'{prefix}/{scope}: {len(names)} cases, {len(expected)} scenarios, {len(plan["batches"])} batches')
    for dest, content in outputs.items():
        dest.write_text(content)


def overview(prefix, domain, cells, links, rows):
    """Display evidence separately from the implementation verdict of each cell."""
    regular = [r for r in rows if r['场景ID']]
    direct = defaultdict(list)
    for row in rows:
        for key in row['关联单元'].split():
            if not key.startswith('~'):
                direct[key].append(row)
    lines = [f'# {domain} · 覆盖与实测', '',
             f'[执行入口](../../../configs/runs/{prefix}/) · [判据与反例]({prefix}-coverage-matrix.csv) · '
             f'[场景与 RunID]({prefix}-case-mapping.csv) · [复测参数]({prefix}-retest.csv)', '',
             '## 常规场景', '',
             '按场景 ID 去重。最近匹配记录可能来自不同构建和角色顺序，仅用于定位复测范围，不能据此判定版本通过。', '',
             '| 计划 | Case | 场景 | 最近通过 | 最近失败 | 缺证 |',
             '|---|---:|---:|---:|---:|---:|']
    for scope in ('p0', 'full'):
        names = selected_cases(cells, links, scope)
        counts = Counter(r['最近匹配结果'] for r in regular if r['Case'] in names)
        lines.append(f'| [{scope}](../../../configs/runs/{prefix}/{scope}.yaml) | {len(names)} | '
                     f'{counts.total()} | {counts["PASS"]} | {counts["FAIL"]} | {counts["无匹配记录"]} |')
    lines += ['', '## 操作与验证层级', '',
              '每格依次为优先级、核心判据实现状态、直接关联的常规场景数。已表示已覆盖，部表示部分覆盖，缺表示缺失。'
              '“专项”需另查独立入口。一个场景可关联多格，场景失败需按实际失败检查归因。', '',
              '| 操作 | L1 基础 | L2 边界 | L3 多端 | L4 并发 | L5 恢复 | L6 规模 |',
              '|---|---|---|---|---|---|---|']
    grid = defaultdict(dict)
    for cell in cells:
        bound = direct[cell['单元']]
        n = sum(bool(r['场景ID']) for r in bound)
        label = {'已覆盖': '已', '部分': '部', '缺失': '缺'}[cell['实现状态']]
        count = str(n) if n or not bound else ''
        if n < len(bound):
            count += ('+' if n else '') + '专项'
        grid[cell['操作']][cell['层级']] = f"{cell['优先级']}·{label}·{count}"
    for op, levels in grid.items():
        lines.append('| ' + op + ' | ' + ' | '.join(levels[f'L{i}'] for i in range(1, 7)) + ' |')
    lines += ['', '## 需复核的场景', '',
              '最近通过但有过失败的场景单独保留。复验时核对原始构建、主机顺序和实际挂载参数。已知问题保留 FAIL。', '',
              '| Case | Profile | 最近结果 | 历史失败 Run 数 |', '|---|---|---|---|']
    for r in regular:
        if r['最近匹配结果'] != 'PASS' or r['历史失败RunID']:
            failures = len(r['历史失败RunID'].split())
            lines.append(f"| `{r['Case']}` | `{r['Profile']}` | {r['最近匹配结果']} | {failures} |")
    lines += ['', '## 独立专项', '', '| 入口 | 关联单元 | 专项证据 |', '|---|---|---|']
    for r in rows:
        if not r['场景ID']:
            lines.append(f"| [{r['Case']}](../../../{r['定义']}) | {r['关联单元']} | {r['最近匹配结果']} |")
    return '\n'.join(lines) + '\n'
