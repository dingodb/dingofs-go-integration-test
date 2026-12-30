# 历史故障用例的 Go 编排与对照

在 fault plan、precheck、run、recover 中加 `--workflow-go` 可选择新路径。此选项只影响 84 条历史用例。指定相同的环境、用例和工具版本，恢复时必须沿用原执行引擎。默认仍走原执行路径，待现场对照后再决定切换。GC 仍为预留项。

## 职责和边界

Go Runner 内嵌展开后的步骤与参数，负责业务步骤、同步、校验、租约、恢复及 fault.json 记录。受管主机通过 SSH 运行内嵌的 Python 3 辅助程序，负责隔离挂载、测试盘、受管进程生命周期与 POSIX 操作。运行候选路径无需检出历史 Python 工程。更新快照和运行旧版对照仍需该工程。远端需要可用的 Python 3、pidfd、DingoFS 客户端和相应用例的系统工具。

故障注入由 dingofs-chaos-tool 负责，版本由 [统一依赖锁](../configs/dependencies.yaml) 指定。新增定向 MDS 重启、受管进程信号、固定缓存权重、指定连接断开和隔离缓存块截断。重启受管进程时先由 Runner 拉起替代进程，再由工具核验。未能确认恢复时保留 pending 标记和现场，禁止直接删除标记后重跑。中断后 recover 仅尝试恢复能核对归属的故障，无法证明客户端已清理时仍会报错。

## 分批验证

[逐条绑定表](generated/fault-workflow-bindings.csv)按去重后的计划和场景组合统计。每条用例可能多次调用同一场景。ALIAS-06、07 的并发步骤包含断连动作。

|批次|条数|现场验收重点|
|---|---:|---|
|baseline|3|缺桶、凭证异常和隔离缓存业务检查|
|single|64|单一场景的命中、读写数据、目标身份与恢复|
|composite|11|多个场景的先后顺序、重叠时间与逆序恢复|
|blocked|2|保持机器重启和已禁用 S3 DNS 用例的限制|

历史目录保留 84 条用例。DingoStore 计划暂时忽略 4 条 TiKV 专属用例，剩余 80 条共 1041 个步骤，其中未被静态限制的 78 条共 1001 个步骤。未被静态限制仍须满足现场预检。不能直接运行包含受限项的 all 套件。实际执行仍需专用故障窗口和原有两个授权参数 `--allow-external-fault --allow-high-risk`。

## 离线检查

从 Go 仓库根目录执行。第一条命令检查原始 YAML 摘要和展开结果。源变更经过复核后才能使用 --write 刷新快照。生成旧版计划需要原始工程。

```bash
python3 tools/fault_workflows.py
export DINGOFS_CHAOS_TOOL_PATH="$(realpath ../dingofs-chaos-tool)"
runner=bin/dingofs-test-runner
envfile=configs/environments/dedicated/79-dingostore.yaml
suite=configs/specials/fault/suites/all.yaml
"$runner" fault plan --environment "$envfile" --suite "$suite" >old.json
DINGOFS_FAULT_REFERENCE_PATH=/nonexistent "$runner" fault plan --workflow-go --environment "$envfile" --suite "$suite" >new.json
python3 tools/compare_fault_workflows.py old.json new.json --csv docs/generated/fault-workflow-bindings.csv
```

现场对照按相同用例、环境和版本分两次独立运行，确认一次恢复完成后再运行另一次。用 `--journals 旧目录/fault.json 新目录/fault.json` 追加一对记录，可重复传入。加 `--require-all` 会在缺少任一可对照用例时失败。工具核验计划、运行 ID、按序步骤、检查结果、动作绑定和释放标志。仍需复核故障实际命中、数据内容、时间交集与资源残留，不能仅根据计划相同切换默认路径。

## 当前差异

共享缓存清空步骤只等待各成员用量不超过 1 MiB，不会驱逐其他业务的数据。若无法建立该基线，用例失败。远端并发模型与历史业务脚本独立实现，存储错误、进程重启、连接与缓存指标等断言还需逐条现场复核。尚无现场成对运行记录。

## 缓存收敛和 MDS 重启期间的判定

以下规则适用于 Go 编排的工作流。每次等待同时受所在步骤的截止时间和清理信号限制。写入、改名、删除失败不能靠重放操作消除。

| 场景 | 判定 |
|---|---|
| 跨客户端缓存失效，包括 CONSISTENCY-003 和 EXTERNAL-CHAOS-002、005、036 | 覆盖后只允许等待完整初始版，截断后允许等待完整初始版或覆盖版。逐字节比对，未知内容或异常长度立即失败。每阶段取 `convergence_seconds`，缺省沿用 `truncate_convergence_seconds`，默认 10 秒，设为 0 时只读一次。到期必须已读到目标内容。|
| EXTERNAL-CHAOS-010 | 读取遇到 ENOENT、EIO、EAGAIN、ECONNABORTED、ENOTCONN、ETIMEDOUT 时按配置间隔 50 毫秒重试，单次读取重试窗口 60 秒。半文件和混合内容立即失败。兼容 EXTERNAL-CHAOS-011、012 的 1 秒 `read_enoent_timeout`。MDS-003 未配置重试。|
| CONSISTENCY-011 | 两端先确认负目录项。控制器启动重启命令后，单独通知 fs1 发布一次。重启流程结束后 fs2 等待名称可见并核对内容。命令启动只能证明编排顺序，实际停服时间需核对服务日志。|
| CONSISTENCY-012 | 提前准备所有文件。每个文件只删除一次，删除成功后最多观察 30 秒，只有 lstat 返回 ENOENT 才算消失。|
| CONSISTENCY-013 | 每轮串行执行独占创建和独立源文件改名。分别检查创建结果、重复目录项、源名消失和目标内容，报错包含轮次和操作阶段。|
| MDS-004 | fs1 只准备文件，fs2 遍历目录并核对条目数、名称、大小及内容，结束时再完整检查一次。|

在 `fault.json` 的结果事件中查看 `Observations`。按客户端和阶段记录缓存读取次数、首次不匹配的版本、长度、SHA-256 和耗时，遇到未知数据会单独保留摘要。发生读重试时记录错误码、重试次数和耗时。收敛成功后仍保留观测值。历史报告及已知缺陷映射不随框架变更重算。

## Jenkins 控制台和步骤日志

`05-fault-test` 的 env79 分支执行 RUN 时，在控制台搜索用例 ID 即可查看步骤序号、操作说明、开始时间、结果和耗时。失败步骤列出检查项。控制台时间使用北京时间。连续 60 秒没有新事件时打印一次当前进度。

脚本每 0.5 秒读取当前用例的 `fault.json` 和 `chaos-events.jsonl`，按时间合并新事件。执行器退出后再读取一次。故障动作单独显示注入、生效、开始恢复和确认恢复，便于追踪一个步骤内的多个故障。回收成功与用例通过分别判定。

- `[CHAOS]` 显示任务、目标、操作、状态和耗时。辅助 IP 场景记录定时恢复、地址删除、验证、恢复和取消定时任务。滚动重启按实例记录停止命令、故障保持、启动命令和健康核验。定向重启记录重启命令和健康核验。其余场景提供任务级事件。命令完成时间不能证明服务实际停服时间。
- `[BUSINESS]` 显示并发业务的角色、开始和返回时间。远端返回系统错误码时显示对应的错误名。时间取自控制器收到响应的时刻，早于整个重启任务结束的业务失败可以提前显示。
- 事件文件仅供观察。原始命令和输出不进入公开日志。工具或日志写入中断可能导致事件缺失，最终判定仍使用执行记录、检查项、回收和环境状态。历史构建无法补录当时未采集的内部操作。

在构建归档中打开 `evidence/report.md`，点击用例 ID 查看 `evidence/steps/<用例ID>.log`。原始错误、SSH 输出和诊断证据仅保留在私有工作区。任务使用固定版本时，需将 REV 指向包含新脚本和执行器的提交。原有 `evidence/**` 归档规则已覆盖步骤日志。

### 定位真实日志和失败摘要

env79 RUN 在基线通过后从 `dingo cluster status -sv` 读取 MDS、Coordinator 和 Store 的实例及目录，按集群名和清单中的节点名匹配。用例内搜索 `[日志定位]`、`[启动输出]` 和 `[CHAOS ID]`。Workflow 根据实际启动返回值区分临时客户端、预期失败挂载和隔离缓存。受管客户端使用本轮生成配置中的 `log_dir`。客户端目录可能随清理消失，控制台的路径用于运行中定位。原始 runner.log、fault.json 和命令输出留在私有工作区。

仅真实用例运行启用 `DINGOFS_FAULT_DIAGNOSTICS=1`。Workflow 在尝试恢复故障后、删除临时目录前并行读取客户端，受管客户端在驱动 Stop 前读取。每个客户端独立限时 3 秒。每个文件最多读取末尾 2 MiB，每个目录最多取 12 个文件。只返回允许的错误类别和计数，不上传原始行。PASS 删除临时摘要。失败和已知问题在 `evidence/diagnostics/<用例编号>/<Run ID>/summary.json` 保留最多 20 MiB。中断收尾仅尝试使用已落盘的本轮记录，不连接测试节点。

回收已确认且恢复基线健康时，失败用例额外按节点并行采集服务端 WARN、ERROR 摘要，每个节点 SSH 限时 8 秒。窗口从用例开始前 60 秒到采集时刻，window 为 Unix 秒，使用服务所在节点本地时区解析时间。共享服务日志只能说明时间关联，各级别文件可能有重复事件。OK 表示成功读取，EMPTY 表示未选中匹配文件，PARTIAL 表示部分采集，UNAVAILABLE 表示未取得摘要。truncated 标记仅读取了文件尾部，unparsed 为未能识别时间的行数。采集状态不能作为故障恢复或数据正确性的判据。


Jenkins 的 `05-fault-test` 在 env79 使用 `dingofs-chaos-tool` 的 `v5.2` 工作树。`DINGOFS_CHAOS_TOOL_PATH` 应指向该目录。工具 HEAD 必须与流水线和 Go 执行器固定的提交一致。更新工具后先执行 PLAN 核对配置，PLAN 不产生注入事件。

## env79 异常回收和批次放行

Go workflow 的远端操作持有本轮本地目录的共享文件锁。dd、fio 和统计子进程继承锁，长期运行的 client 和 cache 仍由原有进程身份检查管理。Runner 在退出时先通知各节点停止接收新业务，记录进程、挂载号和近期日志中的错误特征，再恢复故障。部分只读操作会响应停止标记，阻塞的系统调用可能延后返回。每个节点最多等待 90 秒取得独占锁。全部节点确认后才由一个有挂载的节点删除共享测试目录。卸载遇到 busy 时在 1、2、4 秒后重试，每次复核 MountID，不强制卸载。

查看本次运行目录的 fault.json 中的 Recovery、HoldReason、WorkflowReleased 和 Error。完整性告警、写入超时状态不明、进程未退出或资源归属不符时保留 Pending。处理前先保全数据和日志。明确授权的 fault recover 会重新核对身份并尝试清理，包括删除留存的本轮数据。必须使用与原运行匹配的版本、工作流和配置。不要手动删除标记。Runner 异常退出时，未完成的日志可能需要人工核验。

Jenkins 05-fault-test 的 env79 分支运行 tools/jenkins/env79.py。失败结果先写入 evidence/results.json 和 CSV。health=DIRTY 或 UNKNOWN 时禁止继续。普通失败且释放已确认时，额外执行一次无注入双客户端基线，对比可用的缓存成员及权重快照。仅基线通过、状态再次干净且调度策略允许时继续，原用例仍为 FAIL，批次最终仍报失败。STOP_ON_FAILURE 默认关闭，首例与后续用例按同一规则处理。开启后首个失败即停止。每次构建统一归档 report.md、results.json、results.csv 和 summary.json。中断后未启动项标为 SKIPPED。PLAN 只验证计划，不能放行历史 Pending。FINALIZE 仅修正中断的统计，不执行远端清理。

在 Jenkins 控制台搜索 `CASE START`、`CASE END | FAIL` 或用例编号可定位单例。头部序号按本批可执行用例计算，记录用例名、环境、级别和计划步骤数。阶段标题随实际事件变化。尾部记录检查点、回收、环境、耗时和 Run ID。失败摘要只展示已识别的错误类别和计划步骤。已标记为 `KNOWN_BUG` 的结果单列缺陷编号。每个用例的日志归档到 `evidence/steps/<用例编号>.log`。

控制台仅在下一例通过派发检查后打印 `[调度] CONTINUE`。预先受限的用例不计入可执行数，启动后缺少执行记录的用例单列为执行受阻。RUN 收尾时由 FINALIZE 打印 `FAULT TEST SUMMARY`，列出失败和已知问题，并根据落盘状态补记缺失的最后一个用例结束标志。若 Jenkins 无法执行 FINALIZE，请以私有执行记录和环境状态为准。

对连接、磁盘状态、缓存用量和成员等只读检查，只有本次客户端配置明确关闭 Stage 和数据写回，且操作在允许列表内，超时才可按普通失败回收。超时仍记失败。未退出的工作进程、归属不明的挂载和未确认完成的写操作仍会阻止清理。

仅 env79 的 RUN 进程启用 `DINGOFS_FAULT_VERIFY_RECOVERY=1`。除以下经过复核的情况外，完整性保护仍保留现场。任一恢复证明不完整、待回收记录未清空或双端基线未通过，均停止派发。

- INTEGRITY-005 至 009 只接受代理命中、注入期等长错读、撤销后和重启后两次原摘要均正确的记录。
- EXTERNAL-CHAOS-002、005、036 和 CONSISTENCY-003 的覆盖写旧读或截断不一致，以及 BACKEND-FAULT-01 的错误 GET，在故障撤销、工作进程排空后，从两个原挂载直接读同一文件，验证 inode、长度和预期 SHA-256，证明持久化后才清理。原错误和 HoldReason 保留。
- EXTERNAL-CHAOS-015、016 在注入前核对私有目录、基线和 active 不存在。仅当独占创建返回 EEXIST、故障已撤销、两个挂载看到同一新增空文件且目录与基线身份未变时，重新核验后清理该文件，双端复核消失。未重放创建或写入。
- CLIENT-CACHE-002 和 003 从 s03 写入前开始保留 `stage-hold`，直至 s04 确认两盘恢复、暂存块清零。两次等待各有 120 秒。只有写入成功且故障已撤销，s04 读到了非零计数并等待超时，才允许尝试归档。指标缺失、传输超时、进程或挂载身份不符都不能用这条规则放行。

### 暂存块归档

1. 冻结并排空 fs1，核对挂载号、客户端进程、两块盘的运行状态、测试盘和 loop 设备归属。只接受本轮单个 64 MiB 测试文件。按索引读取 16 个 4 MiB 块，逐块比对本轮预期字节。缓存和暂存目录可能硬链接到同一个块，暂存文件数可以大于待上传计数。
2. Runner 将实际字节写入与 `fault.json` 同目录的私有 `stage.bin`，同步落盘并核对 s03 的 SHA-256。回收前再次核对 Pending 归属、故障状态、归档文件和远端数据。缺块、内容异常、归档写入失败或身份变化均停止自动清理，保留 Pending。
3. Jenkins 独立核对回收顺序、写入摘要和归档文件。成功时标记 `STAGE_ARCHIVED`，原用例保留 `FAIL`。归档证明本地数据已保全，后端持久化仍未验证。双端基线和残留检查通过后，按 `STOP_ON_FAILURE` 决定是否继续。原始数据不进入公开构建日志或报告。

### 归属核对异常

INTEGRITY-013 在两个变更操作均成功、仅归属核对返回 EIO 时保存三个源 inode。MDS 滚动重启完成并确认角色健康后，再通过保留的硬链接核对身份，双端检查目标、链接数、长度和内容。核对失败仍保留待恢复标记。只重做归属核对，不重放 rename 或 truncate，原来的 EIO 仍算失败。即使客户端已关闭，只要环境有待回收记录，报告也标为 UNCONFIRMED。

离线验证可运行 `go test -race ./internal/fault/external` 和 `python3 -B tools/jenkins/test_env79.py`。

## CACHE-FAULT-03 持续读取

fs1 用临时文件、fsync 和 rename 分别发布 8 MiB 的 v1、v2。fs2 从 s09 到 s18 保持一个独立 Reader，挂载启用 FUSE direct I/O。每轮重新打开文件，读完整内容并校验 SHA-256，间隔 200 ms。控制记录在 fs2 本轮本地目录，不依赖被测挂载。预热时独立客户端的 dingofs_remote_cache_hit_count 必须有增量，这能证明发生了远程缓存命中，不能证明所有块都命中。

四个阶段分别要求至少 10 次有效读取。start、mark_shrunk 计完整 v1，publish_v2、mark_recovered 计完整 v2。跨控制标记的读取仍校验内容，不计入阶段门槛。发布窗口允许旧句柄返回完整 v1，顺序读取一旦见到 v2，后续不能回退。读失败、Reader 中断、未知摘要或样本不足均不能通过。

在 fault.json 的 ReaderEvidence 查看 PID、启动标识、预热命中增量 hits、counts、expected 和逐次 samples。started_ns 来自读节点单调时钟，elapsed_us 是打开、读取并关闭文件的耗时。失败时查看 Recovery 中 fs2 的 reader 快照和 Error。旧版该用例 Pending 必须用原版 Runner 恢复。

### env79 分批执行与权重证据

Jenkins 的 `CASE_ID` 接受一个用例 ID 或逗号分隔的完整 ID 列表。按输入顺序串行执行，全停用例 EXTERNAL-CHAOS-039 始终移到最后。未知、重复、空条目或不属于当前套件和级别的 ID 会使整批在注入前停止。字段留空时仍按套件和级别筛选。跨版本挑选未执行项时，先核对原构建的清理和健康记录，再用显式列表启动新批次。原有 `RESUME_FROM` 仍要求源码和执行器摘要相同。

`CACHE-CLUSTER-002` 和 `005` 使用固定版本的故障工具及每次调用专用的兼容脚本。成员在线、ID 唯一、组名和端点匹配后才允许调权。记录并复核加入组时的锁状态，不会解锁。零权重在成员 JSON 中可能省略。发现身份、锁状态或非预期权重变化时停止，保留恢复记录。

这两条用例使用本次新建的文件，原计划的清缓存步骤改为等待用量稳定并保存三个节点的 `WeightBaseline`，不驱逐其他文件。按新增字节量 `WeightGrowth` 校验分布。比例检查需要至少 1 GiB 增量，当前权重依次为 600、300、300，容差沿用原计划。用量下降会使验证失败。测试期间需要独占缓存组，节点总量指标不能区分其他并发写入。

## 元数据恢复首批验证

四种配置共用 [directory_boundary](../internal/fault/external/workflow_io.py) 和[控制端摘要比较](../internal/fault/external/workflow_steps.go)。检查项和统计口径见[恢复矩阵](scenario-design/metadata/fault-recovery-review.md)。[79 首轮验收记录](scenario-design/metadata/fault-79-20261230.md)包含四组配置的结果与限制。

| 入口 | 执行时序 |
|---|---|
| TC-FAULT-DUR-DIR-01 加 --remount-control | 确认两端受管挂载存活，正常卸载，按原参数重新挂载。场景标识为 directory-remount-control，无注入绑定 |
| TC-FAULT-CONSISTENCY-009 | 保留原 24 文件清单，追加独立 durability 子目录。fs1 被强杀并重挂后，fs2 核对两个数据集 |
| TC-FAULT-DUR-DIR-01 | 定向重启单个 MDS，fs2 核验 |
| TC-FAULT-DUR-DIR-01-EXT | 定向终止单个 MDS，恢复并重挂后核验 |

重挂对照限 Go 工作流单选，不能与套件或多选合用。**省略 --remount-control 会选择真实 MDS 重启流程**。预检、执行、恢复均应沿用选定参数及同一构建。原有独占、授权与清理机制不变。旧运行如有未完成的恢复，请保留原构建处理。

普通 rename 在准备期直接比较源和目标身份。retained 文件先同步保留键、待更新键和待删除键，再新增、更新及删除并同步。复核 user.dur_ 前缀的精确集合、二进制值与删除键 ENODATA。属性不支持或读取 EIO 会使步骤失败。读取时不修复数据。目录身份摘要保存在卷外，比较一致后再复查并扩展截短文件，验证尾部为零。可在 fault.json 的事件 Observations 中按角色检查 directory_digest 和 zero_tail。

以下命令仅作离线验证。

```bash
set -eu
out=$(mktemp -d)
go build -buildvcs=false -o "$out/runner" ./cmd/dingofs-test-runner
plan_metadata_recovery() {
  "$out/runner" fault plan --workflow-go --environment configs/environments/dedicated/79-dingostore.yaml \
    --chaos-tool-path "$(realpath ../dingofs-chaos-tool)" "$@"
}
plan_metadata_recovery --case TC-FAULT-DUR-DIR-01 --remount-control > "$out/remount.json"
for id in TC-FAULT-CONSISTENCY-009 TC-FAULT-DUR-DIR-01 TC-FAULT-DUR-DIR-01-EXT; do
  plan_metadata_recovery --case "$id" > "$out/$id.json"
done
go test -race -buildvcs=false -count=1 ./internal/fault/...
```

## 元数据请求改道专项

[006 专项设计和离线入口](scenario-design/metadata/mds-switch.md)说明 `--mds-switch` 的适用范围、七项操作及请求证据判据。
