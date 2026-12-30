# 测试结论审计与发布必测

## 完整覆盖检查

使用本次运行输出的执行编号。查询默认只展示证据。CI 若要求完整通过，可以单独增加严格检查。

```bash
./devtest coverage EXECUTION_ID
./devtest coverage --require-complete --format json EXECUTION_ID
```

严格检查按每个执行编号独立判断。只有目标明确、每个计划来源的断言全部执行并通过、证据可核对、执行正常结束且资源为 RELEASED 时才返回 0。缺失原始报告、部分覆盖、仅观察、能力受限、回收异常或失败返回 2。传入多个编号时，任一失败都将阻止通过。保留原任务退出码，不能用复测或不同执行的并集覆盖原失败。发布仍使用 release 的正式验收策略，单个请求完整通过只能证明该请求达标。

新执行的 `summary.json`、`execution.json` 和 `./devtest report --execution ID --format json` 中的 `target_coverage` 记录统计单位、目标、选中、执行、通过和缺口。执行报告还保存计划批次、Case 和场景 ID，以便核对相同场景的不同来源。旧记录原样保留。适配信息足够时可展示原有统计，缺乏原计划证据时显示 UNKNOWN，严格检查拒绝放行。

- 模块和 Attached、Dev 的自测 Run 按不同 Case 统计。一个 Case 的全部已选场景均实际执行才计为已执行。默认样本通过与模块覆盖完整分别判断。
- Integration Run 及单例场景按执行项计算。按原计划保留重复来源。环境适配时 `adaptation.gaps` 与 `outside` 可能描述同一批缺口，只计一次。
- PLANNED 表示离线计划。COMPLETE 表示全部目标实际执行，可能包含失败。PARTIAL 表示存在未覆盖项。检查结果时同时看测试判定、通过数、诊断项和回收状态。例如自测 8/8 通过仍可能只覆盖 8/11 个目标 Case。普通自测的退出码保持兼容。

## 合并前离线核对

在仓库根目录执行下列命令。脚本构建临时 Runner、执行授权和判定反例、检查共享 YAML、检查自动生成的 Suite 文档并展开四份计划。无需连接集群、创建挂载或申请环境锁。首次构建需要 Go 依赖。

```bash
python3 tools/check_regression_quality.py
```

加 `--output 输出目录` 可把 `cases.json`、`regular.json`、`full.json`、`release.json`、`cluster40-process-fault.json` 保存到新目录。脚本拒绝覆盖已有目录。非零退出码表示某项检查失败，不能据此推断文件系统是否通过功能验收。

[40 集群已知问题规则](../configs/ci/cluster40-known-issues.yaml)只标注结果，已知失败仍保留 FAIL 和非零退出码。可选字段 `step_detail_pattern` 按 Go 正则匹配失败步骤的 `detail`，与 Case、Profile、步骤、检查项和已有观测条件同时生效。缺少对应失败特征时不标为已知复现。使用含此字段的配置前需从当前源码构建 Runner。

| 用途 | 清单 | 40 环境的计划 | 如何判定 |
| --- | --- | --- | --- |
| 日常回归 | [regular](../configs/runs/regular.yaml) | 71 个用例，104 个场景，27 个批次，预计 42 次初始挂载 | 使用 `--strict-coverage`，核对 6 个历史失败组合。需具备 tar 工具、三个客户端和共享缓存 |
| 进程故障 | [fault/worker-process-fault](../configs/runs/fault/worker-process-fault.yaml) | 2 项临时缓存成员中断和 5 项客户端崩溃恢复 | 与全量的两个 fault 批次逐项对照。执行前核实[专用池和路由](../configs/runs/README.md#隔离故障回归)，仅授予本次受管进程故障权限 |
| 全量审计 | [full](../configs/runs/full.yaml) | 298 个用例，458 个场景，466 个计划执行项 | 保留所有来源、诊断和阻塞项。当前有 7 项能力阻塞，即使其余项目符合预期也会返回 2 |
| 发布必测 | [release](../configs/runs/release.yaml) | 289 个用例，443 个场景，451 个计划执行项，64 个套件选择 | 逐项验收所有计划执行项。全部启动并通过、回收可确认、控制机无异常才返回 0 |

[数据块过期专项](../configs/suites/cache/expiry.yaml)在 Full 和 Release 中分别验证本地及独占远程缓存。两项都要回读临时参数、等待磁盘占用清零并恢复原值，再核对首次回源与复读命中。写时填充另在 [fill-policy](../configs/suites/cache/fill-policy.yaml) 核验首次直读前的占用增长及节点零回源。

日常回归固定 3 项 `dual.no-cache.stage-on` 改名检查、1 项 `dual.shared-remote.fill-on-write` 目录树改名、2 项 `dual.no-cache.stage-off` 的旧句柄重开和 tar 恢复。新组合复用原有套件中的客户端配置。未修改等待窗口、比较规则或已知问题签名。

日常还覆盖[同端热缓存变更](../configs/suites/cache/local-invalidation.yaml)的 5 项本地直读检查、单端 4 KiB 随机写后顺序读、跨端随机重开、三端异文件直接读写、单端随机读、同句柄混合读写、三端移动子树、跨端硬链接和扩展属性、关闭 stage 后覆盖重开、分层复读和分层循环刷新。写回多代失效矩阵继续保留在 Full 和 Release，缓存写回变更时可用 `cache/consistency.yaml` 定向验证。

权限撤销、目录授权和拒绝写入三个场景要求读端为非属主且不属于文件所属组。启用 UID/GID 映射时，两个节点上的同名登录即使 UID 不同也可能仍为属主。若两端进程同名且在各自挂载视图中都拥有同一 inode，Runner 在权限检查前报告 INCONCLUSIVE，阻止发布通过。请使用独立非 root 账号，确保测试二进制可执行、工作目录可写，读端 stat 看到的属主与读端身份不同。单纯改变客户端主机顺序不能满足这个前提。

### 未进入必测的设计组

F21 依赖跨挂载锁语义。40 环境上次运行的客户端版本 1c98d6ee1 在 src/client/fuse/fuse_lowlevel_ops_func.h 中将 getlk、setlk、flock 注册为 nullptr。本机锁测试无法证明跨挂载互斥。待版本明确支持后，分别验证字节范围锁和 flock 的冲突、主动解锁、持锁进程退出三个阶段。

D30 依赖可控的应答故障点。现有进程崩溃测试能验证同步成功后的恢复，无法从停止进程的时间推断服务端已经执行但客户端未收到确认。需先记录请求身份、故障点和恢复后的提交状态，再按已确认与结果未知分别判定。两项保留在设计台账，不计通过。

## 中断后查看进度

Runner 在调度前生成 `progress.json`。若任务在获取环境锁或预检时就被拦截，或运行的是旧版本，可能只有 `report.json`。将 `run_dir` 设为控制台输出的运行目录。

```bash
python3 tools/analyze_run_progress.py "$run_dir"
python3 tools/analyze_run_progress.py "$run_dir" --json
"$runner" audit --report "$run_dir/report.json"
```

分析工具只读本地证据，校验 RunID、选择摘要、任务顺序、实例与会话身份、文件名及每份结果的 SHA-256。退出 0 表示进度证据通过校验。读取失败、引用不合法、文件缺失或摘要不一致时退出 2。输出中的 `observations_only` 固定为真。不要把观察值计入发布通过率。

| 进度状态 | 解释 |
| --- | --- |
| `pending` | 已选择，尚未开始 |
| `running` | 已记录实例，尚无完整的持久化结果。工具会检查 `<instance_id>-steps.jsonl`，如有完整记录会显示最后一步和状态。末尾未写完的行单独标记 |
| `recorded` | 已保存 `<instance_id>-result.json`，含用例观测、断言和事件文件引用。失败时可从 `failure_step` 定位已记录的首个异常步骤 |
| `skipped` | 静态能力检查跳过 |
| `not_dispatched` | 本轮结束前未调度，详见最终报告 |

控制进程在用例启动前和结束后同步写入进度。单项结果文件先持久化，随后原子替换索引。若进程在两次写入之间退出，以已发布的索引为准。没有索引引用的单项文件不能据此补判。并发组共享同一个索引，写入失败会停止继续调度并报告异常。

`report_written` 仅在整轮报告写完后置为真。即使为真，资源审计、收尾错误或执行证据校验仍可能使正式结论与 `observed_status` 不同。中断时保留初始报告，使用 [环境锁恢复说明](environment-lock.md#受管客户端自动恢复) 判断是否可以重新运行。

## 多轮日常回归

在测试前用同一套输入保存严格计划。使用同一可信二进制、配置路径、环境、种子与并发数顺序执行。相邻两轮之间核对环境锁、客户端、挂载、端口租约和共享缓存基线。发生隔离或回收存疑时暂停调度，按[环境锁恢复说明](environment-lock.md)核实归属。不要用复测或故障注入结果替换日常首跑样本。

```bash
# runner 和 env40 指向本次实际使用的二进制和环境配置。计划在第一轮前生成。
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/regular.yaml \
  --environment "$env40" > regular-plan.json
# 每轮使用相同的参数，分别保存输出中的 report.json 路径。
"$runner" run --strict-coverage --run-file configs/runs/regular.yaml \
  --environment "$env40" --report-context configs/ci/cluster40-known-issues.yaml --keep-report
# 按时间顺序传入至少两轮普通报告，下面使用三轮。
python3 tools/analyze_regression_stability.py --runner "$runner" --plan regular-plan.json \
  --output stability.json "$report1" "$report2" "$report3"
```

脚本逐份调用 `audit` 并核对 Runner 摘要。每个任务以批次 ID、用例 ID 和环境 Profile 对齐。重复 RunID、复测、轮次重叠、计划来源或输入摘要不一致、同批次同角色的主机、客户端构建或基础配置变化均会拒绝合并。每轮还会按批次和会话对照进程启动数和生成的客户端配置数。输出含每轮的实例 ID 和失败步骤，按 RunID 可回查 `diagnostics.json`。输出文件必须是新文件。

| 指标 | 算法 |
| --- | --- |
| 首轮通过率与多轮首次执行通过率 | `first_round_pass_rate` 为首轮经核实通过数除以单轮计划数。`attempt_pass_rate` 为各轮经核实通过数之和除以总计划数。缺失和阻塞仍计入分母 |
| 结果波动率 | `mixed_rate` 为各轮均有可信断言且同时出现 PASS 和 FAIL 的任务组合数除以单轮计划数。缺失、超时和证据异常等列为 `incomplete`。存在不完整组合时不计算总波动率，输出 `null`。短期波动不能直接归因为框架故障 |
| 环境隔离率 | `isolated_rate` 为环境锁或任一组被隔离的轮次占比 |
| 资源回收 | `resource_gap_rate` 为任一组启动客户端数或就绪挂载数大于对应释放数的轮次占比。`unconfirmed_cleanup_rate` 为回收未确认的轮次占比。另需现场检查端口、进程、挂载和缓存成员。保留排障数据单列 |

控制进程中断时，传入留下的初始报告。没有结束时间的报告计入 `unfinished_runs`，整轮仍占计划分母。`started` 仅统计报告中有启动证据的任务，中断时需另查步骤日志。未完成的报告不能证明已回收，也无法据此确定是否发生隔离。先给出所有尝试的统计，再单独对已完成轮次计算波动率。

退出 0 表示全部任务经核实通过，1 表示存在断言失败，2 表示输入不可比、执行异常、证据异常或覆盖不完整。审计发现证据问题或不能确认回收时，整轮的 PASS 和 FAIL 保留在原始分布中，统计中标为 `UNVERIFIED`。

## 审核发布范围

```bash
runner=./bin/dingofs-test-runner
env40=configs/environments/40-dingofs.yaml
"$runner" cases audit
"$runner" plan --summary --strict-coverage --run-file configs/runs/regular.yaml --environment "$env40"
"$runner" plan --summary --run-file configs/runs/release.yaml --environment "$env40"
```

`cases audit` 给出每个用例的源文件、定义和契约摘要、检查清单、执行要求、并发策略和静态问题。无并发评审结论的用例按独占执行。静态检查能发现漏声明、重复检查和调度策略冲突。检查内容是否正确仍要结合产品语义和正反例验证。

发布清单引用完整的 `full.yaml`。`matrix_sha256` 固定套件路径、路由、分组、Profile 名、用例、分类、定义、契约及解析后的 `scenario_id` 的有序组合。即使 Profile 名称不变，影响场景的缓存参数或拓扑发生变化也需要重新评审。新增用例、漏选、配置组合变化、契约变化、未列明的排除项以及已恢复支持的排除项都会触发校验。发布清单只排除整批的诊断或能力缺口。混合批次应先在全量来源中拆分。环境、Profile 文件内容和 Runner 二进制由本次执行的计划、输入摘要及续跑检查另行约束。

变更时先对比 `plan --dry-run --run-file configs/runs/full.yaml --environment "$env40"` 返回的 `batches[].tasks` 和上次评审的清单，审核每一项增删与契约差异。确认后在 `release.yaml` 更新 `matrix_sha256`，同步必要的例外清单、测试和文档。不要自动用新摘要覆盖基线。Suite 变化后执行 `go run ./cmd/dingofs-test-runner-suite-doc` 更新覆盖文档。

| 范围外项目 | 数量 | 处置 |
| --- | ---: | --- |
| close-only、open-unsynced 两类崩溃诊断 | 8 | 全量执行时保留 `OBSERVED`，只记录实际结果 |
| 5 个 quota、1 个 warmup、1 个 trash 任务 | 7 | 全量显示 `BLOCKED` 和具体原因。恢复能力后重新评审并纳入必测 |

发布范围外的任务记录在 `plan.release.excluded`。通过必测说明这 443 个场景涉及的 451 个计划执行项都满足条件。产品发布仍需为能力缺口记录实际责任人、目标版本和处置结论，仓库中没有代填审批或豁免。

现场执行前按[全量运行说明](full-regression.md)核实环境、目录、鉴权和授权范围。发布清单复用相同路由和授权参数，把运行命令中的 `full.yaml` 换为 `release.yaml` 即可。磁盘夹具、进程故障及文件系统管理权限只对当次执行生效。复测和续跑均需重新确认权限。

## 失败定位与复测

1. 先看 `summary.json` 的结论、版本和已知问题匹配。普通运行与 v3 子报告可执行 `"$runner" audit --report "$report_json"`，其中 `report_json` 指向该次的 `report.json`。审计只读取指定文件，不执行其中的命令，也不打开归档内引用的路径。
2. 查看 `diagnostics.json` 的 `tasks[].failure` 和 `timeline`。定位步骤、角色、最先失败的检查、期望值、实际值和未知事件。`assertion` 表示有实测偏差，根因仍需调查。证据不足、执行异常、超时与环境阻塞分别记录。远端控制台只采集本次受管客户端的已核实配置对应的日志尾部，最多 8 KiB 和 40 行。同批并行采集，本地批次共享 2 秒上限，含远端客户端的批次共享 4 秒上限。超时保留已完成的片段和未完成客户端的目录线索。敏感行会隐藏。
3. 查 `resources.json` 的环境锁属主、执行 ID、组、槽位、客户端、端口、用例实例和缓存会话，按资源日志复核清理状态。只核销本次拥有的资源。准备失败时可能在就绪前卸载，释放数可大于就绪数。锁被隔离或回收证据异常时，先由环境负责人核查现场。
4. 普通失败报告中的 `replay_plan_args` 是给原 Runner 的参数数组，以 `plan --dry-run --failed-from` 开头。核对路径、参数和作用范围，在原工作目录用原二进制预览。人工确认后可将 `plan --dry-run` 改为 `run`，补齐本次必要的权限。不要直接拼接为 shell 命令。原程序、种子、配置、用例定义、契约或可确认的资源槽位不一致时复测会被拒绝。
5. v3 查看 `output/regressions/<ID>/report.html` 和 `report.json`。`first_task_counts`、`first_executed_tasks`、`latest_task_counts`、`task_counts` 分别记录首轮分布、首轮实际启动数、最新分布和保留历史断言的综合结果。可复测时参考 `resume_args`。已知问题仍计失败，补测通过不会覆盖之前的断言失败。远程批次的子报告由控制机保存，续跑以控制机检查点为准。

普通报告审计按当前编译契约重核步骤、检查、执行身份和部分关键恢复条件。写回恢复必须能关联重写、新增暂存块、旧写端停止和替换写端上传。崩溃恢复须有目标进程、退出和缓存身份的证据。单份报告无法证明被同时删除的任务及其必测声明，发布验收应使用独立冻结的清单。配置相同也不能保证相同的调度交错、缓存温度或后台负载。

| 退出码 | 含义 |
| ---: | --- |
| 0 | 所选范围通过 |
| 1 | 断言失败，包括已知问题 |
| 2 | 执行、授权、证据完整性或回收异常 |
| 3 | 观察、未执行、证据不足或覆盖不完整 |
| 130 | 取消 |

`audit` 会保留原有非零判定。证据结构矛盾或资源归属无法核实会提升为执行异常，取消仍返回 130。历史账本对结构化的当前契约报告重核通过证据，旧版报告保留原迁移匹配规则。
