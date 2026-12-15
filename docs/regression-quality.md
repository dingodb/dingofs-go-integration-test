# 测试结论审计与发布必测

## 合并前离线核对

在仓库根目录执行下列命令。脚本构建临时 Runner、执行授权和判定反例、检查共享 YAML、检查自动生成的 Suite 文档并展开三份计划。无需连接集群、创建挂载或申请环境锁。首次构建需要 Go 依赖。

```bash
python3 tools/check_regression_quality.py
```

加 `--output 输出目录` 可把 `cases.json`、`regular.json`、`full.json`、`release.json` 保存到新目录。脚本拒绝覆盖已有目录。非零退出码表示某项检查失败，不能据此推断文件系统是否通过功能验收。

| 用途 | 清单 | 40 环境的计划 | 如何判定 |
| --- | --- | --- | --- |
| 日常回归 | [regular](../configs/runs/regular.yaml) | 42 个用例，75 个任务，21 个批次，预计 32 次初始挂载 | 使用 `--strict-coverage`，核对 6 个历史失败组合。需具备 tar 工具、三个客户端和共享缓存 |
| 全量审计 | [full](../configs/runs/full.yaml) | 136 个用例，274 个任务 | 保留所有来源、诊断和阻塞项。当前有 7 项能力阻塞，即使其余项目符合预期也会返回 2 |
| 发布必测 | [release](../configs/runs/release.yaml) | 127 个用例，259 个任务，29 个套件选择 | 只执行明确列入必测的任务。全部启动并通过、回收可确认、控制机无异常才返回 0 |

日常回归固定 3 项 `dual.no-cache.stage-on` 改名检查、1 项 `dual.shared-remote.fill-on-write` 目录树改名、2 项 `dual.no-cache.stage-off` 的旧句柄重开和 tar 恢复。新组合复用原有套件中的客户端配置。未修改等待窗口、比较规则或已知问题签名。

## 审核发布范围

```bash
runner=./bin/dingofs-test-runner
env40=configs/environments/40-dingostore.yaml
"$runner" cases audit
"$runner" plan --summary --strict-coverage --run-file configs/runs/regular.yaml --environment "$env40"
"$runner" plan --summary --run-file configs/runs/release.yaml --environment "$env40"
```

`cases audit` 给出每个用例的源文件、定义和契约摘要、检查清单、执行要求、并发策略和静态问题。无并发评审结论的用例按独占执行。静态检查能发现漏声明、重复检查和调度策略冲突。检查内容是否正确仍要结合产品语义和正反例验证。

发布清单引用完整的 `full.yaml`。`matrix_sha256` 固定套件路径、路由、分组、Profile 名、用例、分类、定义和契约的有序组合。新增用例、漏选、配置组合变化、契约变化、未列明的排除项以及已恢复支持的排除项都会触发校验。发布清单只排除整批的诊断或能力缺口。混合批次应先在全量来源中拆分。环境、Profile 文件内容和 Runner 二进制由本次执行的计划、输入摘要及续跑检查另行约束。

变更时先对比 `plan --dry-run --run-file configs/runs/full.yaml --environment "$env40"` 返回的 `batches[].tasks` 和上次评审的清单，审核每一项增删与契约差异。确认后在 `release.yaml` 更新 `matrix_sha256`，同步必要的例外清单、测试和文档。不要自动用新摘要覆盖基线。Suite 变化后执行 `go run ./cmd/dingofs-test-runner-suite-doc` 更新覆盖文档。

| 范围外项目 | 数量 | 处置 |
| --- | ---: | --- |
| close-only、open-unsynced 两类崩溃诊断 | 8 | 全量执行时保留 `OBSERVED`，只记录实际结果 |
| 5 个 quota、1 个 warmup、1 个 trash 任务 | 7 | 全量显示 `BLOCKED` 和具体原因。恢复能力后重新评审并纳入必测 |

发布范围外的任务记录在 `plan.release.excluded`。通过必测只说明这 259 个任务满足条件。产品发布仍需为能力缺口记录实际责任人、目标版本和处置结论，仓库中没有代填审批或豁免。

现场执行前按[全量运行说明](full-regression.md)核实环境、目录、鉴权和授权范围。发布清单复用相同路由和授权参数，把运行命令中的 `full.yaml` 换为 `release.yaml` 即可。磁盘夹具、进程故障及文件系统管理权限只对当次执行生效。复测和续跑均需重新确认权限。

## 失败定位与复测

1. 先看 `summary.json` 的结论、版本和已知问题匹配。普通运行与 v3 子报告可执行 `"$runner" audit --report "$report_json"`，其中 `report_json` 指向该次的 `report.json`。审计只读取指定文件，不执行其中的命令，也不打开归档内引用的路径。
2. 查看 `diagnostics.json` 的 `tasks[].failure` 和 `timeline`。定位步骤、角色、最先失败的检查、期望值、实际值和未知事件。`assertion` 表示有实测偏差，根因仍需调查。证据不足、执行异常、超时与环境阻塞分别记录。远端控制台只采集本次受管客户端的已核实配置对应的日志尾部，最多 8 KiB 和 40 行。共享采集预算为 2 秒。敏感行会隐藏，无法确认时只记录线索。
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
