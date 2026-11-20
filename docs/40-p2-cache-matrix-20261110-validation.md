# 40 集群 P2 缓存矩阵验收（2026-11-10）

在 `dingofs-main-auto` 上使用两个独立 Managed 挂载，按[缓存矩阵套件](../configs/suites/managed/dual-client-modes.yaml)分别运行本地磁盘读缓存、远程共享缓存和 writeback 三组。为使一组失败不遮挡其他组，三组分别执行；因此结果是三个 Group 的独立验收，不声称一次 `dual-p2-cache-matrix` Suite 完整运行。程序部署在 `/home/dingofs/dingofs-test/p2-acceptance-20261110-47632c9d5753`，SHA-256 为 `47632c9d5753384512173e5de2fa700f7ca512186d89aada35dbad61be07b2ec`。

[预检](40-p2-cache-matrix-20261110-reports/plan.json)中 9 个实例均为 READY；远程缓存组的 3 个预期成员在线。三个原始报告及阅读版报告分别为[本地读缓存](40-p2-cache-matrix-20261110-reports/local-read-report.md)、[远程共享缓存](40-p2-cache-matrix-20261110-reports/remote-shared-report.md)、[writeback](40-p2-cache-matrix-20261110-reports/writeback-report.md)。

| Profile | RunID | 稀疏写 | 双端定位写 | 并发目录变更 | Group |
| --- | --- | --- | --- | --- | --- |
| 本地磁盘读缓存 | `b916a13c4566f1fd76a9ee1e1c749afb` | PASS | PASS | PASS | Closed |
| 远程共享缓存 | `3c527bb8ff598b1a6a4301bd372cad86` | PASS | PASS | PASS | Closed |
| writeback | `176862834a1fde5e250f02c09f33eb16` | PASS | PASS | PASS | Closed |

三份报告均无运行或清理错误。本地与远端报告 SHA-256 逐份一致；现场审计未发现本轮 Session 的客户端进程、测试挂载或 11135/11136 端口监听残留。远程共享缓存组使用借用的 `client-gn-auto` 成员，本轮未修改成员配置或生命周期。

控制端 `go test ./... -count=1` 全部通过；生成用例目录和 Suite 覆盖文档的 `--check` 通过。

此矩阵验证了三个 P1 场景在上述三种配置中的一次执行结果。它不构成缓存命中率、故障恢复或长期稳定性结论。
