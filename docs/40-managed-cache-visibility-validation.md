# 40 集群双客户端远程缓存可见性验收（2026-09-24）

在节点 `10.220.32.40` 以 `dingofs` 用户运行统一的 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml)。新增 `remote-cache-visibility` 组在同一 `dingofs-main-auto` 文件系统上创建两个独立的 `main` 客户端挂载。写端不选缓存组，读端借用 `client-gn-auto`；两个客户端分别使用 `11021` 和 `11022` 作为 dummy server 端口。`plan --group remote-cache-visibility` 返回两项 READY，借用组的三个成员均在线且权重为 100。

单独运行该组时，`data.overwrite_visibility` 和 `cache.remote_overwrite_visibility` 均为 PASS。[单组原始报告](40-managed-cache-visibility-report.json)记录了两次覆盖写可见性检查和读端缓存指标。读端在写端发布 v2 后读到完整 v2；再次直接读 v2 的测量窗口中，远程读取字节增加 65,536、命中增加 2、miss 为 0、本地 cache load 为 0，命中率为 100%。

随后运行全部四个组，[完整原始报告](40-managed-cache-matrix-report.json)记录 7 项 PASS，运行 ID 为 `480b49eecd9d67b25cf9ec9e076bee20`。四组均为 `Closed`，各准备和关闭一次，没有运行或清理错误。新增组两个客户端的挂载设备分别为 `0:141` 与 `0:234`，均指向 `DingoFS:dingofs-main-auto`；资源日志记录 PID `372927` 与 `373407` 已停止，事后 `ps` 未发现这两个进程，两个专用路径均不再是挂载点。完整运行中的缓存专项测量增量同样为远程字节 65,536、命中 2、miss 0、本地加载 0。

首次试运行发现两个客户端默认使用同一个 `10000` 端口，第二个客户端启动失败；现已通过 YAML 中不同的 `dummy_server_port` 解决。第二次试运行的普通覆盖写检查通过，但读端直接读被旧的“只能读本 actor 创建的文件”规则阻断。现允许加入本次专属实例目录的只读 reader 直接读取 writer 创建的普通文件，并用符号链接反例测试保护路径边界。第二次失败运行保留的专属测试目录在核对内容后已删除并确认不存在。最终单组及完整矩阵均通过。

最终源码运行 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...` 和 `go build -buildvcs=false ./...`，全部通过。

本次结果证明同机两个独立客户端在 10 秒契约内看到新版内容，且新版数据的一次直接读取经过远程缓存命中路径。客户端聚合指标无法证明缓存服务端从未回源，也不覆盖跨节点并发、成员故障或淘汰。
