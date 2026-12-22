# Suite 与 Run 入口索引

> 由 `go run ./cmd/dingofs-test-runner-suite-doc` 生成。用 `--check` 检查是否过期。只做离线解析，执行前仍需核实环境、能力和权限。

共 53 个正式 Suite、11 份 Run。按目标选择见[选择指南](../suite-selection.md)，逐项配置见[覆盖清单](suite-coverage.md)。可用 `suites find --case ID` 查询某个用例实际进入哪些 Run。

## Run

任务含重复执行、观察和能力缺口。观察项和暂不支持项单独计数。v1、v2 的批次按执行 Group 统计，v3 按编排选择统计，一个选择可含多个 Group。初始挂载为预估的 Managed 挂载次数。客户端数为单个 Group 的最大值，并发时还需按计划核对资源。

| Run | 参考环境 | Case / 场景 / 任务 | 批次 / 初始挂载 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 |
| --- | --- | ---: | ---: | ---: | ---: | --- | --- |
| [16-tikv-regression](../../configs/runs/16-tikv-regression.yaml) v2 | [16-tikv](../../configs/environments/16-tikv.yaml) | 90 / 90 / 90 | 24 / 26 | 0 / 0 | 3 | `pool=member-tests`<br>`pool=remote-only-test`<br>`same-host` | `--allow-process-fault` |
| [cache-consistency](../../configs/runs/cache-consistency.yaml) v1 | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 24 / 40 / 40 | 14 / 35 | 0 / 0 | 3 | `shared` | — |
| [cache-observation-regression](../../configs/runs/cache-observation-regression.yaml) v1 | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 3 / 3 / 3 | 3 / 7 | 0 / 0 | 3 | `pool=lifecycle-tests` | — |
| [cluster40-capacity](../../configs/runs/cluster40-capacity.yaml) v3 | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 2 / 2 / 2 | 1 / 0 | 0 / 0 | 0 | `local-disk`<br>`pool=capacity-tests` | `--allow-disk-fixture` |
| [cluster40-diagnostics](../../configs/runs/cluster40-diagnostics.yaml) v3 | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 2 / 8 / 8 | 1 / 16 | 8 / 0 | 2 | `local-writer`<br>`shared` | `--allow-process-fault` |
| [cluster40-process-fault](../../configs/runs/cluster40-process-fault.yaml) v3 | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 4 / 7 / 7 | 2 / 13 | 0 / 0 | 2 | `local-writer`<br>`pool=lifecycle-tests`<br>`shared` | `--allow-process-fault` |
| [full](../../configs/runs/full.yaml) v3 | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 236 / 376 / 400 | 44 / 282 | 8 / 7 | 3 | `dedicated-fs`<br>`local-disk`<br>`local-writer`<br>`pool=capacity-tests`<br>`pool=lifecycle-tests`<br>`pool=member-tests`<br>`rsync`<br>`same-host`<br>`shared`<br>`tar` | `--allow-disk-fixture`<br>`--allow-filesystem-control`<br>`--allow-process-fault` |
| [process-fault](../../configs/runs/process-fault.yaml) v1 | [examples/joint-cache/environment](../../examples/joint-cache/environment.yaml) | 4 / 7 / 7 | 7 / 13 | 0 / 0 | 2 | `local-writer`<br>`pool=lifecycle-tests`<br>`shared` | `--allow-process-fault` |
| [regular](../../configs/runs/regular.yaml) v1 | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 42 / 75 / 75 | 21 / 32 | 0 / 0 | 3 | `shared`<br>`tar` | — |
| [release](../../configs/runs/release.yaml) v3 | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 227 / 361 / 385 | 40 / 266 | 0 / 0 | 3 | `dedicated-fs`<br>`local-disk`<br>`local-writer`<br>`pool=capacity-tests`<br>`pool=lifecycle-tests`<br>`pool=member-tests`<br>`rsync`<br>`same-host`<br>`shared`<br>`tar` | `--allow-disk-fixture`<br>`--allow-filesystem-control`<br>`--allow-process-fault` |
| [smoke](../../configs/runs/smoke.yaml) v1 | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 9 / 14 / 14 | 5 / 10 | 0 / 0 | 2 | `shared` | — |

`shared` 表示已有共享缓存，`pool=` 标明需要的隔离池。`local-writer` 需要本机控制写端，`local-disk` 需要节点本地磁盘夹具。通用 `process-fault` 借用本机示例离线解析。40 集群用 `cluster40-process-fault` 路由到本地写端。`same-host` 要求多端同机，`dedicated-fs` 要求专用测试文件系统。详见[资源使用策略](../resource-usage.md)。

## Suite

按参考环境过滤不适用组合，保留尚需执行授权、节点路由或能力支持的任务。Run 栏表示至少选中一项，部分入口仅选特定 Profile 或用例。`release` 按冻结清单排除观察项和能力缺口。


### attached

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [attached/filesystem#integration](../../configs/suites/attached/filesystem.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 2 / 58 | 0 / 0 | 2 | — | — | `16-tikv-regression` |
| [attached/filesystem#quick](../../configs/suites/attached/filesystem.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 1 / 6 | 0 / 0 | 2 | — | — | — |
| [attached/filesystem#smoke](../../configs/suites/attached/filesystem.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 1 / 2 | 0 / 0 | 1 | — | — | — |

### managed/client

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [managed/client/cache#cache-refresh](../../configs/suites/managed/client/cache.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 5 / 16 | 0 / 0 | 2 | `shared` | — | `full`<br>`release` |
| [managed/client/cache#integration](../../configs/suites/managed/client/cache.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 11 / 33 | 0 / 0 | 1 | `shared` | — | `full`<br>`regular`<br>`release` |
| [managed/client/cache#local-remote-cache](../../configs/suites/managed/client/cache.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 1 | 0 / 0 | 1 | `shared` | — | `full`<br>`release` |
| [managed/client/consistency#cache-consistency](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 11 / 37 | 0 / 0 | 3 | `shared` | — | `cache-consistency`<br>`full`<br>`release` |
| [managed/client/consistency#cache-smoke](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 4 / 12 | 0 / 0 | 2 | `shared` | — | `full`<br>`regular`<br>`release`<br>`smoke` |
| [managed/client/consistency#close-to-open](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 4 / 28 | 0 / 0 | 2 | `shared` | — | `full`<br>`release` |
| [managed/client/consistency#data-transitions](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 3 / 47 | 0 / 0 | 3 | `shared` | — | `full`<br>`release` |
| [managed/client/consistency#integration](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 4 / 26 | 0 / 0 | 2 | — | — | `full`<br>`regular`<br>`release` |
| [managed/client/consistency#metadata-cache](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 13 / 13 | 0 / 0 | 3 | `shared` | — | `full`<br>`release` |
| [managed/client/consistency#metadata-single](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 6 / 18 | 0 / 0 | 2 | — | — | `full`<br>`release` |
| [managed/client/consistency#multi-reader](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 1 | 0 / 0 | 3 | — | — | `full`<br>`regular`<br>`release` |
| [managed/client/consistency#regression](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 1 | 0 / 0 | 2 | `shared` | — | `regular` |
| [managed/client/consistency#smoke](../../configs/suites/managed/client/consistency.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 2 | 0 / 0 | 2 | — | — | `full`<br>`release`<br>`smoke` |
| [managed/client/core-matrix#core-matrix](../../configs/suites/managed/client/core-matrix.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 6 / 26 | 0 / 0 | 2 | `shared` | — | — |
| [managed/client/recovery#diagnostics](../../configs/suites/managed/client/recovery.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 8 / 8 | 8 / 0 | 2 | `local-writer`<br>`shared` | `--allow-process-fault` | `cluster40-diagnostics`<br>`full` |
| [managed/client/recovery#fault](../../configs/suites/managed/client/recovery.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 5 / 5 | 0 / 0 | 2 | `local-writer`<br>`shared` | `--allow-process-fault` | `cluster40-process-fault`<br>`full`<br>`process-fault`<br>`release` |
| [managed/client/recovery#integration](../../configs/suites/managed/client/recovery.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 3 / 3 | 0 / 0 | 3 | — | — | `cache-consistency`<br>`full`<br>`release` |
| [managed/client/recovery#writeback-limited](../../configs/suites/managed/client/recovery.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 2 / 2 | 0 / 0 | 3 | — | — | `cache-observation-regression`<br>`full`<br>`release` |
| [managed/client/same-host#full](../../configs/suites/managed/client/same-host.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 4 / 19 | 0 / 0 | 3 | `same-host` | — | — |
| [managed/client/same-host#quick](../../configs/suites/managed/client/same-host.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 6 | 0 / 0 | 2 | `same-host` | — | — |
| [managed/client/same-host#recovery](../../configs/suites/managed/client/same-host.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 1 | 0 / 0 | 2 | `same-host` | — | — |
| [managed/client/same-host#smoke](../../configs/suites/managed/client/same-host.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 2 | 0 / 0 | 1 | — | — | — |
| [managed/client/same-host#standard](../../configs/suites/managed/client/same-host.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 3 / 16 | 0 / 0 | 3 | `same-host` | — | — |

### managed/cluster-specific

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [managed/cluster-specific/16-tikv#integration](../../configs/suites/managed/cluster-specific/16-tikv.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 22 / 32 | 0 / 0 | 3 | `pool=member-tests`<br>`pool=remote-only-test`<br>`same-host` | `--allow-process-fault` | `16-tikv-regression` |
| [managed/cluster-specific/16-tikv#smoke](../../configs/suites/managed/cluster-specific/16-tikv.yaml) | [16-tikv](../../configs/environments/16-tikv.yaml) | 1 / 1 | 0 / 0 | 1 | — | — | — |

### managed/distributed-cache

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [managed/distributed-cache/capacity#integration](../../configs/suites/managed/distributed-cache/capacity.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 2 / 4 | 0 / 0 | 0 | `pool=capacity-tests` | — | `full`<br>`release` |
| [managed/distributed-cache/capacity#privileged-integration](../../configs/suites/managed/distributed-cache/capacity.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 2 / 2 | 0 / 0 | 0 | `local-disk`<br>`pool=capacity-tests` | `--allow-disk-fixture` | `cluster40-capacity`<br>`full`<br>`release` |
| [managed/distributed-cache/integration#bounded-capacity](../../configs/suites/managed/distributed-cache/integration.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 1 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [managed/distributed-cache/integration#fault](../../configs/suites/managed/distributed-cache/integration.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 2 / 2 | 0 / 0 | 2 | `pool=lifecycle-tests` | `--allow-process-fault` | `cluster40-process-fault`<br>`full`<br>`process-fault`<br>`release` |
| [managed/distributed-cache/integration#integration](../../configs/suites/managed/distributed-cache/integration.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 10 / 10 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [managed/distributed-cache/integration#isolated-clients](../../configs/suites/managed/distributed-cache/integration.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 7 / 7 | 0 / 0 | 2 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [managed/distributed-cache/integration#node-read](../../configs/suites/managed/distributed-cache/integration.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 1 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [managed/distributed-cache/integration#peer-cache](../../configs/suites/managed/distributed-cache/integration.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 4 / 4 | 0 / 0 | 2 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [managed/distributed-cache/integration#remote-metadata](../../configs/suites/managed/distributed-cache/integration.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 1 | 0 / 0 | 2 | `pool=lifecycle-tests` | — | `cache-observation-regression`<br>`full`<br>`release` |
| [managed/distributed-cache/integration#smoke](../../configs/suites/managed/distributed-cache/integration.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 4 / 4 | 0 / 0 | 1 | `pool=lifecycle-tests` | — | `full`<br>`release` |
| [managed/distributed-cache/integration#writeback-recovery](../../configs/suites/managed/distributed-cache/integration.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 2 / 2 | 0 / 0 | 1 | `pool=lifecycle-tests` | `--allow-process-fault` | `full`<br>`release` |
| [managed/distributed-cache/member#integration](../../configs/suites/managed/distributed-cache/member.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 8 | 0 / 0 | 0 | `pool=member-tests` | `--allow-process-fault` | `full`<br>`release` |

### managed/filesystem

| 配置与 Suite | 参考环境 | Group / 任务 | 观察 / 暂不支持 | 客户端 | 资源与工具 | 执行授权 | Run |
| --- | --- | ---: | ---: | ---: | --- | --- | --- |
| [managed/filesystem/basic-operations#continuous](../../configs/suites/managed/filesystem/basic-operations.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 1 | 0 / 0 | 2 | — | — | `full`<br>`release` |
| [managed/filesystem/basic-operations#integration](../../configs/suites/managed/filesystem/basic-operations.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 3 / 26 | 0 / 0 | 3 | — | — | `full`<br>`release` |
| [managed/filesystem/basic-operations#metadata-boundaries](../../configs/suites/managed/filesystem/basic-operations.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 2 / 4 | 0 / 0 | 2 | — | — | `full`<br>`release` |
| [managed/filesystem/basic-operations#metadata-p0](../../configs/suites/managed/filesystem/basic-operations.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 2 / 9 | 0 / 0 | 2 | — | — | `full`<br>`release` |
| [managed/filesystem/basic-operations#namespace-integrity](../../configs/suites/managed/filesystem/basic-operations.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 3 / 3 | 0 / 0 | 3 | — | — | `full`<br>`release` |
| [managed/filesystem/basic-operations#namespace-parallel](../../configs/suites/managed/filesystem/basic-operations.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 7 | 0 / 0 | 3 | — | — | `full`<br>`release` |
| [managed/filesystem/basic-operations#namespace-races](../../configs/suites/managed/filesystem/basic-operations.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 2 | 0 / 0 | 3 | — | — | `full`<br>`release` |
| [managed/filesystem/basic-operations#regression](../../configs/suites/managed/filesystem/basic-operations.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 2 | 0 / 0 | 2 | `tar` | — | `regular` |
| [managed/filesystem/basic-operations#tools](../../configs/suites/managed/filesystem/basic-operations.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 3 | 0 / 0 | 2 | `rsync`<br>`tar` | — | `full`<br>`release` |
| [managed/filesystem/management#accounting](../../configs/suites/managed/filesystem/management.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 1 / 3 | 0 / 0 | 1 | `dedicated-fs` | `--allow-filesystem-control` | `full`<br>`release` |
| [managed/filesystem/management#integration](../../configs/suites/managed/filesystem/management.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 6 / 14 | 0 / 7 | 2 | `dedicated-fs`<br>`same-host` | `--allow-filesystem-control` | `full`<br>`release` |
| [managed/filesystem/publication#integration](../../configs/suites/managed/filesystem/publication.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 14 / 20 | 0 / 0 | 3 | `rsync`<br>`shared` | — | `full`<br>`release` |
| [managed/filesystem/publication#joint-publication](../../configs/suites/managed/filesystem/publication.yaml) | [40-dingostore](../../configs/environments/40-dingostore.yaml) | 5 / 13 | 0 / 0 | 3 | `shared` | — | `full`<br>`release` |

## 独立 CI 包

[自包含 CI](../../configs/ci/client-cache-integration.yaml) 单独分发，不计入正式入口。按 `integration` 声明的不同 Case ID 比较，CI 有 11 个，正式缓存联测有 10 个。仅 CI 选入 `cache.member_outage_overwrite_visibility`<br>`cache.member_outage_read`。仅正式入口选入 `cache.joint_remote_writeback_flush`。故障授权见 [CI 操作说明](../client-cache-integration-ci.md)。
