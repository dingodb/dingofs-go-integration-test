# 开发自测

从项目根目录执行。按改动范围选测用 `./devtest plan` 和 `./devtest run`。单独检查已有挂载或在新卷上快速验证客户端，可继续使用[快速自测](#快速自测)。

## 按环境查询用例与模块

以下操作只读本地配置和计划。需要检查 Dev 时传入实际存在的本地构建。

```bash
./devtest modules check --target 16-tikv --module io
./devtest modules check --target 40-dingofs --module io --format json
./devtest modules check --target 16-tikv --module distributed-cache \
  --client-binary ./build/dingo-client --cache-binary ./build/dingo-cache
./devtest cases profiles data.overwrite_visibility --target 16-tikv
./devtest cases profiles data.multi_reader_visibility --target 16-tikv --format json
```

**模块明细**　省略 `--module` 仍查看全部模块的默认样本。指定模块后，每种模式单列注册数、默认样本数、单例可规划数。Integration 对每个普通用例按 ID 独立规划，保留全部默认场景的约束。Attached 与 Dev 按已有挂载或同机套件的可用选择统计。Dev 需要本地客户端，分布式缓存还需提供缓存程序。

例如 io 的 21 条用例在 16-tikv 默认集成选中 2 条，按 ID 单选可规划 5 条。在 40-dingofs 两个数字为 3 和 21。单例可规划数包含能够单选的默认样本，两列不能相加。JSON 的 `details` 区分默认样本 SAMPLE、未抽样但可单选 AVAILABLE、部分默认场景可用 PARTIAL、受限 BLOCKED 和专项 DEDICATED。若模块默认样本为零，仍可查询二进制是否缺失、是否需专项授权等信息。

**单用例候选**　不传 `--target` 时只列静态 Profile 索引。指定目标后，按正式 Suite 分别离线规划。PLANNABLE 表示可生成计划，现场条件仍需预检。BLOCKED 显示限制原因，不生成执行命令。多个 Profile 可能指向同一场景 ID。查询不会自动切换环境、覆盖原配置或授予进程故障、文件系统管理和磁盘操作权限。

`three-clients` 可能把三个客户端放在同一节点。复现跨机问题时请核对主机分布、客户端缓存策略、构建和场景 ID。选择其他配置仅供补充验证。使用输出的预览命令，不要在 `--profile` 上叠加 `--attached` 或 `--dev`。

**严格选择**　`--smoke` 请求原冒烟样本，`--run smoke` 允许按环境适配。模块和自测 Run 的 `--require-all` 用于拒绝缺项。正式集成范围使用 `--strict-coverage`。这些开关不会补齐缺失的环境能力。

## 选择执行入口

[统一命令示例](../README.md#选择测试范围)覆盖单场景、全部配置、Suite 和 Run。只指定 `--case` 使用开发选测路由。增加 `--profile` 或 `--all-profiles` 后，按集成场景执行。自测与集成记录可在同一份 `./devtest history` 中查询。

同一模块可按三种方式预览，确认计划后将 `plan` 改为 `run` 并去掉 `--summary`。

```bash
./devtest plan --target 40-dingofs --attached --module io --summary
./devtest plan --target 40-dingofs --dev --client-binary ./build/dingo-client --module io --summary
./devtest plan --target 40-dingofs --integration --module io --summary
```

| 参数 | 资源来源 | 选测范围 |
|---|---|---|
| `--attached` | 已有挂载，保留原有客户端和 MDS | [已有挂载组合](../configs/suites/filesystem/existing-mounts.yaml) |
| `--dev` | 将本地二进制部署到 `dev.client`，连接 `dev.mds`，使用临时卷 | [同机选测范围](../configs/runs/selftest/extended.yaml)，可指定一个模块和多个 Case |
| `--integration` | `integration.client` 与 `integration.mds`，兼容原有 `--managed` | 集成环境的业务选测，完整回归另用 Full 计划 |

三种参数互斥。指定 `--dev` 时必须提供本地客户端文件，预演也会读取文件计算摘要。单独传入 `--client-binary` 不会切换到开发 MDS。模块选测只执行对应入口支持的用例，具体范围以预演为准。

在 16-tikv 环境中，先用 `./devtest plan --target 16-tikv --integration --module io --summary` 检查可执行样本。默认模块选测会把需要更多独立主机或缺少共享缓存绑定的样本列入“未覆盖”，并说明具体原因。其余样本可继续执行。显式指定 Case、标签、冒烟测试、严格覆盖或失败重跑时，原请求范围保持不变。完整模块覆盖仍需核对未选中项。

Dev 新建临时卷需要[本机 MinIO 凭据](../configs/environments/README.md)。运行时将 `--client-binary` 指向要验证的本地版本。开发分布式缓存自测还需同时提供 `--cache-binary`，例如 `./devtest plan --target 16-tikv --dev --client-binary ./build/dingo-client --cache-binary ./build/dingo-cache --module distributed-cache --summary`。

## 双端回归复用

想在新构建和现有挂载上复查同一组问题时，两边选同一个 Suite 或同一组 Case ID。默认 `quick` 共 6 项，包含覆盖写、fsync、截断、删除重建、改名和关闭重开。`regression` 共 52 项，包含 quick 的全部用例，以及并发读写、扩展属性、目录遍历和万文件清单等检查。已有双挂载的 `regression` 使用原 `integration` 双端组，保留原报告和复测标识。

```bash
# 使用同一份双端清单，按实际资源选择一个入口
./devtest plan --target 16-tikv --dev --client-binary ./build/dingo-client --suite regression --summary
./devtest plan --target 16-tikv --mount /mnt/dingo1 --mount /mnt/dingo2 --suite regression --summary
./devtest plan --target 16-tikv --attached --suite regression --summary

# 只复查两个用例。需要两种模式选中完全相同的子集时，保留 --suite regression
./devtest plan --target 16-tikv --dev --client-binary ./build/dingo-client \
  --suite regression --case data.append_visibility --case io.block_size_integrity_matrix --summary
./devtest plan --target 16-tikv --mount /mnt/dingo1 --mount /mnt/dingo2 \
  --suite regression --case data.append_visibility --case io.block_size_integrity_matrix --summary
```

预检用 `preflight`，执行用 `run`，两者都去掉 `--summary`。重复 ID 只执行一次。显式列表中任何一项超出套件或模块范围时，整组在资源操作前退出。仅指定 `--module` 时会按当前模式选取适用项。

- **新构建**使用临时卷和同一台机器上的两个独立受控挂载。双端回归采用 `dual.no-cache.stage-off`。未限定套件的开发选测还可以使用单端、三端、重挂和本地缓存用例。
- **已有挂载**用两次 `--mount` 指定同一测试卷的两个独立挂载根。路径默认在控制机，远程同机可补一个 `--worker node16`。也可用 `--attached` 直接读取环境清单中的一对挂载，其节点可能不同。执行会写入隔离测试目录并清理本次数据，保留原客户端、参数和挂载。
- **结果对照**以用例 ID 和检查项为准，另核对构建、拓扑和缓存参数。双端清单不会为已有挂载开启写回或切换缓存。同组用例按各自的[一致性契约](environment-yaml-configuration.md#一致性契约)判断。CTO 看首次打开，缓存过期看读端 TTL，并发原子性看每次采样，文件句柄与路径分别核验。

两端从[快速清单](../configs/profiles/cases/dual-quick.yaml)和[回归清单](../configs/profiles/cases/dual-regression.yaml)读取相同顺序的 Case ID。维护时只改对应清单，挂载策略仍分别由[开发自测套件](../configs/suites/consistency/links-and-attributes.yaml)和[已有挂载套件](../configs/suites/filesystem/existing-mounts.yaml)指定。

[16-tikv 实测记录](validation-16-tikv-dual-regression-20261228.md)包含同机开发自测、已有挂载的执行命令、52 项回归对照和失败项复测结果。

## 按回归范围自测

先用 `plan` 预演同一个冒烟目标。执行时改用 `run` 并去掉 `--summary`。开发模式需要可用的本地客户端构建。

```bash
./devtest plan --target 40-dingofs --attached --run smoke --summary
./devtest plan --target 40-dingofs --dev --client-binary ./build/dingo-client --run smoke --summary
./devtest plan --target 40-dingofs --integration --run smoke --summary
```

`--attached`、显式 `--mount` 和 `--dev` 支持按 `smoke`、`regular`、`full` 选测。Runner 从参考计划提取去重后的 Case ID，分别与[已有双端挂载](../configs/suites/filesystem/existing-mounts.yaml)或[开发扩展范围](../configs/runs/selftest/extended.yaml)求交集。参考环境只用于离线解析。实际测试使用 `--target` 选择的资源及对应模式的 Profile，保留各自的场景 ID。以下为当前 16 和 40 环境的离线预演结果。

| 回归范围 | 参考 Case 数 | 已有双端挂载选中 Case | 开发同机选中 Case | 40 集成参考计划执行项 |
| --- | ---: | ---: | ---: | ---: |
| smoke | 11 | 8 | 8 | 16 |
| regular | 48 | 25 | 29 | 81 |
| full | 240 | 52 | 57 | 398 |

单挂载按单端清单选测，只有一个挂载时 `--run smoke` 没有交集，基础读写可用 `--suite smoke`。按 Run 选测时，Dev 比已有双挂载多出的用例来自单端、三端、重挂和本地缓存组合。选测结果只能说明本模式下实际执行的场景。即使两个模式选中的 Case 数量相同，挂载方式、缓存配置和测试契约也可能不同。查看计划中的“未覆盖”条目或在执行后用 `./devtest report --execution <执行ID>` 查看缺口。加 `--require-all` 要求每个目标 Case 都有可用的自测场景，缺项时在资源操作前退出 2。空交集始终阻止执行。

- 选测时不要叠加 `--suite`、`--module`、`--case`、故障授权或磁盘夹具授权。开发分布式缓存联合验证仍使用上文的模块入口。
- `--integration --run NAME` 按原 Run 编排执行。指定 `--run` 且省略模式时沿用该行为。发布验收使用 `--run release`，已有挂载或开发二进制选测不能替代发布必测。
- `--dev --run smoke` 按正式冒烟的目标 Case 选测。仅想做单端创建和覆盖写时使用 `--dev --suite smoke`。各档自测范围见[自测清单](../configs/runs/selftest/README.md)。

## 查模块、预检和执行

在已配置的 16-tikv 上，只给环境和模块时默认使用 Integration。指定 `--attached` 可复用现有挂载。提交本地版本到开发 MDS 必须显式指定 `--dev`。

```bash
# 离线列出 Attached 和 Integration 能选中的用例数及阻断原因
./devtest modules check --target 16-tikv

# 同时检查 Dev。缓存文件只用于 distributed-cache，可以省略
./devtest modules check --target 16-tikv --client-binary ./build/dingo-client \
  --cache-binary ./build/dingo-cache --format json

# 三个命令使用相同的选择参数
./devtest plan --target 16-tikv --attached --module io --summary
./devtest preflight --target 16-tikv --attached --module io
./devtest run --target 16-tikv --attached --module io

./devtest preflight --target 16-tikv --dev --client-binary ./build/dingo-client --module io
./devtest preflight --target 16-tikv --integration --module io
```

`modules check` 从模块目录枚举模块，逐项调用离线计划。JSON 中 `total` 是模块登记用例数，`cases` 是本次选中的去重 ID，`tasks` 为场景数。同一用例可有多个场景。空计划在 `reason` 中说明原因。命令成功只代表查询完成。检查单个模块是否能执行，请看对应的 `tasks` 和在线预检结果。

`preflight` 在离线选例通过后获取环境锁，按入口调用现有在线检查。Attached 验证挂载身份和跨机访问，可能短暂创建探测文件。Dev 会发布或复用提交的二进制，检查工作盘、MDS 和对象存储连通性。Integration 检查受控客户端、配置、卷和场景所需的缓存资源。预检不创建测试卷，不执行用例。它不能验证实际建卷权限、MinIO 持续吞吐量或后续服务稳定性。

模块默认选测允许跳过已知资源缺口，例如主机数量不足、缺少共享缓存绑定或缺少指定的标准缓存池。显式指定用例不会自动改选其他用例。三种模式均可用 `--module io --require-all` 阻止部分覆盖。该选项不与 `--case` 同用。

`./devtest report 执行编号` 和执行级 HTML 报告列出未覆盖项。未覆盖项不计入通过率。已有挂载和集成模式的失败复测使用报告提供的 `./devtest rerun 执行编号`。Dev 断言失败时按报告中的单用例命令复测，会使用当前路径下的二进制重新创建临时卷。

### 判断 CTO 与缓存过期用例能否执行

先用 `./devtest cases profiles data.close_to_open_overwrite_visibility --target 16-tikv` 查看可规划的配置。受控客户端的 `single.cto.direct` 使用一个挂载，`dual.cto.direct` 使用两个独立挂载。两者自动核验[无缓存基线的八项参数](../configs/profiles/clients/cto.yaml)。需要缓存对照时分别选择 `single.cto.cached` 或 `dual.cto.cached`。

已有双挂载默认沿用现场配置。严格 CTO 约束首次打开时机，带缓存时也可以运行。若还要证明无缓存条件成立，加 `--cto-require-direct`。该选项只核验所选 CTO 用例，不会重挂或修改客户端。已有挂载无法代替单挂载 CTO 专项。

```bash
# 精确预检。缺少条件会报告 BLOCKED 及具体原因
./devtest preflight --target 16-tikv --attached --cto-require-direct \
  --case data.close_to_open_overwrite_visibility

# 模块预检。部分可执行时列出每个 SKIP 的原因及可执行数量
./devtest preflight --target 16-tikv --attached --cto-require-direct --module consistency
```

将 `preflight` 换成 `run` 才会执行用例。离线 `plan` 仅列出候选。在线预检先比对挂载路径和文件系统，再通过环境清单中匹配的 `cache_metrics_port` 读取运行参数。无缓存 CTO 需要两端的端口，缓存过期检查需要相关读端的端口。执行前再次核对。TTL 缺失或无效时不使用默认 10 秒兜底。

- 默认模块抽样允许跳过缺少条件的场景。部分可用时预检显示 `PARTIAL`，全部不可用时阻塞。运行时跳过的已选项保留在报告中，只有通过和这类跳过时结果为 `INCOMPLETE`。
- 显式用例、严格覆盖和发布验收不允许用缺条件的场景充抵通过。客户端启动失败、挂载身份异常、实际读写失败和数据不符不会作为成功处理。

### 16-tikv 各模块的适用范围

| 模块 | 选择建议 |
|---|---|
| `namespace`、`attr`、`meta-cache`、`io`、`consistency` | 三种方式均有样本。跨模式对比用 `--case` 固定用例，再核对拓扑和参数 |
| `mount`、`client-cache` | 用 Dev 或 Integration，已有挂载无法替换启动配置或主动重挂 |
| `recovery` | 现有挂载仅覆盖兼容子集，Integration 有写回场景。同机计划中的重挂用例归属 mount。进程故障另走专项 |
| `distributed-cache` | Dev 同时提交两个二进制。Integration 需核对共享组和指定池，16 的 remote-only-test 不能替代 lifecycle-tests |
| `cache-member`、`cache-capacity` | 无默认常规样本。核对[缓存专项](../configs/suites/cache/)的成员、独占磁盘及进程控制要求 |
| `quota-stat`、`trash`、`warmup` | [管理专项](../configs/suites/management/)涉及文件系统控制权限，普通模块选测不会打开该权限 |
| `tools` | Integration 有应用兼容样本，核对执行节点工具依赖 |

以上为 16-tikv 的验证记录，实际选择以当前配置运行 `modules check` 为准。详见[集群验证和原始报告](validation-16-tikv-20261222.md)。

### 40-dingofs 的执行位置

`--target 40-dingofs --attached` 复用 node40 和 node41 的已有挂载。`--integration` 使用 40 的 DingoStore 集群，支持三客户端场景。`--dev` 默认在 node40 发布二进制，连接 16 的开发 MDS 创建临时卷，同时使用两个环境的锁。若要验证 DingoStore 后端，请选 Attached 或 Integration。详见[16 和 40 的跨集群验证](validation-40-dingofs-20261222.md)。

## 按功能选测

执行 `./devtest features` 查看功能名称、用例数、40 全量场景数和常规路由。一个用例可以关联多个功能。功能统计不可相加。详见[逐项索引](generated/feature-index.md)。

```bash
./devtest features validate
./devtest cases --feature rename
./devtest cases --target 16-tikv --attached --feature rename
./devtest plan --target 40-dingofs --managed --feature rename --summary
./devtest plan --target 40-dingofs --managed --feature overwrite --module client-cache --all-profiles --summary
./devtest plan --target 40-dingofs --managed --feature overwrite --environment-profile single.local-read.stage-on --summary
./devtest plan --target 40-dingofs --managed --feature rename --tag concurrency --summary
./devtest plan --target 40-dingofs --managed --feature cache-node-read --summary
```

检查环境和范围后，将 plan 改为 run 并去掉 --summary。新构建用 `run --client-binary ./build/dingo-client` 或 `run --cache-binary ./build/dingo-cache` 配合功能参数。指定 Cache 构建的功能快测只选启动独立成员的组合。已有挂载不会自动重挂。

- 默认每个功能选一条通过离线检查的快测候选。带环境的 cases 按组合展示 READY、BLOCKED 和 quick，实际挂载、路径和构建仍需在线核验。没有匹配时 plan/run 返回 2。
- 重复 --feature 取并集，同一场景仅调度一次。--module、--domain 选出的范围与功能取交集。--tag 可筛并发或异常。显式 --case 必须匹配，展开该用例的匹配常规组合。
- --all-profiles 展开全部常规组合，也可改用 --environment-profile 精确选择。两者互斥。--smoke 额外并入通用冒烟，指定组合时要求同组合有冒烟。未抽样、仅专项和资源缺口见计划及报告。
- 快捷入口不接受 --require-all、--config、--suite、--run-file 或故障授权。用 `./bin/dingofs-test-runner suites find --feature cache-member` 查看正式套件。专项操作沿用原有权限、资源和验收规则。
- 回归验证以原正式清单为准。功能快测通过仅证明选中场景通过，不能推断全部功能已覆盖。

维护者见[词典、打标约束和快测候选](dev-selftest-design/feature-rollout.md)。

## 查找环境和用例

```bash
./devtest environments
./devtest environments show 16-tikv
./devtest modules
./devtest cases --module consistency
./devtest cases --target 16-tikv --attached --module consistency
./devtest plan --target 16-tikv --attached --case data.fsync_visibility --summary
./devtest plan --target 40-dingofs --smoke --module distributed-cache --summary
```

环境只声明一种客户端模式时，`plan` 和 `run` 可自动选择。两种模式均可用时默认 Managed。复用挂载需指定 `--attached` 或 `--mount`。指定程序、启动参数或工作目录也表示请求受控模式。显式挂载不能与这些选项组合。详见[环境查找与权限](../configs/environments/README.md)。

可直接重复传入 `--case`。同时指定模块时，用例必须属于所选模块。按模块选测会列出未抽样或缺少兼容场景的用例。可加 `--require-all` 要求模块或功能域中符合标签的每个用例都有选中场景，否则执行前退出 2。该选项不扩大默认样本、不授予权限，不能与精确的 `--case` 组合。正式全矩阵验收仍使用回归计划及其严格覆盖检查。

计划和执行结果的 JSON 通过 `request_coverage.required` 列出必测场景、配置及选择来源，`outside` 列出范围外的模块用例。统一报告 JSON 中对应字段为 `Request`。每个结果必须与原批次、用例、配置及场景 ID 对应。请求完成 `COMPLETE` 只说明本次选择已达成，完整套件覆盖另看 `suite_complete`。联合缓存用例还需验证独立成员、客户端绑定及读写路径。

指定环境的 `cases` 逐个检查显式选择该用例时的离线计划。`READY` 表示当前模式和配置可选，`BLOCKED` 后面给出原因。列表包含模块内可单独指定的用例，模块默认抽样范围请以 `plan --summary` 为准。查询不会连接节点、启动进程或授予故障注入等权限。查询成功返回 0，即使部分用例受阻。可加 `--format json` 读取计数和逐用例原因。

## 环境是否可用

```bash
./devtest environments inspect 16-tikv --offline
./devtest environments inspect 16-tikv --format json
```

`--offline` 只读取声明的挂载点、受控主机、缓存组、预期成员和资源池数量。在线模式还会检查[客户端分布式缓存、当前 MDS 和缓存组成员](../configs/environments/README.md#查看已有挂载的分布式缓存)。在线检查读取环境锁状态，配置了已有挂载时按共享锁规则启动探针，核对挂载类型、源、根目录和客户端独立性。双端输出 `same-host` 或 `cross-host`。检查受阻返回 2。`identity-verified` 只确认挂载身份，实际读写权限和数据可见性需运行用例验证。受控资源只列配置，不启动客户端或缓存进程。


```bash
./devtest environment status
./devtest environment status --target 16-tikv
./devtest plan --target 16-tikv --attached --smoke --summary
```

状态总览读取公共环境，可用 `--target` 单独查询。预览中的「共享使用」允许兼容的已有挂载自测并行。「独占使用」需要其他任务先结束。自测遇忙默认立即返回，愿意等待时给 run 加 `--lock-wait 30s`。若显示「待恢复」，先查[占用与恢复说明](environment-lock.md)，不要删除状态文件。普通自测无需指定共享或独占模式。

## 选择已有挂载或受控客户端

同一条 `./devtest plan` 或 `./devtest run` 命令通过 `--attached` 或 `--mount` 复用已有挂载。预览时使用 `plan --summary`，执行时使用 `run`。下表中的冒烟范围随资源变化。

| 提供的资源 | 客户端管理方式 | `--smoke` 选择 |
| --- | --- | --- |
| `--attached` | 复用环境指定的写端和读端 | 双端 quick，6 项 |
| 一个 `--mount` | 复用单端 | 单端 smoke，2 项 |
| 两个 `--mount` | 复用双端 | 双端 quick，6 项 |
| `--managed` 或仅支持受控启动的环境 | 框架启动并回收客户端，沿用环境程序或指定构建 | 通用冒烟，11 个用例、16 个场景 |

### 推荐用法：跨机一写一读

两台机器各自启动客户端并挂载同一个 DingoFS 卷。两个本地挂载路径可以相同。以 [16 环境](../configs/environments/16-tikv.yaml) 为例，`node16` 写入并执行 fsync，`node17` 通过自己的挂载读取同一文件。先检查预览中的方向，再执行。

```bash
export DINGOFS_TEST_ENVIRONMENT=configs/environments/16-tikv.yaml
./devtest plan --attached --smoke --summary
./devtest run --attached --module consistency --case data.fsync_visibility
```

直接使用公共清单中的 `environment.attached.clients`。两个角色分别填写写端、读端，`expected_mount` 填写确认过的源和根目录。无需额外维护开发专用挂载。

```yaml
environment:
  attached:
    expected_mount: {source: "DingoFS:dingofs-devtest40-minio-bj", root: /}
    clients:
      client1: {host: node40, mount: /home/dingofs/dingofs-minio-bj}
      client2: {host: node41, mount: /home/dingofs/dingofs-minio-bj}
```

- `--attached` 使用 `client1` 作为写端、`client2` 作为读端。缺少明确配对时停止。旧清单若仍有顶层 `devtest.attached` 配对，其优先级更高，迁移时请核对方向并移除旧配对。
- 预览和报告按配置展示方向，双端 JSON 记录在 `mount_pair`。实测挂载源和根目录见报告的“实测挂载身份”。跨机执行要求实际主机身份不同。同机双客户端可配置同一主机的两个独立挂载。部分并发用例要求两端均可写。
- 临时交换方向或指定其他路径时，改用下方显式参数。不能同时传入 `--attached` 和 `--worker` 或 `--mount`。已有的 `environment.attached.expected_mount` 校验仍生效。

### 不使用环境 YAML 的已有挂载自测

站点先为授权写入的测试卷设置以下环境变量。沿用站点的环境 ID 和实际挂载源。

```bash
export DINGOFS_ENVIRONMENT_ID=16-tikv
export DINGOFS_TEST_MOUNT_SOURCE=DingoFS:example
# DINGOFS_TEST_MOUNT_ROOT 默认是 /
./devtest run --mount /mnt/dingo --smoke
./devtest cases --mount /mnt/dingo1 --mount /mnt/dingo2 --module consistency
./devtest run --mount node16:/mnt/dingo --mount node17:/mnt/dingo \
  --case data.fsync_visibility
```

`--mount` 按写端、读端顺序传入。两端统一用本机绝对路径或 `HOST:/path`，后者不能与 `--worker` 混用。有清单时 HOST 必须已登记。免清单时 HOST 由控制机 SSH 解析，支持 SSH 别名和 IPv4 地址，用户和端口由 SSH 配置指定。实际运行会向测试卷写入隔离数据，结束后保留挂载。

显式 `--target` 或 `--environment` 优先，其次是 `DINGOFS_TEST_ENVIRONMENT`。三者均未指定时，显式 `--mount` 且设置了 `DINGOFS_TEST_MOUNT_SOURCE` 才使用内存配置 `devtest-inline`。锁配置缺失、挂载源或根目录不符均会阻止执行。未设置该变量时沿用默认环境。

### 临时指定挂载或构建

```bash
export DINGOFS_TEST_ENVIRONMENT=configs/environments/40-dingofs.yaml

# 在两个本机挂载上检查 fsync 可见性
./devtest run --mount /mnt/dingo1 --mount /mnt/dingo2 \
  --module consistency --case data.fsync_visibility

# 使用两个远端挂载，预览双端冒烟和两个指定用例
./devtest plan --worker node40 --mount /mnt/dingofs \
  --worker node41 --mount /mnt/dingofs --smoke --module consistency \
  --case data.fsync_visibility --case data.append_visibility --summary

# 框架启动本次编译的客户端，执行相同的 fsync 用例
./devtest run --module consistency --case data.fsync_visibility \
  --client-binary ./build/dingo-client
```

**通过清单复用挂载时**，使用 v3 清单。可指定 `--environment FILE` 或通过 `--target NAME` 选择公共环境，两者互斥。省略这两个参数时优先读取 `DINGOFS_TEST_ENVIRONMENT`，未设置时使用 `16-tikv`。省略 `--worker` 表示本机。一个主机别名应用于全部挂载，两个别名按出现顺序对应两个挂载。

- 只选模块时，按[单端](../configs/suites/filesystem/existing-mounts.yaml)或[双端](../configs/suites/filesystem/existing-mounts.yaml)的 integration 清单选择该模块全部兼容用例，终端列出不支持的用例。只需少数用例时，可重复使用 `--case`。与冒烟重合的用例只执行一次。
- 显式用例不兼容或所选模块没有可执行用例时，整个请求在启动前退出 2。已有挂载不能与 `--client-binary`、`--cache-binary`、`--client-flag`、`--cache-flag` 或 `--work-root` 同时使用。需要改参数、重挂或重启时，请去掉 `--attached` 或 `--mount`，使用受控客户端。
- `plan` 离线展示主机、挂载路径及覆盖范围。执行时校验 DingoFS 挂载身份、可写性和双端关系。框架只回收自测资源，保留已有客户端及挂载。已有挂载的结果只代表当前运行环境。
- 使用 `./devtest` 可确保单独传入挂载点时也启用 DingoFS 检查。通用 Runner 单独使用 `--mount PATH` 的旧版 POSIX 自测入口仍然保留。

## 冒烟与模块组合

使用站点配置的 v2 或 v3 共享环境，按清单选择文件系统和主机。下例使用 40 环境，执行前应确认所选环境可用于开发测试。可用 `--environment FILE` 覆盖环境变量。使用 `./bin/dingofs-test-runner plan` 和 `run` 时参数相同。

```bash
export DINGOFS_TEST_ENVIRONMENT=configs/environments/40-dingofs.yaml
./bin/dingofs-test-runner modules list
./devtest plan --smoke --summary

# 只覆盖缓存程序，客户端沿用站点版本
./devtest plan --smoke --module distributed-cache \
  --cache-binary ./build/dingo-cache --cache-flag log_v=3 --summary

# 使用两个本地构建和指定工作根目录。可将 run 改为 plan 离线预览
./devtest run --smoke --module client-cache --module distributed-cache \
  --client-binary ./build/dingo-client --cache-binary ./build/dingo-cache \
  --client-flag log_v=2 --cache-flag log_v=3 --work-root /data/devtest
```

- 只运行通用冒烟用 `./devtest run --smoke`。可重复传入 `--module` 选择各模块的常规样本。授权规则与原有模块入口一致。直接使用已有挂载、指定单个 Suite 或使用回归清单时不接受这些临时覆盖。
- **程序路径**　相对路径及 `local:/绝对路径` 指控制机的可信 Linux ELF 构建。绝对路径及 `node:/绝对路径` 指执行节点上的已有程序。预览会读取本地构建计算 SHA-256。实际执行经过全部批次离线检查后，按主机、组件及摘要通过 SSH 分发到私有目录，并检查上传内容。请仅使用可信程序，程序将以节点登录用户身份运行。
- **参数**　两类参数各自接受多次 `KEY=VALUE`，保留 `false`、`0` 和空字符串。临时值优先于环境及主机基础覆盖，同一组件的重复键、场景预设及运行时保留键会被拒绝。`run` 在首批用例前检查目标程序的 `--tmpl`。启动后按客户端实例和缓存成员核对启动日志，程序未报告请求的参数或值不同会阻止验证通过。请勿在命令行传递密钥。
- **目录**　受控客户端模式默认在执行节点使用 `/tmp/dingofs-test/<控制机UID>/<ExecutionID>/`。指定 `--work-root` 后在该目录下按 ExecutionID 隔离。受控客户端工作根为 `clients/`，独立缓存节点为 `cache/<池>/<节点>/`。挂载、日志及数据子目录沿用现有会话布局。每次预览和执行生成独立 ID。成功后先确认进程释放和卸载，再复核各节点本次创建目录的设备号、inode 和挂载状态，最后清理。失败、中断或无法确认释放时，保留排障目录并输出路径。常规 YAML 回归的工作目录不变。
- **覆盖边界**　缓存参数和构建只作用于独立缓存节点。仅选中共享缓存时请求覆盖会退出 2。混合运行中的共享缓存仍使用常驻进程，这些场景无法证明指定构建通过验证。没有受控客户端时也会拒绝客户端覆盖。
- **结果**　`plan` 离线运行，JSON 中各批次的 `plan.development_targets` 列出候选节点、路径、本地构建摘要及脱敏后的参数覆盖。预览无法确认节点程序存在或进程实际版本。执行结果通过 `execution_id` 关联各批次，并在 `output/devtest/<execution_id>/report.html` 汇总。公共环境文件不会被改写。

## 核验程序版本、参数和结果

以下示例保留站点客户端，提交本地缓存程序。使用共享清单前，确认协调节点可访问，并确保站点有共享缓存及联合测试的独立缓存池。

```bash
./devtest run --environment configs/environments/40-dingofs.yaml \
  --smoke --module distributed-cache \
  --case cache.joint_remote_fill_write_read \
  --cache-binary ./build/dingo-cache --cache-flag log_v=3
```

1. 打开终端末尾的统一 HTML。每组保留批次报告链接，CLI 正常返回的 JSON 中 `execution_html` 也指向统一页面。即使选择、预检、分发或启动失败，也可在报告中查看最后阶段和诊断。命令行语法错误在创建执行实例之前返回。
2. 查看候选节点检查。本地构建以提交文件摘要为期望值。节点已有程序以执行前读取的摘要为准。显式指定同一节点路径时各节点摘要必须一致。环境默认路径允许节点之间存在版本差异。
3. 在场景下打开进程详情，对照实际可执行文件、PID、版本、SHA-256 和参数。框架在启动及重启时核对 `/proc/<pid>/exe` 指向的文件身份及摘要。模板默认、命令行请求、生成配置和进程启动日志分别展示。启动日志只说明启动时的状态。未公开的参数值会脱敏。
4. 独立缓存验证数按有进程证据且通过的场景计算。共享缓存、已有挂载或无关场景不计入。缓存命中等业务结论还要看用例断言。所有批次均未实际使用指定组件时，整轮不能通过。
5. 失败时展开步骤和助手请求。分块读写、追加、直接读、持有句柄的读写及关闭等操作会展示实际调用、适用的打开标志、请求长度和返回字节数。正常读到文件末尾会标注 `EOF`。重命名、目录、扩展属性等操作保留实际调用的 Go 接口和结果。复合操作可能只展示外层接口。
6. 核对每组的资源释放结果和工作目录状态。已有挂载由站点维护，框架不会为其新建受控进程，也不会卸载它们。

### 从首页定位失败

首页按步骤结束时间找出最早记录的异常，点击「定位到执行证据」可查看对应尝试、操作和断言。并发执行时，最早记录的异常不一定是根因。没有异常步骤时，页面显示可用的用例、批次或预检诊断。只有开始记录的步骤标为结果未知。支持重跑时，执行范围下方会给出 `./devtest rerun <执行 ID>`。

读回内容不一致时，先看长度检查，再看内容检查。取得两份原始数据时，报告列出首个不同字节的偏移、预期值和实际值。某一侧提前结束时显示 `EOF`。只有摘要时无法反推出差异位置。文件操作显示助手实际调用的接口，只有外部进程才有命令行和退出码。

同目录的 `report.json` 可用于自动分析。

| 字段 | 含义 |
| --- | --- |
| `Diagnosis` | 有诊断时包含状态、步骤、尝试、首条失败检查及页面定位信息 |
| `Batches[].Cases[].Launches[].Parameters` | 逐参数对照模板、请求、生成配置与启动日志。空字符串、零值、未采集和脱敏值分别显示 |
| `Batches[].Cases[].Bindings` 和 `Paths` | 对照挂载绑定的缓存组和各阶段计数增量。判断命中需结合阶段结论和断言 |

### 查看命令输出

在统一报告的进程详情中展开受控客户端命令。标准输出和错误输出分开显示。超过 1024 字节或 20 行的内容在脱敏后生成摘要及同目录的 `command-*.txt` 附件。单路附件最多约 64 KiB，超出会标明截断。单路原始采集超过 1 MiB 时，命令证据超限，正文省略。模板、帮助、密钥边界及含空字节的正文不写入附件。长驻进程的控制台和错误输出仍合并，成功清理后原路径可能已不存在。

### 中断后查看报告

启动时终端会打印 `output/devtest/<执行ID>/report.html`。归档时保留该目录的附属文件。每个已完成批次还链接到原始报告，跨目录归档时需保留对应相对位置。

- 收到 Ctrl+C 后，让框架完成收尾。退出码 130 表示中断。已完成步骤保留实际结果，未执行步骤显示 `NOT_RUN`。
- 若进程被强制终止，最后成功写入的检查点保持 `INCOMPLETE`。当前批次已结束的步骤按尝试保留，有操作记录的步骤链接到 `step-*.html`。已收到开始记录、尚未收到结束记录的步骤显示 `UNKNOWN`。检查点不代表现场资源已清理。
- 若批次结束时环境锁为 `quarantined`，按[环境锁恢复说明](environment-lock.md)核对原 RunID 和现场资源。恢复后重新执行会生成独立报告。不要删除锁文件、卸载借用挂载或直接清理归属不明的路径。

### 核对客户端和独立缓存的四种构建组合

站点验收可选用 `cache.joint_remote_fill_write_read`。需要支持受控客户端及独立缓存联合测试的环境。以下示例使用本机构建产物，按顺序执行，保留每次输出的报告路径。

```bash
client=./build/dingo-client
cache=./build/dingo-cache
joint=(./devtest run --managed --target 40-dingofs --case cache.joint_remote_fill_write_read)
"${joint[@]}"
"${joint[@]}" --client-binary "$client"
"${joint[@]}" --cache-binary "$cache"
"${joint[@]}" --client-binary "$client" --cache-binary "$cache" --client-flag log_v=2 --cache-flag log_v=3
```

把四个占位 ID 替换成对应的执行 ID。离线核对使用与执行时相同的文件，期间不要覆盖构建产物。

```bash
python3 tools/check_dev_acceptance.py --client-binary "$client" --cache-binary "$cache" \
  output/devtest/DEFAULT_ID/report.json output/devtest/CLIENT_ID/report.json \
  output/devtest/CACHE_ID/report.json output/devtest/BOTH_ID/report.json
```

检查包括默认临时目录隔离、进程和文件 SHA-256、未替换组件的基线、双替换时两类程序各自的日志级别、成员在线、缓存组绑定、读写路径断言和回收结果。若本地与默认程序的哈希相同，工具会提示只能确认分发与启动路径。若需验证版本变更，应使用哈希不同的构建。

## 只重跑失败场景

本版 `./devtest run` 生成的统一报告会在可以重跑时显示命令。复制命令即可运行，也可以先追加 `--dry-run` 预览。参数接受执行 ID、原报告目录或其中的 `report.html`、`report.json` 路径。

```bash
# 将 ID 替换为失败报告顶部的开发自测执行 ID
./devtest rerun ID --dry-run
./devtest rerun ID --lock-wait 30s

# 受控模式可只替换一个程序，也可以同时替换
./devtest rerun output/devtest/ID/report.html --client-binary ./build/dingo-client
./devtest rerun ID --cache-binary node:/opt/build/dingo-cache
```

- 只选择原报告中有用例失败证据且已确认回收的 `FAIL` 场景。同一用例在其他预设下通过的场景、受阻项、未执行项和结果未知项不加入。没有明确失败项时返回 2。
- 重跑复用原环境、套件、客户端拓扑、预设和可公开的启动参数。受控模式沿用原程序路径并重新校验当前文件，新运行使用独立工作目录。已有挂载模式会重新核对原卷和根目录，不能替换进程。
- 新报告保存在新的执行 ID 下，链接到原报告并对照每个场景的前后结果。受控程序有检查记录时显示前后 SHA-256。重跑通过只说明选中的失败场景本次通过，原报告保持不变。
- 重跑可使用完整执行编号、已收录的唯一短编号（至少 8 位）或本地报告路径。公共环境文件改名后仍会核对原清单摘要，内容改变时停止重跑。
- 历史 `results/devtest/` 仍支持按 ID 或原报告路径重跑，报告与私有记录需在同一根目录内。新报告需保留在本机 `output/devtest/<ID>/`，并保留控制机私有记录 `output/devtest/.rerun/<ID>.json`。免 YAML 模式需保留原站点环境变量。旧报告、手工复制的外部报告、缺少私有记录、环境或套件内容改变、启动参数已脱敏时，请手动指定范围和参数重新运行。重跑不会自动授予额外权限。

## 按模块指定用例

在项目根目录使用上面的环境变量，或为每条计划和执行命令传入 `--environment FILE`。先查询模块内的用例 ID。

```bash
./bin/dingofs-test-runner cases list --module distributed-cache

# 只执行一个用例
./devtest run --module distributed-cache --case cache.joint_remote_fill_write_read

# 预览两个用例。执行时把 plan 换成 run，并去掉 --summary
./devtest plan --module distributed-cache \
  --case cache.joint_remote_fill_write_read \
  --case cache.joint_remote_repeated_hit --summary

# 完整通用冒烟加两个指定用例，独立缓存节点使用本次构建
./devtest run --smoke --module distributed-cache \
  --case cache.joint_remote_fill_write_read \
  --case cache.joint_remote_repeated_hit \
  --cache-binary ./build/dingo-cache --cache-flag log_v=3
```

- 省略 `--case` 时执行模块默认样本。指定后只选这些 ID 对应的常规场景，包括默认样本之外的用例。一个 ID 可能有多种配置，例如 `cache.remote_read` 同时覆盖共享缓存和独立缓存。重复 ID 及与冒烟重叠的相同场景只执行一次。
- 多个 `--module` 或 `--domain` 共同限定可选范围。所有指定 ID 都要属于这个范围，并匹配显式传入的 `--tag`。额外指定 `--smoke` 时，通用冒烟保持完整。旧版 `--config --suite` 入口仍只支持一个 `--case`。
- 模块列表包含部分需要专项环境或授权的用例。只要有一个 ID 未知、超出范围或缺少常规执行配置，整个请求会在分发和执行前退出，返回码为 2。可用 `./bin/dingofs-test-runner suites find --case ID` 查询专项套件。选例不会自动授予进程故障、专用磁盘或文件系统管理权限。

## 快速自测

开发只需提供已有 DingoFS 挂载路径或可信的 Linux `dingo-client` 文件。

| 开发提供的资源 | 命令 | 默认测试 |
| --- | --- | --- |
| 本机单挂载 | `./devtest --mount /mnt/dingofs` | smoke，2 项 |
| 远端单挂载 | `./devtest --worker node16 --mount /mnt/dingofs` | smoke，2 项 |
| 本机双挂载 | `./devtest --mount /mnt/dingo1 --mount /mnt/dingo2` | quick，6 项 |
| 一个客户端二进制 | `./devtest ./dingo-client` | quick，新建测试卷并启动双端，6 项 |

在命令末尾加 `--dry-run` 可离线查看选例和资源计划，不连接执行机。加 `--preflight` 可只执行在线预检。实际运行后检查退出码、`verified_pass`、`cleanup_confirmed` 和 `report_html`。若停在 `BLOCKED`，优先看方括号中的失败阶段。启动执行前可能还没有生成报告。

## 复用已有挂载

为每个客户端提供一个真实、规范的挂载根绝对路径。省略 `--worker` 表示本机。一个 `--worker` 适用于所有路径，两个按出现顺序与两个 `--mount` 对应。远端只能使用所选环境 `hosts` 中登记的别名。远端路径由目标机器解析。

```bash
# 同一台远程主机上的两个独立挂载
./devtest --worker node16 --mount /mnt/dingo1 --mount /mnt/dingo2
# 两台主机可以使用相同的路径。lab 模板需登记两台主机。
./devtest --target lab --worker node16 --mount /mnt/dingofs --worker node17 --mount /mnt/dingofs
# 查看单端扩展集，或只验证一个兼容的用例
./devtest --mount /mnt/dingofs --suite integration --dry-run
./devtest --mount /mnt/dingofs --case xattr.lifecycle_matrix
./devtest --mount /mnt/dingo1 --mount /mnt/dingo2 --case data.fsync_visibility
```

- [单挂载](../configs/suites/filesystem/existing-mounts.yaml)的 smoke 执行基础读写和覆盖写，integration 共 6 项，增加扩展属性检查。[双挂载](../configs/suites/filesystem/existing-mounts.yaml)的 quick 检查覆盖写、fsync、截断、删除重建、改名和关闭后重开，integration 共 52 项。扩展集包含数据量较大的场景，先用离线计划确认范围。
- 仅指定 `--case` 时，在所给挂载数量对应的 integration 中精确选例。显式指定套件后只在该套件内选例。拓扑不符、要求重挂或管理客户端的用例在执行前被拒绝。挂载和二进制互斥，`--baseline` 仅适用于二进制。
- 预检查验真实 DingoFS 挂载、写端的只读标志及环境配置的 `attached.expected_mount`（若有）。普通目录、符号链接、挂载下的子目录和系统根目录均不适用。双端要求挂载源和根相同，同机的挂载 ID 与设备号必须分别不同。
- 已有挂载无需 MDS 管理工具、建卷凭据和客户端二进制。远程探测会使用 Runner 辅助进程。跨机预检还会在独立目录做小文件访问检查并尝试清理。挂载握手和跨机访问探测每次请求最多等待 60 秒。单机预检不验证对象存储的写入能力。
- 仅使用获准测试的挂载。正式执行会在挂载内创建独立的测试目录，默认位于 `.dingofs-test` 或 `.dingofs-test-cross-host` 下。正常完成时清理本次拥有的文件和用例目录，保留原客户端、挂载和文件系统。挂载内可能保留空的 RunID 父目录。现场不确定时保留证据并检查环境锁，禁止对共享目录递归清理。

### 16 与 17 跨机自测

[16-tikv 环境](../configs/environments/16-tikv.yaml)在 node16、node17 上使用同一个 MinIO 测试卷 `dingofs-devtest16-minio-bj`。两个客户端分别挂在各自主机的 `/home/sunjj/dingofs-minio-bj`。`/home/sunjj/dingofs-tikv-minio` 也挂载该卷。普通和 RDMA 主客户端使用独立的北京卷 `dingofs-main-16-bj`。

在已配置的 16 控制机上运行以下命令。命名环境 `16-tikv` 还会核对预期挂载源 `DingoFS:dingofs-devtest16-minio-bj` 和挂载根 `/`。

```bash
mnt=/home/sunjj/dingofs-minio-bj
./devtest --target 16-tikv --worker node16 --mount "$mnt" --worker node17 --mount "$mnt"
# 交换写端与读端，复测 fsync
./devtest --target 16-tikv --worker node17 --mount "$mnt" --worker node16 --mount "$mnt" --case data.fsync_visibility
```

两端使用普通用户 `sunjj` 和独立端口 `10863`，关闭数据读缓存、写入暂存和写回。客户端配置和启动脚本位于各自机器的 `~/.local/share/dingofs-devtest/minio-bj/`。主机重启后，确认测试环境空闲、挂载目录为空、端口未被占用，再在缺少挂载的节点执行该目录中的 `./run.sh`。用 `findmnt -rn --mountpoint /home/sunjj/dingofs-minio-bj -o FSTYPE,SOURCE,FSROOT` 核对挂载身份，再加 `--preflight` 做跨机访问预检。

## 提交客户端二进制

Runner 负责分发构建、预检目标、在已有开发 MDS 上创建临时文件系统、挂载、执行和回收。默认执行 quick。

| [自测套件](../configs/runs/selftest/) | 目的 | 用例 | 批次 | 预计初始挂载 |
| --- | --- | ---: | ---: | ---: |
| smoke | 挂载、基础读写和覆盖写 | 2 | 1 | 1 |
| quick | 双端覆盖写、fsync、截断、删除重建、改名、关闭后重开 | 6 | 1 | 2 |
| standard | quick 加文件语义、元数据、三端收敛和本地读缓存 | 16 | 5 | 10 |
| recovery | fsync 后重挂本次启动的两个客户端，再核对数据 | 1 | 1 | 2 |
| full | 上述开发自测用例的并集 | 19 | 7 | 13 |
| regression | 与已有双挂载共用的双端回归 | 52 | 1 | 2 |
| extended | regression 与原 full 按 Case ID 去重，改名身份检查使用双端 | 57 | 5 | 9 |

初始挂载不包括用例内部的重挂。每批一个新文件系统，各角色使用同一份客户端构建和同一个命名空间，独立进程、挂载、工作目录和端口。批内串行复用挂载，每例数据目录独立。同机多端和最终一致性检查不能证明跨主机权限、网络故障恢复或关闭后的立即可见性。发布验收、完整分布式缓存回归和进程故障注入继续走[正式回归入口](full-regression.md)。

```bash
# 离线查看选择范围。只在控制端读取文件，检查 ELF、计算摘要和解析配置。
./devtest ./dingo-client --dry-run
# 检查分发、FUSE、工作盘、二进制接口、MDS 和存储连通性。此处还没有建卷或测试存储读写。
./devtest ./dingo-client --preflight
# 选套件，或缩小到其中一项。
./devtest ./dingo-client --suite smoke
./devtest ./dingo-client --case data.fsync_visibility
./devtest ./dingo-client --suite standard --case xattr.cross_client_visibility
# 选择同机 extended 中的 consistency 用例，在 node41 执行，使用 16 的 MDS
./devtest ./dingo-client --target 40-dingofs --worker node41 --mds-target 16-tikv --module consistency --dry-run
# 只有候选版本出现经审计的断言失败时，才用对照版本独立复测。
./devtest ./dingo-client --baseline /opt/known-good/dingo-client
```

开发联合测试使用公共 `cache/fill-policy.yaml`，默认 `smoke`，可选 `--suite integration`。客户端与一个临时缓存成员在 `dev.remote_cache.host` 上运行。指定其他 worker 会报错。普通开发自测不会自动启用该组。

```bash
./devtest dev ./dingo-client --target 40-dingofs \
  --cache-binary ./dingo-cache --module distributed-cache --dry-run
```

## 控制端一次配置

构建与执行机架构一致的 Runner，核对 SSH 主机密钥、FUSE 设备、执行目录、端口和管理工具。认证方式见[公共环境与凭据](../configs/environments/README.md#控制端凭据)。

```bash
go build -buildvcs=false -o bin/devtest-runner ./cmd/dingofs-test-runner
./devtest environments
./devtest environments inspect 40-dingofs --offline
```

新版清单按[三个入口](../configs/environments/README.md#三种入口如何选集群)分别设置资源。位置参数提交二进制与 `./devtest dev CLIENT` 等价，默认在 node16 执行。指定 `--target` 后通过该清单的 `dev.mds_ref` 解析开发 MDS 地址，现有 16 和 40 均指向 16 的 MDS。可用 `--mds-target NAME` 临时覆盖。每批独立建卷。跨站任务按环境 ID 排序申请两边的独占权，任一端不可用则退出。失败后检查两边的状态和本次卷的 FSID。

`./devtest run --target 40-dingofs --client-binary ./dingo-client --smoke` 使用 40 的 MDS 和已有文件系统，沿用正式场景的资源约束。该入口不接受 `--mds-target`。

## 构建与结果可信度

- `./devtest` 优先使用单独构建的 `bin/devtest-runner`，方便控制机其他任务独立升级通用 Runner。未安装专用构建时使用 `bin/dingofs-test-runner`。更新自测代码后请重新构建对应的 Runner。
- Runner 校验 Linux ELF 的目标架构。远程目录为 `<work_root>/client-builds/<sha256>/dingo-client`。先校验临时文件摘要，再原子发布只读可执行文件。命中缓存也会校验内容和权限。已有同名文件损坏时停止，检查后再处置。开发提交的原始文件和常驻程序不会被替换。
- 只运行团队信任的构建。摘要用于区分版本和验证传输。客户端会以目标 SSH 用户权限执行，包括在线预检中的版本和配置探测。未经信任的程序应使用独立的低权限执行机和账号，隔离控制端及其他用户资源。
- 在线预检由执行机检查工作盘是否还有可用块和 inode，并尝试建立到 MDS 入口和 MinIO 的 TCP 连接。只有实际执行才能验证建卷权限和对象读写。
- 在线 plan 和 run 分别参加既有环境互斥，run 在锁内完成建卷、端口租用、挂载、用例和回收。可在多个 CI 任务之间共用同一环境锁。计划的配置摘要和运行时输入必须匹配。
- 新卷出现在列表后，Runner 先按卷名解析卷 ID，再查询所有在线 MDS。每个节点必须能按 ID 查到同一个未删除的卷。仅轮询仍未就绪的节点，受 `filesystem.timeout` 约束。超时阻止挂载，保留卷和日志，不自动重试建卷或测试步骤。查看 `filesystem-<SessionID>.json` 中的 `mds_readiness` 可见节点、轮次、耗时和未就绪节点。删除前再核对卷名与 ID。
- 开发自测的 `cache.local_disk_read` 允许异步落盘。首次直接读取内容正确且三项缓存计数均无变化时，依次等待 50、100、200、400、800 毫秒补采指标，保留原基线，不增加文件读取。仍未填充则失败，第二次读取必须命中本地缓存。报告的 `devtest.local_fill_poll_intervals_ms` 记录此策略。常规回归保留原来 5 次各 50 毫秒的采样间隔。
- 任务 ID 包含套件和执行账号的 UID，二进制模式另含构建摘要前缀。运行实例由 RunID 唯一标识。使用共享 CI 账号时，还应在流水线中关联实际提交人和 RunID。
- 结果目录为 `output/runs/<RunID>/`。在 HTML 中核对失败步骤、各角色证据和资源回收情况。复用挂载时核对实际挂载身份，二进制模式再核对构建摘要、客户端实际版本和 MDS 观测版本。`summary.json` 适合 CI 消费，`report.json` 可用 `bin/devtest-runner audit --report <路径>` 重新审计。单例复测只代表所选用例。
- **退出码** 0 表示本次所选范围通过或请求的预检完成，1 表示断言失败，2 表示环境、输入、执行或证据异常，3 表示覆盖不完整，130 表示取消。对照结果独立保存，不会把失败改为通过。两次运行之间 MDS 仍可能变化，归因前应比对版本和日志。

## 收尾和异常

CI 保留原始退出码和本轮 RunID 的报告，按访问权限保存日志，避免归档整个工作区。

二进制模式仅删除本次确认创建且满足成功清理条件的测试卷。MDS 可能保留带 `_DELETED_` 后缀的记录，等待服务端回收。文件系统名称消失不能证明对象数据已物理清空。

失败时根据 `filesystem-<SessionID>.json`、`*-resources.json`、`*-client-ports.json` 和报告核对归属。清理不确定时保持环境隔离，按[恢复说明](environment-lock.md)处理。现有自动接管只适用于 existing。禁止按前缀批量删卷、强制解除锁或清空 MinIO 桶。远端构建缓存和工作日志保留用于定位，按站点策略核验无在用任务后再回收。
