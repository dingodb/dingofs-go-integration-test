# Managed crash recovery implementation

Spec: ../specs/2026-11-06-managed-crash-recovery-design.md

用户确认直接执行；使用executing-plans、test-driven-development及最终独立review。

- [x] Session可选CrashWriter接口及隔离/日志；Driver受跟踪资源和pidfd保护的SIGKILL。测试拒绝未跟踪/错误角色/伪造身份、真实子进程退出、失败隔离及禁止重复注入。
- [x] 正式case及runner接入：marker先于payload、fsync关闭后故障、fresh reader严格内容/元数据/EOF，writer cache身份保持、报告阶段耗时。测试错误首次内容/mtime/EOF及恢复失败保留数据。
- [x] 配置managed限制、LifecycleExclusive策略、四模式独立suite和文档；catalog共42项通过，suite静态解析四模式通过；plan四项均因本地无法执行远端路径二进制而BLOCKED，未执行现场。
- [x] 跑相关与全量测试、race、构建，独立review并修复重要问题，记录现场未执行及已有环境限制。

Pre-flight: CaseContext回调由runner供应；Session CrashWriter只负责杀writer且保持资源供后续Stop卸载；已有restart负责所有旧资源停止后才能启动新资源。Driver可选接口保持Attached与旧测试Driver兼容。

Ruling: 当前目录没有可用Git仓库；在原工作目录实现，已在 `/tmp/go-auto-crash-integration-current` 指向的目录保存源码快照及摘要，避免丢失既有修改。不能创建worktree或提交。

## Ledger

- Task1: Session无故障能力的两个断言先失败，再实现；全部environment测试通过。Driver缺少故障方法/受限信号函数时测试失败，实现后真实sleep子进程的pidfd SIGKILL及拒绝场景通过。
- Task2: 正式case依赖缺失时失败，补齐后覆盖正确内容、首次错误摘要、错误metadata、额外EOF、后续回退、ENOENT和恢复失败。集成测试由缺少Runner回调失败到成功；新建“恢复内容损坏必须FAIL”先观察到Reclaim握手ERROR，延后回收后转为FAIL并保留数据。
- Task3: 四模式suite文件不存在时测试失败，加入后配置测试通过；Attached用例拒绝与LifecycleExclusive策略已验证。独立suite不加入现有常规套件。
- Baseline: `go test -buildvcs=false ./...` 原有两个POSIX HTTP监听测试因sandbox拒绝socket失败，其他包通过；不得宣称全量绿。
- Final review: 独立review发现两个Important：普通helper close访问死FUSE；故障未确认时仍发送普通close。新增AbortRetained，仅通过自有本地子进程句柄SIGKILL并确认退出，完全不发协议请求。失效路径重命名的真实helper测试先因能力缺失失败；未知故障回归在撤掉修复后以“ordinary close touched fault-path mount”失败，恢复修复后通过。失联writer探针返回ENOTCONN的集成测试通过。
- Final Ruling: 故障确认失败的清理只终止自有helper，保留客户端、挂载和数据，不恢复也不继续派发。payload FD已fsync关闭，终止helper不引入额外发布；避免泄漏活helper。代价：未知writer退出状态下helper先退出，原故障仍为ERROR，任何helper退出不明都会阻止客户端清理。详见spec的Review ruling。
- Final minor (deferred): Driver mount拒绝单测中的mount分支先被不完整scope拒绝，未独立覆盖真实FUSE mount身份拒绝；实际FUSE失联/挂载拒绝仍须现场验证。本地进程、低层身份拒绝及模拟失联探针有覆盖。
- Final verification: 全量所有非POSIX包通过；POSIX仅两个基线HTTP socket测试失败，排除该两项后余下全部通过。相关五包race通过，最后mtime夹具扩展后的case race亦通过。CLI计数断言由41同步42后通过；catalog生成check、42项validate和静态四模式配置检查通过。CGO_ENABLED=0构建完成，`bin/dingofs-test`已更新，旧二进制已备份。
- Final evidence: [docs/managed-crash-recovery-20261106-validation.md](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/managed-crash-recovery-20261106-validation.md) 与同名reports目录。四项现场plan仍BLOCKED，未启动集群测试；当前跳过的持续reader现场任务保持待验证，不影响本次本地框架交付。
