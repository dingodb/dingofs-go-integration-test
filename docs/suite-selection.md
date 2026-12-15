# 回归套件选择与覆盖边界

先按测试目标选择配置文件，再选择文件内的 Suite 名。`smoke` 表示该测试目标的冒烟范围，`integration` 表示常规集成范围。少数文件另提供按资源权限、拓扑或诊断用途单独执行的专项，具体名称列在下表。

同一套资源上只复测一个场景时优先使用 `--case`，只换客户端组合时使用 `--environment-profile`。独立缓存清理、故障、特权夹具和依赖特殊拓扑的测试保留单独入口。`--suite` 选择任务，`--run-type` 决定报告分类和保留策略。

## 正式入口

[日常回归](../configs/runs/regular.yaml) 从两份文件选择四个 Suite。查找原有脚本入口时，请看 [Managed 文件迁移表](../configs/suites/managed/README.md#旧入口迁移)。

| 测试目标 | 配置文件 | Suite |
|---|---|---|
| 借用 16 TiKV 已有挂载 | [attached/16-tikv.yaml](../configs/suites/attached/16-tikv.yaml) | smoke、integration |
| 基础 I/O、inode、目录、链接、xattr 和工具兼容性 | [filesystem.yaml](../configs/suites/managed/filesystem.yaml) | integration、tools |
| 单端缓存和分层读路径 | [client-cache.yaml](../configs/suites/managed/client-cache.yaml) | integration、local-remote-cache |
| 跨端可见性、关闭重开、缓存和元数据对照 | [consistency.yaml](../configs/suites/managed/consistency.yaml) | smoke、integration、multi-reader、close-to-open、cache-smoke、cache-consistency、metadata-cache、metadata-single |
| 写回恢复、崩溃边界和诊断 | [recovery.yaml](../configs/suites/managed/recovery.yaml) | integration、writeback-limited、fault、diagnostics |
| 客户端与独立缓存组联测 | [cache-integration.yaml](../configs/suites/managed/cache-integration.yaml) | smoke、integration、node-read、writeback-recovery、fault、remote-metadata |
| 缓存成员生命周期 | [cache-member.yaml](../configs/suites/managed/cache-member.yaml) | integration |
| 缓存容量、磁盘布局和水位 | [cache-capacity.yaml](../configs/suites/managed/cache-capacity.yaml) | integration、privileged-integration |
| 子目录挂载和文件系统管理 | [filesystem-management.yaml](../configs/suites/managed/filesystem-management.yaml) | integration、accounting |
| 16 TiKV 专用客户端和缓存池 | [managed/16-tikv.yaml](../configs/suites/managed/16-tikv.yaml) | smoke、integration |

[缓存专项选择与诊断说明](../configs/profiles/clients/README.md#选择诊断入口)列出分层读、节点回源、写回重启及元数据对照的观察条件。[按客户端预设查 Case](generated/suite-coverage.md#客户端预设与-case-覆盖矩阵)

`suites list` 提供当前二进制识别到的 Suite 名。传入 `--describe` 可列出按声明展开的环境 Profile、批次和 Case。绑定真实环境的配置后，通过 `plan --dry-run` 查看静态适用任务、排除原因和挂载预测。[自动生成的覆盖清单](generated/suite-coverage.md)

[严格覆盖及必测配置](../configs/suites/README.md)适用于整套验收。带有停机步骤的任务在离线计划中列出 `process_fault_cases`。实际执行需使用独立资源并传入 `--allow-process-fault`。[故障清单与环境要求](../configs/runs/README.md)

## 查看单项或跨文件回归

```bash
runner=./bin/dingofs-test-runner
suite_file=configs/suites/managed/consistency.yaml
env_file=configs/environments/40-dingostore.yaml
"$runner" suites list --describe --config "$suite_file"
"$runner" plan --dry-run --config "$suite_file" --suite integration \
  --environment "$env_file" --case meta.negative_dentry_rename_publish
"$runner" plan --dry-run --run-file configs/runs/regular.yaml --environment "$env_file"
"$runner" plan --dry-run --run-file configs/runs/16-tikv-regression.yaml
```

以上命令只读取输入和已注册的测试定义。普通 `plan` 获取环境锁并探测产品能力；`run` 还会准备资源并执行步骤。16 TiKV 多环境清单已经为每项选定对应的 Attached 或 Managed 环境。[运行清单说明](../configs/runs/README.md)

## 按标签、环境和客户端预设筛选

`plan`、`plan --dry-run`、`run` 在单个 Suite 中接受相同的筛选参数。每个条件都须满足。环境 Profile 名如 `dual.local-read.stage-off` 代表一套角色组合，客户端预设名如 `local-read-cache-stage-off` 代表一个角色的具体参数。不同角色可以使用不同预设，每个角色可指定一次。

```bash
runner=./bin/dingofs-test-runner
"$runner" cases list --tag shrink
"$runner" plan --dry-run --suite close-to-open \
  --config configs/suites/managed/consistency.yaml \
  --environment configs/environments/40-dingostore.yaml \
  --tag shrink --environment-profile dual.local-read.stage-off \
  --client-profile client1=local-read-cache-stage-off \
  --client-profile client2=local-read-cache-stage-off
```

这个组合选中 `data.close_to_open_shrink_visibility` 的一个双客户端任务。可以同时增加 `--case` 作精确匹配。标签与 `cases list --tag` 同义，环境和预设按名称精确匹配。计划与运行报告把筛选条件写入 `suite_filters`，仅用 `--case` 时 `selection_scope` 为 `suite-case`，按标签或 Profile 筛选时为 `suite-filter`。两者都表示部分覆盖。若条件交集为空，命令返回错误。

Runner 会先检查整份 v4 文件的用例和预设引用，再为符合筛选条件的批次绑定资源。开发机只登记了 `client1` 时，可在 [16 TiKV Attached](../configs/suites/attached/README.md) 中选择 `--suite integration --environment-profile single-client`。若只加 `--tag xattr`，同时会选中跨机用例，仍需登记 `client2`。

`validate --config` 校验整份配置。环境只能满足部分场景时，使用与实际执行相同的条件做 `plan --dry-run`。`--strict-coverage` 用于完整 Suite 或 Run，不能同时指定局部筛选条件。

`consistency.yaml` 中，`integration` 的基础组合是 `dual.no-cache.stage-on`。`cache-consistency` 使用[多客户端缓存矩阵](../configs/profiles/topologies/multi-client.yaml)的 `dual.no-cache.stage-off`。旧名按[迁移表](../configs/profiles/README.md#组合名迁移)更新。

## 怎样解读覆盖

- 单客户端集成套件在 11 套配置下复用基础用例，专项由角色的缓存路径要求和覆盖策略决定。跨客户端集成套件把同一负目录项用例用于基础组合 `dual.no-cache.stage-on` 及三个读端参数对照。
- 普通任务复用一个环境批次，文件和句柄在各自的用例范围内隔离。需要独立客户端生命周期的 Case 由自己的定义声明。完整结果用 `GroupID`、`InstanceID` 和步骤 ID 定位。[按 Profile 编写 Suite](../configs/suites/README.md)
- 子目录挂载专项使用 `40-dingostore-same-host.yaml`；容量和磁盘夹具使用 `40-dingostore-capacity-local.yaml`。管理、故障及特权资源只在具备相应授权和能力的环境中执行。诊断项记录为 `OBSERVED` 或 `INCONCLUSIVE` 时，报告会保留观测证据。[环境配置](environment-yaml-configuration.md)
