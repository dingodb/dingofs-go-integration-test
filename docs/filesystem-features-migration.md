# Filesystem features 迁移

后续职责整理：`cross-client-core`、`xattr-local`、`xattr-cross-client` 已迁到 `inode-metadata-io.yaml`；`filesystem-features.yaml` 现保留 6 个子目录挂载及管理操作 Group。下文记录早期更名与合并过程，当前入口以 [Suite README](../configs/suites/README.md) 为准。

活动配置由 `configs/suites/managed/filesystem-semantics.yaml` 更名为 `configs/suites/managed/filesystem-features.yaml`。`features` 同时覆盖文件系统行为和 quota、dirstat、warmup、trash 管理功能，比 `semantics` 更直观。

Suite 入口由 `filesystem-semantics-20` 改为 `filesystem-features-all`。

| 原 Group | 当前 Group |
| --- | --- |
| `semantics-manifest` | `cross-client-core` |
| `semantics-hardlink` | `cross-client-core` |
| `semantics-symlink` | `cross-client-core` |
| `semantics-xattr-lifecycle` | `xattr-local` |
| `semantics-xattr-namespace` | `xattr-local` |
| `semantics-xattr-recreate` | `xattr-local` |
| `semantics-xattr-large` | `xattr-local` |
| `semantics-xattr-visible` | `xattr-cross-client` |
| `semantics-subdir-visible` | `subdir-scope` |
| `semantics-subdir-remount` | `subdir-scope` |
| `semantics-subdir-nested` | `subdir-nested` |
| `semantics-subdir-rename-boundary` | `subdir-nested` |
| `semantics-quota-capacity` | `quota-control` |
| `semantics-quota-inodes` | `quota-control` |
| `semantics-quota-subdir` | `quota-control` |
| `semantics-quota-reclaim` | `quota-control` |
| `semantics-quota-move` | `quota-control` |
| `semantics-dirstat-delta` | `dirstat-control` |
| `semantics-dirstat-rename` | `dirstat-control` |
| `semantics-dirstat-reconcile` | `dirstat-control` |
| `semantics-warmup` | `warmup-control` |
| `semantics-trash` | `trash-control` |

新 Group 以客户端拓扑、subdir 挂载根和管理副作用为边界。22 个 Case 保持原功能顺序，但相同边界内的 Case 共享一次 Managed 客户端生命周期。`quota-control`、`dirstat-control`、`warmup-control` 和 `trash-control` 仍要求每次 plan/run 显式传入 `--allow-filesystem-control`。

旧文件、Suite 和 Group 名不提供运行时重定向。带日期的历史报告、机器结果和输入快照继续保留原名。
