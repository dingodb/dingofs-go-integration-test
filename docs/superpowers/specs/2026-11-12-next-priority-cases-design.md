# 下一批优先用例设计

## 意图

参考旧项目的故障、POSIX 和缓存回归能力，在当前 Go 框架中补充下一批发布门禁用例。保留当前框架的资源所有权、能力匹配、生命周期隔离、确定性数据和结构化报告约束，不直接搬运旧项目的 Python/YAML 执行器。

## 本轮范围

按可独立交付的四批实施：

1. 将已有 `cache.member_outage_read`、`cache.member_outage_overwrite_visibility` 和 `data.multi_reader_visibility` 接入正式 Managed Suite。
2. 新增 `data.write_in_progress_crash_recovery` 和 `data.continuous_reader_restart_monotonicity`。
3. 新增 `meta.mds_restart_create_rename_idempotency` 和 `meta.mds_restart_large_dir_manifest`，并增加只允许操作框架显式拥有的 MDS 故障目标的能力接口。
4. 新增 `posix.fsx_smoke`、`posix.fsstress_smoke`，以及 `cache.local_stage_loss_after_fsync`。

## 共同约束

- 新用例先写失败测试，再实现最小功能。
- 故障目标必须由环境显式声明且通过身份、进程启动时间或等价强身份核对；禁止按模糊进程名发送信号。
- 崩溃和 MDS 故障用例必须生命周期独占；状态不明时隔离资源并保留现场。
- 内容错误首次出现即失败，不允许通过收敛重试掩盖；只允许对明确声明为 bounded-convergence 的元数据可见性轮询。
- POSIX 工具必须固定 seed、限制运行时间、保存命令、版本、退出码和操作日志；工具缺失为 BLOCKED/SKIP，不伪装 PASS。
- 真实集群验收与本地单元测试分开报告；没有现场证据时只声明框架接入完成。

## 非目标

- 不在本轮迁移旧项目全部 external chaos、热升级、xfstests 或性能矩阵。
- 不实现任意远程命令执行入口。
- 不把未 fsync 数据的存在当作持久性保证。
- 不改变既有 Case ID 的断言和调度语义。

## 实施选择

选择“按四个子系统分批接入”，而不是一次性迁移十个 YAML，也不直接调用旧 Python runner。这样每批都能由当前 Go 框架独立验证，故障控制能力也有明确安全边界。

## 验收

每批必须通过相关包测试、`go test ./...`、Case catalog 校验和正式 Suite 覆盖文档校验。涉及真实故障的批次还需在专用环境执行并保留 JSON、JUnit、Markdown 与资源台账；真实环境未执行时不得声称产品通过。
