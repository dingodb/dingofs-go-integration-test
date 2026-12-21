# DingoFSTest 功能与集成测试方案

2026-12-14 · 实施说明与验证边界

最新可执行入口、结果判定和复测条件见[功能回归与定位指南](functional-test-workflow.md)。

## 1. 决策

保留一套 Case、两种客户端接入方式和现有 v4 Suite。开发自测优先使用 Attached，常规集成使用 Managed，故障回归使用独立的受控资源。**能否执行重挂、停进程、变更成员，取决于本次运行拥有的资源、授权和可验证的恢复条件。**

开发者只有一个现成挂载时，直接运行适用的功能用例。需要复现重挂时，可连接同一个已有测试文件系统，另起一组 Managed 客户端。原挂载保持不动。缓存成员故障默认交给隔离测试环境。开发者有同等隔离条件时，可在专用沙箱沿用同一套故障用例。

| 测试目标 | 开发共享挂载 Attached | 开发专用 Managed 客户端 | 测试环境 |
|---|---|---|---|
| 基本读写、元数据、xattr | 可在专用子目录执行 | 可执行 | 基线必测 |
| 跨客户端可见性 | 需多个独立挂载，核对同一文件系统、命名空间与权限 | 按角色创建 | 基线与选定缓存组合必测 |
| 已指定的缓存路径 | 仅在该 Case 支持 Attached 且运行参数、指标和归因可证时执行 | 按 Profile 启动并取证 | 覆盖指定的角色与缓存组合 |
| 切换参数、清除私有缓存、重挂 | 不改变原挂载 | 只操作新建实例及其私有目录 | Managed 专项 |
| 客户端崩溃 | 禁止 | 仅限隔离沙箱，且目标角色支持崩溃控制 | 独立故障任务 |
| 缓存成员停机、恢复、离组 | 共享成员禁止变更 | 另需专用 isolated 池及故障授权 | 同样要求专用池。客户端联合场景还需 Managed |
| 整机断电、网络分区、共享存储故障 | 不执行 | 不执行 | 按[独立故障测试方案](fault-testing.md)单独规划环境、用例与外部工具，当前进程故障用例不覆盖 |

**功能测试**验证文件接口和跨客户端可见性。**集成测试**还要证明指定角色确实经过了预期组件、观察边界满足契约、故障和恢复真实发生。读回正确字节可以证明该次读取正确。要宣称远程缓存命中、回源或写回重放，还需独立的路径证据。

## 2. 现状与验证

当前框架已经具备主要结构。下列结果来自当前源码构建的 Runner 和离线 `plan --dry-run`，未探测实际集群。表中“初始挂载”仅统计批次启动时的 Managed 客户端，不含用例内重挂和重试。

| 离线选择 | 候选 | 选中 | 执行批次 | 初始挂载 |
|---|---:|---:|---:|---:|
| [16 TiKV Attached integration](../configs/suites/attached/filesystem.yaml) | 58 | 58 | 2 | 0 |
| [16 TiKV Managed integration](../configs/suites/managed/cluster-specific/16-tikv.yaml) | 32 | 32 | 22 | 26 |
| [40 单客户端缓存矩阵](../configs/suites/managed/client/cache.yaml) | 122 | 33 | 11 | 11 |
| [40 跨客户端 integration](../configs/suites/managed/client/consistency.yaml) | 26 | 26 | 4 | 8 |
| [40 缓存一致性完整回归](../configs/runs/cache-consistency.yaml) | 40 | 40 | 14 | 35 |

[40 日常回归](../configs/runs/regular.yaml) 还选择两个历史问题子集。当前覆盖、批次、初始挂载和所需工具见[自动生成的 Run 索引](generated/suite-index.md#run)。

[16 TiKV 回归清单](../configs/runs/16-tikv-regression.yaml) 按顺序在同一份公共环境上运行两种客户端模式，合计 90 个任务和 24 个批次。当前 16 的 Case 分配由两份 Suite 显式维护，新增环境无需再复制一整套名单。一个 Case 只在 16 自测入口执行一次的取舍，不能代替指定缓存矩阵的回归。

[16 公共清单](../configs/environments/16-tikv.yaml)统一登记已有挂载和动态客户端资源，使用相同环境 ID 和锁目录。动态客户端使用 `filesystem.mode: existing`，为新客户端提供工作目录和端口范围。第 7 节的单例命令使用同机双端验证子目录挂载。两端在同一主机时只计独立客户端覆盖，不能计为跨主机覆盖。

单端矩阵有 11 个 Profile。两个通用 Case 各运行 11 次，另有 11 个缓存专项实例。89 个组合按缓存条件排除。跨端套件中两条重挂用例都在 `integration--dual.no-cache.stage-on` 批次内独占执行。[批次拆分](../internal/config/setup_suites.go#L332)和[连续重挂测试](../internal/executor/helper_cleanup_integration_test.go#L282)支持这一行为。

### 本次实现

| 入口 | 现有行为 |
|---|---|
| [能力匹配](../internal/applicability/match.go) | 增加 Attached 客户端不会获得停机权限。双写交接只交接 Helper。旧 stage 场景同时要求停止和重启角色 |
| [角色缓存条件](../internal/applicability/cache_read_profile.go) | 三个写回恢复场景要求 client1 使用本地磁盘读缓存、启用 stage 和写回、显式全后缀且无远程组。远程读取按读端匹配。共享组和中断用例分别核对每个角色及其绑定 |
| [授权和执行](../internal/runner/control_authorization.go) | 离线计划列出 `process_fault_cases`。客户端崩溃、联合缓存中断以及纯缓存成员停止动作要求 `run --allow-process-fault`。16 全量清单包含 4 项纯缓存停机。已有挂载仍不可被接管 |
| [严格覆盖](../internal/runner/minimum_coverage.go) | `--strict-coverage` 只接受完整选择。逐任务核对能力和必测 Profile，结果按 Group 和 Case 核对。批次汇总包含 `suite_complete` |
| [故障清单](../configs/runs/process-fault.yaml) | 本地双端示例选中 7 项、7 批、13 次初始挂载。40 常规环境的远程写端缺少 `client.crash`，可独立执行缓存 `fault` 专项 |

## 3. 用一份用例契约驱动两种环境

沿用 [ExecutionRequirements](../internal/cases/execution.go#L28)、[Profile](../configs/profiles/README.md)、[Suite v4](../configs/suites/README.md) 和 [Session](../internal/environment/session.go)。以下是建议扩展的职责，不新增一套执行器。

| 对象 | 决定的内容 |
|---|---|
| Case | 需要哪些角色、角色间关系、缓存前提、生命周期动作、观察窗口、必需检查与隔离范围。YAML 记录步骤和预期，Go 注册契约供计划和执行共同使用 |
| 环境与 Profile | 环境提供实际挂载或程序、节点、缓存池和允许的操作。Profile 指定角色参数、挂载根、缓存绑定、一致性契约。客户端、文件系统、缓存组的所有权分别管理 |
| Suite 与 Run | Suite 的 `coverage_rules` 将用例分配给指定组合或整个矩阵。Run 的 `selections` 选择 Suite 入口。可复用同一 Case，保留不同角色组合的独立结果 |
| 计划、执行与报告 | 使用同一套匹配规则。计划记录每个候选及原因，执行复核身份和证据，报告逐条对账 |

用例中的“需要写回”属于硬条件。“这次选择本地写回和远程写回各跑一次”属于覆盖策略。前者对任何自定义 Suite 都生效，后者可随测试目标调整。标签只负责检索。

当前[注册表](../internal/cases/registry.go#L113)为 `cache.remote_read` 指定 client1、为 `data.remote_cache_overwrite_visibility` 指定 client2 作为 Attached 缓存观测角色。扩展其他模式时，可将现有探测拆成“采集实际值”和“按 Case 判定”两步，先用 ClientStatService 绑定挂载和文件系统，再读取所需 flags 和指标。普通读写无需依赖这些指标。缓存专项若无法证明运行模式，应报告缺失的证据。

### 角色级条件的示例

| Case | 必须满足的条件 | 需要看到的结果 |
|---|---|---|
| `fs.smoke` | 一个可写挂载，允许在测试目录创建和删除文件 | 长度、内容、删除结果符合预期。未知缓存模式不妨碍该断言 |
| `data.remote_cache_overwrite_visibility` | 独立写读端，读端为满足要求的纯远程缓存，观测端点与读端挂载一致 | 发布后在约定边界读到新版，并证明读端路径。写端可采用另一种缓存模式 |
| `data.writeback_restart_recovery` | 写端本地磁盘、stage、写回对测试文件生效，重启复用原写端缓存目录，读端独立 | 停旧客户端后仍有本次产生的待上传块，重启后对应块上传并排空，内容正确。未制造出积压时不能判为重放通过 |
| `data.writeback_remote_persistence` | 写端写回有效，先等待 stage 排空，再使用新缓存目录重挂 | 独立读端核验完整内容。若要证明数据来自后端，另需排除其他缓存层 |
| `cache.member_outage_overwrite_visibility` | 两个 Managed 客户端绑定同一个本次创建的 isolated 组，纯远程、fill 开、writeback 关，目标成员初始在线 | 离线期间覆盖写，独立读端在约定边界读到新版，成员恢复后仍为新版 |

对于 `data.writeback_rename_publish` 这类同时适合通用功能测试和写回专项的场景，可以复用改名步骤。若只验证临时文件改名后的可见性，报告只计功能覆盖。若计入写回专项，还需证明写回对实际测试文件生效。用例名称不足以提供这项证据。

[写回后更换缓存目录重挂](../internal/runner/remount.go)记录写入前的 stage 和成功上传基线。排空后需要同一写端进程的成功 PUT 增量和空 stage。证据缺失时结果为 `INCONCLUSIVE`。这些证据无法单独证明新读端的回源路径。重放场景另行跟踪旧进程退出时仍在积压的块。

### 计划和执行如何共用规则

1. **列出目标。** 按 Suite 展开 Case 和 Profile，先保存必测目标，再匹配实际环境。目标包含来源、Case 版本、角色拓扑、有效缓存参数、一致性契约、生命周期动作以及故障类型。记录 seed 和参数用于复现。
2. **静态匹配。** 逐角色比较 `cache_store`、`enable_cache`、`enable_stage`、远程组、`fill_group_cache`、`vfs_data_writeback` 和后缀。组关系单独比较。同一远程组、不同组和无远程组是三种不同条件。禁止仅凭 Profile 名称、主机数或标签授予控制权。
3. **运行前核验。** Attached 先核对挂载身份，再按需读取绑定该挂载的运行参数与指标。Managed 先验配置，准备后核对实际进程、挂载和生效参数。未知值留待探测。已确认不适用的可选组合说明原因，必须覆盖的组合缺失则阻断验收。探测失败不能按“不适用”处理。
4. **分批并执行。** 仅合并资源身份、角色有效配置、契约和隔离条件兼容的普通任务，保留全部来源。对每次控制动作再次校验所有权与目标身份。已有挂载用例缺少能力时，计划给出可选的 Managed 入口，不自动接管挂载或启动故障操作。
5. **对账。** 每个目标都要能追到用例实例、挂载世代、断言、观测证据和回收结果。组件能力、运行前提、产品行为分别报告，保留失败复测所需的环境与参数摘要。

## 4. 生命周期和缓存状态

**缓存模式决定启动参数，测试动作决定复用边界，数据状态决定准备与取证步骤。** 同一个本地写回 Profile 可以先跑普通覆盖写，也可以在另一个独立 Session 中验证重放。

| 场景 | 批次与调度策略 | 退出条件 |
|---|---|---|
| 普通命名空间与 I/O | 同一兼容批次共享挂载。每例单独的 Helper、文件句柄与实例目录。已审查的用例可并行 | 句柄关闭，清理成功，客户端健康 |
| 命中率、读路径、stage 计数器 | 独占涉及的观测资源和时间窗口。无须为每次读都重挂 | 预热或冷态已证明，计数器静默基线、变化量和进程身份可归因 |
| 正常重挂 | [RunAlone](../internal/runner/concurrency_policy.go) 排空并发任务，允许在同一健康 Session 内替换客户端 | 完成重挂及验证，刷新所有受影响角色和指标基线，后续任务使用新身份 |
| 写回重放、崩溃恢复、成员角色被移除 | 用 `fresh_client_session: true` 独立分批。故障场景额外独占故障影响范围 | 完成恢复与数据验证，回收本次资源。失败时不得把未知状态传给后续用例 |
| 纯缓存成员管理 | 零客户端，`isolated`、`scope: case`，按例创建和回收 | 成员关系、进程、目录及租约均已核对 |
| 客户端与专用缓存联测 | Managed + `isolated`、`scope: group`，现有实现每组一例。先准备文件系统和缓存，再启动客户端 | 按相反顺序清理。客户端退出未确认时保留缓存所有权和台账 |

**新 Session、重启进程、清空缓存是三个独立操作。** 新进程仍可能复用磁盘缓存，换挂载也不会自动清空远程缓存。按角色分别指定保留或更换目录。验证冷读时还要说明需要排除的内核页缓存、客户端数据缓存、元数据缓存或远程缓存。优先用唯一对象、受控私有目录和可验证的读取方式建立前提。共享主机不做全局清缓存。

### 正常重挂

以 [data.remount_persistence](../internal/cases/definitions/data/remount_persistence.yaml) 为例，在同一文件系统上准备两端受控挂载。写入、fsync、关闭，在原读端核验基线。排空 Helper 和未完成操作，保留本例目录及归属证据。停止并重新挂载两端，根据 PID 与启动标识、挂载身份、文件系统源和根确认替换，重新绑定 Helper。按该用例约定在新读端就绪后重新计时，于 10 秒边界读取原文件。只重开文件、只重启 Helper 或换用一个原有读端，各自可以验证别的语义，不能记为完成重挂。

### 缓存成员下线和恢复

[单端读取](../internal/cases/joint_cache.go)和[双端覆盖写](../internal/cases/joint_cache_dual.go)共用 [RunProcessFault](../internal/cachegroup/fault.go)。两个流程均在注入前登记恢复动作。准备期间核对所属会话、客户端所有权及缓存组绑定。

1. 核验本次会话创建的组名、进程、成员 ID、客户端实际绑定和初始状态。先登记恢复意图，再注入故障。
2. 分别验证进程退出、控制面成员离线及用例要求的解锁状态。查询失败不能解释为离线。业务操作前后均确认故障仍然有效。
3. 单端核对离线和恢复后的完整数据。双端先预热 v1，离线期间发布 v2，在当前契约的 10 秒边界重开读 v2。恢复后再核对 v2，禁止回退到 v1。
4. 超时、取消、部分注入或断言失败时，仍用独立超时恢复或安全回收。将资源恢复检查与成功路径的数据断言分开。恢复不确定则标记隔离、保留台账、禁止相关资源复用。保留原始失败结果。

[当前 CI 两个故障 Profile](../configs/ci/client-cache-integration.yaml#L72) 都只有一个成员。停掉它验证整组不可用期间的内容正确性。后续增加多成员场景时，先证明目标成员承载了被测对象或请求，再停止其中一个，观察剩余成员与后端的实际流量，最后核验成员重新加入后读不到旧值。计划离组、异常退出和整机故障分开验收。只有路径证据完整时才报告命中、降级路由或回源。

## 5. 开发与 CI 的执行入口

建议按测试目标维护公共 Case 选择，环境文件只提供资源。普通场景用现有分类、标签或一份公共 Suite，特殊组合保留显式名单。沿用 v2 run-file 串联不同环境，先不引入一组内同时控制借用客户端和自有客户端的混合模式。开发者缺少 Managed 资源时仍可运行 Attached 子集，明确展示未覆盖场景。

| 入口 | 推荐范围 | 验收 |
|---|---|---|
| 开发自测 | 已有单挂载 smoke，多个独立挂载增加跨端可见性。缓存专项按现场证据选入 | 给出实际通过项、跳过原因和未验证的测试目标。零项执行不能通过 |
| 开发复现 | 指定 Case、角色组合与种子。需要重挂时显式选择 Managed 环境 | 对照原失败的产品版本、配置、时序和断言。复现结果仅代表所选实例 |
| 常规集成 | 从 [regular.yaml](../configs/runs/regular.yaml) 起步，保留单端 11 种配置、双端基础组合与读端参数对照、缓存一致性 `cache-smoke`、一写两读 | 核对必测清单。常规回归已经含正常重挂，使用受控客户端 |
| 夜间矩阵 | [缓存一致性完整回归](../configs/runs/cache-consistency.yaml)、成员管理、重放与联合缓存专项。重点覆盖非对称角色，如无缓存写端配远程读端 | 每个必测组合有独立的 PASS 和完整证据。基线和高风险组合优先，避免把 11 个单端配置无差别扩成全部双端、三端组合 |
| 隔离故障 | fsync、fdatasync 崩溃恢复，单端缓存中断，双端离线覆盖写。未同步写和缺少上传完成证据的检查单列诊断 | 故障建立、业务断言、恢复、清理全部达标。禁止故障跨出本次分配的资源范围 |

[进程故障清单](../configs/runs/process-fault.yaml)串行组合 [recovery 的 fault](../configs/suites/managed/client/recovery.yaml) 和 [cache-integration 的 fault](../configs/suites/managed/distributed-cache/integration.yaml)。后者可以独立执行。实际环境要求与授权命令见[运行说明](../configs/runs/README.md)。

开发自测保留同一 Suite 同一用例至少一个配置可执行的口径。正式验收增加 `--strict-coverage`。显式列出的组合必须适用。对 `profiles: all`，静态缓存条件不匹配的探索组合可以排除。同一规则中的用例可通过 `required_profiles` 指定必须匹配的配置，例如远程写回要求 fill 开、关各一次。每个选中的任务必须通过。v2 Run 同时核对各批结果和实际执行批数。

| 观测 | 建议判定 |
|---|---|
| 可选组合已知不匹配 | `SKIP` 并写明角色、所需值与实际值 |
| 必测目标没有可选组合，或环境无法建立前提 | 计划报缺口或执行标记 `BLOCKED`，阻止整体验收 |
| 探测器、协议、恢复或清理失败 | 记录基础设施错误。资源安全不明时隔离 |
| 读取内容、元数据、缓存路径与契约明确冲突 | `FAIL`，保留首次违约证据 |
| 背景 I/O 干扰、重放积压未形成、缺少路径证据 | `INCONCLUSIVE`。诊断观察可为 `OBSERVED`，两者均不能计作必测通过 |

## 6. 落地顺序与验收标准

| 顺序 | 改动 | 必须通过的反例或回归 |
|---|---|---|
| P0 | 修复 Attached 三端能力判断，校准停止、重启、Helper 交接的声明。为双端写回补硬前提 | 三端 Attached 不能选入需要重启读端的用例，且执行前没有业务写入。无写回配置不能承担写回恢复。借用组不能取得成员控制权 |
| P0 | 统一故障恢复流程，按隔离池与目标身份做控制前检查。执行前检查运行级故障授权 | 注入部分成功、业务失败、取消和恢复失败均有台账。恢复不确定时阻断资源复用。隔离和授权必须同时满足 |
| P1 | 把现有单客户端路径约束扩展为按角色的缓存条件、组关系、重挂时目录策略与证据要求。逐步移除按 Case ID 分支 | 相同有效参数改名不影响匹配，同名 Profile 参数变化可检测。错误角色、错误缓存组、后缀不匹配和指标端点错绑不得算通过 |
| P1 | 引入按必测组合核对的 CI 清单，汇总分批报告，补全故障专项入口 | 同一 Case 在配置 A 通过、必测 B 缺能力时，开发报告展示部分覆盖，CI 失败。清单可定位缺失的配置和动作 |
| P2 | 以当前源码构建产物生成计划摘要和文档，增加多成员降级场景 | 计划与报告可追踪到同一构建及配置。多成员失效测试能证明目标参与、故障有效、存活路径和恢复后数据一致 |

## 7. 离线复核

为避免旧二进制内嵌的用例与当前源码不一致，请先从当前源码构建。以下命令使用 Go 1.24 或更高版本。

```bash
review_dir=$(mktemp -d)
runner="$review_dir/dingofs-test-runner"
go_bin=go
if [ -x .tools/go1.24.13/bin/go ]
then
  go_bin=.tools/go1.24.13/bin/go
fi
GOCACHE="$review_dir/build" GOMODCACHE="$review_dir/mod" \
  "$go_bin" build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner

# 已有挂载和动态客户端顺序执行的配置
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/16-tikv-regression.yaml

# 复用现有测试文件系统，单独规划同机双端子目录验证
"$runner" plan --dry-run --suite integration --case mount_subdir.bidirectional_visibility \
  --config configs/suites/managed/cluster-specific/16-tikv.yaml \
  --environment configs/environments/16-tikv.yaml

# 本地受控写端、共享组和独立缓存池的完整故障计划
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/process-fault.yaml \
  --environment examples/joint-cache/environment.yaml

# 客户端与隔离缓存组联合测试的双端中断计划
"$runner" plan --dry-run --suite fault --case cache.member_outage_overwrite_visibility \
  --config configs/suites/managed/distributed-cache/integration.yaml \
  --environment configs/environments/40-dingostore.yaml
```

构建时新的 Go 模块缓存需要下载依赖。四条 `plan --dry-run` 均不探测集群。已有单挂载可用 `--mount` 快速自测。该[入口](../internal/runner/run.go#L189)允许非 DingoFS 的 POSIX 自测，正式 DingoFS 验收建议用配置式 Attached 并指定 [expected_mount](../configs/environments/16-tikv.yaml)。同一物理环境的两种模式共用环境 ID 和有效的共享锁目录。环境锁能协调使用这把锁的 Runner，无法隔离外部用户或其他业务流量。

验证范围包括离线计划、临时目录、模拟控制器和本地 Helper。未在真实 DingoFS 集群执行重挂、成员停机或恢复。多成员故障后的具体路由、真实回源及远程 SSH 写端崩溃控制仍待独立验证或实现。
