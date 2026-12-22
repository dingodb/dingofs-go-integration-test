# DingoFS 集成测试环境 YAML 最终设计

2026-12-17 · v4 已实现 · [现行使用说明及运行示例](../configs/environments/README.md#三种入口如何选集群)

每个执行环境保留一份清单。已有挂载使用 `attached`，开发自测使用 `dev`，集成测试使用 `integration`。三者共用连接信息，开发和集成分别维护客户端与缓存资源。Suite 和 Run 的版本独立。

| 环境 | 开发 MDS | 集成 MDS | 集成已有缓存组 |
| --- | --- | --- | --- |
| [16-TiKV](../configs/environments/16-TiKV.yaml) | 10.220.32.16:6910 | 10.220.32.16:6910 | 未登记 |
| [40-dingofs-DingoStore](../configs/environments/40-dingofs-DingoStore.yaml) | 10.220.32.16:6910 | 10.220.32.42:26900 | client-gn-auto |

开发自测在 `dev.mds` 填写单个地址。按地址选择管理工具、建卷存储和协调身份，另建临时卷。开发缓存只有显式提交缓存二进制并选择联合测试时才启用，随开发 MDS 注册和回收。集成测试的 `integration.remote_cache.borrowed` 和 `integration.remote_cache.isolated` 使用 `integration.mds`。已有挂载的实际缓存状态需另行核实。

---

以下保留 v3 设计记录，供维护旧清单和从 v2 迁移时参考。

## 一、日常维护时改哪里

| 维护动作 | 配置归属 | 规则 |
|---|---|---|
| 改主机、服务入口、挂载、端口、可用缓存池 | `configs/environments/` | 一个集群一份清单，登记实际存在或获准创建的资源 |
| 改客户端读写缓存、预读或写回参数 | `configs/profiles/` | 通过 Profile 复用策略，环境文件只登记基础程序和配置路径 |
| 选择已有挂载或动态客户端，指定客户端数量、同机要求和用例 | `configs/suites/` | 每个有客户端的测试组合选择一种方式。沿用现有 Attached 显式声明、Managed 默认规则 |
| 调整日常、发布、混合回归或专项执行 | `configs/runs/` | 选择套件及顺序。节点任务声明控制节点和资源白名单 |

公共清单不设 `environment.mode`，不按 Attached、Managed、同机或故障场景复制文件。`filesystem.mode: existing` 表示使用已有**文件系统**，Managed 可以在它上面新建客户端。纯缓存成员测试无需为了进入某个套件而创建客户端。

## 二、不同使用方式如何共存

| 需求 | 需要登记的资源 | 运行结束后的边界 |
|---|---|---|
| 共用信息 | `id`、`driver`、所用主机。可指定共享的 `cleanup_timeout` | 同一环境使用相同的 ID 与协调节点，控制机和节点按各自职责持锁 |
| 仅 Attached | `attached.expected_mount` 与 `attached.clients`。每个角色明确主机、挂载点，按需填写实际配置文件和指标端口 | 允许读写、清理本次测试数据。保留挂载、进程和既有缓存 |
| 仅 Managed | `mds`、`filesystem`、控制端 `dingo_binary`，以及 `managed` 中的主机顺序、程序、工作根、端口和超时 | 回收本次客户端及临时挂载。已有文件系统保留，异常时工作根下保留诊断日志和生成配置 |
| 两种方式共存 | 同时声明上面两区，同名角色分别绑定。缺少所选资源时明确报错，禁止自动换模式 | [16 串行清单](../configs/runs/16-tikv-regression.yaml)先用已有挂载，再动态创建客户端。共存不代表跨任务并发授权 |
| 使用远程缓存 | 按需填写 `mds`、管理程序和 `remote_cache`。借用组在 `borrowed` 登记端点，临时实例在 `isolated` 填写主机、监听地址、工作根和分用途的端口 | 借用组不回收，专用池仅回收本次分配的实例及目录。纯缓存任务可以省略两个客户端分区 |
| 节点本地执行 | `workers.<主机名>` 登记节点工作根和节点上的管理程序，Run 路由选取允许的资源 | 仅传递选定资源。保留现有节点锁、凭据隔离和专项授权要求 |

### 16 集群的双模式示例

下例展示核心配置，省略了正式清单里的两个专用池以及挂载配置和指标采集字段。直接使用下列 v3 清单可生成 Attached 全部 58 项计划和 Managed 的 `no-cache` 组合。执行完整回归应保留专用池和采集信息。

```yaml
version: 3
environment:
  id: cluster16
  driver: dingofs
  cleanup_timeout: 5m

  # 主机连接默认使用 SSH 密钥、端口 22 和连接超时 8s。
  hosts:
    node16: {address: sunjj@10.220.32.16}
    node17: {address: sunjj@10.220.32.17}

  # 集群入口和控制机上的管理程序。
  mds: ["10.220.32.16:6910"]
  filesystem:
    mode: existing
    name: dingofs-main-auto
  dingo_binary: /home/sunjj/pkg/dingofs/tools-v2/sbin/dingo

  # 借用已有挂载，保留原挂载和进程。
  attached:
    expected_mount:
      source: "DingoFS:dingofs-main-auto"
      root: /
    clients:
      client1:
        host: node16
        mount: /home/sunjj/dingofs-tikv
      client2:
        host: node17
        mount: /home/sunjj/dingofs-tikv

  # 按套件需求创建并回收客户端。主机列表按角色顺序排列。
  managed:
    hosts: [node16]
    binary: /home/sunjj/.dingo/components/dingo-client/main/dingo-client
    work_root: /tmp/go-auto-tikv-remote-only-20261118/client-work
    port_range: [51400, 51428]
    lifecycle:
      health_timeout: 60s
```

在 [Attached 套件](../configs/suites/filesystem/existing-mounts.yaml)中，`client2` 使用 node17 的已有挂载。在 [Managed 套件](../configs/runs/16-tikv-regression.yaml)中，`client_placement: same-host` 让 1～3 个角色都在 node16 动态创建，各自分配端口和目录。更换 node17 的挂载点只需修改 `attached.clients.client2.mount`。

40 集群只声明 `managed`，省略 `attached`。普通客户端按 node40、node41、node42 的顺序分配。同机套件使用列表首台，Worker 使用路由选定的节点。[40 全量清单](../configs/runs/full.yaml)继续按需借用共享组或使用专用池。

## 三、从 v2 迁移到 v3

以下路径均相对于 `environment`。本次调整集中在客户端分区，避免引入两套等价写法。

| v2 | v3 | 维护含义 |
|---|---|---|
| `clients.expected_mount` | `attached.expected_mount` | 保留挂载来源、根目录及逐端校验 |
| `clients.attached.<角色>` | `attached.clients.<角色>` | 角色、主机、实际挂载、配置文件和指标端口保持原值 |
| `clients.managed_hosts` | `managed.hosts` | 有序列表，保留元素顺序。普通拓扑按顺序绑定，同机取首台 |
| `clients.settings.runtime.ports.range` | `managed.port_range` | 仅缩短路径，沿用端口范围与运行时租约 |
| `clients.settings.lifecycle.cleanup_timeout` | `cleanup_timeout` | 两种方式共用的清理时间预算，避免藏在动态客户端区 |
| `clients.settings.lifecycle` 的其余字段 | `managed.lifecycle` | 保留健康检查、卸载、停止超时 |
| `clients.settings` 的其余字段 | `managed` 下的同名字段 | 程序、工作根、基础配置、覆盖项、远端 Helper 保持原有优先级 |

保留 `id`、`driver`、`lock`、`hosts`、`mds`、`filesystem`、`dingo_binary`、`remote_cache`、`workers`。纯缓存任务也可能需要 MDS 和管理命令，因此两项继续放在公共区。控制机与 Worker 的管理程序可能不同，分别配置。

默认 SSH 端口 22、连接超时 8 秒、文件系统超时 60 秒可省略。现场设置的健康检查 60 秒、清理 5 分钟及 40 集群的卸载和停止时间继续显式保留。按 YAML 标量值统计，两份正式清单合计由 v2 的 112 个降至初版 v3 的 100 个。首次提取公共字段后为 88 个。当前为 89 个，其中 16 集群 43 个，40 集群 46 个。新增的一项保留了 16 集群历史联合测试池的名字。新环境自动生成这部分信息。

### 远程缓存的维护和调度

客户端使用 `attached` 与 `managed`，远程缓存使用 `borrowed` 与 `isolated`，与 Suite 中的缓存资源模式一致。隔离范围包括缓存组、实例端口、工作目录和会话生命周期，多实例仍可使用同一台主机。旧字段 `remote_cache.managed` 仅作为输入别名，不能与 `remote_cache.isolated` 同时声明。

| 使用方式 | 新集群填写 | 框架负责 |
|---|---|---|
| 访问已有服务 | `remote_cache.borrowed.group` 和 `members` | 生成 `shared` 绑定，验证预期端点，保留服务 |
| 启停测试实例 | `remote_cache.binary`、`remote_cache.isolated` 下的 `host`、`listen_ip`、`work_root` 和 `ports` | 按用途生成组名前缀、节点 ID 和工作目录，按会话分配和回收 |
| 保留现场资源 | 正式清单的 `remote_cache.isolated.existing` | 保留原身份、目录与顺序。旧任务仍按创建时的输入和恢复记录处理 |
| 多组、跨机或单实例特殊配置 | 高级字段 `bindings`、`borrowed_groups`、`isolated_defaults`、`isolated_pools` | 共用校验和调度。拒绝重复的绑定、资源用途和端点 |

`members` 用于成员测试，`joint` 用于客户端联合测试，`capacity` 用于容量测试。只声明需要的用途。新增端口建议在列表末尾追加，修改原位置的端口可以保留 ID 和目录。示例和具体命令见[新环境配置](../configs/environments/README.md#新环境如何配置专用缓存)。

[环境加载器](../internal/config/inventory_cache.go)将简写展开到现有资源模型。联合测试沿用已有套件的逻辑名，16 集群已有的 `remote-only-test` 和 40 集群已有的 `lifecycle-tests` 各自保留。Worker 只接收路由允许且归属本机的资源，原有 Attached、Managed 和环境锁选择不变。

[模板生成器](../internal/config/inventory_template.go)支持单套件和 [Run 清单](../internal/regression/inventory.go)。串行选择取同一资源的最大成员数，各用途分别预留。发布清单按完整来源校验矩阵。模板中的程序、地址和端点由环境维护者按现场配置，旧清单的认证信息不会复制到模板。查看环境时可以按同一范围列出[缺失的资源和执行条件](../internal/config/inventory_capabilities.go)。

保留五个池的资源边界和静态端口。[调度器](../internal/runner/group_resources.go)按池登记节点、端口、工作根和成员端点。合并池会让原本独立的任务争用同一批资源，还会影响容量专项的 Worker 归属。动态端口需要同步解决执行前的端点预留、跨主机租约和失败恢复。当前可以在运行前核对每个成员的固定端点，运行时仍需检查资源是否可用。

## 四、运行前如何发现配错

| 阶段 | 目标行为 | 失败时提供的信息 |
|---|---|---|
| `validate --environment` | 严格检查已声明的全部资源。拒绝未知字段、重复键、版本混用、无效引用、固定端点冲突和不安全目录 | 文件名、字段路径、出错值的安全描述、冲突对象和修正建议 |
| `validate --config` 或 `--run-file` | 校验选定范围的角色、主机数、专用池成员数、Worker 归属。全套件校验覆盖该文件全部组合 | 套件、组合、资源名、所需数量和可用数量 |
| `plan --dry-run` 与 `plan --summary` | 只按选择申请资源。摘要增加去重后的角色、主机、挂载或工作根、端口预算、回收范围及锁来源 | 明确哪些是静态配置，哪些要到执行时才能确定。不得打印凭据或密码文件位置 |
| 在线预检与执行 | 核验真实物理主机、挂载身份、目录实际位置、程序、权限和端口租约。危险操作继续要求显式授权 | 无法确认资源归属或隔离时，在启动或清理前停止并保留证据 |

**校验范围。** 不要求填写未使用的能力。独立清单校验检查全部已声明字段。生成单项计划时，先检查公共结构、引用和跨模式隔离，再检查所选组合的资源需求。未使用分区的局部错误应具体标明影响范围，不能用模式回退掩盖。涉及共享路径或端点的风险始终阻断相关执行。

**跨模式隔离。** 同一物理主机上，拒绝把 Managed 客户端或专用缓存的工作根设在已有挂载点及其子目录内。若工作根包含已有挂载，检查实际分配和清理目录，禁止清理范围覆盖已有挂载。在线还需解析主机别名、符号链接和挂载关系。端口范围与固定端口交叉时，先排除已知保留端口，再核算同机并发需求，最终以运行时租约为准。

**预览反映实际绑定。** 早期验证中，调换 40 前两台动态主机后，75 项日常计划有 31 个目标变化，旧摘要没有体现。新版 `plan --summary` 和 JSON 中的 `resource_preview` 会列出角色与主机。文字摘要按资源组合去重，跨套件摘要显示对应批次号。下例为摘要示意。

```text
cluster16 · 共用环境锁
Attached  cross-client   client1 → node16   client2 → node17   保留原挂载
Managed   three-clients  client1、client2、client3 → node16    独立端口与目录，回收本次客户端
缓存成员   cache-members  member-tests 共 3 个成员             无客户端
```

## 五、实施与验收

- [独立校验](../internal/config/inventory.go)和[跨模式隔离](../internal/config/inventory_safety.go)检查清单、主机与路径。端口预算扣除静态预留，按单组同机客户端需求校验。多个组并行时由[端口租约](../internal/runner/client_runtime.go)决定实时分配结果。
- [解析入口](../internal/config/unified.go)按独立环境文件版本选择结构，[v3 适配](../internal/config/inventory_v3.go)统一为内部模型。保留原始来源摘要和字段位置，回归路由、串行清单和 [Worker 投影](../internal/config/worker_environment.go)使用统一入口。
- [维护命令](../configs/environments/README.md#新建和查看环境)支持模板生成、能力查看和字段差异对比。[计划预览](../internal/runner/resource_preview.go)只输出允许展示的资源信息。
- 两个正式文件沿用原路径。迁移私有副本时保留原有凭据引用，将旧版清单与对应的 Runner 保存在活动目录之外。已有任务的恢复应使用任务原始版本、输入及锁记录。

### 迁移验证

两份正式环境的 9 个临时缓存实例逐项核对。以下 10 份离线计划分别使用迁移前后的程序及清单校验。排除环境输入和选择摘要的变化后，任务、路由和资源预览一致。全量和发布的矩阵摘要一致。各计划有交集，数量不能相加。

| 集群 | 运行清单与选中项 |
|---|---|
| 16-TiKV | 串行 90 项。Attached 58 项，Managed 套件 32 项，其中 24 项需要动态客户端，8 项仅测缓存 |
| 40-dingofs-DingoStore | 全量 274、发布 259、日常 75、冒烟 14、缓存一致性 40、缓存观察 3、进程故障 7、容量 2、诊断 8 |

[配置回归测试](../internal/config/inventory_v3_test.go)覆盖单模式、双模式、纯缓存、缺少资源、跨模式目录冲突、端口耗尽、版本混用及旧版兼容。[专用池测试](../internal/config/inventory_pools_test.go)对照两种写法，检查节点顺序、换盘、跨主机覆盖和 Worker 投影。[命令行测试](../internal/cli/inventory_test.go)覆盖模板生成、覆盖保护、角色顺序和凭据路径脱敏。

### 现场验收状态

- 40 集群的 Managed 双客户端冒烟通过 2 项。
- 16 集群的 Attached 冒烟在既有挂载首次写入时阻塞。Managed 冒烟在新建客户端的健康检查阶段超时，日志记录了对象存储上传超时与重试，用例未执行。两次结果均未通过，需在存储写入恢复后重新验收。
- 等待请求退出后，按运行 ID 和文件身份清理了本次测试文件和健康探针，正常卸载临时挂载并核实进程、端口和租约。原有挂载未变，按[环境锁恢复流程](environment-lock.md)恢复环境。环境锁恢复只说明资源已核实，存储写入能力仍待验证。
