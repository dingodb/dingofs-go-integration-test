# 40 集群 Suite 配置迁移

本页下方保留历史迁移说明。当前目录职责及入口以 [Suite README](../configs/suites/README.md) 为准：数据缓存 Group 已迁入 `cache-consistency.yaml`，跨文件编排使用 `configs/runs/regular.yaml`；原有组数和固定端口描述不再代表当前配置。

40 Managed 环境的连接、生命周期和借用的 `client-gn-auto` 缓存组由 [`40-dingostore.yaml`](../configs/environments/40-dingostore.yaml) 提供。环境按 `client1/client2/client3` 将客户端分布到 node40/node41/node42，Group 使用相同名称直接选择实例并配置 Profile。`mount_subdir` 使用 [`40-dingostore-same-host.yaml`](../configs/environments/40-dingostore-same-host.yaml)，其中 `client1/client2` 同在 node40。

| 当前入口 | 配置与用例范围 | 聚合 Suite |
| --- | --- | --- |
| [`single-client-cache-modes.yaml`](../configs/suites/managed/single-client-cache-modes.yaml) | 11 个当前客户端缓存模式 | `single-client-all`（11 组，唯一正式入口） |
| [`cross-client-consistency.yaml`](../configs/suites/managed/cross-client-consistency.yaml) | 8 个普通场景和 4 个重挂载场景；同配置的普通与重挂载用例各有独立 Group | `cross-client-regular-all`（8 组）、`cross-client-restart-all`（4 组）、`writer-reader-baseline-all`（3 组）、`writer-reader-writeback-all`（3 组）、`cross-client-all`（12 组） |

原 `40-cache-mode.yaml` 的 11 套 Profile 与专项 case 保持原顺序。由于当前不要求支持 v1 客户端，旧版二进制的 `local-read-off-v1` 和 `local-read-on-v1` 已从活动配置移除；原配置及报告仍作为历史记录。原 `remote-cache-read` 的有效配置和 `cache.remote_read` 与 `cache-mode-remote-only-fill-true-cto` 相同，现由后者覆盖。原 `40-metadata.yaml` 和 `40-visibility.yaml` 的普通 case 已进入双客户端矩阵。配置相同的普通用例共用一次 Group Session；重挂载和恢复用例仍各占一个独立 Group，但与使用相同 Profile 的普通用例放在同一个双客户端文件中。

两个双客户端远程缓存 Group 也复用 `cache-mode-remote-only-fill-true-cto` Profile；其有效参数与原 `remote-cache-fill` 相同。Profile 名称变更后的报告会记录新的名称与来源摘要，历史报告仍保留原始记录。

当前双客户端场景将原 `test:local-read-off` 的引用改为 `cache-mode-no-cache`。这会把 `cache_store=disk, enable_stage=false` 改为 `cache_store=none, enable_stage=true`。原 `writer-reader-reader-metadata-off` 的双端配置此前也临时改成该模式，与 `writer-reader-baseline` 重复，现已从当前配置中移除；它的 8 个 case 仍在 `writer-reader-baseline` 中。当前配置不提供“关闭读端元数据缓存”的隔离验收，原始配置保留在 `configs/.legacy/`。

双客户端文件的 `suites` 只定义五个聚合入口：`writer-reader-baseline-all` 和 `writer-reader-writeback-all` 分别选择相同角色配置下的普通与重挂载 Group；`cross-client-regular-all` 选择八个普通组；`cross-client-restart-all` 选择四个独立重挂载组；`cross-client-all` 选择全部十二组。每个 Group 都各自 Prepare/Close，四个重挂载 Group 还各自 Restart；Suite 不会让不同 Group 共用正在运行的客户端。

```bash
dingofs-test-runner plan --config configs/suites/managed/single-client-cache-modes.yaml --group cache-mode-no-cache
dingofs-test-runner plan --config configs/suites/managed/cross-client-consistency.yaml --group writer-reader-baseline
dingofs-test-runner plan --config configs/suites/managed/cross-client-consistency.yaml --group writer-reader-baseline-chunk-boundary
dingofs-test-runner plan --config configs/suites/managed/cross-client-consistency.yaml --suite cross-client-restart-all
```

单个 Group 用 `--group` 选择；聚合 Suite 用 `--suite` 选择。运行配置只接受 `version: 3`，`--group` 与 `--suite` 互斥。`configs/.legacy/40-*.yaml` 与既有 JSON 报告保持历史证据，不代表当前入口。一次选择的 PASS 只对应其列出的严格必测项。11 个缓存模式的当前用例仍只证明客户端路径检查，不等于旧参考用例的全部对象存储与缓存服务端指标覆盖。

2026-10-16 移除 v1 场景前配置的 40 节点 `plan`、代表性场景和两个完整聚合 Suite 的实跑结果见[当时的模式矩阵验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-current-mode-matrix-20261016-validation.md)。两个聚合均完成运行，但仍有 FAIL 或 INCONCLUSIVE，严格覆盖没有全部通过。该报告中的 `single-client-all` 为旧版 13 组范围，不代表当前 11 组入口的实跑结果。

2026-10-15 合并后的 40 节点 `plan` 与实跑结果见[双客户端合并验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-dual-client-consolidation-20261015-validation.md)。该报告使用替换前的 Profile，属于历史结果；其中的覆盖版本标签已不用于新报告。

2026-10-15 在此前的三文件布局下运行过三个聚合 Suite，并归档抽样、聚合及重挂载修复前后的报告，详见[历史模式矩阵验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-mode-matrix-20261015-validation.md)。当时的报告包含旧 `dual-client-all` 九组和 `lifecycle-all` 四组。

所有正式 40 套件串行复用这两个实例的端口，单客户端组使用 alpha。重挂载、崩溃恢复和诊断依旧各占独立 Group；上一组未安全清理时不能继续复用。不同测试进程需使用独立资源池。
