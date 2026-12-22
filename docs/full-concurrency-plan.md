# 40 集群全量回归的并发提速方案

> 2026-12-18 第二轮。双槽位、跨机启动和万文件优化见[40 环境提速验证](cluster40-optimization-20261218.md)。

> 2026-12-18 更新。当前 335 项清单的并发对照见[40 环境全量回归与并发实测](cluster40-regression-20261218.md)。以下为早期 274 项清单的历史回放。

建议先验证四个套件的并发参数，再单独验证两组长场景的排程。按 2026-12-14 至 15 日历史报告回放，两步合计约有 21 分钟空间。若要把约 6 小时压到 3 小时，优先评估两套独立、等价的测试环境。下文的预测都未计入新增资源竞争。

## 先固定全量口径

下文按新增发布与一致性套件之前的计划回放。当前[全量清单](full-regression.md)另有 12 个执行项，未纳入本次耗时估算。

[全量清单](../configs/runs/full.yaml)在 40 环境的历史回放计划有 136 个 Case、250 个场景和 274 个来源任务。保留冒烟和集成的不同来源、8 个观察场景和 7 个能力受限任务。授权和预检满足时最多执行 267 项。33 个外层批次中 30 个可调度，含 114 个客户端或缓存组，预计初始挂载 197 次。重挂和重试另计。

[外层控制器](../internal/regression/execute.go#L191)按清单顺序派发。30 个可调度批次中 28 个使用 `group_jobs=1`。另外两个中只有 `consistency/integration` 有多个组。对同一环境直接启动多个 Runner 仍会争用环境锁。保留环境锁，先在一次调度中利用已获准并行的任务。

用[历史报告索引](../output/cluster40-full-20261214-191601/runs.csv)和[现场复核](../output/cluster40-full-20261214-191601/review.md)区分三种时间。

| 口径 | 时间 | 用途 |
| --- | ---: | --- |
| 第一份报告开始到最后一份结束 | 6 小时 50 分 | 含补测、诊断和间隔，横跨 5 个构建 |
| 48 份报告各自起止时间差之和 | 5 小时 34 分 | 含多次尝试，不能直接作为单轮基线 |
| 每个可执行来源选一份完整报告，30 份共 267 项 | 4 小时 39 分 | 仅用于估算各套件的耗时权重 |

第三行采用原始 CSV 第 3–16、18、22–34、48–49 行，含表头计行。缓存成员和成员故障使用后续完整报告。选样有失败及证据不足，按同来源用例与当前计划对照，有 7 项 Profile 名称、50 项定义摘要、3 项契约摘要变化。不能把三行的差额算成并发收益。正式试验分别计首次全量、补测和诊断耗时。

以下两份补丁保留了历史目录结构，仅用于对应版本的复现。当前 Suite 已拆分，请勿对当前工作区直接应用。

## 试验一，保留原顺序

[并发参数补丁](../docs/validation/concurrency/full-01-limits.patch)只修改四个 Suite 自身的上限。表中参数按批间 `group_jobs`、批内 `jobs` 排列。

| Suite | 参数变化 | 历史用时 | 回放用时 | 能重叠的部分 |
| --- | --- | ---: | ---: | --- |
| client-cache / integration | 1×2 → 2×2 | 7.4 分 | 6.2 分 | 本地组可与其他组重叠。8 个使用相同远程观测资源的组保持互斥 |
| consistency / cache-smoke | 1×2 → 2×2 | 8.4 分 | 5.2 分 | 本地读或本地写回可以与远程组重叠。两个远程组保持互斥 |
| consistency / metadata-cache | 1×1 → 2×1 | 16.1 分 | 12.3 分 | 前 7 个三端独立会话每次最多 2 组，后 6 个未评审组继续独占 |
| consistency / metadata-single | 1×1 → 1×2 | 12.1 分 | 9.8 分 | 每组先独占执行元数据矩阵，后两条已评审的负目录项用例并发 |
| 合计 76 项 | | 44 分 03 秒 | 33 分 29 秒 | 估算节省 10 分 34 秒 |

回放取各组 `execution_end_offset - execution_start_offset`，包含准备、执行和回收。按[调度顺序和独占屏障](../internal/runner/group_schedule.go#L136)扫描队列，保留[资源互斥](../internal/runner/group_resources.go#L16)。最后一行套件的每组只减去两条可并行用例中较短的 `run_duration`，其他开销不变。只比较各 Suite 调整前后的差值，批次排队时间不重复累加。

先用 `cache-smoke` 的 12 项验证端口租约、缓存观测和实际重叠，再逐个验证另外三个 Suite。元数据单变量对照容易受到并发负载干扰，出现结果波动或检查时点漂移时，保留其原始串行配置。

## 试验二，重排 50 代缓存失效场景

在试验一副本上应用[长场景调度补丁](../docs/validation/concurrency/full-02-generation.patch)。原 `cache-consistency` 有 11 个组，7 个独占。只改并发上限时，4 个可跨组并行的组之间都有独占屏障，回放没有收益。

保留所有组的成员和组内顺序，将 `data.generation_invalidation_matrix` 的本地写回和分层缓存两个独立会话移至第 8、9 组。原来两组约耗时 604、606 秒。按两个组重叠回放，整个套件从 46 分 38 秒降到约 36 分 35 秒。此估算假设前序负载变化不影响耗时和结果。

- 使用 6 个动态客户端，核实各自进程、工作目录、端口、挂载、缓存目录和重挂后的身份。每组保持[单路径 50 代串行、每代 10 秒边界、冷热读和重挂检查](../internal/cases/definitions/data/generation_invalidation_matrix.yaml)。
- 原 37 项、11 组及 28 次初始挂载不变。该调整也改变了三端写回场景的前后次序。另跑一轮同样重排但 `group_jobs=1` 的对照，区分排序和并发的影响。
- 第一份补丁保留发布矩阵摘要，第二份改变有序摘要，[发布门禁](../internal/regression/release.go#L34)会拒绝未经评审的重排。试验期间使用独立副本，不改 `release.yaml`，不将试验结果计入发布验收。

## 单集群后续优先级

| 优先项 | 依据与实施方法 | 保留条件 |
| --- | --- | --- |
| 独立角色并行启动 | 历史 30 份报告客户端准备合计约 46 分钟。[当前逐角色启动](../internal/environment/session.go#L86)，可先限定无依赖的跨主机角色，每批同时准备 2 个，另设每台主机并发预算 | 先统一预留。角色日志独立，任何失败停止新派发，回收全部已启动进程。子目录依赖按原顺序 |
| 万文件清单 | 单条约 1051 秒，创建约 435 秒，比对约 569 秒。[当前先写端再读端生成清单](../internal/cases/metadata_manifest.go#L43)。评估在确认读取时点允许后双端并行生成，再试节点侧有限并行创建 | 保留 1 万文件、逐文件错误、确定性顺序、摘要及全部属性检查。若改变了读取语义，单列专项对照 |
| 独立缓存成员池 | 联测 integration 10 项约 1174 秒，Case 内累计约 107 秒，成员停止至后续状态操作间隔合计约 587 秒。当前 lifecycle-tests 只有一个槽位，联合缓存还有全局独占 | 新增独立池，隔离成员、端口、工作盘、观测与控制范围，确认无共享副作用后才细化互斥。保留[离线确认、退组、删除和清理核验](../internal/cachegroup/session.go#L601) |
| 精准评审跨组权限 | 先审 `meta.remote_metadata_matrix` 和关闭重开系列的目录隔离、指标与时序。分别核准跨组和批内资格 | 保留严格契约、故障、文件系统控制和磁盘夹具的独占约束。任何未审用例继续沿用原保护 |

## 如果目标是约 3 小时

按照历史耗时在两套独立、等价的环境分配整个套件。下表使用原始 30 份样本，不再叠加前两项估算。分片按套件和来源固定，避免同一场景的多次执行被合并。

| 环境 | 分配范围 | 计划项 | 历史权重 |
| --- | --- | ---: | ---: |
| A | consistency 全部、client-cache 全部、filesystem 的 tools 和 continuous、recovery 的 integration 和 writeback-limited | 180 | 140.4 分钟 |
| B | filesystem 的 integration、全部独立缓存联测、成员与容量、文件系统管理、recovery 的 fault 和 diagnostics | 94，含 7 项受阻 | 139.1 分钟 |

两边同时启动，理想耗时由较慢一边决定，实际还需计入调度、争用和异常处理。要求两边的版本、配置、元数据和存储后端行为、拓扑和能力等价，故障与管理操作的影响范围独立。40 集群现有四条路由共用环境，不能当成四个独立集群。

当前 v3 在一个环境内编译完整计划。跨环境分片需要上层协调器先冻结完整清单，再下发两份子计划，各自持有真实环境锁。结果关联原计划的来源、角色和契约，同时保存实际环境与场景 ID。核对 274 个原始来源恰好各分配一次，失败、阻塞、诊断和清理状态按原口径汇总。若发布要求全部在指定环境验证，分片只用于反馈提速，保留原发布流程。

## 现场验收与回退

1. 固定 Runner 和产品构建、Profile、seed、初态、权限与机器资源。每个试点做 3 对交替的原版与候选对照。比较从调度开始到清理确认的中位耗时和最慢一轮，再做完整全量配对。
2. 用批次实际起止偏移验证重叠，记录每台主机启动数、磁盘延迟、MDS 延迟、CPU、内存和观测时点。检查已知失败、所有必查项、验证字节数、缓存指标和首次失败证据。不得通过推迟 10 秒边界、减少代数或重读至成功来提速。
3. 建议首批四套件合计中位耗时下降至少 15% 再推广。任何新增失败、缺失证据、共享指标污染、资源残留或隔离异常都暂停推广。恢复原配置，保留两份报告并按原锁和隔离流程处置。已知问题的复现率显著改变也需要单独调查。

## 离线复核两份补丁

> 这里的补丁记录迁移前的并发试验，复核时请使用当时的配置版本。当前 Managed 入口已经[按功能域整理](../configs/suites/topics.md)，并发参数和部分规则也已有变化。当前版本直接使用[离线计划对比](scenario-analysis.md#对比两份离线计划)。

在项目根目录用 Bash 执行。只对临时副本打补丁，主环境沿用原路径。命令不访问集群。两份补丁只供试验，正式入口引用相同的 Suite 文件，直接应用到仓库会影响其他回归入口。

```bash
set -euo pipefail
trial=$(mktemp -d)
echo "$trial"
go build -buildvcs=false -o "$trial/runner" ./cmd/dingofs-test-runner
mkdir -p "$trial/configs"/{runs,environments,suites}
cp -R configs/{profiles,ci} "$trial/configs/"
cp -R configs/suites/managed "$trial/configs/suites/"
cp configs/environments/40-dingofs-DingoStore-*.yaml "$trial/configs/environments/"
cp configs/runs/{full,release}.yaml "$trial/configs/runs/"
plan_trial() {
  "$trial/runner" plan --dry-run --environment configs/environments/40-dingofs-DingoStore.yaml \
    --run-file "$trial/configs/runs/$1.yaml" > "$trial/$2.json"
}
plan_trial full original
patch --batch --fuzz=0 -d "$trial" -p1 < docs/validation/concurrency/full-01-limits.patch
plan_trial full limits
plan_trial release limits-release
patch --batch --fuzz=0 -d "$trial" -p1 < docs/validation/concurrency/full-02-generation.patch
plan_trial full reordered
python3 - "$trial" <<'PY'
from pathlib import Path
import json, sys
plans = [json.loads((Path(sys.argv[1]) / (name + ".json")).read_text())
         for name in ("original", "limits", "reordered")]
original, limits, reordered = plans
assert original["matrix_sha256"] == limits["matrix_sha256"]
assert original["matrix_sha256"] != reordered["matrix_sha256"]
for p in plans:
    print(p["unique_scenarios"], p["tasks"], sum(b["initial_mounts"] for b in p["batches"]), p["matrix_sha256"])
    assert len(p["batches"]) == len(original["batches"])
    for x, y in zip(original["batches"], p["batches"]):
        for key in ("config", "suite", "route", "seed", "timeout_ns", "initial_mounts", "environment_sha256"):
            assert x[key] == y[key], key
        def grouped(b):
            groups = {}
            for task in b["tasks"]:
                groups.setdefault(task["group"], []).append(task)
            return groups
        assert grouped(x) == grouped(y)
        if p is not reordered or x["suite"] != "cache-consistency":
            assert x["tasks"] == y["tasks"]
PY
```
