# 元数据故障选测与持续写入崩溃一致性缺口

2026-12-30 · [元数据故障清单](../../../configs/specials/fault/suites/metadata.yaml) · [常规恢复与独立故障的分工](../../../configs/suites/recovery/README.md)

**79 实测已通过 CONSISTENCY-014、015、016 和 DUR-META-01。** 在 [data-integrity.yaml](../../../configs/specials/fault/suites/data-integrity.yaml) 中，逐文件内容校验选 CONSISTENCY-015，写回暂存块重放选 CONSISTENCY-016。持续变更后验证命名空间选 metadata.yaml 中的 DUR-META-01。

## 现有元数据入口

[metadata.yaml](../../../configs/specials/fault/suites/metadata.yaml)按业务断言选择 79 DingoStore 的元数据故障用例。[mds.yaml](../../../configs/specials/fault/suites/mds.yaml)按组件选测，两份清单有交集。原来的 19 条保留原 ID 和顺序，末尾增加 DUR-META-01，共 20 条。仅检查进程存活、纯数据写入中断、缓存盘故障，以及仅供离线规划的 TiKV 用例，均不在本入口中。

下表中除 ALIAS 外均省略前缀 `TC-FAULT-`。ALIAS 的完整前缀为 `FAULT-EXTERNAL-CHAOS-ALIAS-`。

| 主要目标 | 已有 ID | 条数 |
|---|---|---:|
| 客户端崩溃后目录树、负目录项、写回改名发布 | CONSISTENCY-009、010、006 | 3 |
| 父目录 fsync 后 MDS 定向重启或强杀 | DUR-DIR-01、DUR-DIR-01-EXT | 2 |
| 发布、删除、创建与改名在 MDS 重启期间的结果 | CONSISTENCY-011、012、013 | 3 |
| 元数据收敛、名称竞争、原子替换、目录遍历、硬链接 | MDS-001 至 004、INTEGRITY-013 | 5 |
| 多阶段文件发布与读回 | DUR-MDS-01、DUR-MDS-01-EXT | 2 |
| 网络异常后的收敛与持续命名空间业务 | EXTERNAL-CHAOS-006、030，ALIAS-06、07 | 4 |
| 持续变更中强杀写端，按卷外清单核对命名空间 | DUR-META-01 | 1 |

从项目根目录用当前源码构建，以下命令仅列出用例和生成离线计划。示例采用仓库同级的 dingofs-chaos-tool。

```bash
out=$(mktemp -d)
go build -buildvcs=false -o "$out/runner" ./cmd/dingofs-test-runner
export DINGOFS_CHAOS_TOOL_PATH="$(realpath ../dingofs-chaos-tool)"
envfile=configs/environments/dedicated/79-dingostore.yaml
suite=configs/specials/fault/suites/metadata.yaml
"$out/runner" fault list --suite "$suite"
"$out/runner" fault plan --workflow-go --environment "$envfile" --suite "$suite" > "$out/metadata.json"

```

整套计划中的 DUR-DIR-01 选择真实 MDS 重启流程。离线计划不能证明故障已发生或验收通过。

## 对照 JuiceFS 后的补强顺序

JuiceFS 的实现是 [crash_consistency.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/crash_consistency.sh)。[写入器](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/crash_writer.py)在文件和父目录同步成功后写入卷外清单。[校验器](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/crash_verify.py)按清单核对长度和内容。默认路径与写回路径都经过强杀、重挂、fsck 和清缓存复读。DingoFS 的成功边界应按自身同步、发布和写回契约确定。

### P0 单文件短读漏检已修复

[CONSISTENCY-014](../../../internal/cases/definitions/fault/tc-fault-consistency-014.yaml)在写满 8 MiB 并完成一次 fsync 后继续写入，同时触发客户端强杀。原检查按实际返回长度构造期望值，可能接受提前 EOF。修复后，[Go 工作流](../../../internal/fault/external/workflow_io.py)中的 `verify_interrupted_write` 按声明长度和写入块编号计算期望内容。非零短读后从块内当前位置继续，提前 EOF、内容不一致或声明长度外仍有数据都会失败。

[离线回归测试](../../../internal/fault/external/workflow_business_test.go)覆盖少读 512 字节、立即 EOF、额外字节、等长损坏、长度越界和多次短读后读完非整块结尾。运行 `go test -count=1 ./internal/fault/external -run '^TestInterruptedWriteReadback$'` 可单独复核。实际使用需重新构建 Runner 并选择 `--workflow-go`。该场景属于单文件数据校验，未计入元数据套件。

2026-12-30 在 79 环境回归时，首次基线因默认端口 11079 占用而停止，未注入故障。临时配置改用 11179、11198、11136，仓库环境配置保持原值。双端基线 `EFF4GOUOLRVMLWEYU47P3ERMMV` 通过。014 运行 `SRUGJ75PYNGWE4M4NJZGWC4CVH` 的 10 个步骤全部通过，含第 6 步读回校验。工具报告故障已恢复，工作流资源已释放，复查无待恢复记录。本机报告位于 `output/crash-014-79-d9XOP7Kq/runs/SRUGJ75PYNGWE4M4NJZGWC4CVH/report.html`。

<details>
<summary>本地复现 014 的短读反例</summary>

在项目根目录运行。用临时文件和模拟的 stat 隔离读回检查，不挂载文件系统。修复后应依次得到「接受、拒绝、拒绝」。

```bash
python3 - <<'PY'
import errno, hashlib, os, tempfile
from pathlib import Path
from unittest.mock import patch

def require(condition, message):
    if not condition:
        raise RuntimeError(message)

def check_mount():
    pass

exec(Path("internal/fault/external/workflow_io.py").read_text())
req = {"run": "local-fixture"}
with tempfile.TemporaryDirectory() as tmp:
    base = Path(tmp)
    path = base / "files/target"
    path.parent.mkdir()
    data = b"".join(payload(i, 1048576) for i in range(8))
    path.write_bytes(data)
    declared = path.stat()
    for length in (len(data), len(data) - 512, 0):
        path.write_bytes(data[:length])
        with patch.object(Path, "stat", return_value=declared):
            try:
                workload("verify_interrupted_write", dict(min_size=len(data), max_size=268435456), {})
            except RuntimeError as exc:
                print(length, "拒绝", exc)
            else:
                print(length, "接受")
PY
```

</details>

### P0 持续写入和命名空间变更中断

[两个用例共用八步流程](../../../internal/cases/fragments/crash-manifest.yaml)。单写端关闭缓存与写回，逐项同步父目录，在测试卷外追加并同步 `confirmed.jsonl`。达到 12 项后允许工具强杀本次受管写端。清单还必须至少推进一项，且工作负载确实因客户端退出而中断。写完 512 项仍未中断、进度不足或清单缺行均失败。控制端将回读结果保存为 `crash-manifest.json`。

| 用例 | 已确认操作的判据 | 最后一项在途操作 |
|---|---|---|
| [CONSISTENCY-015](../../../internal/cases/definitions/fault/tc-fault-consistency-015.yaml) | 每个独立文件写入 4096 字节，文件同步并关闭、父目录同步后才记入清单。恢复后逐一核对名称、类型、链接数、长度和 SHA-256 | 允许最后一个文件缺失，或存在长度不超过 4096 字节的普通文件。其内容不计入持久性承诺 |
| [DUR-META-01](../../../internal/cases/definitions/fault/tc-fault-dur-meta-01.yaml) | 每轮创建和删除目录、创建和删除空文件、分别链接新旧对象、同目录改名覆盖、创建保留目录。按最后确认状态核对完整名称集合、类型、源对象 inode、链接数和内容 | 只允许操作前或操作后的完整状态。出现混合状态、旧名复活、替换后指向旧对象均失败 |

恢复后先由新挂载的独立读端复核，再由重挂写端复核，两个结果摘要必须一致。实现见 [Go 编排](../../../internal/fault/external/workflow_crash.go)和[卷外清单与校验器](../../../internal/fault/external/workflow_crash.py)。当前只覆盖单写端、同目录操作和客户端强杀。持续变更中的跨父目录改名、同名重建和 MDS 强杀仍需单独验证。写回重放见下文的 CONSISTENCY-016。

2026-12-30 使用临时端口 11179、11198、11136 在 79 实测。双端基线 `BA4FATNS5P5SP2CPZZSJVKPPOC` 通过。两次强杀均由工具确认恢复，工作流释放成功，复查没有待恢复记录。下表中的确认数和在途操作描述当次观测，下一次运行可以不同。

| 用例 | Run ID | 结果 | 两个挂载的验证结果 |
|---|---|---|---|
| CONSISTENCY-015 | `4E77L6MFEHSMSBM7KNLYGDHJA2` | 8/8 通过 | 52 个已确认文件的长度和 SHA-256 全部匹配。另一个在途文件两端均可见，内容未计入承诺 |
| DUR-META-01 | `K36IDSRZJZAITGGY325337BPQ5` | 8/8 通过 | 68 次已确认变更的最终状态一致。在途的 `link-old` 在两端均未生效 |

本机证据保存在 `output/crash-015-meta-79-4MwCRSmt/runs/<Run ID>/` 下，含 `report.html`、`fault.json` 和 `crash-manifest.json`。以下命令沿用上文变量，只做离线检查。

```bash
for id in TC-FAULT-CONSISTENCY-015 TC-FAULT-DUR-META-01 TC-FAULT-CONSISTENCY-016; do
  "$out/runner" fault plan --workflow-go --environment "$envfile" --case "$id" > "$out/$id.json"
done
go test -count=1 -buildvcs=false ./internal/fault/external -run '^Test(CrashManifest|CrashEvidence|WritebackCrash)'
```

### P0 保留暂存盘的写回强杀与重放

[CONSISTENCY-005](../../../internal/cases/definitions/fault/tc-fault-consistency-005.yaml)在 fio end_fsync 完成后强杀，[工作流参数](../../../internal/fault/external/workflows.json)在重挂时设置 `cleanup_cache_dirs`。它不能证明原暂存盘中的积压被正确重放。[常规重启](../../../internal/cases/definitions/data/writeback_restart_recovery.yaml)和[远端持久性](../../../internal/cases/definitions/data/writeback_remote_persistence.yaml)已提供可复用的检查。

[CONSISTENCY-016](../../../internal/cases/definitions/fault/tc-fault-consistency-016.yaml) 单选入口在 data-integrity.yaml。它使用独立缓存目录，限速 1 MiB/s，上传并发为 1。工作流及判据见 [Go 编排](../../../internal/fault/external/workflow_writeback.go)和[暂存块探针](../../../internal/fault/external/workflow_writeback.py)。

1. 写端确认本次暂存目录为空，写入 16 MiB 确定性内容，同步并关闭文件，再同步父目录。保存 `writeback-manifest.json`，记录内容摘要、进程身份、暂存目录身份及块 ID。未形成积压时停止，不触发强杀。
2. 强杀本次写端，确认旧进程退出。检查仍留存的块 ID 和实际块内容。没有留下对应块则无法证明重放，用例失败。
3. 新写端复用原目录。120 秒内须等到暂存块排空，且新进程的 `block_access` 日志中每个留存块都有对应长度的成功 PUT。旧进程日志、部分上传、只观察到空目录均不能通过。
4. 先由无本地缓存、无远程缓存且启用直接 I/O 的独立读端验证长度及 SHA-256，再由重启写端复核。进入写入阶段后如有失败，优先恢复故障并保留现场，复核后按[故障恢复说明](../../fault-testing.md)显式回收。

**79 实测通过，11/11 步骤成功。** 2026-12-30 18:27:28 至 18:28:07（北京时间），复用临时端口 11179、11198、11136。双端基线 `TDCVW22J33DBIHSWIECSKK7HLB` 通过后，运行 `GDODSW6OSKF222UCFJTW4SRVUI`。静态预检延后的受管进程检查在注入前通过。

| 验证项 | 本次证据 |
|---|---|
| 故障前后 | 旧写端 PID 3168394 退出。强杀前 4 个 4 MiB 暂存块全部保留，逐块内容摘要与对应偏移的预期值一致 |
| 原暂存目录重放 | 新写端 PID 3169036 复用原目录，4 个块 ID 均有新进程上传成功记录，剩余 0 块。重放检查用时约 15 秒 |
| 数据完整性 | 无缓存读端与重启写端分别读回 16 MiB，整文件 SHA-256 均为 `fa51c16faf00f97807c3f195733c4af5ce65a3c48fbf0b4a47d9fd20dc6a1500`，与按运行 ID 独立生成的预期内容一致 |
| 恢复与清理 | 故障执行 `3edb287a-978a-4516-9172-403354c2087b` 已恢复，工作流资源已释放，复查无待恢复记录 |

本机证据目录为 `output/crash-016-79-Hp9xWGOR/runs/GDODSW6OSKF222UCFJTW4SRVUI/`。查看 `report.html`、`writeback-manifest.json`、`fault.json` 和 `chaos-events.jsonl`。本次验证覆盖单次客户端强杀和原暂存盘重放。[本地反例](../../../internal/fault/external/workflow_writeback_test.go)另行覆盖旧进程日志、上传记录不全、残留积压和等长内容损坏。

### P1 再补跨版本与后端一致性

| 场景 | 最小失败条件 |
|---|---|
| 重放中再次崩溃，随后恢复 | 已确认的版本丢失、重复提交导致内容重复，或积压长期无法排空 |
| 旧写端积压与新端覆盖、删除重建交叉 | 旧版本回放覆盖新对象、已删旧名复活。复用[旧 stage 保护](../../../internal/cases/definitions/data/writeback_stale_stage_no_replay.yaml)的独立端校验 |
| 已同步目录项存在但数据对象缺失 | 空缓存读取出现缺失、短读或内容损坏。有可用的后端引用检查能力时再独立验证悬空引用，并记录扫描范围 |
| 扩大元数据恢复矩阵 | 优先补符号链接目标、显式改属主和显式设时。对网络分区与 Store 故障单独取证，不能用 MDS 重启结果替代 |
