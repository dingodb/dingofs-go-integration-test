# 新成员上手：添加用例、选择环境、查看覆盖

以 [visibility.yaml](../configs/suites/consistency/visibility.yaml) 为例。新建套件推荐一个文件定义一个 Suite。先看 `name` 和 `description` 了解测试目的，再看 `cases` 和 `matrix`。这里验证两个客户端看到的文件内容和元数据。若要验证读请求是否命中缓存，请看[缓存专项选用指南](../configs/suites/cache/README.md)。

以 `data.fsync_visibility` 为例，按你要改的内容找文件。

| 想做什么 | 去哪里看 | 例子 |
|---|---|---|
| 改操作、数据或预期 | [Case 定义](../internal/cases/definitions/data/fsync_visibility.yaml) | `steps` 描述写入和读回，`parameters` 设为 4 MiB，`checks` 核对长度和内容 |
| 把用例放进一个套件 | [Suite 的 cases](../configs/suites/consistency/visibility.yaml) | 列出 `data.fsync_visibility` |
| 指定在哪些配置下运行 | [同一个文件里的 matrix](../configs/suites/consistency/visibility.yaml) | 第一行的 `cases: all` 覆盖该用例，第二行仅选覆盖写 |
| 调整两端的缓存配置 | [双端 Profile](../configs/profiles/topologies/dual-client.yaml) | `dual.layered-cache` 给两个客户端都启用本地和远程缓存 |
| 换集群或查共享缓存组 | [Environment 清单](../configs/environments/README.md) | 用 `--environment` 选择集群，完整试点需要两台受管客户端主机和已有的 shared 组 |
| 查日常或发布回归是否选中 | [Run 清单](../configs/runs/README.md) | 用 `suites find --case` 查看各入口和配置，命令见第 2 节 |

## 1. 先看一张表

在项目根目录使用 Bash。已有本版 Runner 时可跳过 `go build`，重新构建需要 Go 1.24 或更高版本。以下预览只读本地配置，不挂载、不探测主机。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
suite=configs/suites/consistency/visibility.yaml
env_file=configs/environments/40-dingofs-DingoStore.yaml
"$runner" plan --summary --strict-coverage --config "$suite" --environment "$env_file"
```

摘要会显示套件名称和目的，再列出配置编号和覆盖表。当前试点选中 5 个用例、26 个场景，分 6 批，预计初始挂载 12 次。

| Case | P01 无缓存 | P02 本地读 | P03 本地写回 | P04 远程 | P05 本地和远程 | P06 仅读端接远程 |
|---|---|---|---|---|---|---|
| data.overwrite_visibility | + | + | + | + | + | + |
| data.truncate_visibility | + | + | + | + | + | - |
| data.unlink_recreate_immediate | + | + | + | + | + | - |
| meta.rename_visibility | + | + | + | + | + | - |
| data.fsync_visibility | + | + | + | + | + | - |

`+` 表示入选、待探测，`-` 表示没有选择该组合。另有 `SKIP`（条件不适用）和 `BLOCKED`（阻塞）。这张表只展示当前计划。例如最后一列的四个 `-` 来自明确的选测范围，不计为失败。编号随筛选重新排列，命令始终使用完整的 Profile 名。查看实际通过情况请读[运行报告](reporting.md)。

## 2. 只看一个环境或一个用例

**Environment 决定用哪套资源，Profile 决定每个客户端怎么配置。** 例如同一份 [40 环境清单](../configs/environments/40-dingofs-DingoStore.yaml) 可以配合多个双端 Profile。要换集群，修改上面的 env_file 并确认资源能满足角色和缓存组要求。要换缓存模式，选择已在矩阵里声明的 Profile。

```bash
# 只看分层缓存。预计 5 个用例、5 个场景。
"$runner" plan --summary --config "$suite" --environment "$env_file" \
  --environment-profile dual.layered-cache

# 再限定到一个用例。预计只剩 1 个场景。
"$runner" plan --summary --config "$suite" --environment "$env_file" \
  --environment-profile dual.layered-cache --case data.fsync_visibility

# 查步骤及通过条件，再反查哪些套件、配置和 Run 选择了它。
"$runner" cases show data.fsync_visibility
"$runner" suites find --case data.fsync_visibility
```

`suites find` 输出中，`CONFIG#SUITE` 指向文件和入口，`PROFILE` 显示组合名，`RUNS` 列出引用该入口的计划。此处 `cross-client-visibility` 对应的 `RUNS` 为 `-`，同一用例还可由其他入口进入回归。

完整入口用 `--strict-coverage` 检查必测组合。临时筛选只取交集，不加该选项。想查某个 Profile 的参数，先读[拓扑](../configs/profiles/topologies/dual-client.yaml)中的 client1 和 client2，再按预设名查[本地参数](../configs/profiles/clients/local.yaml)或[共享远程参数](../configs/profiles/clients/remote-shared.yaml)。`dual.layered-cache` 的两个角色都引用 `local-and-remote-cache`。

### 换一个套件查看覆盖

同样的命令也能查看多 Suite 文件中的指定入口。对比下面两张表，可以看到普通功能测试与缓存专项的区别。

```bash
# 关闭后重开（CTO）。7 条用例在 4 种双端配置下运行，共 28 个场景。
"$runner" plan --summary --environment "$env_file" \
  --config configs/suites/consistency/close-to-open.yaml --suite close-to-open

# 单端缓存专项。看 data.overwrite 和 cache.no_cache_read 两行的差异。
"$runner" plan --summary --environment "$env_file" \
  --config configs/suites/cache/read-path.yaml
```

在缓存专项中，普通覆盖写入选全部 11 种配置。`cache.no_cache_read` 只适用于无缓存配置，其他 10 列显示 `SKIP`。这与试点表中没有安排执行的 `-` 含义不同。

### 怎么同时看 PR、日常、全量和发布前

本机打开[可筛选的覆盖表](generated/coverage-matrix.html)，或直接读[缓存计划表](generated/cache-coverage.md)。也可以用命令从当前 YAML 重新计算。

```bash
"$runner" coverage matrix --scope cache --case data.overwrite_visibility
"$runner" coverage matrix --suite file-io --profile dual.local-read.stage-off
```

第一条会列出覆盖写的 6 种配置。看 `dual.layered-cache` 行，四档都是 `+`，意味着需要额外运行对应的缓存补测。再看 `dual.writer-no-cache.reader-shared-remote`，PR 和日常是 `B`，全量和发布前是 `Bx2`，表示后两档的基线各选中两次。想知道实跑结果时，用场景 ID 对照报告。更多筛选见[跨档查询](scenario-analysis.md#跨档查看用例与环境)。

### 这些组合进入发布必测了吗

`plan --summary` 展示当前套件的选择。要核对每条组合是否也出现在发布必测里，使用 [coverage 命令](scenario-analysis.md#核对单套件与回归计划的交集)。例如上面 26 个场景中有 8 个通过其他入口进入发布必测。见[按用例和缓存模式对照](suite-responsibilities.md#哪些缓存模式进入了回归)。

[缓存补测](../configs/runs/cache/README.md)也使用 Run。新增基础用例改源 Suite，修改某档目标改[对应的 Run](../configs/runs/cache/)。以下命令用 `B` 标出冒烟基线已选项，用 `+` 标出 PR 需要补测的项。

```bash
./bin/dingofs-test-runner plan --summary \
  --run-file configs/runs/cache/pr.yaml \
  --environment configs/environments/40-dingofs-DingoStore.yaml
```


## 3. 读懂 Suite 和 Matrix

以下片段来自试点，缩减到两个用例和两种常规配置。顶层的 `profile_files`、`environment_profiles_file` 和 `run` 设置见[完整文件](../configs/suites/consistency/visibility.yaml)。

```yaml
version: 4
name: cross-client-visibility
description: 验证写端操作后，另一客户端能否看到正确的文件内容。

cases:
  - data.overwrite_visibility
  - data.fsync_visibility

matrix:
  # 两种配置都运行上述两个用例
  - profiles: [dual.no-cache.stage-on, dual.layered-cache]
    cases: all
  # 额外配置只运行覆盖写
  - profiles: [dual.writer-no-cache.reader-shared-remote]
    cases: [data.overwrite_visibility]
```

每一行先看 `profiles`，再看 `cases`。第一行产生 2 × 2 个场景，第二行只给覆盖写增加 1 个。真实试点为 5 × 5 + 1。行与行之间不能重复相同的 Case × Profile。每个已声明的 Case 至少要被一行选中。

- `cases: all` 只展开当前 Suite 显式列出的 ID。没有 Suite 用例清单时不能写此值。漏写行内 cases 不会默认全选。
- `profiles: all` 取该 Suite 可见的全部环境组合，可能包含以后新增的组合。可配合 `required_profiles` 指定最低范围。需要固定范围时直接列名。
- 若只有部分用例适合某一配置，给该配置单独列子集。已有 all 行已涵盖的配对不要再添加。新增只适合个别配置的用例时，先考虑放进相应专项，避免自动进入所有常规配置。

## 4. 增加一条用例

### 已经有 Case，只扩展覆盖

先执行 `"$runner" cases show data.truncate_append_visibility` 查看[截断重写后追加用例](../internal/cases/definitions/data/truncate_append_visibility.yaml)。在独立工作副本中，将 `- data.truncate_append_visibility` 加在试点 Suite 的 `- data.fsync_visibility` 后面，与它同级。两个 matrix 行都保持不变，重新执行第 1 节的预览命令即可，无需重编译。

预期变为 **6 个用例、31 个场景**。截断重写后追加在前五列为 `+`，非对称的最后一列为 `-`。如果只想增加某个现有用例的非对称场景，直接编辑第二行的子集即可。演练不应改变正式清单。

### 需要新行为或新断言

1. 先查 `cases list` 和 `cases show`，确认已有用例不能表达该行为。
2. 按[可运行的两份 YAML 示例](case-authoring/README.md)编写 Case。先用 `"$runner" cases validate --file docs/case-authoring/repeated_read.yaml` 验证草稿。示例是单端用例，配套的 Suite 也选单端。
3. 将草稿加入 `internal/cases/definitions/` 对应目录，重新编译 Runner，再用 `cases show` 核对 ID、步骤和检查。Case 随构建嵌入，Suite 由运行时读取。
4. 选合适的 Suite 和 Profile，离线检查矩阵。要加入正式回归，查看 [Run 清单](../configs/runs/README.md)。独立 cross-client-visibility 不会自动进入 full 或 release。新增正式 Case 还需要满足全量清单的 require_all_cases。

## 5. 提交前的检查

改动前后用同样的参数各保存一次 `plan --dry-run` 的 JSON，按 [plan diff 指南](scenario-analysis.md#对比两份离线计划)核对新增、移除、顺序、调度和排除项。用 [Case × Profile 表](generated/case-profile-matrix.csv)对照独立矩阵与正式计划。改变正式范围时按[复核流程](../configs/suites/README.md#核对覆盖矩阵)更新索引与摘要。

## 6. 已有套件怎么用

- 单 Suite 和多 Suite 都使用 `version: 4`。只有一个 Suite 时，`plan` 和 `run` 可以省略 `--suite`，也可以显式填写 `--suite cross-client-visibility`。多个 Suite 时必须选择一个，省略会提示可选名称。
- 新建文件建议文件名与 `name` 同名，`description` 会显示在离线摘要里。顶层 `name` 和多入口的 `suites` 不能混用。正式 Run 清单仍然显式指定 Suite 名。
- 原 `core-matrix.yaml` 保留给历史命令，正式索引和覆盖表只统计新入口。复测和续跑请保留对应版本的 Runner 和配置。见[旧入口迁移](../configs/suites/topics.md#旧入口迁移)。

已有 `coverage_rules` 配置可继续运行。新写的 Suite 和新导出的验收批次使用 `matrix`，需搭配新版 Runner。逐个 Suite 迁移时可先将键改成 `matrix` 并保持原列表，再按需把共用用例提到 Suite 的 cases。未声明顶层用例清单时，矩阵行仍可使用原有的显式列表或标签、分类选择器。声明清单后只允许 all 或其子集。一个 Suite 只能选用 matrix、coverage_rules、case_profiles 三种写法之一。
