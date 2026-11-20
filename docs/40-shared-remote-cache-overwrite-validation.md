# 40 集群双端共用远程缓存组覆盖写验收（2026-09-24）

在节点 `10.220.32.40` 以 `dingofs` 用户运行统一的 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml)。新增 `remote-cache-shared-overwrite` 组启动两个独立的 `main` Managed 客户端，分别使用 dummy server 端口 `11023`、`11024`，都以 `remote-cache-fill` Profile 借用现有 `client-gn-auto`。运行前 `plan --group remote-cache-shared-overwrite` 返回 READY，缓存组的三个预期成员均在线且权重为 100。

新用例 `cache.remote_shared_overwrite_visibility` 先让读端直接读取 v1 并取得远程缓存命中基线，再由写端覆盖为 v2；读端在 10 秒窗口内看到完整 v2 后，再次测量远程缓存路径，最后检查删除可见性。[单组原始报告](40-shared-remote-cache-overwrite-report.json)的运行 ID 为 `81ac1f381cd6d05dbba3dab7de2a2bae`，用例 PASS，内容校验累计 262,144 字节。`cache_path_baseline` 和 `cache_path` 都为 PASS；两段测量各增加远程读取字节 65,536、命中 2、miss 0、本地加载 0，命中率均为 100%。

资源日志中，读端 PID `413974`、挂载 ID `498`、设备 `0:141`；写端 PID `414924`、挂载 ID `970`、设备 `0:234`。两者都指向 `DingoFS:dingofs-main-auto` 的根目录。组状态为 `Closed`，准备与关闭各一次，无运行或清理错误；事后检查两个 PID 均不存在，两个专用目录均不是挂载点。

随后运行更新后的五组统一矩阵。[完整原始报告](40-shared-remote-cache-matrix-report.json)的运行 ID 为 `dcf5d0cd33a5b300ae7f1d02c022951d`，八项用例全部 PASS；五组均为 `Closed`，每组准备与关闭各一次，没有运行或清理错误。新用例在完整矩阵中的两段路径证据同样各为远程字节 65,536、命中 2、miss 0、本地加载 0。

本地源码通过 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...` 和 `go build -buildvcs=false ./...`。新增配置测试还验证写端缺远程填充 Profile、两端引用不同缓存组时拒绝运行。

本次验证了 64 KiB 的顺序覆盖写与两个独立客户端的远程缓存路径。旧项目同类用例使用 4 MiB 数据；当前尚未覆盖该数据量、并发写读、跨节点、故障恢复或淘汰。客户端 `.stats` 不能证明缓存服务端从未回源。
