# 40 集群文件系统生命周期验收（2026-11-11）

最终版本在 40-dingofs 部署完成 managed/create 与 managed/existing 真实验收。执行节点为 `10.220.32.40`，用户 `dingofs`，MDS 为 `10.220.32.42:26900`。本次只覆盖无缓存单客户端的 `fs.smoke` 和 `data.overwrite`，不代表 attached、多客户端、其他缓存模式或服务端故障场景已通过。

最终程序位于 `/home/dingofs/dingofs-test/fs-lifecycle-edec0b0663fe/`，SHA-256 为 `9a829e0f77c5438c26e6ee421909539ed2da1cecda5bdd2993f8ab8647acbff3`。程序和配置使用独立目录，没有覆盖现有客户端二进制或验收产物。S3 参数取自已有文件系统，只通过环境变量传递凭据；本地归档已扫描确认不包含实际 AK/SK。

## 最终结果

| 策略 | RunID | 用例 | 结果 |
|---|---|---|---|
| create | `43848a3de7aa0257c6f76bb45ac3918e` | fs.smoke、data.overwrite | 2 PASS；Group Closed；无清理错误 |
| existing | `991bcf2fb8df07def267eb6ee5967beb` | fs.smoke、data.overwrite | 2 PASS；Group Closed；无清理错误 |

- create 的 [plan](40-filesystem-lifecycle-20261111-reports/final/plan.json) 与 run 退出码均为 0；[plan 前](40-filesystem-lifecycle-20261111-reports/final/before.json)和 [plan 后](40-filesystem-lifecycle-20261111-reports/final/after-plan.json)文件系统清单相同，确认 plan 不创建资源。
- run 自动创建 `ci-fs40-74cbc17e97e4606628487fe82d183b92`（ID 10006），挂载客户端并完成两项用例，客户端正常退出后删除。见 [create 报告](40-filesystem-lifecycle-20261111-reports/final/results/43848a3de7aa0257c6f76bb45ac3918e/report.json)及[阅读版](40-filesystem-lifecycle-20261111-reports/final/results/43848a3de7aa0257c6f76bb45ac3918e/report.md)。
- 服务端逻辑删除后名称变为 `ci-fs40-74cbc17e97e4606628487fe82d183b92_DELETED_10006`，状态为 DELETED（2），挂载记录数为 0。原名称已不可查询。底层对象数据回收为异步过程，本次未验证物理回收完成。
- existing 使用首轮保留的测试文件系统 `ci-fs40-c00460b6fc58f3081e60f11f819f9f64`，确认预检和读写通过，且不删除该文件系统。见 [existing 报告](40-filesystem-lifecycle-20261111-reports/final/existing-results/991bcf2fb8df07def267eb6ee5967beb/report.json)。未在业务文件系统中执行测试写入。
- [最终审计](40-filesystem-lifecycle-20261111-reports/final/final-audit.json)确认最终两个客户端 PID 3724894、3726477 对应的进程均已退出，无最终目录挂载残留，11283 端口无监听；原有 `dingofs-main-auto` 保持 ID 10000。
- summary 中 `filesystems_unchanged=false` 是完整清单多出 DELETED 标记，不能解读为删除未发生；删除结果以状态、原名称消失及 mount_count=0 的审计为准。

## 现场发现与修复

1. Dingo CLI 成功查询返回 `error: {code: 0}` 外层结构。原解析器把整个 error 对象视为错误；已兼容成功 envelope 和 fs_info/fs_infos，非零或未知状态仍失败关闭，并补充回归测试。
2. 首轮创建已成功，但新文件系统在可查询后，处理根 inode 的 MDS 暂时返回 `ENOT_FOUND: fs not found`，导致 helper 初始化 ENOENT。稍后 existing 重试成功。现在仅在 managed 健康检查的首次 helper 握手中等待 ENOENT 收敛，使用健康检查期限，其他错误立即返回。所有目标 I/O 留在可终止的 helper 进程内，不在控制进程直接访问 FUSE 根目录。
3. 第二轮两项用例 PASS，但原 Stop 在正常 fusermount 后立即 SIGTERM，打断客户端正常退出中的 MDS 挂载注销。删除命令返回退出码 0，业务响应却为 code 660000、内部错误 `fs exist mount point`。现在正常卸载后等待客户端自然退出，超时则报告清理失败并保留文件系统；删除响应必须明确成功，再验证原名称消失。

[首轮证据](40-filesystem-lifecycle-20261111-reports/initial/)及[删除失败轮证据](40-filesystem-lifecycle-20261111-reports/delete-failure/)独立保存，没有用后续 PASS 覆盖失败记录。

## 保留资源

前两轮按失败保留策略留下以下测试文件系统：

| 名称 | ID | 状态 |
|---|---|---|
| ci-fs40-c00460b6fc58f3081e60f11f819f9f64 | 10002 | 保留；MDS 中有首轮遗留挂载记录 |
| ci-fs40-c5d8feefd2e544d3c97cbb742a11d601 | 10004 | 保留；MDS 中有第二轮遗留挂载记录 |

这两轮现场审计未发现实际测试挂载或 11283 监听残留。MDS 记录与真实操作系统挂载不同，普通 fs delete 会因这些记录拒绝执行；本次未强制删除或修改这些服务端记录。后续清理应针对上述确切资源核查，不处理其他文件系统。

## 代码验证

CLI envelope、删除业务错误及 helper 初次根路径等待测试通过；filesystem、dingofs driver、runner 相关包回归通过。独立审查未发现阻断问题。真实验收覆盖了正常 fusermount 后等待客户端退出的分支。executor 完整包回归首轮有两个旧 attached 测试夹具因仍模拟普通目录而失败；已将这两个夹具显式设为 DingoFS，并连同通用 POSIX 入口及新增根路径等待测试定向复测通过，未再次执行整个 executor 包。相关 go vet 检查通过。
