# 场景重复项和多轮趋势

`tools/analyze_scenarios.py` 只读本地 JSON，使用 Python 3 标准库。它保留调度、断言和发布判定的原有行为。以下命令从项目根目录运行。

## 对比两份离线计划

用相同的环境、入口和选项在修改前后各保存一次 JSON。在仓库根目录执行，先保留基线，再修改配置并生成第二份计划。

```bash
runner=./bin/dingofs-test-runner
plan_args=(plan --dry-run --strict-coverage --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml)
"$runner" "${plan_args[@]}" > before.json
# 修改配置后再执行下面两行
"$runner" "${plan_args[@]}" > after.json
"$runner" plan diff --before before.json --after after.json
```

`plan diff` 只读取保存的完整 JSON，支持单 Suite 和 v1、v2、v3 Run。它保留同一场景的执行次数，逐项核对 Case、场景、来源、组、路由和分类，v3 还比较契约与定义摘要。任务集合相同时，`reordered` 标出顺序变化。`schedule_changed` 标出计划公开的批次、并发和授权等差异。`exclusions_changed` 对照 v1、v2 的静态排除项，v3 没有这份排除列表，表中显示 `-`。v3 的批次数按编排选择统计。

对照目录调整前后的计划时，`plan diff` 会把[已知的路径迁移](../configs/suites/managed/README.md#旧入口迁移)单列为 `moved`，JSON 中对应 `moved_configs`。只有两侧文件能一一对应时才按新路径比较，仍逐项核对场景、来源和调度。若同一计划同时包含旧、新文件，则分别比较。

追加 `--format json` 可读出完整差异。成功比较返回 0，输入无效返回 2。比较范围限于离线计划公开的字段，忽略输入路径前缀和配置文件摘要。复测、续跑和发布冻结仍须通过原有摘要校验。需要核实物理资源、文件路径或运行时状态时请另查原始计划及运行证据。

## 复核多套件重复选择

```bash
./bin/dingofs-test-runner plan --dry-run \
  --run-file configs/runs/full.yaml \
  --environment configs/environments/40-dingostore.yaml > full-plan.json
python3 tools/analyze_scenarios.py duplicates full-plan.json
python3 tools/analyze_scenarios.py duplicates full-plan.json --json > duplicates.json
```

输入为包含 `scenario_id`、`requires_isolation`、`seed` 和 `environment_sha256` 的 v3 计划。较早的计划需重新做离线展开。每个场景首次出现后，其余选择计为额外来源。例如同一场景被三个套件选中，计一个多来源场景、两条额外来源。

- `review_groups` 列出可供人工复核的完整会话。工具按每次套件选择中的 `group` 保留顺序，逐项检查场景、用例定义、契约和分类，并检查路由、环境文件摘要、随机种子、并发和超时。
- `retain` 列出应独立执行的额外来源及原因。只重叠部分用例、会话内顺序不同、任一用例有隔离要求、批次间允许并发、涉及特权资源或节点本地执行时，保留原执行。诊断和能力缺口也独立保留。
- 人工决定是否共用证据前，还应确认独立冒烟的要求、缓存冷热状态、实际客户端与挂载边界。离线计划无法证明运行时初始状态相同。例如 `cache-smoke` 和 `cache-consistency` 下的 `dual.writer-no-cache.reader-shared-remote` 即使用例顺序相同，也要保留 `data.remote_cache_overwrite_visibility` 对共享缓存观测的隔离要求。

40 集群全量清单的当前规模见[入口索引](generated/suite-index.md#run)。同一场景在独立冒烟和完整入口中出现时，按以上命令检查各个来源。无法确认隔离、调度和初始状态等价时，保留独立执行。

## 比较独立运行

按开始时间从早到晚传入至少两份 v3 **汇总报告**，每轮只用最后保存的一份。每个目录名换成本次回归 ID。

```bash
python3 tools/analyze_scenarios.py trend \
  "output/regressions/第一轮ID/report.json" \
  "output/regressions/第二轮ID/report.json"
```

加 `--json` 查看每个场景的完整序列。屏幕默认显示每轮状态分布和发生状态变化的场景。每个 `run_id` 下的同一场景只贡献一个样本，多套件来源、自动重试和续跑均不增加样本数。

| 字段 | 含义 |
| --- | --- |
| `first` | 报告记录的场景首次结果，包含进入用例前的阻塞 |
| `last` | 场景最新结果，便于核对补测变化 |
| `verdict` | 场景最终结论，沿用报告保留的断言失败 |
| `runner_changed` | 相邻两轮 Runner 程序摘要不同 |
| `mixed_runners` | 同一个 Runner 的独立运行中，出现过最终 PASS 和 FAIL 的程序摘要 |

例如首次 FAIL 后补测 PASS，最终仍为 FAIL。跨 Runner 版本的 PASS 和 FAIL 只按轮展示。同一 Runner 也可能面对不同的集群软件版本和后台负载，混合结果需要结合原始证据复核。

工具检查环境 ID、主环境及各批次环境文件摘要，按实际计划比较发布范围、排除项、套件顺序、会话边界、场景、定义、契约和执行策略。移动工作区不会改变可比性。环境文件原文有变化时需分组比较。程序变更会在输出中标注。缺少场景字段的旧报告、子报告、重复运行、时间重叠、未结束、已取消、控制器异常或清理未确认的回归均不纳入。完整报告里的 BLOCKED、OBSERVED 和 INCONCLUSIVE 保留各自状态。

分析完成返回 0，输入错误或无法比较返回 2。发布决策仍使用原回归报告的判定和退出码。

```bash
python3 -B -m unittest discover -s tools -p 'test_analyze_scenarios.py'
```
