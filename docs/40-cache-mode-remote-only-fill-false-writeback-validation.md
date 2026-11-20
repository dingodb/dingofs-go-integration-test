# 40 集群 remote-only fill=false writeback 路径验证（2026-10-15）

`cache-mode-remote-only-fill-false-writeback` Suite 的 `plan` 显示三项 READY，借用缓存组三个预期成员在线。构建与配置独立部署在 40 节点 `/home/dingofs/dingofs-test/cache-mode-20261015-r1/`，实跑 RunID 为 `1631e7da046ec3ef5c5cad26c04ed63b`；`fs.smoke`、`data.overwrite`、`cache.remote_writeback_read` 均 PASS，Suite 完整通过。[原始报告](40-cache-mode-remote-only-fill-false-writeback-report.json)保存在本目录。

专项用例写入 64 KiB 时，远程 put/stage 计数增加 65,536 字节，本地 stage/cache 均未增加。两次直接读取各校验 65,536 字节完整内容，远程读取各增加 65,536 字节、客户端 hit 各增加 2，miss 和本地加载均未增加。组状态 Closed，PrepareCount=1、CloseCount=1，无清理错误。

客户端 hit 不能证明缓存节点内部未回源；当前未断言 S3 GET/PUT 或服务端 `used_bytes`。数据量小于旧用例的 50 MiB。

## 客户端对象存储路径补充验收

r3 构建使用同一正式 Suite 实跑，RunID `382f01ac02ad8124b33cb79718ba27b2`，三项均 PASS，组正常 Closed。[补充原始报告](40-cache-mode-remote-only-fill-false-writeback-s3-report.json)显示专项写入远程 stage 增加 65,536 字节、客户端对象存储 GET/PUT 均为 0；两次直接读取各从远程组返回 65,536 字节，整个读取窗口客户端对象存储 GET/PUT 均为 0。

这证明客户端在这些窗口未直接访问对象存储；远程缓存服务上传和内部回源不属于该客户端计数器，仍需服务端证据。数据量和缓存节点 `used_bytes` 尚未按旧用例验收。
