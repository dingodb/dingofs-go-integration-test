# Dentry TTL 边界修补与验证（2026-11-04）

本轮按用户确认的范围保留默认缓存参数，只修复 DentryCache 两个读取接口的零 TTL 与精确到期语义。该补丁不代表默认配置已满足跨客户端端到端 10 秒可见性契约。

## 改动与范围

产品基线为 `fe4384a0b4898fd1085d4f5cf110785e9d243586`，隔离分支为 `codex/fix-dentry-cache-ttl-20261104`，工作树位于 `/tmp/dingofs-cache-ttl-fix-20261104-tpb6ap7_/worktree`。没有在原 main 上实施修补。

- `Get` 与 `ListFile` 各读取一次当前 dentry TTL；TTL 为零时分别直接返回未命中和空列表，包括条目时间戳因时钟回退位于未来的情形。
- 正 TTL 的新鲜度判断从 `now <= last_fresh + TTL` 改为 `now < last_fresh + TTL`；恰好到期不再命中。
- 保留原秒级时间戳、Shard 锁、默认参数、inode/FUSE 策略和 Put/Delete/CleanExpired 路径。测试 peer 只在写锁内控制缓存条目时间戳，没有增加生产时钟接口或通知机制。

补丁仅涉及 `dentry_cache.cc`、头文件的测试友元声明和一个新测试文件。[完整补丁](40-dentry-ttl-20261104-reports/dentry-cache-ttl-boundary.patch) 已通过固定基线上的应用检查；[文件与补丁哈希](40-dentry-ttl-20261104-reports/patch-manifest.json) 可用于复核。

## 验证

| 验证项 | 实际结果 |
| --- | --- |
| 真实缓存及依赖，修补前回归 | 4 项中 2 PASS / 2 FAIL，失败项为零 TTL 与精确到期 |
| 同一目标，修补后回归 | 4 PASS |
| 完整 `test_client` | 532 项通过，0 failure / 0 error，包含 4 项新增 TTL 回归 |
| 候选客户端现场验证 | 11 月 5 日完成：12 项元数据复验，4 PASS / 8 FAIL，默认参数下尚未通过验收 |
| 独立只读审查 | Critical / Important / Minor 均无 |
| 原 main 与已有改动 | 已核对状态及 17 个文件哈希一致 |

新回归调用真实 Get/ListFile，覆盖零 TTL、精确到期、有效期内命中、目录与过期项过滤、同名 Put 刷新。精确边界采样会检测是否跨秒，避免将调度越界当成正确过期。[修补前日志](40-dentry-ttl-20261104-reports/cache-red.log)、[修补后日志](40-dentry-ttl-20261104-reports/cache-green.log)、[审查记录](40-dentry-ttl-20261104-reports/review.md) 已保存。

完整工程已重新 configure，生成的编译清单已纳入新测试，且没有定义 NDEBUG。[编译清单核对](40-dentry-ttl-20261104-reports/full-build-test-inclusion.json) 不代替完整测试运行结果。

工具链使用内部 Harbor 的固定 CI 镜像 `harbor.zetyun.cn/dingofs/dingo-eureka@sha256:cf27bec42a172c5a9ea6f693c57b3435c43200a57057b1b9bcc8b6a9f7321efd`，GCC 13.3.1、CMake 3.30.1。完整客户端采用 Debug / `-g1 -O0`，保留断言。容器无网络，产品源码与 Git 元数据均只读挂载。真实 SDK 固定为 `1d6c98788531ab7fb1112b39d6447d0b221fa6cb`，产品 proto 固定为 `c6744f77d01727857c25838d872dac56231a4fad`；没有以桩依赖绕过构建。

完整目标首次链接因 Folly 引用 `gflags_static`、其他依赖引用 `gflags::...`，而配置只加载后一组导出而失败。验证环境随后加载镜像自带的两组官方 CMake 导出，均指向真实 `libgflags.a`，再完成链接及 532 项测试；产品 CMake 和三文件补丁未改。见 [构建脚本](40-dentry-ttl-20261104-reports/validate-client.sh)、[导出配置](40-dentry-ttl-20261104-reports/gflags-both-exports.cmake) 与 [完整测试摘要](40-dentry-ttl-20261104-reports/client-test-summary.json)。

## 一致性结论的边界

本轮直接证明的是 dentry 读取在 TTL=0 和 `age == TTL` 时不再返回缓存。秒级计时、inode 缓存和 FUSE 缓存仍然参与可见性时序，因此不能从这四个测试推导默认配置的端到端 10 秒保证。此前默认参数下的失败、诊断用零 TTL Profile 和框架的 10 秒断言均继续保留。

后续[现场验收与版本对照](40-consistency-20261105-validation.md)保留了默认缓存参数，基线为 1 PASS / 11 FAIL，候选为 4 PASS / 8 FAIL。比较的提交与构建模式不同，不构成单补丁因果证明；仍须继续处理端到端一致性，不能仅凭单元测试通过发布为完整修复。

原产品工作区的保护核对见 [状态及哈希核对](40-dentry-ttl-20261104-reports/original-preservation-check.json)。本轮构建、日志和现场准备文件集中在 `/tmp/dingofs-cache-ttl-fix-20261104-tpb6ap7_/`。

## 恢复后收尾（2026-11-06）

已重新读取完整单测 XML，并核对原 main 分支、HEAD、完整状态、17 个原有修改文件、三个 TTL 补丁文件及补丁哈希，均与保存值一致。[恢复核对](40-dentry-ttl-20261104-reports/recovery-preservation-check-20261106.json) 已归档。独立候选实际由 11 月 5 日的后续批次构建与运行；本地原先准备的 14 项测试包未执行，不计入现场结果。本轮计划的修补、测试、审查、现场验证和证据交付均已完成。

后续产品修补和现场进展见 [跨层缓存有效期报告](40-cache-budget-20261105-validation.md) 与 [操作时序重放报告](40-operation-timing-20261105-validation.md)。较新候选已有更多通过结果，但此前六个 10 秒边界 FAIL 仍未闭环；本轮收尾不改变这些历史判定。
