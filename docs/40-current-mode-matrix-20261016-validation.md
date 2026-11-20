# 40 集群当前模式矩阵验收（2026-10-16）

本记录对应移除两个 v1 客户端场景之前的 13 组单客户端配置；当前活动配置的 `single-client-all` 已缩为 11 组。以下原始结果保持历史原貌。

在 40 节点以 `dingofs` 用户，从独立目录 `/home/dingofs/dingofs-test/current-20261016-r1` 运行当前配置。测试程序 SHA256 为 `4c50ae2273c9d44d40de60d3b2cb21abe05a7c30711f093016c29d7830687d77`。远端与本地一致的配置 SHA256：单客户端 Suite `5d7f7e6a4f75a9011f307e4bf3e56a1c9889b940c2d10e3496430046520f486c`，双客户端 Suite `e3fa933c834a310cf88ff1e7f6ec87f5aa1fa65dde2d35a3347b09feccbfc69c`，环境 `758d2c9ee0030333ebeb9f8d437644b6a921cb3f8b3b98920d9b3aae741f087b`，Profile `9bc43f5a74efc4d7141c16373e2867f97808f70c3593bf4a12d8b0cc9c7c8431`。报告中的 `suite_source` 与 `profile_sources` 也记录了对应摘要。

| 入口 | Plan | 实跑报告 | 结果 |
| --- | --- | --- | --- |
| `single-client-all` | [37/37 READY，13 组](40-current-mode-matrix-20261016-reports/plan-single-client-all-20261016.json) | [4cc38721](40-current-mode-matrix-20261016-reports/suite-single-client-all.json) | 33 PASS、4 INCONCLUSIVE；退出码 2 |
| `dual-client-all` | [35/35 READY，12 组](40-current-mode-matrix-20261016-reports/plan-dual-client-all-20261016.json) | [c4121557](40-current-mode-matrix-20261016-reports/suite-dual-client-all.json) | 28 PASS、6 FAIL、1 INCONCLUSIVE；退出码 1 |
| `cache-mode-no-cache` | 由单客户端聚合 Plan 覆盖 | [f2ad2e01](40-current-mode-matrix-20261016-reports/scenario-cache-mode-no-cache.json) | 3 PASS；退出码 0 |
| `dual-remote-shared` | 由双客户端聚合 Plan 覆盖 | [ffa9c9b1](40-current-mode-matrix-20261016-reports/scenario-dual-remote-shared.json) | 3 PASS；退出码 0 |

两个聚合 Plan 均无配置错误；借用的 `client-gn-auto` 缓存组预期三个成员均在线。单客户端聚合中，11 个缓存模式共 33 项全部 PASS；两个 v1 客户端组合 `local-read-off-v1`、`local-read-on-v1` 各有两项 INCONCLUSIVE，原因均为组准备时健康检查 helper 返回 `EOF`、退出码 2。这与[前一轮记录](40-mode-matrix-20261015-validation.md)中的 v1 健康检查问题一致。13 个 Group 均为 `Closed`，各 Prepare/Close 一次，没有清理错误。

双客户端聚合的 6 个 FAIL 全在 `dual-baseline`：`meta.rename_visibility`、`meta.negative_dentry_create_publish`、`meta.negative_dentry_rename_publish`、`meta.rename_recreate_old_visibility`、`meta.batch_namespace_visibility`、`meta.directory_tree_rename_visibility`。读端在 10 秒收敛窗口内仍能看到旧路径或被删除的路径；与[2026-10-15 的旧配置报告](40-dual-client-consolidation-20261015-validation.md)中的同类现象一致。`data.writeback_restart_recovery` 为 INCONCLUSIVE：写端重启前未观察到 stage block，因此没有验证恢复路径。其余 11 个 Group 没有 FAIL；12 个 Group 均为 `Closed`，各 Prepare/Close 一次，四个重挂载 Group 各 Restart 一次，没有 Group 或清理错误。

本轮确认了当前 Profile 名称与来源、Suite 选择、场景隔离和资源生命周期在真实节点上生效。两个聚合 Suite 的 `suite_complete` 均为 `false`，不能视作严格覆盖全部通过。运行结束后检查节点：没有留在 `/home/dingofs/dingofs-test/work/` 下的客户端进程或 FUSE 挂载；节点上其余三个 FUSE 挂载在本轮开始前已存在。

默认读端的参数、观察结果与客户端缓存快路径的对应关系见[元数据缓存根因记录](40-rename-vfs-cache-root-cause.md)。后续仍需分别排查 v1 健康检查 helper，以及 writeback 恢复用例为何未捕获 stage block。当前配置已将旧元数据缓存隔离 Profile 替换为 11 种缓存模式名；这项真实运行没有验证“关闭读端全部元数据缓存”的隔离效果。
