# DingoFS 集成测试环境 YAML 设计评审

> **历史记录**　[历史评审与实测](../README.md#历史评审与实测) · [现行环境清单](../../configs/environments/README.md)。结论、配置和行号对应当时版本。

> 迁移记录（2026-12-16）。本文记录改造前的清单和实验。当前已采用每套集群一份 v2 公共清单，实际字段和命令见[维护说明](../../configs/environments/README.md)。下文示例是早期设计草案。

2026-12-16 · 对象为 go-auto 工作区的环境清单、套件、运行清单、配置加载和计划生成逻辑。以下验证均在离线条件下完成，变更实验使用临时副本。没有连接集群、启动客户端或操作缓存。

**建议优先让错误配置在运行前失败，然后把 40 集群改为一份资源清单派生四种执行方式。** 当前最影响测试可信度的两个问题是漏写主机可以改变执行位置、字段写错层级仍能通过校验。复制 YAML 会放大这两类风险。现有的环境锁、借用与自管资源边界、按角色选择 Profile、显式故障和管理授权都值得保留。

## 一、目前维护的内容

按 [configs/environments](../../configs/environments/) 顶层 YAML 统计，共 2 个集群、6 份有效入口。排除归档、示例和 [CI 生成模板](../../configs/ci/environment.template.yaml)。表中批次和任务数来自 [40 全量清单](../../configs/runs/full.yaml) 的离线计划，包含观察项和不支持项。

| 环境入口 | 客户端与执行位置 | 使用边界 | 全量批次 / 任务 |
| --- | --- | --- | ---: |
| 40 主环境（`configs/environments/40-dingofs-DingoStore.yaml`） | 控制机经 SSH 连接 node40、41、42，各一个客户端角色 | 已有文件系统、共享缓存、3 个隔离池按需使用 | 24 / 245 |
| 40 同机（已合并）（`configs/environments/40-dingofs-DingoStore.yaml`） | 控制机经 SSH 在 node40 管理双端 | 子目录挂载和文件系统管理 | 6 / 14 |
| 40 本地客户端（已合并）（`configs/environments/40-dingofs-DingoStore.yaml`） | Runner 在 node40 本机管理双端 | 进程中断与恢复，可借用共享组 | 2 / 13 |
| 40 本地磁盘（已合并）（`configs/environments/40-dingofs-DingoStore.yaml`） | Runner 在 node40 本机管理缓存节点 | 仅容量池与磁盘夹具，无客户端 | 1 / 2 |
| [16 Attached](../../configs/environments/16-tikv.yaml) | node16、17 已有挂载 | 借用挂载，只清理测试数据 | 独立清单 |
| [16 Managed（已合并）](../../configs/environments/16-tikv.yaml) | 3 个客户端角色都在 node16 | 动态客户端与 2 个隔离池 | 独立清单 |

### 维护成本集中在哪里

- **一处变更多处同步。** 40 的 4 份文件重复环境 ID、驱动、模式和 MDS。前三份的 `filesystem` 和整个 `clients.settings` 解析后完全相同，包含程序路径、基础配置、工作根、端口范围和四个超时。改一次客户端路径需要维护 3 处。
- **同一物理资源有两份定义。** 共享组成员出现在主环境和本地客户端环境。容量池的节点、地址、端口和工作根出现在主环境和本地磁盘环境。4 份文件共写了 9 次 `dingo_binary`，只有 2 个路径，实际差别是命令在哪台控制机执行。主环境内 5 个缓存节点也使用同一个缓存程序路径。
- **换主环境容易漏换路由。** `--environment` 替换完整环境。在 v3 全量清单中它指定主环境，其余路由仍读取各自文件。仅调整个人主环境，另外 29 个计划任务仍依赖独立路由定义。尤其要核对同机 SSH 连接信息和节点本地工具路径。进程故障清单（`configs/runs/cluster40-process-fault.yaml`） 还重复声明了本地执行节点和工作根。
- **环境事实散落在用例与文档中。** [16 Attached 套件](../../configs/suites/filesystem/existing-mounts.yaml) 的两个 Profile 重复了预期挂载源和根目录。[环境说明](../../configs/environments/README.md) 写了 5 份文件，漏了本地双客户端入口，基础配置的引用数也少算了一份。

## 二、离线修改实验与优先级

以 40 主环境为基线，每次只修改一项。普通路径使用 `filesystem.yaml` 的 `validate` 和 `integration` 的 `plan --dry-run`，缓存路径使用 `cache-member.yaml` 的 `validate`。另对比 Go 加载器返回的全部 3 个客户端分组。以下是人为构造的反例，当前正式配置未发现表中所示的端点冲突。

| 优先级 | 单次修改 | 现有行为 | 建议的验收标准 |
| --- | --- | --- | --- |
| P0 | 删除 `clients.instances.client1.host`，保留空实例 | 校验通过，仍有 26 项。绑定结果从 node40 变为本地 | 新格式要求 `host` 或 `local: true` 二选一，按路由校验本地执行者。旧格式对隐式本地给出定位提示 |
| P0 | 分别在 Managed 实例中添加错误的 `profile`、`mount`、`subdir` | 三次都通过，3 个分组均与原始结果完全相同，Profile 仍为 `no-cache-stage-off` | 报出无效字段的文件、行号、路径和应放位置。保留同时服务 Attached 和 Managed 的合法挂载信息 |
| P0 | 将 MDS 端口改成 `nan` 或 `70000` | 普通路径通过且生成 26 项，缓存路径拒绝 | 所有入口复用同一个端点解析器，端口为 1 到 65535 的整数 |
| P0 | 将 `member-tests.slot1` 的端口改成同 IP 借用成员的 50020 | 普通和缓存路径的离线检查均通过 | 归一化后，借用成员与可启停、回收的专用成员占用相同端点时拒绝，错误中列出双方资源路径 |
| P1 | 新增未使用的主机，SSH 端口为 70000，或新增未使用的 client4，使用相对基础路径和端口 2 | 所选套件通过 | 增加全清单检查，非法定义报错，合法但未引用的资源仅提示 |
| P1 | 覆盖项使用缺失的 `from_env` 变量，或拼错为 `enable_cachhe` | 变量缺失时 `validate` 通过，离线计划失败。拼错的键两者都通过 | 区分静态语法、变量可用性和目标版本支持性。离线缺少程序模板时明确标为待核实 |

反向也有同类问题。在 [子目录套件](../../configs/suites/management/subdir.yaml) 的 `subdir-scope.clients.client2` 写入不存在的 `host` 或不合法的 `work_root`，配合同机环境仍能通过校验，这些值在绑定时被环境字段替换。环境实例和套件角色共用 [clientDocument](../../internal/config/load.go#L116)，[bindEnvironment](../../internal/config/environment_file.go#L148) 再按模式选字段。建议拆成两个输入类型，复用规范化后的内部模型。仅对肯定无效的字段报错，混合模式按实际使用者判断，保留[同一环境服务两种模式的示例](../../internal/cli/testdata/binding/existing-environment.yaml)。

已有的 [严格解码](../../internal/config/unified.go#L19) 能拦截未知键，实验中的未知主机引用、两个专用成员端点重合、无效共享组绑定和反向端口范围也均被拒绝。可在 [普通 MDS 校验](../../internal/config/load.go#L399)、[缓存校验](../../internal/config/cache_resources.go#L85) 之间统一规则。动态端口范围与固定端口交叉时沿用 [运行期排除与租约](../../internal/runner/client_runtime.go#L29)，检查扣除预留后能否满足并发需求，避免把区间交叉一律判为冲突。

## 三、建议的维护方式

**环境清单描述可用资源及归属，执行视图描述从哪台机器使用哪些资源，套件描述要验证的行为。** 先复用现有主环境和套件，只引入一份很小的视图定义。视图指从主清单选取资源、明确控制机与角色位置的配置。无需再给每个测试组合复制完整环境。

| 变更场景 | 建议只改这里 | 约束 |
| --- | --- | --- |
| 更换 MDS、主机、文件系统、共享组成员、专用池端口和工作根 | 集群主清单 | 同一资源有稳定标识。区分环境锁的 `id` 和缓存系统的 `cluster_id`，两者可以不同 |
| 换客户端版本、基础文件、端口范围、生命周期超时 | `clients.settings` 及必要的主机或实例差异 | 相同缓存程序路径可设池默认值，节点显式保留端点和工作根。管理工具按实际控制机取值 |
| 从跨机切为同机、改本地执行节点、仅允许使用容量池 | 具名视图 | 只能引用已登记的节点和池，指定控制机只能使用其本地资源。禁止通过视图修改资源所有权 |
| 变更读写端缓存策略、子目录关系、缓存成员数、拓扑要求 | [客户端 Profile](../../configs/profiles/clients/)、[拓扑配置](../../configs/profiles/topologies/) 与 Suite | 沿用 `client1/client2` 角色，现有 `environment_profiles` 表示测试组合，保持独立 |
| 选择回归范围、重试、并发和执行视图 | [运行清单](../../configs/runs/) | 清单只引用视图名。进程故障、管理操作和磁盘操作继续依赖执行时显式授权 |
| 更换操作者、SSH 凭据或控制机部署位置 | 受控站点配置与私有凭据引用 | 共享文件不保存密码。优先 SSH 密钥或 `ssh_password_file`。按主机引用，不把私有值写入派生文件和评审输出 |

### 用 40 集群试点

见 [完整视图示例](cluster40-views.example.yaml)。这是设计草案，**当前 Runner 不能将它作为 `--environment` 读取**。下例只展示两个都在 node40 上、但控制位置不同的场景。

```yaml
views:
  same-host:
    controller: orchestrator
    filesystem: existing
    clients:
      client1: {host: node40}
      client2: {host: node40}
  local-clients:
    controller: node40
    filesystem: existing
    clients:
      client1: {local: true}
      client2: {local: true}
    borrowed_bindings: [shared]
```

1. `main` 沿用主环境，`orchestrator` 指发起回归的控制机。远程同机视图只取 node40 连接信息和公共客户端设置。节点本地视图把两端绑定到该节点上的 Runner，命令使用节点自己的 `dingo_binary`。
2. 只按白名单展开。引用 `shared` 才引入绑定和对应成员。磁盘视图只取 `capacity-tests`，核对所有节点均属于控制机后转为本地。节点本地任务不携带主机清单、SSH 凭据或主控制机锁目录，保留 [worker 的本地锁](../../internal/regression/remote.go#L215)。
3. 先生成与现有环境文件兼容的结果，用现有加载器校验。后续可在 Go 内存中完成同一过程。当前环境文件允许省略版本或写 1，Suite、Run 的版本分别演进。若新增环境语法，独立版本化。当前 [解析器](../../internal/config/load.go#L231) 禁用 YAML 锚点、别名和合并键，建议保持，避免多层继承导致列表覆盖和权限扩张。

### 16 集群与分布式存储约束

- **保留两种所有权。** 16 的两份清单可以共享主机身份与 `cluster16` 锁。Attached 仍只借用挂载，Managed 只管理本次创建的资源。挂载源和根目录的预期值作为经确认的环境事实维护一次，套件负责断言实际挂载与预期一致。运行时探测结果仅作为实际值。
- **区分角色数、物理机数和故障域。** 40 的 `member-tests` 三个缓存成员都在 node40，16 Managed 的三个客户端都在 node16。可验证多进程行为。若用例要求跨主机、跨盘或独立故障域，套件声明最小独立主机数、磁盘或故障域要求，离线按清单预检，在线按主机标识、挂载设备和空间复核。不满足时给出阻塞原因。
- **锁和路径按站点维护。** 16 的固定仓库路径在单控制机下可以工作，换工作区或多控制机时须核实实际锁存储。40 使用 `DINGOFS_ENV_LOCK_DIR`。同集群所有调度入口应使用同一环境 ID 和支持跨机互斥的共享目录，详见 [环境锁](../environment-lock.md)。带日期的临时目录、个人工具路径可按站点集中声明，迁移前先核对归属及残留。
- **按需扩展 HA。** 当前客户端和缓存路径均要求单个 MDS 入口。需要测试 MDS 故障切换时，再区分服务端成员清单、客户端连接入口、当前可用能力，联动驱动和预检。直接向 `mds` 加多个地址会被拒绝。

## 四、怎样知道配置真正生效

### 统一默认值，分开核对覆盖范围和运行位置

[v3 路由](../../internal/regression/plan.go#L145) 单独读取部分环境字段。只从同机环境删除显式的 `ssh_port: 22`，普通加载器默认端口仍为 22，全量计划却报告 node40 与主环境不一致。反过来，分别更改本地双端控制机为 node41、该视图的基础配置路径、容量视图的端口 51241 为 51254，全量计划均通过，仍为 274 项且 `matrix_sha256` 不变。更换同机文件系统名则如期被拒绝。

[矩阵摘要](../../internal/regression/release.go#L31) 负责冻结场景、分组、契约与分类。[输入文件哈希及计划指纹](../../internal/regression/plan.go#L367) 已记录输入变化。建议在两者之间增加一份**脱敏后的生效环境差异**，方便评审人直接看到哪台机器、哪个端点、哪份基础文件发生了变化。

- 环境加载和回归路由共用一套默认值与规范化逻辑。先解析别名、端口、路径和角色位置，再比较物理资源。对同一池的不同视图，允许 SSH 与本地执行方式不同，实际主机、端点和工作根必须一致。
- 按 `路由 → 角色 → 主机 → 程序和配置 → 所用缓存和权限` 输出来源。客户端参数从低到高依次为基础文件、[`base_config_overrides` 的 settings、主机、实例三层](../../internal/config/environment_file.go#L80)、Profile 显式参数和 Runner 管理的运行参数。标出被覆盖值来自哪一层。重用 [合并及脱敏逻辑](../../internal/drivers/dingofs/base_config.go#L16)，不输出密码、密钥和敏感变量原值。
- 对 迁移前的客户端基础文件 可随版本登记预期 SHA-256。在线计划按每台实际客户端读取的内容比对，并用目标程序模板确认参数支持性。离线计划只能确认引用和已知的静态规则，不能保证不同机器上同路径的文件内容相同。

## 五、实施顺序和验收

| 阶段 | 最小改动 | 验收 |
| --- | --- | --- |
| P0 先补防错 | 在 `internal/config` 补负例与字段归属校验，统一 MDS、借用与专用端点检查。对旧空实例按路由提示 | 第二节的错误有精确定位。合法节点本地、混合模式、仅缓存和 CI 模板仍可解析 |
| P1 减少重复 | 先做独立环境清单检查和 40 视图展开对照，接入 [现有离线质量脚本](../../tools/check_regression_quality.py)。同时生成环境索引并检查遗漏 | 所有 6 份入口均检查。3 个派生视图与旧文件解析值一致，逐批任务和权限不变。更改基础设置只需维护一处 |
| P1 让变化可审查 | 统一路由与环境解析，增加脱敏的字段来源、环境差异和每台机器的配置摘要 | 省略默认 22 不再误报。改控制机、端点和基础文件时能定位受影响路由，未获允许的差异直接拒绝 |
| P2 按需扩展 | 16 提取共用资产，保留两个权限入口。增加按版本生成的编辑器 Schema、物理故障域和设备能力 | 同机多进程与跨机覆盖可区分。迁移前后核对挂载预期、环境锁和资源清理边界 |

**已做可行性验证。** 用临时脚本按示例从主环境选取资源，将 3 个视图展开为现有格式。三份 YAML 解析后的结构分别相等。使用当前源码构建的 Runner 对原配置和临时配置逐批比较任务数组，包括场景 ID、分组、Profile、契约、定义摘要和分类。

| 入口 | 唯一场景 | 计划任务 | 前后任务数组与矩阵摘要 |
| --- | ---: | ---: | --- |
| [full](../../configs/runs/full.yaml) | 250 | 274 | 一致，含 8 个观察项、7 个不支持项 |
| [release](../../configs/runs/release.yaml) | 235 | 259 | 一致，沿用 full 的冻结摘要 |
| cluster40-process-fault（`configs/runs/cluster40-process-fault.yaml`） | 7 | 7 | 一致 |

重排 YAML 会改变文件字节哈希和计划指纹。切换时应等已有任务结束，保留旧快照供原任务使用，新任务使用新计划。上线前还需在受控环境核实节点身份、工具及基础文件、跨控制机互斥和回收行为。

以下命令可从仓库根目录复核现有格式的基线，假定 Go 工具链已在 PATH 中且 Runner 已构建。另已核对日常回归 75 个计划项、16 清单 2 批共 90 个唯一用例。三组 Go 测试均通过。

```bash
go test -count=1 ./internal/config ./internal/configfile ./internal/regression
runner=./bin/dingofs-test-runner
env40=configs/environments/40-dingofs-DingoStore.yaml
"$runner" validate --run-file configs/runs/16-tikv-regression.yaml
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/regular.yaml --environment "$env40"
for name in full release cluster40-process-fault; do
  "$runner" plan --dry-run --run-file "configs/runs/$name.yaml" --environment "$env40"
done
```
