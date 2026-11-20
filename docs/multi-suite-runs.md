# 多文件 Run 与进程故障

一次 Run 可以选择多个现有 YAML 中的 Suite/Group，由同一 runner 获取一次环境锁并统一调度。独立环境可以由不同 Run 同时执行；同一环境的其他 Run 继续等待环境锁。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner plan --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner run --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml
```

`validate` 完全离线；`plan` 会取得环境锁并执行既有环境探测。Run 文件中的 `config` 相对 Run 文件解析；显式 `--environment` 和 `run.output` 相对当前工作目录解析。Run 文件要求版本 1、非空 selections、output 和正数 timeout；group_jobs 为 1–4，省略时为 1。seed 省略时为 1。

每个 selection 只允许 group/suite 二选一。所有选择使用同一显式环境，环境快照、缓存库存、准备配置与 Case 并发 jobs 必须兼容。不支持嵌套 Run 文件。重复选择同一个来源 Group 会报错，即使通过两个重叠 Suite 选择也是如此。

Run 文件的 output、timeout、seed 和 group_jobs 覆盖所选文件的运行级配置；各 Group 的 Profile、契约、Case 列表和资源请求保留。Group 内 jobs 沿用来源配置，各来源值不一致时报错。CLI `--timeout` 仍可覆盖总预算。

内部 Group ID 使用来源文件路径摘要加原 Group 名，避免跨文件同名冲突。plan 的 `group_sources` 和 report 的 `Environment.group_sources` 保存原文件、SHA-256 与原 Group 名；报告中的来源可用于追踪实际执行配置。

## 普通回归并发

`configs/runs/regular.yaml` 将单客户端缓存模式与跨客户端常规回归放入一个 Run，并设 group_jobs=2；三个来源 Suite 设 jobs=2。两级并发数都是上限，不保证所有 Group 或 Case 都能重叠。已有客户端、挂载、端口和工作根目录冲突仍互斥；普通命名空间用例可在独立客户端上并行复用共享缓存组。

组内 Case 报告使用 `concurrency_mode` 表示执行方式：`Parallel` 可以在 jobs 上限内并行，`RunAlone` 是当前 Group 内的串行屏障。`RunAlone` 的 `isolation_reason` 会说明原因：`SharedObservation` 表示共享缓存观测，`ClientLifecycle` 表示客户端生命周期操作，`CacheLifecycle` 表示缓存生命周期操作，`Unreviewed` 表示当前 Case ID 与定义版本尚未通过并发审核。严格契约、未审查用例以及联合缓存场景继续保留跨 Group 资源保护。

自动化测试用真实配置来源和同步屏障验证两个跨文件 Group 实际同时进入执行回调；动态客户端端口/目录隔离继续由现有运行时负责。现场执行耗时收益仍需在真实测试环境测量。

## 进程故障

`configs/runs/process-fault.yaml` 选择现有客户端崩溃恢复及缓存成员故障 Case，group_jobs=1。执行时必须提供独立异常环境；不要仅改 environment ID 来模拟隔离。环境名称无法证明机器、磁盘、MDS 或缓存物理隔离，部署方必须确保实际故障范围独立。

`internal/fault.Scenario` 提供 precheck、inject、active、workload、recover、verify 阶段。所有阶段需要记录 intent/result；inject 前登记恢复，注入部分失败、业务失败或取消时仍以独立超时执行恢复。恢复记录失败也会返回未验证恢复错误，不能静默成功。workload 前后均确认故障状态。

缓存 `Session.RunProcessFault` 通过既有受所有权保护的 Kill/Start/status 实现；`cache.member_outage_read` 在真实 Session 下已接入该接口。恢复日志沿用缓存会话 journal，控制器失联后的恢复沿用现有 cache recovery 入口。

客户端 `Session.RunWriterFault` 提供同一阶段接口，复用 CrashWriter 和保留 writer cache 的重启能力。调用者必须在 workload/verify 中获取当前 Session 资源，不得复用重启前的客户端句柄。现有持久性 Case 继续保留其已验证的精确 fsync/close、重启与完整性断言流程和资源日志。

恢复不明确时保留隔离状态；客户端底层拒绝不确定所有权的重启，不强行恢复。执行器后续清理和环境可复用检查仍是释放环境锁的依据。本次不提供新的跨进程客户端恢复命令，不宣称单靠阶段日志能够恢复任意故障。

本阶段仅涉及自有客户端和自有缓存进程。MDS/TiKV/S3/网络/磁盘/整机故障迁移，以及环境池分配均未实施。

## 16 TiKV 串行回归入口

版本 2 Run 文件的每条 selection 声明自己的 environment。配置文件和环境文件路径相对于入口 YAML 解析。runner 在启动前离线校验整份清单，再按文件中的顺序执行。每批沿用来源套件的运行配置和环境锁，输出各批的状态计数和 JSON 报告路径。用例断言失败后继续执行后续批次。发生基础设施或清理错误时停止，并在汇总中保留已经执行的批次。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/16-tikv-regression.yaml
./bin/dingofs-test-runner plan --run-file configs/runs/16-tikv-regression.yaml
./bin/dingofs-test-runner run --run-file configs/runs/16-tikv-regression.yaml
```

该入口依次执行 Attached 和 Managed 两个批次。各批次的成员与实例数见[生成的覆盖清单](generated/suite-coverage.md)。Managed 用例统一由 `configs/suites/managed/16-tikv.yaml` 声明，可按 remote-only、cache-modes、cache-members、topology 分项执行，使用 configs/environments/16-tikv-managed.yaml、专用临时客户端端口和隔离缓存池。所有批次使用同一个 cluster16 环境锁，按批次获取与释放。
