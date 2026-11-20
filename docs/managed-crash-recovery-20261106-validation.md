# 正式框架接入：fsync 后 writer 崩溃恢复

已实现 `data.fsync_crash_recovery`，加入独立的[四模式套件](../configs/suites/40-crash-recovery.yaml)。**本地功能、生命周期集成、相关race检查及构建完成；实际DingoFS挂载和集群尚未验收。** 跳过的持续reader现场测试仍是待验证项，不计为PASS。

## 用例契约

1. Managed组的writer先写入并fsync关闭所有权marker，再写入独立确定性16MiB payload，fsync关闭并记录大小/mtime。不做reader预热，不在故障前补写payload或额外fsync。
2. 通过跟踪资源、角色、PID、boot/start token、exe、任务目录及精确mount身份校验，只对本组writer使用pidfd发送SIGKILL；确认信号导致进程退出。内核或架构不支持时ERROR，禁止裸PID回退。支持Linux amd64/arm64。
3. 确认退出后，不向死FUSE发协议close，直接终止自有本地helper并确认退出；随后卸载旧挂载、重启两端。writer复用原cache路径及设备/inode，reader必须更换进程、挂载路径和cache目录。Linux复用MountID或PID时，以新start token等身份判定，不误判为旧进程。
4. writeback恢复后等待stage指标连续两次清零（间隔1秒，2分钟上限）。未观测故障前非零stage，不声称待上传块重放或远端对象缺失。
5. fresh reader首次重新打开先读完整摘要，再检查大小、mtime、类型及EOF；首次内容必须立即正确，在配置的10秒窗口内完成并继续至少200ms稳定观察。错误摘要、元数据、EOF或之后回退均失败，不以收敛重试替代首次判定。
6. fresh reader验证成功且helper清理完成后，才以原oracle和marker重新获取回收所有权并删除实例。数据损坏记FAIL并保留，不被提前的Reclaim握手变成ERROR。原有普通重挂载用例保持原流程。

仅close或FD未关闭的诊断结果不计入该严格用例；本次未接入这些诊断场景，不推断其持久性保证。也不覆盖故障期间连续reader、并发多版本、MDS/S3或共享缓存故障。

## 安全与报告

用例登记为 `LifecycleExclusive`，配置拒绝Attached，独立套件不进入现有常规回归入口。故障确认失败、清理状态不明或残留helper会隔离组并停止后续用例派发；实例数据保留。

`remount.crash` 包含信号、目标PID/start token/挂载身份、故障调用起点、退出确认、cache设备/inode、helper终止确认和故障/重启/stage等待/验证耗时。耗时单位纳秒。`started_at` 包含意图日志时间，是故障调用起点，不是精确内核信号发送时刻；阶段记录不能解释成服务停顿时间。失败时未完成的退出/缓存证据保持缺失，不补造。

## 本地验证结果

| 检查 | 结果 |
|---|---|
| 新case严格判定 | 正确内容、错误首次摘要、错误大小/mtime、额外EOF、后续回退、ENOENT、恢复错误均有覆盖 |
| Session/Driver | 自有真实sleep进程经pidfd SIGKILL并确认退出；拒绝身份变化/取消/不安全作用域，失败隔离、重复故障拒绝、cache复用均通过 |
| Runner集成 | 正常恢复及回收、损坏FAIL并保留、故障/停止/重启失败隔离、writeback stage清零等待通过 |
| helper失联清理 | 真实helper的挂载路径移走后，无文件系统访问地终止并保留数据；模拟writer探针ENOTCONN仍可重启；故障路径禁止普通close事件 |
| catalog/CLI/套件 | 42项定义验证通过；CLI计数断言同步；四模式、八个独立端口、Managed限制及策略检查通过；生成目录已同步并check通过 |
| race | environment、dingofs driver、executor、cases、runner相关测试通过，未报race |
| 全量 `go test -buildvcs=false ./...` | 仅原有两项POSIX HTTP测试受socket沙箱限制失败；其余包通过 |
| 其余POSIX测试 | 仅排除上述两项后全部通过 |
| 构建 | `CGO_ENABLED=0 go build -buildvcs=false` 成功，已更新本地 `bin/dingofs-test` |
| 现场plan | 解析出4实例，均BLOCKED、退出码2：本地无权执行配置的 `/home/dingofs/...` 客户端/dingo二进制；未启动现场用例 |

全量受阻的两个测试分别为 `TestClearLocalCacheViaAPIRestoresFlagsAndConfirmsZero`、`TestClearLocalCacheViaAPIRejectsMissingUsageAndRestoresFlags`，错误均为 `listen tcp 127.0.0.1:0: socket: operation not permitted`；基线存在同样失败。不得将本轮表述为全量全绿。

本地集成使用真实helper协议和临时本地文件系统，生命周期Driver为夹具。它证明Runner编排与断言，不能代替实际FUSE故障证据。受限信号函数真实终止了自有测试子进程；Driver对真实挂载进行身份核验和故障的完整路径仍待现场验证。

## 独立审查与决策

独立审查的两个Important已处理：普通helper close会访问断开FUSE；故障退出未确认时仍发普通close。新增 `AbortRetained` 通过自有子进程句柄终止本地helper，不发协议、不触碰挂载，并确认退出。移走挂载路径的真实helper测试先失败后通过；撤掉修复时，未知故障回归以“ordinary close touched fault-path mount”失败。

实施决策及代价：

- 当前目录无可用Git，使用工作前源码/二进制快照在原目录实现；没有创建worktree或提交。代价是没有分支隔离，原始快照位于 `/tmp/go-auto-crash-integration-current` 指向目录。
- 故障确认失败时允许直接终止本轮helper，保留客户端与数据并隔离。此时payload FD早已fsync关闭，不会通过关闭helper强化发布；代价是writer退出状态未知时helper会先退出，原故障仍保留ERROR，不能继续恢复。

保留一项Minor：Driver mount拒绝单测的mount分支先被不完整scope拒绝，尚未独立覆盖真实FUSE mount身份拒绝。该限制留待现场验证，不把模拟探针或低层进程测试视为替代。

## 执行入口与证据

在能直接运行Managed客户端的目标主机上，先调整环境的客户端候选路径、work_root、输出目录和端口，再执行：

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./bin/dingofs-test-runner cases validate
./bin/dingofs-test-runner plan --config configs/suites/40-crash-recovery.yaml --suite crash-recovery-all --describe
./bin/dingofs-test-runner run --config configs/suites/40-crash-recovery.yaml --suite crash-recovery-all
```

本地本轮CLI SHA256：`f7c751e899d3ec797274fa8d505a37a30f9d33abbeef3c1328f0dbda91f8fc88`。helper协议17/r15不变，未新增线协议操作；新增终止接口位于本地Supervisor。

证据：[最终全量日志](managed-crash-recovery-20261106-reports/full.log)、[race日志](managed-crash-recovery-20261106-reports/race.log)、[审查及处理](managed-crash-recovery-20261106-reports/review.json)、[plan状态](managed-crash-recovery-20261106-reports/plan-status.json)、[改动补丁](managed-crash-recovery-20261106-reports/changes.diff)、[来源摘要](managed-crash-recovery-20261106-reports/source-sha256.json)。
