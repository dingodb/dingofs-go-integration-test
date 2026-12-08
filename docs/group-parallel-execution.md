# Group 并行执行与客户端资源

集成测试以 Group 并行为主要提速方式。Group 在 `clients` 中选择 `client1`、`client2`、`client3` 并声明 profile；环境在 `environment.clients.instances` 中提供同名客户端实例。单客户端使用 `client1`，双客户端使用 `client1`、`client2`，三客户端再加入 `client3`。主机、挂载、程序和运行目录由环境维护，不再通过另一层绑定映射。

`binding`、`client_slots` 和旧的 `client`、`writer`、`reader` 客户端键均被拒绝。固定共享实例必须串行；启用动态运行时资源后，各 Group 可从同名声明创建独立客户端，取得独立端口租约并使用独立运行目录。更多配置与验收说明见[资源配置与并发](resource-concurrency.md)。

建议从 `group_jobs: 2`、`jobs: 1` 开始。两者均默认 1、范围 1–4：前者限制正在执行的 Group 数，后者限制同组内经审核的并发用例数。用例内部的多客户端读写不受这两个计数直接限制。总并发用例上限约为两者乘积，实际 I/O 压力还取决于每个用例。

各套件的默认并发值见[正式套件配置](../configs/suites/)。对目标环境运行 `plan` 可查看生效的并发参数和资源限制。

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

Group 引用同名实例，并选择已定义的 profile：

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

同组并发策略与跨组并发策略分开审核。经审核的普通文件、数据及元数据用例可在独立客户端资源上跨组执行；同组内的独占规则不变。`close-to-open` 契约、未审核用例或新版本仍全局独占。新增集群故障或文件系统级管理操作必须审核影响范围，不能直接授予并行能力。

共享后端仍存在负载竞争。bounded-convergence 用例的结果是在所配置并发压力下测得的结果；应通过重复串并行对照评估耗时和稳定性，不应仅提高超时来掩盖问题。

## 失败、取消与证据

- 普通断言失败不隔离资源；基础设施错误、残留进程或清理失败沿用 Session 隔离规则。
- 隔离的资源不能再分配；后续冲突任务报告 Blocked。全局独占任务发生隔离时，保守阻止后续相关执行。
- 超时或取消停止分发新任务，并等待正在运行的 Group 退出、完成有界清理后汇总报告。
- Attached 在分发前探测所选挂载，执行前再次验证挂载身份，避免排队期间挂载被替换。

`plan` 显示 Group 的资源声明、独占原因及 `jobs`、`group_jobs`。最终报告记录 `group_jobs`、`peak_group_jobs`，各 Group 记录实际客户端、运行时端口、排队与运行耗时。`client_bindings` 表示同名身份关系；内部报告可能保留 `slot_id` 字段，它不代表可配置的客户端槽位。

Group 租约只覆盖当前一次 Run；不同 Run 另外由[环境级锁](environment-lock.md)互斥，要求所有协作控制器使用同一个环境 ID 和支持跨主机 flock 的共享目录。它不替代非协作程序的隔离，也不提供多个控制器共享同一资源池的分布式分配能力。
