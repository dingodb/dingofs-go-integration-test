"""Serial, owner-checked env79 Jenkins campaign. Runner owns injection and recovery."""
import collections, csv, datetime as dt, fcntl, json, os, subprocess, sys
from pathlib import Path
import yaml

E = Path('evidence')
OUT = Path('output/fault')
ROOT = Path(os.environ['SRC'])
CFG = 'configs/environments/dedicated/79-dingostore.yaml'
SUITES = Path('configs/specials/fault/suites')
EXCLUDE = {'TC-FAULT-BACKEND-FAULT-03', 'TC-FAULT-DUR-NODE-01'} | {'TC-FAULT-TIKV-FAULT-'+n for n in ('01','02','03','05')}
ZONE = dt.timezone(dt.timedelta(hours=8))
def now():
    return dt.datetime.now(ZONE)
def require(ok, why):
    if not ok:
        raise SystemExit(why)
def run(action, *args, log=None):
    cmd = ['bin/runner','fault',action,'--environment',CFG]
    if action in ('plan','precheck','run'):
        cmd.append('--workflow-go')
    result = subprocess.run(cmd+list(map(str,args)),capture_output=True,text=True)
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
        row.update(result='FAIL',health='DIRTY',note=(row.get('note') or '')+'; pending cleanup or unresolved fault')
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
    print(now().isoformat(timespec='seconds'),stats,flush=True)
def execute(key):
    row=results[key]
    dest=OUT/key
    dest.mkdir(parents=True,exist_ok=False)
    row.update(result='RUNNING',start=now().isoformat(timespec='seconds'))
    save()
    flags=['--allow-external-fault']
    if catalog[key]['HighRisk']:
        flags.append('--allow-high-risk')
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
    ok=bool(ok and not hold)
    row.update(result='VERIFYING' if ok else 'FAIL',run_id=j['OwnerRunID'],checks=len(checks),
               passed_checks=sum(bool(c['Passed']) for c in checks),released=bool(released),
               actions=len(acts),execution=j.get('ExecutionID',''),journal=str(file),
               note=hold or ('' if ok else 'see private fault.json and runner.log'),
               recovery='RELEASED' if released else 'UNCONFIRMED', health='UNKNOWN',
               timeout=any(t in message for t in ('deadline exceeded','timeouterror')))
    save()
    clean(row)
    require(not hold and released,'Recovery or integrity review required: '+key)
    if not ok:
        # An independent run checks the three cache identities, MDS, storage
        # and a two-client write/read/re-read before allowing further dispatch.
        row.update(health='CHECKING')
        save()
        output=dest/'health'
        rc=run('baseline','--output',output,log=dest/'health.log')
        files=list(output.glob('*/fault.json'))
        verified=False
        if not rc and len(files)==1:
            baseline=json.loads(files[0].read_text())
            def members(record):
                cache=(record.get('Inspection') or {}).get('Cache') or {}
                return sorted((m['id'],m['endpoint'],m['state'],m['weight']) for m in cache.get('members',[]))
            original=members(j)
            verified=(baseline['Status']=='passed' and baseline['Plan']['ID']=='env79-baseline'
                      and len(members(baseline))==3 and (not original or original==members(baseline)))
        row.update(health='HEALTHY' if verified else 'FAILED')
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
    for row in results.values():
        if row['result'] in ('RUNNING','VERIFYING') or row.get('health')=='CHECKING':
            row.update(result='FAIL',health='UNKNOWN',note='interrupted, verify pending state and resources')
            changed=True
    if changed:
        save()


def select_cases(selected, catalog, level, target):
    eligible = [key for key in selected if level == 'all' or level == catalog[key]['RunLevel']]
    if not target.strip():
        return eligible
    keys = [key.strip() for key in target.split(',')]
    require(len(keys) == len(set(keys)), 'duplicate case selection')
    require(all(key in eligible for key in keys), 'unknown case or suite/level mismatch')
    return keys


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
    if previous:
        for number in previous.split(','):
            require(number.isascii() and number.isdigit() and 5<=int(number)<int(os.environ['BUILD_NUMBER']),'bad build ID')
            prior=Path('../build-'+number+'/evidence')
            require((E/'revision.txt').read_text().splitlines()[:2]==(prior/'revision.txt').read_text().splitlines()[:2],'source mismatch')
            attempted={r['case'] for r in json.loads((prior/'results.json').read_text()) if r['start']}
            # #6 failed while opening MinIO control, before creation of a run.
            if number=='6':
                k='TC-FAULT-BACKEND-FAULT-01'
                dest=prior.parent/'output/fault'/k
                if (dest/'runner.log').read_text().strip()=='expected pinned SSH identity and known hosts for MinIO fault control' and list(dest.iterdir())==[dest/'runner.log']:
                    attempted.discard(k)
            keys=[k for k in keys if k not in attempted]
        require(keys,'nothing remaining')
        (E/'resume.txt').write_text(previous)
    results={}
    for k in keys:
        p=catalog[k]
        require(p['Environment']=='env_79_dingofs','wrong target')
        reason=p.get('Blocked') or ''
        if not reason and p['HighRisk'] and os.environ['ALLOW_HIGH_RISK']!='true' and action=='RUN':
            reason='high risk not authorized'
        results[k]=dict(case=k,name=p['Name'],level=p['RunLevel'],result='BLOCKED' if reason else 'PLANNED',note=reason,
                        start='',end='',exit_code='',run_id='',released='',checks='',passed_checks='',actions='',execution='',journal='',recovery='',health='',timeout='')
    save()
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
    for pos,key in enumerate(todo,1):
        if (shared/'env79.stop').exists() or (E/'STOP').exists() or now()>=cutoff:
            raise SystemExit('stop requested or dispatch window ended')
        clean()
        print(pos,'/',len(todo),key,flush=True)
        try:
            passed=execute(key)
        except (Exception,SystemExit,KeyboardInterrupt):
            row=results[key]
            if row['result'] in ('RUNNING','VERIFYING','PASS'):
                row.update(result='FAIL',note='execution or status verification interrupted',health='UNKNOWN')
                save()
            raise
        if not passed and (os.environ['STOP_ON_FAILURE']=='true' or (pos==1 and not previous)):
            raise SystemExit('Gate failed: '+key)
    require(all(results[k]['result']=='PASS' for k in todo),'Fault test failures')
    if len(todo)!=len(keys):
        sys.exit(10)
