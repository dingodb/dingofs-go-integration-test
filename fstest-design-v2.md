# Go 分布式文件系统测试框架 V2：精简架构与完整设计

日期：2026-09-22  
状态：优化后的设计提案，尚未实现或在集群验证。  
版本：V2，独立设计文档。原 [V1 分析与设计](fstest-design-analysis.md) 和 [V1 实现方案](fstest-implementation-plan.md) 保持不变，仅作历史参考。

本版采用精简 Go Runner 与类型明确的场景 API，汇总原始需求、缓存配置、生命周期、并发效率和参考项目优点。此前讨论中的完整通用执行框架作为演进参考，不再作为 V2 首版建设清单。本文可以独立阅读；实施 V2 时以本文范围和依赖为准，不直接套用 V1 中 Flow/Node、效果编译器和复杂环境池任务。文中的命令和接口均为拟议设计。

## 1. 目标与设计取舍

面向开发自测和测试回归，覆盖文件系统功能、元数据与数据一致性、分布式缓存及故障恢复。开发可以接入已有挂载点或 MDS；自动化可以管理 client/cache 配置和生命周期。默认使用已有文件系统，不要求用户配置整套部署信息。

本次优化保留需求，缩减实现机制：

| 保留 | 首版简化 | 有条件后置 |
| --- | --- | --- |
| Attached/Managed 与资源所有权 | 场景直接写 Go 函数，不建立流程解释器 | 通用操作效果分析与资源依赖图 |
| 同场景跨 client/cache 配置复用 | 一次运行内按配置组准备、执行和回收 | 跨运行环境池、自动缓存淘汰 |
| 数据模型、明确语义、缓存路径证据 | 普通校验函数，不要求所有断言注册/序列化 | 完整历史模型与超大规模清单 |
| 有界并行、失败恢复和可追溯结果 | 框架集中维护几类调度策略 | 多 Runner 分布式租约、精细预算 |
| 单二进制 CLI 和小型 Go API | 内部实现不承诺全部成为公共 API | Web 平台、复杂 Suite 继承和豁免引擎 |

减少代码层次不意味着省略数据校验、真实配置、资源身份和必要恢复。是否引入新抽象，应由场景重复、维护困难或实测瓶颈推动。

### 1.1 全局约束

以下约束也适用于实现方案：

- 首版运行平台为 Linux，CLI 与小型 Go API 共用执行内核。
- 默认使用已有文件系统，不自动创建文件系统，不要求对象存储密钥。
- 场景不填写物理资源标识、锁模式或调度并发数。
- Attached 资源不因普通测试被卸载、重启、改配置或全局清理缓存。
- 场景使用普通 Go 函数和类型明确的测试 API，不建设 Flow/Node 解释器。
- 资源协调覆盖环境准备、用例执行、恢复和回收全过程。
- 实际配置、语义契约、必要断言和覆盖证据必须进入报告。
- 失败、不支持、环境错误、无法判定不得伪装成通过。
- 预期模型、执行记录与报告保存到被测文件系统之外。
- 本轮仅优化文档，不创建 Go 项目，不操作真实集群。

### 1.2 “最优”的衡量方法

暂不宣称全局最优。先以首次可用时间、增加场景所需修改量、同配置组准备次数、总执行时间及已知错误检出能力衡量。只有在同场景、同配置、同校验强度下比较效率，才有意义。

## 2. 调研依据与借鉴

以下结论来自本地源码及文档阅读，并非本轮真实测试结果。

| 来源 | 值得保留的内容 | 调整 |
| --- | --- | --- |
| [原 ClientTestExecutor](../auto/dingofs-integration-test/src/client_test/executor.py) | 丰富功能、缓存和故障场景 | 迁移意图与断言，不逐行移植执行器 |
| [原 EnvironmentConfig](../auto/dingofs-integration-test/src/config/models.py) | 目标配置和环境关系 | 按接入方式加载，普通挂载点不依赖整套配置 |
| [历史模型](../auto/dingofs-integration-test/src/client_test/history/model.py)与[确定性数据](../auto/dingofs-integration-test/src/client_test/history/payload.py) | 独立预期、版本校验、unknown 修改结果 | 数据模型首版采用，历史搜索后续按风险增加 |
| [缓存模式用例](../auto/dingofs-integration-test/testcases/client_test_cases/verify_client/cache/mode) | 多种 client/cache 组合 | 提取 Profile，与共享 Go 场景组合 |
| [新项目 scenarios.yaml](../dingofs-new-autotest/config/scenarios.yaml) | 多个配置组合引用共享用例 | 对外保留简单配置组与用例选择，不强制学习 Recipe/Suite/Matrix 多层模型 |
| [Action/Verifier](../dingofs-new-autotest/framework/case/registry.py) | 行为与判断分开 | 采用类型明确的方法与普通校验函数，不建设第二套注册语言 |
| [base conf 设计](../dingofs-new-autotest/docs/superpowers/specs/2026-05-26-remote-cache-base-conf-design.md) | 原配置副本、运行覆盖、来源记录 | 显式来源，区分生成值与真正生效值 |
| [阶段化流水线](../dingofs-new-autotest/tools/run_suite_with_report.py) | 预检、执行、健康、报告 | 首版合并为少量顶层阶段，阶段内部保留诊断 |
| [恢复设计](../dingofs-new-autotest/docs/superpowers/specs/2026-05-22-dingofs-cache-integration-framework-design.zh.md) | 只恢复本次改变的状态 | 按身份和变更日志实现，不假定参考代码已完整实现 |

不能直接沿用的部分：

1. [参考调度逻辑](../dingofs-new-autotest/framework/case/executor.py) 使用用例内的 `parallel_safe`；新方案策略集中维护，用例只声明角色与语义前提。
2. [真实运行入口](../dingofs-new-autotest/tools/run_matrix.py) 逐 case 调用含挂载/卸载的 runner；新方案真正按配置组复用环境。
3. [健康检查](../dingofs-new-autotest/framework/health/checks.py) 把进程仍运行和挂载仍存在视为 dirty；这只适用于部分回收后检查，不适用于 Attached。
4. [配置覆盖器](../dingofs-new-autotest/framework/config/conf_overlay.py) 的逐行替换不作为通用配置解析方案，需按实际配置格式解析。
5. [缓存校验器](../dingofs-new-autotest/framework/verifiers/cache_verifiers.py) 的缺失默认零与指标增长不能替代身份、重置和归因判断。
6. [concurrent_flush seed](../dingofs-new-autotest/testcases/shared_fs_semantics/concurrent_flush.yaml) 当前只是写后读，不计作已实现并发 flush。

本地 [DingoFS MDSClient](../dingofs/src/client/vfs/metasystem/mds/mds_client.h) 涉及挂载登记、心跳和文件会话，[RPC](../dingofs/src/client/vfs/metasystem/mds/rpc.h) 使用 BRPC。Go MDS 接入必须核对目标版本与协议，不能直接假设支持 gRPC。原测试仓库的 [WorkerManager](../auto/dingofs-integration-test/src/metadata_consistency_test/worker_manager.py) 有 Go Worker 编排，但本次未在该仓库找到对应 Go 实现，不视为可直接复用的执行内核。

## 3. 用户入口与配置负担

### 3.1 开发接入

```bash
# 一个已有挂载点：功能与确定性数据 smoke
fstest run --mount /mnt/myfs

# 两个独立客户端：按明确契约运行可见性场景
fstest run --mount /mnt/a --mount /mnt/b --suite consistency --contract close-to-open

# 只查看可运行场景与缺失条件
fstest plan --mount /mnt/myfs --suite cache

# 独立 MDS 模式，属于独立验收路线
fstest run --driver dingofs --mds 127.0.0.1:6700 --fs devfs --suite mds
```

Attached 只必需挂载路径。多客户端测试需确认文件系统相同、客户端独立；路径不同不自动满足条件。配置探测失败保留 unknown，不把用户声明写成 observed。选择某一致性契约表示本次验证该保证，不能在失败后自动换成较弱契约。

MDS-only 不要求挂载点，但需要文件系统身份和适配器实际支持的 API；不覆盖文件数据或缓存读路径。不能从多个候选文件系统中任取一个。

### 3.2 自动化接入

对外只有三类信息：环境、配置组、用例选择。单挂载点命令自动生成默认组。

```yaml
version: 1
environment:
  mode: managed
  driver: dingofs
  mds: [127.0.0.1:6700]
  filesystem: devfs
  client_binary: /opt/dingofs/dingo-client
  cache:
    mode: borrowed
    group: test-cache
groups:
  - name: remote-visibility
    clients:
      writer: remote-cache
      reader: remote-cache
    cases: [data.overwrite_visibility, data.truncate_visibility]
    contract: close-to-open
run:
  jobs: 2
```

client/cache Profile 是内部预设或同文件中的可选定义，普通用户无需逐项填写 flags。需要 owned 缓存时才增加 cache 二进制、节点和 CacheProfile。首版先支持同机独立客户端与现有远程缓存服务；多主机 Worker 独立扩展。

`--suite` 是内置场景集合，`--case` 是筛选，配置组明确列出要跑的场景。首版不支持 Suite 递归 include、任意表达式或步骤 YAML。内部即使使用 Recipe 一词，也只是分组记录，不成为另一套用户配置语言。

默认 smoke 使用小数据和有界并发。文件数、字节数、执行期限由具体用例档位给出；框架有总量上限。上限低于块/chunk 边界等场景的最小规模时拒绝，不缩减成失去意义的测试。

## 4. 精简架构

```mermaid
flowchart TD
    Entry[CLI / 小型 Go API] --> Runner[Runner: 选择、分组、执行与结果]
    Runner --> Env[环境管理: Attached / Managed]
    Runner --> Cases[普通 Go 场景函数]
    Cases --> API[类型明确的文件 / MDS / 缓存 API]
    API --> Target[本地受监督 I/O / 后续远端 Worker]
    Cases --> Check[预期模型与校验函数]
    Runner --> Report[JSON / JUnit / 诊断产物]
```

只有五个核心职责：环境管理、配置组合、场景执行、数据校验、结果报告。调度是 Runner 内部能力，不单独建设通用任务平台。

### 4.1 场景与校验

场景是 `func(context.Context, *CaseContext) error`，按需使用正常 Go 循环、并发和辅助函数。CaseContext 提供逻辑角色、专属数据根、typed Client/Cache/MDS API、断言记录和测试数据生成器。场景不解析物理节点和配置文件。

采集与判断分开：读取文件、获取指标是可观测 API 调用；纯校验函数比较采集结果与独立预期。无需将每个函数转换为字符串 operation 名或 JSON 参数树。序列化只发生在真正的进程/网络边界。

场景目录只声明稳定 ID、角色前提、所需语义能力及必要验证项。资源策略由 Runner/适配器维护的独立策略表决定，场景文件里没有锁模式和 `parallel_safe`。

### 4.2 运行记录与公共接口

一次实例记录场景版本、角色配置、目标身份、契约、负载、seed 与重复序号。对同一个实例选择不同调度并发不改变判定标准。

绝大多数实现留在 `internal`。首版仅公开 Run/Options/Report 等小型入口供开发在 `go test` 中调用内置套件；自定义场景先通过仓库内 Go 注册。待实际扩展需求稳定后，再决定哪些场景 API 对外公开，不提前冻结所有类型。

### 4.3 进程隔离边界

场景控制逻辑是普通 Go。可能卡在挂载点内核 I/O 的工作由同版本二进制启动的受监督 I/O helper 执行；每实例复用长驻 helper，避免每次 syscall 启进程。高频循环可以作为少数明确的批量工作任务执行，不建设任意流程解释器。

Go API 可从 PATH 找到同版本 `fstest` helper，也可显式传入二进制路径；版本不符启动前拒绝。helper 失联后的修改结果保持 unknown，不能直接重试。不可终止的内核 I/O 标记为残留并隔离环境。

## 5. 配置 Profile 与运行时真实性

ClientProfile 与 CacheProfile 分开：前者配置本地 cache/stage、远程接入、fill、writeback 和内核/VFS 行为，后者配置 cache daemon 的容量、淘汰、服务和传输参数。

首版使用少量经目标版本验证的预设：无用户态数据缓存、本地缓存、远程缓存，以及至少一组不同读写端配置。其他合法配置逐步加入显式列表，不先建设自动两两组合算法。缓存故障和 writeback 持久性仍保留在后续目标中。

必须避免以下等同关系：

- `enable_cache=false` 不必然意味着所有本地 blockcache load 为零。
- `fill_group_cache=false` 不意味着禁止远程读取。
- `writeback=false` 不能单独定义所有操作的 CTO 契约。
- 无用户态数据缓存不意味着内核 page cache 被关闭。

Managed 配置合成规则：

1. 可选 base conf 来源显式指定为 local 或 remote；未配置时只使用已验证驱动默认值。
2. 普通参数按 base < Profile < 显式覆盖合成；身份、端口和专属路径属于受控运行参数。
3. 按真实格式解析，拒绝冲突别名、歧义重复键、未知覆盖参数，不修改原配置。
4. 区分 requested、rendered、observed，记录配置摘要、来源、argv 与目标版本；observed 未知时不能伪装为验证完成。
5. 缓存/指标端点根据最终参数解析并核对进程身份，敏感值脱敏。
6. borrowed 缓存只观测和匹配，不为满足 Profile 修改它。

配置组按完整 client/cache 配置、版本、文件系统和所有权分组。首版只在单次运行内复用，不建立跨运行缓存池。

## 6. 生命周期与资源边界

### 6.1 两种接入方式

| 项目 | Attached | Managed |
| --- | --- | --- |
| 客户端 | 用户已有 | 框架按配置启动挂载 |
| 缓存 | 借用并按需观测 | 可借用，也可创建专用成员/组 |
| 数据目录 | 创建本次专属子目录 | 同样按实例隔离 |
| 结束 | 清理本次数据，保留用户客户端 | 只回收本次 owned 资源 |
| 配置变更 | 普通运行禁止 | 通过下一配置组重新创建环境 |

所有权逐资源记录。Managed 客户端使用的 borrowed 缓存仍不得停止。默认不自动部署 MDS 或创建文件系统。

### 6.2 先保留环境范围，再准备

```text
本地校验和只读探测
 -> 保留目标环境/端口/路径范围
 -> 准备缓存与客户端，登记所有权
 -> 验证配置、身份、挂载和成员
 -> 同配置组执行多个实例
 -> 恢复本次变更、检查健康
 -> 回收 owned 资源、验证回收
 -> 释放环境保留、汇总结果
```

互斥从准备阶段开始，到回收确认后结束；不能只锁住用例正文。新资源的逻辑身份和拟用端口在准备前保留，启动后核对实际身份。首版通过单个 Runner 内的环境保留表实现；CI 为多个 Runner 分配独立环境。

准备失败时逆序回滚已登记 owned 资源。准备、执行、清理均可取消；取消不跳过必要恢复。残留进程以主机、PID、启动身份和运行 ID 核实，不用模糊进程名清理。

### 6.3 实例数据与健康检查

实例目录为 `<mount>/.fstest/<run-id>/<instance-id>`，同一跨客户端实例访问同一子树。校验路径边界、符号链接和挂载身份，避免挂载消失后误写宿主目录。

数据、缓存热度和服务状态分别管理。新文件只用于“冷对象首次读取”，不替代驱逐测试；失败默认保留数据证据，但仍恢复故障并回收 owned 进程。stage 可能含唯一待上传数据，禁止为了冷缓存直接删除。

健康检查按阶段和所有权生成预期：Attached 结束仍应挂载；Managed 执行期间应 ready，回收后本次 owned 进程与挂载应不存在。只恢复本次修改且身份仍匹配的状态。外部变化不强制覆盖，恢复失败阻止该环境后续运行。

## 7. 并发方案：少量规则而非自动分析任意代码

首版承认无法静态推导任意 Go 函数的全部副作用。采用框架集中维护、经过测试的执行策略目录：

| 策略 | 适用行为 | 执行方式 |
| --- | --- | --- |
| NamespaceOnly | 已审核的普通文件与确定性数据场景 | 独立目录下可在组内并行 |
| ObserveExclusive | 聚合指标、容量和缓存状态相关场景 | 独占对应测试环境，允许无关环境继续 |
| LifecycleExclusive | 重挂、重启、配置变更和故障 | 专用环境独占，故障域全部纳入隔离 |
| Unknown | 新注册或尚未审核影响的场景 | 默认独占已声明的完整目标环境；范围不明的控制操作拒绝 |

策略由 Runner/驱动团队维护在独立文件中，并绑定场景版本。场景新增能力或修改行为必须复核策略；CI 检查 catalog 与策略条目的版本匹配。这里存在少量显式维护成本，但不需要用例作者填写资源锁，也不需要通用效果编译器。

CaseContext 按已选策略暴露允许的接口：NamespaceOnly 不能调用重启、清理缓存和全局观测。未知自定义场景不得绕过 Context 操作外部资源；内部代码审核与 API 限制共同保证约束，不声称这是隔离任意恶意 Go 代码的沙箱。

组间是否独立由已知客户端、缓存组、MDS 故障域判断。首版只对明确、有限的目标身份做相交判定，不实现通用依赖图。普通访问登记共享服务使用，破坏性操作要求相同范围独占；身份不明时串行或拒绝控制操作。Runner 的锁不能排除用户业务流量，缓存证据仍需独立判断归因。

并发上限只有三类：活跃配置组、同时执行实例、每节点 I/O 并发。测试数据总量另做运行限额。场景内部 actor 并发也计入节点限制；对固定压力负载，应等待资源或拒绝，不能隐式降负载。

开始可保守串行配置组，组内开放审核后的 NamespaceOnly 并行；身份和预算验证充分后开放独立组并行。跨运行环境池、细粒度多资源公平调度、多 Runner 租约均不是首版前提。

## 8. 测试内容与可信判定

### 8.1 功能、数据和元数据

功能覆盖 create/read/write、目录、rename、链接、权限、xattr 与错误码，按目标能力选择。数据由 seed、文件标识、generation 和 offset 生成，独立区间模型按真实成功写入长度更新，检查覆盖、短写、截断、稀疏零区及跨块边界。

元数据模型维护路径和逻辑对象、链接关系；跨端 inode 可比性与时间精度由驱动契约确定。停止写入后建立屏障，再做完整目录清单比对。并发 readdir 不假定是瞬时快照。首版使用有界数据集；超大规模清单分片后置。

### 8.2 一致性与持久性

单客户端完成操作后的确定性验证、立即可见、close-to-open、限时收敛分别判定。立即可见失败不能通过不断 reopen/retry 变为通过；收敛场景记录初次观察、错误内容与收敛时间，不只保留最后结果。

持久性需要明确确认边界与故障模型。close、fsync、fdatasync 和父目录 fsync 不能互换；客户端退出、缓存丢失与存储节点故障是不同保证。writeback 不自动放宽内容正确性。

历史线性化检查后续只用于明确原子性的操作，可复用 [Porcupine](https://github.com/anishathalye/porcupine)。记录调用、返回和屏障，不能按不同机器墙钟排序假装获得精确全局顺序。跨路径 rename/hardlink 不按单路径错误拆分；结果未知保留可能状态，检查超时不判通过。

### 8.3 缓存专项首版就进入闭环

缓存基本路径与失效测试不依赖 MDS 直接 RPC，也不依赖历史搜索。先完成：

- 无用户态数据缓存基线、远程缓存填充与读路径证据。
- 同场景在不同 client Profile 下执行，至少包含一个异配置 writer/reader 组合。
- 预热 v1 后 overwrite/truncate 发布 v2，按契约检查版本、长度和内容。
- 数据 PASS 与缓存路径结论分别记录，缺少必要路径证据时整体不能 PASS。

读取、填充与回源证据按 client、本地缓存、cache server、对象后端分层。客户端 object_get 为零不能证明服务器没有回源；整体 used_bytes 增长不等于某请求命中。指标缺失、计数器重置、采样过期和外部流量污染不能当成正常增量。

请求级证据允许更高并发；只有聚合计数时采用环境独占，并检查外部干扰。纯日志或目录摘要不能替代必要证据。保留真实内核缓存策略的端到端场景，路径专项明确需要绕过的层。

容量/淘汰、两级路径切换、跨缓存组、旧成员重加入、writeback 故障恢复属于后续扩展；仍复用现有场景函数和环境管理。

## 9. 结果、覆盖与报告

状态保持 PASS、FAIL、SKIP、ERROR、INCONCLUSIVE。必要检查集合由场景契约/内置目录确定，执行器核对完成情况，不能由未运行的循环自己报告“没有失败”。

统一 PASS 条件：

1. 必要断言全部完成且通过。
2. 本场景要求的工作量达到最低值。
3. 无缺失的必要执行证据或未解释的执行错误。

不再使用全局 `Verified > 0` 门槛。权限拒绝场景可通过验证预期 errno 而无需读文件；数据场景需要实际字节/区间校验量，目录场景需要对象/清单覆盖量，生命周期场景需要控制效果与恢复证据。空测试集或必要断言未执行不成功。

默认产物为终端摘要、JSON、JUnit、配置证据和阶段记录；独立 HTML 与 Allure 在后续增加。报告分开保留原始断言失败、环境错误和清理错误，已知 issue 仅标注，不默认豁免。退出码为 0 全部必需通过、1 断言失败、2 环境/执行错误、3 覆盖不足/必要验证无法判定、130 取消；混合错误优先 2 > 1 > 3 > 0，详情不丢失。

顶层阶段收敛为 validate、prepare、execute、finalize、report。precheck、reserve、ready、restore、release 和健康检查作为阶段内事件记录，不需要各自实现可扩展流水线模块。失败和取消后仍尽力持久化产物。

后续提供离线 summarize/report，不重新访问目标或执行用例。预期模型、日志和产物位于被测文件系统之外，秘密脱敏。seed 可重建负载，不能承诺重现相同内核竞态。

## 10. MDS 与多机独立演进

MDS 路线从初期并行推进：核对实际协议与版本，验证 GetFsInfo、mkdir/create、lookup/getattr、分页和删除闭环。若 Go 直接传输不兼容，采用明确标记的进程桥接并记录附加依赖；不能只执行健康检查就称为 MDS 功能测试。

MDS-only 可复用结果、配置和报告，但不依赖客户端挂载、缓存矩阵或历史模型。基础挂载点/缓存交付不等待它；MDS 子目标未验证前，不能称完整原始需求已经全部完成。

多机增加同版本 Worker，经 SSH stdio 传递需要的明确任务/命令和结果。协议限定 run/instance/actor 身份、版本、序号、超时与句柄归属；不发送 Go 闭包，也不重新引入通用场景 AST。数据在工作节点生成和校验，不经控制机传输整个文件。

跨客户端并发场景由控制端组织屏障和阶段，Worker 执行具体工作。断线不重发可能已生效的修改任务；缺失必要结果是 ERROR，单个修改结果可标为 unknown。缓存基础测试可先在同机不同客户端完成，多机验证另设门槛。

## 11. 交付范围和演进触发条件

| 交付 | 必需内容 | 不作为前置条件 |
| --- | --- | --- |
| R0 挂载点闭环 | Attached、普通 Go 场景、数据模型、子进程监督、JSON/JUnit | Managed、MDS、远端 Worker |
| R1 配置与缓存闭环 | Managed、client/cache Profile、配置组复用、简单并发、基础缓存证据 | 历史搜索、多机调度、复杂环境池 |
| MDS 独立交付 | 实际 API 闭环、版本兼容与错误语义 | R1 缓存套件和历史搜索 |
| R2 分布式与语义扩展 | 远端 Worker、更多配置、命名空间与历史模型 | 故障测试全量完成 |
| R3 故障与回归完善 | 专用故障、恢复、容量淘汰、旧节点重加入、迁移和报告增强 | 通用调度平台 |

首版验收以 R1 加 MDS 独立子目标为范围；R1 可先交付，但报告清楚标记 MDS 子目标进度。上述阶段不是允许删除后续需求，而是避免把所有能力放进同一条依赖链。

首个真实闭环必须证明：同一覆盖写场景可在 Attached 与 Managed 运行，至少两种 client 配置复用场景，同配置多个实例只挂载一次，能检出故意旧数据，缺缓存证据不会通过，Attached 环境保留，owned 资源回收。

| 后续机制 | 引入条件 |
| --- | --- |
| 更细资源策略 | 同覆盖实测表明保守串行占主要耗时，并有充分身份/影响证据 |
| 自动配置组合算法 | 显式组合维护成本确实过高，且已定义必测清单 |
| 跨运行环境池 | 重建环境长期占主耗时，并能可靠处理脏状态与外部变更 |
| 通用效果描述/流程表达 | 出现具体的跨语言场景或多方扩展需求；重新评估收益，不预先实现 |
| 多 Runner 协调服务 | CI 独占环境不能满足并发需要，且有真实多控制机调度需求 |
| 大规模历史和清单优化 | 有界数据集不足以覆盖目标故障，且已识别计算/存储瓶颈 |

## 12. 实施顺序、效率与迁移

优先完成从输入到可信报告的纵向闭环，再增加模式和规模。不先实现全部公共类型、流程树和通用调度器。

效率优化顺序：一次准备一组配置；独立目录场景有限并行；独立节点准备并行；用有截止时间的状态等待替换固定 sleep；根据实测再细分互斥范围。固定数据/实例集合比较串并行的准备次数、排队、执行、校验、恢复及总耗时，不能删除断言换取速度。

迁移从第一批功能和缓存场景就开始，记录旧 ID、新 ID、Profile、契约、断言及证据的映射。普通 setup/teardown 转移到环境层；被测重挂/重启留在场景。seed 用例不能按名称计入真实覆盖。legacy 可保留为外部过渡工具，不进入 Go 内核。

外部 fsx/fsstress/pjd-fstest/xfstests 按实际需求后续接入，需专用设备或挂载控制的工具不直接运行于普通 Attached 目标。

## 13. 风险与本版修正清单

| 风险或旧方案问题 | 本版处理 |
| --- | --- |
| Flow/Node 成为第二套语言 | Go 场景直接执行，不保留流程树实现任务 |
| 为自动资源分析付出过高成本 | 中央策略表、未知场景独占、Context 控制接口边界 |
| 锁只覆盖正文，准备和清理仍冲突 | 组级保留贯穿准备到回收，实例调度只在保留范围内进行 |
| 元数据 RPC 卡住缓存交付 | MDS 独立轨道，缓存测试不依赖其协议实现 |
| 基础缓存等待历史检查器 | 先做屏障与确定性读写，历史搜索按风险扩展 |
| 统一校验量门槛误伤负向用例 | 必要断言完整性 + 场景专属工作量 |
| 太早公开全部内部模块 | 仅公开小型入口，其余 internal |
| 配置组复用变成复杂环境池 | 只在单次运行内 prepare-once/release-once |
| 独占被误认为没有外部干扰 | 身份锁仅协调本 Runner，缓存归因另检查 |
| 简化后丢失故障与多机目标 | 明确后续交付与验收，不虚报首版覆盖 |

该设计以“少量配置即可用、同场景多模式、结果可信、生命周期可控”为首版标准。下面进一步定义代码组织、关键接口、首批覆盖、实施顺序和验收门槛。

## 14. 建议代码组织与接口

### 14.1 最小代码边界

以下是建议的新项目内部结构，本轮不创建目录或源代码。只有发生真实复杂度时再拆包，不要求首日建齐空文件。

```text
cmd/fstest/                  CLI、I/O helper、后续 Worker 入口
fstest.go                    小型 Run/Options/Report 对外门面
internal/runner/             选择、分组、中央策略、并发和取消
internal/environment/        Attached/Managed、目标保留、所有权、清理
internal/dingofs/            配置合成、缓存观测、MDS 适配
internal/executor/           受监督 I/O helper、后续 SSH 执行
internal/check/              数据生成、区间/元数据模型、纯校验函数
internal/cases/              普通 Go 场景函数与场景目录
internal/report/             结果、配置来源、阶段记录、JSON/JUnit
profiles/                    已验证的少量 client/cache 参数预设
tests/                       fake、契约测试、显式真实环境验收
docs/                        使用、版本兼容和覆盖映射
```

不设单独的通用 Operation/Verifier 注册系统、流程编译器或公开调度 SDK。Runner 的执行计划只是已经选定的实例列表及组级安排，不是可解释程序。

### 14.2 内部接口的目标形状

| 接口/函数 | 主要输入和输出 | 边界 |
| --- | --- | --- |
| `Run(ctx, Options) (Report, error)` | 挂载/配置、用例选择、并发、seed、产物路径 | CLI 与 Go API 共用；Report 保留测试结果，error 表示运行基础设施错误 |
| `Prepare(ctx, GroupSpec) (Session, error)` | 配置组、实际目标、已取得的环境保留凭据 | Provider 不自行绕过保留机制创建资源 |
| `Session.Close(ctx) error` | 本次资源日志 | 幂等恢复/回收 owned 资源，不处理用户无关资源 |
| `Case.Run(ctx, *CaseContext) error` | 逻辑角色、契约、数据模型、断言记录 | 普通 Go，正常返回不自动代表测试通过 |
| `Client.PublishFile(ctx, path, data, boundary) error` | 专属相对路径、确定性数据、发布边界 | 以目标实现完成写入/同步/关闭；unsupported 边界必须明确返回 |
| `Client.ReadFile(ctx, path) ([]byte, error)` | 专属相对路径 | 读取及句柄控制经受监督执行层，不把错误当空内容 |
| `CacheObserver.Snapshot(ctx, target) (Snapshot, error)` | 逻辑缓存目标和作用域 | 类型、epoch、时间和归因证据齐全 |
| `CheckContent(expected, actual) CheckResult` | 已有数据和独立预期 | 不进行 I/O，不自动重试 |
| `MetadataClient` | 具体 Lookup/Create/ReadDir/GetAttr 等 typed 方法 | 方法随已实现 API 增长，不提前提供万能 Call |
| `Controller.Restore(ctx, ChangeRecord) error` | 变更前状态、本次身份与实际变更 | 后续故障适配，恢复后还要健康验证 |

表中的类型是边界说明，不是需要一次性冻结的公共协议。第一批场景验证后再固定字段；公共 Run 门面不暴露内部策略表和物理资源锁。

单次执行的结果结构至少包含 instance ID、status、必要检查清单、每项实际结果、按类型统计的工作量、实际配置、证据引用与清理错误。错误分类需区分 expected errno（负向用例的正确结果）、行为违规、I/O/环境故障、协议错误和 unsupported 能力。

### 14.3 原生 Go 场景示例

下例展示代码形态，不代表已有可调用实现。Client 按逻辑角色解析，路径相对实例根；Payload 由 CaseContext 的 seed 与 file ID 确定；CheckContent 将结果记录到本次必要检查中。

```go
func overwriteVisibility(ctx context.Context, c *CaseContext) error {
    writer, err := c.Client("writer")
    if err != nil {
        return err
    }
    reader, err := c.Client("reader")
    if err != nil {
        return err
    }
    for generation := uint64(1); generation <= 2; generation++ {
        expected := c.Payload("object", generation, 4096)
        if err := writer.PublishFile(ctx, "object", expected, c.PublishBoundary()); err != nil {
            return err
        }
        actual, err := reader.ReadFile(ctx, "object")
        if err != nil {
            return err
        }
        c.CheckContent("generation", generation, expected, actual)
    }
    return nil
}
```

该示例只表达在已选择发布边界下的顺序可见性，不证明远程缓存命中。缓存专项在同一行为辅助函数周围增加预热与指标采集，并检查所需缓存状态真的成立。限时收敛应使用单独的 typed 等待 helper，保存全部违规证据；不能把上面的立即读取静默替换成重试。

场景目录根据参数登记必须完成的检查，例如两个 generation 都要有长度与内容检查。循环提前返回、只执行第一代或忘记调用校验，不得最终 PASS。并发场景通过正常 Go 并发及受控 actor API 构造，必要操作数、同步边界和覆盖量明确记录。

## 15. 首批用例与配置覆盖

首批场景以真实行为和验收证据定义，不以抽象框架完备度定义。

| 场景 | 同一实现可覆盖的接入 | 必要校验 | 并发初始策略 |
| --- | --- | --- | --- |
| 基础创建/读写/删除 | Attached、Managed | 独立生成内容、长度、存在性 | 审核后 NamespaceOnly |
| overwrite/truncate/sparse | Attached、Managed | 区间版本、大小、零区与实际成功字节 | 审核后 NamespaceOnly |
| rename/hardlink/unlink-open-fd | Attached、Managed | 路径、对象身份、链接关系、FD 行为 | 无外部影响时 NamespaceOnly |
| 权限/错误码 | 能提供必要身份的环境 | 正确 errno、失败操作未产生不允许的副作用 | 能力不足不伪造测试身份 |
| readdir/stat 清单 | Attached、Managed | 静止阶段无缺失/多出、属性符合契约 | 独立目录下可并行 |
| 跨客户端覆盖/截断可见性 | 同机独立客户端先实现 | 两客户端身份、发布边界、代际内容 | 内容验证可并行，路径专项独占 |
| 远程缓存填充/读取 | 有目标配置及观测能力 | 数据正确和可归因的缓存路径证据 | 聚合指标时 ObserveExclusive |
| MDS 基础命名空间 | MDS-only | API 返回、属性、分页和错误语义 | 独立测试子树，按服务能力选择 |

R1 至少验证无用户态数据缓存和远程缓存两种配置，另增加一个已确认合法的异配置 writer/reader 组合；原有本地缓存挂载也可 Attached 接入。更多 local-stage、fill/writeback、两级缓存组合进入后续显式列表。具体 flags 必须针对实际版本验证，不从预设名称推断路径。

元数据功能与缓存容量会互相影响的场景，使用独占策略或专用组，不能仅凭独立目录认定可并行。普通权限测试若当前身份没有所需能力则明确不适用，不能默认提权运行。

后续必须补齐的目标包括：两机及更多客户端、跨缓存组、不同文件系统同路径键隔离、容量/淘汰、预读与内核缓存失效、旧缓存成员重加入、客户端/MDS/cache 故障和 writeback 持久性。它们各自选择依赖，不建立一条所有功能必须经过的全局任务链。

## 16. 实施顺序与独立验收

| 工作包 | 实施内容 | 依赖 | 完成证据 |
| --- | --- | --- | --- |
| W01 | 可运行 CLI、Attached、一个真实读写场景、基础数据生成与 JSON | 无 | 一个挂载点可运行，故意损坏检出，原挂载保留 |
| W02 | 受监督 I/O、取消、必要检查完整性、JUnit 和专属目录清理 | W01 | 阻塞/失联不虚报通过，负向用例无需字节数也能正确通过 |
| W03 | 配置组和中央策略、全生命周期保留、实例并发上限 | W02 | 不冲突场景并行，准备/清理互斥，未知策略保守执行 |
| W04 | Managed、client/cache Profile、base/actual 证据、组内复用 | W03 | 同组多实例只准备一次，部分失败只回收 owned 资源 |
| W05 | 基础缓存路径和失效、异配置读写、首批迁移映射 | W04 | 至少两配置共用场景，缺失/污染指标不通过 |
| W06 | MDS 协议验证与最小命名空间 API | W01 的结果框架 | 独立 API 闭环、目标版本与错误语义记录 |
| W07 | R1 验收、使用指南与同覆盖效率对比 | W02-W05 | CLI/API 一致，结果可信，prepare 次数和耗时可解释 |
| W08 | SSH Worker 与多机屏障 | W02、W03 | 两机共享场景，断线/丢事件不重复修改、不虚报通过 |
| W09 | 更多元数据/数据契约、有限历史模型、离线历史检查 | W02；跨机子场景另依赖 W08 | 已知合法/非法/unknown 样本判断正确 |
| W10 | 容量/淘汰、旧节点重加入、故障及持久性 | W04、W05；按场景增加 W06/W08 | 故障生效、数据校验、恢复和隔离证据完整 |
| W11 | HTML/Allure、离线报告、外部工具及迁移扩展 | W02；各功能按需依赖对应包 | 不依赖网络重建报告，外部工具真实隔离，覆盖逐项对账 |

W06 在前期独立推进，其协议问题不阻塞 W05/W07。W05 不依赖 W08/W09；W09 的挂载点历史检查不依赖 MDS 直接 RPC。W11 中离线摘要可早于故障能力交付。工作包表示验收边界，实施时拆为小提交，不要求一次提交完成一个大模块。

R0 是 W01-W02；R1 是 W03-W05 加 W07；MDS 子目标以 W06 单独验收。完整需求进度分别报告这些目标及后续多机/故障覆盖，不能用 R1 通过代替全部目标完成。

每个工作包采用“先用反例证明测试能失败，再实现，再验收”。单元测试重点放在会造成假通过、误清理、结果丢失和并发互扰的行为，不为了接口包装数量增加无意义测试。

## 17. 验证与效率门槛

### 17.1 必测反例

- 两个挂载路径属于同一真实客户端，不能冒充跨客户端测试。
- client/cache Profile 声明与实际配置不同，不能记为已验证该配置。
- 两端都读到同一份错误数据，独立预期模型必须检出。
- 测试场景返回 nil，但必要检查或规定 generation 未执行，不能 PASS。
- 权限拒绝场景检查正确 errno，允许内容校验字节数为零。
- Worker/helper 结果缺失、写入已发出但响应丢失，必须保留错误与 unknown。
- 缓存指标缺失、重置、过期或受外部流量污染，路径不能 PASS。
- 配置组创建到一半失败，用户 borrowed 服务不被停止。
- 场景运行时请求回收共享环境，回收须等待或取消相关实例后有界完成。
- 准备/回收过程中被其他组申请同目标，保留机制必须阻止冲突。
- 未知场景调用生命周期接口，无授权时被拒绝，不能临时升级权限继续执行。
- 恢复失败、进程无法退出、外部状态已改变，环境不能重新进入可用状态。

### 17.2 验证层次

第一层使用 fake Client、Provider、Observer 和故意错误数据模型，检查判定与所有权。第二层使用本地临时目录验证基础行为，但不声称覆盖分布式一致性。第三层在指定隔离环境执行 Attached、Managed、真实缓存及独立 MDS 验收。第四层在后续完成多机和故障矩阵。

文档阶段不连接任何真实集群。实施阶段真实测试显式选择目标，普通单元测试不隐式访问远端。每次真实验收记录二进制/服务版本、实际配置、seed 和有效检查量。

### 17.3 效率验收

同一实例集合在串行与并行下比较：

```text
目标与配置摘要 | 场景集合 | seed 集合 | 必要检查集合
配置组数 | 准备次数 | 活跃组上限 | 实例上限 | 节点 I/O 上限
准备耗时 | 排队耗时 | 执行耗时 | 校验耗时 | 恢复/回收耗时 | 总耗时
完成断言数 | 校验字节/对象数 | 各状态数量 | 残留资源
```

必要门槛是同配置组 prepare-once、必要检查不减少、已知错误检出能力不下降、无新增清理残留。加速倍数根据实测报告，不提前承诺。若保守策略导致排队时间显著占比，再提交具体细化方案；不能先假设需要通用调度平台。

## 18. 产物与维护方式

```text
output/<run-id>/
  summary.json
  junit.xml
  phases.jsonl
  environment.json
  groups/<group-id>/
    config-provenance.json
    lifecycle.jsonl
    health-before.json
    health-after.json
  cases/<instance-id>/
    result.json
    checks.jsonl
    io-events.jsonl
    evidence/
```

配置证据和生命周期日志按组保存，实例只引用共享文件，避免每个用例重复复制大日志。失败时保存必要的前后指标、首个差异与相关日志窗口；配置缺失不把秘密全量写入报告来排查。

每新增场景，维护其行为函数、逻辑前提、必要检查和负向样本；中央策略默认 Unknown，审核版本与影响后才开放并行。每新增 Profile，验证合法性、真实参数与路径，并运行一组共享场景。每新增文件系统驱动，先实现已有接口确实需要的部分，其余能力明确不支持。

本版交付的是完整但分期落地的设计：基础实现保持简单，复杂场景有明确位置和验收边界。旧文档保持原样，后续细化实施任务时以本文为 V2 基准。
