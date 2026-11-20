# 40 集群一致性现场验收（2026-11-05）

状态：50 个实例全部执行完成，18 PASS / 32 FAIL，尚未满足验收要求。没有 ERROR 或清理错误；失败结果均保留，没有放宽缓存参数或 10 秒窗口。

后续已完成[CTO Open 刷新修补与同源对照](40-cto-open-20261105-validation.md)：最终候选严格 CTO 8 项全部通过，客户端单测 536 项通过；截断缩小及元数据默认配置的剩余失败仍保留。本文的 50 项历史结果不重写为修补后结果。

用户确认执行双客户端基线、严格 CTO 验收及既有元数据失败的版本对照。本轮独立目录为 `/home/dingofs/dingofs-test/go-auto-live-20261105-dzpvo6a5`，本地包位于 `/tmp/go-auto-live-20261105-dzpvo6a5/package`。

| 阶段 | 实例 | 结果与约束 |
| --- | ---: | --- |
| 原双客户端基线 | 18 | 9 PASS / 9 FAIL；保留原缓存配置与 10 秒窗口 |
| 严格 CTO | 8 | 4 PASS / 4 FAIL；四种缓存模式均在预热后覆盖失败 |
| 基线元数据复验 | 12 | 1 PASS / 11 FAIL；六个既有失败场景，各重复两轮 |
| 候选元数据复验 | 12 | 4 PASS / 8 FAIL；相同场景、参数和轮次，使用独立候选客户端 |

## 实际核对

通过 `sunjj@10.220.32.40` SSH 查询并确认可用 `sudo -n -u dingofs` 执行命令。共享客户端仍为 `main f018b8dc2`，SHA256 为 `eae964d831cca2aa75edbf3a894e33c8895dcd1e831eb9fdfa8f7c2fa1c8dab2`。没有替换共享二进制或操作已有挂载。

候选补丁已有完整 `test_client` 结果：532 项测试，0 failure / 0 error，包含 4 项新增 DentryCache TTL 回归。见[候选单测摘要](40-consistency-20261105-reports/candidate-unit-test-summary.json)。这些是 11 月 4 日已生成的结果，本轮重新核对。

候选客户端已在远端以同一固定工具链镜像构建，输入归档两端 SHA256 一致。独立候选 SHA256 为 `53a870ab7353351283c34656cef7b01e0541f68da0181e76f6f2699208433254`，版本为 `codex/fix-dentry-cache-ttl-20261104-fe4384a0b-dirty [local]`。候选构建目标成功；包装脚本最后因 `--version` 输出版本后返回 1 而退出 1，不能将该脚本退出码误认为编译失败。见[构建记录](40-consistency-20261105-reports/candidate-build.log)与[构建来源](40-consistency-20261105-reports/candidate-build-provenance.json)。

## 已完成结果

[基线报告](40-consistency-20261105-reports/baseline-report.json)中的失败包括六个既有元数据场景、两个截断场景和单目录创建场景。截断缩小时先读到完整旧数据，随后读到旧长度的“保留前缀加零尾部”，同时 stat 已返回新长度；truncate 到零时曾读到旧长度的全零数据。摘要哈希已通过确定性重建核对，属于当前判定不允许的混合内容状态，不能继续等待后将它掩盖为 PASS。见[失败证据](40-consistency-20261105-reports/baseline-failures.json)。

单目录用例最终看到了 1000 个文件，但完整核验耗时 13.149 秒而超过 10 秒。该耗时包含逐文件读取成本，现有结果不足以将超时单独归因于产品可见性延迟，需要进一步分解测量；本轮保留 FAIL。

[严格 CTO 报告](40-consistency-20261105-reports/strict-cto-report.json)：四种模式的新建文件均通过，预热后同名覆盖均在 v2 首次打开时读到 v1 内容。三个模式还保留旧 mtime。v2 失败后提前结束，因此 v3 的 fsync 覆盖步骤未执行，不能声称已覆盖通过。见[逐模式证据](40-consistency-20261105-reports/strict-cto-failures.json)。

前两套件共七组均已关闭；阶段间审计确认本轮进程、挂载、监听端口与活跃客户端身份均为空，原有三个挂载保留。

## 元数据版本对照

| 场景 | 基线两轮 | 候选两轮 |
| --- | --- | --- |
| rename_visibility | FAIL / FAIL | FAIL / FAIL |
| negative_dentry_create_publish | FAIL / FAIL | FAIL / PASS |
| negative_dentry_rename_publish | FAIL / PASS | FAIL / PASS |
| rename_recreate_old_visibility | FAIL / FAIL | PASS / PASS |
| batch_namespace_visibility | FAIL / FAIL | FAIL / FAIL |
| directory_tree_rename_visibility | FAIL / FAIL | FAIL / FAIL |

候选的目录树场景两轮均通过改名观察，随后在清理删除阶段超时；基线两轮在改名观察阶段即失败。候选的批量场景第一轮在 10.237 秒观察到全部目标路径状态，仍超过 10 秒，保留 FAIL；第二轮仍存在旧路径。不能仅凭汇总通过数判定 TTL 补丁已经解决默认配置一致性。

见[基线元数据报告](40-consistency-20261105-reports/metadata-baseline-report.json)、[候选元数据报告](40-consistency-20261105-reports/metadata-candidate-report.json)及[逐轮对照](40-consistency-20261105-reports/metadata-comparison.json)。8 份两版本、两轮、双角色的[运行时参数核对](40-consistency-20261105-reports/metadata-runtime-check.json)确认：dentry/inode TTL 均为 10，FUSE attr/entry 均为 1，readdir 缓存开启，其他所选数据缓存参数也相同。这些是启动时快照。

最终 11 组均已关闭，26 个已跟踪客户端身份均不再活跃；本轮进程、挂载与监听端口为空，原有三个挂载保持，且共享客户端 SHA256 与运行前一致。见[最终清理审计](40-consistency-20261105-reports/final-cleanup-audit.json)、[执行状态](40-consistency-20261105-reports/final-run-status.json)和[核验结果](40-consistency-20261105-reports/verification.json)。

## 下一步处理顺序

1. 优先定位严格 CTO 的预热后覆盖：无本地数据缓存模式也失败，不能只调查磁盘或远程缓存。源码中 `MDSMetaSystem::Open` 命中 inode 后可发起 `AsyncOpen` 并先返回，且依据缓存 mtime 决定 `keep_cache`；这是需用回归和跟踪验证的线索，尚非本轮证明的唯一根因。重点检查重新打开时元数据刷新与内核页缓存失效是否先于读取。
2. 继续处理默认缓存下的跨客户端 rename/delete 失效链路和端到端时间预算。TTL 边界补丁有局部改善，仍不能满足全部 10 秒契约；需要保留每个阶段的路径、inode 和目录项证据。修复归因或发布前应补同提交、同构建模式的对照。
3. 将两个截断的混合内容状态作为独立产品回归，核查新长度、chunk/slice 视图与内核缓存更新次序；当前证据不等同于证明持久化数据损坏。
4. 分解单目录用例的逐文件校验成本与可见性等待，解决测量归因问题，保留本次超时原始结果。产品修复后重跑严格 CTO 的 v2/v3，并补齐本轮未执行的 v3 fsync 覆盖。

## 初始阻塞及恢复

初次上传报 `socket: Operation not permitted`，仅创建空目录。用户通知就绪后，重新上传成功；本地 Docker 仍受限，因此改在远端使用固定镜像构建。运行前已通过包哈希、端口与挂载审计，38 项现有基线计划和 12 项候选计划均 READY。元数据生成配置原含不支持的 YAML 别名，已展开成独立列表，未改动场景与阈值。

候选基于 `fe4384a0b`、Debug `-g1 -O0`，现场基线为 `f018b8dc2`、RelWithDebInfo；两者不是同提交、同构建模式的单补丁 A/B，不能将通过数差异全部归因于 TTL 补丁。候选仅运行了元数据对照，基线和严格 CTO 的结果对应原现场客户端。

本轮[逐实例结果 CSV](40-consistency-20261105-results.csv)、[输入配置](40-consistency-20261105-reports/inputs/configs/suites/40-strict-cto.yaml)、[清单](40-consistency-20261105-reports/manifest.json)、[预检脚本](40-consistency-20261105-reports/preflight.py)和[执行摘要](40-consistency-20261105-reports/execution-status.json)已保存。完整运行证据包位于 `/tmp/go-auto-live-20261105-dzpvo6a5/evidence.tar.gz`。清单用于匹配完整测试包；仓库证据目录不包含测试器和客户端二进制，不能直接当作可运行包。
