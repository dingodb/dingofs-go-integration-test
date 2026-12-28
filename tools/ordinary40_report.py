"""Update only the measured section of the local weekend report, offline."""
from collections import Counter
import csv
from datetime import datetime
import json
from pathlib import Path
import re
import tempfile
import os

ROOT = Path(__file__).resolve().parents[1]
DOC = ROOT / "DingoFS-周末回归与耗时分析.md"
RUNS = ROOT / "output/weekend-20261225"


def read(path):
    return json.loads(path.read_bytes())


def text(value):
    # Only include short assertion values. Never copy raw logs, credentials or file data.
    s = str(value)
    if not re.fullmatch(r"[\w .,=:+%-]{1,70}", s) or re.search(r"password|secret|token|credential", s, re.I):
        return "见原报告"
    return s


def check_summary(c):
    if any("no tracked V1 block remained staged after V2 publication" in err for err in c.get("Errors") or []):
        return "V2 发布后未观察到仍在暂存的 V1 块，无法验证旧块回放"
    for phase in c.get("joint_phases") or []:
        if phase.get("status") == "FAIL" and phase.get("phase") == "read":
            delta = phase.get("read_delta") or {}
            obj = phase.get("object_delta") or {}
            return (f"远端读取 {text(delta.get('remote_bytes'))}，本地读取 {text(delta.get('local_bytes'))}，"
                    f"块读取 {text(obj.get('get_bytes'))} 字节")
    bad = next((x for x in c.get("Checks") or [] if x.get("Passed") is False), None)
    if bad:
        return f"{text(bad['Key'])} 期望 {text(bad.get('expected'))}，实际 {text(bad.get('actual'))}"
    obs = (c.get("observations") or [{}])[-1]
    seconds = obs.get("elapsed", 0) / 1e9
    if obs.get("phase") == "rename/old" and obs.get("exists") is True:
        return f"{seconds:.2f} 秒后旧路径仍存在，errno {text(obs.get('errno'))}"
    mismatches = obs.get("path_mismatches") or []
    if mismatches:
        counts = Counter(text(s.rsplit(":", 1)[-1]) for s in mismatches)
        return f"{seconds:.2f} 秒后路径差异 " + "，".join(f"{k} × {n}" for k,n in counts.items())
    return "需核对步骤日志与客户端证据"


def phase_time(folder, name):
    def ts(suffix):
        return datetime.fromisoformat((folder / (name + suffix)).read_text().strip())
    return (ts(".end") - ts(".start")).total_seconds()


def layout_name(folder, audit):
    if audit.get("overlap_isolated"):
        first = read(folder / "configs/runs/cto.yaml")["selections"][0]
        return "优化并优先启动缓存" if first["suite"] == "node-startup" else "优化"
    return "分组基线" if audit.get("layout") == "balanced" else "初始分组"


def group_observation(report):
    # Integrate the actual overlapping Group intervals. Queuing and the
    # outer command are intentionally excluded from this average.
    groups = report.get("Groups") or []
    if not groups:
        return None
    spans = [(g.get("execution_start_offset", 0), g.get("execution_end_offset", 0))
             for g in groups]
    if any(end <= start for start,end in spans):
        return None
    window = max(e for _,e in spans) - min(s for s,_ in spans)
    average = sum(e-s for s,e in spans) / window
    changes = Counter()
    for start, end in spans:
        changes[start] += 1
        changes[end] -= 1
    last = active = solo = 0
    for at, change in sorted(changes.items()):
        if active == 1:
            solo += at - last
        last, active = at, active + change
    slow = max(groups, key=lambda g:g["execution_end_offset"]-g.get("execution_start_offset",0))
    slow_seconds = (slow["execution_end_offset"] - slow.get("execution_start_offset",0))/1e9
    e = report["execution_efficiency"]
    overhead = (e["client_prepare_duration_ns"] + e["client_close_duration_ns"])/6e10
    name = report.get("run_label") or report["suite_name"]
    return (f"|{name}|{len(groups)}|{average:.2f}|{report.get('peak_group_jobs','—')}|{solo/6e10:.2f}|"
            f"{e['ready_mounts']} / {e['released_mounts']}|{e['tasks_after_first_in_client_session']}|"
            f"{overhead:.2f}|{re.sub(r'^[0-9a-f]{64}-','',slow['GroupID'])} · {slow_seconds:.1f} 秒|")


def summary(folder):
    plan = read(folder / "full.json")
    audit = read(folder / "dispatch.json")
    lines, problems, longest, timing = [], [], [], []
    total, ran, live = Counter(), 0, Counter()
    for name, indices in audit["phases"].items():
        n = sum(len(plan["batches"][j]["tasks"]) for j in indices)
        record = folder / (name + ".csv")
        if not record.is_file():
            state = "未启动"
            if (folder / (name + ".start")).exists():
                state = "已启动，待核对终态"
                if (folder / (name + ".end")).exists():
                    state = "已结束，汇总或回收待核验"
                    final = folder / (name + ".final")
                    if final.is_file() and read(final)["status"] == "quarantined":
                        state = "当时回收失败，整轮中断"
            lines.append(f"|{name}|{n}|—|—|{state}|")
            continue
        with record.open(encoding="utf-8-sig") as f:
            items = list(csv.DictReader(f))
        if len(items) != n:
            lines.append(f"|{name}|{n}|—|—|来源数量待核验|")
            continue
        counts = Counter(row["status"] for row in items)
        total.update(counts)
        executed = sum(row["executed"] == "True" for row in items)
        ran += executed
        result = "，".join(f"{s} {v}" for s, v in sorted(counts.items()))
        lines.append(f"|[{name}]({record.relative_to(ROOT)})|{n}|{executed}|{phase_time(folder,name)/60:.2f}|{result}|")
    for p in sorted(folder.glob("output/runs/*/progress.json")):
        progress = read(p)
        if not progress.get("report_written"):
            live.update(t.get("observed_status") or t["state"] for t in progress["tasks"])
        elif (p.parent / "report.json").is_file():
            row = group_observation(read(p.parent / "report.json"))
            if row:
                timing.append(row)
        for item in progress["tasks"]:
            if item.get("state") != "recorded" or not item.get("result"):
                continue
            found = p.parent / item["result"]
            if not found.is_file() or found.resolve().parent != p.parent.resolve():
                continue
            c = read(found)["case"]
            key = c["ID"] + " / " + item["environment_profile"]
            start = c.get("client_window_start") or item.get("started_at")
            end = c.get("client_window_end") or item.get("recorded_at")
            if start and end:
                dur = datetime.fromisoformat(end.replace("Z","+00:00")) - datetime.fromisoformat(start.replace("Z","+00:00"))
                longest.append((dur.total_seconds(), key))
            if c["Status"] != "PASS":
                step = next((x["id"] for x in c.get("step_executions") or []
                             if x.get("status") in ("FAIL","ERROR","INCONCLUSIVE","TIMEOUT")), "待核验")
                problems.append(f"- [{key}]({found.relative_to(ROOT)}) · {c['Status']} · {step} · {check_summary(c)}")
    layout = layout_name(folder, audit)
    head = [f"### {folder.relative_to(RUNS)} · {layout}", ""]
    if (folder / "finished.json").is_file():
        done = read(folder / "finished.json")
        seconds = done["seconds"]
        head += [f"端到端 {seconds/60:.2f} 分钟，阶段记录合计 {total.total()} 项，执行标记 {ran} 项，通过 {total['PASS']} 项。需对照失败步骤和回收证据判定是否可比。",""]
    elif any(read(f)["status"] == "quarantined" for f in folder.glob("*.final")):
        head += ["该轮已中断，不能用于整轮计时验收。", ""]
    else:
        head += ["尚无完整轮次结论。下表仅统计已核对的阶段。",""]
        if live:
            head += ["未生成终态报告的任务进度为 " + "，".join(f"{k} {n}" for k,n in sorted(live.items())) + "。", ""]
    head += ["| 阶段 | 计划 | 执行标记 | 分钟 | 结果 |","|---|---:|---:|---:|---|"]
    if timing:
        lines += ["", "已完成 Run 的 Group 平均并发按首组启动至末组结束的区间计算，包含准备和回收。"
                  "复用任务指同一客户端会话内首项之后的任务。准备和回收为各会话累计工时，存在重叠。", "",
                  "| Run | 组数 | 平均并发 | 峰值 | 仅一组运行的分钟数 | 挂载 / 释放 | 复用任务 | 准备和回收累计分钟 | 最长 Group |",
                  "|---|---:|---:|---:|---:|---:|---:|---:|---|", *timing]
    if longest:
        lines += ["", "已记录的用例中耗时最长的五项如下。并行窗口重叠，不能相加。",""]
        lines += [f"- {k} · {v:.1f} 秒" for v,k in sorted(longest,reverse=True)[:5]]
    if problems:
        lines += ["","**异常首个步骤**（过程记录，最终结果以各阶段报告为准）","",*problems]
    return head + lines + [""]


def compare(folders):
    finished = [p for p in folders if (p/"finished.json").is_file()]
    if len(finished) < 2:
        return []
    by_source = {}
    rows = ["### 同一来源跨轮核对", "", "| 轮次 | 分组 | 分钟 | 距 120 分钟 | 已登记 | 执行标记 | 通过 |",
            "|---|---|---:|---:|---:|---:|---:|"]
    for folder in finished:
        audit = read(folder/"dispatch.json")
        records = {}
        for name in audit["phases"]:
            with (folder/(name+".csv")).open(encoding="utf-8-sig") as f:
                for entry in csv.DictReader(f):
                    key = tuple(entry[k] for k in ("source","suite","group","profile","case","scenario"))
                    if key in records:
                        raise ValueError("duplicate source")
                    records[key] = (entry["status"], entry["executed"])
        if by_source and records.keys() != next(iter(by_source.values())).keys():
            return ["轮次来源不同，需核验后才能比较。", ""]
        by_source[str(folder.relative_to(RUNS)) if folder.is_relative_to(RUNS) else folder.name] = records
        minutes = read(folder/"finished.json")["seconds"]/60
        ran = sum(r[1] == "True" for r in records.values())
        passed = sum(r[0] == "PASS" for r in records.values())
        label = layout_name(folder, audit)
        rows.append(f"|{folder.name}|{label}|{minutes:.2f}|{minutes-120:+.2f}|{len(records)}|{ran}|{passed}|")
    rows += ["", "下表仅列出至少一轮未通过的来源。负时间差表示用时短于目标，仍需结合未执行项和失败步骤判读。", "",
             "| Case | Profile | 套件及来源 |" + "|".join(by_source) + "|", "|---|---|---|" + "---|"*len(by_source)]
    for key in sorted(next(iter(by_source.values()))):
        statuses = [records[key][0] for records in by_source.values()]
        if set(statuses) != {"PASS"}:
            rows.append(f"|{key[4]}|{key[3]}|{key[1]} · {key[0]}|" + "|".join(statuses) + "|")
    return rows + [""]


def main():
    folders = [p for parent in (RUNS/"monday", RUNS)
               for p in sorted(parent.glob("round-*")) if (p/"start").is_file()]
    sections = [summary(p) for p in folders]
    if not sections:
        return
    lines = [f"统计时间为 {datetime.now().astimezone().isoformat(timespec='seconds')}。",""]
    lines.extend(compare(folders))
    for rows in sections:
        lines.extend(rows)
    for controls in (RUNS/"monday/reader-controls/finished.json", RUNS/"reader-controls/finished.json"):
        if not controls.is_file():
            continue
        lines += ["### 串行读端对照", "", "独立于两轮普通回归计时。详见[实测记录](" +
                  str(controls.relative_to(ROOT)) + ")。", "", "| Case | Profile | 结果 |", "|---|---|---|"]
        for row in read(controls)["results"]:
            lines.append(f"|{row['case']}|{row['profile']}|{row['status']}|")
        lines.append("")
    a, b = "<!-- results-start -->", "<!-- results-end -->"
    original = DOC.read_text()
    before, rest = original.split(a)
    _, after = rest.split(b)
    with tempfile.NamedTemporaryFile(dir=DOC.parent, mode="w", delete=False) as f:
        f.write(before+a+"\n"+"\n".join(lines)+"\n"+b+after)
    if DOC.read_text() != original:
        Path(f.name).unlink()
        raise RuntimeError("document changed during review")
    os.replace(f.name, DOC)


if __name__ == "__main__":
    main()
