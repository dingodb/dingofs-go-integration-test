# 并行调度与资源隔离

一次运行有两层调度。先判断哪些 Group 可以同时占用资源，再判断同一 Group 里哪些 Case 可以共用当前客户端会话并发执行。

| 要并行的工作 | 配置 | 放行条件 |
| --- | --- | --- |
| 不同 Group | `group_jobs` | Group 满足跨组并行策略，且挂载、工作目录、端口及需要独占观测的缓存资源均无冲突。[跨组策略](../internal/runner/group_policy.go) |
| 同一 Group 中的 Case | `jobs` | 连续的 Case 均已按 ID 和定义版本获准并行。遇到独占 Case，先等在途 Case 收尾，再单独执行。[组内策略](../internal/runner/concurrency_policy.go) |

两个参数均默认 1，可设为 1–4。首次尝试跨组并行可从 `group_jobs: 2`、`jobs: 1` 开始。即使两者都为 1，一个双客户端 Case 仍可同时使用读写两个角色。对目标环境运行 `plan` 可查看实际生效的并发参数和资源限制。[正式套件配置](../configs/suites/) · [客户端会话](session-design.md)

## 正式 Managed 套件

下列套件覆盖通用默认值。引用这些套件的全量、发布和单独运行均使用相同的配置。不同套件之间仍按原编排执行。

| 配置 | 套件 | 同时运行的组数上限 | 每组并发用例上限 |
| --- | --- | ---: | ---: |
| [cache/read-path.yaml](../configs/suites/cache/read-path.yaml) | `cache-read-path` | 2 | 2 |
| [consistency/close-to-open.yaml](../configs/suites/consistency/close-to-open.yaml) | `close-to-open`、`metadata-cache` | 2 | 1 |
| 同上 | `cache-smoke`、`cache-consistency`、`metadata-single` | 2 | 2 |

跨组放行的发布可见性和元数据矩阵用例仍在各自会话内单独执行。调度器校验用例版本及契约摘要，限定使用已有文件系统、动态端口和独立客户端的 Managed 组。`close-to-open` 是套件名，若环境契约为严格的 `close-to-open`，仍然全局独占。

需要串行对照时，在套件的 `run` 下设 `group_jobs: 1`。若也要关闭组内用例并发，再设 `jobs: 1`。调整后用新构建的 Runner 运行 `plan`，核对生效值、资源声明和用例清单。针对旧配置生成的试验补丁不必重复套用。

单个 `metadata.cross_client_manifest_10k` 用例完成写入并等满发布窗口后，写端和读端可同时扫描各自挂载上的清单。两端都结束后才比对或返回错误并清理。这一步与上述两项调度上限独立。

## 配置

完整示例见[动态客户端环境](../configs/environments/40-dingofs-DingoStore.yaml)和[并发 Suite](../configs/suites/consistency/namespace.yaml)。需替换文件系统、地址及程序路径；示例尚未进行集群验收。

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
  jobs: 1
  group_jobs: 2
```

Attached 实例在环境中声明已有挂载及主机，不支持通过 profile 修改借用客户端。提高 `group_jobs` 不会使共享同一固定客户端或挂载的 Group 强行并行。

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

- **运行前**，用 `plan` 查看 Group 申请的资源、独占原因，以及生效的 `jobs` 和 `group_jobs`。
- **核对冲突**时，查看 `scheduling.resource_claims` 中的独占资源和 `scheduling.shared_resource_claims` 中的共享资源。同一资源只有双方均声明共享时才能并行。清理失败时，调度器也会隔离涉及的共享资源。
- **运行后**，在 `report.json` 中对照并行上限 `group_jobs` 与实际峰值 `peak_group_jobs`。排查某个 Group 时，看它的客户端绑定（`client_bindings`）、运行时端口、排队耗时和执行耗时。
