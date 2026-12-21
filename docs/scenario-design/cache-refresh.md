# 第六批双端缓存失效与写回可见性

[Suite](../../configs/suites/managed/client/cache.yaml) · [用例与配置](coverage.csv) · [模块索引](../generated/module-index.html)

`cache-refresh` 包含 15 个双端用例，其中 4 个为[第十批共享缓存测试](normal-functions.md)。下表列出其余 11 个版本变更用例，各用例先由 A 写入 64 KiB 的第一版，B 在最终一致性窗口后直接读取两次。A 再发布不同内容的第二版，B 同样直接读取两次。五代用例的第三代在本地读模式下等长覆盖，在共享远端及分层模式下缩短为半长。第四代同名重建为原长，第五代再次等长覆盖。每代均核对两次直接读的完整内容与路径。缩短覆盖将原文件改写为 32 KiB。改名覆盖使用已关闭的独立临时文件。同名重建在删除与创建之间不等待 B 观察到缺失。

| 模块与配置 | 变更用例 | 每代首次直接读取 | 每代复读 |
|---|---|---|---|
| client-cache · dual.local-read.stage-on | [等长覆盖](../../internal/cases/definitions/cache/refresh_local_overwrite.yaml)、[同名重建](../../internal/cases/definitions/cache/refresh_local_recreate.yaml)、[五代覆盖重建](../../internal/cases/definitions/cache/refresh_local_cycles.yaml) | 从对象存储读取 | 本地磁盘命中 |
| client-cache · dual.local-writeback.all-suffixes | [缩短覆盖](../../internal/cases/definitions/cache/refresh_writeback_shorten.yaml)、[改名覆盖](../../internal/cases/definitions/cache/refresh_writeback_replace.yaml) | 写端先确认本地暂存，读端从对象存储读取 | 本地磁盘命中 |
| distributed-cache · dual.shared-remote.fill-on-write | [缩短覆盖](../../internal/cases/definitions/cache/refresh_remote_shorten.yaml)、[改名覆盖](../../internal/cases/definitions/cache/refresh_remote_replace.yaml)、[五代缩短重建](../../internal/cases/definitions/cache/refresh_remote_cycles.yaml) | 远端命中 | 远端命中 |
| distributed-cache · dual.layered-cache | [同名重建](../../internal/cases/definitions/cache/refresh_layered_recreate.yaml)、[改名覆盖](../../internal/cases/definitions/cache/refresh_layered_replace.yaml)、[五代缩短重建](../../internal/cases/definitions/cache/refresh_layered_cycles.yaml) | 远端命中 | 本地磁盘命中 |

## 跨端复用的判定

客户端的远端命中计数记录远端 Get 成功次数。即使缓存成员为该请求读取了对象存储，客户端仍可能记录命中。不能用此计数推断成员冷热状态。常驻组按需读取用例核对写入未主动填充，随后从 B、A 两个挂载分别读取并检查远端服务成功返回的字节。

[临时组 peer-cache 套件](../../configs/suites/managed/distributed-cache/integration.yaml)每个场景独占一个成员。按需复用用例还要求 B 首读时成员未命中且后端 GET 覆盖载荷，随后 A 在同一成员上命中且后端 GET 次数和字节增量均为零。报告中 `joint_phases` 记录客户端证据，`node_reads` 记录节点证据。两种组分批验证，不对跨组可见性作结论。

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

## 2026-12-21 五代本地读缓存专项

[40 环境专项](http://10.220.32.16:8890/view/executions/0dbfda3d192d0e7f750e8dcdf40a1b04)中，`cache.refresh_local_cycles` 通过全部 25 项检查。逐次核对 10 组 `joint_phases` 前后快照，五代首读均只增加 65536 字节对象读取量，复读均只增加 65536 字节本地读取量，远端读取增量均为零。第四代删除后同名重建，第五代在重建后的文件上覆盖。该专项验证发布窗口后的数据与路径，未观察删除与重建间的短暂状态。
