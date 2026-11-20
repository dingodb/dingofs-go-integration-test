# Managed Client Runtime Ports Implementation Plan

**Goal:** 以可选端口范围为 managed 客户端分配运行时端口及独立工作目录，兼容固定端口。
**Architecture:** 环境声明 client_runtime.ports.range；省略固定端口的客户端请求动态分配。运行器在执行 Group 前通过本机/远程 helper 预留整个 Group 的端口，启动前交接 socket，但保留主机上的占用记录，正常关闭后释放。断连或清理不确定时保留记录。调度只放宽动态客户端的固定绑定/根目录冲突，其余独占条件不变。
**Tech Stack:** Go、现有 SSH/helper、JSON protocol、TCP sockets、专用本地端口占用记录。

## Scope and rules
- environment.client_runtime.ports.range: [start,end]，1024..65535，显式启用；旧配置不改变。
- Group 中的固定端口优先，不能自动改号。动态分配排除配置中的固定客户端/缓存端口。
- 全组准备端口后才启动客户端；资源不足明确失败并撤销已完成的预留，不等待形成死锁。
- 在目标主机分配，别名通过同主机的共享占用记录协调。跨用户必须另行共享协调或使用互不重叠范围。
- socket 交接到客户端不是原子 FD 继承；外部程序竞争导致启动失败时按原逻辑回滚，不把未知错误当作端口冲突重试。
- 重启期间保持端口记录到 Group 结束；清理失败不释放。remote_cache 生命周期不改。
- plan 仅展示范围、不预留端口；run 记录实际端口、运行目录和租约信息。

## Tasks
- [x] 端口预留服务：本机和 SSH 相同协议，严格范围/身份检查、全组失败回滚、handoff/release/断连保留。
- [x] 配置与校验：显式范围、fixed 优先、禁止 attached，旧配置兼容。
- [x] Runner：按组分配、独立目录、实际配置报告、结束时安全释放、保留调度限制。
- [x] 覆盖并发、耗尽、占用、别名等价机制、异常保留、固定兼容和计划无副作用测试。
- [x] 添加双组并发示例及文档，跑相关回归并独立审查。

不部署远程程序或执行现场负载。当前不是 Git 仓库，不创建工作树或提交。

## 完成与验证

- 显式 environment.client_runtime.ports.range；旧固定配置保持原样。新增 examples/dynamic-client-ports 双组双客户端示例。
- 主机本地 O_EXCL 记录与 IPv4/IPv6 socket 协调；分配及正常释放同步目录。交接后不确定状态保留，含异常恢复说明。
- 两次独立审查通过；审查指出的 SSH internal entrypoint 白名单已修复并以别名测试验证。
- 完整 go test ./... 首轮通过（cases/executor 包较耗时）。中途回归因外部套件重命名失效；其引用同步后最新 config/runner 全包通过，没有还原外部修改。
- 相关竞态测试、动态并发、重挂载保持、清理不确定时保留、计划基础配置预览及固定兼容测试通过；最后端口日志/同步改动另跑针对性回归。
- CLI 构建使用 -buildvcs=false（当前目录无可用 Git 元数据），示例离线 validate 通过。未部署 helper、未连接真实集群进行 FUSE/SSH 验收。

Ruling: 外部进程抢占交接窗口时不自动重试；先确保动态端口监听归属到正确 PID，失败使用既有回滚。没有可靠错误分类时重试会掩盖其他启动错误。
