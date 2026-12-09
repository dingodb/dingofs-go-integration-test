# Helper 设计与执行流程

文件操作 Helper 是 Runner 在测试客户端所在主机启动的独立进程。Case 在控制端编排步骤、给出预期值，Helper 在指定挂载上执行操作并返回实际结果。一个 Helper 可以跨多次请求持有同一个文件描述符，因此能验证“写端删除路径后，读端先前打开的文件是否仍可读”这类依赖进程状态的场景。

## 一次文件操作由谁完成

```mermaid
flowchart TD
    subgraph ctl["控制端"]
        R["Runner 为用例分配角色和挂载"]
        C["Case 编排操作、生成预期值"]
        S["Supervisor 管理一个角色的 Helper 连接"]
        L["检查账本记录预期值与实际值"]
        R --> C
        C -->|调用角色接口| S
        S -->|返回数据、字节数或 errno| C
        C --> L
    end
    subgraph target["该角色所在主机"]
        H["文件操作 Helper"]
        M["该角色的 DingoFS 挂载"]
        H -->|执行文件操作| M
    end
    S -->|经本机管道或 SSH 发送请求| H
    H -->|返回响应| S
```

普通单客户端用例使用一个文件操作 Helper。双客户端用例为 `client1`、`client2` 分别启动 Supervisor 和 Helper，两端可以位于同一台主机，也可以分布在不同主机。用例作者通过 `CaseContext` 的角色接口发起操作，并把实际结果交给检查账本。Runner 将账本和执行错误汇入报告。[角色分配](../internal/runner/group_case.go) · [双客户端执行](../internal/runner/dual.go)

**Attached 与 Managed 决定挂载由谁管理。** Attached 使用已有挂载，用例结束后原客户端继续运行。Managed 由 Group 的 Session 准备专用客户端，组内用例可以复用挂载，组结束时由 Session 回收资源。两种模式下，普通用例关闭各角色的文件操作 Helper 后，挂载均可继续供后续用例使用。[框架设计](framework-design.md)

## 同一二进制的内部入口

用户照常运行 `plan` 或 `run`。Runner 根据任务选择内部入口。本机文件操作直接启动子进程，远端文件操作通过 SSH 启动。省略 `remote_helper` 时，Runner 按当前二进制的 SHA-256 校验并复用远端缓存。缓存缺失或校验不通过时重新上传。显式配置 `remote_helper` 时，Runner 直接使用指定路径，文件操作会话仍须通过协议握手。[入口分派](../cmd/dingofs-test-runner/main.go) · [远端部署与预检](remote-helper-deployment.md)

| 内部入口 | 职责 |
| --- | --- |
| `--internal-helper` | 在角色挂载上执行读写、元数据等操作，在请求之间保存打开的文件描述符。下文的握手和事件记录都针对这个入口。 |
| `--internal-managed` | 在远端管理 Managed 测试客户端，持有客户端驱动和进程句柄。 |
| `--internal-cache-node` | 在远端管理测试使用的隔离缓存节点。 |
| `--internal-port-lease` | 在客户端所在主机分配和释放端口租约。 |
| `--internal-config-file` | 在远端读取或检查配置文件。 |
| `--internal-check-local` | 检查工作路径是否为绝对路径，排除 FUSE、NFS、CIFS 挂载及已有路径中的符号链接。 |
| `--internal-prepare-local` | 准备挂载、缓存、日志的工作目录，并返回客户端配置文件的目标路径。 |

最后两个入口在调用方所在主机执行。远端 Managed 进程也可以在自己的主机上调用它们。

## 文件操作会话如何建立和结束

1. **绑定角色与挂载。** Supervisor 首先发送 `hello`。Helper 校验协议版本、构建标识和身份字段，探测挂载，返回挂载身份和执行用户的 UID、GID 等信息。若已提供预期挂载身份，还要与探测结果一致。只做探测的 `ProbeOnly` 会话到此即可返回身份。普通双端用例中，写端创建本次实例的测试目录，读端通过自己的挂载加入同一目录。
2. **逐请求校验。** 请求和响应通过标准输入输出传输，每行一个有大小上限的 JSON 帧，大块读写拆成多帧。每帧携带运行标识 `RunID`、组会话标识 `SessionID`、用例实例标识 `InstanceID` 和角色标识 `ActorID`。同一双端用例的前三项相同，两个角色的 `Seq` 各自从 1 开始。Helper 在操作前复核挂载身份，Supervisor 核对响应是否回显了本次请求的完整头部，包括 `Seq` 和 `Op`。
3. **结束与保留。** 健康会话通过 `close` 释放描述符，由拥有测试目录的 Helper 按保留标记决定是否删除目录。普通双端用例先关闭读端，再关闭写端，各有独立的清理超时。若用例执行出错或读端清理失败，Runner 会要求写端保留实例目录，供后续排查。[协议字段](../internal/executor/protocol.go) · [Helper 请求处理](../internal/executor/helper_linux.go) · [Supervisor](../internal/executor/supervisor_linux.go)

## 双客户端示例 · 删除已打开的文件

`data.unlink_open_fd` 验证删除路径后两种读取方式的结果。读端用旧描述符仍能读出完整原文，按原路径重新打开则应返回 `ENOENT`。图中每条跨端调用都经过对应角色的 Supervisor，大块读写合并为一个逻辑步骤。

```mermaid
sequenceDiagram
    participant C as Case（控制端）
    participant W as client1 写端 Helper
    participant R as client2 读端 Helper
    C->>W: write 写入按种子生成的内容
    W-->>C: 实际写入字节数
    Note over C: 检查 write-complete，等待创建后的 10 秒一致性窗口
    C->>R: open_read_held 打开路径，保留描述符
    R-->>C: 打开成功
    C->>W: remove 删除路径
    W-->>C: 删除成功
    Note over C: 从删除返回起等待 10 秒，再观察读端
    C->>R: read_held 从旧描述符读取
    R-->>C: 返回数据，Case 核对 held-content
    C->>R: close_read_held 确保旧描述符已关闭
    C->>R: read 按原路径重新打开并读取
    R-->>C: 返回 ENOENT
    Note over C: 记录 path-enoent 和 path-converged
```

两次读取共用删除后的观察窗口。`ReadHeld` 从读端先前打开的描述符读取，读到 EOF 时 Helper 已释放它。`close_read_held` 可重复调用，角色会话保持可用，后续的 `ReadFile` 会按原路径重新打开文件。[用例定义与检查项](../internal/cases/definitions/data/unlink_open_fd.yaml) · [用例实现](../internal/cases/unlink_open_fd.go) · [双 Helper 文件描述符测试](../internal/executor/held_read_integration_test.go)

## 从报告追查失败

先在 `report.md` 找到失败步骤，再到同目录的 `report.json` 按 `GroupID` 和用例 `ID` 找到对应的 `Cases` 条目。

| 遇到的情况 | 从哪里查起 |
| --- | --- |
| Helper 未通过握手 | 查看用例的 `Errors` 和握手错误中附带的标准错误输出，核对协议版本、构建标识、角色和挂载身份。若失败发生在组准备阶段，查看该 Group 的 `Errors`。未建立会话的角色可能没有事件文件。 |
| 文件操作完成，结果与预期不符 | 查看 `Checks` 的预期值与实际值，再按 `InstanceID` 打开角色事件。例如 `<InstanceID>-client2-events.json` 中的 `Op`、`Seq` 和 `Result.Errno` 可以定位读端操作。本例最后一次 `read` 收到 `ENOENT` 正是通过条件，若仍能打开路径或返回其他 errno，该项即失败。 |
| 请求超时、连接中断或退出状态无法确认 | 查看事件的 `Error` 和 `Unknown`。已发出的 `write`、`remove` 等修改操作若缺少可信响应，会标记 `Unknown=true`，Supervisor 不会自动重发。若还涉及退出或回收失败，查看报告的 `CleanupErrors` 和该 Group 的 `ResourceJournal`，后者指向 `<SessionID>-resources.json`。 |

角色事件在组内用例调度收尾时写入。单纯的断言 `FAIL` 可以保留实例数据供比对。用例 `ERROR`、清理错误或会话安全错误会触发 Group 隔离。例如 SSH 意外断开时，本地 SSH 进程可能已经退出，远端 Helper 却仍在运行。若清理结果表明进程可能残留，Runner 会保留相关资源。[事件写入与隔离处理](../internal/runner/group_outcomes.go) · [报告字段](../internal/report/model.go)

## fsync 可见性用例的阶段记录

`data.fsync_visibility` 在本次运行目录内写入 `<InstanceID>-phases.jsonl`，每条记录追加后同步到磁盘。运行结束后，对应用例的 `phase_journal` 字段给出文件名，`fsync_execution` 给出执行方式。运行中也可以对该文件使用 `tail -f`。

| 在日志中看到的记录 | 能确认什么 |
| --- | --- |
| `startup` | 两个角色分别记录握手的意图和结果。A 创建实例目录、B 在自己的挂载上打开该目录，两端都成功后才下发写任务。 |
| `sync-open / intent` | Runner 准备派发写任务。若在此处中断，写入是否生效仍待核查。 |
| `sync-open / succeeded` | A 已确认写入并完成 fsync。若后面还没有 `reader-open / intent`，B 的观察尚未派发。 |
| `reader-open`、`release` | 分别记录 B 的观察和 A 释放写描述符的意图与结果。可信的读端结果带有实际字节数和摘要。 |
| `unknown` 或缺少结果 | 修改操作丢失可信响应时记为 `unknown`，Runner 不会重发。进程被强停时，末尾可能只有意图，应以最后一条完整记录为准。 |
| `cleanup` | 每个角色分别记录 Helper 关闭的意图和结果。客户端或挂载的回收情况应继续查该 Group 的 `ResourceJournal`。 |

默认 `--fsync-execution operations` 通过协议分块传输数据，由 Runner 逐字节核对。选择 `--fsync-execution stages` 时，A 在挂载所在节点按种子生成数据、写入并同步，B 首次打开文件后就地读取并计算 SHA-256。Runner 独立计算预期，核对摘要和长度。两种方式均保留原有四项检查，正式多客户端契约从写端同步成功响应起计时，满 10 秒才发起读端观察，期间 A 保持原描述符打开。该开关仅影响选中 Group 或 Suite 中的 `data.fsync_visibility`。[用例实现](../internal/cases/fsync_visibility.go)

要做对照，使用相同的配置和种子分别运行下面两条命令。每次 `run` 会生成独立的运行目录。如果环境显式配置了 `remote_helper`，升级时须同步更新各执行节点上该路径的程序，使其协议版本和构建标识与 Runner 一致。

```bash
"$runner" run --config "$config" --environment "$env_file" --group "$group" --fsync-execution operations
"$runner" run --config "$config" --environment "$env_file" --group "$group" --fsync-execution stages
```
