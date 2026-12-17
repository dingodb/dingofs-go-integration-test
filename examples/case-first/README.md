# 一份用例 YAML 能负责到哪里

以“写入 32 KiB，连续读回两次并校验，最后删除”为例。测试人员新增[一份用例](cases/filesystem/repeated_read.yaml)，复用已有的单端无缓存条件。回归负责人需要把它加入日常清单时，再单独改[一条选择](runs/regular.yaml)。

这是**配置设计样例**。只在临时副本里生成 v4 配置并编译 Runner。正式 Case 解析器尚不接受顶层 `profiles`，正式 Run 也还不接受这里的 `case` 简写。现有 Suite、Run、发布摘要和二进制均保持原样。

## 1. 试着新增一个用例

下面展示[完整文件](cases/filesystem/repeated_read.yaml)的紧凑写法。每次读都要独立检查长度和内容。

```yaml
id: data.repeated_read
name: 同一文件连续两次完整读回
profiles: [single.no-cache.stage-off]
parameters: {filename: read-twice.bin, version_size: 32KiB}
steps:
  - {actor: client1, operation: 写入文件, generation: 1, checks: [写入成功, 写入长度正确]}
  - {actor: client1, operation: 读回校验, generation: 1, checks: [读取长度正确, 完整内容一致]}
  - {actor: client1, operation: 读回校验, generation: 1, checks: [读取长度正确, 完整内容一致]}
  - {actor: client1, operation: 删除并确认, checks: [删除成功, 原路径不存在]}
```

- **用例作者**选择一个已经存在的条件 `single.no-cache.stage-off`。它在[基础拓扑](../../configs/profiles/topologies/no-cache-clients.yaml)中绑定一个客户端，使用[关闭数据读缓存和暂存的参数](../../configs/profiles/clients/local.yaml#L20)。机器和端口继续从环境清单获得。
- **框架**把用例正文交给原 Case 编译器，把条件翻译成 `integration` 的一条覆盖规则。现有 [full](../../configs/runs/full.yaml) 已选入这个入口，因此全量自动多一项。这是本试点的接入约定，其他类型的测试需匹配自己的规则。
- **回归负责人**只在决定纳入日常时增加下面这条选择。样例把它追加到现有 `regular` 引用的 `regression` 入口。实际的 75 项基线不需要重抄。

```yaml
# runs/regular.yaml 的新增部分
selections:
  - case: data.repeated_read
```

只有一个条件时允许省略 `profiles`。以后若该用例新增第二种条件，原来省略条件的日常选择会报错，要求明确选哪几种。这样一次扩展测试条件的变更不会悄悄扩大日常回归。

## 2. 实际影响

在 40 环境的配置上用当前源码编译 Runner，分别展开三次离线计划。前三列为计划执行项，挂载数只统计初始挂载。

| 变更 | 基础文件操作 | 冒烟 | 日常 | 日常批次 / 初始挂载 | 全量用例 / 场景 / 执行项 |
|---|---:|---:|---:|---:|---:|
| 原配置 | 26 | 14 | 75 | 21 / 32 | 136 / 250 / 274 |
| 新增一份用例，生成配对 | 27 | 14 | 75 | 21 / 32 | 137 / 251 / 275 |
| 再把用例加入日常 | 27 | 14 | 76 | 22 / 33 | 137 / 251 / 275 |

基础测试已有同条件的批次，新增后仍是 3 批、预计初始挂载 6 次。日常原有的单端无缓存组合开启了暂存，无法覆盖 `stage-off`，因此多出一个批次。新增用例经 `cases audit` 解析出 4 个步骤、6 项账本检查，两个读回步骤拥有独立的长度和内容检查。并发策略沿用框架的 `RunAlone / Unreviewed`，即在批次内独占执行。

**另做了一次手工对照。** 在独立副本中，将[原用例草稿](../step-preview/repeated_read.yaml)放入编译目录，并把 ID 追加到[现有单端规则](../../configs/suites/managed/filesystem/basic-operations.yaml#L37)。此方式和样例内联条件生成的全量矩阵摘要一致，均为 `e0c1f1b5…`。原有 274 项的顺序、来源入口、路由、场景 ID、用例定义与执行契约保持一致。原始 YAML 文件摘要会变化，不代表可以沿用旧报告续跑。

原发布计划有 259 项。新增后原摘要 `c03a0fee…` 不再匹配，发布校验按预期停止。新增项在全量中标为 `required`，仍须审核。样例不更新发布摘要，也不把待审核结果计入已确认的发布范围。

## 3. 两种提案是否相同

两者都把测试意图、可复用条件、回归选择与机器资源分开。**差别在于谁拥有“用例在哪些条件下需要验证”这份清单。** 命令行省掉 Suite 名称，只改变调用方式。

| 维护决策 | 独立维护场景表的方案 | Case 内联条件的方案 | 建议 |
|---|---|---|---|
| 新增普通读写 | 新增 Case，再去场景表配对 | Case 同时声明步骤和条件 | 常规固定组合采用内联 |
| 增加缓存对照 | 在场景表补一行 | 在该 Case 的 `profiles` 补一个引用 | 逐用例固定条件适合内联，跨用例动态矩阵继续集中维护 |
| 加入冒烟或日常 | Suite 选场景，再由 Run 选 Suite | Run 直接选用例及条件 | Run 负责范围，兼容 Suite 自动生成 |
| 分配客户端和缓存资源 | 拓扑与环境分工 | 预设与环境分工 | 对测试人员统一称“测试条件”，内部保留客户端参数、拓扑、资源、隔离和一致性约定 |
| 发布核对 | 复用原发布校验 | 建议与日常查询解耦 | 查询显示有效结果和待复核状态，正式发布继续严格校验 |

同一项固定配对只允许一个可编辑来源。迁移时，已内联的配对如果还从手写场景表进入，应报告冲突；多个 Run 可以分别选择同一配对。筛选和报告用的场景目录由框架生成。

## 4. 用真实的多条件用例检验边界

下面只展示目标格式的字段片段。[跨端关闭后可见性](../../internal/cases/definitions/data/close_to_open_visibility.yaml)的步骤和检查保持原样。

```yaml
# Case 需要验证四种条件
id: data.close_to_open_visibility
profiles:
  - dual.no-cache.stage-on
  - dual.local-read.stage-off
  - dual.shared-remote.fill-on-write
  - dual.local-writeback.default-suffix
```

```yaml
# 40 冒烟清单只选其中三种，节选
selections:
  - case: data.close_to_open_visibility
    profiles:
      - dual.local-read.stage-off
      - dual.shared-remote.fill-on-write
      - dual.local-writeback.default-suffix
```

实际 40 冒烟选 3 种，日常选 4 种，全量有 4 个独立场景、11 个执行项。无缓存组合来自两个入口，其余三种各来自三个入口。当前 `close-to-open` 的 `jobs` 为 1，部分其他入口为 2。若只保留四个配对并按场景 ID 去重，会少 7 条执行记录。迁移应保留各来源的会话、顺序和调度，是否减少重复执行另行评估。[场景 ID](../../internal/runner/scenario.go#L15)不包含这些调度信息。

另外三种情况不能靠一张固定组合列表覆盖。

- **不同站点**。16 环境还通过 [Attached 的 cross-client](../../configs/suites/attached/filesystem.yaml) 选入同一用例。上面四项只是 40 Managed 样例。站点特有的挂载绑定留在环境或专项编排中，不能据此声称 16 的挂载等同于某个指定缓存模式。
- **缓存矩阵**。[单端缓存](../../configs/suites/managed/client/cache.yaml#L16)中 `all` 允许静态排除不适用组合，`required_profiles` 另保必测下限。[显式列表](../../internal/config/coverage_rules.go#L114)在严格模式下要求列出的配置都适用。把当前 33 个入选项抄进用例会改变未来扩展规则，也会丢失 89 个排除项的解释。
- **纯缓存成员**。[双目录预设](../../configs/profiles/topologies/cache-capacity.yaml#L6)已经封装了隔离池、成员、初始状态和磁盘布局。这里只需让用例引用 `directories`。有些联测还从 [Suite 的默认资源](../../configs/suites/managed/distributed-cache/integration.yaml#L9)继承隔离池，迁移时要一起解析。测试条件的含义比客户端拓扑更广。

## 5. 对现有复杂度的复核

**冒烟的三个名字确实容易误导。** [fs.smoke](../../internal/cases/definitions/fs/smoke.yaml) 是唯一标记为 `smoke` 的用例，40 的[冒烟计划](../../configs/runs/smoke.yaml)没有选它。实际选中的 9 个用例、14 个场景全部是 `regression` 级别。16 的 Attached 冒烟却包含它。建议由 Run 唯一定义某次回归的成员，Case 元数据用于查询和限制。移除 `run_level` 前要保留 [nightly 不被标签或分类自动选中](../../internal/config/catalog_selection.go#L56) 的保护。

**72% 说明固定配对很常见。** 按 40 全量的 `scenario_id` 对每个用例去重，1、2、3、4、7 种及以上场景分别对应 98、16、3、13、6 个用例。98 个单场景用例中，按 `cases audit` 的进程故障标志及能力字段统计，9 个涉及进程故障，10 个涉及文件系统控制，2 个涉及特权磁盘夹具。按 [Case.Reusable()](../../internal/cases/registry.go#L203) 单独统计，136 个用例中 13 个可由动作独立决定实现，98 个中有 5 个符合该条件。这是现有实现的复用指标，不能用来估算未来能写多少 YAML。配置能隐藏资源细节，新增专用动作和判定仍需要框架实现。

**日常范围包含全部冒烟场景，但不能直接拼接。** 40 环境按场景 ID 核对，14 个冒烟场景都已在 75 个日常场景中。无缓存的 `meta.rename_visibility` 和 `data.fsync_visibility` 在冒烟中是第 1、2 项，在日常中是第 34、38 项。若把 `include: smoke.yaml` 解释为把任务放到开头，执行顺序就会变化。可以先校验集合包含关系，保持各自的顺序和组批规则。

**查询与发布之间存在真实耦合。** 只注册新用例而未配对时，[全量校验](../../internal/regression/plan.go#L480)会报缺少该用例。配对之后，[发布校验](../../internal/regression/release.go#L60)会发现矩阵改变。此时查询旧用例 `suites find --case data.fsync_visibility` 也失败，因为[索引先加载所有 Run](../../internal/suiteindex/index.go#L298)，任一错误都会中止。[单文件查询](../../internal/cli/configuration.go#L99)与 `cases show` 仍可使用。

建议先把索引分为本地用例与条件、各个 Run 的覆盖结果、发布校验状态三部分。某个 Run 失败时，只对该列标记“未知，待复核”并附错误。发布和 CI 校验继续失败。当前样例只验证了行为，没有改正式查询实现。

## 6. 如何复核和推广

在仓库根目录使用 Python 3、PyYAML、Go 1.24 及本项目的 Go 依赖。Go 模块若已缓存，可用 `GOPROXY=off` 避免下载。构建缓存目录需可写。

```bash
python3 examples/case-first/preview.py
```

[验证程序](preview.py)在临时目录编译两次 Runner，依次验证原配置、内联条件、追加日常选择，最后核对发布状态。它只处理这个新增的普通用例和日常增量，使用实际 40 环境 YAML 做离线计划，未探测或操作集群。手工配对、查询失败复现和全库统计是独立对照，未放入日常样例脚本。

当前工作机有现成的 Go 模块下载缓存。如果默认 Go 缓存不可写，可用下面的命令在临时目录单独构建。

```bash
verify_dir=$(mktemp -d)
GOCACHE="$verify_dir/build" GOMODCACHE="$verify_dir/mod" \
  GOPROXY=file:///tmp/go-auto-gomod/cache/download python3 examples/case-first/preview.py
```

建议先解耦查询，再在 `basic-operations/integration` 试点。先让新旧入口对同一输入生成等价计划，校验用例和条件、顺序、契约、路由、权限、会话、超时、并发和挂载数。再把纯名单型 Suite 交给生成器维护。动态矩阵、故障、观察、现场路由和发布例外保留显式编排，逐项验证后再迁移。
