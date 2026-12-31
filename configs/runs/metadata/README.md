# 元数据常规回归

[全部 Run](../README.md) · [场景设计](../../../docs/scenario-design/README.md) · [规模和长稳](../../specials/README.md#元数据规模与长稳)

故障专项使用 [metadata.yaml](../../specials/fault/suites/metadata.yaml)。验证父目录同步后的持久性时，请按[元数据恢复事件选择故障用例](../../suites/recovery/README.md#元数据持久性在哪里验证)。下面的常规计划不包含这些独立故障工作流。

[覆盖与历史实测](../../../docs/scenario-design/metadata/metadata-overview.md) · [用例、Profile 和 Suite 来源](../../../docs/scenario-design/metadata/metadata-case-mapping.csv) · [40 集群 P0 首次完整回归](../../../docs/scenario-design/metadata-p0-40-20261230.md) · [此前补测](../../../docs/scenario-design/metadata-acceptance-40-20261230.md)

| 计划 | 选测规则 | Case | 唯一场景 | Suite 选择数 |
|---|---|---:|---:|---:|
| [metadata/p0](p0.yaml) | 至少直接关联一个 P0 单元，排除仅供参考的 `~` 关联 | 97 | 141 | 17 |
| [metadata/full](full.yaml) | 元数据评审范围内所有常规用例，含参考用例和跨模块用例 | 106 | 151 | 18 |

表中按 Run 的 `selections` 计数，每项可以展开多个执行组（Group）。[生成索引](../../../docs/generated/suite-index.md#run)对 v2 的批次按 Group 统计。

本目录的 full 包含 P0，按需选一个即可。在仓库根目录预览 40-dingofs 的执行范围。

```bash
./devtest plan --target 40-dingofs --run metadata/p0 --summary
./devtest plan --target 40-dingofs --run metadata/full --summary
```

预览不会探测在线状态。执行前核对三端同卷、双写权限、非属主身份、同机挂载、共享缓存、独立池 `lifecycle-tests` 及 tar、rsync。确认环境后运行所选计划。

```bash
./bin/dingofs-test-runner run --strict-coverage --environment configs/environments/40-dingofs.yaml --run-file configs/runs/metadata/p0.yaml
```

**验收边界**　常规 P0 直接关联 53 个 P0 单元中的 45 个。另 8 个 L5 单元需独立故障专项。L6 大目录仍需专卷长稳证据。见[专项条件](../../../docs/scenario-design/metadata/metadata-p0-plan.md)。角色互换和独立身份复测单列，原序失败不能用换序通过抵消。

## 用例如何归类

按[核心断言](../../suites/README.md)维护源 Suite。下表列出元数据常用入口。选测范围由[直接绑定](../../../docs/scenario-design/metadata/metadata-bindings.csv)与正式 full 计划共同确定。

| 主要验证目标 | 源 Suite 示例 |
|---|---|
| 名称、属性、权限和竞争终态 | [namespace](../../suites/filesystem/namespace.yaml)、[attribute](../../suites/filesystem/attribute.yaml)、[permission](../../suites/filesystem/permission.yaml)、[file](../../suites/filesystem/file.yaml) |
| 多端目录项、版本、冷热缓存可见性 | [namespace](../../suites/consistency/namespace.yaml)、[metadata](../../suites/consistency/metadata.yaml)、[visibility](../../suites/consistency/visibility.yaml) |
| 截断、回扩和读写竞争 | [concurrent-io](../../suites/data/concurrent-io.yaml)、[random-mutation](../../suites/data/random-mutation.yaml) |
| 独立缓存组的改名和覆盖 | [fill-policy](../../suites/cache/fill-policy.yaml) |
| 归档恢复与同步后的时间属性 | [tools](../../suites/application/tools.yaml) |

`permission.yaml#metadata-p0` 仅是其中一个源 Suite。重复场景优先取该 Case 配置更全的来源，例如 `metadata-cache`。专项按场景 ID 去重，正式 full 仍保留原调度次数。

两份 YAML 由[矩阵工具](../../../docs/scenario-design/test-matrix-template.md)生成。修改绑定后重新生成和预演，勿手改生成文件。
