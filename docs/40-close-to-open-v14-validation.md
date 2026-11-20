# 40 集群 close-to-open 验证

2026-10-12，在 `40-dingostore-v14` 的 `consistency-baseline` 无缓存双客户端组中，`plan` 显示五项均为 `READY`。新用例 `data.close_to_open_visibility` 在完整组运行中 `PASS`：writer 写入 16 MiB、`fsync+close` 后，reader 首次重新打开即读到完整内容，文件尺寸和 mtime 与写端一致。完整组[报告](40-close-to-open-v14-report.json)中，组状态为 `Closed`，无执行或清理错误；旧用例 `meta.rename_visibility` 因 reader 在 10 秒窗口内仍看到旧路径而 `FAIL`，其他四项 `PASS`。

随后使用只选新用例的临时 YAML 再运行相同 Managed 配置，[独立报告](40-close-to-open-v14-only-report.json)显示 `PASS`、首次观察成功、完整内容校验 16,777,216 字节、六项检查均通过；组 `Closed`，无执行或清理错误。正式配置仍保留五项严格必测清单。

本场景验证正常运行期间的关闭后可见性，不涉及断电或故障恢复。

随后以最终协议版本 13/r11 和仅选该用例的临时配置，分别在本地读缓存、共享远程缓存、writeback 三组运行。三组均首次观察 `PASS`，各验证 16,777,216 字节，组正常 `Closed`，无执行或清理错误。原始报告：[本地读缓存](40-close-to-open-v14-local-read-cache-report.json)、[共享远程缓存](40-close-to-open-v14-remote-shared-cache-report.json)、[writeback](40-close-to-open-v14-writeback-report.json)。这三种模式已纳入正式配置的 `40-dingostore-v15` 严格必测清单。writeback 的通过仅表明本场景中的跨客户端可见性，不代表上传完成或重启后持久性。

最终 `40-dingostore-v15` 配置在 40 集群执行完整 `plan`：28 项全部 `READY`，借用的远程缓存组成员均在线。未对 v15 的全部用例做完整回归；本次集群执行聚焦新用例及第一次无缓存完整组运行。
