# 40 集群读端元数据缓存隔离验证

日期：2026-09-24。使用 [统一环境 YAML](../configs/.legacy/40-dingostore.yaml) 的 `consistency-reader-metadata-cache-off` 组，写端继续使用 `test:local-read-off`，读端使用独立的 `test:metadata-cache-off`。客户端均为 `main`，使用不同 Managed 挂载，不借用远程缓存组。只运行 `meta.rename_visibility`，窗口 10 秒，契约 `bounded-convergence`。配置清单版本 `40-dingostore-v4`。

## 对照结果

| 读端实际启动参数 | rename 结果 | 旧路径 `stat` 与目录观察 |
| --- | --- | --- |
| 原基线：FUSE 属性/目录项 TTL 各 1 秒、readdir 缓存开启；VFS dentry/inode TTL 各 10 秒 | FAIL | 旧名 10 秒仍可 `stat`，目录列表仅有新名。[原基线报告](40-first-consistency-final-report.json) |
| 仅关闭 FUSE 层：FUSE TTL 均为 0、readdir 缓存关闭；VFS TTL 仍各 10 秒 | FAIL | 88 次观察至 10.015 秒，旧名仍可 `stat`，目录和新名正确。[FUSE 层对照报告](40-metadata-cache-isolation-report.json)，RunID `c179583dd8fc367cc831705ce709ea42` |
| 同时关闭 FUSE 与 VFS 层：FUSE TTL 为 0、readdir 缓存关闭；VFS dentry/inode TTL 均为 0 | PASS | 第 1 次改名后观察（35 毫秒）即得到旧名不存在、新名和目录正确；删除后首次查询也显示不存在。[完整关闭报告](40-metadata-cache-isolation-final-report.json)，RunID `850ce726d695b04585596c03157221dd` |

相同配置重复运行一次仍为 PASS，改名后首次观察约 31 毫秒，旧名不存在；删除后首次查询约 4 毫秒即不可见。[重复运行报告](40-metadata-cache-isolation-repeat-report.json)，RunID `cce8a1585af2d228eae8634988346834`。

上述参数来自各次运行的 `*-reader-observed.json`，是客户端启动日志中的实际值；[已筛选的启动参数证据](40-metadata-cache-observed-flags.json)只保留本次对照所需字段。最终运行写端仍为 FUSE `1/1/true`、VFS `10/10`。三种对照配置的数据缓存设置均为 `cache_store=disk`、`enable_cache=false`、`enable_stage=false`。`plan --group consistency-reader-metadata-cache-off` 返回 `READY`，无错误。

这组结果说明**仅将 FUSE 层 TTL 设为 0 不足以消除本次旧路径陈旧观察；再关闭读端 VFS 元数据缓存后，该用例通过**。它支持继续检查 VFS dentry/inode 缓存的失效或 TTL 行为，但一次同时更改两个 VFS TTL，尚不能区分是哪一个字段起主要作用，也不能据此认定服务端无问题或完整 `close-to-open` 契约通过。旧项目的“无缓存”挂载还关闭了 direct I/O、keep cache 等参数，此处只控制上述元数据缓存字段。

## 验证与资源

本地 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...` 和构建通过。最终二进制 SHA-256 为 `ae564ea82c740a5f7516bfe24c3d6e09df327b3bc2e519100aae093501ab467b`。

两次完整关闭运行的组状态均为 `Closed`，PrepareCount、CloseCount 均为 1，报告无执行或清理错误；对应资源日志记录 writer 与 reader 均已停止。首次完整关闭运行的资源日志为 `/home/dingofs/dingofs-test/results/850ce726d695b04585596c03157221dd/f531efdee38987e9cc26663b24f23267-resources.json`。此次只验收对照组，不代表 40 集群完整七组矩阵通过。
