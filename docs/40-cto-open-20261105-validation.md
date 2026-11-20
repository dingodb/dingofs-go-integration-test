# CTO 重新打开刷新修补与验证（2026-11-05）

本轮处理上一轮验收发现的“预热后覆盖，首次重新打开仍读到旧数据”。保留默认缓存参数和严格首轮判定，仅运行独立候选客户端，未替换共享部署。

本轮修补和复验已完成：同源控制严格 CTO 为 4 PASS / 4 FAIL，最终候选为 8 PASS；完整客户端单测 536 PASS。最终数据回归 4 PASS / 1 FAIL，元数据两轮复验 4 PASS / 8 FAIL，整体分布式文件系统一致性尚未全部通过。

## 改动

源码副本位于 `/tmp/dingofs-cto-open-20261105-e3bxolgw/worktree`，基于此前 `fe4384a0b` 的 TTL-only 补丁。原产品 main 与先前本地 TTL 工作树未修改。

- Open 不再在缓存命中后发起 AsyncOpen 并提前返回；等待既有 DoOpen 刷新完成，再依据新 inode mtime 决定 keep_cache，传播失败并清理未返回的句柄。
- Open 的 chunk 预取可能有界且省略已缓存 chunk；成功刷新后清除 inode 的 warmup read cache，并失效 ChunkSet 的读取完成标记，再合并返回 chunks。保留待提交、提交中切片和 flush checkpoint。
- 增加真实 Open RPC 回归，覆盖刷新失败、成功响应省略 chunk64、已有 writer 的 staged 写入与 checkpoint、失败后保留已有句柄。

完整[源码补丁](40-cto-open-20261105-reports/cto-open-refresh-complete.patch)与[独立审查](40-cto-open-20261105-reports/review.md)已保存。每次打开增加同步 MDS 请求及读取缓存重新验证，性能代价尚未量化，不能据此直接推广共享部署。

## 验证进度

| 阶段 | 结果 |
| --- | --- |
| 初始新增单测 RED | 旧实现返回虚假成功并保留句柄，1 FAIL |
| 同步刷新单测 GREEN | 1 PASS |
| 同步刷新完整 test_client | 533 PASS |
| 同源 TTL-only 控制严格 CTO | 4 PASS / 4 FAIL |
| 同步刷新严格 CTO | 8 PASS，四模式 v2/v3 均已执行 |
| 同步刷新核心数据回归 | 3 PASS / 2 FAIL，截断问题保留 |
| 遗漏 chunk 回归 RED | 2 PASS / 2 FAIL，实际返回旧 version1/slice1 |
| 最终候选目标单测 | 4 PASS，真实 RPC 覆盖遗漏 chunk 与待提交写入 |
| 最终候选完整 test_client | 536 PASS，0 failure / 0 error |
| 最终候选构建 | 成功，SHA256 `a933ddfd7b8695a73c02735e7f472df829c80f677cc30f4969ede74994e4866b` |
| 最终候选严格 CTO | 8 PASS，四模式 v2 close-only / v3 fsync+close 均已执行，suite_complete=true |
| 最终候选核心数据回归 | 4 PASS / 1 FAIL，截断缩小仍读到旧长度与零尾部 |
| 最终候选元数据复验 | 4 PASS / 8 FAIL，默认参数下仍未满足全部 10 秒契约 |

控制与候选使用同一 TTL-only 源码基线、同一固定 Eureka 镜像、Debug `-g1 -O0`、真实 SDK；控制 SHA256 为 `53a870ab7353351283c34656cef7b01e0541f68da0181e76f6f2699208433254`，同步刷新候选为 `b2907ceedeb53db77c15a34f094d69cf64fca0338b19eb606995528b48628115`。增加遗漏 chunk 失效后的最终候选已独立重新验证，没有沿用中间二进制的通过结论。

最终候选 SHA256 为 `a933ddfd7b8695a73c02735e7f472df829c80f677cc30f4969ede74994e4866b`。最终现场结果对应此二进制，编译源码两文件的远端哈希也与本地补丁一致。见[源码来源](40-cto-open-20261105-reports/source-manifest.json)、[完整单测摘要](40-cto-open-20261105-reports/final-unit-summary.json)、[控制报告](40-cto-open-20261105-reports/cto-control-report.json)和[最终 CTO 报告](40-cto-open-20261105-reports/cto-final-report.json)。v1、v2、v3 的必要内容检查在四种模式下全部执行并通过。

## 最终数据与元数据结果

核心数据中，`truncate_visibility` 仍失败：4 MiB 文件截断为 1 MiB + 1 后，读端读到 4 MiB 的“保留前缀加零尾部”。`truncate_append_visibility`、append、fsync、unlink/recreate 本轮均通过。中间候选的截断后重写追加曾失败，单轮最终通过不足以证明该场景稳定修复，历史失败保留。见[最终数据报告](40-cto-open-20261105-reports/data-final-report.json)。

| 元数据场景 | 第一轮 | 第二轮 |
| --- | --- | --- |
| rename_visibility | FAIL（删除） | FAIL（改名） |
| negative_dentry_create_publish | FAIL（删除） | PASS |
| negative_dentry_rename_publish | FAIL（删除） | PASS |
| rename_recreate_old_visibility | FAIL（改名） | PASS |
| batch_namespace_visibility | FAIL（清理） | PASS |
| directory_tree_rename_visibility | FAIL（清理） | FAIL（清理） |

元数据汇总仍是 4 PASS / 8 FAIL，阶段与轮次存在波动，不能宣称这次 Open 修补解决了 rename/delete 一致性。见[最终元数据报告](40-cto-open-20261105-reports/metadata-final-report.json)与[保留的失败证据](40-cto-open-20261105-reports/final-failures.json)。

## 参数、清理与证据

32 份[启动参数快照](40-cto-open-20261105-reports/runtime-flag-check.json)均保留 dentry/inode TTL=10、FUSE attr/entry=1；控制、同步刷新、最终 CTO 各组对应角色的缓存、writeback、keep_cache、auto_inval_data、direct_io 等所选参数一致。未用关缓存或放宽阈值获取通过。

本轮包括控制、中间版本及最终版本共 46 个实例，逐例数量与清单一致，通过项的必要检查齐全，无 ERROR 或清理错误。16 组全部关闭，32 个已跟踪客户端身份不再活跃，本轮进程、挂载、端口为空；原有三个挂载保留，共享客户端 SHA256 仍为 `eae964d831cca2aa75edbf3a894e33c8895dcd1e831eb9fdfa8f7c2fa1c8dab2`。原产品此前 17 个文件和先前本地 TTL 工作树的 3 个相关文件哈希保持。

见[逐例 CSV](40-cto-open-20261105-results.csv)、[核验摘要](40-cto-open-20261105-reports/verification.json)、[阶段清理](40-cto-open-20261105-reports/final-sequence.json)、[最终审计](40-cto-open-20261105-reports/final-cleanup-audit.json)和[最终二进制哈希](40-cto-open-20261105-reports/final-audit-and-binary-hashes.txt)。独立审查在修正遗漏 chunk 后 Critical/Important 均为 0；active committing task 的专项身份回归是仍记录的 Minor 覆盖机会，现有完整单测已通过。

## 保留问题

下一步优先定位截断缩小后的长度可见性，以及 rename/delete 的旧路径、旧目录项失效链路。保留默认参数，区分缓存等待与一轮验证自身耗时。严格 CTO 现有现场覆盖为 1 MiB 同长度覆盖与新建文件；遗漏 chunk、共享句柄和待提交写入另外有真实 RPC 单测，不能把这些结果推导成任意文件长度变化、任意并发历史都正确。共享部署前还需量化新增同步 Open 与缓存重新验证的时延及 MDS 请求成本。

本轮临时目录 `/tmp/dingofs-cto-open-20261105-e3bxolgw`，现场独立目录 `/home/dingofs/dingofs-test/dingofs-cto-open-20261105-e3bxolgw`。完整构建与运行证据分别归档为本地临时目录中的 `build-evidence.tar.gz` 和 `live-evidence.tar.gz`；仓库内保留补丁、输入、报告与核验摘要，不包含二进制。

后续新增四类严格 CTO 变更（缩小、扩展补零、追加、跨 chunk 局部写），四模式新增16实例全部通过；与原8实例合计24PASS。详见[2026-11-06 验证报告](40-strict-cto-mutations-20261106-validation.md)。
