# 40 集群日常回归并发试验

> **历史记录**　[历史评审与实测](../../README.md#历史评审与实测) · [当前回归与验收](../../regression-quality.md)。结论、配置和行号对应当时版本。原始运行产物需从当时的工作区或归档中查找。

历史方案见 [regular-3.yaml](regular-3.yaml)。它把同一 Profile 分给两个独立客户端会话，保留现有批内并发资格、缓存观测互斥、10 秒观察窗口和回收规则。本文记录的是离线规划和历史耗时回放。生产回归入口仍为 [regular.yaml](../../../configs/runs/regular.yaml)。

## 为什么拆这两项

2026-12-15 的 三轮完整样本（`output/cluster40-lunch-20261215-130150-MsJI/README.md`） 分别用了 1243、1271、1337 秒。两个批次名额的占用率约为 96%、93%、95%，包含客户端准备和回收时间。第 3 次尝试中断，未计入耗时样本。完整轮均有已知组合断言失败。

双端 `dual.no-cache.stage-on` 一批占 1112、1142、1211 秒。它有 19 个连续可并行任务，接着是独占分页、一个普通用例和两次独占重挂载。增加批内 `jobs` 只能缩短前半段。仅调整排队顺序也很难释放已占满的两个名额。

- [试验套件](consistency-split.yaml)从原 `consistency/integration` 中移出最后两项 `data.chunk_boundary_partial_overwrite` 和 `data.remount_persistence`，放入 `remount-pilot`。两者仍按原顺序独占同一对客户端。另一个普通批次保留 21 项和分页独占要求。三个读端参数对照批次继续独立执行。
- Run 的 `group_jobs` 从 2 调至 3，所有选取套件的 `jobs` 保持 2。两个会话必须使用不同的动态客户端、挂载、工作目录和端口租约。若使用固定客户端或复用已有挂载，资源互斥可能使两批继续串行。
- 试验新增一对客户端。预计初始挂载 32 → 34 次，两个用例若都完成双端重挂，还会各增加两次挂载。重挂组从全新客户端开始，之前 21 项留下的缓存和负载状态会改变。若要验证长时间使用后的重挂，需保留原场景作为独立对照。

## 历史耗时回放

| 方案 | 批间上限 | 批内上限 | 第 1 轮，秒 | 第 2 轮，秒 | 第 4 轮，秒 | 中位数 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 原计划实测 | 2 | 2 | 1243 | 1271 | 1337 | 21 分 11 秒 |
| 仅加批间并发，模拟 | 3 | 2 | 1217 | 1249 | 1309 | 20 分 49 秒 |
| 仅拆出两条重挂，模拟 | 2 | 2 | 1252 | 1254 | 1322 | 20 分 54 秒 |
| 拆批并增加批间并发，模拟 | 3 | 2 | 948 | 904 | 977 | 15 分 48 秒 |

回放取各轮 `report.json` 的 `Cases.run_duration`，按[连续并行段及独占屏障](../../../internal/runner/case_schedule.go#L72)排队。各原批次用起止偏移之差扣除模拟用例时间，保留准备和回收等开销。新双端会话另计 30 秒。按[批次调度规则](../../../internal/runner/group_schedule.go#L136)和计划中的资源声明扫描待执行队列，保留原批次以外的运行耗时。原计划回放到秒与实测一致。

约 25% 是两组中位数的差值比例。固定单项时长的回放没有模拟额外的网络、MDS、客户端 CPU 和磁盘竞争，也没有预测失败路径变化。相同的场景 ID 不能证明冷热状态和执行结果等价。

## 离线核对

在项目根目录运行。试验套件是当前正式用例清单的局部快照。正式套件变化后先重新检查选中项、排除项及批次边界。

```bash
set -e
work=$(mktemp -d)
go build -buildvcs=false -o "$work/runner" ./cmd/dingofs-test-runner
# 配置加载器在上级目录查找 profiles，在临时副本中还原此布局。
mkdir -p "$work/configs/validation"
cp -r configs/profiles configs/suites "$work/configs/"
cp -r docs/validation/concurrency "$work/configs/validation/"
for file in configs/runs/regular.yaml "$work/configs/validation/concurrency/regular-3.yaml"
do
  "$work/runner" plan --dry-run --strict-coverage --run-file "$file" \
    --environment configs/environments/40-dingofs.yaml > "$work/$(basename "$file").json"
done
python3 - "$work" <<'PY'
from collections import Counter
from pathlib import Path
import json, sys
root = Path(sys.argv[1])
def inspect(name):
    p = json.loads((root / (name + ".yaml.json")).read_text())
    s = p["dry_run"]
    print(name, p["group_jobs"], p["jobs"], s["selected_tasks"], s["batches"],
          s["estimated_initial_managed_mounts"])
    return Counter((i["CaseID"], i["environment_profile"], i["scenario_id"],
                    i["Applicability"], i["case_concurrency"]["mode"]) for i in p["Items"])
baseline, pilot = inspect("regular"), inspect("regular-3")
if baseline != pilot:
    raise SystemExit("选中或排除的场景、并发资格已变化，请复核两份计划")
PY
```

## 现场验收建议

固定构建、客户端基础配置、角色、缓存策略、种子和初态，交替执行基准与试验，至少做三对。两轮分别取得同一把环境锁。使用原始报告检查两批时间区间确实重叠、客户端身份不同，核对每项步骤、必查断言和实际检查时刻。比较总耗时中位数、最慢一轮、启动等待、重挂时间、共享观测干扰、资源峰值与回收。历史六个失败组合逐项核对，保留首次失败证据。若出现新失败、证据不足、隔离或资源残留，先定位差异。已有配对脚本固定比较 1 和 2 个批次，不能直接用于此试验。
