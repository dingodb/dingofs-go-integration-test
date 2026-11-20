# 40 集群 rename 覆盖原子性缓存模式矩阵（2026-10-12）

使用 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 的 `40-dingostore-v10` 清单，分别只运行本地读缓存、远程缓存和 writeback 三个 `meta.rename_overwrite_atomicity` 组。每组独立启动两个 Managed `main` 客户端，组结束时停止并卸载；三个组没有并行运行。程序仍为协议 12 的 200 轮 × 1 MiB 版本，SHA-256 `6bd6cf6a5a961f06e51cf74cb7f427b4059a596db0d94270b2b16032591a7d26`。远端环境 YAML SHA-256 为 `e042eedddc87dd40b30317c2b7711486f95824fc55e19169148eae3b6b57eb48`，与本地一致。

三个组的 `plan` 均为 `READY`。远程缓存组预检确认借用的 `client-gn-auto` 三个预期成员 `10.220.32.40:50020`、`10.220.32.41:50020`、`10.220.32.42:50022` 均在线，权重为 100。

| 组 | 两端 Profile | RunID | 并发完整读取 | 最终版本收敛 | 结果 |
| --- | --- | --- | ---: | ---: | --- |
| `rename-overwrite-local-read-cache` | `test:local-read-on` | `a3d7132b8c88da07a55247727ac90f14` | 330 | 5.947 秒 | [PASS](40-rename-overwrite-local-read-cache-report.json) |
| `rename-overwrite-remote-cache` | `remote-cache-fill` | `567b59acaf87ac12bd4b2f12d42f1e12` | 341 | 5.536 秒 | [PASS](40-rename-overwrite-remote-cache-report.json) |
| `rename-overwrite-writeback` | `test:local-writeback` | `da1d7c74ce6b66fdaa5a4e3dc1d1efc0` | 287 | 8.765 秒 | [PASS](40-rename-overwrite-writeback-report.json) |

三组各执行 200 轮、每版 1 MiB；并发读取中没有观测到 ENOENT、短内容或混合版本，最终内容均在 10 秒 `bounded-convergence` 窗口内匹配。每组基线和最终内容累计校验 2,097,152 字节，8 项必要检查通过。组状态均为 `Closed`，执行与清理错误为空；事后未发现 `/home/dingofs/dingofs-test/work/` 下的 DingoFS 挂载。

客户端启动日志中的 writer 和 reader 参数一致，实际值如下：

| 组 | `cache_store` | `enable_cache` | `enable_stage` | `cache_group` | `fill_group_cache` | `vfs_data_writeback` |
| --- | --- | --- | --- | --- | --- | --- |
| 本地读缓存 | `disk` | `true` | `false` | 空 | `true`（客户端默认值） | `false` |
| 远程缓存 | `none` | `false` | `true` | `client-gn-auto` | `true` | `false` |
| writeback | `disk` | `true` | `true` | 空 | `false` | `true` |

参数取自各 RunID 结果目录中的 `*-writer-observed.json` 和 `*-reader-observed.json`，属于客户端启动时实际解析值。此用例验证上述配置下跨客户端读取的完整版本和最终可见性；没有建立缓存命中率、远程缓存实际命中或 writeback 后台刷盘完成的独立证据。

由于 writeback 首轮最终收敛耗时为 8.765 秒，额外单独复跑该组一次。RunID `57e4acf3696cf9f3d7e7cb416d7d93e8` 返回 [PASS](40-rename-overwrite-writeback-repeat-report.json)：并发完整读取 316 次，最终版本 6.557 秒内收敛，组状态 `Closed`，无清理错误。两次运行均通过；这仍是有限次数的环境观察，不能推断所有负载下的耗时上界。
