# 第六批双端缓存失效与写回可见性

[Suite](../../configs/suites/managed/client/cache.yaml) · [用例与配置](coverage.csv) · [模块索引](../generated/module-index.html)

`cache-refresh` 包含 8 个双端用例。每个用例先由 A 写入 64 KiB 的第一版，B 在最终一致性窗口后直接读取两次。A 再发布不同内容的第二版，B 同样直接读取两次。缩短覆盖将原文件改写为 32 KiB。改名覆盖使用已关闭的独立临时文件。同名重建在删除与创建之间不等待 B 观察到缺失。

| 模块与配置 | 变更用例 | 每代首次直接读取 | 每代复读 |
|---|---|---|---|
| client-cache · dual.local-read.stage-on | [等长覆盖](../../internal/cases/definitions/cache/refresh_local_overwrite.yaml)、[同名重建](../../internal/cases/definitions/cache/refresh_local_recreate.yaml) | 从对象存储读取 | 本地磁盘命中 |
| client-cache · dual.local-writeback.all-suffixes | [缩短覆盖](../../internal/cases/definitions/cache/refresh_writeback_shorten.yaml)、[改名覆盖](../../internal/cases/definitions/cache/refresh_writeback_replace.yaml) | 写端先确认本地暂存，读端从对象存储读取 | 本地磁盘命中 |
| distributed-cache · dual.shared-remote.fill-on-write | [缩短覆盖](../../internal/cases/definitions/cache/refresh_remote_shorten.yaml)、[改名覆盖](../../internal/cases/definitions/cache/refresh_remote_replace.yaml) | 远端命中 | 远端命中 |
| distributed-cache · dual.layered-cache | [同名重建](../../internal/cases/definitions/cache/refresh_layered_recreate.yaml)、[改名覆盖](../../internal/cases/definitions/cache/refresh_layered_replace.yaml) | 远端命中 | 本地磁盘命中 |

## 执行

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
env40=.local/40-metadata-writers.yaml
suite=configs/suites/managed/client/cache.yaml
"$runner" cases list --tag cache-refresh
"$runner" plan --dry-run --environment "$env40" --config "$suite" --suite cache-refresh
"$runner" run --environment "$env40" --config "$suite" --suite cache-refresh --keep-report
```

40 环境使用站点锁和私有动态卷清单。远端与分层测试借用已有缓存组，两个客户端须绑定同一组。客户端独立挂载，各配置组串行运行。单项复测可追加 `--case cache.refresh_layered_replace`。

## 判读

- 直接读逐次核对返回长度和完整字节。任意一次旧数据、混版或短读均失败。每个版本保留 first 和 repeat 两份测量。
- 路径证据在 JSON 的 `joint_phases` 中按步骤关联。对象回源要求对象读取增量覆盖载荷，本地和远端读取字节均不增加。本地命中要求本地加载覆盖载荷，远端和对象读取不增加。远端命中要求远端读取覆盖载荷、命中增加、未命中不增加，本地和对象读取不增加。写回另查 A 的 stage 增量及无远端填充或暂存。
- 测量前比较相邻指标样本。首读可能触发异步填充，本地复读前最多等待十个采样间隔以取得一个稳定窗口。只轮询指标，不重跑文件读取。指标缺失、身份变化、计数器重置或持续繁忙均不能记为通过。
- 这些证据反映客户端计数器的变化，无法证明特定远端成员的磁盘命中。写回测试验证暂存和跨端可见性，不覆盖掉电持久性。回源测试覆盖正常缓存未命中。节点异常降级另见 [D28 独立组 fault 套件](../../configs/suites/managed/distributed-cache/integration.yaml)，该专项使用独占成员和单独的进程故障权限。

## 2026-12-17 在 40-dingofs 的验证

[首轮报告](../../output/runs/90952b788286b3c7cfb23a90bbaf49dc/report.html)中两项纯远端场景通过。其余六项在本地复读前检测到后台计数变化，结果未判定。首次读取返回的内容正确。修订后在本地复读前等待连续两个稳定样本，未改变被测读取次数、内容期望或命中判据。首轮三个保留卷在确认挂载和进程回收后按创建记录清理，另一卷由框架自动回收。

[本地反例测试](../../internal/cases/cache_invalidation_test.go)覆盖旧版本回流、绕过目标缓存、暂存缺失、命中计数缺失、指标不可用、计数器重置及后台填充。在模拟成员离线和恢复两处分别注入旧版本，验证 D28 在相应阶段报错并恢复模拟成员。未对 40 集群执行故障注入。

[复验报告](../../output/runs/87e44aaa31c28ea151b1d59f5eb28857/report.html)记录了 16:13 至 16:19 的执行，耗时 6 分 14 秒。8 个用例、48 个步骤全部通过。逐项核对了 32 次完整读取（8 次对象回源、12 次本地命中、12 次远端命中）和 4 次写回暂存。命中判定依据客户端指标，未验证缓存服务端的物理磁盘访问。结果只覆盖每版关闭后等待 10 秒再读的场景。

复验使用的测试执行器 SHA-256 为 `8bbab16cd0187748dd2d655ba5efa90f5efdc79bae19c8ecc19490d8e537b6c7`。审计确认 8 项通过，4 个临时卷均已自动删除。40、41、42 节点未残留本次挂载和辅助进程，环境锁已释放，借用缓存组仍在。两份报告路径相对于本地工作区，报告保存在 output 目录。
