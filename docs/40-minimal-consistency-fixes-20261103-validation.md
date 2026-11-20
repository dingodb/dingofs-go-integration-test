# 四项最小一致性修补验收（2026-11-03）

本次完成场景契约兼容性校验、`write_sync` / `rename_replace` 丢响应 unknown 分类、测试夹具单次 JSON 解码，以及 rename 原子性用例的发布进度上界检查。沿用现有调度和生命周期，不新增依赖。

## 本地验证

- 已先观察到不支持的契约被接受、修改已到达目标但未标记 unknown，以及未发布版本被接受的反例失败，再实施修补。
- `go test ./... -count=1` 全部通过。
- `go vet ./...` 通过；`dingofs-test cases validate` 确认 36 个场景定义有效。
- `go test -race -p 1 ./internal/config ./internal/executor ./internal/cases ./internal/runner ./internal/environment ./internal/check -count=1` 全部通过。`-p 1` 仅串行运行包，各场景自身的并发保持原样。
- 测试夹具每帧由五次 JSON 解码改为一次后，两个重挂载 race 测试通过，原有数据量、断言和 10 秒窗口保持不变。
- 新增 rename 正向测试以真实本地文件和通道屏障证明：读取可跨越发布，并在 rename 返回前接受新版。
- 对九个修改文件进行独立只读审查，无 Critical、Important 或 Minor 问题。

## 40 节点定向验证

节点 `10.220.32.40`，执行用户 `dingofs`，使用现有文件系统 `dingofs-main-auto`。本轮新建独立 Managed 客户端、工作目录和端口 `11661/11662`，两端使用无数据缓存、关闭 writeback 的 Profile；契约为 `bounded-convergence`，窗口 `10s`，seed `1`，jobs/group_jobs 均为 `1`。

工作目录：`/home/dingofs/dingofs-test/minimal-fixes-20261103-41c76e2f/`。

程序 SHA256：`da9da3e43369be350fb33be1b81245e0e05fb07ad6e7c5d11dea8c63f636beef`。

配置 SHA256：`0ab5078f182841d4f4e0ca4275b089b094f633be6c31ae6d2297909ac33f5544`。上传后已与本地核对一致。

RunID：`5731f41c84babf1de155c29e59ddd6f1`。程序退出码 `0`，运行约 `108.84s`。

| 用例 | 结果 | 必要检查数 | VerifiedBytes |
| --- | --- | --- | --- |
| `data.overwrite_visibility` | PASS | 10 | 131072 |
| `meta.rename_overwrite_atomicity` | PASS | 8 | 2097152 |
| `data.remount_persistence` | PASS | 9 | 8388608 |

rename 保持 200 轮、每版 1 MiB；记录了 404 次可见性观察。组最终状态 `Closed`，Prepare/Close/Restart 各一次；顶层、组及清理错误均为空。

资源日志记录了原两端停止、替换两端启动就绪及最终停止。运行后再次核对，四个客户端 PID `3880212`、`3879829`、`3882087`、`3881662` 均已退出；本轮路径下无客户端、helper 或 FUSE 挂载，两个专用端口均已释放。诊断目录保留。

远端报告：`/home/dingofs/dingofs-test/minimal-fixes-20261103-41c76e2f/results/5731f41c84babf1de155c29e59ddd6f1/report.json`。

本轮真实验收范围为表中三例，`selection_scope=config`，未运行整个缓存模式矩阵。rename 发布进度仅提供控制端观察上界，正常重挂载测试也不等同于崩溃恢复验证。

本地完整报告、资源日志、清理核查和修改前快照保存在 `/tmp/go-auto-minimal-fixes-20261103-yj80g_vs/`。
