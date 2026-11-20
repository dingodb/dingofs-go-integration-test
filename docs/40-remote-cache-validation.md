# 40 集群远程缓存读取路径验收（2026-09-24）

当时使用独立的远程缓存配置；该场景现已合并到 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 的 `remote-cache-read` 组。在 `10.220.32.40` 以 `dingofs` 用户运行独立 Managed 客户端，借用现有 `client-gn-auto` 缓存组。客户端二进制版本为 `main-f018b8dc2`，测试程序 helper 协议为 6。`plan` 返回 `cache.remote_read: READY`。

首次运行使用 15 秒健康时限，组准备阶段报 `helper handshake: context deadline exceeded`。客户端日志显示 FUSE 挂载先出现，客户端约 19 秒后才完成初始化。资源日志记录了停止动作，进程和挂载检查均无残留。只将本示例的 `health_timeout` 调到 60 秒后重跑；没有修改正在运行的已有客户端或缓存组。

第二次运行退出码为 0，`cache.remote_read` 为 `PASS`。原始报告见 [40-remote-cache-report.json](40-remote-cache-report.json)，远端运行目录为 `/home/dingofs/dingofs-test/results/bf07a030b0c718e0d68dbf4068ce9003`。

| 校验 | 结果 |
| --- | ---: |
| 写入与两次直接读取内容 | 65,536 字节，均通过 |
| 静默期远程/本地相关计数器增量 | 均为 0 |
| 测量读取远程范围字节增量 | 65,536 |
| 测量读取命中 / miss 增量 | 2 / 0 |
| 测量读取本地 cache load 字节增量 | 0 |
| 整段测量读取命中率 | 100% |
| 测试文件删除、客户端停止 | 通过 |

通过后资源日志记录 `stopped`，对应 PID `276229` 已不存在，专用挂载路径也不再是挂载点。这些结果与旧项目“远程缓存读取应命中且内容正确”的预期吻合，并使用整段计数器增量替代旧项目最后一个活跃采样行的命中率。客户端 `.stats` 不提供服务端对象存储 GET 总计数；本次结果不能证明缓存服务端未回源，也没有覆盖故障恢复、淘汰或并发读取。
