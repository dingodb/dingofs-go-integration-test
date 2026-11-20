# 40 集群缓存路径与 writeback 重挂载验证（2026-10-12）

使用 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 的 `40-dingostore-v12` 严格清单。`rename-overwrite-remote-cache` 与 `rename-overwrite-writeback` 各自管理一组 writer、reader 客户端；同一组中的用例复用相同 Profile 和客户端生命周期。远程缓存组借用的 `client-gn-auto` 三个成员预检均为 `READY`。

## 远程缓存 rename 覆盖

`cache.rename_overwrite_atomicity` 运行 200 轮、每版 1 MiB 的 rename 覆盖；独立 reader 并发读取的 323 次采样均为完整版本。最终版本在一致性窗口内可见，基线、最终与缓存路径读取累计验证 3,145,728 字节。RunID `f750f6b331af85af7f6b13ba5967a063` 为 `PASS`，组状态 `Closed`，执行与清理错误为空。完整[原始报告](40-rename-overwrite-remote-cache-path-report.json)包含计数器快照。

读端 `.stats` 的 1 秒静默窗口内计数器没有变化。随后直接读取最终目标，远程读取字节增加 **1,048,576**，命中增加 **2**，miss 和本地缓存加载均增加 **0**。该测量支持这一次最终版本读取确实经过远程缓存；它不代表 200 轮中每次并发读取都命中远程缓存。

## writeback 下 fsync 与重挂载

`rename-overwrite-writeback` 现在依次运行 `meta.rename_overwrite_atomicity`、`data.fsync_visibility`、`data.remount_persistence`，三者共用 `test:local-writeback` 客户端组。复验 RunID `42982bd083ccb2c9bb2c05c70cbfa9cc` 中，前两项为 `PASS`：rename 并发读取均为完整版本，4 MiB `fsync` 后独立 reader 读到完整内容。

重挂载持久性用例为 `ERROR`，组为 `Quarantined`。writer 和 reader 成功重启后，新 helper 对保留实例的 `.owner` 文件读取返回 `EIO`，因此安全回收校验未通过；[原始报告](40-writeback-remount-fsync-marker-report.json)记录了错误、实例 ID 和重启前后客户端身份。先前 RunID `9961aa82e058a8ef184e11d872769837` 也在同一步失败。第二次运行已在重启前对 `.owner` 执行 `fsync` 并关闭，故该改动未消除故障。第一次失败后另行只读校验显示，保留的 4 MiB `payload` 内容哈希正确，而 `.owner` 在新 writer、reader 挂载上均返回 `EIO`。[日志与源码定位](40-writeback-remount-root-cause.md)进一步确认：两次缺失的远端块仍留在各自旧 writer 的本地 stage 目录，而重启后的客户端使用全新的缓存目录。

两次隔离运行的四个新客户端 PID 均与资源日志中的可执行文件及启动时间匹配；随后仅卸载对应的四个测试挂载，并确认四个 PID 均已退出。两个失败实例的 DingoFS 测试命名空间仍保留，以便定位 `.owner` 的 `EIO`；因标记内容不可读，未对这些命名空间执行删除。严格矩阵会继续把该 writeback 重挂载问题报告为失败。
