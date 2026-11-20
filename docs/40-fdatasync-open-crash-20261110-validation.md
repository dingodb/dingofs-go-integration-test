# 40 集群 fdatasync 打开 FD 崩溃恢复验收（2026-11-10）

在 `10.220.32.40` 的 `dingofs-main-auto` 文件系统上，以 `dingofs` 用户执行专用套件 `fdatasync-open-no-cache`。使用无缓存、关闭 stage、无远程缓存组的 Profile。程序放在独立目录 `/home/dingofs/dingofs-test/fdatasync-acceptance-20261110-4655835df2f0`，SHA-256 为 `4655835df2f02bea439d0d5e582a9d379a3e905c1afd458f67df5380f0e54e74`。

## 结果

[预检](40-fdatasync-open-crash-20261110-reports/final-plan.json)为 READY。最终[机器报告](40-fdatasync-open-crash-20261110-reports/final-report.json)和[阅读版报告](40-fdatasync-open-crash-20261110-reports/final-report.md)对应 RunID `08a058fe5af83bc34f7e5ffb5a45e0b7`；命令退出码为 0，`suite_complete=true`，用例 `data.fdatasync_open_crash_recovery` PASS，Group 为 Closed，运行和清理错误均为空。

writer 写入确定性 32 KiB 数据，`fdatasync` 成功后保持文件 FD 打开。Managed runner 对本组 writer PID `2471209` 发送 SIGKILL，确认进程退出后复用其本地缓存重启客户端，同时重建独立 reader。新 reader 首次打开读到完整 32768 字节，SHA-256 为 `eb9e06190d1fd5afc501977689b7658e0dc0c050017bb7a8e57d0acaa76b53a4`；大小、EOF 和后续两次稳定性读取均通过。首次观察耗时约 17 ms。故障前后 writer 缓存目录的 device/inode 一致。

现场复核没有发现该 SessionID `d4651c169e152c3c6b23919b160d711b` 对应的客户端进程或挂载，也没有 11135/11136 端口监听。控制端 `go test ./... -count=1` 全部通过；用例目录和套件目录的生成校验均通过。

## 首轮修正

首轮[报告](40-fdatasync-open-crash-20261110-reports/initial-report.json)记录了 `writer metadata transport: EOF`。原因是测试代码在保持写入 FD 打开时，又向单 FD helper 发起 `stat`；helper 拒绝该请求。移除故障前的 `stat` 后，重新构建并通过上述验收。首轮失败的组曾隔离，已按准确 PID 和挂载路径清理残留客户端；隔离的命名空间保留供调查。

本次验证的是 `fdatasync` 成功返回后的 writer 客户端崩溃和重建 reader 的首次读取。原 reader 没有在崩溃期间保持挂载；未覆盖 MDS、缓存节点或对象存储故障，也未对 `fdatasync` 返回前的数据作持久性保证。
