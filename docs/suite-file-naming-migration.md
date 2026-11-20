# Suite 文件名迁移

正式 Suite 文件按“测试对象—测试目标”命名，不再把用例数量或 P0/P1/P2 阶段写入文件名。

| 原文件 | 当前文件 |
| --- | --- |
| `attached/16-p2-cross-host.yaml` | 合并到 `attached/16-tikv.yaml`，入口改为 `cross-node-file-operations` |
| `managed/cache-capacity-topology-6.yaml` | `managed/cache-capacity-topology.yaml` |
| `managed/cache-client-lifecycle-10.yaml` | `managed/cache-client-lifecycle.yaml` |
| `managed/filesystem-semantics-20.yaml` | `managed/filesystem-features.yaml` |
| `managed/inode-metadata-io-20.yaml` | `managed/inode-metadata-io.yaml` |
| `managed/normal-consistency-20.yaml` | `managed/cache-consistency.yaml` |
| `managed/single-client-modes.yaml` | `managed/single-client-cache-modes.yaml` |
| `managed/strict-cto.yaml` | `managed/strict-close-to-open.yaml` |

`crash-boundaries.yaml` 与 `cross-client-consistency.yaml` 已能直接表达测试目标，保持不变。`filesystem-features.yaml` 同时收敛了内部 Group 并将 Suite 改为 `filesystem-features-all`，详见[Filesystem features 迁移表](filesystem-features-migration.md)。其他文件内部的 Suite/Group 名除原 `p2-cross-host` 外保持不变。

合并 Attached 文件后，`tikv-local` 和 `tikv-cross-node` 仍是原选择入口；原跨节点专项改为 `cross-node-file-operations`。一个 YAML 只有一份 `run.timeout`，因此合并文件使用原跨节点专项的 120 分钟外层预算；各用例的 10 秒一致性窗口和断言没有变化。

旧文件名不提供运行时重定向。带日期的历史报告、机器结果和输入快照继续保留旧路径，以保证历史证据可追溯。
