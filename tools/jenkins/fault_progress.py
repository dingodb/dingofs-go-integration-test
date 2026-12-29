"""Read atomic fault.json snapshots without coupling injection or recovery to console I/O."""
import datetime as dt
import errno
import json
import re
import threading
import time
from contextlib import contextmanager

ZONE = dt.timezone(dt.timedelta(hours=8))
STAGES = {
    'chaos_precheck': '故障预检', 'chaos_inject': '故障注入', 'chaos_status': '故障状态检查',
    'chaos_recover': '故障恢复', 'chaos_run_during_dfs': '故障与业务并发',
    'chaos_inject_during_dfs': '故障与业务并发', 'chaos_metadata_operation_recovers': '故障期间业务恢复',
    'cleanup_dfs_scenario': '清理数据', 'stop_and_umount': '卸载', 'stop_and_umount_clients': '卸载',
}
RECOVERY = {'freeze': '停止接收新任务', 'drain': '等待在途操作结束',
            'verify_recovered_read': '恢复后读取核验', 'archive_stage': '归档并校验暂存数据',
            'cleanup': '回收客户端'}
CHAOS_OPS = {
    'workload': '并发业务',
    'task_precheck': '任务预检', 'task_inject': '注入任务', 'task_status': '查询故障状态',
    'task_recover': '恢复任务', 'task_run': '执行任务',
    'alias_check': '检查辅助 IP', 'watchdog_arm': '启用定时恢复',
    'alias_remove': '删除辅助 IP', 'alias_verify_absent': '确认辅助 IP 已删除',
    'alias_restore': '恢复辅助 IP', 'alias_rollback': '注入失败后回滚辅助 IP',
    'alias_verify_present': '确认辅助 IP 已恢复', 'watchdog_cancel': '取消定时恢复',
    'mds_precheck': '检查 MDS 清单及健康状态', 'instance_stop': '停止实例命令',
    'instance_start': '启动实例命令', 'instance_hold': '等待故障保持时间',
    'instance_restart': '重启实例命令', 'instance_health': '核验实例恢复 Up',
}
CHAOS_STATES = {
    'cancelled': '已取消',
    'start': '开始', 'ok': '完成', 'failed': '失败', 'unconfirmed': '未确认',
    'ready': '就绪', 'active': '已生效', 'inactive': '未生效', 'recovered': '已恢复',
}


def timestamp(value):
    # Go emits RFC3339Nano. Older Python versions require six fractional digits.
    value = value.replace('Z', '+00:00')
    value = re.sub(r'\.(\d+)', lambda m: '.' + m[1][:6].ljust(6, '0'), value)
    return dt.datetime.fromisoformat(value).astimezone(ZONE)


def public_text(value):
    # Only for descriptions and operation names from the selected plan.
    value = re.sub(r'\b(?:\d{1,3}\.){3}\d{1,3}\b', '[IP]', value)
    return ' '.join(''.join(c if c.isprintable() else ' ' for c in value).split())[:160]


class FaultProgress:
    def __init__(self, key, plan, evidence):
        self.key = key
        self.digest = plan['ContractDigest']
        self.environment = plan.get('Environment')
        steps = plan.get('Steps') or []
        self.steps = {s['id']: (i, s) for i, s in enumerate(steps, 1)}
        self.path = evidence / 'steps' / (key + '.log')
        self.started = {}
        self.seen = set()
        self.last = time.monotonic()
        self.changed = None
        self.offset = 0
        self.current = '等待执行记录'
        self.warned = False

    def emit(self, message, at=None):
        at = at or dt.datetime.now(ZONE)
        line = f'{at.isoformat(timespec="milliseconds")} [{self.key}] {message}'
        print(line, flush=True)
        self.last = time.monotonic()
        try:
            self.path.parent.mkdir(exist_ok=True)
            with self.path.open('a', encoding='utf-8') as stream:
                print(line, file=stream)
        except OSError:
            self.warn()

    def warn(self):
        if not self.warned:
            print(f'[{self.key}] 步骤日志不完整，请核对私有执行记录', flush=True)
            self.warned = True

    def tool_events(self, path):
        # Read complete records only. A live writer may still be appending.
        pending = []
        with path.open('rb') as f:
            f.seek(self.offset)
            while True:
                raw = f.readline()
                if not raw.endswith(b'\n'):
                    break
                self.offset = f.tell()
                try:
                    event = json.loads(raw)
                    label = CHAOS_OPS[event['operation']]
                    state = CHAOS_STATES[event['state']]
                    names = [event.get(k, '') for k in ('scene', 'task', 'target')]
                    if any(not re.fullmatch(r'[a-zA-Z0-9_.-]{0,100}', name) for name in names):
                        raise ValueError('invalid target')
                    target = public_text(' '.join(dict.fromkeys(names)))
                    source = 'BUSINESS' if event['operation'] == 'workload' else 'CHAOS'
                    detail = f'[{source}] {target} {label} {state}'
                    code = event.get('errno')
                    if source == 'BUSINESS' and type(code) is int and code in errno.errorcode:
                        detail += f' {errno.errorcode[code]}'
                    if event['state'] != 'start':
                        ms = event['elapsed_ms']
                        if type(ms) is not int or not 0 <= ms <= 86400000:
                            raise ValueError('invalid duration')
                        detail += f' {ms / 1000:.3f}s'
                    pending.append((timestamp(event['at']), 'tool', self.offset, detail))
                except (ValueError, KeyError, TypeError, AttributeError, OverflowError):
                    self.warn()
        return pending

    def update(self, journal, pending=None):
        # Steps and recovery records are append-only. Actions change in place.
        # Merge by their recorded times, including rapid transitions between polls.
        pending = pending or []
        def add(kind, index, when, data):
            if when and not when.startswith('0001-') and (kind, index) not in self.seen:
                pending.append((timestamp(when), kind, index, data))

        for i, event in enumerate(journal.get('Events') or []):
            add('step', i, event['At'], event)
        for i, action in enumerate(journal.get('Actions') or [], 1):
            once = action['Status'] in ('running', 'completed')
            scene = action['Scene']
            if not re.fullmatch(r'[a-zA-Z0-9_.-]{1,100}', scene):
                scene = '未标识场景'
            label = f'动作 {i} {scene}'
            add('start', i, action['StartedAt'], label + (' 启动故障任务' if once else ' 开始注入'))
            add('active', i, action.get('ActiveAt'), label + ' 已确认生效')
            add('recover', i, action.get('RecoveryStartedAt'), label + ' 开始恢复')
            if action['Status'] in ('completed', 'recovered'):
                add('end', i, action['FinishedAt'], label + (' 故障任务完成' if once else ' 已确认恢复'))
        for i, record in enumerate(journal.get('Recovery') or []):
            op = RECOVERY.get(record['Operation'])
            if op and record['Role'] in ('fs1', 'fs2', 'fs3'):
                state = '失败' if record.get('Error') else '完成'
                add('cleanup', i, record['At'], f"回收 {record['Role']} {op} {state}")
        for at, kind, index, data in sorted(pending, key=lambda x: x[0]):
            if kind == 'step':
                self.step(at, data)
            else:
                self.emit(data, at)
                if kind == 'cleanup':
                    self.current = '执行回收与环境核验'
            self.seen.add((kind, index))

    def step(self, at, event):
        sid = event['StepID']
        number, step = self.steps[sid]
        op = step['operation']
        stage = STAGES.get(op, op if not op.isascii() else '执行')
        title = f'{number:02d}/{len(self.steps):02d} {sid} {stage}'
        if op != stage:
            title += ' ' + op
        if event['Action'] == 'intent':
            self.started[sid] = at
            self.current = title
            self.emit(f'{title} 开始  {public_text(step.get("description", ""))}'.rstrip(), at)
        elif event['Action'] == 'result':
            start = self.started.pop(sid, None)
            elapsed = f' {(at-start).total_seconds():.3f}s' if start else ''
            failed = bool(event.get('Error'))
            status = '失败' if failed else '通过'
            checks = ','.join(step.get('checks', [])) if failed else ''
            detail = '  检查项 ' + public_text(checks) if checks else ''
            backlog = re.fullmatch(r'fs1 verify_local_disk_cache_status: StageBacklog: stage blocks not drained: \[(\d+), (\d+)\]',
                                   event.get('Error') or '')
            if backlog:
                detail += f'  暂存块未清零  data0={backlog[1]}  data1={backlog[2]}'
            self.emit(f'{title} {status}{elapsed}{detail}', at)
            self.current = '等待下一步或回收'
        else:
            self.warn()

    def poll(self, dest):
        try:
            files = list(dest.glob('*/fault.json'))
            if len(files) == 1:
                path = files[0]
                stat = path.stat()
                tool = path.parent / 'chaos-events.jsonl'
                size = tool.stat().st_size if tool.is_file() and not tool.is_symlink() else 0
                changed = (stat.st_ino, stat.st_mtime_ns, stat.st_size, size)
                if self.changed != changed:
                    journal = json.loads(path.read_bytes())
                    plan = journal['Plan']
                    if (plan['ID'] != self.key or plan['ContractDigest'] != self.digest
                            or plan.get('Environment') != self.environment
                            or journal['OwnerRunID'] != path.parent.name):
                        self.warn()
                        return
                    pending = self.tool_events(tool) if size > self.offset else []
                    self.update(journal, pending)
                    self.changed = changed
            if time.monotonic() - self.last >= 60:
                self.emit('仍在运行  ' + self.current)
        except (OSError, ValueError, KeyError, TypeError, AttributeError):
            # A bad snapshot cannot authorize or stop a fault. The campaign
            # independently validates the final journal and pending state.
            self.warn()

    @contextmanager
    def follow(self, dest):
        stop = threading.Event()
        def watch():
            while not stop.wait(.5):
                self.poll(dest)
        thread = threading.Thread(target=watch, daemon=True)
        thread.start()
        try:
            yield
        finally:
            stop.set()
            thread.join()
            self.poll(dest)
