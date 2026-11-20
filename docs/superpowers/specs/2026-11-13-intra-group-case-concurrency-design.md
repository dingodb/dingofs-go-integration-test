# Group 内 Case 并发设计

## 目的

在保持测试可信度和资源安全的前提下，让 `regular.yaml` 中同一 Group 的独立 Case 并行执行。目标是缩短回归时间，而不是追求所有 Case 并发；任何无法证明安全的 Case 都继续串行。

## 范围

- 审核 `regular.yaml` 当前选择的 Case，按 Case ID 与定义版本记录组内并发策略。
- 仅允许各自使用独立测试命名空间、无全局副作用、无共享观测源的 Case 并发。
- 将三个 regular 来源 suite 的 `run.jobs` 从 1 调整为 2；`run.group_jobs` 仍由 `regular.yaml` 统一覆盖为 2。
- 保留现有跨 Group 资源调度和动态客户端隔离机制。
- 不修改 DingoFS 源码，不通过放宽断言或延长一致性窗口制造 PASS。

## 方案

采用版本化 Case 白名单。代码以 `(Case ID, definition version)` 为键记录已审核为 namespace-only 的 Case；新增 Case 或定义版本变化自动回退到独占策略。没有在 YAML 中增加 `parallel_safe`，避免配置作者绕过代码审查；也不按名称前缀推断，避免把指标或生命周期用例误判为安全。

## 安全判定

允许并发的 Case 必须同时满足：

- 只访问框架为该 Case 分配的独立 namespace/InstanceID。
- 不重启、卸载、终止或重新创建客户端。
- 不启动、停止、增删或修改缓存成员。
- 不读取需要精确增量的客户端、远程缓存或全局容量指标。
- 不修改文件系统级配置、配额、回收站、预热或集群拓扑。
- 不依赖另一个 Case 先执行产生的数据或缓存状态。

以下类型保持串行：所有 `cache.*` 路径指标用例、remote cache 指标证据用例、remount/restart/crash、cache lifecycle、joint-cache、容量和管理操作，以及未审核 Case。

## 调度行为

Group 内调度继续使用现有 Case policy。白名单中的 namespace-only Case 可以在 `jobs=2` 时重叠；observe/lifecycle/cache-lifecycle/unknown Case 构成组内屏障。失败处理规则不变：普通断言失败可以让已启动的无冲突 Case完成；执行错误或清理不安全时停止继续派发并隔离资源。

Group 之间仍由 `group_jobs=2` 和资源 claims 控制。两个层级的并发上限相乘不代表固定会同时运行四个 Case；资源锁、屏障和 Group 中可运行 Case 数量都会降低实际并发。

## 验证

- 单元测试覆盖：两个已审核 namespace Case 能重叠；指标、生命周期、未知版本不能重叠；失败和取消仍遵守现有收敛规则。
- 策略完整性测试要求 catalog 中每个 Case 有显式组内策略，新版本默认安全失败为串行。
- 配置测试确认三个 regular suite 使用 `jobs: 2`，`regular.yaml` 保持 `group_jobs: 2`。
- 先执行离线 `go test` 和配置 validate，再在 40 集群选择小规模 Group 验证 `PeakJobs=2`；通过后才运行完整 `regular.yaml`。
- 报告必须能区分 Group 并发和 Case 并发，并保留每个 Case 的 queue/run duration 与 concurrency policy。

## 非目标与风险控制

- 本轮不审核故障、管理、isolated cache pool 等专项 suite。
- 不因历史 PASS 就认定可并发；以实现访问范围和副作用为依据。
- 并发可能改变负载与时序，因此真实验收结果需与串行基线比较；新增失败先按调度串扰排查，不能直接归因 DingoFS。
