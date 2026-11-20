# 40 集群负目录项预热后改名发布验收（2026-10-10）

验收用例为 `meta.negative_dentry_rename_publish`，使用 [专用 Managed 配置](../configs/.legacy/40-negative-dentry-publish.yaml)，执行节点 `10.220.32.40`，用户 `dingofs`，文件系统 `dingofs-main-auto`，MDS `10.220.32.42:26900`。writer/reader 使用两个独立的 `main/dingo-client` 挂载，不选择远程缓存组。每组窗口 10 秒，契约 `bounded-convergence`，配置清单版本 `40-negative-dentry-publish-v1`。

测试程序 SHA-256：`294c7fb5c32ff45956b2fc1927018d327417e49ea60a40face432f9bb6b10b11`，本地与远端一致。程序和配置保存在节点 40 的 `/home/dingofs/dingofs-test/negative-publish-294c7fb5/`，未替换既有测试程序。两个组的预检均为 READY。

| 运行 | writer / reader Profile | 发布可见时间 | 删除可见时间 | 结果 |
| --- | --- | ---: | ---: | --- |
| 默认元数据缓存 | `test:local-read-off` / `test:local-read-off` | 23.139 ms（首次） | 9.203 s（第 91 次） | PASS |
| 关闭读端元数据缓存 | `test:local-read-off` / `test:metadata-cache-off` | 27.284 ms（首次） | 4.023 ms（首次） | PASS |
| 默认元数据缓存重复 | `test:local-read-off` / `test:local-read-off` | 18.269 ms（首次） | 9.257 s（第 91 次） | PASS |

每次用例均通过 15 项检查，完整校验 65,536 字节。初始目标 stat 返回 ENOENT；rename 返回后首次观察即看到旧路径消失、新目标的大小、权限、目录项、读取长度与完整内容正确。两个运行的 RunID 分别为 `38eee75b4225a6af46f23bb50ebdda29` 和 `75ccec9dc35b5cfcc5793d9a67e05c1a`。原始证据：[首次两组报告](40-negative-dentry-publish-report.json)、[默认缓存组重复报告](40-negative-dentry-publish-repeat-report.json)。远端原件位于 `/home/dingofs/dingofs-test/results/<RunID>/report.json`。

## 参数与资源证据

[实际读端启动参数](40-negative-dentry-publish-observed-flags.json)来自本次 `*-reader-observed.json`，观测范围为启动时日志。默认读端 FUSE 属性/目录项 TTL 为 1 秒、readdir 缓存开启，VFS dentry/inode TTL 为 10 秒；对照读端这些 TTL 均为 0，readdir 缓存关闭。两者数据缓存均为 `cache_store=disk`、`enable_cache=false`、`enable_stage=false`。

全部三个组状态为 Closed，PrepareCount 和 CloseCount 均为 1，没有执行或清理错误。资源日志确认两端挂载均为 `fuse.dingofs`、Source 为 `DingoFS:dingofs-main-auto`，同组挂载 ID 和设备号不同。六个专用客户端 PID（661848、662212、662717、663118、664177、664564）均已不存在，系统挂载表没有三个测试 Session 的挂载残留。配置和本地报告均保留，便于复查。

## 结论边界

- 当前指定 Profile 在 10 秒限时收敛契约下通过。默认缓存组删除后约 9.2 秒仍有陈旧存在观察，接近窗口上限；这不是完整的 `close-to-open` 验收。
- 同时关闭读端 FUSE/VFS 元数据缓存后删除首次观察正确，但本次同时改变多个参数，不能据此确定具体缓存字段或排除其他原因。
- stat 返回 ENOENT 证明执行了负查询，不证明内部一定启用了负目录项缓存。用例检查 rename 返回后的可见性，不证明并发 rename 原子性。
- 每次数据量为 64 KiB；未覆盖跨节点、并发发布、目录树、故障恢复或远程缓存路径命中。本次不代表 40 集群完整矩阵通过。

本地实现已通过全量单测、Race、Vet、构建和生成文档检查。首次远端预检曾因 sudo 切换用户后工作目录不可访问而返回 `stat .: permission denied`，改为从专用验收目录执行后预检和两次运行均成功；该启动问题未记作文件系统用例失败。
