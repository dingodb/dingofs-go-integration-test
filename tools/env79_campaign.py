"""Resume the env79 fault suite serially. Without --execute only refresh the report."""
import argparse
import collections
import datetime as dt
import fcntl
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys

import yaml

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / 'output/fault'
ALL = ROOT / 'configs/specials/fault/suites/all.yaml'
ENV = ROOT / 'configs/environments/dedicated/79-dingostore.yaml'
RUNNER = ROOT / 'bin/dingofs-test-runner'
TZ = dt.timezone(dt.timedelta(hours=8))
PRIORITY = ['TC-FAULT-EXTERNAL-CHAOS-' + s for s in
            '006 007 030 008 009 036 010 011 012 013 031 032 017 018'.split()]
NODE = 'TC-FAULT-DUR-NODE-01'
S3 = 'TC-FAULT-BACKEND-FAULT-03'
EXCLUDE = {NODE: '按要求排除整机重启', S3: '原项目禁止实跑'}


def now():
    return dt.datetime.now(TZ)


def runner(action, *args):
    return subprocess.run([RUNNER, 'fault', action, '--environment', ENV, *args],
                          cwd=ROOT, capture_output=True, text=True)


def catalog():
    if hashlib.sha256(ALL.read_bytes()).hexdigest() != '0feb0ca56d8bad7461c69390a105ce6096b7a2d84ff4ca06e2c6f08ea7c95e72':
        sys.exit('Unexpected suite. Review the env79 allowlist.')
    result = runner('plan', '--suite', ALL)
    result.check_returncode()
    plans = {p['ID']: p for p in json.loads(result.stdout)}
    matrix = runner('matrix', '--suite', ALL)
    matrix.check_returncode()
    rows = json.loads(matrix.stdout)
    if ([r['ID'] for r in rows] != yaml.safe_load(ALL.read_text())['cases']
            or [r['ID'] for r in rows if r['Applicable']] != list(plans)
            or {k for k, p in plans.items() if p.get('Blocked')} != set(EXCLUDE)
            or len(plans) != 110):
        sys.exit('Unexpected case selection')
    # Keep the existing batch allowlist. New crash cases are selected explicitly.
    for key in ('TC-FAULT-CONSISTENCY-015', 'TC-FAULT-CONSISTENCY-016', 'TC-FAULT-CONSISTENCY-017', 'TC-FAULT-DUR-META-01', 'TC-FAULT-DUR-META-02'):
        if key not in plans or not plans.pop(key).get('HighRisk'):
            sys.exit('Unexpected crash case contract')
    for key, plan in plans.items():
        ref = plan.get('Reference') or {}
        if plan['Environment'] != 'env_79_dingofs':
            sys.exit('Wrong target')
        if key in EXCLUDE:
            continue
        if (plan.get('Blocked') or ref.get('Mode') == 'validation' or
                any(word in json.dumps(plan).lower() for word in ('node_fault', 'reboot', 'external_chaos/host/', 'tikv'))):
            sys.exit('Unexpected restriction ' + key)
    return plans


def verdict(j):
    if j['Status'] == 'running':
        return '执行中'
    clean = j.get('ReferenceReleased') if j['Plan'].get('Reference') else (j.get('Group') or {}).get('State') == 'Closed'
    expected = [key for step in j['Plan']['Steps'] for key in step['checks']]
    if (j['Status'] == 'passed' and clean and j.get('FinishedAt') and not j.get('Error')
            and expected and [c['Key'] for c in j.get('Checks') or []] == expected
            and all(c.get('Passed') is True for c in j['Checks'])):
        return '通过'
    return '未通过'


def report(plans, since):
    runs = collections.defaultdict(list)
    for path in OUT.rglob('fault.json'):
        j = json.loads(path.read_text())
        p = j['Plan']
        key = p['ID']
        if key not in plans or p['Environment'] != 'env_79_dingofs' or j['OwnerRunID'] != path.parent.name:
            continue
        if dt.datetime.fromisoformat(j['StartedAt'].replace('Z', '+00:00')) < since:
            continue
        if any(p.get(k) != plans[key].get(k) for k in ('ContractDigest', 'Revision', 'Filesystem', 'S3Endpoint', 'S3Bucket')):
            continue
        j['_folder'] = path.parent
        runs[key].append(j)
    states = {}
    rows = []
    for key, plan in plans.items():
        history = sorted(runs[key], key=lambda j: j['StartedAt'])
        state = '排除' if key in EXCLUDE else verdict(history[-1]) if history else '待执行'
        states[key] = state
        links = []
        for j in history:
            run = j['OwnerRunID']
            folder = j['_folder']
            file = 'report.html' if (folder / 'report.html').is_file() else 'fault.json'
            settings = []
            steps = folder / 'reference-steps.jsonl'
            if steps.exists():
                for line in steps.read_text().splitlines():
                    try:
                        event = json.loads(line)
                    except json.JSONDecodeError:
                        if j['Status'] == 'running':
                            continue
                        raise
                    if event.get('stage_retry_seconds') == 1:
                        settings.append('Stage 重试 1 秒')
                    if event.get('metadata_rpc_ms') == 60000:
                        settings.append('元数据 RPC 超时 60 秒')
                    if event.get('step') == 'cache2_test_disk' and event.get('passed'):
                        settings.append('独立缓存目录')
                    if event.get('options'):
                        settings.append('内置退避')
            label = ' '.join(dict.fromkeys([verdict(j), run[:7]] + settings))
            links.append(f"[{label}]({folder.relative_to(OUT)}/{file})")
        detail = EXCLUDE.get(key, '')
        if history and state == '未通过':
            detail = next((c['Key'] for c in history[-1].get('Checks') or [] if not c['Passed']), '检查执行日志')
        rows.append(f"| {key} | {plan['Name'].replace('|', '/')} | {state} | {detail} | {' → '.join(links)} |")
    counts = collections.Counter(states.values())
    summary = '，'.join(f'{s} {counts[s]}' for s in ('通过', '未通过', '执行中', '待执行', '排除'))
    title = f"# env79 故障测试\n\n{now():%Y-%m-%d %H:%M:%S} 北京时间，共 {len(plans)} 条。{summary}。\n\n"
    title += f"从 {since:%Y-%m-%d %H:%M:%S} 起，按相同用例契约和存储配置的最新实跑结果统计。通过要求检查项全部通过，并确认释放或关闭。\n\n"
    title += "| 用例 | 名称 | 结果 | 原因或检查项 | 历次证据 |\n|---|---|---|---|---|\n"
    path = OUT / 'env79-campaign.md'
    tmp = path.with_suffix(f'.{os.getpid()}.tmp')
    tmp.write_text(title + '\n'.join(rows) + '\n')
    tmp.replace(path)
    print(now().isoformat(timespec='seconds'), summary, flush=True)
    return states


def require_clean():
    result = runner('status')
    result.check_returncode()
    state = json.loads(result.stdout)
    if state['Environment'] != 'env_79_dingofs' or state['Pending'] or state.get('SharedPending') or state['Unresolved']:
        sys.exit('Stop for recovery ' + state.get('OwnerRunID', ''))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--execute', action='store_true')
    parser.add_argument('--since', type=dt.datetime.fromisoformat, required=True)
    parser.add_argument('--until', type=dt.datetime.fromisoformat)
    parser.add_argument('--case', action='append')
    parser.add_argument('--repeat', action='append', default=[])
    args = parser.parse_args()
    if args.since.tzinfo is None or (args.execute and (not args.until or not args.until.tzinfo)):
        parser.error('use ISO timestamps with timezone and specify --until for execution')
    OUT.mkdir(parents=True, exist_ok=True)
    if args.execute:
        lock = (OUT / '.env79-campaign.lock').open('a')
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    plans = catalog()
    since = args.since.astimezone(TZ)
    states = report(plans, since)
    if not args.execute:
        return
    selection = args.case or [k for k in dict.fromkeys(PRIORITY + list(plans)) if k not in EXCLUDE]
    if not set(args.repeat) <= set(selection) <= plans.keys() - EXCLUDE.keys():
        sys.exit('Refusing excluded or unknown case')
    for key in sorted(dict.fromkeys(selection), key=lambda k: k == 'TC-FAULT-EXTERNAL-CHAOS-039'):
        if states[key] == '通过' and key not in args.repeat:
            continue
        require_clean()
        if (OUT / 'env79.stop').exists() or now() >= args.until - dt.timedelta(minutes=45):
            break
        print(now().isoformat(timespec='seconds'), 'start', key, flush=True)
        started = now()
        proc = runner('run', '--case', key, '--allow-external-fault', '--allow-high-risk')
        states = report(plans, since)
        print(key, proc.returncode, states[key], flush=True)
        require_clean()
        fresh = any(
            dt.datetime.fromisoformat(j['StartedAt'].replace('Z', '+00:00')) >= started
            and j['Plan']['ID'] == key and j['Plan']['Environment'] == 'env_79_dingofs'
            for j in (json.loads(path.read_text()) for path in OUT.glob('*/fault.json'))
        )
        if not fresh or states[key] in ('执行中', '待执行') or (proc.returncode and states[key] == '通过'):
            sys.exit('Missing or inconsistent journal for ' + key)


if __name__ == '__main__':
    main()
