# 40 集群并发 rename 覆盖原子性规模验收（2026-10-12）

使用 `configs/local/40-dingostore.yaml` 的 `rename-overwrite-atomicity` 组，在节点 `10.220.32.40` 以 `dingofs` 用户只运行 `meta.rename_overwrite_atomicity`。程序 SHA-256 为 `6bd6cf6a5a961f06e51cf74cb7f427b4059a596db0d94270b2b16032591a7d26`；远端校验和一致。`plan --group rename-overwrite-atomicity` 返回 `READY`。

RunID `c742477aa076e186ae45457dec86b36a` 的运行退出码为 0，用例 `PASS`。writer 对已有目标执行 200 轮、每版 1 MiB 的完整暂存写入和原子 rename 覆盖。独立 reader 在覆盖循环期间完成 336 次读取，均被判定为一个完整版本；没有观测到目标消失、短内容或混合内容。最终 1 MiB 版本在 6.326 秒内收敛，SHA-256 为 `943bd92225a4860f939261682196ef9ef8db25911eb1e173fb8d2ca7c9bac0bb`。基线和最终内容累计校验 2,097,152 字节。组状态为 `Closed`，无执行或清理错误。[原始报告](40-rename-overwrite-atomicity-200x1m-report.json)包含逐次观察。

这与老项目参考用例的轮数和数据量一致；运行环境使用 `test:local-read-off` Profile 和 10 秒 `bounded-convergence` 契约。其他缓存 Profile 尚未验收。

早期两次框架错误运行的 `Quarantined` 命名空间已在同一配置的临时 Managed 挂载上清理。RunID 分别为 `db087ca774b34d632e6370cc0ae5eb1b` 和 `18e08cccf1158d4d180c46af9ef31b31`。清理前核对各 RunID 下只有报告所指的 InstanceID；第一处只有 `target`、`staged` 两个 64 KiB 普通文件，第二处只有 `target` 一个 64 KiB 普通文件。三个文件的内容均与对应测试轮次的确定性 payload 完全一致。清理后再次通过新建的同配置 Managed 挂载核对，两个 RunID 目录均返回 `ENOENT`；用于检查的客户端也已停止。
