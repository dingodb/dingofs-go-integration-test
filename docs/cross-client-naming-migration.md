# `dual` 命名迁移

当前配置不再用 `dual` 表示两个客户端。套件和文件使用 `cross-client` 表达跨客户端验证目标；具体的一写一读 Group 使用 `writer-reader` 表达角色关系。

| 旧名称 | 当前名称 |
| --- | --- |
| `configs/suites/managed/dual-client-modes.yaml` | `configs/suites/managed/cross-client-consistency.yaml` |
| `dual-client-all` | `cross-client-all` |
| `dual-client-regular-all` | `cross-client-regular-all` |
| `dual-client-restart-all` | `cross-client-restart-all` |
| `dual-baseline-all` | `writer-reader-baseline-all` |
| `dual-writeback-all` | `writer-reader-writeback-all` |
| `dual-*` Group | `writer-reader-*` Group |
| `dual-reader-*` Group | `writer-reader-*` Group |
| `examples/dual-attached.yaml` / `dual-visibility` | `examples/writer-reader-attached.yaml` / `writer-reader-visibility` |
| `examples/joint-cache/dual-suite.yaml` | 历史上改为 `writer-reader-suite.yaml`，现已收敛到 `configs/ci/client-cache-integration.yaml` |

阶段性 Suite 的规则相同：`dual-p0-*`、`dual-p1-*`、`dual-p2-cache-matrix` 分别迁移到对应的 `cross-client-*` Suite；其中引用的具体 Group 迁移到 `writer-reader-*`。

旧名称不提供运行时别名，调用脚本应直接改用当前名称。带日期的验收文档、机器报告、CSV、历史覆盖台账和迁移基线保留旧标识，避免把过去的执行记录伪装成新入口。当前入口见[套件选择说明](suite-selection.md)。

验证结果：正式配置迁移前后均为 20 个 Group、10 个 Suite；用例、Profile、顺序和运行参数完全相同。全量 Go 测试、30 项 Python 测试和生成文档检查通过；当前 Group/Suite 清单中不含 `dual`。
