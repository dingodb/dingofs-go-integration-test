# 40 集群组内用例并发验收（2026-10-16）

在 40 测试节点 `10.220.32.40`，以 `dingofs` 用户从独立目录 `/home/dingofs/dingofs-test/concurrency-20261016/` 执行 `cache-mode-local-disk-cache-cto` 场景。该场景依次包含 `fs.smoke`、`data.overwrite` 和 `cache.local_disk_read`；前两项的策略为 `NamespaceOnly`，第三项为 `ObserveExclusive`。两次运行仅将 `run.jobs` 从 1 改为 2，`group_jobs` 均为 1；环境、Profile、种子和场景相同。两份配置的 `plan` 均显示三个用例 `READY`。

程序 SHA256 为 `142c155577e5fc159d98d11bc4ca1483b86fb246e0799ddd9fe06d9523925f5b`。`jobs=1` 配置 SHA256 为 `5d7f7e6a4f75a9011f307e4bf3e56a1c9889b940c2d10e3496430046520f486c`（与当前 [`40-single-client-modes.yaml`](../configs/suites/40-single-client-modes.yaml) 一致）；`jobs=2` 配置 SHA256 为 `22fa1b3636f6c0c3d6504e194a7a27849e593d22699e1052afa8f44134861369`。环境和 Profile SHA256 分别为 `758d2c9ee0030333ebeb9f8d437644b6a921cb3f8b3b98920d9b3aae741f087b`、`9bc43f5a74efc4d7141c16373e2867f97808f70c3593bf4a12d8b0cc9c7c8431`。

| 指标 | jobs=1 | jobs=2 |
| --- | --- | --- |
| RunID | `1e92fb86e2e319466049333f91a238ad` | `4d668b7d763d1a788e8a883abc2f2799` |
| 退出码 / 严格覆盖 | 0 / 完整 | 0 / 完整 |
| 三个用例 | 全部 PASS | 全部 PASS |
| PeakJobs | 1 | 2 |
| 组状态 / Prepare / Close | Closed / 1 / 1 | Closed / 1 / 1 |
| 组 WallDuration | 20.678 秒 | 25.105 秒 |
| 原始报告 | [JSON](40-concurrency-jobs1-20261016-report.json) | [JSON](40-concurrency-jobs2-20261016-report.json) |

两次运行的每项 `Status`、检查项的键及通过状态、`VerifiedBytes` 均一致；三个用例分别验证 65,536、131,072、131,072 字节。`jobs=2` 时前两项的排队时间分别约为 0.056、0.046 毫秒，第三项约为 201 毫秒；第三项在前两项完成后执行。报告没有顶层错误、清理错误或组错误。资源日志中每轮客户端都有 `started`、`ready`、`stopped` 事件。结束后检查本轮的两个客户端 PID 已退出，两处挂载路径没有 FUSE 挂载。

**结论：** 40 集群实跑验证了已审核用例可以同时执行，独占用例保持屏障，结果与串行基线一致，客户端进程和挂载已清理。此场景没有体现总耗时收益；两项可并行用例本身很短，单次组总耗时还受客户端准备和集群状态影响，不能用这两轮数据推断整体回归加速比。两个本轮工作目录仍保留约 236 KiB、316 KiB 的缓存及日志文件；这不影响客户端和挂载清理结论，但不应表述为工作目录已删除。

## 当前程序的复验（2026-11-04）

[当前验收记录](40-metadata-concurrency-20261104-validation.md) 复用完成 helper 清理修补后的程序，分别执行 jobs=1、两次独立 CLI jobs=2，以及真实 Ready 后同步放行的两个独立 Engine。五轮三项均 PASS；四轮 jobs=2 的 PeakJobs 均为 2，前两用例存在真实运行区间重叠，缓存观测均在组内屏障之后执行。

首轮两次 CLI 只有客户端进程区间重叠，Ready 区间没有重叠，该记录未被当作双环境同时执行依据。补充验收在同一测试进程通过现有 DriverFactory 包装真实驱动，等待两端 Ready 后放行；资源与用例时长可保守证明两个环境的缓存观测用例至少重叠约 2.136 秒，各自检查通过。PID/启动标识、活动 MountID、统计 epoch、挂载、缓存目录及端口均不同。

现有开放名单仍限 `fs.smoke`、`data.overwrite`，`group_jobs=2` 明确拒绝；没有扩大调度策略或实现跨进程资源仲裁。历史报告及其程序版本保持原样。
