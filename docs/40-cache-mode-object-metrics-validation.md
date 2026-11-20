# 40 集群缓存模式对象存储观测可行性（2026-10-15）

`dingo fs stats` 的 object get/put 列分别读取客户端 `.stats` 的 `dingofs_block_read_block_bps_total_count` 和 `dingofs_block_write_block_bps_total_count`。本框架将这两个累积字节指标加入受监督 helper 的 `.stats` 白名单，按绑定挂载身份读取，不依赖 CLI 的定时采样。目标客户端版本为 `main-f018b8dc2`。CLI 的 100 ms 采样在目标版本触发整数除零；1 秒采样在短用例中无法可靠区分各操作，因此没有接入判定。

无缓存组在写前、读前检查静默窗口；缺指标、重复指标、版本变化、计数器重置或窗口内背景流量均不当作零。`cache.no_cache_read` 的单用例探针和正式三项 Suite 均看到 64 KiB PUT、64 KiB GET，客户端缓存计数器为零。两个 remote-only writeback 组均看到 64 KiB 远程 stage 写入、两次 64 KiB 远程读取，客户端对象存储 GET/PUT 在这些窗口为零。三组正式报告及 RunID 分别见[无缓存](40-cache-mode-no-cache-validation.md)、[fill=false writeback](40-cache-mode-remote-only-fill-false-writeback-validation.md)、[fill=true writeback](40-cache-mode-remote-only-fill-true-writeback-validation.md)。

这些对象存储指标属于客户端进程，不能观察远程缓存服务上传或内部回源。缓存节点 `used_bytes` 是借用的共享缓存组的节点占用；其他客户端写入、异步上传和淘汰均能改变该值，没有按测试文件归因的指标，因此当前不能作为严格逐用例 PASS 条件。旧用例的 50 MiB 负载也不能直接套用：当前 `Supervisor.readFile` 对一次完整读取设有 16 MiB 上限，需另设计有界流式读取和内容校验。保留 `-config-v1` 覆盖标识，待这两项具备可审计的证据后再评估提升。
