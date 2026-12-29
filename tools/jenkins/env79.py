"""Serial, owner-checked env79 Jenkins campaign. Runner owns injection and recovery."""
import collections, csv, datetime as dt, fcntl, json, os, subprocess, sys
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
CFG = 'configs/environments/dedicated/79-dingostore.yaml'
SUITES = Path('configs/specials/fault/suites')
EXCLUDE = {'TC-FAULT-BACKEND-FAULT-03', 'TC-FAULT-DUR-NODE-01'} | {'TC-FAULT-TIKV-FAULT-'+n for n in ('01','02','03','05')}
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
    ok=(s['Environment']=='env_79_dingofs' and not s['Pending'] and not s.get('SharedPending') and not s['Unresolved'])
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
    report=['# env79 异常测试', '', ' · '.join(f'{k} {v}' for k,v in stats.items()), '',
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
def verified_read_recovery(j):
    if j.get('Status') != 'failed' or not j.get('FinishedAt'):
        return False
    key = j['Plan']['ID']
    if j.get('ReadRecoveryVerified') and j.get('WorkflowReleased'):
        proofs = [r for r in j['Recovery'] if r['Operation']=='verify_recovered_read']
        if [r['Role'] for r in proofs] != ['fs1','fs2'] or any(r.get('Error') for r in j['Recovery']):
            return False
        a, b = [r['Evidence'] for r in proofs]
        return (a == b and a.get('inode') and a['bytes'] > 0 and
                a['sha256'] == a['expected'] and len(a['expected']) == 64 and
                all(act['Status']=='recovered' for act in j['Actions']))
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
    require(plan['ID']==key and plan['Environment']=='env_79_dingofs' and file.parent.name==j['OwnerRunID']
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
    reviewed=bool(hold and released and verified_read_recovery(j))
    ok=bool(ok and not hold)
    failed=','.join(c['Key'] for c in checks if not c['Passed'])
    recovery='RELEASED' if released else 'UNCONFIRMED'
    if released and (j.get('RaceRecovery') or {}).get('Verified'):
        recovery='RACE_VERIFIED'
    if reviewed:
        recovery='READ_VERIFIED'
    elif released and (j.get('ProbeIdentity') or {}).get('absent'):
        recovery='EMPTY_CREATE_CLEANED'
    row.update(result='VERIFYING' if ok else 'FAIL',run_id=j['OwnerRunID'],checks=len(checks),
               passed_checks=sum(bool(c['Passed']) for c in checks),released=bool(released),
               actions=len(acts),execution=j.get('ExecutionID',''),journal=str(file),
               note=hold or ('' if ok else 'see private fault.json and runner.log'),
               failed_checks=failed,recovery=recovery, health='UNKNOWN',
               timeout=any(t in message for t in ('deadline exceeded','timeouterror')))
    save()
    progress.section('环境核验')
    progress.emit(f'[HEALTH] 执行器结束  回收 {recovery}  开始检查环境残留')
    clean(row)
    require((not hold or reviewed) and released,'Recovery or integrity review required: '+key)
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
    else:
        row.update(result='PASS',health='CLEAN')
    save()
    return bool(ok)

def finish_interrupted():
    """Jenkins finally may run after the controller died. Never infer release."""
    global results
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


def select_cases(selected, catalog, level, target):
    eligible = [key for key in selected if level == 'all' or level == catalog[key]['RunLevel']]
    keys = [key.strip() for key in target.split(',')] if target.strip() else eligible
    require(len(keys) == len(set(keys)), 'duplicate case selection')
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
        finish_interrupted()
        sys.exit(0)
    require(action in ('PLAN','PRECHECK','RUN'),'invalid action')
    suite=os.environ['SUITE']
    require(suite in {x.stem for x in SUITES.glob('*.yaml')},'unknown suite')
    raw=run('plan','--suite',SUITES/'all.yaml')
    catalog={p['ID']:p for p in raw}
    require(list(catalog)==yaml.safe_load((SUITES/'all.yaml').read_text())['cases'] and len(raw)==len(catalog)==109,'catalog drift')
    require({k for k,p in catalog.items() if p.get('Blocked')}==EXCLUDE,'blocked list drift')
    selected=yaml.safe_load((SUITES/(suite+'.yaml')).read_text())['cases']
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
        require(p['Environment']=='env_79_dingofs','wrong target')
        reason=p.get('Blocked') or ''
        if not reason and p['HighRisk'] and os.environ['ALLOW_HIGH_RISK']!='true' and action=='RUN':
            reason='high risk not authorized'
        results[k]=dict(case=k,name=p['Name'],level=p['RunLevel'],result='BLOCKED' if reason else 'PLANNED',note=reason,
                        start='',end='',exit_code='',run_id='',released='',checks='',passed_checks='',actions='',failed_checks='',execution='',journal='',recovery='',health='',timeout='')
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
