"""Serial, owner-checked fault Jenkins campaign. Runner owns injection and recovery."""
import collections, csv, datetime as dt, fcntl, hashlib, json, os, re, stat, subprocess, sys
from pathlib import Path
import yaml
from fault_diagnostics import Diagnostics, CaseLogs
from fault_progress import FaultProgress, campaign_progress, position

from env79_source import Campaign, effective_plans, verify, write

BUILD = Path(os.environ['ENV79_BUILD']) if os.getenv('ENV79_BUILD') else None
CAMPAIGN = None
SITE = None
E = Path('evidence')
OUT = Path('output/fault')
ROOT = Path(os.environ['SRC'])
INVENTORIES = Path('configs/environments/dedicated')
DEFAULT_PROFILE = '79-dingostore'
CFG = INVENTORIES / (DEFAULT_PROFILE + '.yaml')
ENV_ID = None
PLAN_ONLY = False
SUITES = Path('configs/specials/fault/suites')
FULL_STOP = 'TC-FAULT-EXTERNAL-CHAOS-039'
INITIAL = Path('output/baseline')
ZONE = dt.timezone(dt.timedelta(hours=8))
def now():
    return dt.datetime.now(ZONE)
def require(ok, why):
    if not ok:
        raise SystemExit(why)
def run(action, *args, log=None):
    if BUILD:
        verify(BUILD)
    cmd = ['bin/runner','fault',action,'--environment',CFG]
    if action in ('plan','precheck','run'):
        cmd.append('--workflow-go')
    result = subprocess.run(cmd+list(map(str,args)),capture_output=True,text=True,
                            env=dict(os.environ,
                                     DINGOFS_FAULT_DIAGNOSTICS='1' if SITE and action=='run' else '0',
                                     DINGOFS_FAULT_VERIFY_RECOVERY='1' if action=='run' else '0'))
    if log:
        Path(log).write_text(result.stdout+result.stderr)
        return result.returncode
    if result.returncode:
        Path('last-error.log').write_text(result.stderr+result.stdout)
        raise SystemExit(action+' failed, see private last-error.log')
    return json.loads(result.stdout)
def clean(row=None):
    s=run('status')
    ok=(s['Environment']==ENV_ID and not s['Pending'] and not s.get('SharedPending') and not s['Unresolved'])
    (E/'status.json').write_text(json.dumps(dict(clean=ok,records=s['Records'],time=now().isoformat())))
    if row is not None and not ok:
        row.update(result='FAIL',health='DIRTY',released=False,recovery='UNCONFIRMED',note=(row.get('note') or '')+'; pending cleanup or unresolved fault')
        save()
    require(ok,'Unresolved fault or pending cleanup, stop for verification')
def save():
    rows=list(results.values())
    for kind in ('csv','json'):
        path=E/('results.'+kind)
        tmp=path.with_suffix('.tmp')
        if kind=='csv':
            with tmp.open('w',encoding='utf-8-sig',newline='') as f:
                writer=csv.DictWriter(f,fieldnames=list(rows[0]))
                writer.writeheader()
                writer.writerows(rows)
        else:
            tmp.write_text(json.dumps(rows,ensure_ascii=False,indent=2))
        tmp.replace(path)
    stats=dict(collections.Counter(r['result'] for r in rows))
    (E/'summary.json').write_text(json.dumps(stats))
    title = f'# {ENV_ID} 异常测试' + ('（仅离线计划）' if PLAN_ONLY else '')
    report=[title, '', ' · '.join(f'{k} {v}' for k,v in stats.items()), '',
            '| 用例 | 结果 | 失败检查 | 回收 | 环境 | 说明 |',
            '|---|---|---|---|---|---|']
    for row in rows:
        cells = [str(row.get(k,'')).replace('|','/').replace('\n',' ') for k in
                 ('case','result','failed_checks','recovery','health','note')]
        steps = 'steps/' + cells[0] + '.log'
        if (E/steps).is_file():
            cells[0] = f'[{cells[0]}]({steps})'
        if row.get('run_id'):
            diagnostic = f'diagnostics/{row["case"]}/{row["run_id"]}/summary.json'
            if (E/diagnostic).is_file():
                cells[-1] += f' [诊断摘要]({diagnostic})'
        report.append('| ' + ' | '.join(cells) + ' |')
    (E/'report.md').write_text('\n'.join(report)+'\n')
    if not any(row.get('start') for row in rows) and set(stats) <= {'PLANNED','BLOCKED','PRECHECK_OK'}:
        print(f'[批次] 总计 {len(rows)} | 计划 {stats.get("PLANNED", 0)} | '
              f'受限 {stats.get("BLOCKED", 0)} | 预检通过 {stats.get("PRECHECK_OK", 0)}', flush=True)
STAGE_HOLD = 'stage backlog requires verified archive'


def verified_stage_recovery(j, journal):
    """Independently compare the private archive with the completed writer."""
    if (j['Plan']['ID'] not in ('TC-FAULT-CLIENT-CACHE-002', 'TC-FAULT-CLIENT-CACHE-003')
            or j['Plan']['Environment'] != 'env_79_dingofs' or j.get('HoldReason') != STAGE_HOLD
            or j.get('WorkflowReleased') is not True or j.get('Status') != 'failed' or not j.get('FinishedAt')):
        return False
    events = [e for e in j.get('Events') or [] if e['Action'] == 'result']
    if (len(events) != 4 or [e['StepID'] for e in events] != ['s01','s02','s03','s04']
            or any(e.get('Error') for e in events[:3])
            or events[-1]['Check'] != 's04-verify-local-disk-cache-status'
            or not re.fullmatch(r'fs1 verify_local_disk_cache_status: StageBacklog: stage blocks not drained: \[\d+, \d+\]', events[-1]['Error'])
            or j.get('Error') != 's04 verify_local_disk_cache_status: ' + events[-1]['Error']):
        return False
    actions = j.get('Actions') or []
    records = j.get('Recovery') or []
    if (len(actions) != 1 or actions[0].get('Alias') != 'path' or not actions[0].get('ExecutionID')
            or actions[0].get('Scene') != 'client_test_path_hide' or actions[0].get('Status') != 'recovered'
            or [r['Operation'] for r in records] != ['freeze','drain','archive_stage','cleanup']
            or any(r['Role'] != 'fs1' or r.get('Error') or (r.get('Evidence') or {}).get('ok') is not True
                   for r in records)):
        return False
    freeze, drain, proof, _ = [r['Evidence'] for r in records]
    digest = j.get('StageArchiveSHA256') or ''
    size = 64 << 20
    if (freeze.get('workers') != [] or drain.get('mounted') is not True or not proof.get('mount_id')
            or proof['mount_id'] != freeze.get('mount_id') or proof.get('owner') != j['OwnerRunID']
            or proof.get('bytes') != size or not re.fullmatch('[0-9a-f]{64}', digest)
            or digest != proof.get('sha256') or digest != (events[2].get('Observations') or {}).get('writer_sha256')):
        return False
    counts, staged = proof.get('counts'), proof.get('staged')
    if not all(isinstance(v, list) and len(v) == 2 for v in (counts, staged)):
        return False
    seen = set()
    for count, blocks in zip(counts, staged):
        if (type(count) is not int or not isinstance(blocks, list) or not 0 <= count <= len(blocks)
                or any(type(i) is not int or not 0 <= i < 16 for i in blocks)
                or len(set(blocks)) != len(blocks) or seen.intersection(blocks)):
            return False
        seen.update(blocks)
    try:
        fd = os.open(journal.parent/'stage.bin', os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
        with os.fdopen(fd, 'rb') as stream:
            info = os.fstat(fd)
            if not stat.S_ISREG(info.st_mode) or info.st_mode & 0o077 or info.st_size != size:
                return False
            actual = hashlib.sha256()
            for chunk in iter(lambda: stream.read(1 << 20), b''):
                actual.update(chunk)
            return actual.hexdigest() == digest
    except OSError:
        return False


def verified_read_recovery(j):
    if j.get('Status') != 'failed' or not j.get('FinishedAt'):
        return False
    key = j['Plan']['ID']
    if j.get('ReadRecoveryVerified') and j.get('WorkflowReleased'):
        recovery = j.get('Recovery') or []
        proofs = [r for r in recovery if r.get('Operation') == 'verify_recovered_read']
        if [r.get('Role') for r in proofs] != ['fs1', 'fs2'] or any(r.get('Error') for r in recovery):
            return False
        a, b = [r.get('Evidence') or {} for r in proofs]
        return (isinstance(a, dict) and a == b and bool(a.get('inode'))
                and type(a.get('bytes')) is int and a['bytes'] > 0
                and isinstance(a.get('expected'), str) and len(a['expected']) == 64
                and a.get('sha256') == a['expected'] and isinstance(j.get('Actions'), list)
                and all(act.get('Status') == 'recovered' for act in j['Actions']))
    if key not in {'TC-FAULT-INTEGRITY-00'+str(i) for i in range(5,10)} or j.get('HoldReason'):
        return False
    reads = j.get('Reads') or []
    if [r['Name'] for r in reads] != ['baseline','probe','probe-after-recovery','probe-after-restart']:
        return False
    events = [(e['Phase'], e['Error']) for e in j['Events'] if e['Action']=='result']
    if (events[-2:] != [('recover',''),('cleanup','')] or j['ProxyHits'] < 1 or
            not j['Error'].startswith('fault workload: probe: got ') or '\n' in j['Error']):
        return False
    for i, r in enumerate(reads):
        n = (16 if i else 4) << 20
        if r['Size'] != n or r['ExpectedSize'] != n or len(r['ExpectedSHA256']) != 64 or len(r['SHA256']) != 64:
            return False
        if i and r['ExpectedSHA256'] != reads[1]['ExpectedSHA256']:
            return False
        if (r['SHA256'] != r['ExpectedSHA256']) != (i == 1):
            return False
    return True


def coordinator_create_replay(key, error, recovery):
    # A timeout on the reader cannot explain a writer's create conflict.
    signatures = {
        'EXTERNAL-CHAOS-011': (r'fs1 dfs_rename_atomicity: RollingIOError: publish iteration=\d+ '
                               r'stage=open errno=17 time_ns=\d+ name=current\.bin\.pending'),
        'EXTERNAL-CHAOS-041': (r'fs1 dfs_small_file_storm: RollingIOError: archive round=\d+ '
                               r'dir=restored stage=open_exclusive errno=17 time_ns=\d+ name=small-\d+'),
    }
    if key not in signatures:
        return False
    state = (r' file\[inode=[1-9]\d*,size=0,nlink=1\]'
             r' parent\[inode=[1-9]\d*,size=\d+,nlink=[1-9]\d*\]')
    if key == 'EXTERNAL-CHAOS-011':
        state += r' target\[inode=[1-9]\d*,size=65536,nlink=1\]'
    if not re.fullmatch(r's03 chaos_run_during_dfs: ' + signatures[key] + state, error):
        return False
    for record in recovery:
        if record.get('Role') != 'fs1' or record.get('Operation') != 'freeze':
            continue
        logs = record.get('Evidence', {}).get('diagnostics', {})
        entries = {line for lines in logs.values() for line in lines}
        if ('create Exist (errno:10004)' in entries and
                any(line.startswith('Reached timeout=') for line in entries)):
            return True
    return False


def verified_truncate_zero_tail(j, key, check, error):
    sizes = {'EXTERNAL-CHAOS-002': ('s16', 1048576, 262144),
             'EXTERNAL-CHAOS-005': ('s14', 524288, 131072),
             'EXTERNAL-CHAOS-036': ('s13', 1048576, 262144)}
    run = j.get('OwnerRunID')
    if (key not in sizes or not run or not j['Plan'].get('Workflow')
            or not j.get('ReadRecoveryVerified')):
        return False
    step, original, length = sizes[key]
    match = re.fullmatch(
        r'(s\d+) dfs_cross_client_cache_invalidation: fs2 dfs_cross_client_cache_invalidation: '
        r'RuntimeError: truncate: truncate mismatch: got (\d{1,7}), expected '
        rf'{length} bytes, version=unknown, elapsed_ms=\d+', error)
    if not match or match[1] != step or check != step + '-dfs-cross-client-cache-invalidation':
        return False
    size = int(match[2])
    failure = workload_failure(j, step, check)
    if (not length < size <= original or not failure or not j.get('Actions')
            or not verified_read_recovery(j)):
        return False
    fs2 = (failure.get('Observations') or {}).get('fs2') or {}
    sample = (fs2.get('truncate') or {}).get('unexpected') or {}
    # Mirror workflow_io.payload("changed", n). Length alone cannot distinguish
    # a zero tail from stale bytes or unrelated corruption.
    prefix = hashlib.shake_256((run + 'changed').encode()).digest(length)
    if ((fs2.get('rewrite') or {}).get('last_version') != 'expected'
            or sample.get('version') != 'unknown' or sample.get('size') != size
            or sample.get('sha256') != hashlib.sha256(prefix + bytes(size - length)).hexdigest()):
        return False
    digest = hashlib.sha256(prefix).hexdigest()
    # verified_read_recovery already required two identical, recovered reads.
    ev = next(r['Evidence'] for r in j['Recovery'] if r.get('Operation') == 'verify_recovered_read')
    return ev.get('ok') is True and ev['bytes'] == length and ev['sha256'] == digest


def workload_failure(j, step, check):
    errors = [e for e in j.get('Events') or [] if e.get('Error')]
    if len(errors) != 1:
        return None
    e = errors[0]
    if (e.get('Phase') == 'workload' and e.get('Action') == 'result'
            and e.get('StepID') == step and e.get('Check') == check
            and e['Error'] == j['Error'].partition(': ')[2]):
        return e
    return None


def stopped_lookup(j, key, check, error):
    # Bind the errno to the failing actor and operation. A second client's
    # Lookup failures during the same restart are not evidence for this EIO.
    signatures = {
        'CONSISTENCY-012': ('s03', 'fault_mds_restart_during_unlink_response_idempotency', 'fs1',
                            r'RuntimeError: iteration \d+ during unlink: errno=5'),
        'CONSISTENCY-013': ('s03', 'fault_mds_restart_during_create_rename_response_idempotency', 'fs1',
                            r'RuntimeError: iteration \d+ during verify create: errno=5'),
        'EXTERNAL-CHAOS-010': ('s03', 'chaos_run_during_dfs', 'fs1',
                               r'RuntimeError: publish iteration=\d+, errno=5, path=current\.bin\.pending'),
        'MDS-003': ('s04', 'fault_mds_restart_during_rename_overwrite_atomicity', 'fs2', None),
        'MDS-004': ('s03', 'fault_mds_restart_during_large_dir_readdir_stat', 'fs2',
                    r'RuntimeError: large directory stat entry=\d+ errno=5'),
    }
    if key not in signatures:
        return False
    step, operation, role, signature = signatures[key]
    if check != step + '-' + operation.replace('_', '-') or not workload_failure(j, step, check):
        return False
    worker = 'dfs_rename_atomicity' if key == 'EXTERNAL-CHAOS-010' else operation
    prefix = f'{step} {operation}: {role} {worker}: '
    if key == 'MDS-003':
        run = j.get('OwnerRunID')
        if not run:
            return False
        # workflow_host limits str(exc) to 200 characters for ordinary OSErrors.
        path = f'/tmp/dingofs-{run}/mount/go-auto-fault-{run}/dfs_scenarios/{operation}/rename/target.bin'
        message = f"[Errno 5] Input/output error: '{path}'"
        if error not in (prefix + 'OSError: ' + message, prefix + 'OSError: ' + message[:200]):
            return False
    elif not re.fullmatch(re.escape(prefix) + signature, error):
        return False
    for record in j.get('Recovery') or []:
        if record.get('Role') != role or record.get('Operation') != 'freeze':
            continue
        logs = (record.get('Evidence') or {}).get('diagnostics') or {}
        for name, entries in logs.items():
            if (name.startswith('access_') and entries and entries[-1] == 'lookup Internal (errno:10029)'
                    and all('Internal' not in s or s == 'lookup Internal (errno:10029)' for s in entries)):
                return True
    return False


def stopped_writeslice(j, check, directory):
    # A successful write followed by close EIO is ambiguous without the
    # managed writer's run-scoped, inode-correlated RPC and FUSE evidence.
    if (directory is None or check != 'cross-client' or j['Plan'].get('Workflow')
            or j['Plan'].get('Scene') != 'metadata_rolling_mds_restart'
            or not re.fullmatch(r'fault workload: race \d+: input/output error', j['Error'])
            or not workload_failure(j, 'workload-fault', check)
            or j['Group'].get('Errors') or not j.get('OwnerRunID')
            or directory.name != j['OwnerRunID']):
        return False
    results = [(e.get('Phase'), e.get('Error')) for e in j['Events'] if e.get('Action') == 'result']
    if results[-2:] != [('recover', ''), ('cleanup', '')]:
        return False
    writer = j.get('Writer') or []
    if len(writer) < 2 or writer[-1].get('Op') != 'close':
        return False
    w = writer[-2]
    if (w.get('Op') != 'write' or w.get('final') is not True or w.get('Unknown') is not False
            or w.get('Error') or w.get('Result') != {'Bytes': 4096, 'Errno': 5}
            or w.get('path') not in ('x', 'y', 't') or (writer[-1].get('Result') or {}).get('Errno') != 0
            or writer[-1].get('Error') or writer[-1].get('Unknown')):
        return False
    file = directory/'sample-client1.json'
    try:
        if file.is_symlink() or not file.is_file() or file.stat().st_size > 65536:
            return False
        sample = json.loads(file.read_bytes())
        proof = sample['stopped_writeslice']
        clock = w['timing']['helper']
        times = [proof[k] for k in ('write_ms', 'rpc_ms', 'flush_ms')]
        return (sample['state'] == 'OK' and proof['run'] == j['OwnerRunID']
                and type(proof['slot']) is int and proof['slot'] == 'xyt'.index(w['path'])
                and clock['operation_executed'] is True
                and all(type(t) is int for t in times)
                and clock['operation_started_unix_nano'] // 1000000 <= times[0] <= times[1] <= times[2]
                <= clock['operation_completed_unix_nano'] // 1000000)
    except (OSError, ValueError, KeyError, TypeError):
        return False


# A known failure still fails the gate. Match the observation, not just the
# legacy expected_failure step (e.g. a read EIO is not a replayed rename).
def known_issue(j, directory=None):
    plan = j['Plan']
    if (plan.get('Environment') != 'env_79_dingofs' or j.get('Status') != 'failed'
            or not plan['ID'].startswith('TC-FAULT-')
            or not j.get('FinishedAt') or not j.get('Error')):
        return None
    key = plan['ID'].removeprefix('TC-FAULT-')
    failed = [c['Key'] for c in j.get('Checks') or [] if c.get('Passed') is False]
    lines = j['Error'].splitlines()
    if (len(failed) != 1 or any(r.get('Error') for r in j.get('Recovery') or [])
            or sum(bool(e.get('Error')) for e in j.get('Events') or []) > 1
            or any(not re.fullmatch(r'fs[12] \w+ remote execution: context canceled \((?:signal: killed|context canceled)\)', line)
                   for line in lines[1:])):
        return None
    error = lines[0]
    check = failed[0]
    if plan.get('Workflow'):
        if not j.get('WorkflowReleased') or not error.startswith(check.split('-')[0] + ' '):
            return None
    elif (j.get('Group') or {}).get('State') != 'Closed':
        return None

    def completed(scene):
        actions = j.get('Actions') or []
        return (len(actions) == 1 and actions[0].get('Scene') == scene
                and actions[0].get('Status') == 'completed')

    def diagnostics():
        for record in j.get('Recovery') or []:
            if record['Operation'] == 'freeze':
                for entries in record.get('Evidence', {}).get('diagnostics', {}).values():
                    yield from entries

    if verified_truncate_zero_tail(j, key, check, error):
        return 'YFXM31-45443', 'MDS · 跨客户端截断后读取到超出新文件长度的零字节，恢复后两端复读正确'
    if (key == 'MDS-002' and plan.get('Workflow') and completed('targeted_mds_restart')
            and check == 's08-dfs-rename-unlink-race-consistency'
            and not j.get('HoldReason') and workload_failure(j, 's08', check)
            and any(c['Key'] == 's05-wait-mds-available' and c['Passed'] for c in j['Checks'])
            and re.fullmatch(r's08 dfs_rename_unlink_race_consistency: fs[12] dfs_rename_unlink_race_consistency: '
                             r"RuntimeError: rename-unlink round=\d+ winners=\['fs1', 'fs2'\] src=False dest=True", error)):
        return 'YFXM31-45444', 'MDS · 同一源文件并发 rename 和 unlink 均成功，源消失且目标存在'
    if key == 'INTEGRITY-013' and not j.get('HoldReason') and stopped_writeslice(j, check, directory):
        return 'YFXM31-45445', 'MDS · 关联写路径，WriteSlice 停服拒绝后 Flush 返回 10029，关闭文件收到 EIO'
    scene = 'metadata_rolling_mds_restart' if key == 'EXTERNAL-CHAOS-010' else 'targeted_mds_restart'
    if plan.get('Workflow') and not j.get('HoldReason') and completed(scene) and stopped_lookup(j, key, check, error):
        return 'YFXM31-45445', 'MDS · 重启期间失败客户端 Lookup 返回 ESERVICE_STOPPED（10029），应用收到 EIO'
    if key == 'BACKEND-FAULT-01' or key in {f'INTEGRITY-{i:03}' for i in range(5, 10)}:
        if key == 'BACKEND-FAULT-01':
            if (check != 's07-s3-io-verify-error-or-valid-data' or
                    error != 's07 s3_io_verify_error_or_valid_data: silent corruption: GET returned 16777216/16777216 bytes with mismatched digest'):
                return None
        elif check != 'cross-client' or not plan.get('Scene', '').startswith('s3_get_corrupt_'):
            return None
        if verified_read_recovery(j):
            return 'YFXM31-45258', 'S3 GET 成功返回等长错误内容，恢复后复读正确'
    if key in ('EXTERNAL-CHAOS-011', 'EXTERNAL-CHAOS-012', 'EXTERNAL-CHAOS-041', 'EXTERNAL-CHAOS-042'):
        role = 'coordinator' if key.endswith(('011', '041')) else 'store'
        if (not completed('metadata_rolling_' + role + '_restart') or not check.endswith('-chaos-run-during-dfs')
                or not any('Reached timeout=' in entry for entry in diagnostics())):
            return None
        if (check == 's03-chaos-run-during-dfs' and plan.get('Workflow')
                and coordinator_create_replay(key, error, j['Recovery'])):
            return 'YFXM31-45250', 'Coordinator 滚动重启期间写端 RPC 超时，创建返回 EEXIST 并留下空文件'
        if key.endswith(('011', '012')) and 'fs1 dfs_rename_atomicity:' in error:
            legacy = (re.search(r'publish iteration=\d+, errno=2, path=current\.bin\.pending$', error)
                      and 'rename NotExist (errno:10003)' in diagnostics())
            if legacy or 'stage=rename errno=2 ' in error:
                return 'YFXM31-45250', '滚动重启期间 RPC 超时，发布 rename 返回 ENOENT'
        if key == 'EXTERNAL-CHAOS-042' and 'fs1 dfs_small_file_storm:' in error:
            legacy = 'FileExistsError: [Errno 17]' in error and re.search(r"/restored/small-\d+'$", error)
            if legacy or 'dir=restored stage=open_exclusive errno=17 ' in error:
                return 'YFXM31-45250', 'Store 滚动重启期间 RPC 超时，归档恢复创建返回 EEXIST'

    return None


def members(record):
    cache=(record.get('Inspection') or {}).get('Cache') or {}
    return sorted((m['id'],m['endpoint'],m['state'],m['weight'],m.get('locked'),m.get('group_name'))
                  for m in cache.get('members',[]))


def baseline_members():
    files=list(INITIAL.glob('*/fault.json'))
    require(len(files)==1,'Missing initial baseline')
    data=json.loads(files[0].read_text())
    original=members(data)
    require(data['Status']=='passed' and data['Plan']['ID']=='env79-baseline'
            and len({m[0] for m in original})==3 and len(original)==3,'Invalid initial baseline')
    return original


def execute(key):
    row = results[key]
    progress = FaultProgress(key, catalog[key], E)
    if SITE:
        progress.diagnostics = CaseLogs(SITE, progress)
    try:
        ok = execute_case(key, progress)
    except (Exception, SystemExit, KeyboardInterrupt):
        if progress.began is not None:
            progress.finish(row, interrupted=True)
        raise
    progress.finish(row)
    return ok


def execute_case(key,progress):
    row=results[key]
    dest=OUT/key
    dest.mkdir(parents=True,exist_ok=False)
    row.update(result='RUNNING',start=now().isoformat(timespec='seconds'))
    save()
    progress.begin(row, catalog[key], position(key, results))
    flags=['--allow-external-fault']
    if catalog[key]['HighRisk']:
        flags.append('--allow-high-risk')
    with progress.follow(dest):
        if CAMPAIGN:
            CAMPAIGN.claim(key, catalog[key])
        rc=run('run','--case',key,'--output',dest,*flags,log=dest/'runner.log')
    row.update(exit_code=rc,end=now().isoformat(timespec='seconds'))
    files=list(dest.glob('*/fault.json'))
    if len(files)!=1:
        row.update(result='BLOCKED',note='missing or ambiguous fault journal')
        save()
        clean()
        raise SystemExit('No unique journal: '+key)
    file=files[0]
    j=json.loads(file.read_text())
    plan=j['Plan']
    require(plan['ID']==key and plan['Environment']==ENV_ID and file.parent.name==j['OwnerRunID']
            and plan['ContractDigest']==catalog[key]['ContractDigest'],'Evidence mismatch')
    released=j.get('WorkflowReleased') if plan.get('Workflow') else (j.get('Group') or {}).get('State')=='Closed'
    checks=j.get('Checks') or []
    expected=[k for step in plan['Steps'] for k in step['checks']]
    valid=bool(expected and [c['Key'] for c in checks]==expected and all(c['Passed'] for c in checks))
    acts=j.get('Actions') or []
    ok=rc==0 and released and valid and j.get('FinishedAt') and j['Status']=='passed' and not j.get('Error')
    hold=j.get('HoldReason') or ''
    message=(j.get('Error') or '').lower()
    if any(read['ExpectedSize'] != read['Size'] or read['ExpectedSHA256'] != read['SHA256']
           for read in j.get('Reads') or []):
        hold='read verification failed'
    if any(term in message for term in ('silent corruption','checksum mismatch','wrong content or length','torn ','data corruption')):
        hold='data integrity requires review'
    stage=bool(hold == STAGE_HOLD or j.get('StageArchiveSHA256') or 'stagebacklog:' in message
               or any(r.get('Operation') == 'archive_stage' for r in j.get('Recovery') or []))
    if stage and not hold:
        hold='missing stage recovery record'
    archived=bool(stage and hold == STAGE_HOLD and released and verified_stage_recovery(j,file))
    reviewed=bool(not stage and hold and released and verified_read_recovery(j))
    ok=bool(ok and not hold)
    failed=','.join(c['Key'] for c in checks if not c['Passed'])
    recovery='RELEASED' if released else 'UNCONFIRMED'
    if released and (j.get('RaceRecovery') or {}).get('Verified'):
        recovery='RACE_VERIFIED'
    if stage:
        recovery='STAGE_ARCHIVED' if archived else 'UNCONFIRMED'
    elif reviewed:
        recovery='READ_VERIFIED'
    elif released and (j.get('ProbeIdentity') or {}).get('absent'):
        recovery='EMPTY_CREATE_CLEANED'
    row.update(result='VERIFYING' if ok else 'FAIL',run_id=j['OwnerRunID'],checks=len(checks),
               passed_checks=sum(bool(c['Passed']) for c in checks),released=bool(released),
               actions=len(acts),execution=j.get('ExecutionID',''),journal=str(file),
               note=('暂存块未清零，64 MiB 本地数据已归档，后端持久化未验证' if archived else
                     hold or ('' if ok else 'see private fault.json and runner.log')),
               failed_checks=failed,recovery=recovery, health='UNKNOWN',
               timeout=any(t in message for t in ('deadline exceeded','timeouterror','stagebacklog:')))
    save()
    progress.section('环境核验')
    progress.emit(f'[HEALTH] 执行器结束  回收 {recovery}  开始检查环境残留')
    clean(row)
    require((not hold or reviewed or archived) and released,'Recovery or integrity review required: '+key)
    if not ok:
        # An independent run checks the three cache identities, MDS, storage
        # and a two-client write/read/re-read before allowing further dispatch.
        row.update(health='CHECKING')
        save()
        output=dest/'health'
        progress.emit('开始无注入双客户端恢复基线检查')
        rc=run('baseline','--output',output,log=dest/'health.log')
        files=list(output.glob('*/fault.json'))
        verified=False
        if not rc and len(files)==1:
            baseline=json.loads(files[0].read_text())
            original=baseline_members()
            verified=(baseline['Status']=='passed' and baseline['Plan']['ID']=='env79-baseline'
                      and members(baseline)==original and (not members(j) or members(j)==original))
        row.update(health='HEALTHY' if verified else 'FAILED')
        progress.emit('恢复基线检查' + ('通过' if verified else '失败'))
        save()
        require(verified,'Recovery baseline failed: '+key)
        clean(row)
        match = known_issue(j, file.parent)
        if match:
            issue, detail = match
            row.update(result='KNOWN_BUG', known_issue=issue, note=issue+' · '+detail)
    else:
        row.update(result='PASS',health='CLEAN')
    save()
    return bool(ok)

def finish_interrupted():
    """Jenkins finally may run after the controller died. Never infer release."""
    global results
    action = E/'action.txt'
    if action.exists() and action.read_text().strip() == 'PLAN':
        return
    path=E/'results.json'
    if not path.exists():
        return
    results={r['case']:r for r in json.loads(path.read_text())}
    changed=False
    last_started = None
    for row in results.values():
        if row.get('start') or row['result'] in ('RUNNING','VERIFYING') or row.get('health')=='CHECKING':
            last_started = row
        if row['result'] in ('RUNNING','VERIFYING') or row.get('health')=='CHECKING':
            row.update(result='FAIL',health='UNKNOWN',note='interrupted, verify pending state and resources')
            changed=True
        elif row['result']=='PLANNED':
            row.update(result='SKIPPED',note='dispatch stopped before case started')
            changed=True
    if changed:
        save()
    # Serial dispatch means only the last started case can have an open log.
    if last_started is not None:
        row = last_started
        key = row['case']
        if Path(key).name == key:
            progress = FaultProgress(key, None, E)
            # Local-only finalization. Never contact test nodes on interruption.
            if row.get('health') == 'UNKNOWN':
                try:
                    files = list((OUT/key).glob('*/fault.json'))
                    if len(files) == 1:
                        data = json.loads(files[0].read_bytes())
                        if data['OwnerRunID'] == files[0].parent.name and data['Plan']['ID'] == key:
                            case_logs = CaseLogs(Diagnostics.load(Path(CFG)), progress)
                            target = E/'diagnostics'/key/data['OwnerRunID']/'summary.json'
                            if not target.exists():
                                case_logs.observe(files[0].parent, data)
                                case_logs.finish(row, interrupted=True)
                except Exception:
                    print('[COLLECT] 中断诊断记录不可用', flush=True)
            progress.finalize_missing(row, position(key, results))
    if (E/'diagnostics').is_dir():
        save()
    campaign_progress(list(results.values()), final=True)


def configure(profile, action):
    global CFG, ENV_ID, PLAN_ONLY
    require(profile in {f.stem for f in INVENTORIES.glob('*.yaml')}, 'unknown fault environment')
    CFG = INVENTORIES / (profile + '.yaml')
    config = yaml.safe_load(CFG.read_text())
    ENV_ID = config.get('id')
    PLAN_ONLY = config.get('plan_only', False)
    require(ENV_ID and isinstance(PLAN_ONLY, bool), 'invalid fault environment')
    require(not PLAN_ONLY or action in ('PLAN', 'FINALIZE'), 'plan-only environment')


def checked_catalog(raw, matrix, all_ids):
    by_id = {row['ID']: row for row in matrix}
    require(set(by_id) == set(all_ids) and len(matrix) == len(by_id) == len(all_ids),
            'catalog drift')
    require(all(p['Environment'] == ENV_ID and p['PlanOnly'] == PLAN_ONLY for p in matrix),
            'wrong environment matrix')
    expected = {key: by_id[key] for key in all_ids if by_id[key]['Applicable']}
    catalog = {p['ID']: p for p in raw}
    require(list(catalog) == list(expected) and len(raw) == len(catalog), 'plan drift')
    for key, p in catalog.items():
        require(p['Environment'] == ENV_ID and p.get('PlanOnly', False) == PLAN_ONLY,
                'wrong target')
        require(p.get('Blocked') == expected[key].get('Blocked'), 'blocked list drift')
    return catalog


def select_cases(selected, catalog, level, target):
    eligible = [key for key in selected if key in catalog
                and (level == 'all' or level == catalog[key]['RunLevel'])]
    keys = [key.strip() for key in target.split(',')] if target.strip() else eligible
    require(len(keys) == len(set(keys)), 'duplicate case selection')
    require(all(key in selected for key in keys), 'unknown case or suite mismatch')
    keys = [key for key in keys if key in catalog]
    require(keys, 'no applicable cases for this environment and level')
    require(all(key in eligible for key in keys), 'unknown case or suite/level mismatch')
    return sorted(keys, key=lambda key: key == FULL_STOP)


def dispatch(todo, shared, cutoff):
    for pos,key in enumerate(todo,1):
        workspace = Path(os.environ.get('ENV79_WORKSPACE', '.'))
        if ((shared/'env79.stop').exists() or (E/'STOP').exists() or
                (workspace/'evidence/STOP').exists() or now()>=cutoff):
            print('[调度] STOP | 收到停止请求或已超出调度时间窗口', flush=True)
            raise SystemExit('stop requested or dispatch window ended')
        try:
            clean()
        except (Exception, SystemExit, KeyboardInterrupt):
            print('[调度] STOP | 派发前环境检查未通过', flush=True)
            raise
        if pos > 1:
            print(f'[调度] CONTINUE | 环境检查通过，派发 {key}', flush=True)
        try:
            passed=execute(key)
        except (Exception,SystemExit,KeyboardInterrupt):
            row=results[key]
            if row['result'] in ('RUNNING','VERIFYING','PASS'):
                row.update(result='FAIL',note='execution or status verification interrupted',health='UNKNOWN')
                save()
            raise
        campaign_progress(list(results.values()))
        if not passed and os.environ['STOP_ON_FAILURE']=='true':
            print('[调度] STOP | 已启用失败即停止', flush=True)
            raise SystemExit('Gate failed: '+key)
    require(all(results[k]['result']=='PASS' for k in todo),'Fault test failures')


if __name__=='__main__':
    os.umask(0o077)
    action=sys.argv[1]
    if action=='FINALIZE':
        # Keep interruption handling available even if the checkout is gone.
        identity = E/'environment.txt'
        ENV_ID = identity.read_text().strip() if identity.exists() else 'unknown'
        finish_interrupted()
        sys.exit(0)
    require(action in ('PLAN','PRECHECK','RUN'),'invalid action')
    configure(os.environ.get('FAULT_ENVIRONMENT', DEFAULT_PROFILE), action)
    suite=os.environ['SUITE']
    require(suite in {x.stem for x in SUITES.glob('*.yaml')},'unknown suite')
    matrix=run('matrix')
    raw=run('plan','--suite',SUITES/'all.yaml')
    catalog=checked_catalog(raw, matrix, yaml.safe_load((SUITES/'all.yaml').read_text())['cases'])
    (E/'environment.txt').write_text(ENV_ID)
    (E/'action.txt').write_text(action)
    manifest=yaml.safe_load((SUITES/(suite+'.yaml')).read_text())
    require(manifest['environment'] in ('any', ENV_ID), 'suite requires another environment')
    selected=manifest['cases']
    require(len(selected)==len(set(selected)) and set(selected).issubset({row['ID'] for row in matrix}),
            'unknown or duplicate suite case')
    target=os.environ.get('CASE_ID','').strip()
    level=os.environ['RUN_LEVEL']
    keys=select_cases(selected,catalog,level,target)
    require(keys and len(keys)==len(set(keys)),'empty or duplicate selection')
    previous=os.environ.get('RESUME_FROM','').strip()
    if BUILD:
        CAMPAIGN=Campaign(BUILD)
        keys=CAMPAIGN.select(catalog, keys, bool(target))
    if previous:
        require(CAMPAIGN is not None, 'resume requires a versioned campaign')
        (E/'resume.txt').write_text(previous)
    results={}
    for k in keys:
        p=catalog[k]
        require(p['Environment']==ENV_ID,'wrong target')
        reason=p.get('Blocked') or ''
        if action=='RUN' and not reason and p['HighRisk'] and os.environ['ALLOW_HIGH_RISK']!='true':
            reason='high risk not authorized'
        results[k]=dict(case=k,name=p['Name'],level=p['RunLevel'],result='BLOCKED' if reason else 'PLANNED',note=reason,
                        start='',end='',exit_code='',run_id='',released='',checks='',passed_checks='',actions='',failed_checks='',execution='',journal='',recovery='',health='',timeout='',known_issue='')
    save()
    if BUILD:
        policy=dict(suite=suite, level=level, high_risk=os.getenv('ALLOW_HIGH_RISK')=='true',
                    stop_on_failure=os.getenv('STOP_ON_FAILURE')=='true')
        write(E/'selection.json', dict(policy=policy, selected=keys, plans=effective_plans(catalog, keys)))
    if action=='PLAN':
        sys.exit(0)
    todo=[k for k in keys if results[k]['result']=='PLANNED']
    require(todo,'no runnable tests')
    OUT.mkdir(parents=True,exist_ok=True)
    shared=ROOT/'output/fault'
    shared.mkdir(parents=True,exist_ok=True)
    lock=(shared/'.env79-campaign.lock').open('a')
    fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
    clean()
    storage=[k for k in todo if (catalog[k].get('Reference') or {}).get('FilesystemProfile')=='s3_fault' or catalog[k]['Plan']=='config/plans/dingofs/s3_proxy_fault.yaml']
    if storage:
        code=run('precheck','--case',storage[0],log='storage-precheck.log')
        if code:
            clean()
            reason='unexpected MinIO upstream, unavailable proxy or existing rule'
            require(reason in Path('storage-precheck.log').read_text(),'MinIO precheck failed, verify site before continuing')
            for k in storage:
                results[k].update(result='BLOCKED',note=reason)
            save()
            print('MinIO control unavailable. Blocked',len(storage),'proxy-dependent cases',flush=True)
            todo=[k for k in todo if k not in storage]
            require(todo and (action=='PRECHECK' or os.environ['STOP_ON_FAILURE']=='false'),'storage precheck blocked')
    if action=='PRECHECK':
        flags=[a for k in todo for a in ('--case',k)]
        require(run('precheck',*flags,log='precheck.log')==0,'precheck failed')
        for k in todo:
            results[k]['result']='PRECHECK_OK'
        save()
        sys.exit(10 if len(todo)!=len(keys) else 0)
    cutoff=now()+dt.timedelta(hours=12)
    require(run('precheck','--case',todo[0],log='precheck.log')==0,'first precheck failed')
    require(run('baseline','--output','output/baseline',log='baseline.log')==0,'baseline failed')
    clean()
    print('双端基线通过',flush=True)
    baseline_members()
    try:
        SITE = Diagnostics.discover(Path(CFG))
    except Exception:
        print('[日志定位] 无法加载环境信息，继续执行测试', flush=True)
    if CAMPAIGN:
        CAMPAIGN.approve(catalog, todo)
        write(E/'approved.json', dict(policy=policy, approved=todo, plans=effective_plans(catalog, todo),
                                      blocked={k:r['note'] for k,r in results.items() if r['result']=='BLOCKED'}))
    dispatch(todo,shared,cutoff)
    if len(todo)!=len(keys):
        sys.exit(10)
