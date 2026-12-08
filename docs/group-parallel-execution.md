# 并行调度与资源隔离

一次运行有两层调度。先判断哪些 Group 可以同时占用资源，再判断同一 Group 里哪些 Case 可以共用当前客户端会话并发执行。

| 要并行的工作 | 配置 | 放行条件 |
| --- | --- | --- |
| 不同 Group | `group_jobs` | Group 满足跨组并行策略，且挂载、工作目录、端口及需要独占观测的缓存资源均无冲突。[跨组策略](../internal/runner/group_policy.go) |
| 同一 Group 中的 Case | `jobs` | 连续的 Case 均已按 ID 和定义版本获准并行。遇到独占 Case，先等在途 Case 收尾，再单独执行。[组内策略](../internal/runner/concurrency_policy.go) |

两个参数均默认 1，可设为 1–4。首次尝试跨组并行可从 `group_jobs: 2`、`jobs: 1` 开始。即使两者都为 1，一个双客户端 Case 仍可同时使用读写两个角色。对目标环境运行 `plan` 可查看实际生效的并发参数和资源限制。[正式套件配置](../configs/suites/) · [客户端会话](session-design.md)

## 配置

完整示例见[动态客户端环境](../examples/dynamic-client-ports/environment.yaml)和[并发 Suite](../examples/dynamic-client-ports/suite.yaml)。需替换文件系统、地址及程序路径；示例尚未进行集群验收。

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
groups:
  overwrite:
    clients:
      client1: {profile: baseline}
      client2: {profile: baseline}
    cases: [data.overwrite_visibility]
  truncate:
    clients:
      client1: {profile: baseline}
      client2: {profile: baseline}
    cases: [data.truncate_visibility]
suites:
  parallel: {groups: [overwrite, truncate]}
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
| Attached 挂载 | 同一主机上的挂载路径、实际挂载 ID 或设备冲突时串行，路径别名也按实际挂载判定。 |
| 缓存 | 普通读写可共享缓存组。需要核对精确指标、成员或容量状态时，使用同一观测资源的组串行。 |

常见的全局独占条件包括联合缓存测试、特定进程故障用例、未经跨组并行审核的用例，以及固定客户端缺少端口声明。可用 `plan` 查看当前 Group 的独占原因。[跨组资源判定](../internal/runner/group_resources.go)

## 失败、取消与证据

- 普通断言失败不隔离资源；基础设施错误、残留进程或清理失败沿用 Session 隔离规则。
- 发生隔离后，本次运行只会从健康候选资源中选择。若一个 Group 的全部候选均不可用，会报告 `Blocked`。全局独占任务发生隔离会阻断所有后续 Group。
- 超时或取消停止分发新任务，并等待正在运行的 Group 退出、完成有界清理后汇总报告。
- Attached 在分发前探测所选挂载，执行前再次验证挂载身份，避免排队期间挂载被替换。

`plan` 显示 Group 的资源声明、独占原因及 `jobs`、`group_jobs`。最终报告记录 `group_jobs`、`peak_group_jobs`，各 Group 记录实际客户端、运行时端口、排队与运行耗时。`client_bindings` 表示同名身份关系；内部报告可能保留 `slot_id` 字段，它不代表可配置的客户端槽位。

Group 租约只覆盖当前一次 Run；不同 Run 另外由[环境级锁](environment-lock.md)互斥，要求所有协作控制器使用同一个环境 ID 和支持跨主机 flock 的共享目录。它不替代非协作程序的隔离，也不提供多个控制器共享同一资源池的分布式分配能力。
