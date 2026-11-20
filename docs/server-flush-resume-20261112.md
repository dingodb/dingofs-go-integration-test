# 2026-11-12 分布式缓存回刷验证交接

最终更新：2026-11-12，本轮验收已自然结束。**十个正常场景全部 PASS，报告和清理核查已完成，无待恢复的执行。不要重新启动这一轮。** 用户下次可以先读取本记录，再确定下一批工作。

最终说明：`docs/40-server-flush-20261112-validation.md`；RunID `91a174686ae67d56b1288e891493e63f`；71 项检查通过，资源审计一致。

## 下次可直接发送

> 继续 /mnt/disk3/sun-ai/go-auto 的分布式缓存回刷验证，先读取 docs/server-flush-resume-20261112.md。核查节点 40 上次任务是否还在运行，再接续收集报告和清理检查；仅重跑未完成项，不重复执行已通过项，也不要清理其他任务资源。

## 已完成

- 回刷成功判据已实现：已验证 revision + 引擎模型，成功上传字节/请求、错误计数、stage 和在途状态；缺少必需证据仍 INCONCLUSIVE。
- reactor 不存在旧引擎两个队列 gauge，使用明确 RPC 指纹和 stage 覆盖；版本从已验证身份的运行进程 /proc/PID/exe --version 获取。
- 上传判定在重挂载前完成，排除 .owner 和健康探针写入污染；之后仍验证重挂载内容/读取路径。
- reactor 采样首次及相邻窗口均至少 1100ms，跨过 stage 的 1000ms 发布周期。
- Go 全仓回归通过，定向测试和文档检查通过。审查提出的问题已修复。
- writeback 单项真实诊断 PASS，成功字节增量 65536，资源审计一致。
- 首次 all 因原套件整体 5m 超时：前四 PASS、后六未启动；无清理错误，证据保留在 timeout-results。已把正式专用 suite 超时改为 30m，以同一二进制重新跑完整十项。

## 当前远端任务

- 登录：dingofs@10.220.32.40，默认 SSH 端口，密码认证。不要把密码写入交接、报告或命令输出。
- 临时认证文件 `/tmp/go-auto-40-flush-auth` 已在收尾时删除。交接不保存密码；未来新一轮运行需使用可用认证方式。
- 最终运行目录：`/home/dingofs/dingofs-test/server-flush-20261112-5`。
- 程序 SHA256：`43ea88a4c5859ec4cc94b83703dc912a374878bf970158d479b6f2f7e2e32c30`；本地重新构建哈希一致。
- 入口：该目录 `run_accept.py all`；它调用 `run_joint_cache_ci.sh`，选择 all（仅十个正常场景）。**不要不检查状态就重复启动。**
- 环境锁：cluster40，`/home/dingofs/dingofs-test/environment-locks`。
- 专用端口：客户端 11295，缓存 51252；现有测试 FS `ci-fs40-c00460b6fc58f3081e60f11f819f9f64`，MDS 10.220.32.42:26900。
- 最终状态：十个场景 PASS，所有组 Closed，无清理错误；all-summary.json 已生成，exit_code=0，audit_unchanged=true。独立审计包含 helper，确认本次进程、挂载和端口均无残留。
- 当前工具会话 ID 不保证跨 Codex 重启有效；恢复时通过远端文件和进程重新确认。

## 以后如有中断任务时的恢复顺序（本轮已全部完成）

1. 先查看远端 `all-summary.json`、`all-evidence/run.exit`、`all-evidence/results/*/report.json`，以及 `run_accept.py all` 进程。检查环境锁归属，不自动解除锁或恢复其他任务。
2. 如仍运行，等待其自然结束并收集结果。不要并发启动相同 suite 或清理其资源。
3. 如已结束，把远端 `all-evidence/results` 复制至本地 `docs/40-server-flush-20261112-reports/all-results`；复制 `all-summary.json`、`all-before.json`、`all-after.json`、`all-lock.json` 及实际配置/plan/exit 证据。
4. 执行远端同目录 `audit_runtime.py`，把 stdout 保存为本地 `final-runtime-audit.json`；该检查涵盖客户端、缓存和 helper 的可执行路径、挂载、专用端口，非零时调查，不盲目清理。
5. 在本地执行 `python3 docs/40-server-flush-20261112-reports/summarize.py`，要求十个 Case PASS、全部必需检查通过、backend-flush 证据成立、所有组 Closed、无清理错误、前后审计一致。
6. 若中断导致未完成，只在确认原任务结束、锁可用、owned 资源安全后制定补跑选择；保存原报告，不用重跑结果覆盖失败/未完成记录。不默认重跑已通过项。
7. 写最终验证说明 `docs/40-server-flush-20261112-validation.md`，更新 `.superpowers/sdd/2026-11-12-server-flush/progress.md`，删除临时认证文件，向用户报告真实结果。

本地证据根目录：`docs/40-server-flush-20261112-reports`。含初始/第二次 INCONCLUSIVE、单项 PASS、5m 超时报告、源码归档、构建哈希、当前有效 suite/environment、全仓测试日志及验证脚本。不要改写历史结论。

规格/计划：`docs/superpowers/specs/2026-11-12-server-flush-design.md`、`docs/superpowers/plans/2026-11-12-server-flush.md`。工作区有其他并行改动（如 acceptance ledger）；不要覆盖或归入本任务改动。
