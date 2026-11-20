# 40 集群删除后同路径重建可见性验收（2026-10-10）

在节点 `10.220.32.40` 以 `dingofs` 用户运行 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 的三个 `data.unlink_recreate_visibility` 组。每组启动两个独立的 Managed `main` 客户端，窗口为 10 秒，契约为 `bounded-convergence`，配置清单版本为 `40-dingostore-v6`。测试程序 SHA-256 为 `f0474e4fbbd26b6ae69ec2c84cb4de2540715eae10d4833d5edfa333d41c6ac7`。

三个组的 `plan` 均返回 `READY`。远程缓存组预检确认 `client-gn-auto` 的 `10.220.32.40:50020`、`10.220.32.41:50020` 和 `10.220.32.42:50022` 三个预期成员在线且权重均为 100。

| 测试组 | writer / reader Profile | RunID | v1 可见 | 删除 v1 可见 | v2 可见 | 最终删除可见 | 结果 |
| --- | --- | --- | ---: | ---: | ---: | ---: | --- |
| `unlink-recreate-no-read-cache` | `test:local-read-off` / `test:local-read-off` | `7d897d92ab80d6e9b54eaa9a62022727` | 15.359 ms | 1.028 s | 11.407 ms | 1.024 s | PASS |
| `unlink-recreate-local-read-cache` | `test:local-read-on` / `test:local-read-on` | `eda561ca1a524fb70b9a66ac207b7143` | 15.025 ms | 1.029 s | 11.235 ms | 1.024 s | PASS |
| `unlink-recreate-remote-cache` | `test:local-read-off` / `remote-cache-fill` | `58ce1b2c0d9d84fa9a9da02e8e733b24` | 46.518 ms | 1.034 s | 9.516 ms | 1.027 s | PASS |

每组完整校验 v1、v2 各 65,536 字节，累计校验 131,072 字节。写端删除 v1 后，读端先确认路径不存在，再由写端在相同路径发布 v2；三种 Profile 下读端均读到完整 v2，没有持续返回删除前的 v1。原始报告分别为：[无读缓存](40-unlink-recreate-no-read-cache-report.json)、[本地读缓存](40-unlink-recreate-local-read-cache-report.json)和[远程缓存](40-unlink-recreate-remote-cache-report.json)。

三次运行的组状态均为 `Closed`，PrepareCount 和 CloseCount 均为 1，没有执行或清理错误。事后检查 `/home/dingofs/dingofs-test/work` 下没有测试挂载或客户端进程残留。

## 判读边界

- 结论是三个指定 Profile 在当前集群与 10 秒 `bounded-convergence` 契约下通过，不等同于首次观察即满足 `close-to-open`。
- 远程缓存组证明使用 `remote-cache-fill` 的读端最终获得正确内容；本用例没有像 `cache.remote_read` 一样建立静默指标窗口，因此不能据此断言 v1 或 v2 的具体读取确实命中远程缓存。
- 当前数据量为每版 64 KiB，尚未覆盖 4 MiB、大文件、多轮循环、并发 unlink/create、跨节点或故障恢复。
