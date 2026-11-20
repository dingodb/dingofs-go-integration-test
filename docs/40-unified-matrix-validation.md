# 40 集群统一 YAML 验收（2026-09-24）

本记录是加入双客户端组前的五项验收；新增组后的七项完整结果见[后续验收](40-managed-cache-visibility-validation.md)。

使用 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 在 `10.220.32.40` 以 `dingofs` 用户运行 `plan` 和完整 `run`。同一环境 YAML 包含三个测试组；两个本地读取组使用 `v1` 客户端，远程缓存组通过 `groups[].client_binary` 使用 `main` 客户端。借用已有 `client-gn-auto` 缓存组，其三个预期成员均在线且权重为 100。缓存组及现有客户端未作改动。

| 测试组 | 场景 | 结果 |
| --- | --- | --- |
| `local-read-off` | `fs.smoke`, `data.overwrite` | 2 PASS |
| `local-read-on` | `fs.smoke`, `data.overwrite` | 2 PASS |
| `remote-cache-read` | `cache.remote_read` | 1 PASS |

远程缓存组测量窗口的远程读取字节增量为 65,536，命中增量为 2，miss 和本地缓存加载字节增量均为 0，命中率为 100%。完整原始报告见 [40-unified-matrix-report.json](40-unified-matrix-report.json)，远端运行目录为 `/home/dingofs/dingofs-test/results/c2099bfd90934d34b27dedbea7096167`。报告中三个组均为 `Closed`，没有运行或清理错误。资源日志中的三个客户端 PID `330444`、`331014`、`331523` 已不存在，三个专用路径均不再是挂载点。

`plan --config /tmp/40-dingostore.yaml --group remote-cache-read` 也单独返回 `cache.remote_read: READY`，并核验上述缓存组成员。统一配置的 `health_timeout` 为 60 秒；实测 `main` 客户端初始化用时约 19 至 24 秒，本地组共用这个超时上限。

本次验证覆盖专用客户端的远程缓存读取命中及内容正确性。客户端计数器无法证明缓存服务端没有回源；多客户端并发、缓存故障恢复和淘汰仍未覆盖。
