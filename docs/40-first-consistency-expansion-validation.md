# 40 集群首批一致性扩展验收

日期：2026-09-24。环境：`configs/local/40-dingostore.yaml` 的 `consistency-baseline` 组；两个独立的 Managed `main` 客户端挂载同一个 `dingofs-main-auto` 文件系统，均使用 `test:local-read-off` Profile。所选契约为 `bounded-convergence`，每次变更最多等待 10 秒。配置清单版本为 `40-dingostore-v2`。

## 本地验证

- `go test -count=1 ./...`：通过。
- `go test -race -count=1 ./...`：通过。
- `go vet ./...`：通过。
- `go build -buildvcs=false -o bin/dingofs-test ./cmd/dingofs-test-runner`：通过；二进制协议版本 7，最终 SHA-256 为 `66cfe0455eb005641f1bc00f9add5c78ab8891484622541a57fb2e1f892579eb`。
- 缺失必测项、按组筛选、首次读取旧数据、旧目录列表、旧截断尾部以及越过收敛窗口的大小观察，均有本地测试。

## 40 集群选定组

执行 `plan --config /tmp/go-auto-consistency.yaml --group consistency-baseline` 返回两个 `READY`，无错误；远端 YAML 是上述 40 集群配置的副本。更新后的二进制执行 `run --config /tmp/go-auto-consistency.yaml --group consistency-baseline`，退出码为 1。

| 用例 | 结果 | 关键证据 |
| --- | --- | --- |
| `meta.rename_visibility` | FAIL | 改名后 90 次观察，读端的旧路径 `stat` 始终返回存在，最后一次为 10.017 秒；与此同时，`readdir` 始终仅有 `[new]`，新路径的 64 KiB 内容、大小和权限正确。失败检查为 `reader-old-absent` 和 `reader-rename-converged`。 |
| `data.truncate_visibility` | PASS | 先读到完整 4 MiB；截断后前两次仍读到旧长度，第 3 次在 0.802 秒读到正确的 1 MiB+1 字节及 EOF，0.808 秒的 `stat` 大小正确；删除在 0.926 秒可见。累计校验 5,242,881 字节。 |

[最终运行报告](40-first-consistency-final-report.json)保留完整检查项与逐次观察，RunID 为 `939d4f1a4890461a1141b7951b256358`。这版已经包含原子 no-replace 改名和写端权限参照，40 集群支持该改名操作。组状态为 `Closed`，PrepareCount 和 CloseCount 均为 1，报告没有执行或清理错误；[资源日志](#资源与范围)记录写端、读端均已停止。首版运行得到相同的 rename FAIL 与 truncate PASS：[首次运行报告](40-first-consistency-baseline-report.json)，RunID 为 `90fe8b5a24b789ebad77b0e4129c07f2`。中间一次基线元数据轮询修正后的实跑也得到相同结论。

### 判读边界

失败准确表述为：**在当前 40 集群 Profile 和 10 秒契约下，读端旧路径的 `stat` 未收敛**。目录列表与新路径观察正确，不能把它写成“改名完全不可见”。本组 `test:local-read-off` 设置 `cache_store: disk`、`enable_cache: false`，未选择远程缓存组；它并没有复用旧项目 `TC-CLIENT-DFS-SCENARIO-025-TRUNCATE` 等用例显式设置的目录项缓存、属性缓存和 direct I/O 参数。尚未单独确定陈旧旧路径由客户端缓存配置、客户端实现或服务端行为导致。

截断通过的是**限时收敛**结论；首次读取仍是旧版 4 MiB，因此不能推断 `close-to-open` 契约通过。此次只运行当时新增的 `consistency-baseline` 组，未运行当时 40 YAML 的完整六组矩阵，也未覆盖故障恢复或更多元数据并发场景。后续缓存参数对照见[读端元数据缓存隔离验证](40-metadata-cache-isolation-validation.md)。

### 资源与范围

最终运行的远端资源日志为 `/home/dingofs/dingofs-test/results/939d4f1a4890461a1141b7951b256358/5c1e60ed88838a95074ccad2cec5c143-resources.json`。日志中 writer 与 reader 均有 `ready`、`stopped` 事件，报告记录组已关闭且无清理错误。用例失败的内容保留在独立报告中；测试只操作本次运行的隔离目录。

后续已在独立组中比较 FUSE 层与 VFS 层元数据缓存参数，结果见[隔离验证](40-metadata-cache-isolation-validation.md)。旧名消失检查仍保留在用例中。
