# Session 设计与生命周期

有客户端的 Group 在执行时共享一个客户端 Session。Runner 通过它按角色登记挂载和进程，供组内多个 Case 复用，最后统一收尾。每个实际执行的 Case 都有自己的实例标识、测试目录和检查结果。两个 Case 即使使用同一对写端和读端，也各自判定通过或失败。命令行直接指定 `--mount` 时，Runner 会构造一个单客户端的 Attached Group，走同一条路径。[运行入口](../internal/runner/run.go) · [Group 执行](../internal/runner/group_run.go)

## 三种 Session 分别管理什么

| 会话 | 何时创建、由谁共享 | 关闭时负责什么 |
| --- | --- | --- |
| 客户端 `environment.Session` | 有客户端的 Group 准备挂载时创建。Attached 登记已有挂载，Managed 启动本组客户端。组内 Case 按角色使用当前挂载。 | Attached 保留借用的客户端和挂载。Managed 按登记顺序的逆序回收自有客户端，发生异常时按下文的隔离规则处理。[客户端会话实现](../internal/environment/session.go) |
| 文件系统 `filesystem.Session` | Managed Group 使用文件系统策略时，在准备客户端前创建。组内客户端共享一个文件系统。 | `existing` 只核验和借用。对本组确认创建的文件系统，只有 Group 正常关闭、用例均为 PASS 或 SKIP 且资源清理无错误时才删除，否则保留。[文件系统生命周期](filesystem-lifecycle.md) |
| 专用缓存 `cachegroup.Session` | 请求 `isolated` 缓存时创建。纯缓存 Group 按 Case 创建，客户端与缓存联合测试按 Group 共享。借用已有缓存组只做观测。 | 按独立台账回收本会话的进程、成员和目录。联合测试先关闭客户端，客户端清理未获确认时，保留缓存所有权供恢复。[缓存资源生命周期](cache-resource-lifecycle.md) |

同时使用三种会话的 Managed Group，依次准备文件系统、专用缓存、客户端，收尾顺序相反。纯缓存 Group 直接进入缓存执行路径，跳过客户端会话。[Group 准备与收尾](../internal/runner/group_run.go) · [联合缓存清理](../internal/runner/joint_cache.go)

## 客户端从准备到关闭

```mermaid
flowchart TD
    Prepare["Preparing · 预留路径，登记并探测客户端"]
    Prepare -->|准备成功| Ready["Ready · 已取得挂载身份"]
    Ready -->|组级身份与访问检查通过| Running["Running · 按角色向 Case 提供挂载"]
    Running -->|Managed 整组重启| Restart["Restarting · 停旧客户端，再启动替代客户端"]
    Restart -->|替代客户端就绪| Running
    Running -->|用例调度结束| Close["Draining → Closing · 逆序处理已登记资源"]
    Prepare -->|部分启动失败，回滚| Close
    Ready -->|组级检查失败| Close
    Restart -->|重启失败，隔离并收尾| Close
    Close -->|清理成功且会话健康| Closed["Closed · 释放预留路径"]
    Close -->|已标记隔离或清理出错| Quarantined["Quarantined · 保留预留路径"]
```

**准备。** 一次运行中的 Group 共用一个 Manager。它按主机、SSH 端口和路径预留资源，Attached 使用挂载路径，Managed 使用客户端工作根目录。准备每个角色时先写 `launch-intent`，再调用驱动的 `Start` 和 `Ready`。即使 `Start` 同时返回资源和错误，只要拿到了资源 ID，它也会进入回滚清单。回滚使用独立的清理超时。例如第二个客户端启动失败后，若两个客户端都已成功回收，Group 可以显示 `Closed`，准备失败的原因仍保存在 `Groups[].Errors`。[会话准备与回滚](../internal/environment/session.go) · [回滚测试](../internal/environment/session_test.go)

**执行。** Runner 在 `Ready` 后按拓扑核对挂载身份，跨主机时还会检查共享目录的实际访问权限。检查通过才进入 `Running`。Case 按角色取得当前挂载，Helper 在对应主机执行文件操作。普通读写可以按调度策略并发，重启等改变组内客户端的用例独占执行。对于子目录挂载，Session 先登记延迟角色，等 Case 在源挂载内建好测试子目录，再启动该角色。[Group 执行](../internal/runner/group_run.go) · [并行调度与资源隔离](group-parallel-execution.md) · [客户端拓扑](client-topology.md)

**关闭。** 调度器等已启动的 Case 收尾，再由 Runner 调用 `Close`。Session 跳过借用资源，对可安全回收的自有资源调用驱动的 `Stop`。重复调用 `Close` 返回第一次的结果。正常关闭后，同一次运行中的后续 Group 才能再次预留这些路径。跨任务互斥由环境锁承担。[客户端关闭实现](../internal/environment/session.go) · [环境锁](environment-lock.md)

## 一个重启示例

`data.fsync_crash_recovery` 使用 Managed 双客户端，可以同时看到会话标识、进程身份和数据检查各自的作用。[用例定义](../internal/cases/definitions/data/fsync_crash_recovery.yaml)

1. `client1` 写入数据，完成 `fsync` 并关闭文件。用例留下预期内容和写端元数据，供恢复后核对。
2. Session 通过驱动核验本组写端身份，执行受控崩溃并确认退出。整组重启先处理全部旧客户端，再启动替代客户端。这个用例复用写端缓存，给读端分配新缓存。
3. Runner 从 Session 取得替代挂载。新 `client2` 重新打开文件，校验内容、元数据和 EOF。两代客户端的动作写入同一份 Group 资源台账，恢复判定保存在同一 Case 实例的检查结果中。[重启执行路径](../internal/runner/remount.go) · [会话重启实现](../internal/environment/session.go)

其他用例可以通过 `RestartRole` 只替换一个角色，或通过 `StopRole` 只停止该角色，让其余挂载继续工作。确认停止的角色会从活动资源清单移除，组结束时可避免重复停止。[角色生命周期测试](../internal/environment/session_test.go)

## 失败后还会执行什么

| 发生了什么 | 本组及后续工作的处理 |
| --- | --- |
| 用例断言为 `FAIL`，清理成功且会话仍健康 | 保留失败检查，调度器可以继续执行下一例，Group 仍可正常 `Closed`。因此要分别看用例结果和组状态。 |
| 用例为 `ERROR`、用例清理出错，或会话被判定不安全 | 调度器停止派发本组新用例，取消并等待在途工作。Session 标记隔离，关闭时仍尝试回收可安全停止的自有客户端。 |
| Helper 可能仍在使用挂载，例如退出无法确认并返回 `ResidualError` | `HoldCleanup` 暂停自有客户端的回收，关闭时写入 `retained-active-helper`，保留现场。若已尝试停止客户端而驱动报错，台账写入 `residual`。两种情况均以 `Quarantined` 收尾。 |

Group 被隔离或报告有清理错误后，组调度器会阻止后续 Group 复用受影响的资源。无冲突的候选资源仍可调度。若出问题的是全局独占组，则阻止本次运行中剩余的 Group。[用例调度](../internal/runner/case_schedule.go) · [错误与清理结果处理](../internal/runner/group_outcomes.go) · [组调度](../internal/runner/group_schedule.go)

## 从报告追查一次会话

在本次 `RunID` 的输出目录打开 `report.json`，用配置中的 `GroupID` 找到 `Groups[]`。其中 `SessionID` 标识该组的这一次执行，`ResourceJournal` 指向客户端资源台账。组内每个实际执行的 Case 有自己的 `InstanceID`，双端 Helper 再用 `ActorID` 区分角色。[报告字段](../internal/report/model.go) · [Helper 请求与事件](helper-design.md#从报告追查失败)

| 想确认什么 | 查看哪里 |
| --- | --- |
| 哪个客户端启动、重启或停止了，是否留下残留 | 打开 `Groups[].ResourceJournal` 指向的 `<SessionID>-resources.json`，按 `Action` 和 `Resource.Role` 追时间线，再核对 `Owned`、`PID`、`StartToken` 和 `MountID`。组摘要另有 `PrepareCount`、`RestartCount`、`CloseCount`。 |
| 某次读写为什么失败 | 查看 `Cases[].Checks`，用该例的 `InstanceID` 打开事件文件。例如双端用例的 `<InstanceID>-client2-events.json` 记录读端操作。 |
| 组已结束，文件系统或缓存为何仍保留 | 文件系统看 `filesystem-<SessionID>.json` 的 `owned` 和 `status`。专用缓存用 `Cases[].cache_session.SessionID` 定位 `cache-sessions/<缓存会话ID>.json`。结合报告的 `CleanupErrors` 核对保留原因。 |
