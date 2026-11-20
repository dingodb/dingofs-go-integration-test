# 40 集群双客户端与 isolated Cache 故障验收（2026-11-11）

新增用例 `cache.member_outage_overwrite_visibility` 已在 40 集群连续两轮通过。每轮两个 managed 客户端、一个独立缓存成员；一个 Group 一个 Case，独占执行。

## 测试语义

writer 写入并关闭 v1，reader 读取 v1；强制停止 member1，等待离线并解锁；writer 覆盖写并关闭 v2，reader 首次重开必须读取完整 v2；重启成员后，reader 再次读取仍须为 v2，最后删除测试文件。

限定非 writeback、close-to-open。读取旧版本立即失败，不以重试掩盖；不调用 fsync。本次验证内容可见性，不证明缓存命中、回源路径、写回持久性或写入中途故障恢复。

## 环境与冻结程序

- 节点：10.220.32.40，用户 dingofs；MDS：10.220.32.42:26900。
- 目录：`/home/dingofs/dingofs-test/dual-joint-cache-20261111-ab2c9306416f`。
- 程序 SHA-256：`ab2c9306416f38bf07cb5fbc1cf24b37cffd5da41860501b2d8d1a889928ce1c`。
- existing 文件系统：`ci-fs40-c00460b6fc58f3081e60f11f819f9f64`（ID 10002）。
- writer/reader 端口：11285/11286；Cache 端口：51235。
- 环境锁 ID：cluster40；共享约定目录：`/home/dingofs/dingofs-test/environment-locks`。本次所有控制命令在同一节点运行，不验证跨主机共享存储锁。

## 真实验收结果

| 轮次 | RunID | 结果 | 检查与清理 |
|---|---|---|---|
| 第一轮 | 1edc84afa21a4bd0fa6224eef2ce7dde | PASS | 13/13，196608 字节，Group Closed |
| 第二轮 | 7d51bc6f7f331e86979550298a6f31cc | PASS | 13/13，196608 字节，Group Closed |

两轮分别创建新的缓存组和成员，复用同一组端口。每轮 writer、reader 的 rendered 配置均绑定到对应动态缓存组，两个客户端 PID 和 MountID 各不相同，挂载源为同一文件系统。MountID 可以在卸载后的下一轮复用。

- [第一轮报告](40-dual-joint-cache-20261111-reports/results/1edc84afa21a4bd0fa6224eef2ce7dde/report.md)
- [第二轮报告](40-dual-joint-cache-20261111-reports/results/7d51bc6f7f331e86979550298a6f31cc/report.md)
- [绑定、挂载、检查和资源对比](40-dual-joint-cache-20261111-reports/final-comparison.json)
- [实际运行配置](40-dual-joint-cache-20261111-reports/config.yaml)

plan、两轮 run 均退出 0。每次结束后稳定资源清单与运行前一致：原文件系统、原缓存成员未变；测试挂载、进程及监听端口无残留；无清理错误。历史 MDS 挂载记录未修改。最终额外检查独立目录下可执行程序及辅助进程，结果为空。

第一轮运行时，同环境并发 plan 返回 2，并显示占用任务及 RunID，见[互斥输出](40-dual-joint-cache-20261111-reports/contention-plan.stderr)。最终环境锁为 ready、held=false。

## 本地验证与工作区边界

本次功能的成功、首次陈旧读取失败、契约限制、配置和真实 helper 集成测试通过；相关竞态检查和 vet 通过，独立代码审查无阻塞项。示例静态校验通过。

全量回归期间工作区存在并行新增改动：首次遇到 cachegroup 的 parseDiskUsage 缺失；实现补齐后该包通过。随后 runner 的 jointBinding 实现尚未补齐导致第二次全量回归编译失败，其余包通过。实现随后出现，runner 单包复测仍因新增 cache.joint_remote_* 用例的策略期望不一致失败。因此不宣称当前工作区全量回归通过，也未改动这些并行工作。

详见归档中的 local-full-regression.log、local-runner-followup.log、local-race.log。集群验收使用上述冻结程序，不包含冻结之后的工作区变更。归档排除二进制、缓存工作数据和客户端完整日志，并扫描 JSON 凭据字段。
