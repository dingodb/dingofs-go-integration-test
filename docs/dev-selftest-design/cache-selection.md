# DingoFS 开发自测如何按缓存模式选测

评审日期 2026-12-17。以下实测基于当前工作区源码构建的 Runner，使用离线计划。建议部分尚未实现。

## 一、先定义开发要证明什么

开发应能从两个方向进入同一个计划。手里有一对挂载时，查看能验证哪些行为、哪些结果不能证明缓存路径。手里有一处改动时，查看必须构建哪些挂载组合、当前环境缺什么、最少需要启动几次客户端。最终按目标验收，单独统计实际执行的场景。

例如修改本地读缓存失效逻辑。建议将以下三项设为这个目标的必测项。

| 要证明的行为 | 需要的组合 | 用例 | 通过依据 |
|---|---|---|---|
| 基础覆盖写正确 | 单端无数据读缓存 | data.overwrite | 读回新内容，对照基础数据路径 |
| 缓存确实参与读取 | 单端本地读缓存 | cache.local_disk_read | 内容正确且有本地缓存加载证据 |
| 远端覆盖后旧内容不可见 | 双端本地读缓存 | cache.refresh_local_overwrite | 读端先缓存旧版本，写端覆盖后读端得到新版本，核对路径证据 |

若改动还涉及删除重建，加入 cache.refresh_local_recreate。若修改写回路径，另选写回后缀命中的场景和刷新边界。若修改缓存服务，要求本次提交的 cache 二进制实际运行并参与断言。借用共享组的通过结果只能证明与该组联通的行为。开发仍可单点复现一次失败，但报告应保留完整目标的缺口。

## 二、将四类信息分别维护

| 层次 | 维护什么 | 项目落点 |
|---|---|---|
| 行为与约束 | Case ID、断言、角色、缓存路径、观测及控制能力 | [ExecutionRequirements](../../internal/cases/execution.go)、[适用性检查](../../internal/applicability/cache_read_profile.go) |
| 挂载配方 | 每个角色的生效参数、角色关系、共享或隔离资源、可组合用例 | [客户端参数及组合](../../configs/profiles/README.md)、[Suite](../../configs/suites/managed/client/cache.yaml) |
| 环境事实 | 可启动的主机和程序、已有挂载、组绑定、池、端口、身份和权限 | [环境配置](../../configs/environments/README.md)、[模式读取](../../internal/config/dev_modes.go) |
| 自测意图 | 模块归属、改动目标、必测和可选场景、构建要求、预算 | 复用[模块](../../configs/modules.yaml)和[现有路由](../../internal/testscope/catalog.go)，补充目标定义 |

挂载管理方式与缓存策略分开表达。Attached 借用已有挂载，Managed 可按配方启动客户端。两者都要分别描述每个角色的本地读缓存、stage、写回及后缀、远程组、填充策略。元数据 FUSE/VFS 缓存独立描述。关闭数据缓存仍可能有内核页缓存和元数据缓存。双端要明确读写方向、是否同卷、是否共享同一缓存组，按用例区分同机与跨机。

## 三、当前已配置的模式到用例映射

在 40-dingostore 上逐项预览 managed/client/cache.yaml 的 integration。下表每行均另含 fs.smoke 和 data.overwrite。表内省略组合名前缀 `single.` 和专项用例名前缀 `cache.`。这是此套件的覆盖范围，其他套件可提供更多场景。

| 单端组合 | 缓存专项 |
|---|---|
| no-cache.stage-on | no_cache_read |
| local-read.stage-on | local_disk_read |
| local-writeback.all-suffixes | local_disk_writeback_read |
| local-stage-shared-remote.fill-on-read | local_stage_remote_fill_false_cto_read |
| local-stage-shared-remote.fill-on-write | local_stage_remote_fill_true_cto_read |
| local-stage-shared-remote.writeback-fill-off | local_stage_remote_fill_false_writeback_read |
| local-stage-shared-remote.writeback-fill-on | local_stage_remote_fill_true_writeback_read |
| shared-remote.fill-on-read | remote_read_fill_false |
| shared-remote.fill-on-write | remote_read |
| shared-remote.writeback-fill-off | remote_writeback_read |
| shared-remote.writeback-fill-on | remote_writeback_read |

同一文件的 cache-refresh 为双端提供四组验证。以下省略用例前缀 `cache.refresh_`。

| 双端组合 | 专项 |
|---|---|
| dual.local-read.stage-on | local_overwrite、local_recreate |
| dual.local-writeback.all-suffixes | writeback_shorten、writeback_replace |
| dual.shared-remote.fill-on-write | remote_shorten、remote_replace |
| dual.layered-cache | layered_recreate、layered_replace |

共享组与自建隔离组还要区分资源所有权。成员停止、故障和专用磁盘操作必须匹配相应受控资源及授权。普通缓存命中无权推导出成员控制权限。

## 四、现状评估

| 已验证的入口或代码 | 结果与影响 |
|---|---|
| [模块选测](../../internal/cli/modules.go) | 40 Managed 选 client-cache 得 3 个单端场景，4 个双端刷新用例未列入日常样本。单点选 cache.refresh_local_overwrite 能生成双端计划。模块通过不能代表覆盖失效逻辑 |
| 同模块加 --require-all | 因上述 4 项而阻断。该检查按 Case 查路由缺口，同一个 Case 少跑一种模式仍需按场景核对 |
| 40 Managed 单选 data.overwrite | 1 个 Case 展开成 11 个场景，初始挂载 11 次。现有 Suite 入口能按 Profile 缩小范围，开发需要先知道配置和套件 |
| [已有挂载选择](../../internal/cli/attached.go) | 16 Attached 选 consistency 得 17 个场景。单挂载点选 cache.local_disk_read 被拒绝。当前以挂载数和已发布的 Attached 套件为入口，不能据此推断缓存已生效 |
| 40 与 16 Managed 选 distributed-cache | 40 得 6 个场景。16 的计划引用 lifecycle-tests，环境 joint 声明 remote-only-test，另缺 shared 绑定。应先确认池用途和权限，再调整绑定。不能凭同为单成员自动替换 |
| [能力匹配](../../internal/applicability/match.go)与[配置加载](../../internal/config/load.go) | 已有角色、控制能力、缓存参数和同组检查。离线按配置判断，在线仍要验证挂载及指标 |
| 工作区入口 | 首次预览时 ./devtest 调用的已有二进制查找 configs/devtest/attached-dual.yaml。当前源码引用 configs/suites/attached/filesystem.yaml，临时构建和随后复查的 ./devtest 均预览成功 |

## 五、建议的计划生成与验收规则

1. 将目标展开为必测和可选场景。以用例、各角色有效参数、拓扑、资源关系及断言方式区分场景。相同场景合并并保留所有目标来源。显式点选默认必测，抽样只能压缩可选项。
2. 从正式 Suite 枚举已评审配对，复用现有匹配逻辑。分别记录未发布配对、参数不适用、缺资源、待探测、缺授权、未抽样。一个候选组合不适用时可继续查其他组合，不能悄悄改变必测模式。
3. Attached 先取已发布路由，再只读核验挂载身份、卷、角色、可获取的生效参数和指标归属。信息未知时只允许不依赖该信息的断言。路径依赖项待核验，只有已实现可靠探针的用例可转为可执行。禁止为匹配模式改挂载。Managed 按最终参数重新匹配，确认资源绑定与构建身份。
4. 优先满足必测，再按预算挑可选项。相同配方及隔离条件下复用挂载，观测窗口互斥，冷缓存场景单独准备。输出预计启动数、缺口、原因和可替代环境。只推荐替代环境，切换由开发显式指定。
5. 在线预检后冻结计划。必测缺失时严格执行应阻断，允许局部调试时明确标为覆盖不完整。运行中指标缺失或断言失败不得转为不适用。报告分别展示目标必测总数、已验证通过数、失败数、阻断数和可选项。诊断结果不能抵扣断言。

**验收示例**　第一节目标在可管理单端且缺第二角色时，预览应显示 2/3 可安排及缺少 client2。即使两项都通过，目标仍为未完成。具备双端时三项均须通过，缓存证据缺失也不能判通过。仅有两个未知参数的已有挂载时，可以另跑通用可见性，但不能抵扣本地缓存刷新。

## 六、实施顺序

- P0 统一构建入口和计划结果。让 cases、plan、run 共用逐场景决策，输出候选配方、判定阶段、原因和修复建议。用 16 和 40 的差异做离线测试，区分池名称不匹配与缺共享组。
- P1 在模块上增加少量命名目标，先做本地读缓存失效、远程填充、写回恢复。目标引用现有 Case 和 Profile，不复制启动参数。支持开发入口按组合收窄，增加按必测场景验收的独立规则，保留 --require-all 现有含义。
- P2 接入已有挂载只读探测，按角色验证配置及指标来源。增加未知模式、错卷、同组不符、构建未使用、参数覆盖后失配和运行中证据丢失的反例。由同一计划数据生成模式与用例对照表。

## 复现当前行为

在项目根目录使用当前源码，以下命令仅做离线预览。

```bash
runner=$(mktemp -d)/runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
"$runner" devtest plan --target 16-tikv --attached --module consistency --summary
"$runner" devtest plan --target 40-dingostore --managed --module client-cache --summary
"$runner" devtest plan --target 40-dingostore --managed --case cache.refresh_local_overwrite --summary
"$runner" plan --environment configs/environments/40-dingostore.yaml \
  --config configs/suites/managed/client/cache.yaml --suite integration \
  --environment-profile single.local-read.stage-on --summary
# 以下预期因当前资源绑定缺口而阻断
"$runner" devtest plan --target 16-tikv --managed --module distributed-cache --summary
```
