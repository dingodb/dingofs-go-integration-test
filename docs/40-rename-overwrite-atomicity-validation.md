# 40 集群并发 rename 覆盖原子性验收（2026-10-12）

在 `10.220.32.40` 以 `dingofs` 用户运行 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 的 `rename-overwrite-atomicity` 组。两个独立 Managed `main` 客户端均使用 `test:local-read-off`，配置清单版本为 `40-dingostore-v9`。测试程序使用 helper 协议 12，SHA-256 为 `7b93c4880e77dfc68873a6b64dc99a5964339a8e326f024afb4b6dc784dff6b0`。`plan --group rename-overwrite-atomicity` 返回 `READY`。

最终运行的 RunID 为 `45b02c34da10642e3229e77532104e0d`，命令退出码 0，用例 `PASS`。writer 在已有目标上执行 32 次 64 KiB 暂存文件的原子 rename 替换；reader 在覆盖循环期间完成 185 次读取，均未观测到目标消失、短内容或混合版本。最终版本在 8.211 秒内收敛并完成 64 KiB 内容校验；总完整内容校验字节数为 131,072。8 项必要检查全部通过。组状态 `Closed`，无执行或清理错误。[原始报告](40-rename-overwrite-atomicity-report.json)保留了各次读取的长度、SHA-256 和耗时。

之前两次探索运行分别因框架拒绝覆盖已有目标和测试结束时取消正在进行的 helper 读取而返回 `ERROR`，均不能作为文件系统原子性失败的证据。对应 RunID 是 `db087ca774b34d632e6370cc0ae5eb1b` 和 `18e08cccf1158d4d180c46af9ef31b31`；当时两组均为 `Quarantined`，目标命名空间被保留。后续已通过同配置临时 Managed 挂载核对并清理，详见[规模验收记录](40-rename-overwrite-atomicity-200x1m-validation.md)。

本次覆盖 32 轮、每版 64 KiB；旧项目参考用例为 200 轮、每版 1 MiB。本结果只证明指定 40 环境、Profile 和本次采样窗口下的完整版本观察，不证明所有缓存模式或故障恢复行为。
