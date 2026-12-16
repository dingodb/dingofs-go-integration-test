# Session 设计与生命周期

在有客户端的 Group 中，**Session 是 Runner 进程里的一个 Go 对象，负责管理这组用例共用的客户端环境**。DingoFS 客户端是提供挂载的进程。Helper 是执行测试操作的独立进程，它在指定挂载上执行 `open`、`write`、`fsync`、`read` 等操作。[Session 与资源定义](../internal/environment/session.go) · [Helper 设计](helper-design.md)

## 两个客户端怎样跑三条 Case

跨客户端一致性套件中的 `integration--dual.no-cache.stage-on` 使用两个 Managed 客户端。下面选取其中的重命名、截断和追加写三条 Case，按串行执行展示。Runner 在组开始时准备好两个挂载。每条 Case 都由 `client1` 修改文件，再从 `client2` 的挂载检查变化。[套件配置](../configs/suites/managed/client/consistency.yaml)

```mermaid
sequenceDiagram
    participant R as Runner
    participant S as Manager / Session S1
    participant H as 本条 Case 的两个 Helper
    participant C as 两个 DingoFS 客户端
    R->>S: Prepare 本次 Group
    S->>C: 通过驱动依次启动、探测 client1 和 client2
    S-->>R: Ready，返回两个角色的挂载身份
    R->>S: 组级检查通过，进入 Running
    loop 重命名、截断、追加写各执行一次
        R->>H: 为本条 Case 启动写端和读端 Helper
        H->>C: 写端修改文件，读端通过自己的挂载检查
        H-->>R: 返回操作结果，供 Case 核对预期
        R->>H: 先关闭读端，再关闭写端
    end
    R->>S: 全组用例收尾后调用 Close
    S->>C: 通过驱动逆序回收自有客户端
    S-->>R: Closed
```

以重命名为例，写端 Helper 使用 `client1` 的挂载修改文件名，读端 Helper 使用 `client2` 的挂载检查旧名和新名。该例完成后，Runner 关闭这两个 Helper，写端按保留策略处理本例目录。下一条截断用例启动自己的两个 Helper，继续使用已经就绪的挂载。[重命名用例](../internal/cases/definitions/metadata/rename_visibility.yaml) · [双端用例执行与清理](../internal/runner/dual.go)

## 哪些资源共享，哪些按 Case 分开

Group 描述测试计划，包括角色、Profile 和用例列表。每执行一次 Group，Runner 都会分配新的 `SessionID`。即使再次运行同名的 `integration--dual.no-cache.stage-on`，也会建立新会话，独立记录这一轮的资源。[Group 执行入口](../internal/runner/group_run.go)

假设这次运行的 `RunID` 为 `R1`，客户端会话的 `SessionID` 为 `S1`。下表中的短 ID 仅用于示意，目录采用同机、默认测试根目录的写法。

| Case | 用例实例（InstanceID） | 两个 Helper 的角色（ActorID） | 两端共同访问的实例目录 |
| --- | --- | --- | --- |
| `meta.rename_visibility` | `I1` | `client1`、`client2` | `.dingofs-test/R1/I1/` |
| `data.truncate_visibility` | `I2` | `client1`、`client2` | `.dingofs-test/R1/I2/` |
| `data.append_visibility` | `I3` | `client1`、`client2` | `.dingofs-test/R1/I3/` |

每一行里，写端创建实例目录，读端通过自己的挂载加入同一目录。换到下一行，角色名沿用，Helper 进程和测试目录重新建立。跨主机时目录使用跨主机前缀。客户端缓存和带宽仍可能共享，哪些 Case 能并行由调度策略决定。[角色与挂载绑定](../internal/runner/group_case.go) · [测试目录实现](../internal/drivers/posix/root_linux.go) · [并行调度](group-parallel-execution.md)

## 客户端怎样准备、重启和关闭

```mermaid
flowchart TD
    Prepare["Preparing · 预留路径，登记客户端"] -->|驱动完成就绪检查| Ready["Ready"]
    Ready -->|Runner 核对身份和访问条件| Running["Running"]
    Running -->|Managed 整组重启| Restart["Restarting · 停止旧客户端，再启动替代客户端"]
    Restart -->|替代客户端就绪| Running
    Running -->|用例调度结束| Close["Draining → Closing · 处理已登记资源"]
    Prepare -->|准备失败，回滚| Close
    Ready -->|组级检查失败| Close
    Restart -->|重启失败，隔离并收尾| Close
    Close -->|清理成功且会话健康| Closed["Closed · 释放预留路径"]
    Close -->|已标记隔离或清理出错| Quarantined["Quarantined · 保留预留路径"]
```

**准备时逐个登记。** Manager 按主机、SSH 端口和路径预留资源范围。对每个待启动的角色，Session 先记录 `launch-intent`，再调用驱动的 `Start`。只要返回了资源 ID，就立即加入清单，即使 `Start` 同时返回错误。启动成功后，驱动的 `Ready` 检查就绪状态并补全挂载身份。若第二个客户端启动或就绪检查失败，Session 仍能用独立的清理超时逆序回滚已登记的资源。子目录挂载会延迟到 Case 在源挂载中建好测试子目录后启动。[会话准备与回滚](../internal/environment/session.go) · [客户端拓扑](client-topology.md)

**重启时更新当前资源。** 以另一个 Managed 用例 `data.fsync_crash_recovery` 为例，写端完成 `fsync` 并关闭文件后，框架核验写端身份，执行受控崩溃并确认退出。Session 在所有旧客户端停止后才启动替代客户端。若本轮会话为 `S1`，第一次整组重启会把写端资源从 `S1-client1` 换成 `S1-r1-client1`。Runner 按新的挂载身份绑定 Helper，写端复用原缓存，读端使用新缓存，重新打开文件核对内容、元数据和 EOF。两代资源都记在同一份 `S1-resources.json`。另有 `RestartRole`、`StopRole` 供用例单独替换或停止某个角色。[恢复用例](../internal/cases/definitions/data/fsync_crash_recovery.yaml) · [重启后绑定挂载](../internal/runner/remount.go)

**关闭时按所有权回收。** 上层调度器负责停止派发、等待在途 Case 返回。`Close` 中的 `Draining` 随即转为 `Closing`，Session 按登记顺序的逆序处理资源。Managed 客户端标为 `Owned=true`，正常关闭时由驱动卸载并停止。Attached 会话同样记录实际主机和挂载身份，但其客户端标为 `Owned=false`，Case 的 Helper 退出后原挂载继续服务。直接指定 `--mount` 也会构造单客户端 Attached Group。重复调用 `Close` 会返回首次关闭的结果。正常关闭会释放本次运行中的路径预留，跨任务互斥由环境锁管理。[关闭实现](../internal/environment/session.go) · [Attached 资源登记](../internal/environment/attached.go) · [环境锁](environment-lock.md)

## 失败后还能否继续，去哪里看证据

在本次运行的 `report.json` 中，`Cases[].Status` 记录用例判定，`Groups[].State` 记录组状态。一次断言可以是 `FAIL`，同时 Group 在安全回收后正常 `Closed`。[报告字段](../internal/report/model.go)

| 发生了什么 | 后续行为 | 从哪里查 |
| --- | --- | --- |
| 文件内容或元数据与预期不符，清理成功、会话健康 | 记录 `FAIL`，可以继续执行后续 Case。 | 看该例的 `Checks`，按 `InstanceID` 找角色事件。例如 `I2-client2-events.json` 记录截断用例读端的操作。 |
| 客户端准备失败 | 本组用例无法开始，已登记资源进入回滚。如果回滚成功且会话健康，组状态可以是 `Closed`。 | 看 `Groups[].Errors` 中的准备错误，沿 `Groups[].ResourceJournal` 查最后登记和停止的角色。 |
| 用例为 `ERROR`、用例清理报错或会话被判定不安全 | 停发本组新用例，取消并等待在途工作。标记隔离后，关闭时仍尝试回收可以安全停止的自有客户端。 | 看组错误、报告的 `CleanupErrors` 和资源台账。驱动停止客户端失败时会记录 `residual`。 |
| Helper 退出无法确认，可能仍在访问挂载 | `HoldCleanup` 暂缓回收自有客户端，保留现场，最终为 `Quarantined`。 | 用 `SessionID` 找到 `<SessionID>-resources.json`，查看 `retained-active-helper` 对应的角色、PID、启动标识 `StartToken` 和挂载标识 `MountID`。 |

资源台账按 `Action` 和 `Resource.Role` 记录每一步，组摘要的 `PrepareCount`、`RestartCount` 和 `CloseCount` 可用来核对次数。组被隔离或出现清理错误后，后续 Group 只能选用未受影响的资源。若发生问题的是全局独占组，本轮剩余的 Group 都会被阻止。[用例调度](../internal/runner/case_schedule.go) · [结果与清理错误](../internal/runner/group_outcomes.go) · [组调度](../internal/runner/group_schedule.go)

## 文件系统和专用缓存的 Session

| 会话 | 管什么、何时回收 | 如何与报告关联 |
| --- | --- | --- |
| `filesystem.Session` | Managed Group 用 `existing` 核验和借用已有文件系统，用 `create` 创建本组的测试文件系统。只有本组确认拥有、组正常关闭、用例均为 PASS 或 SKIP 且资源清理无错误时，才删除该文件系统。 | 沿用 Group 的 `SessionID`，在 `filesystem-<SessionID>.json` 中查看 `owned` 和 `status`。[文件系统生命周期](filesystem-lifecycle.md) |
| `cachegroup.Session` | 管理 `isolated` 专用缓存的进程、成员和目录。纯缓存 Group 按 Case 创建，客户端与缓存联合测试按 Group 共享。借用已有缓存组只做观测。 | 缓存会话生成自己的 ID。用 `Cases[].cache_session.SessionID` 定位 `cache-sessions/<缓存会话ID>.json`。[缓存资源生命周期](cache-resource-lifecycle.md) |

联合测试使用三种会话时，Runner 依次准备文件系统、专用缓存、客户端，按相反顺序收尾。客户端清理无法确认时，会保留缓存所有权供恢复。纯缓存 Group 直接进入缓存执行路径。[联合缓存收尾](../internal/runner/joint_cache.go) · [纯缓存用例执行](../internal/runner/cache_resources.go)
