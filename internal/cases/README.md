# 用例设计与实现

[文档中心](../../docs/README.md) · [新增用例](#新增用例的接入约定) · [时序与隔离](#时序敏感用例的编排) · [逐项判据](#逐项用例描述) · [执行证据](#判定与证据)

| 目标 | 入口 |
|---|---|
| 使用已有动作编写普通 Case | [YAML 草稿、调试与接入](../../docs/case-authoring/README.md) |
| 查某条用例的定义或覆盖 | [用例目录](../../docs/generated/case-catalog.md) · [Suite 选择与维护](../../configs/suites/README.md) |
| 实现新的动作或专用流程 | [扩展动作与测试](#扩展动作与测试) · [框架扩展](../../docs/framework-design.md#5-扩展与验证) |

## 从定义到执行

1. [加载器](definition_load.go)读取内置定义和片段。[编译器](definition_compiler.go)检查输入，展开步骤并绑定动作与检查项。
2. `actor` 使用 `client1`、`client2`、`client3`。下文的 writer、reader 表示操作职责。双端通常由前者写入、后者观察，单端在同一角色上完成读写。
3. [动作执行器](action.go)执行可复用操作。需要保留句柄、回调或资源状态的专用流程由相应的 Go 实现处理。每个实例独立保存状态。
4. 查看 `step_executions` 和检查账本，按步骤区分操作失败、内容不符、未执行和证据缺失。跨端覆盖写的实例见[失败示例](../../docs/case-authoring/README.md#跨客户端覆盖写)。

### 独立故障用例

[故障定义](definitions/fault/)保留原编号。原生流程可引用[共享步骤片段](fragments/external-chaos.yaml)，迁移流程由 [同步脚本](../../tools/sync_fault_cases.py)记录原 YAML 路径、摘要、步骤、环境契约和故障配置。数量及来源见[故障定义说明](../../docs/fault-testing.md#用例定义)。重新构建后用 `cases list --category fault` 核对内置目录，用 `cases show TC-FAULT-EXTERNAL-CHAOS-001` 查看展开步骤。

独立故障用例由[专项套件](../../configs/specials/README.md)选取，实际运行须单独授权，结果见 `fault.json` 和批次 HTML 报告。普通回归中的[受控进程故障](../../configs/runs/fault/README.md)使用另一套入口和权限。

## 执行步骤与断言

**v2 用例按 `steps` 展开后的顺序执行。** `operation` 写业务动作，`actor` 指明执行的客户端。简写的每一步都要填写 `checks`，用固定中文短句列出通过条件。框架分配步骤 ID，并核对这些条件与实际动作的检查是否一致。新用例采用 v2。普通读写直接组合动作；需要跨步骤保存句柄、基线或故障回调的用例按 YAML 顺序驱动相应的 Go 阶段。每次运行独立保存状态。[用例迁移清单](../../docs/case-migration-inventory.md)。其中并发定位写是一个业务步骤，运行时展开为八个带客户端、块号和偏移的分支。[读写片段](fragments/write-read.yaml) · [并发用例](definitions/data/disjoint_pwrite.yaml)

两个动作失败后需要排查不同原因时，分别给它们一个步骤 ID。比如覆盖写后重新打开的用例把“打开路径”和“校验新版”分开。路径不存在时，报告在 `reopen-after-window` 记录打开失败，`verify-v2` 显示 `NOT_RUN`。打开成功但读到旧内容时，可以在 `verify-v2` 查看 `reopen-content` 的首个差异。不同 Suite 或 Profile 选取同一个 Case 时，报告沿用这些步骤 ID。[覆盖写后重新打开的用例 YAML](definitions/data/overwrite_reopen_visibility.yaml)

历史 v1 定义和报告仍可读取。所需客户端、能力、一致性契约及缓存成员由 Go 注册项声明。历史 first-open/stable/converged 检查键表示边界样本或逻辑等待窗口，实际时间见 `observations`。[按阶段展示检查与失败证据的样例](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/rename-check-presentation.md)

运行期间更新 `report.json` 和 `report.md`，收尾时写出 `junit.xml`。JSON 中每个用例的 `definition_snapshot` 保存当次参数、阶段说明和检查映射，Markdown 按该快照分组，显示原始检查 ID、PASS/FAIL、预期与实际证据，缺失检查显示“未记录”。它不会推断缺项是尚未执行还是中途未产出结果，也不会重新判定通过状态。用例耗时及各观察阶段最后一轮证据来自 JSON；全部逐轮证据仍在 `observations` 中。复杂缓存、生命周期等详细证据继续保存在 JSON 的原有字段中。

可用 `go run ./cmd/dingofs-test-runner-report --input /path/report.json --output /path/report.md` 从保存的 JSON 重新生成展示，无需连接集群或读取当前用例 YAML。旧报告没有快照时仅显示原始检查和观察证据，不补写历史步骤。带有通过条件的快照在同一行显示当时的中文条件、检查 ID、结果和证据。

`steps[].checks` 列出必须出现且通过的检查。Go 动作或 handler 执行操作，用 `check.Ledger` 记录证据。Ledger 拒绝未知或重复检查，缺少必需检查时用例无法通过。带步骤 ID 的完整定义中，每项检查可以写成中文通过条件 `expect` 和稳定的 `id`，也可以直接写检查 ID。两种写法可以混用，检查 ID 在同一用例内须唯一。运行中的 v2 步骤会先把 `START` 追加到 `<InstanceID>-steps.jsonl`，完成记录给出耗时、检查结果和可关联的 Helper 事件。最终记录可从 `report.json` 的 `step_executions` 查看。每步的 `results` 给出检查 ID、预期值、实际值和判定。通过 Helper 执行的调用还会出现在该步的 `helper_events` 中，可用客户端名和序号定位到原始操作。Markdown、JUnit 和终端会合并连续相同的成功调用，并对长列表保留首尾及异常；JSON 和步骤日志保留逐条明细。

用例位于 `definitions/`，[简写检查名称](compact_checks.go)对应已有动作的检查键和系统调用结果，动作实现和单元测试位于本目录。v4 Suite 在 `matrix` 中用 `profiles` 选择环境组合，`cases` 列出这些组合要执行的用例 ID。同一 Suite 内的用例与环境组合配对必须唯一。标签或分类选择器可自动选中新注册的用例。[跨客户端 v4 配置](../../configs/suites/consistency/namespace.yaml) · [缓存模式配置](../../configs/suites/cache/read-path.yaml)

`definitions/` 中的 `parameters` 是 Go handler 的执行输入：文件名、数据大小、数量等修改后，实际写入、读取和预期校验随之改变。Case 通过 `go:embed` 编入程序。草稿可直接用 `cases validate --file` 和 `cases show --file` 校验、展开。已有可复用动作支持用新 ID 直接运行草稿。修改正式目录中的 Case 后需要重新构建才能更新内置版本。`design` 保存固定的发布顺序、生命周期和文件布局等说明，修改它不会改变执行逻辑。

没有可调参数的用例省略 `parameters`；`cases show` 会显示“无可调参数”。

普通用例 YAML 省略 `tags`、`cache_layers` 和 `limitations`。目录和 CLI 通过用例 ID 保留既有查询标签。测试结论的适用边界可在用例说明中写明。

在[四种写入模式的跨端读回用例](definitions/io/random_sequential_pattern_matrix.yaml)中，作者只配置文件大小。写入模式固定为顺序、逆序、随机和重叠。报告按读端和模式展示实际读回的字节数、SHA-256 及其期望值。例如 `client2/overlap` 失败时，可以直接区分短读与等长内容损坏。原有的 `--tag multi-client`、`io`、`random`、`integrity` 查询仍可找到此用例。

此用例的报告保留原始 YAML 摘要，并通过 `case_contract_sha256` 识别执行契约。仅润色文字保留执行契约摘要。当前版本的严格审计还会核对原始 YAML 摘要，改写源文件后需要重新取证。修改 Go 实现中影响判定的行为时，在注册项中递增行为修订号。执行参数、必需检查和注册的执行要求参与契约摘要计算。缺少契约摘要的旧报告，仅在其原始 YAML 摘要与迁移基线匹配、且当前契约仍与该基线一致时可复用。IO 样板未登记旧基线，其验收报告须带契约摘要。

`cases show` 展示当前用例的角色、步骤和检查。对于 v2，还会展示动作、数据版本及引用片段的来源。执行契约摘要包含展开后的步骤顺序、动作修订号和执行参数，使用同一片段的用例也随其行为变化更新契约。

预期数据由输入参数、运行 seed 和数据版本确定，独立于读回结果。长度、内容或摘要检查使用这些预期值。报告中的已验证字节数仅统计实际通过的内容或摘要检查，不设最低量，不作为单独的通过门槛；读取次数、重试、指标采样或稳定性观察不会自动增加该统计。完整性要求由对应的长度、内容、摘要以及每文件或聚合检查保证，不能用字节总量代替这些检查。

例如，下面的 `parameters` 将改变 `definitions/fs/smoke.yaml` 的文件名和大小。

```yaml
parameters: {filename: sample.bin, version_size: 128KiB}
```

重新构建后，`fs.smoke` 会写入和读取 `sample.bin` 的 128KiB 内容，以同一参数生成预期长度和内容，再检查删除结果。`data.overwrite` 则分别验证两个版本。运行 `dingofs-test-runner cases show fs.smoke` 可查看生效参数、阶段说明和必需检查项；执行后的报告显示实际检查结果及已验证字节统计。

参数在加载时校验，未知字段、缺失值、不安全文件名和不满足场景关系的值会报错。普通完整读取最多 16MiB；直接缓存读取要求大小为 4KiB 的整数倍。摘要读取的边界场景另有范围约束，不能将截断测试配置成扩展、将追加后长度配置成超过读取上限，或改变固定的 64MiB chunk 边界语义。参数中的字节数支持整数、`KiB`/`MiB` 以及 `64MiB+1` 等边界表达式。

下文及 YAML 中描述性文字的具体规模对应仓库默认参数；调整参数后，以 `cases show` 展示的生效参数为准。新增可调参数时必须同时添加输入校验、执行读取和非默认值行为测试。

普通文件用例在本次运行的实例目录内操作，例如 `fs.smoke` 使用 `payload`，改名用例使用 `old` 和 `new`。文件内容通过确定性字节或独立摘要验证。配额、缓存成员故障和客户端重启等场景另外需要操作相应资源，所需能力和适用环境见各用例注册要求。

[自动生成的用例目录](../../docs/generated/case-catalog.md)提供按分类排列的用例总览，并链接到每个用例的 YAML 定义。使用 `dingofs-test-runner cases show <id>` 可以在终端直接查看用途、角色、含验收要求的步骤说明、检查项和限制。

Group 只负责配置分组和挂载复用。判定由用例和步骤确定。关闭后首次打开、并发原子性和原句柄检查均不等待普通窗口。缓存过期检查使用读端的 Inode TTL、Dentry TTL 加 1 秒或启动时的 Chunk 新鲜期加 1 秒。普通最终一致性用例可在 YAML 顶层声明 `consistency_window`，默认 10 秒。实际采样时间见 `observations` 中的 `round_started_elapsed`、`elapsed`。[一致性契约](../../docs/environment-yaml-configuration.md#一致性契约)

## 新增用例的接入约定

**先写一份 YAML 调试，确定覆盖条件后再接入 Suite。** Case 按顺序指定真实动作，Suite 选择环境组合。完整示例见[连续两次读回](../../docs/case-authoring/README.md)。

在 `definitions/data/repeated_read.yaml` 中写入以下用例。每次读回都实际打开并读取文件，独立核对长度和全部字节。

```yaml
id: data.repeated_read
name: 同一文件连续两次完整读回
parameters: {filename: read-twice.bin, version_size: 32KiB}
steps:
  - actor: client1
    operation: 写入文件
    generation: 1
    checks: [写入成功, 写入长度正确]
  - actor: client1
    operation: 读回校验
    generation: 1
    checks: [读取长度正确, 完整内容一致]
  - actor: client1
    operation: 读回校验
    generation: 1
    checks: [读取长度正确, 完整内容一致]
  - actor: client1
    operation: 删除并确认
    checks: [删除成功, 原路径不存在]
```

在目标 Suite 的 `cases` 中加入该 ID 前，先检查每一行 `cases: all` 的配置是否适合该用例。下面是[单端示例](../../docs/case-authoring/repeated-read.suite.yaml)。

```yaml
name: repeated-read
cases: [data.repeated_read]
matrix:
  - profiles: [single.no-cache.stage-off]
    cases: all
```

`actor` 指定执行客户端。涉及多个客户端的联合动作按原有示例省略它。`operation` 必须是已有动作名。`generation` 指文件内容版本，同一版本会生成相同的预期字节。重复读取时再写一个步骤，每次读取独立取证。简写不用填写步骤 ID，不支持变量、条件或循环。

**每步的 `checks` 必填。** 复制下表中的相应动作和检查，按原顺序填写中文名称。漏写、拼错、重复、调换顺序或添加动作不支持的条件，编译器会拒绝执行并提示该步的完整清单。旧版省略 `checks` 的简写草稿需要补上这些条件。带步骤 ID 和检查键的完整定义继续可用。

- `写入成功` 核对写操作成功返回。`写入长度正确` 还要求实际写入字节数等于预期长度。
- `读取长度正确` 核对读回字节数。`完整内容一致` 对比独立生成的预期数据，等长的旧版本也会失败。单独检查元数据大小时选用包含 `文件大小正确` 的动作。
- `删除成功` 核对写端删除调用结果。`原路径不存在` 核对查询结果。跨端覆盖写把这两项分到不同客户端的两个步骤中。

`cases show` 的文本预览同时显示操作成功条件和账本检查。展开的 YAML、JSON 用 `checks` 保存有内部 ID 的账本检查。操作成功条件由执行器检查返回值，调用证据在 `helper_events`，不重复计入账本。比如跨端覆盖写有 10 项账本检查，另有两次写入与一次删除的成功检查。

| 要验证的行为 | 可复制的用例 | 组合规则 |
| --- | --- | --- |
| 单端写、读、覆盖、删 | [基本读写](definitions/fs/smoke.yaml) · [同路径覆盖](definitions/data/overwrite.yaml) | 先写再读，同一版本可重复读，删除后需重新写入 |
| 双端覆盖写后读回 | [覆盖写可见性](definitions/data/overwrite_visibility.yaml) | 保留六步、角色和版本顺序，覆盖与删除各自计时 |
| 追加、缩小与读端可见性 | [追加](definitions/data/append_visibility.yaml) · [截断](definitions/data/truncate_visibility.yaml) | 各自先建立基线，保留同一轮的内容和长度检查 |
| 并发定位写 | [分区写入](definitions/data/disjoint_pwrite.yaml) | 准备文件、两端并发写、核验八个区段 |
| 属性与 inode | [改名](definitions/xattr/rename_preservation.yaml) · [跨目录移动](definitions/xattr/cross_directory_move_preservation.yaml) · [截短](definitions/xattr/truncate_preservation.yaml) | 准备、变更、对应的属性及长度核验 |
| 关闭后重开 | [缩小](definitions/data/close_to_open_shrink_visibility.yaml) · [扩展](definitions/data/close_to_open_extend_visibility.yaml) · [追加](definitions/data/close_to_open_append_visibility.yaml) · [跨块写](definitions/data/close_to_open_chunk_visibility.yaml) | 分三次发布并核验，保留对应大小约束与同步方式 |

这些用例都可以更换 ID 和名称，按原参数约束修改输入。各类动作对同一文件的预期内容不同，不能把单端版本写和并发定位写等混在一起。简写默认使用 v2 和 `regression`，可填写 `description`、`category` 和 `run_level`。未填写分类时，`fs` 对应基础功能，`xattr`、`metadata`、`meta` 对应元数据一致性，其余默认数据一致性。实际执行范围由 Suite 和 Profile 选择。

[校验草稿](../../docs/case-authoring/README.md#校验和预览草稿)与正式目录共用编译器。用 `cases show --file PATH --format yaml` 复核步骤、角色和检查键。草稿只在本次命令中可见。

正式 Case 随二进制构建。把文件放入 `internal/cases/definitions/<分类>/` 后需要重新构建 Runner，再用 `plan --dry-run --describe` 核对选择。只调整 Suite 时直接读取新配置。全量和发布必测还有[范围审核](../../docs/regression-quality.md)。

## 扩展动作与测试

只有已有动作无法验证目标时才开发 Go 动作，同时补齐参数校验、执行逻辑、证据和反例。重挂载、崩溃恢复、缓存故障等流程保留专用 Go 实现和显式步骤。专用动作绑定资源要求和生命周期，不能仅换一个用例 ID 复用。

1. 核对[默认步骤](actions.yaml)与[简写检查映射](compact_checks.go)，为新输入和未知字段增加编译器测试。
2. 在对应实现中记录实际值和独立生成的预期值。影响判定时更新行为修订号。新操作涉及远程调用时还要验证 Helper 的返回值及失败证据。
3. 参照[动作测试](action_test.go)注入短写或错误内容，确认失败能定位到正确步骤，后续步骤不会误报成功。以下命令在仓库根目录运行本地测试。

```bash
go test -buildvcs=false ./internal/cases -run '^(TestExecutable.*|TestOverwriteVisibilitySteps)$' -count=1
```

### 并发与隔离

新增用例可以先按默认独占策略接入。需要并行时，再分别核对组内和跨组策略。例如 `fs.smoke` 的组内策略允许并行，但两个 Group 共用同一固定挂载时仍须串行。若用例会重启客户端或读取共享缓存计数，还要把这些资源纳入判断。[并行调度与资源隔离](../../docs/group-parallel-execution.md)

普通用例复用现有客户端操作。需要扩展 Helper 操作或控制客户端重启时，参见[框架扩展说明](../../docs/framework-design.md#5-扩展与验证)。

## 时序敏感用例的编排

单端读写可以按需要重复。跨端覆盖写将每次写入和观察分开记录。追加、截断等动作把同一次采样的多个检查保留在一起。每个步骤使用单次调用的状态，发布后从对应操作返回时计时。

| 用例范围 | 当前必须保留的判定 |
| --- | --- |
| `data.sparse_seek_write`、`data.size_transition_matrix` | 空洞或零填充的摘要、EOF 和定位读取须与发布边界对应。 |
| `cache.*read` | 除完整读回外还要采集和校验 Profile 对应的缓存路径证据。 |
| 故障恢复、重挂载和同步持久性用例 | 需要维持故障时机、文件描述符状态与会话清理的原有顺序。 |

迁移这些场景时，以原有检查 ID、独立预期数据、观察时间和错误类别作为对照，并在目标环境取得新的执行证据。

所有场景通过 v2 定义执行。属于同一轮的检查放在同一步骤；句柄、已发布数据和观察时钟按用例实例保存。检查账本要求每个步骤的必检项齐全。

| 层次 | 当前实现及职责 |
| --- | --- |
| 定义与绑定 | 加载器校验参数，为 v2 展开片段并绑定动作，为 v1 绑定相应的 handler。 |
| 场景编排 | v2 按展开后的步骤执行。包含并发的动作在 Go 中协调分支。有状态动作保留原有发布点和释放时机。 |
| 共用判定 | `check.Payload` 生成独立预期；`check.Ledger` 记录必需检查；`visibilityProgress` 管理各阶段的最终观察边界。 |
| 操作与证据 | Client 接口、executor 操作追踪、`VisibilityObservation` 和报告快照：保留执行结果与判定依据。 |

以下三个可见性用例在可执行步骤内保留原有的发布和观察边界。

- `data.overwrite_visibility`：版本发布和允许的旧版本状态由场景指定，共用内容等待与检查账本。
- `meta.rename_visibility`：保留旧名、新名、目录项、属性及内容的同轮联合检查；不能拆成各自成功后即结束的独立等待。
- `data.fsync_visibility`：保留写端 fd 打开期间的读端验证及失败后的释放；fsync 可见性本身不证明故障后持久性。

`TestEmbeddedDefinitionsMatchSuccessfulHandlers` 已覆盖成功路径与 YAML 检查契约。`TestScenarioOracleContractRejectsCorruptionAndPreservesTransportError` 对上述三个真实注册 handler 注入等长错误内容和传输错误，分别验证独立预期、错误类别保留、未完成检查不能通过，以及 fsync 失败路径释放 fd。这些本地测试验证框架行为，不替代集群一致性测试。

迁移已有场景时，比较原有检查 ID、已验证字节数、错误分类和时序边界。普通挂载准备和回收由 Group/Session 负责。需要观察重挂载或故障的用例按自身契约控制生命周期。

## 逐项用例描述

以下示例按目标、前提、步骤和检查说明部分用例，数值取自当前 YAML 的默认参数。`run_level` 是用例定义的分类字段，Suite 通过 Group 的用例 ID 或集合选择执行范围。客户端挂载与缓存组预检属于组生命周期，具体的重挂载与故障用例可在步骤中显式触发生命周期操作。

### `fs.smoke`：基本读写

在仓库根目录运行 `./bin/dingofs-test-runner cases show fs.smoke --format yaml` 可导出完整定义。源 YAML 按执行顺序列出三步和对应的中文检查条件。

```yaml
steps:
  - actor: client1
    operation: 写入文件
    generation: 1
    checks: [写入成功, 写入长度正确]
  - actor: client1
    operation: 读回校验
    generation: 1
    checks: [读取长度正确, 完整内容一致]
  - actor: client1
    operation: 删除并确认
    checks: [删除成功, 原路径不存在]
```

`data.overwrite` 复用相同的写入和读回动作，在删除前增加覆盖为 v2、读回 v2 两步。[基本读写用例](definitions/fs/smoke.yaml) · [覆盖写用例](definitions/data/overwrite.yaml)

**目标：**确认单客户端可以完成最小文件写入、读取和删除。

**前提与参数：**使用组内的 `client1`；文件名 `payload`；根据 seed 生成 64 KiB 的 v1 数据。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 写入 | `client1` 创建并写入 v1。 | `write-complete/v1`：写入字节数为 65,536。 |
| 读取 | 同一客户端读取文件。 | `length/v1` 和 `content/v1`：长度、完整内容与 v1 一致。 |
| 删除 | 同一客户端删除并查询文件。 | `deleted`：文件不存在。 |

**通过条件：**三步的必需检查全部通过。

### `data.overwrite`：同路径覆盖写

**目标：**确认单客户端覆盖写后，重新读取同一路径得到新版完整内容。

**前提与参数：**使用组内的 `client1`；文件名 `payload`；v1、v2 均为 64 KiB，由相同 seed 和不同版本号生成。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 初始版本 | 写入 v1，再读取同一路径。 | `write-complete/v1`、`length/v1`、`content/v1` 全部通过。 |
| 覆盖版本 | 在同一路径写入 v2，再读取。 | `write-complete/v2`、`length/v2`、`content/v2` 全部通过，内容等于 v2。 |
| 删除 | 删除并查询文件。 | `deleted`：文件不存在。 |

**通过条件：**两版内容均正确，删除检查通过。本用例不单独判定数据来自哪个缓存层。

### `data.close_to_open_visibility`：关闭后跨客户端可见性

writer 写入、fsync 并关闭，reader 在关闭成功后立即首次打开，核对内容、大小和 mtime。

### `data.close_to_open_overwrite_visibility`：预热后的跨客户端覆盖写

writer 在同一路径发布三个各 1 MiB、内容不同的版本。v1 使用普通写入并关闭，reader 完整读取并预热旧内容与元数据；v2 同样普通写入并关闭，不调用 fsync；v3 使用 fsync 后显式关闭。独立 reader 在每版关闭成功后立即重新 open/read，再读取 stat，最终观察必须满足内容、长度、独立大小期望及 mtime。

### `data.remount_persistence`：重挂载持久性

Managed 双客户端 group 写入并 `fsync` 4 MiB，关闭写端 FD，reader 在旧挂载核对完整内容。runner 给隔离目录写入随机所有权标记，关闭 helper 并保留目录，然后经 Session 依次停止旧客户端、按相同 Profile 启动新客户端。新的 writer helper 只有在所有权标记、目录精确集合与 payload SHA-256/长度均匹配时才接管清理权限；reader 在新挂载首次打开并核对完整内容。报告记录重启前后两端的 PID、进程启动标识、挂载 ID 与文件系统来源。重启失败隔离 group、保留现场并跳过组内后续用例。Attached 缺少 client.remount 能力，此用例保留在选择集合中，由 plan/run 标记 SKIP。

### `data.writeback_restart_recovery`：本地 stage 重启恢复

沿用重挂载的 4 MiB 内容与所有权校验。runner 记录重启前 writer 的 stage 块数，停止两端客户端后仅复用 writer 原有的本地缓存目录；新 writer 等待 stage 块清零，独立 reader 再校验完整内容。报告记录缓存目录、stage 数和进程身份。若重启前没有观测到待上传 stage，用例为 INCONCLUSIVE，不能宣称验证了重放。

### `data.writeback_remote_persistence`：上传完成后全新缓存重挂载

同样执行 4 MiB `fsync`、旧 reader 基线与重挂载读取，但在停止旧客户端前要求 writer 的 stage 块连续两次为零。新 writer 使用全新缓存目录，以验证旧本地缓存不参与重挂载读取。stage 排空最多等待 2 分钟；指标不可用或超时会保留明确的失败原因。

### `data.fsync_visibility`：fsync 后跨客户端可见性

writer 创建并写入 4 MiB 确定性内容，调用 `fsync` 并保持写入 FD 打开。独立 reader 在 `fsync` 返回后重新打开同一路径，按本用例的普通观察窗口核对完整内容与长度。读端检查完成后 writer 显式关闭 FD；用例隔离目录由 helper 按既有策略清理。YAML 中 `sync-open.boundary` 和 `reader-open.after` 记录两个阶段的顺序边界，实际执行由 handler 和 helper 协议实现。此用例不检查重挂载或故障后的持久性。

### `data.overwrite_visibility` 双客户端覆盖写可见性

同一文件系统上的两个独立客户端访问 `payload`。v1、v2 各 64 KiB，内容不同。本用例使用 `final-consistency`，窗口为 10 秒。

| 步骤 | 客户端 | 验证与证据 |
| --- | --- | --- |
| `write-v1` | client1 | 写入 v1，核对写入字节数 |
| `read-v1` | client2 | 在窗口内轮询，确认读到完整 v1 |
| `write-v2` | client1 | 同路径覆盖写 v2，核对写入字节数 |
| `read-v2` | client2 | 覆盖写完成满 10 秒后读回，核对长度和内容 |
| `remove` | client1 | 删除文件，核验 Helper 调用、路径与返回结果 |
| `check-deleted` | client2 | 删除完成满 10 秒后查询原路径，确认已消失 |

**通过条件：**每次变更返回后各自开始计时，v1 在窗口内首次匹配即可建立基线。v2 和删除分别检查各自边界，返回旧版或删除后仍可见判为 FAIL。

### `data.unlink_recreate_visibility`：删除后同路径重建

**目标：**确认读端预热旧对象后，写端删除并以同一路径创建新对象时，读端不会持续返回删除前的数据。

**前提与参数：**同一文件系统的两个独立客户端 `writer`、`reader`；文件名 `payload`；v1、v2 各 64 KiB，由相同 seed 和不同版本号生成；收敛契约与窗口沿用其他双客户端场景。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 建立旧对象基线 | 写端写入 v1，读端在发布后的 10 秒边界读取。 | 写入长度、边界检查、读回长度和完整内容正确。 |
| 删除旧对象 | 写端删除，读端查询路径。 | 读端在删除后的 10 秒边界确认路径不存在。 |
| 同路径重建 | 写端在相同路径写入 v2，读端重新读取。 | 读端在重建后的 10 秒边界读到完整 v2。 |
| 清理 | 写端删除 v2，读端查询路径。 | 读端在删除后的 10 秒边界确认最终路径不存在。 |

### 分层路径、缓存节点和远程写回重启

[缓存专项说明](../../configs/profiles/clients/README.md#选择诊断入口)列出四个独立入口。`cache.layered_read` 在客户端测量本地加载和远程读取。`cache.joint_remote_node_read` 在独占成员测量命中、未命中和后端 GET。`cache.joint_remote_writeback_pending_restart` 与 `cache.joint_remote_writeback_flushed_restart` 先检查上传窗口，再中断自管成员。若无法观察到指定窗口，保留已有样本并报告证据不足。

### `cache.remote_read`：远程缓存读取路径

**目标：**确认单客户端直接读取的数据正确，并在一次可归因的测量窗口中观察到远程缓存命中。

**前提与参数：**Managed 的 `client1` 使用远程缓存填充 Profile（`cache_store=none`、关闭本地缓存、开启 stage 和 `fill_group_cache`，指定缓存组）。Attached 可在 `client1` 声明 `cache_metrics_port`，在线核验指标端点的挂载、文件系统身份及相同的有效参数；文件名 `payload`；v1 为 64 KiB；计数器静默窗口默认 1 秒。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 写入 | 写入 v1。 | `write-complete`：写入 65,536 字节。 |
| 预热 | 使用直接读取读出 v1。 | `warm-length`、`warm-content` 与 v1 一致；此步不单独判定缓存路径。 |
| 静默 | 读取客户端 `.stats`，等待静默窗口，再读取一次。 | 计数器无背景变化，指标中的客户端版本保持一致。 |
| 测量 | 再次直接读取 v1，随后读取 `.stats`。 | `read-length`、`read-content` 正确；`cache-path` 满足下文的远程缓存路径规则。 |
| 删除 | 删除并查询文件。 | `deleted`：文件不存在。 |

**通过条件：**内容和删除检查通过，测量窗口的远程字节与命中增加，miss 与本地加载不增加。

### `cache.remote_read_fill_false`：关闭写入填充后的连续远程读取

单客户端使用远程缓存组、`fill_group_cache=false` 和 CTO Profile 写入 64 KiB 新文件。写入前后采样客户端 `.stats`，要求远程组 cache 与 stage 写入字节不增加；首次和再次直接读取各自静默采样，均要求远程读取字节与命中增加、客户端 miss 和本地加载不增加。两次均完整校验内容，最后删除文件。指标缺失、版本变化或静默窗口有背景流量时为 INCONCLUSIVE。本用例不检查 S3 GET/PUT、服务端缓存占用或旧用例的 50 MiB 数据量。

### `cache.local_disk_read`：本地磁盘缓存连续直接读取

单客户端使用本地磁盘缓存 CTO Profile 写入 64 KiB 新文件。写入期间远程缓存填充和暂存字节不得增加。首次直接读要求本地缓存写入字节增加。客户端可能在返回数据后异步填充缓存。若首次读后本地写入、本地加载和远程读取的增量均为零，保留读前基线，每隔 50 毫秒补采一次指标，最多 5 次。期间不重复读取文件，补采后仍无填充则失败。第二次直接读要求本地加载字节增加。两个窗口都要求远程读取字节不增加，并完整校验内容。指标缺失、计数器重置或静默窗口有背景流量时为 INCONCLUSIVE。本用例不检查 S3 GET/PUT，数据规模小于旧用例的 50 MiB。

### `cache.local_disk_writeback_read`：本地磁盘缓存 writeback 写入及连续读取

单客户端使用本地磁盘缓存 writeback Profile 写入 64 KiB 新文件。写入时本地 stage 字节必须增加，远程缓存填充和暂存字节不得增加。后台上传可能在读前加载 stage；用例最多等待 10 个静默窗口，指标稳定后才分别测量两次直接读取。每次要求本地加载字节增加、远程读取字节不增加，并校验完整内容。后台流量持续、指标缺失或计数器重置时为 INCONCLUSIVE。本用例不验证 S3 请求或上传完成；持久化与重启恢复由专门的双客户端用例验证。

### `cache.local_stage_remote_fill_false_cto_read`：本地 stage、远程缓存 fill=false CTO 连续读取

单客户端使用本地磁盘 stage、关闭本地 cache 读取、关闭写入填充、指定远程缓存组的 CTO Profile 写入 64 KiB 新文件。写入时本地 stage/cache 和远程组 cache/put 字节都不得增加。两次直接读取分别静默采样，要求远程读取字节与客户端命中增加，本地加载和客户端 miss 不增加，并完整校验内容。客户端命中不能区分缓存节点内部命中与内部回源；本用例不检查 S3 请求或服务端缓存占用。

### `cache.local_stage_remote_fill_false_writeback_read`：本地 stage、远程缓存 fill=false writeback 路径切换

单客户端使用本地 stage、关闭本地 cache 读取、关闭写入填充的 writeback Profile 写入 64 KiB 新文件。写入必须增加本地 stage 字节且不填充远程组；首读指标静默后必须产生本地加载且无远程读取。等待 stage 块两次为零后，通过专属客户端端口的 HTTP API 清理本地缓存，要求 `used_bytes` 从非零降至零并恢复过期参数。第二次直接读取必须产生远程字节与客户端命中，且不再有本地加载。两次都校验完整内容。客户端命中不能区分远程节点内部命中与回源，也不证明 S3 请求次数。

### `cache.local_stage_remote_fill_true_cto_read`：本地 stage、远程缓存 fill=true CTO 连续读取

单客户端使用本地磁盘 stage、关闭本地 cache 读取、开启远程组写入填充的 CTO Profile 写入 64 KiB 新文件。写入时远程组 cache 字节必须增加，本地 stage/cache 与远程组 put 字节不得增加。两次直接读取分别静默采样，要求远程读取字节与客户端命中增加、本地加载和客户端 miss 不增加，并校验完整内容。客户端命中不能证明缓存节点内部命中，也不检查 S3 请求或缓存节点占用。

### `cache.local_stage_remote_fill_true_writeback_read`：本地 stage、远程缓存 fill=true writeback 三次读取

单客户端以 fill=true writeback Profile 写入 64 KiB 新文件。写入增加本地 stage 字节，不向远程组 cache/put 填充；清理前连续两次直接读取均须从本地缓存加载。等待 stage 块两次为零后，经专属客户端 API 清理本地缓存，确认占用从非零降为零且参数恢复。第三次直接读取须走远程组，不能再走本地缓存。逐次校验完整内容；不证明 S3 请求次数或远程节点内部命中。

### `data.remote_cache_overwrite_visibility`：远程缓存覆盖写可见性

**目标：**确认独立读端在覆盖写后看到新版完整内容，且随后一次直接读取具有远程缓存命中证据。

**前提与参数：**同一文件系统上的两个独立客户端。Managed 的 `client2` 使用远程缓存填充 Profile，`client1` 的 Profile 由 Group 指定。Attached 在测量端 `client2` 声明 `cache_metrics_port`，在线核验挂载身份、有效远程缓存参数及指标。两版 `payload` 各 64 KiB，发布窗口默认为 10 秒，计数器静默窗口默认 1 秒。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 发布 v1 | 写端写入 v1，读端在边界直接读取。 | `write-complete/v1` 为 65,536 字节；`reader-converged/v1` 通过边界检查，`reader-length/v1`、`reader-content/v1` 与 v1 一致。 |
| 覆盖为 v2 | 写端覆盖同一路径，读端在新边界直接读取。 | `write-complete/v2` 为 65,536 字节；`reader-converged/v2` 通过最终边界检查；`reader-length/v2`、`reader-content/v2` 与 v2 一致，不能持续读到 v1。 |
| 静默与测量 | 读端计数器静默后，再直接读取一次 v2。 | `cache-read-length`、`cache-read-content` 正确；`cache-path` 满足下文的远程缓存路径规则。 |
| 删除 | 写端删除，读端在删除后的 10 秒边界查询。 | `reader-delete-converged` 通过最终边界检查，`reader-deleted` 为不存在。 |

**通过条件：**两版内容、三个收敛窗口、远程缓存路径和删除检查全部通过。

### `data.remote_shared_cache_overwrite_visibility`：双端共用远程缓存组的覆盖写

**目标：**确认读端确实从共享远程缓存读过 v1 后，写端覆盖同一路径不会让读端持续看到旧版，并验证 v2 的远程缓存路径。

**前提与参数：**同一文件系统的两个独立 Managed 客户端 `writer`、`reader` 都使用远程缓存填充 Profile，且两个 Profile 解析到同一个缓存组，实际组名由环境绑定。文件名 `payload`；v1、v2 各 64 KiB；每次变更后的最终观察窗口默认为 10 秒，两段指标测量各有默认 1 秒静默窗口。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 建立 v1 基线 | 写端发布 v1，读端在 10 秒边界直接读取。 | `write-complete/v1`、`reader-converged/v1`、`reader-length/v1`、`reader-content/v1` 全部通过。 |
| 测量旧版路径 | 读端等待计数器静默，再直接读取 v1。 | `cache-read-length/v1`、`cache-read-content/v1` 正确；`cache-path/v1` 为远程缓存命中，证据写入 `cache_path_baseline`。 |
| 覆盖为 v2 | 写端覆盖同一路径，读端在 10 秒边界直接读取。 | `write-complete/v2`、`reader-converged/v2`、`reader-length/v2`、`reader-content/v2` 全部通过；不能持续返回 v1。 |
| 测量新版路径 | 读端等待新的静默窗口，再直接读取 v2。 | `cache-read-length`、`cache-read-content` 正确；`cache-path` 为远程缓存命中，证据写入 `cache_path`。 |
| 删除 | 写端删除，读端在删除后的 10 秒边界查询。 | `reader-delete-converged` 通过边界检查，`reader-deleted` 为不存在。 |

**通过条件：**两版内容与删除均通过各自边界检查，两次测量的远程字节和命中均增加、miss 与本地加载均不增加。任一测量指标缺失、受背景流量干扰或没有可归因读取时为 INCONCLUSIVE；内容持续陈旧或有效指标显示 miss／本地加载时为 FAIL。此用例仍使用 64 KiB，未覆盖旧项目的 4 MiB 数据量。

### `meta.negative_dentry_create_publish`：负目录项预热后直接创建

reader 先对 `published` 执行 `stat` 并确认 ENOENT。writer 创建、写入并关闭 1 MiB 文件后，reader 在 10 秒边界发起同一轮 `stat`、`readdir` 和 `open/read`，核对类型、权限、大小、目录清单与完整内容。writer 删除文件后，reader 在新的 10 秒边界确认路径消失。此用例的发布点为普通写入并关闭。

### `meta.negative_dentry_rename_publish`：负目录项预热后改名发布

**目标：**读端先对不存在的 `published` 执行 stat，确认 ENOENT；写端创建并通过 rename 发布文件后，读端按一致性契约看到正确的目录项、属性和全部内容。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 负查询预热 | reader stat `published`。 | 返回 ENOENT，报告保留负查询观察。 |
| 准备数据 | writer 创建 `staging`，写入 64 KiB 确定性内容并 stat。 | 完整写入、普通文件，记录源权限。 |
| 改名发布 | writer rename `staging` 为 `published`，reader 检查。 | 旧名消失，新名存在；大小、权限、目录清单、读取长度与完整内容均正确。 |
| 清理 | writer 删除目标，reader 查询。 | 按相同契约确认目标消失。 |

stat 返回 ENOENT 仅证明预热了不存在查询，不能证明内部启用了负目录项缓存。本用例检查 rename 返回后的可见性，不证明并发原子性。参考场景为 `dfs_negative_dentry_rename_publish_multiclient.yaml`；当前使用平级文件名与环境 Profile，不等同于参考用例全部禁用缓存和 180 秒窗口。

### `data.append_visibility`：跨客户端追加写入可见性

YAML 列出用途、步骤和 15 项检查；Go handler 通过独立 writer/reader actor 执行。writer 对自有 `payload` 使用真正的 `O_APPEND`，读端的基线读取只是预热，不证明内部缓存命中。

| 阶段 | writer | reader 判定 |
| --- | --- | --- |
| baseline | 写入并关闭 64 KiB 基线 | 同轮 stat 与完整读取，大小、长度、内容均为基线 |
| append | 用 `O_APPEND` 追加并关闭 96 KiB | 同轮确认 160 KiB 大小和长度、旧 64 KiB 前缀、新 96 KiB 尾部及完整内容 |
| cleanup | 删除文件 | 同轮 stat 和 read 均返回 ENOENT |

### `data.truncate_append_visibility`：截断重写后追加的跨客户端可见性

writer 发布 64 KiB 基线后截断至零，reader 在重写前先证实文件为空；writer 再重写 32 KiB，以真实 `O_APPEND` 追加 16 KiB。独立 reader 在每次写端操作后，同轮核对 `stat`、完整读取、重写后旧尾部消失及最终追加位置；删除后确认 `stat` 和读取均返回 ENOENT。共 25 项检查。此用例沿用现有安全边界，只有 writer 修改文件，不等同于参考用例中两个客户端轮流写同一个文件。

### `meta.directory_tree_rename_visibility`：目录树改名与子路径可见性

由 YAML 描述设计、Go handler 执行，两个独立客户端挂载同一文件系统。测试只操作 actor 自有目录和文件，不提供递归删除外来对象的能力。

| 阶段 | 写端步骤 | 读端判定 |
| --- | --- | --- |
| baseline | 创建 old-tree、left、right；写入 root.bin 4 KiB、left/data.bin 8 KiB、right/data.bin 12 KiB | 六个路径类型/权限正确，三个文件大小/长度/完整内容正确，四个目录清单精确匹配，new-tree 不存在 |
| rename | old-tree → new-tree，不覆盖已有目标 | 读端等待 Dentry TTL 加 1 秒后，六个旧路径 stat、三个旧文件读取、三个旧目录列举均 ENOENT；新树结构、属性和完整内容保持正确 |
| cleanup | 删除三个文件，再由深到浅删除三个空目录 | 十二个新旧路径均不存在，六个文件无法打开，实例根目录为空 |

31 项检查。每文件独立校验长度和内容；`directory_entries` 保存实际目录清单（空列表不同于不存在目录），`path_mismatches` 保存具体异常路径。限时收敛要求同轮全部条件成立；同轮是顺序查询，不是原子快照。预热不证明内部缓存命中，不覆盖分页、并发改名、持有旧目录 FD 或故障恢复。

Helper 握手要求协议版本与构建标识匹配，具体值见[执行协议](../executor/protocol.go)。子路径逐分量 no-follow 解析，写端目录所有权与身份必须匹配；目录改名后所有后代的所有权索引迁移，身份不确定时保留现场。失败用例的数据可能按 runner 策略保留，不能将客户端回收等同于数据已清理。

### `meta.batch_namespace_visibility`：批量目录集合一致性

**目标：**32 个不同内容的 4 KiB 文件建立基线后，写端改名其中 16 个、删除另 16 个；读端按契约看到精确的新目录集合、所有原始路径消失及剩余文件属性和完整内容正确。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 基线 | 创建 original-00 至 original-31。 | 精确目录集合、每个文件的存在性、大小、权限、长度和完整内容。 |
| 批量变更 | 前 16 个改名为 new-00 至 new-15，删除后 16 个。 | 最后一次删除完成后，读端等待 Dentry TTL 加 1 秒，同轮顺序检查 32 个原始路径不存在，目录恰有 16 个新名，逐文件属性和内容正确，无遗漏、重复或多余项。 |
| 清理 | 删除剩余 16 个文件。 | 所有原始及新路径不存在，目录清单为空。 |

**通过条件：**24 项聚合检查全部通过。聚合结果内部逐文件检查，不能通过不同文件的大小相互抵消；内容按固定路径顺序比较，并要求每个文件读取长度正确。报告 `path_mismatches` 指出不一致路径与类型，`names` 保留每轮实际目录集合。

参考 `dfs_single_dir_create_unlink_rename_mix_multiclient.yaml`，但本版只有一轮顺序批量变更，检查变更结束后的收敛，不宣称覆盖参考用例的并发扫描、128 个初始文件、300 轮操作或目录分页。

### `meta.rename_recreate_old_visibility`：改名后旧路径重建

**目标：**读端预热 old=v1，写端改名为 new 后在 old 创建不同内容和长度的 v2，读端必须看到 old=v2、new=v1，不能串读。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 基线 | writer 创建 old=v1（64 KiB），reader 读取并 stat/readdir。 | 属性、长度、完整内容正确，目录只含 old。 |
| 改名 | writer rename old→new。 | 读端等待 Dentry TTL 加 1 秒后，同轮观察确认 old 消失，new 的属性及 v1 内容正确，目录只含 new。 |
| 重建 | writer 在 old 写入 v2（96 KiB）。 | 同轮观察 old=v2、new=v1，属性、长度、完整内容和目录清单均正确。 |
| 清理 | writer 删除两个文件。 | 两个路径均不存在，目录清单为空。 |

**通过条件：**41 项检查全部通过。基线、重建和清理仍采用 10 秒边界。报告的每个阶段与路径都有独立观察记录；同轮检查是顺序查询，不是原子快照。不验证 inode 身份、持有的文件描述符或实际缓存命中路径。

参考 `local_cache_consistency_rename_recreate_old.yaml`；当前扩展为双客户端 64/96 KiB，参考场景为单客户端 6/4 MiB，二者不等价。

### `meta.rename_visibility`：双端改名与元数据可见性

**目标：**验证改名后读端看到的新旧路径、目录清单、属性及文件内容一致。

**前提与参数：**两个独立的 `writer`、`reader` 客户端；文件 `old` 的内容为 seed 生成的 64 KiB，改名后的路径为 `new`。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 建立基线 | 写端创建 `old` 并读取其属性；读端重新打开并执行 stat、readdir。 | 完整内容、长度、属性大小、文件类型和权限与写端一致，目录清单为 `[old]`。 |
| 改名 | 写端将 `old` 改为 `new`；读端在改名后等待自身 Dentry TTL 加 1 秒再观察。 | 旧路径不存在；新路径大小与内容正确、权限与基线一致，目录清单为 `[new]`。 |
| 删除 | 写端删除 `new`，读端从删除成功时起再次等待 Dentry TTL 加 1 秒。 | 新路径不存在。 |

**通过条件：**17 项必要检查全部通过。任何必需观察超时仍错误为 FAIL。

### `meta.rename_overwrite_atomicity`：并发覆盖原子性

writer 先创建 1 MiB 目标文件，再连续 200 次写入完整暂存文件并以 `rename` 覆盖目标。独立 reader 在覆盖循环期间反复重新打开并读取目标；每次读取都必须是已开始发布的完整版本。路径缺失、短读、混合内容和未知版本均判为失败。循环结束立即校验最后完整版本。

### `meta.remote_cache_rename_overwrite_atomicity`：远程缓存下并发覆盖原子性

沿用上述 200 轮 × 1 MiB 的并发采样与最终完整性检查。最终版本可见后，读端等待计数器静默，再直接读取目标并核对完整内容；只有远程读取字节与命中增加、miss 与本地加载不增加时，`cache-path` 才通过。缓存计数器缺失或静默窗口有背景流量时为 INCONCLUSIVE。此前 40 集群该次运行的[历史记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-rename-overwrite-path-and-writeback-remount-validation.md)包含原始计数器快照。

### `data.truncate_visibility`：双端大文件截断可见性

**目标：**验证读端对大文件截断后的大小、保留数据和文件尾部 EOF 的观察。

**前提与参数：**两个独立客户端；初始文件 4 MiB，写端截断至 1 MiB+1 字节，跨越 64 KiB 传输块边界。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 发布基线 | 写端写入 4 MiB，读端重新打开读取。 | 完整 4 MiB 内容与长度正确。 |
| 截断 | 写端截断；读端重新打开读取并 stat。 | 大小与读取长度均为 1 MiB+1，内容等于原文件前缀，读取在该位置结束。 |
| 删除 | 写端删除；读端按契约查询。 | 文件不存在。 |

**通过条件：**11 项必要检查全部通过。

### `data.truncate_extend_zero_fill`：双端扩展零填充

**目标：**验证写端扩展文件后，独立读端看到原内容保持不变，新增区域全部为零，文件大小与 EOF 正确。

**前提与参数：**两个独立客户端；写端先写入 seed 确定的 1 MiB 内容，再将同一文件扩展至 8 MiB。本用例使用 `final-consistency`。

| 步骤 | 操作 | 验证 |
| --- | --- | --- |
| 发布基线 | 写端写入 1 MiB，读端重新打开读取。 | 写入字节数、基线收敛时间、读取长度与完整内容正确。 |
| 扩展 | 写端 `truncate` 至 8 MiB；读端重新打开读取并 `stat`。 | 读取长度与属性大小均为 8 MiB；原 1 MiB 前缀不变，新增 7 MiB 逐字节为零，读取在 8 MiB 处结束。 |
| 删除 | 写端删除文件，读端按契约查询。 | 文件不可见。 |

**通过条件：**13 项必要检查全部通过。报告保留每次读取的长度与摘要、属性存在性和大小观察。执行器单次高层读取上限为 16 MiB，可识别 8 MiB 之后出现多余字节的 EOF 错误。

### `data.multi_reader_visibility`：多个独立读端可见性

Group 至少声明 `client1`、`client2`、`client3`。`client1` 发布，其他选中的客户端分别作为独立读端，同时需要在环境中定义对应实例。writer 发布同一份由 seed 确定的 64 KiB 内容并关闭文件，所有读端从同一发布时间起并发验证完整内容和收敛时间，各自在共同的 10 秒边界执行最终观察。报告按角色保留观测，`all-readers-content` 汇总每个读端的完整内容检查，报告仅统计实际通过的内容检查所验证的字节数。此用例不重启客户端；原有双端用例仍只使用 writer 和 reader。

客户端要求由 Go 注册固定：无客户端、单客户端、writer/reader 或 writer 加多个 reader。多读端用例声明最少读端数，执行时覆盖 Group 中全部连续编号的 reader。Group 配置仍负责实际端点与 Profile；独立挂载和同一文件系统关系继续在准备阶段校验。`cases show` 的文本及 JSON 展示注册要求，YAML 导出只包含可重新加载的用例定义。

## 判定与证据

- `definitions/` 中 YAML 的 `steps[].checks` 列出必须出现且通过的检查项，缺项不能得到 PASS。报告 JSON 的 `Checks` 给出账本检查结果，`step_executions` 中的 `helper_events` 记录系统调用证据，`cache_path` 保存远程缓存路径证据；已验证字节数仅作为统计信息。
- `data.overwrite_visibility` 和 `data.remote_cache_overwrite_visibility` 使用两个独立挂载、指向同一文件系统的 writer/reader。旧版本、长度错误或删除后持续可见超过窗口，判为 FAIL。单客户端用例不能证明跨客户端一致性。
- 上述远程读取、覆盖写与共享缓存覆盖写用例通过读端 `.stats` 的计数器增量判断测量窗口：远程读取字节和命中数都增加，miss 与本地 cache load 不增加，才判定缓存路径 PASS。内容不正确或观测到本地加载、远程 miss 为 FAIL；指标缺失、计数器重置、静默窗口内有背景流量、没有可归因的远程读取，或不支持直接读取时为 INCONCLUSIVE。缓存客户端计数器不能证明服务端从未回源。
- 配置加载和执行前的身份检查由 `internal/config`、`internal/runner` 与环境驱动协作完成。用例 handler 编排文件操作、指标采样与所需的生命周期操作，按契约记录断言。执行出错的分类与资源清理记录由 runner 和报告层完成。

远程缓存路径的测量项对应旧用例 `verify` 的作用。当前实现读取客户端 `.stats`，记录静默前、静默后、测量前、测量后四个快照；测量前与静默后使用同一快照。测量窗口的增量要求如下：

| `.stats` 指标 | 测量窗口增量 | 含义 |
| --- | --- | --- |
| `dingofs_remote_cache_cluster_range_total_bytes` | 大于 0 | 发生远程缓存读取。 |
| `dingofs_remote_cache_hit_count` | 大于 0 | 观察到远程缓存命中。 |
| `dingofs_remote_cache_miss_count` | 等于 0 | 本次测量没有远程缓存 miss。 |
| `dingofs_disk_cache_group_load_total_bytes` | 等于 0 | 本次测量没有本地缓存加载。 |

静默窗口内上述四项都应无变化，所有快照的客户端身份（epoch）及 `dingo_version` 必须一致。报告中的 `cache_path` 保存四个快照、增量、命中率和 PASS／FAIL／INCONCLUSIVE 理由；指标必须同时满足，单看命中率 100% 不足以判定 PASS。

## 与旧项目用例的关系

旧场景取自独立仓库 `dingofs-integration-test` 的 `testcases/client_test_cases/`，见[迁移清单](../../docs/client-test-migration/README.md)。下表是场景来源和差异，不表示新旧用例等价，也不沿用旧用例 ID 作为当前报告 ID。

| 当前用例 | 参考的旧用例 | 当前实现与旧描述的主要差异 |
| --- | --- | --- |
| `fs.smoke` | `smoke/rw_basic_1m.yaml`（`TC-CLIENT-SMOKE-004`） | 旧用例写读 1 MiB 并在步骤中挂载、卸载；当前写读 64 KiB，客户端生命周期由 runner 管理。 |
| `data.overwrite` | `verify_client/cache/consistency/local_cache_consistency_overwrite.yaml`（`TC-CLIENT-CACHE-CONSISTENCY-001`） | 旧用例针对本地缓存预热后的 8 MiB 覆盖写，检查缓存路径；当前只检查同一路径两版各 64 KiB 的内容与长度，缓存配置由 YAML 组选择，不断言本地缓存路径。 |
| `data.append_visibility` | `verify_client/cache/consistency/local_cache_consistency_append.yaml` | 当前验证两个独立客户端的 64 KiB 基线和 96 KiB 真实追加，以及内容/元数据/删除可见性；不检查本地缓存路径或命中。 |
| `data.truncate_append_visibility` | `dfs_scenarios/consistency/file_operation_consistency/dfs_truncate_append_cross_client_consistency_multiclient.yaml` | 当前 writer 独自完成截断、重写和追加，reader 负责跨客户端验证；不覆盖旧用例两个客户端轮流修改同一文件，也不等同于旧用例的无缓存/direct I/O 挂载。 |
| `data.overwrite_visibility` | `dfs_scenarios/consistency/cache_consistency/no_cache/dfs_no_cache_cross_client_overwrite_only_multiclient.yaml`（`TC-CLIENT-DFS-SCENARIO-025-OVERWRITE`） | 旧用例使用两个无缓存客户端和 4 MiB 文件；当前使用两个独立客户端、64 KiB 文件，先建立 v1 基线，再分别检查覆盖与删除后的 10 秒边界状态。客户端参数由 YAML 组选择。 |
| `cache.remote_read` | `verify_client/cache/mode/remote_only_fill_true_cto.yaml`（`TC-CLIENT-CACHE-010`） | 旧用例写 50 MiB，检查缓存节点占用、对象存储和远程缓存指标；当前写 64 KiB，检查直接读取的内容及客户端 `.stats` 的远程读取、命中、miss 和本地加载增量，不证明服务端未回源。 |
| `data.remote_cache_overwrite_visibility` | `dfs_scenarios/consistency/cache_consistency/remote_cache/dfs_remote_cache_cross_client_overwrite_only_multiclient.yaml`（`TC-CLIENT-DFS-SCENARIO-026-OVERWRITE`） | 此变体的写端不选缓存组，读端选缓存组，使用 64 KiB，并测量读端对 v2 的一次远程缓存命中。 |
| `data.remote_shared_cache_overwrite_visibility` | 同上 | 两端共用缓存组，分别测量读端 v1 基线和 v2 路径；数据量仍是 64 KiB，而旧用例为 4 MiB。 |
| `meta.rename_visibility` | `dfs_scenarios/consistency/path_consistency/dfs_rename_namespace_atomicity_multiclient.yaml`（`TC-CLIENT-DFS-SCENARIO-015`） | 当前只执行一次文件改名，检查最终的旧名、新名、stat、readdir 和内容；旧用例还覆盖文件与目录的反复改名及并发观察。 |
| `data.truncate_visibility` | `dfs_scenarios/consistency/cache_consistency/no_cache/dfs_no_cache_cross_client_truncate_only_multiclient.yaml`（`TC-CLIENT-DFS-SCENARIO-025-TRUNCATE`） | 当前将 4 MiB 截断到 1 MiB+1，在 10 秒边界检查；旧用例为 4 MiB 到 1 MiB、最多 300 秒，并显式关闭更多客户端目录项、属性和数据缓存参数。40 集群当前使用的 `no-cache` Profile 不等同于旧用例的无缓存挂载。 |
| `data.truncate_extend_zero_fill` | `dfs_scenarios/consistency/data_visibility/dfs_truncate_extend_zero_fill_multiclient.yaml`（`TC-CLIENT-DFS-SCENARIO-TRUNCATE-EXTEND-001`） | 保留旧用例 1 MiB→8 MiB 和新增区域全零的目标；当前 40 集群使用 `no-cache` Profile，在 10 秒边界检查最终状态，不等同于旧用例的无缓存/direct I/O 挂载和 180 秒超时。 |

当前已有独立的同路径重建（`data.unlink_recreate_visibility`）、多读端（`data.multi_reader_visibility`）和重挂载（`data.remount_persistence`）用例。对照旧场景时，应逐项核对客户端 Profile、读写顺序、判定边界和证据。
