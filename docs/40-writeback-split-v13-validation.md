# 40 集群 writeback 恢复与远端持久性分离验收（2026-10-12）

使用 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 的 `40-dingostore-v13`，仅运行 `rename-overwrite-writeback` 组。四个用例共用一组 Managed writer、reader 客户端，组内按场景受控重启两次。`plan` 中四项均为 `READY`。RunID `5b0a651452f40c4f90faf21e5cb62dd3` 的[原始报告](40-writeback-split-v13-pass-report.json)显示四项全部 `PASS`，组状态 `Closed`，`RestartCount=2`，执行与清理错误为空。

| 用例 | 核心证据 | 结果 |
| --- | --- | --- |
| `meta.rename_overwrite_atomicity` | 200 轮 × 1 MiB rename 覆盖；并发读取保持完整版本 | PASS |
| `data.fsync_visibility` | 独立 reader 在 writer `fsync` 后读取完整 4 MiB | PASS |
| `data.writeback_restart_recovery` | 停止前 writer stage 块数 **1**；新 writer **复用** `/home/dingofs/dingofs-test/work/373858571ae1c9613fd246d268a2be1e-writer/cache`，stage 数降为 **0**；新 reader 读取完整 4 MiB | PASS |
| `data.writeback_remote_persistence` | 停止前 stage 连续两次为 **0**；新 writer 缓存目录切换为 `.../373858571ae1c9613fd246d268a2be1e-r2-writer/cache`，新 reader 仍读取完整 4 MiB | PASS |

两次重启的 writer、reader PID 和启动标识均变化；每个重挂载用例在旧、新 reader 上各核对 4 MiB，分别累计校验 8,388,608 字节。运行后 `/home/dingofs/dingofs-test/work/` 下无 DingoFS 挂载。

前一版 `v13` 程序的首次运行 RunID `30ddfc71653400a288441bbd627278f7` 中，两项新用例因框架 `.stats` 白名单漏掉 `dingofs_disk_cache_*_stage_blocks` 而为 `INCONCLUSIVE`，没有触发重启；组正常 `Closed`。随后修正指标白名单并复跑，得到上述结果。此前 `v12` 直接换新缓存目录时的 `.owner` `EIO`，[根因定位](40-writeback-remount-root-cause.md)仍作为负例保留。v13 将“保留本地 stage 的重启恢复”和“上传完成后使用全新缓存的持久性”分开验证，不把前者解释成远端持久性。
