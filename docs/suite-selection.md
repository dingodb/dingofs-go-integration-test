# 回归套件选择与覆盖边界

[按七类测试目标找 Suite](generated/suite-topics.html) · [跨缓存模式的功能回归](generated/cache-coverage.md) · [缓存命中、填充与失效专项](generated/suite-topics.html#cache)

先按目的选入口。运行已有回归范围用 Run，单独验证一个领域用 Suite，复测一个场景再加 `--case` 或 `--environment-profile`。`--run-type` 只决定报告分类和保留策略。

如果你正在添加用例，先查[套件职责与迁移评审](suite-responsibilities.md)。按主要断言区分通用读写、缓存命中、跨端可见性和恢复，再选择环境配置。

## 正式入口

[自动生成的入口索引](generated/suite-index.md)列出全部正式 Suite 和 Run、参考环境、覆盖规模、资源和执行授权。按功能查配置文件可看 [Managed 测试入口](../configs/suites/topics.md)，旧脚本看[迁移表](../configs/suites/topics.md#旧入口迁移)。

| 想做什么 | 从哪里开始 |
| --- | --- |
| 快速检查双端可见性和缓存 | [smoke](../configs/runs/smoke.yaml) 组合一致性冒烟入口，需要已有共享缓存 |
| 跑日常回归 | [regular](../configs/runs/regular.yaml) 组合单端缓存、跨端一致性和历史失败子集。准备三端、共享缓存和 tar |
| 比较全量与发布必测 | [full](../configs/runs/full.yaml) 保留观察项和能力缺口，[release](../configs/runs/release.yaml) 按冻结范围筛选 |
| 在 16-TiKV 验证两种资源模式 | [16-tikv-regression](../configs/runs/16-tikv-regression.yaml) 先复用已有挂载，再运行 Managed，清单已指定环境 |
| 定位故障、特权夹具或诊断入口 | [Run 指南](../configs/runs/README.md) 说明节点路由和授权。含进程中断的入口也可能叫 `integration` 或 `writeback-recovery` |

从仓库根目录执行下列离线查询。在其他目录执行时追加 `--root 仓库路径`。三种查询都可追加 `--format json`，其中 `runs list` 的 JSON 还列出每份 Run 实际选中的文件和 Suite。

`runs list` 中的 `cache/` 前缀表示[缓存矩阵 Run](../configs/runs/cache/README.md)。`suites find` 只统计常规 Run 的引用。检查 PR 或日常缓存补测时，使用对应 Run 的 `plan --summary` 查看基线已选和需要补测的组合。

```bash
runner=./bin/dingofs-test-runner
"$runner" runs list
"$runner" suites list
"$runner" suites list --domain filesystem
"$runner" suites list --domain client
"$runner" suites list --domain distributed-cache
"$runner" suites list --domain cluster-specific
"$runner" suites list --domain consistency
"$runner" suites find --case data.fsync_visibility
```

`--domain` 可以查功能域，也接受文件名去掉 `.yaml` 后的名称和[迁移前的名字](../configs/suites/topics.md#旧入口迁移)。例如 `client` 查询客户端领域的三个文件，`consistency` 只查一致性。`filesystem` 包含基本操作和管理两份文件。只查基本操作用 `basic-operations`，也兼容旧查询 `semantics`。`attached` 只查已有挂载，`16-tikv` 同时查两种资源模式。JSON 的 `domain` 字段给出所属目录，`config` 给出完整相对路径。

`find` 按有效的 Case 与 Profile 配对列出来源，排除静态不适用组合，保留合批来源，按实际 Run 计划处理选定 Profile 和发布排除。该入口下没有 Run 选中此配对时显示 `-`。正式目录不含历史快照和[独立分发的缓存 CI](generated/suite-index.md#独立-ci-包)。

[缓存专项选择与诊断说明](../configs/profiles/clients/README.md#选择诊断入口)列出分层读、节点回源、写回重启及元数据对照的观察条件。[按客户端预设查 Case](generated/suite-coverage.md#客户端预设与-case-覆盖矩阵)

`suites list --config FILE` 只读单个配置并保留原有 JSON 输出。再传入 `--describe` 可列出按声明展开的环境 Profile、批次和 Case。绑定真实环境的配置后，通过 `plan --dry-run` 查看静态适用任务、排除原因和挂载预测。[自动生成的覆盖清单](generated/suite-coverage.md)

[严格覆盖及必测配置](../configs/suites/README.md)适用于整套验收。带有停机步骤的任务在离线计划中列出 `process_fault_cases`。实际执行需使用独立资源并传入 `--allow-process-fault`。[故障清单与环境要求](../configs/runs/README.md)

## 查看单项或跨文件回归

```bash
runner=./bin/dingofs-test-runner
suite_file=configs/suites/consistency/namespace.yaml
env_file=configs/environments/40-dingofs-DingoStore.yaml
"$runner" suites list --describe --config "$suite_file"
"$runner" plan --dry-run --config "$suite_file" --suite integration \
  --environment "$env_file" --case meta.negative_dentry_rename_publish
"$runner" plan --dry-run --run-file configs/runs/regular.yaml --environment "$env_file"
"$runner" plan --dry-run --run-file configs/runs/16-tikv-regression.yaml
```

以上命令只读取输入和已注册的测试定义。普通 `plan` 获取环境锁并探测产品能力；`run` 还会准备资源并执行步骤。16-TiKV 多环境清单已经为每项选定对应的 Attached 或 Managed 环境。[运行清单说明](../configs/runs/README.md)

## 按标签、环境和客户端预设筛选

`plan`、`plan --dry-run`、`run` 在单个 Suite 中接受相同的筛选参数。每个条件都须满足。环境 Profile 名如 `dual.local-read.stage-off` 代表一套角色组合，客户端预设名如 `local-read-cache-stage-off` 代表一个角色的具体参数。不同角色可以使用不同预设，每个角色可指定一次。

```bash
runner=./bin/dingofs-test-runner
"$runner" cases list --tag shrink
"$runner" plan --dry-run --suite close-to-open \
  --config configs/suites/consistency/namespace.yaml \
  --environment configs/environments/40-dingofs-DingoStore.yaml \
  --tag shrink --environment-profile dual.local-read.stage-off \
  --client-profile client1=local-read-cache-stage-off \
  --client-profile client2=local-read-cache-stage-off
```

这个组合选中 `data.close_to_open_shrink_visibility` 的一个双客户端任务。可以同时增加 `--case` 作精确匹配。标签与 `cases list --tag` 同义，环境和预设按名称精确匹配。计划与运行报告把筛选条件写入 `suite_filters`，仅用 `--case` 时 `selection_scope` 为 `suite-case`，按标签或 Profile 筛选时为 `suite-filter`。两者都表示部分覆盖。若条件交集为空，命令返回错误。

Runner 会先检查整份 v4 文件的用例和预设引用，再为符合筛选条件的批次绑定资源。开发机只登记了 `client1` 时，可在 [16-TiKV Attached](../configs/suites/filesystem/existing-mounts.md) 中选择 `--suite integration --environment-profile single-client`。若只加 `--tag xattr`，同时会选中跨机用例，仍需登记 `client2`。

`validate --config` 校验整份配置。环境只能满足部分场景时，使用与实际执行相同的条件做 `plan --dry-run`。`--strict-coverage` 用于完整 Suite 或 Run，不能同时指定局部筛选条件。

`consistency/namespace.yaml` 中，`integration` 的基础组合是 `dual.no-cache.stage-on`。`cache-consistency` 使用[多客户端缓存矩阵](../configs/profiles/topologies/dual-client.yaml)的 `dual.no-cache.stage-off`。旧名按[迁移表](../configs/profiles/README.md#组合名迁移)更新。

## 怎样解读覆盖

- 单客户端集成套件在 11 套配置下复用基础用例，专项由角色的缓存路径要求和覆盖策略决定。跨客户端集成套件把同一负目录项用例用于基础组合 `dual.no-cache.stage-on` 及三个读端参数对照。
- 普通任务复用一个环境批次，文件和句柄在各自的用例范围内隔离。需要独立客户端生命周期的 Case 由自己的定义声明。完整结果用 `GroupID`、`InstanceID` 和步骤 ID 定位。[按 Profile 编写 Suite](../configs/suites/README.md)
- 子目录挂载和容量专项共用 `40-dingofs-DingoStore.yaml`。子目录套件声明同机拓扑，磁盘夹具通过[节点路由](../configs/runs/cluster40-capacity.yaml)执行。管理、故障及特权资源只在具备相应授权和能力的环境中执行。诊断项记录为 `OBSERVED` 或 `INCONCLUSIVE` 时，报告会保留观测证据。[环境配置](environment-yaml-configuration.md)
