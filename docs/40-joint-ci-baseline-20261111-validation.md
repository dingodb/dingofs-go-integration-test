# 40 集群联合缓存 CI 基线验收（2026-11-11）

最终冻结版本的 **11 个基线用例全部 PASS**；writeback flush 诊断项为 INCONCLUSIVE。全部 12 个 Group 正常关闭，无清理错误，测试进程、挂载和监听端口无残留，环境锁恢复 ready。

本轮实际执行 `all`，因此命令退出 **3**、`suite_complete=false`：不能把包含诊断项的完整套件称为全通过。11 个必过项的结论来自同一次完整执行的逐项结果；日常 CI 使用 `baseline`，诊断项单独使用 `diagnostic`。

## 固定版本与本地验证

- 框架二进制 SHA-256：`8140efad2c37082144ab4dc59bc55a71cdd9d97c5a904649c5eb0299589aa088`。
- 源码清单 SHA-256：`a36a70c3b10593cb3cde8bc2cc3760e48fbb1a0ed1f0d6bfcf1352a4f5f309fb`。
- 当前工作区与快照一致；同一快照重新构建的哈希与集群程序一致。
- [源码归档](40-joint-ci-baseline-20261111-reports/source.tar.gz)、[逐文件清单](40-joint-ci-baseline-20261111-reports/source-manifest.json)、[构建清单](40-joint-ci-baseline-20261111-reports/build.json)。
- 本地固定程序：`bin/dingofs-test-runner-ci-20261111-8140efad2c37`，旁边保留 `.sha256`。
- [全量 Go 回归](40-joint-ci-baseline-20261111-reports/local/ci-baseline-final-full.log)通过。
- [相关竞态检查](40-joint-ci-baseline-20261111-reports/local/ci-baseline-final-race.log)通过；筛选没有匹配 envlock 测试，另行执行的[完整 envlock 竞态测试](40-joint-ci-baseline-20261111-reports/local/ci-baseline-envlock-race.log)通过。
- 相关包 vet 通过，Python 工具 22 项测试通过。独立代码审查无剩余阻塞项。

环境配置调整于北京时间 19:01:14 完成；按用户要求等待一小时后，于 20:01:14 之后开始本轮基线工作。初始失败、修复前后测试均保留在 local 与 initial 目录。

## 真实集群结果

RunID：`464c2568502b2ddaa5a0d0f518c433c8`，执行时间约北京时间 20:33–20:50。

| 用例 | 结果 | 已通过检查 |
|---|---|---|
| cache.joint_remote_fill_write_read | PASS | 7/7 |
| cache.joint_remote_lazy_fill_read | PASS | 7/7 |
| cache.joint_remote_repeated_hit | PASS | 7/7 |
| cache.joint_remote_direct_read | PASS | 7/7 |
| cache.joint_remote_remount_persistence | PASS | 7/7 |
| cache.joint_remote_writeback_flush | INCONCLUSIVE | 7/7 |
| cache.joint_remote_overwrite_refresh | PASS | 7/7 |
| cache.joint_remote_truncate_refresh | PASS | 7/7 |
| cache.joint_remote_rename_visibility | PASS | 7/7 |
| cache.joint_remote_delete_recreate | PASS | 7/7 |
| cache.member_outage_read | PASS | 12/12 |
| cache.member_outage_overwrite_visibility | PASS | 13/13 |

共完成 95 项现有检查、3997698 字节内容校验。诊断项虽然现有检查通过，仍因缺少服务端上传完成指标返回 INCONCLUSIVE；远程 stage 可读不能证明后端 flush 完成。

- [完整报告](40-joint-ci-baseline-20261111-reports/final/all-evidence/results/464c2568502b2ddaa5a0d0f518c433c8/report.md)
- [机器报告](40-joint-ci-baseline-20261111-reports/final/all-evidence/results/464c2568502b2ddaa5a0d0f518c433c8/report.json)
- [逐项状态、绑定与清理汇总](40-joint-ci-baseline-20261111-reports/final/final-comparison.json)

每个 Group 使用新建的专用缓存组；所有客户端实际 rendered 配置都绑定对应组，重挂载前后也保持绑定。两个故障用例继续采用非 writeback；双客户端覆盖写仍校验首次读到的新版本，不重试陈旧内容。客户端版本记录为 `main, ci/cd build-main:f018b8dc2 + relwithdebinfo`，详细证据随各客户端日志归档。

## 环境、隔离与清理

执行节点 10.220.32.40，用户 dingofs；MDS 为 10.220.32.42:26900。existing 文件系统为 `ci-fs40-c00460b6fc58f3081e60f11f819f9f64`（ID 10002）。客户端端口 11287/11288，缓存端口 51236。

最终程序与实际配置目录：`/home/dingofs/dingofs-test/ci-baseline-20261111-8140efad2c37`。环境 ID 为 cluster40，锁目录为 `/home/dingofs/dingofs-test/environment-locks`。

本轮最终版本的 before/after 稳定资源清单完全相同；12 个缓存会话全部回收，清理错误为空。最终进程审计包含该独立目录内的辅助程序。失败或诊断用例按框架策略可能保留文件系统中的诊断目录，不把进程/挂载回收等同于全部诊断数据删除。

初始失败版本运行时，另一个同环境 plan 返回 2 并报告占用 RunID。最终版本结束后追加的 plan 探测返回 0，证明锁已释放；该探测虽保留 contention 文件名，但实际在运行结束后发生，不能作为最终版本运行中互斥的证据。[最新锁状态](40-joint-ci-baseline-20261111-reports/final/post-plan-lock-status.json)仍为 ready、held=false。

## 验收中修复的问题

1. **指标响应格式**：缓存用量 HTTP 请求默认收到 brpc HTML 页面，导致缺少指标索引。显式请求文本格式，并用模拟 HTML/文本响应的测试覆盖。
2. **MountID 复用**：内核在卸载后复用了 MountID，旧校验误判重挂载。改为确认新进程启动身份、新挂载路径、同主机/文件系统/缓存组，保留 Owned 和非零身份检查。
3. **测试夹具**：64 MiB 矩阵功能测试在 race 下超过其 1 秒预算；测试夹具改用框架允许的 10 秒，首次读取及坏数据断言不变。重挂载集成夹具补齐 PID 和替换挂载路径。
4. **CI 入口**：固定二进制副本、先校验原始 YAML、防止重复键被改写掩盖；输出目录写入有效 YAML，不向配置模式传不兼容的 --output；证据写入失败返回非零。

初始执行 RunID `b267ff9d25f22abb5551c4cd5bf405f9` 因前两项问题未形成基线，并触发 owned 资源隔离。按进程启动身份和资源 journal 完成普通卸载、专用缓存恢复并核查无残留后，才执行 environment recover；原始失败报告、恢复日志和隔离记录全部保留。

初始恢复审计还观察到业务文件系统 ID 10000 的挂载数从 1 变为 4，属于本轮资源外的变化，未操作这些业务挂载。测试文件系统与缓存成员已核验恢复，见 [恢复范围记录](40-joint-ci-baseline-20261111-reports/initial/recovery-scope.json)。最终版本本轮清单则完全一致。

## CI 使用

见 [CI 入口说明](client-cache-integration-ci.md)。配置为 `configs/ci/client-cache-integration.yaml`，环境模板为 `docs/environment-consolidation-20261112/original-environments/40-joint-cache-ci.yaml`。实际验收环境复制模板后改为独立版本目录，保留于 final/environment.yaml。

日常门禁选择 baseline；diagnostic 和 all 的 INCONCLUSIVE 不得映射成成功。始终上传 stdout/stderr、退出码、报告和资源日志。脚本不自动重试失败，也不自动解除隔离。
