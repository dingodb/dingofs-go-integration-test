# DingoFS 开发自测目标、模块划分与实施方案

[文档中心](../README.md) · 开发自测设计与评审记录。当前用法看[自测指南](../dev-selftest.md)，实际范围查[模块索引](../generated/module-index.md)。源码引用以同级 `dingofs` 仓库为前提。

2026-12-17 · 评审稿　[按功能域查看用例和选测范围](preview.html) · [逐用例归属](case-modules.csv) · [模块与默认抽样](modules.csv) · [源码联动规则](source-map.csv) · [框架设计与验收清单](acceptance.md) · [按缓存模式和环境选测](cache-selection.md)

[轻量级 Feature 选测实施方案](feature-rollout.md) · [32 个候选功能及现有用例](feature-candidates.csv)

**第一阶段要让开发人员在提交后只选一次范围，就能从一份报告确认本次构建实际测了什么、漏了什么、失败在哪里。** 第一条完整验收路径选“通用冒烟 + 分布式缓存 + 只换缓存程序”。它同时检验多套件组合、组件身份、启动参数、目录回收和报告可信度。

立项时先确定三件事。

1. **保留两个使用入口。** 现有 `./devtest` 接受挂载路径或客户端构建。按功能域、模块或指定缓存构建的联测扩展通用 Runner 的 `plan/run`。共用计划、执行、资源和审计代码。
2. **日常按五个功能域选测，需要缩小时再展开测试模块。** 一条业务流程可以联动多个模块。功能、数据一致性、元数据一致性贯穿各模块。借用已有资源还是自建独立资源由场景要求决定。
3. **把构建覆盖单独列为通过条件。** 只测到环境里的共享缓存，即使文件内容正确，也只能按实报告这些功能检查。没有证据支持新缓存程序通过。

## 已实现的选测入口

[按模块查询 Full 场景](../generated/module-index.html) · [全部正式入口对照](../generated/module-index.md) · [统一分类清单](../../configs/modules.yaml)

例如搜索 `cache.remote_read` 可对比共享组和独立组，展开查看步骤与 Profile。切换到全部正式入口能查看同一用例在各套件及 Run 中的配置。索引描述计划范围，实际结果查看本次各批次的 `report.html`。

298 个用例各归属一个主模块。五个功能域共 15 个模块。文件系统接口与元数据（`filesystem`）103 个，数据读写与一致性（`data`）112 个，缓存系统（`cache`）69 个，文件系统管理（`management`）10 个，应用兼容（`application`）4 个。

在项目根目录执行以下命令。环境文件也可通过 `DINGOFS_TEST_ENVIRONMENT` 指定。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
env40=configs/environments/40-dingofs.yaml
"$runner" modules list
"$runner" modules pending
"$runner" specials list --format json
"$runner" cases list --domain filesystem
"$runner" suites find --module namespace
"$runner" suites find --domain cache --format json
"$runner" plan --environment "$env40" --smoke --module namespace --summary
"$runner" plan --environment "$env40" --domain data --summary
"$runner" plan --environment "$env40" --tag concurrency --summary
"$runner" plan --environment "$env40" --module namespace --tag exception --summary
```

- `cases list` 查看完整归属。`plan` 离线预览日常抽样。确认资源和权限后，将 `plan` 改为 `run` 并移除 `--summary` 即可执行。多次指定功能域和模块取并集，功能域也接受中文名。相同场景去重，保留不同配置。加 `--smoke` 额外并入通用冒烟。
- 并发和异常保留在所属模块中。`--tag concurrency` 和 `--tag exception` 在所选范围内筛选有对应标签的常规场景，未选域或模块时跨域筛选。标签不缩减额外并入的通用冒烟。
- 功能域缺少部分常规样本时列出遗漏。显式选择无样本的模块或整个域无匹配时返回错误。缓存成员、磁盘夹具、文件系统控制和故障注入等需另选相应套件，选域不会授予操作权限。例如下列命令仅预览目录统计套件。

```bash
"$runner" plan --environment "$env40" --domain management \
  --config configs/suites/management/dirstat.yaml --suite accounting \
  --allow-filesystem-control --summary
```

**元数据 P0**　[十三项可执行用例](../scenario-design/metadata-p0.md)已接入 namespace、meta-cache、attr。双写竞争与非属主拒绝需要不同访问条件，40 集群按上述说明分组运行。`specials list` 列出故障恢复、性能和稳定性三个独立专项。[env_79 故障专项](../fault-testing.md)使用独立的 `fault` 入口，性能和稳定性仍为预留项。三个专项单独统计。已有写回与客户端恢复用例仍归 `recovery`，已有故障场景沿用受控套件。

## 1. 成功标准与当前差距

| 面向开发的目标 | 第一期可验收结果 |
|---|---|
| 一次提交一次选择 | 不改共享 YAML。手动单选、多选、加通用冒烟，预览列明来源、实际范围、所需工具、授权和缺口。无效选择在启动前拦截 |
| 每个目标构建都能核对 | 客户端与缓存分别列出计划适用、实际使用、断言通过三列。每次启动和重启都有实际程序摘要，必验构建零使用或身份不符时不通过 |
| 参数和目录可追溯 | 只覆盖本次指定项，保留 0、false 和空串。开发模式默认使用节点私有临时目录，冲突在预检中暴露，失败保留证据 |
| 一份报告可排查 | 任一失败能直接定位版本、节点、操作、返回值、首个差异和回收状态。只有开始事件的操作显示结果未知，所有重试保留首轮 |
| 可放心接入 CI | 必测实例与冻结计划逐项对应，异常清理、证据缺失、漏测都不能给出通过结论。既有共享组和常驻挂载不被替换或清理 |

### 已有能力及证据等级

用户提供的建议基于 `d3e4251`。本次核对的 go-auto HEAD 为 `7336ff8`，两提交间仅有文档删除。**实际工作树还含未提交的开发自测和场景扩展**，下表按工作树编译结果及留存证据区分。

| 范围 | 已核对事实 | 对方案的影响 |
|---|---|---|
| [开发自测](../dev-selftest.md) | 16 环境历史验证（本机归档 `output/devtest16-20261216-FZBYypv9/README.md`）的 smoke 2/2、默认 quick 6/6、开发 full 19/19 均重新离线审计通过，回收已确认。同机独立挂载、新建卷、不接外部缓存 | 复用客户端 ELF 检查、摘要分发、各在线 MDS 就绪检查和对照构建。不同摘要样本来自相同源码，现场另查过进程摘要，跨机双组件自动验收仍待验证 |
| [通用冒烟](../../configs/runs/smoke.yaml) | 40 环境离线预演为 11 个用例、16 个场景、5 个批次，依赖 shared | `--smoke` 表示这份清单。保留 `./devtest CLIENT --suite smoke` 原有 2 项含义 |
| [正式覆盖表](../scenario-design/coverage.csv) | 298 个用例、458 个去重场景、466 个来源执行项。443 个必测场景，8 个只观察，7 个受阻 | 计划数不能代替执行通过数。开发抽样通过仍需日常和发布回归 |
| [40 环境历史实测](../scenario-design/cluster40-20261216.md) | 12 月 16 日日常与新增合计 81/87，失败 6 项，原配置复测仍失败 5 项 | 把真实失败纳入变更模块的日常默认抽样，不要求重跑全量才能发现 |
| 本次工作 | 重新构建 Runner，核对源码、正式目录、预演和历史报告。通用 CLI 已支持模块选测，双组件临时覆盖仍待实现 | 下述候选程序、目录与统一报告为拟实施能力。模块索引由离线计划生成 |

开发反馈时间建议分开记录排队、制品准备、建卷挂载、业务步骤、回收和总耗时。16 环境留存的 quick、开发 full 分别用时 180.1 秒、528.1 秒，均为一次 Runner 样本。先固定站点和构建，采集至少 20 次同范围运行后再定 P50、P95 目标。单独记录独立成员启动和回收耗时，避免通过缩短一致性窗口来提速。

## 2. 按业务功能划分测试范围

**一级只展示五个功能域，二级沿用十五个模块标识。** 使用者先选择要验证的业务，排查具体变更时再缩小到模块或单个用例。客户端、MDS、缓存节点、存储后端作为执行对象和诊断信息。功能、数据一致性和元数据一致性是每条业务流程的检查角度。

[交互预览](preview.html)支持整域选择、展开模块、搜索用例及只看新增项。[逐用例归属表](case-modules.csv)列出注册 ID、名称、模块、设计编号和计划分类。

| 功能域 | 业务验收问题 | 基线用例 | 新增 | 当前用例 | 必测场景 | 观察 | 受阻 |
|---|---|---:|---:|---:|---:|---:|---:|
| 文件系统接口与元数据 | 应用能否挂载目录、管理文件、保留链接与权限，失败后原对象是否完好 | 41 | 62 | 103 | 148 | 0 | 0 |
| 数据读写与一致性 | 一个任务发布新版本，其他任务能否读到对应的目录、属性和完整数据，重启后已确认的写入是否保留 | 42 | 70 | 112 | 211 | 8 | 0 |
| 缓存系统 | 数据集反复读取、更新或缓存成员变化后，内容是否正确，是否确实使用目标缓存 | 40 | 29 | 69 | 77 | 0 | 0 |
| 文件系统管理 | 项目空间是否按实际用量记账，配额、误删恢复和预热能否完成 | 10 | 0 | 10 | 3 | 0 | 7 |
| 应用兼容 | 用 tar 恢复或 rsync 同步后，目标清单、内容、链接及时间是否符合预期 | 3 | 1 | 4 | 4 | 0 | 0 |
| **合计** | **5 个功能域，15 个测试模块** | **136** | **162** | **298** | **443** | **8** | **7** |

基线取 `d3e4251` 的 136 份定义，当前较基线增加 162 份。参考表提供了各模块的数量，逐用例归属为本次按主要断言拟定的建议。每个用例只有一个主归属。40 环境 full 计划中，同一用例使用不同配置可能形成多个场景，按场景 ID 去重后共 458 项。表中后面三列表示计划分类，运行结果需查看实测报告。

### 二级模块与 159 个新增用例

| 功能域 | 测试模块 | 模块标识 | 基线 | 当前 | 新增检查 |
|---|---|---|---:|---:|---|
| 文件系统接口与元数据 | 挂载与会话 | `mount` | 5 | 6 | [D22 随机覆盖后直接重挂](../scenario-design/basic-io.md) |
| | 文件与目录操作 | `namespace` | 18 | 53 | F28–F29 单端元数据和异常操作、M38 目录复用可见性、M30–M35 同源变更和名称复用竞争、F27 硬链接失败完整性、M29 删除空目录与创建子项竞争、M16 旧 FD 写改名别名、M05 跨层移动与属性保持、M03 覆盖与旧目标别名并发写、M16 双路径局部写、M03 双侧硬链接保留、M03 改名覆盖权限替换、M16 硬链接保留与原名重建、D10 改名后原句柄写入、[M15 同名竞争、M11 并发变更、M03 跨目录覆盖](../scenario-design/namespace-parallel.md)、F04 名称字节边界、F08 链接异常、M10 覆盖时重开、M24 子树移动、M25 改名删除竞争、F25 覆盖失败、F22 跨父目录改名、F23 目录失败完整性、F02 失败操作不得改变文件和目录 |
| | 属性、权限与扩展属性 | `attr` | 13 | 22 | M36–M37 权限与扩展属性竞争、 M26 组权限掩码与 setgid 位、M26 创建权限与主组、M20 硬链接权限联动、F26 目录访问撤销、F24 修改拒绝、F20 非属主读取授权、拒绝、恢复 |
| | 元数据一致性与缓存可见性 | `meta-cache` | 5 | 22 | M01 负目录项转硬链接、M06 跨端增删后冷读、M02 跨目录发布后旧名复用、M28 排他创建竞争、M27 删除与打开竞争、M06 冷端首查、M07 参与端复查、M08 同名树替换 |
| 数据读写与一致性 | 基础与边界读写 | `io` | 8 | 46 | [D03 预分配、打洞与置零、空文件与边界扩缩、带种子的随机覆盖与截断、F05 共享映射同步、直接与缓冲交接、随机写后顺序读、单端三任务和三端各写各读、单端随机读、三端异文件混合、六档直接读写请求、D19 共享映射与并发截短、分区混合](../scenario-design/basic-io.md)、D04 预热跨界截短再扩展、D04 逆序稀疏跨界写、D04 大小文件换名与跨块写、D19 截短与前缀写、D03 截短扩展交替写、D19 页内不相交并发写、截短后稀疏回写、跨块交接、F06 双句柄偏移及 EOF、D20 重叠区间、D04 随机覆盖、D29 深目录遍历后第一次读取大清单 |
| | 多端数据一致性 | `consistency` | 24 | 53 | D13 五代首开、 [D12 同组远端跨块首读、D14 双端交替截断追加、D06 跨端随机重开、D07 同步未关闭采样、D08 预读后立即重开、D12 轮换写与并发直接读、D14 写回新进程读取](../scenario-design/basic-io.md)、D02 单写端串行追加、D07 fdatasync 后替换、D07 同步关闭后改名、D14 混合挂载扩尾、D15 远端交替写、D11 新旧对象并发写、D14 四代交接、D12 等长文件交换路径后跨页写、D14 清零后换端重写、D06 首次重开与静默对照、[第四批数据测试](../scenario-design/data-transitions.md)及 D11 连续删除并同名重建后的版本隔离 |
| | 写回、持久化与客户端恢复 | `recovery` | 10 | 13 | [D25 随机覆盖排空后重挂](../scenario-design/basic-io.md)、 [热小文件原子替换与同端旧句柄](../scenario-design/joint-publication.md) |
| 缓存系统 | 客户端本地缓存 | `client-cache` | 3 | 16 | 本地过期与回填、[同端热块和后缀策略](../scenario-design/basic-io.md)、 五代覆盖重建、[本地及写回缓存的跨端失效](../scenario-design/cache-refresh.md) |
| | 分布式与分层缓存 | `distributed-cache` | 21 | 34 | 独占成员过期与回填、F19 分层双端换写、F16 跨组隔离、独占节点跨端冷读与热读、跨端按需复用、同名文件隔离、五代缩短与重建、[远端及分层缓存的跨端失效](../scenario-design/cache-refresh.md) |
| | 缓存节点与成员管理 | `cache-member` | 10 | 12 | S01 命令行及混合参数启动 |
| | 缓存容量与磁盘 | `cache-capacity` | 6 | 7 | S03 独占节点容量压力与淘汰 |
| 文件系统管理 | 配额与目录统计 | `quota-stat` | 8 | 8 | |
| | 回收站 | `trash` | 1 | 1 | |
| | 预热 | `warmup` | 1 | 1 | |
| 应用兼容 | 备份与同步 | `tools` | 3 | 4 | M23 rsync 返回后立即检查目录时间 |
| **合计** | | | **136** | **298** | **162 项** |

### 如何从一条业务流程选测

以**发布一版训练数据集**为例，开发人员先选“文件系统接口与元数据”，再联动“数据读写与一致性”。写端在临时目录准备新一代文件，另一端修改部分文件并同步，写端改名发布。参与修改的客户端和从未访问过旧目录的客户端分别检查旧名、新目录清单、文件身份及逐文件摘要。旧名仍可查、漏文件、等长旧内容都要能单独定位。这是建议的联测流程，现有用例分别覆盖其中不同步骤。

- **按主要验收问题归属。** 改名的操作返回、链接和打开句柄归 `namespace`，发布后旧路径失效归 `meta-cache`，其他读端是否拿到新字节归 `consistency`。参与端首读、冷端首读与 10 秒终态分别记录。
- **按实际风险追加。** 走远端缓存时联动 `distributed-cache` 并验证真实请求。跨项目移动时联动 `quota-stat`。通过 rsync 发布时联动 `tools`。同一条执行记录可以支持多个检查，但用例总数只算一次。
- **按能力说明缺口。** `cache-member` 和 `cache-capacity` 需要相应资源及授权。文件系统管理当前有 3 项目录统计进入必测，需专卷和控制授权。5 项配额、1 项回收站、1 项预热仍受阻。只跑通用冒烟无法验收这些变更。
- **按构建补证据。** MDS 事务、后台回收、对象后端、SDK 与协议变更需要对应的服务端或原生接口验证。`tools` 仅覆盖 tar、rsync 兼容性。源码路径通过[联动表](source-map.csv)提示受影响的模块和额外要求。

[模块清单](modules.csv)把 [101 个设计组](../scenario-design/scenarios.csv)各归入一个模块，包括待新增组和 4 个缓存基础设施组。设计组用于维护风险清单。实际用例数由 Runner 注册表统计，尚未实现的设计不能计为已有用例。

### 怎样判断功能和一致性是否测够

按设计组的主要目标归类。一个场景可能同时包含多类检查，统计时只计一次。把通用冒烟和各模块已有的默认样本合在一起，可复用 **64 个用例、70 个不同场景，覆盖 46 个设计组**。其中功能 22 项、数据一致性 23 项、元数据一致性 25 项。这是开发抽样的合集，未包含完整的 361 项发布必测。每次提交只选受影响的范围，预览页可核对三类目标的分布。

| 目标 | 日常必须回答的问题 | 需单独声明的更强保证 |
|---|---|---|
| 功能 F | 成功操作是否生效，失败是否返回准确错误且无副作用，缓存是否真的走了预定路径 | 真实身份下的权限隔离、控制面变更、故障降级和工具兼容 |
| 数据一致性 D | 各读端能否独立核对同一对象的正确版本、长度、全量内容和 EOF，重开或重挂后已确认数据是否回退 | 关闭后首次读、并发写允许的历史、故障后的持久性。按版本明确同步确认点与故障域 |
| 元数据一致性 M | 名称集合、路径对应的 inode、目录列表、链接、属性及打开句柄是否相符，参与端与冷端是否收敛 | 首次查询、规定时间内收敛、全过程原子性和跨分片事务分别取证 |

**选测与发布分层。** 本地开发按挂载数量或客户端构建选择 smoke 或 quick。提交检查运行通用冒烟和路径命中模块，触发专项时单列去向。日常执行 104 项 regular 保留历史失败配置，发布按正式 release 复核所有必测。观察项和受阻项单列。迁移遵循[原筛选口径](../client-test-migration/README.md)，排除隐藏文件和目录。只复用能补足行为或判据的旧流程。

### 从源码识别具体功能点

依据相邻 DingoFS 源码树 `7f890b395` 和 `proto` 子模块 `a9a5f7190`。下列相对链接按两个仓库并列存放组织。源码路由先看构建入口，再看真实调用路径。[源码联动表](source-map.csv)按最长目录前缀或精确文件匹配，每个命中行可联动多个模块。跨文件取并集。未匹配文件、公共库、构建开关和协议兼容性需复查编译依赖。

| 改动位置 | 影响与首选验证 |
|---|---|
| [FUSE 回调](../../../dingofs/src/client/fuse/fuse_op.cc) → [VFS](../../../dingofs/src/client/vfs/vfs_impl.cc) → [句柄](../../../dingofs/src/client/vfs/handle/handle_manager.cc) | `dingo-client`。旧句柄和新句柄分开核对，记录 Open 实际返回的 `keep_cache`。公共入口变更联动文件系统接口与元数据和数据读写相关模块 |
| [读写与刷盘](../../../dingofs/src/client/vfs/data/) → [块访问](../../../dingofs/src/client/vfs/blockstore/) | 跨块部分写、短写、截断、EOF、fsync 和重挂。写入或 slice 变更联动 recovery，压缩后用独立版本检查旧块回流 |
| [客户端 MDS 适配](../../../dingofs/src/client/vfs/metasystem/mds/metasystem.cc) | 这是客户端代码。Lookup、ReadDir、Open、Rename 分别可能走缓存或 RPC。改 inode 或文件会话时联动 meta-cache、consistency、io、attr，并核对工具受影响的时间属性 |
| [MDS RPC](../../../dingofs/src/mds/service/mds_service.cc) → [FileSystem](../../../dingofs/src/mds/filesystem/filesystem.cc) → [事务执行](../../../dingofs/src/mds/filesystem/store_operation.cc) | `dingo-mds`。改名事务需同时核对客户端旧名、目录身份、链接与 xattr、跨父统计及配额回滚。联动 [MDS 原生测试](../../../dingofs/test/unit/mds/filesystem/) 和 [集成测试](../../../dingofs/test/integration/mds/) |
| [缓存层级](../../../dingofs/src/blockcache/tier/tier_cache.cc) 与 [远端访问](../../../dingofs/src/blockcache/remote/remote_cache.cc) | remote 是客户端访问层。改动时选客户端缓存和独立组联测，候选产物是客户端。确认请求真正进入预期路径，区分写穿、回退和命中 |
| [节点服务](../../../dingofs/src/blockcache/node/service.cc)、[组成员管理](../../../dingofs/src/mds/cachegroup/member_manager.cc) | 前者生成 `dingo-cache`，后者运行在 MDS。读服务改动追加 `node-read`，成员变更评估 [member.yaml 的 integration](../../configs/suites/cache/member.yaml)，其中故障步骤需显式授权。分别证明目标二进制和实际调用 |
| [块存储](../../../dingofs/src/blockcache/store/)、[网络](../../../dingofs/src/blockcache/net/)、[对象](../../../dingofs/src/blockcache/object/) | 客户端和节点可共同依赖。选两个缓存模块，确认实际链接目标。共用协议变化补新旧双端互操作，后端变化联动 [blockaccess](../../../dingofs/src/common/blockaccess/) |
| [控制与后台](../../../dingofs/src/mds/background/)、[存储](../../../dingofs/src/mds/storage/)、[协调](../../../dingofs/src/mds/coordinator/) | 按实际后端验证分片事务、故障与恢复。专卷检查 GC 未误删活对象及末次引用释放后的回收。管理工具按接口能力验收 |
| [SDK](../../../dingofs/sdk/) 与 [工具](../../../dingofs/src/tools/) | 分开检查 ABI、调用结果、异常和跨接口数据一致性。挂载读写回归不能单独验证 Python 或 C 绑定 |

当前 [src/CMakeLists.txt](../../../dingofs/src/CMakeLists.txt) 纳入 `blockcache`，[节点目标](../../../dingofs/src/blockcache/node/CMakeLists.txt)为 `dingo-cache`。[单测入口](../../../dingofs/test/unit/CMakeLists.txt)也按是否存在 `blockcache_node` 选择旧缓存测试。只改 `src/cache/` 时，先复核目标分支和构建图，预览页会提示人工确认。路径匹配属于选测建议，不能证明编译产物已经包含改动。

## 3. 先交付哪条真实使用路径

开发者修改了缓存服务，要求使用自己编译的缓存程序，客户端用环境版本。第一期建议先支持节点已有路径，下一期允许传本地文件。两种来源显式区分。下例保留评审时的接口草案，当前命令请查[开发自测](../dev-selftest.md)。

```text
dingofs-test-runner plan --smoke --module distributed-cache \
  --cache-binary node:/opt/dev/dingo-cache --cache-flag log_v=3
dingofs-test-runner run --smoke --module distributed-cache \
  --cache-binary node:/opt/dev/dingo-cache --cache-flag log_v=3
```

建议的 `distributed-cache` 模块包含 21 个注册用例，开发抽样取其中 6 个场景，分别使用共享组 2 项、独立组 4 项。与通用冒烟合计 **22 个场景**。其中独立组 4 项可用于核对新程序。下方现有的**基础组合**仅追加独立组联合冒烟，合计 **20 项**。两种入口选取的范围不同，不能混用计数。

当前可以直接加载[顺序组合样例](../../configs/runs/selftest/smoke-distributed-cache.yaml)做离线预览。使用公共 40 环境配置，不指定候选程序，无需连接集群。

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./bin/dingofs-test-runner plan --dry-run --strict-coverage --summary \
  --run-file configs/runs/selftest/smoke-distributed-cache.yaml
```

| 分段 | 现有入口 | 场景 | 批次 | 能为本次缓存构建取证 |
|---|---|---:|---:|---:|
| 双端基础 | `consistency/namespace#smoke-io` | 4 | 1 | 0 |
| 缓存组合 | `consistency/visibility#cache-smoke` | 12 | 4 | 0 |
| 独立节点 | `cache/fill-policy#smoke` | 4 | 4 | 4 |
| **合计** | **15 个不同用例** | **20** | **9** | **最多 4** |

实测离线结果还包括预计 14 次初始挂载。三段 `jobs` 为 2、2、1，直接拼成 v1 在第三项被拒绝。v2 保留各段并发与资源归属，可以顺序预演。实际执行仍是分段报告，统一验收页需要开发。

- **10 项无远端、6 项借用 shared、4 项管理独立成员。** 候选缓存只适用于后 4 项。仅传缓存构建并只选通用冒烟时，在预览阶段指出零适用项并拒绝签发构建通过结论。
- **同时传两种程序时分别计数。** 20 个场景都使用受管客户端，4 个场景可验证缓存成员。分别显示目标数、进程身份已核对数、场景已用数和断言通过数，不能相加成 24 个场景。
- **节点命中另测。** 4 项联合冒烟不能完整验证节点冷热路径。涉及读服务时另加 `cache/integration#node-read`，核对冷读 miss 与后端 GET、热读 hit 且 GET 无增量。需要该结论时，这一附加项必须满足，不能混入基础 20 项的通过数。

### 何时追加独立缓存组的跨端一致性

**基础 20 项中，使用独立成员的 4 项全部是单客户端。** 如果改动会影响跨客户端的缓存失效、覆盖读取或改名后的内容，建议直接选[扩展清单](../../configs/runs/selftest/smoke-cache-consistency.yaml)。它保留前述三段，另取[同一套件](../../configs/suites/cache/fill-policy.yaml)的以下三段。两份清单二选一，避免重复执行基础项。

| 追加范围 | 新增场景 | 需要核实的行为 |
|---|---:|---|
| `node-read` | 1 | 单端冷读回源、热读命中，独立节点观测 |
| `isolated-clients` | 7 | 4 项单端读填充及本地暂存对照，3 项双端覆盖和改名覆盖。保留原可见性契约 |
| `remote-metadata` | 1 | 双端创建、覆盖、截断和改名后，对照属性、inode、目录项和内容，按 10 秒终态验收 |

40 环境扩展预演得到 **21 个用例、29 个场景、18 个批次，预计初始挂载 27 次**。主目标为功能 9、数据一致性 14、元数据一致性 6。13 项可使用独立成员，其中 4 项是双端。双端挂载与候选成员收到请求要分别证明，具体读写过程仍需在线取证。两份样例均无候选构建覆盖参数。

```bash
./bin/dingofs-test-runner plan --dry-run --strict-coverage --summary \
  --run-file configs/runs/selftest/smoke-cache-consistency.yaml
```

另外两个[交互示例](preview.html)给出路径联动范围。修改 `src/blockcache/store/disk_cache.cc` 建议联动本地缓存、分布式缓存和磁盘容量，抽样含通用冒烟共 23 项，容量另验。修改 `src/mds/filesystem/renamer.cc` 建议联动目录操作、属性、元数据可见性和配额统计，抽样含通用冒烟共 29 项，含 5 项三端检查。候选 MDS 及实际事务、分片和配额需要另外取证。

## 4. 用已发现的缺陷校准测试优先级

| 优先级与对象 | 已有证据 | 下一步如何判定 |
|---|---|---|
| P0 · D08 覆盖后重开 | [40 实测](../scenario-design/cluster40-20261216.md)五次均读到完整 4 MiB 旧版。属性缓存两种零值变体均失败 | 保留原组合。按“重开前是否读取旧句柄 × 读端 `fuse_enable_keep_cache`”做四组独立试验。记录打开时 mtime、异步 Open、最终 keep_cache、inode、首错偏移及整文件摘要。旧 FD 单列，新 FD 必须读到 V2 |
| P0 · M02、M05、M11 改名 | 四个控制组合失败，读端 VFS 目录项 TTL 置零后当轮四项都通过。批量改名原配置出现过失败、通过、失败 | 交替跑原配置和单参数变体，分开纯 stat、readdirplus 预热、冷端与修改端。交叉核对旧名、新名、父目录、inode 和内容，记录刷新时间和 RPC。保留失败原样本 |
| P0 · M22 归档时间 | 硬链接 mtime 不符，M23 的 rsync 目录时间通过 | 记录源清单、归档条目、恢复后两个名字指向的 inode、nlink、mtime 秒与纳秒。分别检查写端恢复完成时和读端验收时 |
| P0 · 缓存路径假通过 | `TierCache::Put` 允许暂存失败后写穿，远端填充失败时仍可能返回存储写入成功。`RemoteCache::Get` 成功可能包含节点回源 | 内容、路径、成员身份三项分开验收。加入“共享组读对”“新进程没有流量”“回源被误记成命中”三个反例 |

**保留当前 10 秒终态判据。** [dentry 缓存](../../../dingofs/src/client/vfs/metasystem/mds/dentry_cache.cc)使用整秒比较 `now <= last_fresh_s + TTL`，[inode 属性](../../../dingofs/src/client/vfs/metasystem/mds/inode_cache.cc)使用严格大于。[默认值](../../../dingofs/src/common/options/client.cc)中两者均为 10 秒。目录项 TTL 设为 0 时仍有同秒命中的可能。诊断要覆盖同秒、跨秒和有效期前后，实际失效时刻需要额外证据。现有结果只支持优先调查，尚不能证明根因、立即可见性或持久化丢失。

### 下一批值得补的场景

按[场景设计表](../scenario-design/scenarios.csv)的 38 个 P0 设计组，31 组已有核心检查，余下 7 组按以下顺序推进。产品规格尚未承诺的强语义先做独立诊断，待确认后再作为提交阻断条件。

| 顺序 | 主责与联测 | 补齐内容及反例 |
|---|---|---|
| 1 | `meta-cache` 联测 `namespace`、`client-cache` | M06、M07 增加树内创建和删除，分开冷端首查、参与端 1 秒窗口和 10 秒终态。M08 补热读路径证据，验证同名换树后没有旧块回流 |
| 2 | `recovery` 联测 `meta-cache` | D18 预热 1 字节小文件、保留旧 FD，改名后在同一读端重开。分别保留旧 FD、首次重开和限期结果。用到期仍返回旧字节或返回未知值的反例验证判据 |
| 3 | `namespace` 联测 `meta-cache` | M15 两端同时排他创建，第三端核对唯一胜者。M10 单次替换期间循环重开并校验每个完整版本。采集有效重叠。当前 M09 的末版通过无法证明中间未出现空档 |
| 4 | `io` 联测 `consistency` | D20 先确认定位写的原子粒度，再让两个写端重叠写，第三端用调用顺序和返回长度推算合法终态。混块、短写和未知代应可定位。未形成重叠另计 |

[DingoFS 通用场景](../../../dingofs/DingoFS_COMPREHENSIVE_TEST_SCENARIOS.md)和[扩展场景](../../../dingofs/DingoFS_EXTENDED_TEST_SCENARIOS.md)提出的快照、租约、迁移与后台回收等方向按目标版本逐项核实。相关入口或触发证据未确认前，不计入上述开发抽样。

## 5. 分工与交付顺序

| 阶段 | 牵头与交付 | 退出条件 |
|---|---|---|
| 当前评审 | 测试架构与各模块维护者审核映射和样例 | [交互页](preview.html)可审阅变更联动，组合可复验，例外和未覆盖项有明确去向 |
| P0 · 单次可信自测 | Runner 团队负责手动多选、冻结计划、单次配置、开发目录和父报告。客户端与缓存团队负责已部署构建身份、实际流量和指标适配。测试团队维护反例 | 在独立测试环境跑完[验收矩阵](acceptance.md)。默认、只换客户端、只换缓存、双换均有证据，错误版本、无流量、缺证据和回收异常无法通过 |
| P1 · 多机交付 | 执行器与基础设施团队将已有客户端分发推广到多节点和缓存程序，加入按角色参数、对照构建、复现材料和关键失效诊断 | 一次提供两份本地产物即可核对所有目标主机及重启代际，原部署不变。失败可从父报告还原 |
| P2 · 提交联动 | CI 与各模块维护者接入 DingoFS 源码仓库、比较基线、构建依赖和人工补选 | 新增、删除、改名、协议子模块、未知路径均有明确选择理由。历史缺陷能通过映射回放命中，未覆盖项有责任人 |

### 如何维护与复核

[configs/modules.yaml](../../configs/modules.yaml) 是功能域、模块和设计组归属的唯一维护入口。已有设计组的新用例沿用该组归属。新增设计组时将组编号加入相应模块。[module-policy.csv](module-policy.csv) 维护版本基线、日常抽样与风险说明，避免将资源配置复制到模块清单。默认抽样使用 `Case@Profile` 并核对正式计划，标签选测使用该标签下的普通配置。预留的元数据入口见 [pending.json](../../internal/testscope/pending.json)，独立专项由 [configs/specials](../../configs/specials/) 声明。

在仓库根目录使用 Go 1.24 与 Python 3（含 PyYAML）。以下命令只进行离线检查。可用 `--source-root` 给模块脚本传入 DingoFS 源码根目录。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
python3 tools/check_scenario_design.py --runner "$runner"
python3 tools/check_dev_modules.py --runner "$runner"
go run -buildvcs=false ./cmd/dingofs-test-runner-suite-doc --check
```

合并前可用 `python3 tools/check_regression_quality.py` 一次运行上述检查和开发自测的选择、投影、并发策略及证据检查。全量 Go 测试另用 `go test -buildvcs=false -timeout 45m ./...`。执行器包的跨进程用例会等待一致性窗口，整包耗时可能超过 Go 默认的 10 分钟。这里调整包超时，不缩短用例等待时间。

不加 `--write` 时，`check_dev_modules.py` 还会调用当前 Runner 的 `devtest cases` 和 `devtest plan --dry-run`，逐模块核对可选与受阻用例、显式点选、默认抽样和通用冒烟。核对项包含用例、预设、场景 ID 和出现次数。正式计划中需要额外授权或专用执行器的场景仍走原入口。检查使用 40 环境配置，不启动进程。若提示路由不一致，逐项检查缺少和新增的场景，尤其注意 Runner 是否已重新编译。

更改覆盖范围后先对照原计划复核差异，再用 `check_scenario_design.py --write` 更新场景覆盖表。用 `check_dev_modules.py --write` 生成模块清单、归属明细、交互页、完整入口索引和 Runner 内嵌注册表。随后重新构建 Runner 并重复上述检查。Suite 文件的变更还需运行套件文档工具及 `tools/check_regression_quality.py`。旧报告重跑应使用生成报告时的 Runner 和原配置，保留摘要校验。

评审综合了三份独立 AI 专项意见，分别关注文件语义与元数据、读写与分布式缓存、测试框架与 CI。采用[套件维护评审](../suite-maintenance-review-2026-12-16/README.md)的分层、[架构评审](../assessment-2026-12-16/README.md)的证据反例、[缓存评审](../case-cache-design-review.md)的路径验证及[用例与报告评审](../assessment-2026-12-16/case-review.md)的首错记录。DingoFS 侧的[测试方法分析](../../../dingofs/DingoFS_TEST_METHODS_AND_COVERAGE.md)、[句柄分析](../../../dingofs/docs/source/development/handle_mgr_analysis.md)和[故障分析](../../../dingofs/DingoFS_TEST_ANALYSIS_REPORT.md)用于筛选风险，具体能力以实际构建、可触发路径与运行证据为准。
