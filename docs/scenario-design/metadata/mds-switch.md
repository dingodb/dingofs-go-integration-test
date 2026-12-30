# P0 第二批 · 客户端 MDS 请求改道

**79 功能复验在隔离期间通过 7 项变更，恢复后独立读端校验失败。** 单选 `TC-FAULT-EXTERNAL-CHAOS-006` 加 `--workflow-go --mds-switch` 生成独立场景 `mds-switch-client3`。原场景保留 15 步，新版专项 19 步。7 项操作共享一次请求改道窗口，只有 mkdir 要求同一请求跨端点重试。此判据用于验证客户端访问其他 MDS 后的业务一致性，无法证明服务端发生选主、分区迁移或主备角色变化。

## 判据与时序

DingoFS 源码 c00590ef4 的 `src/client/vfs/metasystem/mds/mds_client.h` 在客户端重试循环前设置 request_id。网络错误进入 `mds_client.cc` 的 ProcessNetError 选择其他正常端点。`rpc.h` 分别记录传输失败、业务错误和成功响应。测试按传输失败格式配对，排除只发生业务错误的请求。

| 步骤 | 角色 | 验收要求 |
|---|---|---|
| s04b | fs3 | 仅此客户端开启 DEBUG。在本轮目录创建 8 个候选父目录，查找 MkDir 或 BatchMkDir 成功访问 MDS1 的目录。未找到则停止，后续不注入。保存该父目录及原对象身份 |
| s05–s08 | fs3 | 沿用 client3_to_mds1_drop，核对受管执行归属、故障前后 active 状态及规则命中增量。s07b 在同一父目录用唯一新名称发起 mkdir，要求相同 API、request_id、父 inode 和名称先在 MDS1 传输失败，随后在清单中的另一端成功 |
| s07c | fs3 | 验证全部七项变更的成功 RPC 记录及终态。创建、删除按父 inode 和名称匹配，rename 核对两端父 inode 和名称，截短核对 inode 和长度。证据不足记失败，不能直接归为产品缺陷 |
| s09–s10b | fs1 | 解除隔离后独立挂载核对两个目录精确集合、删除名 ENOENT、保留及新目录模式、文件身份、长度和内容。跨父覆盖保留源 inode，旧目标只剩原别名。验证截短前缀后再扩展并要求尾部全零 |
| 后续 | Runner | 原有恢复后业务检查、卸载与资源回收仍须执行。对照 fault.json 的事件 Observations、故障动作、chaos-events.jsonl 和最终状态 |

[Go 计划和证据校验](../../../internal/fault/external/workflow_switch.go) · [POSIX 及 RPC 探针](../../../internal/fault/external/workflow_switch.py) · [离线测试](../../../internal/fault/external/workflow_switch_test.go)

报告只记录筛选后的端点、请求编号、操作名、身份、计数和检查结果。每次取本次运行最新的至多三个 INFO 日志各末尾 8 MiB，最多等 15 秒异步落盘。日志格式不兼容、没有目标分区、只出现其他请求改道或证据已轮转时都不能确认通过。探针只轮询日志，业务变更不会因证据缺失重放。

## 离线复核

在测试工程根目录运行。该命令仅生成计划。

```bash
set -eu
out=$(mktemp -d)
go build -buildvcs=false -o "$out/runner" ./cmd/dingofs-test-runner
"$out/runner" fault plan --workflow-go --mds-switch --case TC-FAULT-EXTERNAL-CHAOS-006 \
  --environment configs/environments/dedicated/79-dingostore.yaml \
  --chaos-tool-path "$(realpath ../dingofs-chaos-tool)" > "$out/plan.json"
go test -race -buildvcs=false -count=1 ./internal/fault/...
```

已检查非目标端点、应用层失败、顺序错误、请求 ID 不同、规则计数未增长、缺少 RPC、残留旧名、别名丢失、内容错误和同内容换 inode 等反例。日志样本为合成本地夹具。默认 105 条计划与第一批结果一致。

## 现场范围

79 环境 fs3 为 10.220.70.36，目标 MDS1 为 10.225.10.248:6900。该链路隔离可能影响同机其他进程。实际执行须单独获得网络故障授权，预检、执行和恢复均保留专项选择参数。原高风险授权、互斥和恢复机制不变。

## 79 功能复验（19 步）

2026-12-30 17:11:55–17:13:00，RunID `YTZDAKY4DS3N6QK6RNGCDPVDDZ`。13 步通过，s10b 失败，后续 5 步未执行。受管网络故障已解除。

默认参数的单端点超时路径上，9 次各 10 秒，加上 8 次指数退避上界 51 秒，合计约 141 秒。旧远程调用期限为 135 秒。功能复验只在本次 fs3 挂载设置 `vfs_meta_rpc_timeout_ms=500`、`vfs_meta_rpc_retry_times=1`，单端点超时及退避约 1.2 秒上界，另计备用端点和调度开销。正式环境和默认 006 均未修改。不能用该结果推算默认切换性能。

| 阶段 | 工作预算（另有 45 秒远程调用余量） | 结果 |
|---|---|---|
| s07b | 60 秒 | 打开并核对父目录 659.466 ms，基于目录描述符执行 mkdir 726.538 ms，包含本次调用内部的重试。规则命中由 6 增至 12 |
| s07c | 180 秒 | 在测试子进程中定位父目录一次。其余六项操作、日志取证和七项本端终态校验共 11.503 秒。规则命中增至 49 |
| s10b | 90 秒 | 规则解除后，fs1 的 previous 属性联合检查失败，未执行后续再扩展补零 |

独立复核[七项 RPC 配对记录](mds-switch-79-rpc.csv)。每项都出现相同请求 ID 在 10.225.10.248:6900 传输失败、随后由 10.225.10.124:6900 成功响应。运行时强制检查 mkdir 的配对，其余六项的配对通过本轮日志额外核实。七项共用一个隔离窗口。

**失败范围**　跨父覆盖前，旧目标和 previous 共享 inode 1127448039219132768。覆盖后 previous 应为该 inode 的普通文件，nlink 为 1。fs3 检查通过，fs1 能枚举并 lstat 该名称，但三项属性联合比较失败。旧错误消息不能证明硬链接消失。复验后已补充三项差异和值的输出，本地反例通过，未再次注入。

故障执行 ID `1a36aafd-9c68-4a0b-838d-06abe81e61b4`。17:12:19.468 生效，17:12:53.548 完成恢复。独立复查专属规则已删除、TCP 可连接、两端已卸载、运行目录已清理、锁已释放，Pending 和 Unresolved 均为空。执行机证据目录为 `output/metadata-switch-v2/`，含 snapshot.rpc、chain.post、mount.post、real.post 和 runs 下的报告。

## 79 首轮执行记录（默认重试配置，18 步）

2026-12-30 北京时间。RunID `IUVOY4WWZMJIFLEMUJRENI53GF`，故障执行 ID `269aba56-243d-40d7-9d6e-01568af6ddd1`。客户端端口沿用 11179、11198、11136，正式环境清单和互斥目录不变。单次注入，18 步中 8 步通过，第 9 步失败，后续 9 步未执行。

| 时间 | 现场证据 |
|---|---|
| 16:49:30 | s04b 完成，基线 MkDir 请求 1798620569716502788 在 10.225.10.248:6900 成功 |
| 16:49:35.616 | 隔离生效。16:51:15 只读采样，执行专属规则命中 16 个包、9784 字节。Runner 的 Hits 保留初始值 0，未到达窗口后的计数复核 |
| 16:49:38.512 | s07b 开始，客户端解析祖先目录 external_chaos |
| 16:49:49.309 至 16:51:52.860 | 同一 Lookup 请求 1798620579308905679 在 10.225.10.248:6900 出现 9 次 E1008 超时，retry 0 至 8，每次 10 秒，重试间有退避 |
| 16:51:52.861 至 16:51:53.017 | 日志记录 transfer 1001→1002，10.225.10.124:6900 对相同请求 ID 返回成功 |
| 16:51:53.514 | 距步骤开始 135 秒，远程调用期限耗尽。返回 context deadline exceeded (signal: killed)，无完整业务回执 |
| 16:51:54.895 至 16:51:58.888 | 规则恢复。16:51:58.387 才观察到目标 MkDir 在原 MDS1 成功，已处于恢复阶段 |

**结论**　单条 Lookup 改道有证据，未得到目标 MkDir 在故障期间的配对重试及其他操作的完整证据。不能据此判定 7 项业务失败或服务端主备切换成功。首次自动清理对 fs3 报 worker exit or write completion unknown。使用相同构建、原 RunID 和专项参数显式 recover 成功，WorkflowReleased 为 true，Pending 为空，无未恢复动作。独立核对专属链和跳转不存在，fs3 至 MDS1 TCP 可连接，fs1、fs3 本次挂载和运行目录均已清理。

**下轮建议**　把祖先路径查询和目标目录变更分开取证。先在无注入条件下核实客户端重试预算，对照工作流 90 秒参数和 45 秒传输余量。保留原有判据，不把 Lookup 成功计为 MkDir 成功。再次改变网络前单独确认窗口。

现场文件位于 `output/metadata-switch/`，包括 finalrpc.log、isolated.txt、before-recovery.json、recover.log、final-status.json、restore-check.log、mountcheck.log 和 runs 下的原始报告。
