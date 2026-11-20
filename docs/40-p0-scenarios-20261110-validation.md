# 40 集群 P0 用例验收（2026-11-10）

执行节点为 `10.220.32.40`，以 `dingofs` 用户运行；目标文件系统为 `dingofs-main-auto`。控制端将同一次构建的程序和配置放入独立目录 `/home/dingofs/dingofs-test/p0-acceptance-20261110-f4e4db51c4fb`，程序 SHA-256 为 `f4e4db51c4fb6e030e5ebc884a9685f60c4b8ac314add0f638833051f6d86cc5`。没有覆盖已有 helper 或客户端二进制。

## 结果

使用 [专项环境](environment-consolidation-20261112/original-environments/40-dingostore-p0.yaml)运行 `dual-p0-scenarios`。[预检](40-p0-scenarios-20261110-reports/plan.json)中两个实例均为 `READY`。最终[机器报告](40-p0-scenarios-20261110-reports/final-report.json)和[阅读版报告](40-p0-scenarios-20261110-reports/final-report.md)对应远端 RunID `d2dd55dd25ef8fe24e3aed182ea9a670`；退出码 0，`suite_complete=true`，2/2 PASS，两个 Group 均为 `Closed`，没有运行或清理错误。

| 用例 | 现场检查 |
| --- | --- |
| `data.unlink_open_fd` | 旧 FD 读取完整 4 MiB；删除后新路径在 1.055 秒收敛到 `ENOENT`，首次正确后继续观察 200 ms；全部 4 项检查通过。 |
| `meta.readdir_pagination_large_dir` | 创建 5000 项，双端以 257 项为页连续读取，精确集合、无重复和抽样 `stat` 全部通过；用例耗时约 116.5 秒。 |

现场审计未发现最终运行的 4 个客户端 PID、测试挂载或 11135/11136 端口监听残留。控制端 `go test ./... -count=1` 全部通过。

## 首轮发现与修正

首轮[原始报告](40-p0-scenarios-20261110-reports/initial-report.json)保留为独立证据：旧 FD 内容正确，但 reader 在 unlink 后第一次按路径打开仍成功。原用例声明 `bounded-convergence` 却只观察一次，因此补充窗口内重复打开、已发布内容校验及首次正确后 200 ms 稳定性观察。修正后新路径在 10 秒窗口内收敛。

首轮大目录用例的内容检查 PASS，但 5000 项的所有权核对与清理超过默认 15 秒，writer helper 的 `close` 请求超时，Group 被标记为 `Quarantined`。专项环境将 `cleanup_timeout` 提高到 5 分钟；最终运行中 writer helper 的 `close` 实耗约 27.8 秒，返回成功。首轮的测试客户端 PID 和挂载已退出，但其工作目录保留供排查；首轮清理失败记录不由后续 PASS 覆盖。

本次仅验证无缓存 Profile、同一主机的两个独立挂载。没有验证其他缓存模式、跨主机运行或服务端故障恢复。
