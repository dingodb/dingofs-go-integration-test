# 40 集群客户端与 isolated Cache 联合验收（2026-11-11）

结果：plan 与连续两轮 run 均退出 0，cache.member_outage_read 两轮 PASS；同环境并发 plan 被环境锁拒绝。此结果仅覆盖一个 managed 客户端、一个专用缓存成员、非 writeback 模式的成员退出与恢复读取校验，不覆盖双客户端、写入中途故障、缓存命中归因或写回持久性。

## 环境与资源

- 执行节点：10.220.32.40，运行用户 dingofs；MDS：10.220.32.42:26900。
- 独立目录：/home/dingofs/dingofs-test/joint-cache-20261111-9d9eadc6464d。
- 程序 SHA-256：9d9eadc6464da3ebd4b92fb6eb108f5a84f2b9161714ef78c467aa91d7032f6b。
- 文件系统：此前验收保留的 ci-fs40-c00460b6fc58f3081e60f11f819f9f64（ID 10002），使用 existing 策略，不创建或删除文件系统。
- 客户端端口 11284，Cache slot 监听 10.220.32.40:51234；运行前确认空闲。
- 环境 ID cluster40；锁目录 /home/dingofs/dingofs-test/environment-locks。控制程序均在 40 本机运行，本次没有验证跨主机共享存储锁。
- 两轮使用相同端口和工作根目录，每轮生成新的客户端与缓存会话。

## 结果

| 轮次 | RunID | 用例 | 检查 | Group |
|---|---|---|---|---|
| 第一轮 | 167a9804035afb26389e9496dae7adcc | PASS | 12 项通过，196608 字节校验 | Closed |
| 第二轮 | 6e2c2168e7269e41ee22544ac96306e8 | PASS | 12 项通过，196608 字节校验 | Closed |

每轮先写入并读取 64 KiB，强制停止 member1，等待服务端确认 offline 并解锁，读取原文件；随后重启同一成员，再次读取并核对完整内容，最后删除测试文件。累计校验为三次读取的 3 × 65536 字节。

两轮的动态缓存组分别为：
- ci-joint40-ec18b58e086c38976dbec3a20a99bf05
- ci-joint40-f39b3c6c87bb5f37f3f8c096ddc3bf61

报告中的实际客户端 Profile 与对应动态组名一致。缓存动作记录包含创建、启动、故障 kill、offline、unlock、重启，以及最终清理的 leave/delete/release。两轮均无清理错误，结束后环境锁均为 ready。

- [第一轮报告](40-joint-cache-20261111-reports/results/167a9804035afb26389e9496dae7adcc/report.md)
- [第二轮报告](40-joint-cache-20261111-reports/results/6e2c2168e7269e41ee22544ac96306e8/report.md)
- [最终对比](40-joint-cache-20261111-reports/final-comparison.json)
- [实际运行配置](40-joint-cache-20261111-reports/config.yaml)

## 清理与互斥证据

[plan 后](40-joint-cache-20261111-reports/after-plan.json)、[第一轮后](40-joint-cache-20261111-reports/after-run1.json)、[第二轮后](40-joint-cache-20261111-reports/after-run2.json)的稳定资源清单均与运行前相同：

- 文件系统名称、ID、状态及挂载记录数未变；旧验收遗留的 MDS 挂载记录未做处理。
- 原有缓存成员的身份、地址、组、状态、锁定状态及权重未变；本轮创建的成员已删除。
- 独立目录下无测试挂载，11284/51234 无监听，未发现测试客户端或缓存进程。
- [最终进程审计](40-joint-cache-20261111-reports/final-process-audit.json)额外检查了独立目录下程序的残留进程，包括辅助进程。
- 第二轮进行时，同环境 plan --lock-wait 0s 返回 2，显示占用任务 joint40-run2 和对应 RunID，见[占用输出](40-joint-cache-20261111-reports/contention-plan.stderr)。
- 最终[锁状态](40-joint-cache-20261111-reports/lock-status.json)为 ready、held=false。

程序、配置、运行日志和报告保留在验收目录，不覆盖现有客户端二进制或部署配置。归档未包含缓存工作数据和客户端完整日志；JSON 归档检查未发现非空凭据字段。

## 验收脚本调整

首次 plan 已成功，但审计脚本直接比较完整查询响应，先后把 RPC 耗时和正常心跳更新的 last_online_time_ms/version 误判为资源变化，因而在 run 前停止。随后改为比较稳定的成员身份、端点、归属、状态、锁定状态和权重，并排序消除清单顺序影响。

前两次记录分别保留在 initial-query-metadata 和 heartbeat-metadata 目录。修正后 plan 对比及两轮运行均成功；本轮未修改框架实现。
