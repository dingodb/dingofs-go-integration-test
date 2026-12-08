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

调度器按 suite 顺序扫描任务，为资源无冲突且安全的 Group 启动执行；资源占用时等待，其他无冲突任务可以先执行。需要全局独占的 Group 构成屏障，后续任务不能越过它。最终 Group、Case 报告保持配置选择顺序，与完成先后无关。

以下资源冲突会使 Group 串行：

- 共享固定客户端实例、固定工作根目录或显式端口。未启用动态端口且缺少端口声明时，采用保守独占策略。
- Attached 挂载路径，以及探测得到的真实 HostID + MountID / Device。别名和同一挂载下的不同路径不能绕过隔离。
- 依赖精确缓存指标、成员状态或容量状态的 Group 会声明缓存组和成员地址；相同观测源必须串行。普通数据、目录和跨客户端可见性 Group 只访问各自测试命名空间，可以并行复用共享缓存组。`cache_node.*` 等服务端状态用例继续使用 `isolated_pools` 的独立进程、端口和目录。

动态 Managed 客户端使用各 Group 独立的 session 目录和运行时端口租约，因此同名实例声明可供多个 Group 并行创建客户端。租约覆盖准备、全部用例和清理过程，不能在用例执行完但卸载尚未完成时复用。共享缓存访问仍会竞争服务负载；指标观测、成员变更和容量测试保留缓存资源锁。

同组与跨组并发分别按用例 ID 和定义版本审核。组内仅连续的可并行用例在 `jobs` 限额内并发，独占用例形成组内屏障。跨组调度还检查资源冲突，联合缓存组、特定进程故障场景及包含未通过跨组审核用例的 Group 需要全局独占。保留旧 CTO 名称的用例按各自的当前策略调度。[组内策略](../internal/runner/concurrency_policy.go) · [跨组资源判定](../internal/runner/group_resources.go)

共享后端仍有负载竞争。现行配置化跨客户端组使用 `final-consistency` 的 10 秒窗口，测得的结果包含当次并发负载的影响。评估并发变化时，应在相同 Profile 和用例集合下对照串行与并行结果。

## 失败、取消与证据

- 普通断言失败不隔离资源；基础设施错误、残留进程或清理失败沿用 Session 隔离规则。
- 发生隔离后，本次运行只会从健康候选资源中选择。若一个 Group 的全部候选均不可用，会报告 `Blocked`。全局独占任务发生隔离会阻断所有后续 Group。
- 超时或取消停止分发新任务，并等待正在运行的 Group 退出、完成有界清理后汇总报告。
- Attached 在分发前探测所选挂载，执行前再次验证挂载身份，避免排队期间挂载被替换。

`plan` 显示 Group 的资源声明、独占原因及 `jobs`、`group_jobs`。最终报告记录 `group_jobs`、`peak_group_jobs`，各 Group 记录实际客户端、运行时端口、排队与运行耗时。`client_bindings` 表示同名身份关系；内部报告可能保留 `slot_id` 字段，它不代表可配置的客户端槽位。

Group 租约只覆盖当前一次 Run；不同 Run 另外由[环境级锁](environment-lock.md)互斥，要求所有协作控制器使用同一个环境 ID 和支持跨主机 flock 的共享目录。它不替代非协作程序的隔离，也不提供多个控制器共享同一资源池的分布式分配能力。
