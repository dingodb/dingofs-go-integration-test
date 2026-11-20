# 严格 CTO 变更覆盖与现场验证（2026-11-06）

已实现四类严格 CTO 场景，接入现有四种缓存模式。40 集群独立候选现场 **24 PASS**：原有 8 个实例、新增 16 个实例；四组均 Closed，无运行或清理错误。结果只覆盖本次候选和有限样本，不代表任意并发历史或崩溃持久性均正确。

## 覆盖及断言

| 新场景 | 基线 v1 | 仅 close 发布 v2 | fsync+close 发布 v3 |
|---|---|---|---|
| `data.close_to_open_shrink_visibility` | 1 MiB | truncate 至 256 KiB | truncate 至 64 KiB |
| `data.close_to_open_extend_visibility` | 256 KiB | truncate 扩展至 1 MiB | truncate 扩展至 2 MiB |
| `data.close_to_open_append_visibility` | 64 KiB | O_APPEND 追加 32 KiB | O_APPEND 再追加 32 KiB |
| `data.close_to_open_chunk_visibility` | 64 MiB + 64 KiB | 在 64 MiB−2048 偏移写 4096 字节 | 在 64 MiB−1024 偏移写 4096 字节 |

每个场景都先由 reader 完整读取基线并稳定观察，再进行真实原地变更；预期内容由 seed 和变更计划生成，覆盖未修改前缀/后缀、扩展零区与重叠 patch，不从目标文件反推。

reader 的每一代首次独立打开必须获得完整 SHA256 和精确长度，随后验证 stat 的大小、mtime、文件类型及预期 EOF 位置再读 1 字节返回空。首次陈旧内容、长度或 ENOENT 立即 FAIL，不进入重试；首次正确后继续有限的 200ms 稳定采样，任何回退 FAIL。保留 10 秒首匹配窗口和默认缓存参数。

跨 chunk 文件超出原 ReadFile 的 16 MiB 上限，因此新增专用 `digest_first_open` 操作：固定父目录后以只读、O_NOFOLLOW、O_NONBLOCK 打开叶子，完整有界读取至 EOF，再查询目标属性验证文件类型。不能复用旧 DigestFile 的读取前 Lstat/fstat，否则可能提前刷新 FUSE 缓存而掩盖首次打开的问题。已有 DigestFile 语义保持。

mutation 请求有界、只接受 writer 已拥有且身份未变的常规文件，真实执行 truncate/O_APPEND/pwrite。仅 close 模式不调用 fsync；同步模式在同一 FD 上先 fsync 后 close。操作、同步和关闭错误均传播，丢响应记 Unknown 且不重试。操作事件保留类型、大小/偏移、写入长度和 Sync 边界，不保存数据内容。协议升至 17、构建标识 r15，旧 helper 握手拒绝。

## 现场结果

| 缓存模式 | 原有 2 场景 | 新增 4 场景 | 合计 |
|---|---:|---:|---:|
| 无数据缓存 | 2 PASS | 4 PASS | 6 PASS |
| 本地读缓存 | 2 PASS | 4 PASS | 6 PASS |
| 共享远程缓存 | 2 PASS | 4 PASS | 6 PASS |
| writeback | 2 PASS | 4 PASS | 6 PASS |

- RunID：`0e315e6aae50b6c8367f4a513001d4c1`。
- 新增实例的 16 次 close-only、16 次 fsync+close 变更都得到确认；48 个 v1/v2/v3 首轮观测均通过。最慢首轮完整观测 **966.464298ms**，包含摘要、属性与 EOF 检查成本。
- 每个新增实例的首次 reader 事件顺序核对为 `digest_first_open → stat → read_at`；48 个阶段均有后续至少 200ms 稳定观察。
- 8 个客户端端口的 8 项缓存参数均现场核对；另 8 份启动时实际缓存模式 flags 与各自渲染配置一致。inode/dentry TTL=10s，FUSE attr/entry=1s，readdir/keep_cache/auto_inval_data=true，direct_io=false。四种模式均适用，无跳过。
- 本轮测试进程/helper、挂载、监听端口、活跃客户端身份均清空；原三个挂载逐项保持。共享客户端未替换，借用的远程缓存组未修改。

新测试器 SHA256：`0beafee545bb06ba5bb91873f82b6753ff6e91a4448bda4b1598983aac24e983`。
产品候选 SHA256：`d7cd21cf7979ec726e2de1c618a26d228424dd71b57765a59bff406abf15b201`，沿用前轮独立候选。
共享客户端 SHA256：`eae964d831cca2aa75edbf3a894e33c8895dcd1e831eb9fdfa8f7c2fa1c8dab2`。

现场根目录：`/home/dingofs/dingofs-test/strict-cto-mutations-20261106-p_328d2n`，端口 14321–14328；本地工作与完整私有证据：`/tmp/go-auto-strict-cto-20261106-p_328d2n`。

## 本地验证与审查

- 四场景的成功、close-only 首次陈旧、fsync+close 首次陈旧、摘要错误、属性错误、EOF 多字节、稳定阶段回退、发布失败均覆盖。真实 helper 测试覆盖 mutation 内容/长度、无效请求、丢响应 Unknown/不重试、ENOENT 保留；发布单测覆盖 fsync/close 错误及安全拒绝。
- 四场景另经真实双 helper 的附加环境集成测试通过，核对 runner 绑定和事件顺序。这些是本地文件系统 fixture，不计入 24 个 DingoFS 现场实例。
- `go test ./...` 最终仅有两个既有 POSIX HTTP 监听测试受本地 sandbox EPERM 阻断，其余包通过；完整 POSIX 测试二进制在远端执行 PASS。不能把本地全套记为通过。
- 相关 cases race 通过（145.252s）；executor 与 POSIX race 复验通过（84.825s / 1.064s）。初次 race 中，大文件真实 helper 集成测试触及测试自身 60 秒总预算；改为 180 秒后通过，产品和场景 10 秒一致性窗口未修改。失败日志保留。
- 全套验证发现并更新了原 CLI 固定场景数和成功 fixture 绑定；生成场景目录已更新且 `--check` 通过。
- 独立审查指出的读取前属性刷新及 ENOENT 被后续探测错误覆盖两项均修复，复审无阻断问题。回归 RED/GREEN 证据保留。
- 原产品目录 17 个用户修改文件哈希保持。28 文件补丁重建后逐文件哈希一致，未写 Git 元数据。

[结果 CSV](40-strict-cto-mutations-20261106-reports/results.csv)、[原始报告](40-strict-cto-mutations-20261106-reports/report.json)、[逐阶段首轮证据](40-strict-cto-mutations-20261106-reports/first-observations.json)、[发布边界事件](40-strict-cto-mutations-20261106-reports/publication-boundaries.json)、[最终审计](40-strict-cto-mutations-20261106-reports/final-audit.json)、[核验摘要](40-strict-cto-mutations-20261106-reports/verification.json)。

[实现补丁](40-strict-cto-mutations-20261106-reports/implementation.patch)、[源码清单](40-strict-cto-mutations-20261106-reports/source-manifest.json)、[脱敏现场证据归档](40-strict-cto-mutations-20261106-reports/live-evidence.tar.gz)及[逐文件清单](40-strict-cto-mutations-20261106-reports/evidence-manifest.json)。归档仅保留指定运行 flags，省略完整 flag 模板；逐文件归档哈希已核对。

## 后续范围

按用户要求跳过此前元数据边界失败复现，那六个历史 FAIL 未被本轮关闭。下一步可以将这四类场景扩展到跨节点，再做客户端崩溃与重挂载恢复；本轮只证明同机独立客户端、健康环境、当前候选下的严格 CTO 样本。独立候选的同步 Open 性能与 MDS 请求成本仍未量化，不据本轮结果直接替换共享部署。

后续已完成40写/42读的跨节点四模式验证，新增16实例全部通过；详见[跨节点严格CTO报告](40-cross-node-strict-cto-20261106-validation.md)。
