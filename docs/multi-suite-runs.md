# 多文件 Run 与进程故障

一次 Run 可以选择多个现有 YAML 中的 Suite，由同一 runner 获取一次环境锁并统一调度。独立环境可以由不同 Run 同时执行；同一环境的其他 Run 继续等待环境锁。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml
./bin/dingofs-test-runner plan --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml
./bin/dingofs-test-runner run --run-file configs/runs/regular.yaml --environment configs/environments/40-dingofs.yaml
```

`validate` 完全离线；`plan` 会取得环境锁并执行既有环境探测。Run 文件中的 `config` 相对 Run 文件解析；显式 `--environment` 和 `run.output` 相对当前工作目录解析。单环境 Run 文件要求版本 1、非空 `selections` 和正数 `timeout`。`run.output` 可省略，默认使用 `output/runs`。`group_jobs` 为 1–4，省略时为 1。`seed` 省略时为 1。

每个 selection 使用 `suite` 指定运行入口。所有选择使用同一显式环境，环境快照、缓存库存、准备配置与 Case 并发 jobs 必须兼容。同一个规范路径和 Suite 名在 Run 文件中只能选择一次。不同 Suite 重叠选择的同一任务只执行一次，保留每个 Suite 的来源。

Run 文件的 output、timeout、seed 和 group_jobs 覆盖所选文件的运行级配置；计划比较每个批次的角色拓扑、已用 Profile、契约、资源和启动参数。等价的普通批次合并有序用例名单。专属用例单独使用会话，创建型文件系统、隔离缓存资源和有生命周期控制要求的批次保留原资源边界。Group 内 jobs 沿用来源配置，各来源值不一致时报错。CLI `--timeout` 仍可覆盖总预算。

内部批次 ID 取首个来源文件路径、Suite 名的摘要和原批次名。计划和报告每个 Case 的 `selection_sources` 分别保存请求该用例的文件、摘要、Suite、配置和原批次名。同一批次内不同用例可以属于不同 Suite。

## 离线核对计划

```bash
./bin/dingofs-test-runner plan --dry-run \
  --config configs/suites/consistency/namespace.yaml \
  --environment configs/environments/40-dingofs.yaml \
  --suite integration
```

`--dry-run` 沿用正式执行的选择和配置解析，也适用于 `--case` 和 `--run-file`。它只读取本地配置，不取得环境锁或联系被测主机。满足已声明条件的任务显示 `PENDING_PROBE`，其现场条件仍需由普通 `plan` 或 `run` 核实。附加 `--describe` 可查看预期步骤和参数。

JSON 的 `dry_run` 段包含唯一用例数、环境组合数、候选与选中任务数、不可用原因、缺失的必选用例及预计执行的批次数。一个任务可以缺少多项能力，所以各原因计数之和可能大于跳过数。`estimated_batch_initializations` 按至少有一个适用任务的批次计数。`estimated_initial_managed_mounts` 和 `estimated_final_managed_unmounts` 只统计批次级正常准备与回收。Attached 借用挂载、纯缓存批次的挂载预测均为零；用例内重挂载、延后启动的子目录挂载和异常恢复由实际执行记录反映。

对于逐项指定环境的多环境 Run，顶层 `dry_run` 将各次独立执行的批次、环境组合、挂载数、适用与不适用任务数相加，唯一 Case 数则按 ID 跨环境去重。每项选择仍保留完整计划和逐项跳过原因。

## 普通回归并发

`configs/runs/regular.yaml` 将单客户端缓存模式与跨客户端常规回归放入一个 Run，并设 `group_jobs=2`。两个配置文件中的四个来源 Suite 均设 `jobs=2`。两级并发数都是上限，不保证所有 Group 或 Case 都能重叠。已有客户端、挂载、端口和工作根目录冲突仍互斥；普通命名空间用例可在独立客户端上并行复用共享缓存组。

组内 Case 报告使用 `concurrency_mode` 表示执行方式：`Parallel` 可以在 jobs 上限内并行，`RunAlone` 是当前 Group 内的串行屏障。`RunAlone` 的 `isolation_reason` 会说明原因：`SharedObservation` 表示共享缓存观测，`ClientLifecycle` 表示客户端生命周期操作，`CacheLifecycle` 表示缓存生命周期操作，`MetadataLoad` 表示大目录操作在批次内单独运行，`Unreviewed` 表示当前 Case ID 与定义版本尚未通过并发审核。严格契约、未审查用例以及联合缓存场景继续保留跨 Group 资源保护。

自动化测试用真实配置来源和同步屏障验证两个跨文件 Group 实际同时进入执行回调；动态客户端端口/目录隔离继续由现有运行时负责。现场执行耗时收益仍需在真实测试环境测量。

## 进程故障

用 `plan --dry-run --strict-coverage` 预览完整清单。计划的 `process_fault_cases` 列出角色可用且需要授权的用例。运行这类任务需加 `--allow-process-fault`，并准备独立资源。完整清单包括 5 个客户端崩溃任务和 2 个缓存成员中断任务。[示例与配对要求](../configs/runs/README.md)

`configs/runs/fault/process-fault.yaml` 选择现有客户端崩溃恢复及缓存成员故障 Case，group_jobs=1。执行时必须提供独立异常环境；不要仅改 environment ID 来模拟隔离。环境名称无法证明机器、磁盘、MDS 或缓存物理隔离，部署方必须确保实际故障范围独立。

`internal/fault.Scenario` 提供 precheck、inject、active、workload、recover、verify 阶段。所有阶段需要记录 intent/result；inject 前登记恢复，注入部分失败、业务失败或取消时仍以独立超时执行恢复。恢复记录失败也会返回未验证恢复错误，不能静默成功。workload 前后均确认故障状态。

缓存 `Session.RunProcessFault` 通过既有受所有权保护的 Kill/Start/status 实现；`cache.member_outage_read` 和 `cache.member_outage_overwrite_visibility` 在真实 Session 下共用该接口。恢复日志沿用缓存会话 journal，控制器失联后的恢复沿用现有 cache recovery 入口。

客户端 `Session.RunWriterFault` 提供同一阶段接口，复用 CrashWriter 和保留 writer cache 的重启能力。调用者必须在 workload/verify 中获取当前 Session 资源，不得复用重启前的客户端句柄。现有持久性 Case 继续保留其已验证的精确 fsync/close、重启与完整性断言流程和资源日志。

恢复不明确时保留隔离状态；客户端底层拒绝不确定所有权的重启，不强行恢复。执行器后续清理和环境可复用检查仍是释放环境锁的依据。本次不提供新的跨进程客户端恢复命令，不宣称单靠阶段日志能够恢复任意故障。

本阶段仅涉及自有客户端和自有缓存进程。MDS/TiKV/S3/网络/磁盘/整机故障迁移，以及环境池分配均未实施。

## 客户端串行回归入口

默认 16-TiKV。使用 `./devtest plan --target 40-dingofs --run client/integration --summary` 预演其他环境。资源不足的批次会列入覆盖缺口。

版本 2 Run 可在顶层指定公共 environment，或为每条 selection 分别指定。两种写法互斥。配置文件和环境文件路径相对于入口 YAML 解析。runner 在启动前离线校验整份清单，再按文件中的顺序执行。每批沿用来源套件的运行配置和环境锁，输出各批的状态计数和 JSON 报告路径。用例断言失败后继续执行后续批次。发生基础设施或清理错误时停止，并在汇总中保留已经执行的批次。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/client/integration.yaml
./bin/dingofs-test-runner plan --run-file configs/runs/client/integration.yaml
./bin/dingofs-test-runner run --strict-coverage --allow-process-fault --run-file configs/runs/client/integration.yaml
```

该入口依次执行 已有挂载、缓存路径、三端一致性和子目录映射四次选择，其中缓存路径含 4 项缓存成员停止操作。每批结果和最终汇总均包含 `suite_complete`，中途停止时整体为 false。各批次的成员与实例数见[生成的覆盖清单](generated/suite-coverage.md)。Managed 用例统一由 `configs/suites/cache/member-lifecycle.yaml` 声明，可按 remote-cache、client-cache、member-lifecycle、client-topology 分项执行，使用 configs/environments/16-tikv.yaml、专用临时客户端端口和隔离缓存池。所有批次使用同一个 cluster16 环境锁，按批次获取与释放。
