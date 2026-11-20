# 40 集群跨客户端扩展零填充验证

日期：2026-09-24。环境为 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 的 `consistency-baseline` 组：两个独立的 Managed `main` 客户端挂载同一个 `dingofs-main-auto` 文件系统，均使用 `test:local-read-off` Profile。组选择 `bounded-convergence`，每次变更的可见性窗口为 10 秒；配置清单版本为 `40-dingostore-v5`。

新增 `data.truncate_extend_zero_fill`：写端先发布 1 MiB 确定性内容，读端检查基线；写端 `truncate` 扩展到 8 MiB，读端检查原 1 MiB 前缀、新增 7 MiB 零填充、属性存在性及大小、完整读取长度与 EOF；最后检查删除可见性。13 项必要检查全部通过且累计校验至少 9 MiB 内容，才能得到 PASS。执行器读取上限调至 16 MiB，以便将 8 MiB 之后的多余字节判为 EOF 不符。

## 验证结果

- 本地 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...` 和 `go build -buildvcs=false -o bin/dingofs-test ./cmd/dingofs-test-runner` 均通过。最终二进制 SHA-256：`d4cc80be4ce46c811d79d5d5a97ad86795e8ae8047386d8b1380d8ef5b33bfe5`。
- 本地回归覆盖正常扩展、新区域含非零字节、8 MiB 后多出 1 字节、读端属性报告 ENOENT、首次属性大小陈旧，以及窗口内属性大小收敛。helper 集成测试确认 8 MiB+1 字节能够完整传给场景，读取后 helper 仍可继续响应。
- 40 节点 `plan --group consistency-baseline` 返回三个 `READY`，无错误。最终 `run --group consistency-baseline` 的 RunID 为 `fce2f3de8890d9ed365fa61c2667dbb6`；[原始报告](40-truncate-extend-zero-fill-report.json)和[资源日志](40-truncate-extend-zero-fill-resources.json)已保存。

| 用例 | 结果 | 关键证据 |
| --- | --- | --- |
| `data.truncate_extend_zero_fill` | PASS | 13 项必要检查均通过，累计校验 9,437,184 字节。扩展后前两次读取仍为 1 MiB，第 3 次在 1.032 秒读到完整 8 MiB；1.088 秒时 `stat` 返回存在且大小 8 MiB。原 1 MiB 前缀一致，新增 7 MiB 全零，删除在 1.028 秒可见。 |
| `data.truncate_visibility` | PASS | 前两次仍读到旧长度 4 MiB，第 3 次在 0.838 秒读到 1 MiB+1 字节及 EOF。 |
| `meta.rename_visibility` | FAIL | 10.012 秒时旧路径 `stat` 仍返回存在，`reader-old-absent` 和 `reader-rename-converged` 未通过；目录列表只有 `[new]`，新路径的内容与属性检查通过。 |

组运行退出码为 1，原因是上述 rename 用例失败，不能据此把新增场景记为失败。报告记录组状态 `Closed`、PrepareCount 和 CloseCount 均为 1，无运行或清理错误。资源日志中写端与读端均有 `ready` 和 `stopped` 事件。

## 判读范围

扩展后前两次读取仍见旧长度，因此此次证明的是当前 Profile 下 **10 秒内收敛**，不能推断 `close-to-open` 首次读取即正确。8 MiB 后多一字节的 EOF 错误由本地回归验证，真实集群运行观察到的文件长度正好是 8 MiB。单次读取超过 16 MiB 时仍会触发执行器资源上限并报告执行错误。本次未覆盖跨节点、并发扩展或故障恢复。
