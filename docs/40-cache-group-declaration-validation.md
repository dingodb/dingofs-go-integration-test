# 40 集群缓存组声明与预检验收（2026-09-24）

当时使用独立的远程缓存配置；现在这份声明位于统一的 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 中。顶层 `cache_groups.client-gn-auto` 声明归属 `borrowed`，预期成员为 40:50020、41:50020、42:50022。该组不由测试程序创建或修改。`plan` 通过 `dingo cache member list --group client-gn-auto --format json` 查询实际状态，返回 `cache.remote_read: READY`；三个端点均在线、权重均为 100。

同一配置的 `run` 在启动专用客户端前再次查询，并以退出码 0 完成 `cache.remote_read: PASS`。完整的[运行报告](40-cache-group-declaration-report.json)同时记录缓存组声明、实际成员和缓存路径证据。运行 ID 为 `b95a184221a66fca3c9757df5f8e5e9e`：测量读远程范围字节增加 65,536，命中增加 2，miss 与本地 cache load 增量均为 0，命中率 100%，内容与删除检查全部通过。

资源日志记录专用客户端 PID `307834` 已停止；独立检查确认该 PID 不存在，挂载路径已卸载。预检只是一次控制面快照，不能保证成员在整个用例期间始终在线；读取路径仍以用例自己的 `.stats` 增量核验。本次没有验证缓存服务端是否回源，也没有管理缓存组成员。
