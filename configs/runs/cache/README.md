# 缓存回归 Run

[全部 Run](../README.md) · [缓存机制测试](../../suites/cache/README.md) · [离线预览](#先预览一次) · [执行与覆盖](#执行与覆盖核对)

- [capacity](capacity.yaml) 使用环境提供的 disk-control 节点和 capacity-tests 资源池。实际执行需要 `--allow-disk-fixture`。
- [consistency](consistency.yaml) 独立执行缓存一致性和普通写回恢复。
- [observation](observation.yaml) 独立执行限速写回及临时缓存组元数据检查。
- [all](all.yaml) 执行完整缓存矩阵。按已有基线补测时，选择下表中对应的档位。

[按七类测试目标找 Suite](../../../docs/generated/suite-topics.html) · [跨缓存模式的功能回归](../../../docs/generated/cache-coverage.md) · [缓存命中、填充与失效专项](../../../docs/generated/suite-topics.html#cache)

查询日常回归还需补测的场景，请看 [daily.yaml](daily.yaml)。Go Runner 读取源 Suite 和基线 Run，当场算出缺口。日常补测只执行缺口，不会顺带执行 regular。

## 先预览一次

在仓库根目录使用[本版 Runner](../../../README.md#构建与查看用例)。以下两条命令只读配置，无需 Python，不探测集群。

```bash
runner=./bin/dingofs-test-runner
env_file=configs/environments/40-dingofs.yaml
runs=configs/runs/cache

"$runner" validate --run-file "$runs/daily.yaml" --environment "$env_file"
"$runner" plan --summary --run-file "$runs/daily.yaml" --environment "$env_file"
```

先读第一行的目标数、基线已有数和补测数。再看“用例 × 配置”表。每行是一个 Case，每列是一个 Profile，列号对应上方的配置名。

| 符号 | 含义 |
|---|---|
| `B` | 基线计划已经选中，补测跳过。这个标记不代表已实跑或通过 |
| `+` | 这次补测选中。下面的批次和初始挂载估算只统计本次选中的任务 |
| `-` | 该组合不在本档目标中 |

运行 `./bin/dingofs-test-runner runs list` 可查看所有入口。把 `daily.yaml` 换成下表中的文件即可切换范围。Full 和 Release 补测通过 `selections_from: all.yaml` 共用目标清单，只需在 all.yaml 维护这三个入口的目标范围。以下是 40 环境的离线结果。

| 测试计划 | 对照基线 | 目标 | 基线已选 | 本次执行 | 初始挂载 |
|---|---|---:|---:|---:|---:|
| [pr.yaml](pr.yaml) | [smoke](../smoke.yaml) | 8 | 6 | 2 | 2 |
| [daily.yaml](daily.yaml) | [regular](../regular.yaml) | 46 | 10 | 36 | 10 |
| [full.yaml](full.yaml) | [full](../full.yaml) | 101 | 22 | 79 | 27 |
| [release.yaml](release.yaml) | [release](../release.yaml) | 101 | 22 | 79 | 27 |
| [all.yaml](all.yaml) | 无 | 101 | 0 | 101 | 29 |

`all.yaml` 适合单独跑完整矩阵。它不扣除基线，表中的 `+` 表示选中、待探测。需要机器可读的结果时，把 `--summary` 换为 `--dry-run`。JSON 的 `matrix_run.targets` 列出目标及其 `scenario_id` 和 `covered`，`Items` 列出本次任务。

## 日常的 36 项是怎么算的

[daily.yaml](daily.yaml) 的关键字段如下。文件路径相对声明它的 YAML 解析。

```yaml
version: 4
name: cache-daily
description: 补齐双端可见性、关闭重开、顺序与随机写、追加写和稀疏文件的日常检查。
baseline: ../regular.yaml
# 只引用 config 时选取整个 Suite。cases 和 profiles 仅筛选已有组合。
selections:
  - config: ../../suites/consistency/visibility.yaml
    suite: cross-client-visibility
  - config: ../../suites/consistency/close-to-open.yaml
    cases: [data.close_to_open_visibility]
  - config: ../../suites/data/read-write.yaml
    cases: [io.random_sequential_pattern_matrix, data.append_visibility, data.sparse_seek_write]

run:
  timeout: 60m
  seed: 1
  parallel_groups: true
```

1. [双端基础可见性](../../suites/consistency/visibility.yaml) 通过 `suite: cross-client-visibility` 指定多入口文件中的一个 Suite。五种对称配置各跑五个用例，非对称配置只跑覆盖写，共 26 项。
2. 第二项引用 [close-to-open.yaml](../../suites/consistency/close-to-open.yaml) 中的 7 个用例 × 5 种 Profile。日常只取一个用例的 5 种组合，全量和发布基线覆盖其中 4 个首次创建场景，补测计划保留其余 31 个严格检查。基线中的 `cto-matrix` 按缓存配置选择校验时间，延迟检查不能替代严格首次打开检查。
3. 第三项引用[文件 I/O 对照](../../suites/data/read-write.yaml)。日常取读写模式、追加、稀疏文件三条用例，每条五种配置，共 15 项。
4. Go Runner 用同一环境离线展开 regular。26 + 5 + 15 = 46 个目标中，10 个场景 ID 已在基线中。其余 36 项合并为 5 批，每批挂载两个客户端。

查看[跨档计划表](../../../docs/generated/cache-coverage.md)时还会看到 4 个 `B*`。它们是 regular 另选、在日常目标之外的组合。把基线和补测取并集，在完整 101 项中有 50 项进入日常。

## 如何选择多个 Suite

每条 `selections` 用 `config` 直接指向源文件。文件内有多个 Suite 时，加上 `suite` 指定其中一个。源 Suite 的 `matrix` 定义用例适用的配置。调整已有组合的执行范围只需编辑对应的 Run。

| 选择方式 | 执行范围 |
|---|---|
| 只写 `config` | 源文件中唯一 Suite 的全部组合 |
| 加 `cases` | 这些用例适用的全部 Profile |
| 加 `profiles` | 这些 Profile 适用的全部用例 |
| 同时写 `cases` 和 `profiles` | 两个列表指定的所有配对 |

省略某个筛选条件与写 `all` 等效。空列表和 `null` 会报错。两列都写列表时，每对 Case 和 Profile 都必须存在。未知名称、重复选中、不适用的目标或相同组合的场景 ID 发生变化都会报错。

Runner 按源 Suite 首次出现的顺序安排任务。同一来源可分多行筛选，例如 [PR](pr.yaml) 分别选择改名、同步写和覆盖写。每个来源只解析一次。合并执行的 Suite 需要引用同一份 `environment_profiles_file`，Runner 自动汇总它们的 `profile_files`。这些路径相对各自的源文件解析。

`baseline` 必须显式写为 `none` 或指向 v1、v3 Run。v1 跳过不适用项，v3 只抵扣必测任务。目标若只与观察项或能力缺口重合，Runner 会报错，需复核测试范围。缺口为空时会提示停用该补测入口。正式回归和发布门槛保持原样。

## 我应该改哪个文件

| 需求 | 修改位置 |
|---|---|
| 增加测试步骤、数据和断言 | [用例定义](../../../internal/cases/definitions/)，新增用例需按[上手指南](../../../docs/matrix-quickstart.md)重新构建 |
| 为双端可见性选择缓存模式 | [visibility.yaml](../../suites/consistency/visibility.yaml) 的 `cases` 和 `matrix` |
| 调整读写模式、大小、目录树或 fdatasync 的配置 | [read-write.yaml](../../suites/data/read-write.yaml) 按角色数分两行，选对应行的 `cases` 或 `profiles` |
| 给 CTO 增加一种配置 | [源 Suite](../../suites/consistency/close-to-open.yaml) 的 `matrix[].profiles` |
| 修改某档基线、选测范围或并发 | 本目录下对应的 Run 文件。单 Suite 文件可省略 `suite`，多 Suite 来源必须指定 |
| 更换机器、挂载位置或缓存组 | 通过 `--environment` 选择[环境清单](../../environments/)，再预览计划 |

例如，给 `cross-client-visibility` 添加用例后，重新预览 `daily`、`full` 和 `release`。先按新配对确定目标增量，再按场景 ID 扣除各自基线。不能把全量的增量直接套用到补测计划。

## 执行与覆盖核对

确认环境可用后，下列命令会实际挂载两个受管客户端，并使用 shared 缓存组。全量、发布前和 all 含三端场景，需要第三个客户端。日常补测本身只挂双端，但其 regular 基线的解析需要完整的环境清单。需要完整日常回归结果时，还应单独执行[正式 regular](../README.md)。补测报告不能代替基线报告。

```bash
"$runner" run --run-file "$runs/daily.yaml" --environment "$env_file" --strict-coverage
```

旧脚本中引用静态补测 YAML 的 `--config` 请改为 `--run-file configs/runs/cache/<档位>.yaml`。全量和发布前分别使用 [full.yaml](full.yaml) 和 [release.yaml](release.yaml)。需要一次性执行全部场景时使用 [all.yaml](all.yaml)。

离线检查各档差异。需要更新生成资料时，复核后再单独运行 `python3 tools/check_cache_coverage.py --write`。

```bash
python3 tools/check_cache_coverage.py --details
```

脚本核对各档目标包含关系，并比较[覆盖表](../../../docs/scenario-analysis.md#跨档查看用例与环境)。`--write` 只刷新覆盖文档。完整范围与初始挂载估算见[缓存覆盖策略](../../../docs/cache-coverage-strategy.md)。
