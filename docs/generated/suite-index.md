# Suite 与 Run 入口索引

> 由 `go run ./cmd/dingofs-test-runner-suite-doc` 生成。用 `--check` 检查是否过期。只做离线解析，执行前仍需核实环境、能力和权限。

共 95 个正式 Suite、22 份常规 Run，9 份开发自测 Run 和 5 份缓存矩阵 Run。按目标选择见[选择指南](../suite-selection.md)，逐项配置见[覆盖清单](suite-coverage.md)。可用 `suites find --case ID` 查询某个用例进入哪些常规 Run。

## Run

任务含重复执行、观察和能力缺口。观察项和暂不支持项单独计数。v1、v2 的批次按执行 Group 统计，v3 按编排选择统计，一个选择可含多个 Group。初始挂载为预估的 Managed 挂载次数。客户端数为单个 Group 的最大值，并发时还需按计划核对资源。

| Run | 参考环境 | Case / 场景 / 任务 | 批次 / 初始挂载 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| [full](../../configs/runs/full.yaml) v3 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 298 / 458 / 466 | 68 / 358 | 8 / 7 | 3 | `dedicated-fs`<br>`local-disk`<br>`local-writer`<br>`pool=capacity-tests`<br>`pool=lifecycle-tests`<br>`pool=member-tests`<br>`rsync`<br>`same-host`<br>`shared`<br>`tar` | `--allow-disk-fixture`<br>`--allow-filesystem-control`<br>`--allow-process-fault` |
| [regular](../../configs/runs/regular.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 71 / 104 / 104 | 27 / 42 | 0 / 0 | 3 | `shared`<br>`tar` | — |
| [release](../../configs/runs/release.yaml) v3 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 289 / 443 / 451 | 64 / 342 | 0 / 0 | 3 | `dedicated-fs`<br>`local-disk`<br>`local-writer`<br>`pool=capacity-tests`<br>`pool=lifecycle-tests`<br>`pool=member-tests`<br>`rsync`<br>`same-host`<br>`shared`<br>`tar` | `--allow-disk-fixture`<br>`--allow-filesystem-control`<br>`--allow-process-fault` |
| [smoke](../../configs/runs/smoke.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 11 / 16 / 16 | 5 / 10 | 0 / 0 | 2 | `shared` | — |
| [cache/capacity](../../configs/runs/cache/capacity.yaml) v3 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 2 / 2 | 1 / 0 | 0 / 0 | 0 | `local-disk`<br>`pool=capacity-tests` | `--allow-disk-fixture` |
| [cache/consistency](../../configs/runs/cache/consistency.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 25 / 45 / 45 | 19 / 50 | 0 / 0 | 3 | `shared` | — |
| [cache/observation](../../configs/runs/cache/observation.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 3 / 3 | 3 / 7 | 0 / 0 | 3 | `pool=lifecycle-tests` | — |
| [client/baseline](../../configs/runs/client/baseline.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 13 / 15 / 15 | 8 / 15 | 0 / 0 | 2 | `shared`<br>`tar` | — |
| [client/integration](../../configs/runs/client/integration.yaml) v2 | [16-tikv](../../configs/environments/16-tikv.yaml) | 90 / 90 / 90 | 24 / 26 | 0 / 0 | 3 | `pool=member-tests`<br>`pool=remote-only-test`<br>`same-host` | `--allow-process-fault` |
| [client/p0](../../configs/runs/client/p0.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 9 / 9 / 9 | 6 / 12 | 0 / 0 | 3 | `rsync`<br>`shared` | — |
| [client/supplement](../../configs/runs/client/supplement.yaml) v4 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 4 / 4 | 4 / 8 | 0 / 0 | 2 | — | — |
| [fault/diagnostics](../../configs/runs/fault/diagnostics.yaml) v3 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 8 / 8 | 1 / 16 | 8 / 0 | 2 | `local-writer`<br>`shared` | `--allow-process-fault` |
| [fault/process-fault](../../configs/runs/fault/process-fault.yaml) v1 | [templates/local-fault](../../configs/environments/templates/local-fault.yaml) | 4 / 7 / 7 | 7 / 13 | 0 / 0 | 2 | `local-writer`<br>`pool=lifecycle-tests`<br>`shared` | `--allow-process-fault` |
| [fault/worker-process-fault](../../configs/runs/fault/worker-process-fault.yaml) v3 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 4 / 7 / 7 | 2 / 13 | 0 / 0 | 2 | `local-writer`<br>`pool=lifecycle-tests`<br>`shared` | `--allow-process-fault` |
| [io/full](../../configs/runs/io/full.yaml) v2 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 86 / 140 / 140 | 59 / 120 | 0 / 0 | 3 | `shared` | — |
| [io/p0](../../configs/runs/io/p0.yaml) v2 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 74 / 123 / 123 | 57 / 115 | 0 / 0 | 3 | `shared` | — |
| [metadata/full](../../configs/runs/metadata/full.yaml) v2 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 106 / 151 / 151 | 52 / 108 | 0 / 0 | 3 | `pool=lifecycle-tests`<br>`rsync`<br>`same-host`<br>`shared`<br>`tar` | — |
| [metadata/p0](../../configs/runs/metadata/p0.yaml) v2 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 97 / 141 / 141 | 50 / 104 | 0 / 0 | 3 | `pool=lifecycle-tests`<br>`rsync`<br>`same-host`<br>`shared`<br>`tar` | — |
| [startup/full](../../configs/runs/startup/full.yaml) v4 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 8 / 24 / 24 | 18 / 15 | 0 / 0 | 1 | `pool=lifecycle-tests`<br>`pool=member-tests` | — |
| [startup/recovery](../../configs/runs/startup/recovery.yaml) v4 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 3 / 3 | 2 / 0 | 0 / 0 | 0 | `pool=member-tests` | `--allow-process-fault` |
| [startup/regression](../../configs/runs/startup/regression.yaml) v4 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 7 / 16 / 16 | 12 / 10 | 0 / 0 | 1 | `pool=lifecycle-tests`<br>`pool=member-tests` | — |
| [startup/smoke](../../configs/runs/startup/smoke.yaml) v4 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 4 / 6 / 6 | 6 / 4 | 0 / 0 | 1 | `pool=lifecycle-tests`<br>`pool=member-tests` | — |
| [selftest/extended](../../configs/runs/selftest/extended.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 57 / 57 / 57 | 5 / 9 | 0 / 0 | 3 | `same-host` | — |
| [selftest/full](../../configs/runs/selftest/full.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 19 / 19 / 19 | 5 / 9 | 0 / 0 | 3 | `same-host` | — |
| [selftest/quick](../../configs/runs/selftest/quick.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 6 / 6 / 6 | 1 / 2 | 0 / 0 | 2 | `same-host` | — |
| [selftest/recovery](../../configs/runs/selftest/recovery.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 / 1 | 1 / 2 | 0 / 0 | 2 | `same-host` | — |
| [selftest/regression](../../configs/runs/selftest/regression.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 52 / 52 / 52 | 1 / 2 | 0 / 0 | 2 | `same-host` | — |
| [selftest/smoke-cache-consistency](../../configs/runs/selftest/smoke-cache-consistency.yaml) v2 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 21 / 29 / 29 | 18 / 27 | 0 / 0 | 2 | `pool=lifecycle-tests`<br>`shared` | — |
| [selftest/smoke-distributed-cache](../../configs/runs/selftest/smoke-distributed-cache.yaml) v2 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 15 / 20 / 20 | 9 / 14 | 0 / 0 | 2 | `pool=lifecycle-tests`<br>`shared` | — |
| [selftest/smoke](../../configs/runs/selftest/smoke.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 2 / 2 | 1 / 1 | 0 / 0 | 1 | — | — |
| [selftest/standard](../../configs/runs/selftest/standard.yaml) v1 | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 16 / 16 / 16 | 3 / 6 | 0 / 0 | 3 | `same-host` | — |

`shared` 表示已有共享缓存，`pool=` 标明需要的隔离池。`local-writer` 需要本机控制写端，`local-disk` 需要节点本地磁盘夹具。通用 `fault/process-fault` 借用本机示例离线解析。40 集群用 `fault/worker-process-fault` 路由到本地写端。`same-host` 要求多端同机，`dedicated-fs` 要求专用测试文件系统。详见[资源使用策略](../resource-usage.md)。

## 缓存矩阵 Run

v4 按场景 ID 扣除基线已有项，只执行剩余任务。下表单独统计，不计入常规 Run 或发布门槛。详见[缓存补测指南](../../configs/runs/cache/README.md)。

| Run | 参考环境 | 基线 | 目标 / 已有 | 本次用例 / 任务 | 批次 / 初始挂载 | 资源与工具 | 执行授权 |
| --- | --- | --- | ---: | ---: | ---: | --- | --- |
| [cache/all](../../configs/runs/cache/all.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 无 | 101 / 0 | 20 / 101 | 12 / 29 | `shared` | — |
| [cache/daily](../../configs/runs/cache/daily.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | [regular](../../configs/runs/regular.yaml) | 46 / 10 | 9 / 36 | 5 / 10 | `shared` | — |
| [cache/full](../../configs/runs/cache/full.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | [full](../../configs/runs/full.yaml) | 101 / 22 | 20 / 79 | 11 / 27 | `shared` | — |
| [cache/pr](../../configs/runs/cache/pr.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | [smoke](../../configs/runs/smoke.yaml) | 8 / 6 | 2 / 2 | 1 / 2 | `shared` | — |
| [cache/release](../../configs/runs/cache/release.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | [release](../../configs/runs/release.yaml) | 101 / 22 | 20 / 79 | 11 / 27 | `shared` | — |

## Suite

按参考环境过滤不适用组合，保留尚需执行授权、节点路由或能力支持的任务。Run 栏表示至少选中一项，部分入口仅选特定 Profile 或用例。`release` 按冻结清单排除观察项和能力缺口。


### application

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [application/tools#tools](../../configs/suites/application/tools.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 3 | 0 / 0 | 2 | `rsync`<br>`tar` | — | `full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |

### cache

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [cache/capacity#integration](../../configs/suites/cache/capacity.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 4 | 0 / 0 | 0 | `pool=capacity-tests` | — | `full`<br>`release` |
| [cache/capacity#privileged-integration](../../configs/suites/cache/capacity.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 2 | 0 / 0 | 0 | `local-disk`<br>`pool=capacity-tests` | `--allow-disk-fixture` | `cache/capacity`<br>`full`<br>`release` |
| [cache/eviction#bounded-capacity](../../configs/suites/cache/eviction.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [cache/expiry#cache-data-expiry](../../configs/suites/cache/expiry.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 2 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [cache/fallback#fault](../../configs/suites/cache/fallback.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 2 | 0 / 0 | 2 | `pool=lifecycle-tests` | `--allow-process-fault` | `fault/process-fault`<br>`fault/worker-process-fault`<br>`full`<br>`release` |
| [cache/fill-policy#integration](../../configs/suites/cache/fill-policy.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 10 / 10 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [cache/fill-policy#isolated-clients](../../configs/suites/cache/fill-policy.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 7 / 7 | 0 / 0 | 2 | `pool=lifecycle-tests` | — | `full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [cache/fill-policy#node-read](../../configs/suites/cache/fill-policy.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [cache/fill-policy#smoke](../../configs/suites/cache/fill-policy.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 4 / 4 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [cache/invalidation#cache-refresh](../../configs/suites/cache/invalidation.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 5 / 16 | 0 / 0 | 2 | `shared` | — | `full`<br>`release` |
| [cache/isolation#peer-cache](../../configs/suites/cache/isolation.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 4 / 4 | 0 / 0 | 2 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [cache/layered#cache-layered-read](../../configs/suites/cache/layered.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 1 | `shared` | — | `client/baseline`<br>`full`<br>`release` |
| [cache/local-hit#local-read](../../configs/suites/cache/local-hit.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 1 | — | — | — |
| [cache/local-invalidation#cache-local-invalidation](../../configs/suites/cache/local-invalidation.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 7 | 0 / 0 | 1 | — | — | `full`<br>`regular`<br>`release` |
| [cache/member-lifecycle#integration](../../configs/suites/cache/member-lifecycle.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 19 / 26 | 0 / 0 | 2 | `pool=member-tests`<br>`pool=remote-only-test`<br>`same-host` | `--allow-process-fault` | `client/integration` |
| [cache/member-lifecycle#smoke](../../configs/suites/cache/member-lifecycle.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 1 / 1 | 0 / 0 | 1 | — | — | — |
| [cache/member#integration](../../configs/suites/cache/member.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 8 | 0 / 0 | 0 | `pool=member-tests` | `--allow-process-fault` | `full`<br>`release` |
| [cache/node-startup#node-startup](../../configs/suites/cache/node-startup.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 6 | 0 / 0 | 0 | `pool=member-tests` | — | `full`<br>`release`<br>`startup/full`<br>`startup/regression`<br>`startup/smoke` |
| [cache/read-path#cache-read-path](../../configs/suites/cache/read-path.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 11 / 33 | 0 / 0 | 1 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`regular`<br>`release` |
| [cache/startup-compatibility#startup-compatibility](../../configs/suites/cache/startup-compatibility.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 12 / 12 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `startup/full`<br>`startup/regression`<br>`startup/smoke` |
| [cache/startup-recovery#startup-recovery](../../configs/suites/cache/startup-recovery.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 3 | 0 / 0 | 0 | `pool=member-tests` | `--allow-process-fault` | `startup/recovery` |

### consistency

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [consistency/cache-expiry#cache-expiry](../../configs/suites/consistency/cache-expiry.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 3 | 0 / 0 | 3 | `same-host` | — | `full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [consistency/client-p0#client-p0](../../configs/suites/consistency/client-p0.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 6 / 9 | 0 / 0 | 3 | `rsync`<br>`shared` | — | `client/p0` |
| [consistency/close-to-open#close-to-open](../../configs/suites/consistency/close-to-open.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 5 / 35 | 0 / 0 | 2 | `shared` | — | — |
| [consistency/concurrent#continuous](../../configs/suites/consistency/concurrent.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 2 | — | — | `full`<br>`io/full`<br>`io/p0`<br>`release` |
| [consistency/convergence#integration](../../configs/suites/consistency/convergence.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 1 / 3 | 0 / 0 | 3 | `same-host` | — | `client/integration` |
| [consistency/cto-matrix#cto-baseline](../../configs/suites/consistency/cto-matrix.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 9 | 0 / 0 | 2 | — | — | — |
| [consistency/cto-matrix#cto-matrix](../../configs/suites/consistency/cto-matrix.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 4 / 28 | 0 / 0 | 2 | — | — | `full`<br>`release` |
| [consistency/links-and-attributes#convergence](../../configs/suites/consistency/links-and-attributes.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 2 | 0 / 0 | 3 | `same-host` | — | — |
| [consistency/links-and-attributes#dual-regression](../../configs/suites/consistency/links-and-attributes.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 52 | 0 / 0 | 2 | `same-host` | — | — |
| [consistency/links-and-attributes#links](../../configs/suites/consistency/links-and-attributes.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 4 | 0 / 0 | 2 | `same-host` | — | — |
| [consistency/links-and-attributes#metadata](../../configs/suites/consistency/links-and-attributes.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 3 | 0 / 0 | 2 | `same-host` | — | — |
| [consistency/links-and-attributes#quick](../../configs/suites/consistency/links-and-attributes.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 6 | 0 / 0 | 2 | `same-host` | — | — |
| [consistency/links-and-attributes#three-client](../../configs/suites/consistency/links-and-attributes.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 3 | `same-host` | — | — |
| [consistency/metadata-isolation#remote-metadata](../../configs/suites/consistency/metadata-isolation.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 2 | `pool=lifecycle-tests` | — | `cache/observation`<br>`full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [consistency/metadata#diagnostics](../../configs/suites/consistency/metadata.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 9 / 18 | 0 / 0 | 2 | `shared`<br>`tar` | — | — |
| [consistency/metadata#metadata-cache](../../configs/suites/consistency/metadata.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 15 / 15 | 0 / 0 | 3 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [consistency/metadata#metadata-single](../../configs/suites/consistency/metadata.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 6 / 18 | 0 / 0 | 2 | — | — | `full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [consistency/multi-reader#multi-reader](../../configs/suites/consistency/multi-reader.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 3 | — | — | `full`<br>`regular`<br>`release` |
| [consistency/namespace#integration](../../configs/suites/consistency/namespace.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 4 / 26 | 0 / 0 | 2 | — | — | `full`<br>`io/full`<br>`io/p0`<br>`metadata/full`<br>`metadata/p0`<br>`regular`<br>`release` |
| [consistency/namespace#smoke](../../configs/suites/consistency/namespace.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 2 | 0 / 0 | 2 | — | — | `full`<br>`release` |
| [consistency/namespace#smoke-io](../../configs/suites/consistency/namespace.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 4 | 0 / 0 | 2 | — | — | `smoke` |
| [consistency/publication-reads#publication-reads](../../configs/suites/consistency/publication-reads.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 6 / 6 | 0 / 0 | 3 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`release` |
| [consistency/publication#joint-publication](../../configs/suites/consistency/publication.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 6 / 15 | 0 / 0 | 3 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [consistency/visibility#cache-baseline](../../configs/suites/consistency/visibility.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 4 / 10 | 0 / 0 | 2 | `shared` | — | — |
| [consistency/visibility#cache-consistency](../../configs/suites/consistency/visibility.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 16 / 42 | 0 / 0 | 3 | `shared` | — | `cache/consistency`<br>`full`<br>`io/full`<br>`io/p0`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [consistency/visibility#cache-smoke](../../configs/suites/consistency/visibility.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 4 / 12 | 0 / 0 | 2 | `shared` | — | `regular`<br>`smoke` |
| [consistency/visibility#cross-client-visibility](../../configs/suites/consistency/visibility.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 6 / 26 | 0 / 0 | 2 | `shared` | — | — |
| [consistency/visibility#regression](../../configs/suites/consistency/visibility.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 3 | 0 / 0 | 2 | `shared` | — | `regular` |
| [consistency/visibility#reopen-and-manifest](../../configs/suites/consistency/visibility.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 2 | 0 / 0 | 2 | — | — | — |
| [consistency/visibility#visibility](../../configs/suites/consistency/visibility.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 7 | 0 / 0 | 2 | `shared`<br>`tar` | — | `client/baseline` |

### data

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [data/basic-io#basic-io](../../configs/suites/data/basic-io.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 5 / 15 | 0 / 0 | 1 | `shared` | — | — |
| [data/boundary-io#boundary-io](../../configs/suites/data/boundary-io.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 7 / 11 | 0 / 0 | 3 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`release` |
| [data/client-io#client-io](../../configs/suites/data/client-io.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 19 / 23 | 0 / 0 | 3 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`release` |
| [data/client-io#regression](../../configs/suites/data/client-io.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 4 / 4 | 0 / 0 | 3 | — | — | `regular` |
| [data/concurrent-io#data-transitions](../../configs/suites/data/concurrent-io.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 47 | 0 / 0 | 3 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [data/file-patterns#file-patterns](../../configs/suites/data/file-patterns.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 14 / 18 | 0 / 0 | 3 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`release` |
| [data/file-patterns#regression](../../configs/suites/data/file-patterns.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 1 | — | — | `regular` |
| [data/integrity#integrity](../../configs/suites/data/integrity.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 4 | 0 / 0 | 2 | — | — | `client/baseline`<br>`client/supplement` |
| [data/mapped-io#mapped-io](../../configs/suites/data/mapped-io.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 2 | 0 / 0 | 2 | — | — | `full`<br>`io/full`<br>`io/p0`<br>`release` |
| [data/overwrite#smoke](../../configs/suites/data/overwrite.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 2 | 0 / 0 | 1 | — | — | — |
| [data/random-mutation#random-mutation](../../configs/suites/data/random-mutation.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 5 / 5 | 0 / 0 | 2 | — | — | `full`<br>`io/full`<br>`io/p0`<br>`metadata/full`<br>`release` |
| [data/range-io#range-io](../../configs/suites/data/range-io.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 6 | 0 / 0 | 2 | — | — | `full`<br>`io/full`<br>`io/p0`<br>`release` |
| [data/read-write#cache-file-io](../../configs/suites/data/read-write.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 10 / 40 | 0 / 0 | 3 | `shared` | — | — |
| [data/request-size#large-requests](../../configs/suites/data/request-size.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 6 / 6 | 0 / 0 | 3 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`release` |
| [data/request-size#request-size](../../configs/suites/data/request-size.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 6 / 6 | 0 / 0 | 3 | `shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`release` |

### filesystem

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [filesystem/attribute#metadata-boundaries](../../configs/suites/filesystem/attribute.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 4 | 0 / 0 | 2 | — | — | `full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [filesystem/existing-mounts#integration](../../configs/suites/filesystem/existing-mounts.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 2 / 58 | 0 / 0 | 2 | — | — | `client/integration` |
| [filesystem/existing-mounts#quick](../../configs/suites/filesystem/existing-mounts.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 1 / 6 | 0 / 0 | 2 | — | — | — |
| [filesystem/existing-mounts#smoke](../../configs/suites/filesystem/existing-mounts.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 1 / 2 | 0 / 0 | 1 | — | — | — |
| [filesystem/file#integration](../../configs/suites/filesystem/file.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 31 | 0 / 0 | 3 | — | — | `full`<br>`io/full`<br>`io/p0`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [filesystem/file#metadata-regression](../../configs/suites/filesystem/file.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 9 | 0 / 0 | 3 | — | — | `regular` |
| [filesystem/file#metadata-risk](../../configs/suites/filesystem/file.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 8 | 0 / 0 | 3 | `tar` | — | — |
| [filesystem/file#regression](../../configs/suites/filesystem/file.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 10 | 0 / 0 | 3 | `tar` | — | `regular` |
| [filesystem/namespace#namespace-atomic](../../configs/suites/filesystem/namespace.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 12 | 0 / 0 | 3 | — | — | — |
| [filesystem/namespace#namespace-integrity](../../configs/suites/filesystem/namespace.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 7 | 0 / 0 | 3 | — | — | `full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [filesystem/namespace#namespace-parallel](../../configs/suites/filesystem/namespace.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 7 | 0 / 0 | 3 | — | — | `full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [filesystem/namespace#namespace-races](../../configs/suites/filesystem/namespace.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 11 | 0 / 0 | 3 | — | — | `full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [filesystem/permission#metadata-p0](../../configs/suites/filesystem/permission.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 9 | 0 / 0 | 2 | — | — | `full`<br>`metadata/full`<br>`metadata/p0`<br>`release` |
| [filesystem/publication#integration](../../configs/suites/filesystem/publication.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 14 / 20 | 0 / 0 | 3 | `rsync`<br>`shared` | — | `full`<br>`io/full`<br>`io/p0`<br>`metadata/full`<br>`metadata/p0`<br>`release` |

### management

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [management/client-startup-binary#client-startup-binary](../../configs/suites/management/client-startup-binary.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 4 | 0 / 0 | 1 | — | — | — |
| [management/client-startup#client-startup](../../configs/suites/management/client-startup.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 6 | 0 / 0 | 1 | — | — | `startup/full`<br>`startup/regression`<br>`startup/smoke` |
| [management/dirstat#accounting](../../configs/suites/management/dirstat.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 3 | 0 / 0 | 1 | `dedicated-fs` | `--allow-filesystem-control` | `full`<br>`release` |
| [management/quota#integration](../../configs/suites/management/quota.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 5 | 0 / 5 | 1 | `dedicated-fs` | `--allow-filesystem-control` | `full` |
| [management/subdir#integration](../../configs/suites/management/subdir.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 4 | 0 / 0 | 2 | `same-host` | — | `client/integration`<br>`full`<br>`release` |
| [management/trash#integration](../../configs/suites/management/trash.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 1 | 1 | `dedicated-fs` | `--allow-filesystem-control` | `full` |
| [management/warmup#integration](../../configs/suites/management/warmup.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 1 | 1 | `dedicated-fs` | `--allow-filesystem-control` | `full` |

### recovery

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [recovery/cache-restart#writeback-recovery](../../configs/suites/recovery/cache-restart.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 2 | 0 / 0 | 1 | `pool=lifecycle-tests` | `--allow-process-fault` | `full`<br>`release` |
| [recovery/client-crash#fault](../../configs/suites/recovery/client-crash.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 5 / 5 | 0 / 0 | 2 | `local-writer`<br>`shared` | `--allow-process-fault` | `fault/process-fault`<br>`fault/worker-process-fault`<br>`full`<br>`release` |
| [recovery/crash-diagnostics#diagnostics](../../configs/suites/recovery/crash-diagnostics.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 8 / 8 | 8 / 0 | 2 | `local-writer`<br>`shared` | `--allow-process-fault` | `fault/diagnostics`<br>`full` |
| [recovery/remount#remount](../../configs/suites/recovery/remount.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 1 / 1 | 0 / 0 | 2 | `same-host` | — | — |
| [recovery/writeback#integration](../../configs/suites/recovery/writeback.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 3 | 0 / 0 | 3 | — | — | `cache/consistency`<br>`full`<br>`release` |
| [recovery/writeback#recovery](../../configs/suites/recovery/writeback.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 3 / 3 | 0 / 0 | 2 | — | — | `client/baseline`<br>`client/supplement` |
| [recovery/writeback#writeback-limited](../../configs/suites/recovery/writeback.yaml) | [40-dingofs](../../configs/environments/40-dingofs.yaml) | 2 / 2 | 0 / 0 | 3 | — | — | `cache/observation`<br>`full`<br>`release` |

## 独立 CI 包

[自包含 CI](../../configs/ci/client-cache-integration.yaml) 单独分发，不计入正式入口。按 `integration` 声明的不同 Case ID 比较，CI 有 11 个，正式缓存联测有 10 个。仅 CI 选入 `cache.member_outage_overwrite_visibility`<br>`cache.member_outage_read`。仅正式入口选入 `cache.joint_remote_writeback_flush`。故障授权见 [CI 操作说明](../client-cache-integration-ci.md)。
