# 并行调度与资源隔离

**Run** 代表一次执行，**Group** 代表一组共同准备、回收的资源，**Case** 代表一次用例执行。相同缓存模式的客户端数量、契约或物理资源不同，仍会拆成多个 Group。普通用例不填写并发数。

## 用例作者选择隔离方式

在用例 YAML 顶层可选填 `isolation`。省略时沿用已审核策略，新用例默认单独执行。

| 声明 | 共享客户端 | 组内调度 |
|---|---|---|
| `shared` | 可以 | 完成 ID 和定义版本审核后，允许与相邻的可并发 Case 同时运行 |
| `exclusive` | 可以 | 等待组内在途 Case 收尾，单独执行，之后复用挂载 |
| `fresh` | 需要全新会话 | 单独成组，兼容已有的 `fresh_client_session: true` |

声明不能解除缓存计数、生命周期、全局资源和未审查用例的隔离要求。并发审批见[版本清单](../internal/cases/concurrency.go)，串行原因见[组内策略](../internal/runner/concurrency_policy.go)。独立目录只隔离文件名，共享缓存指标仍需要安静的观测窗口。

## 运行维护

v4 套件中有允许并发的 Case 时，框架默认每组最多同时运行 2 项。不同 Group 默认依次调度。资源经过审核的套件或 v1 Run 可用 `run.parallel_groups: true` 允许独立组重叠，默认最多 2 组。资源冲突和独占要求始终优先。v1 Run 自己决定组间策略，组内显式限制取各来源的最小值。v4 矩阵补测默认保持组内顺序。

集群管理员可选在 v4 环境文件的 `environment.integration` 配置预算，两个值均为 1 至 4 的整数。预算同时用于自动分配和约束历史显式设置。环境中的预算不会自行打开组间并发。

```yaml
    concurrency:
      max_groups: 2
      max_cases_per_group: 2
```

历史数值字段继续兼容。用 `plan --summary` 查看生效上限、复用和独占原因。上限与实际重叠须分别统计，单个双端 Case 内仍可有并行的读写操作。

## 正式 Managed 套件

下列套件覆盖通用默认值。引用这些套件的全量、发布和单独运行均使用相同的配置。不同套件之间仍按原编排执行。

| 配置 | 套件 | 同时运行的组数上限 | 每组并发用例上限 |
| --- | --- | ---: | ---: |
| [cache/read-path.yaml](../configs/suites/cache/read-path.yaml) | `cache-read-path` | 2 | 2 |
| [consistency/close-to-open.yaml](../configs/suites/consistency/close-to-open.yaml) | `close-to-open`、`metadata-cache` | 2 | 1 |
| 同上 | `cache-smoke`、`cache-consistency`、`metadata-single` | 2 | 2 |

跨组放行的发布可见性和元数据矩阵用例仍在各自会话内单独执行。调度器校验用例版本及契约摘要，限定使用已有文件系统、动态端口和独立客户端的 Managed 组。`close-to-open` 是套件名，若环境契约为严格的 `close-to-open`，仍然全局独占。

需要串行对照时，关闭组间并发并设置 `run.serial_cases: true`，先核对离线计划。

单个 `metadata.cross_client_manifest_10k` 用例完成写入并等满发布窗口后，写端和读端可同时扫描各自挂载上的清单。两端都结束后才比对或返回错误并清理。这一步与上述两项调度上限独立。

## 配置

完整示例见[动态客户端环境](../configs/environments/40-dingofs.yaml)和[并发 Suite](../configs/suites/consistency/namespace.yaml)。需替换文件系统、地址及程序路径；示例尚未进行集群验收。

以下是环境中的客户端配置片段：

```yaml
environment:
  clients:
    settings:
      binary: /opt/dingofs/dingo-client
      work_root: /var/tmp/dingofs-dynamic-clients
      runtime:
        ports:
          range: [12000, 12100]
    instances:
      client1: {}
      client2: {}
```

Group 在 `clients` 中按角色引用环境里的同名实例，并为每个角色选择 Profile。单客户端使用 `client1`，双客户端增加 `client2`，三客户端再增加 `client3`。配置解析器拒绝 `binding`、`client_slots` 和旧的 `client`、`writer`、`reader` 键。[资源配置与并发](resource-concurrency.md)

```yaml
version: 4
environment_profiles:
  pair:
    clients:
      client1: {profile: baseline}
      client2: {profile: baseline}
suites:
  integration:
    matrix:
      - profiles: all
        cases: [data.overwrite_visibility, data.truncate_visibility]
run:
  timeout: 30m
```

Attached 实例在环境中声明已有挂载及主机，不支持通过 profile 修改借用客户端。允许跨组并发 不会使共享同一固定客户端或挂载的 Group 强行并行。

## 调度和隔离

调度器按 Suite 顺序扫描 Group。资源被占用时，该组等待，后面无冲突的组可以先跑。遇到全局独占组，调度器先等在途组收尾，再单独执行该组，后续组也要等它结束。报告仍按配置顺序排列。[组调度实现](../internal/runner/group_schedule.go)

| 资源 | Group 之间如何隔离 |
| --- | --- |
| Managed 客户端 | 共用固定实例、工作根目录或端口时串行。动态客户端使用各组独立的会话目录和端口，可并行运行。端口租约持续到客户端清理完成。 |
| Attached 挂载 | 调度前探测挂载路径、主机、挂载 ID 和设备，识别指向同一挂载的别名。资源冲突时串行，Group 开始执行前再次核对挂载身份。 |
| 缓存 | 普通读写可共享缓存组。核对精确指标、成员或容量时，等同组或同一成员地址上的普通读写和观测全部清理完毕，再独占观测。观测期间，相同资源上的新读写也会等待。 |

常见的全局独占条件包括联合缓存测试、特定进程故障用例、未经跨组并行审核的用例，以及固定客户端缺少端口声明。[跨组资源判定](../internal/runner/group_resources.go)

Group 的资源租约覆盖本次 Run。多个控制端运行同一环境时，须使用相同的环境 ID，并共用支持跨主机 `flock` 的锁目录。[跨 Run 的环境锁](environment-lock.md)

## 失败或取消后，哪些任务还能运行

| 情况 | 调度结果 |
| --- | --- |
| Case 断言失败，资源清理正常 | 记录 `FAIL`，后续 Case 和 Group 可继续使用健康资源。 |
| 基础设施错误触发 Session 隔离，或清理时发现残留、发生错误 | 当前批次停止派发，等待在途用例退出。后续批次避开已隔离的资源，包括动态客户端所用的工作根目录。缺少健康候选的批次及后续全局独占批次记为 `Blocked`。如果全局独占批次自身被隔离，剩余批次全部阻断。 |
| 整次运行超时或取消 | 停止派发新 Group，等待在途 Group 按各自的清理时限收尾，再汇总报告。 |

Helper 退出无法确认时，Session 会保留它可能仍在使用的挂载。可按报告中的 `ResourceJournal` 查找受影响的客户端。[Session 的失败处理](session-design.md#失败后还能否继续去哪里看证据)

## 查看调度结果

- **运行前**，用 `plan` 查看 Group 申请的资源、独占原因，以及组间和组内的实际限制。
- **核对冲突**时，查看 `scheduling.resource_claims` 中的独占资源和 `scheduling.shared_resource_claims` 中的共享资源。同一资源只有双方均声明共享时才能并行。清理失败时，调度器也会隔离涉及的共享资源。
- **运行后**，在 `report.json` 中对照并行上限 `group_jobs` 与实际峰值 `peak_group_jobs`。排查某个 Group 时，看它的客户端绑定（`client_bindings`）、运行时端口、排队耗时和执行耗时。
