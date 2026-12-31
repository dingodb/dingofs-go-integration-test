# 独立测试专项

[配置指南](../README.md) · [规模与长稳](#元数据规模与长稳) · [故障套件](#故障套件) · [维护方式](#维护方式)

`specials list` 列出各专项的名称和状态。每个专项使用 `index.yaml` 声明用途，用 `suites/` 保存按顺序选取的用例 ID。性能专项目前只预留目录。

## 元数据规模与长稳

使用 `scale plan` 查看[规模 37 项](scale/suites/metadata-all.yaml)和[长稳 4 项](stability/suites/metadata-all.yaml)。`scale run --offline` 仅验证本地缩小负载。正式运行的挂载、资源预算和报告判据见[元数据 L6 专项说明](../../docs/scenario-design/metadata/metadata-l6-offline.md)。

## 故障套件

定向重启 MDS、注入网络故障等场景在这里按故障用例 ID 选取。仅需验证受管客户端重挂或写回恢复时，先查 [recovery 与 fault 选用指南](../suites/recovery/README.md)。元数据持久性按[重挂对照、客户端强杀和 MDS 故障](../suites/recovery/README.md#元数据持久性在哪里验证)分别选测。

[env79 环境清单](../environments/dedicated/79-dingostore.yaml)由 `fault` 命令单独解析。普通回归和开发自测不会自动选取这个环境。用例步骤统一维护在 [YAML 用例库](../../internal/cases/definitions/fault/)。

| 套件 | 条数 | 选取范围 |
| --- | ---: | --- |
| [native](fault/suites/native.yaml) | 6 | 原六条 Go 用例，保留原顺序 |
| [smoke](fault/suites/smoke.yaml) | 1 | 单缓存节点恢复，仍需高风险授权 |
| [regression](fault/suites/regression.yaml) | 28 | 全部标记为 `regression` 的故障用例 |
| [cache](fault/suites/cache.yaml) | 23 | 远程缓存、客户端缓存、Stage 和本地缓存盘 |
| [metadata](fault/suites/metadata.yaml) | 21 | 持续变更期间的崩溃恢复、目录持久性、原子发布、目录项收敛、遍历和故障期间的元数据操作 |
| [mds](fault/suites/mds.yaml) | 29 | MDS 进程、故障转移、辅助 IP 和元数据持久性与一致性 |
| [coordinator](fault/suites/coordinator.yaml) | 3 | Coordinator 单实例中断和滚动恢复 |
| [store](fault/suites/store.yaml) | 5 | Store 中断、滚动恢复、持久性及 MDS 到 Store 的网络分区 |
| [network](fault/suites/network.yaml) | 19 | 延迟、丢包、分区、辅助 IP 和 S3 网络故障 |
| [s3](fault/suites/s3.yaml) | 32 | env79 隔离卷与代理上的 S3 故障，排除禁跑的 DNS 用例 |
| [data-integrity](fault/suites/data-integrity.yaml) | 22 | 故障期间与恢复后的数据完整性，包括持续写入中断后的逐文件校验、写回重放和再次中断后的恢复 |
| [all](fault/suites/all.yaml) | 114 | 完整目录，用于离线核对和批次脚本筛选 |

套件之间有交集。例如 035 同时涉及 MDS、Store 和网络分区。按主题选择时直接用 `--suite`，追加 `--category` 会按用例原始标签进一步过滤。

**按业务结果选 [metadata](fault/suites/metadata.yaml)，按 MDS 组件故障选 [mds](fault/suites/mds.yaml)。** 持续变更中强杀单个 MDS 的 `TC-FAULT-DUR-META-02` 同时在两个入口中。客户端强杀后验证目录树的 `TC-FAULT-CONSISTENCY-009` 在 metadata 中。单纯验证 MDS 进程可用性的用例仍在 mds 中。两个入口复用原用例 ID。详见[场景分组与崩溃一致性缺口](../../docs/scenario-design/metadata/crash-consistency.md)。

在项目根目录离线查看元数据、MDS 套件和回归子集。

```bash
runner=./bin/dingofs-test-runner
suites=configs/specials/fault/suites
"$runner" specials list
"$runner" fault list --suite "$suites/metadata.yaml"
"$runner" fault list --suite "$suites/mds.yaml"
"$runner" fault list --suite "$suites/mds.yaml" --run-level regression
```

元数据恢复的扩展检查需要 `--workflow-go`。整套计划中 `DUR-DIR-01` 选择真实 MDS 重启流程，`EXTERNAL-CHAOS-006` 选择默认网络流程。正常重挂对照和请求改道专项均需[单独选取](../suites/recovery/README.md#元数据持久性在哪里验证)。

**禁止执行整机重启。** `all.yaml` 保留整机重启、4 条 TiKV 和 1 条禁跑的 S3 用例，直接整批实跑会被拒绝。其他套件也需要按[故障操作说明](../../docs/fault-testing.md)核对环境、授权范围和恢复条件。

## 故障执行与验收

先用 `fault list` 核对 ID 和范围，再按[离线操作说明](../../docs/fault-testing.md#离线查看)预览工作流。`all.yaml` 仅供目录核查和筛选。通用 Run 的进程授权不适用于独立注入。

**现场操作前**核实专用环境、授权范围、故障工具和恢复路径。只做正常重挂对照时，必须单选 `TC-FAULT-DUR-DIR-01` 并指定 `--remount-control`，省略该参数会选择真实 MDS 重启。详见[元数据恢复选项](../suites/recovery/README.md#元数据持久性在哪里验证)。

执行后按[判定与恢复](../../docs/fault-testing.md#判定与恢复)核对业务断言、注入记录、恢复证据和清理状态。恢复状态不明时保留现场，暂停后续批次。

## 维护方式

- `native.yaml` 和各主题套件由人工维护。新增场景时显式核对故障范围及顺序。
- [同步脚本](../../tools/sync_fault_cases.py)按原六条优先、其余按 ID 排序生成 `all.yaml`，再按用例的 `run_level` 生成 `smoke.yaml` 和 `regression.yaml`。默认只校验，传入 `--write` 才更新文件。
- [批次脚本](../../tools/env79_campaign.py)校验总清单摘要。调整总清单时需复核排除项和执行范围。
