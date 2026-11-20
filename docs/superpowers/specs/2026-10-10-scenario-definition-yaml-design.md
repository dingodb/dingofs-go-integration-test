# DingoFSTest 场景定义 YAML 设计

日期：2026-10-10  
状态：待用户审阅

## 1. 目标

为每个测试场景提供一份可直接阅读、检索和评审的 YAML 定义，使用户无需阅读 Go 实现即可理解：

- 用例用途和设计目标；
- 前置条件、参与角色和能力要求；
- 用例步骤及每一步的预期检查；
- 数据规模、通过条件和已知边界。

保留 Go 对复杂执行逻辑、错误处理、多客户端协调和证据采集的实现能力，不建设 YAML 测试执行 DSL。

## 2. 成功标准

1. 当前每个已注册 Go 场景恰好对应一个 YAML 定义，反向亦然。
2. 用户打开单个 YAML 即可理解该场景的用途、步骤、检查和限制。
3. `dingofs-test cases list/show/validate` 可读取同一份定义。
4. 场景定义编译进二进制，远端运行不依赖外部 YAML 目录。
5. YAML 中的检查契约是 `Required` 和 `MinVerifiedBytes` 的唯一来源，Go 不再重复声明。
6. 未知字段、重复 ID、缺失 handler、孤立 handler、重复检查项或不合法定义在测试或启动阶段被拒绝。
7. 现有运行行为、环境 YAML 和报告判定语义保持兼容。

## 3. 不在范围内

- 不允许 YAML 执行 shell、command、loop、条件分支或并发编排。
- 不把客户端挂载、卸载和 GroupSession 生命周期复制到场景步骤。
- 不在首版提供可视化 Web 页面。
- 不把真实集群 Profile、主机、端口或缓存成员写进场景定义。
- 不在首版重新设计现有 scenario handler、Ledger 或报告模型。
- 不把验收记录和历史运行结果写入场景 YAML。

## 4. 职责边界

| 层 | 唯一职责 | 典型内容 |
| --- | --- | --- |
| 场景定义 YAML | 测什么及静态契约 | 名称、说明、角色、前提、步骤、检查项、通过条件、限制 |
| Go handler | 怎样可靠执行 | POSIX 操作、轮询、同步、错误分类、证据采集 |
| 环境 YAML | 在哪里及以什么配置运行 | 集群、client binary、Profile、缓存组、场景选择 |
| 报告 | 本次实际发生了什么 | 检查结果、观察记录、环境证据、清理状态 |

场景 YAML 中的步骤是结构化设计说明，不是解释执行的指令。环境准备和回收由 GroupSession 统一管理，不出现在每个场景定义中。

## 5. 文件布局

```text
internal/cases/
  definitions/
    fs/
      smoke.yaml
    data/
      overwrite.yaml
      overwrite_visibility.yaml
      unlink_recreate_visibility.yaml
      truncate_visibility.yaml
      truncate_extend_zero_fill.yaml
    metadata/
      rename_visibility.yaml
    cache/
      remote_read.yaml
      remote_overwrite_visibility.yaml
      remote_shared_overwrite_visibility.yaml
  definition.go
  definition_load.go
  registry.go
```

目录只服务于浏览和分类，运行时身份始终由 YAML 内的稳定 `id` 决定，不能依赖文件路径推导 ID。

## 6. YAML Schema

首版定义格式如下：

```yaml
version: 1

id: data.unlink_recreate_visibility
name: 删除后同路径重建可见性
description: |
  验证读端预热旧对象后，写端删除该对象并在相同路径创建新对象，
  读端不会持续返回删除前的数据。

category: data-consistency
run_level: regression

tags:
  - multi-client
  - cache-invalidation
  - unlink
  - recreate

roles:
  writer:
    required: true
  reader:
    required: true
    independent_mount: true

requirements:
  same_filesystem: true
  operations: [write, read, unlink, exists]
  consistency_contracts: [close-to-open, bounded-convergence]

parameters:
  filename: payload
  version_size: 64KiB

steps:
  - id: publish-v1
    actor: writer
    description: 写入确定性的第一版内容
    expected: [write-complete/v1]

  - id: observe-v1
    actor: reader
    description: 重新打开并读取 v1，建立旧对象基线
    expected:
      - reader-converged/v1
      - reader-length/v1
      - reader-content/v1

  - id: delete-v1
    actor: writer
    description: 删除旧对象并等待 reader 确认路径不存在
    expected:
      - reader-delete-converged/v1
      - reader-deleted/v1

  - id: recreate-v2
    actor: writer
    description: 在相同路径创建第二版对象并由 reader 验证
    expected:
      - write-complete/v2
      - reader-converged/v2
      - reader-length/v2
      - reader-content/v2

  - id: cleanup
    actor: writer
    description: 删除第二版对象并确认最终清理可见
    expected:
      - reader-cleanup-converged
      - reader-cleaned

verification:
  min_verified_bytes: 131072
  pass_criteria: |
    删除必须先对 reader 可见；重建后 reader 必须在契约窗口内读取到
    完整 v2。持续返回 v1、长度错误、混合内容或超时均为失败。

limitations:
  - 当前每版数据为 64 KiB
  - 不覆盖并发 unlink/create
  - 不验证远程缓存读取一定命中缓存节点
  - 不覆盖客户端或服务端故障恢复
```

### 6.1 字段规则

- `version`：首版只能为整数 `1`。
- `id`：稳定英文标识，格式为小写点分段；禁止从文件名自动生成。
- `name`、`description`、`pass_criteria`：面向用户，不能为空。
- `category`：首版允许 `filesystem-function`、`data-consistency`、`metadata-consistency`、`cache`。
- `run_level`：首版允许 `smoke`、`regression`、`nightly`。
- `tags`：小写短横线格式，去重后至少一个。
- `roles`：键为逻辑角色；当前仅允许 `primary` 或 `writer`/`reader` 组合。
- `requirements.operations`：描述场景需要的逻辑能力，不携带物理环境参数。
- `parameters`：只保存帮助理解场景的稳定默认参数；运行时暂不允许环境 YAML 覆盖这些值。
- `steps`：按执行顺序展示；`id` 在单个场景内唯一，`actor` 必须引用已声明角色。
- `steps[].expected`：非空检查键列表；所有步骤合并后构成运行时 `check.Spec.Required`。
- `verification.min_verified_bytes`：非负整数，直接构成运行时 `check.Spec.MinVerifiedBytes`。
- `limitations`：必须至少声明一项明确边界，避免将窄场景误读为完整能力证明。

所有结构体使用严格 YAML 解码；任何未知字段、重复映射键和类型错误都必须拒绝。

## 7. Go 数据模型和注册方式

定义层使用强类型结构：

```go
type ScenarioDefinition struct {
    Version      int                    `yaml:"version" json:"version"`
    ID           string                 `yaml:"id" json:"id"`
    Name         string                 `yaml:"name" json:"name"`
    Description  string                 `yaml:"description" json:"description"`
    Category     string                 `yaml:"category" json:"category"`
    RunLevel     string                 `yaml:"run_level" json:"run_level"`
    Tags         []string               `yaml:"tags" json:"tags"`
    Roles        map[string]RoleDefinition `yaml:"roles" json:"roles"`
    Requirements Requirements           `yaml:"requirements" json:"requirements"`
    Parameters   map[string]string      `yaml:"parameters" json:"parameters"`
    Steps        []StepDefinition       `yaml:"steps" json:"steps"`
    Verification VerificationDefinition `yaml:"verification" json:"verification"`
    Limitations  []string               `yaml:"limitations" json:"limitations"`
}
```

Go handler 注册表只声明 ID 与实现的绑定：

```go
var handlers = map[string]func(context.Context, *CaseContext) error{
    "fs.smoke":                         Smoke,
    "data.overwrite":                   Overwrite,
    "data.overwrite_visibility":        OverwriteVisibility,
    "data.unlink_recreate_visibility":  UnlinkRecreateVisibility,
}
```

加载器将 YAML 定义与 handler 合并为现有 Runner 使用的 `Scenario`。`Scenario.Spec.Required` 按步骤顺序展平 `expected`，`MinVerifiedBytes` 来自 `verification`。双客户端要求由角色定义派生，不再维护单独的 `Dual` 真值来源。

## 8. 加载和内嵌

定义通过 `go:embed` 编译进二进制：

```go
//go:embed definitions/**/*.yaml
var definitionFiles embed.FS
```

加载过程：

1. 按文件路径排序，确保稳定输出。
2. 严格解析每份 YAML。
3. 对单份定义执行字段和交叉引用校验。
4. 检查全局 ID 唯一性。
5. 检查定义与 handler 双向一一对应。
6. 构造运行时 `Scenario` 并按 ID 排序。
7. 计算每份定义原始字节的 SHA-256，供展示和报告记录使用。

定义加载失败属于程序或发布包错误。CLI 返回非零退出码，不允许静默跳过错误定义。

## 9. CLI 用户体验

新增顶层命令：

```text
dingofs-test cases list
dingofs-test cases show <scenario-id>
dingofs-test cases validate
```

### 9.1 `cases list`

默认输出稳定表格：ID、中文名、category、run level、roles。支持：

```text
--tag <tag>
--category <category>
--run-level <level>
--format table|json|yaml
```

多个过滤条件取交集。无匹配不是定义错误，返回空结果和退出码 0。

### 9.2 `cases show`

默认以适合终端阅读的顺序输出用途、角色、要求、参数、编号步骤、检查、通过条件和限制。支持 `--format json|yaml` 输出结构化定义。未知 ID 返回非零退出码并列出最接近的稳定 ID 候选。

### 9.3 `cases validate`

执行与程序启动相同的全量严格校验。成功输出定义数量和摘要，失败列出文件、字段路径和原因并返回非零退出码。

### 9.4 `plan --describe`

在现有 PlanItem 的 READY/BLOCKED/MISSING 信息后附加场景名称和单行描述。它不重复完整步骤；完整内容由 `cases show` 提供。

## 10. 报告兼容性

首版不修改现有 CaseResult 的通过判定。报告增加可选字段：

```json
{
  "scenario_name": "删除后同路径重建可见性",
  "scenario_definition_version": 1,
  "scenario_definition_sha256": "..."
}
```

旧报告读取者可以忽略新字段。报告不复制完整 description 和 steps，避免每次运行产生大量重复文本；通过 ID 和摘要可精确追溯运行时定义。

## 11. 自动文档

提供确定性生成器，从内嵌定义生成用例总览 Markdown。生成结果包含：

- 按 category 的用例表；
- ID、名称、run level、角色和标签；
- 每个场景定义 YAML 的相对链接；
- 不复制完整步骤和长描述。

生成文件需要明确标记“自动生成，请勿手工编辑”。现有 `internal/cases/README.md` 中的长篇判读说明和对照分析继续手工维护；重复的场景总览表由生成文件替代。

## 12. 校验和测试策略

### 12.1 定义解析测试

覆盖：有效定义、未知字段、重复键、非法版本、非法 ID、非法 category/run level、重复 tag、非法角色组合、未知 actor、重复 step ID、空 expected、重复检查键和负校验字节数。

### 12.2 注册完整性测试

覆盖：缺失 handler、孤立 handler、重复场景 ID，以及当前全部场景成功绑定。

### 12.3 行为契约测试

每个场景至少有一个成功路径测试，使用由 YAML 生成的 Spec 执行真实 handler，并要求 `Ledger.Finish()` 为 PASS。这证明 handler 实际产生了 YAML 声明的所有检查项和最低校验字节数。关键失败路径继续保留独立测试。

### 12.4 CLI 测试

覆盖稳定排序、各类过滤、table/json/yaml 输出、未知 ID、无匹配和校验失败退出码。

### 12.5 兼容性测试

现有环境 YAML 不修改场景 ID即可继续加载；现有 plan、run、JSON/JUnit 报告测试必须保持通过。

## 13. 迁移策略

迁移一次完成，不保留两个可长期并行的 Catalog：

1. 先实现定义类型、严格加载器和校验测试。
2. 添加当前 10 个场景 YAML，但暂不切换 Runner。
3. 增加 handler 注册表和双向完整性测试。
4. 将运行时 Catalog 切换为 YAML 定义与 handler 的组合结果。
5. 删除 Go 中重复的 `Dual`、`Spec.Required` 和 `MinVerifiedBytes` 声明。
6. 实现 `cases list/show/validate`。
7. 增加 `plan --describe` 和报告摘要字段。
8. 生成用例索引，并清理 README 中已重复的信息。
9. 运行普通测试、race、vet、build 和现有配置解析测试。

迁移期间不得让缺定义或缺 handler 的场景进入可运行状态。任何阶段都必须保持现有场景 ID 稳定。

## 14. 设计取舍

### 14.1 选择 YAML sidecar，而不是 Go 内嵌描述

YAML 更适合测试人员直接浏览、代码评审、全文搜索和跨语言工具处理。严格 Schema、内嵌和一一对应校验承担一致性成本。

### 14.2 选择描述性步骤，而不是执行步骤

分布式文件系统场景需要轮询、并发、错误码、上下文取消和证据归因。保留 Go 执行避免构建第二套不完整编程语言。

### 14.3 选择字段级唯一来源，而不是全文件唯一来源

用户意图和静态契约只能在 YAML 定义；执行算法只能在 Go handler。两者通过稳定 ID 和检查键形成接口，不复制同一字段。

### 14.4 不在场景中重复生命周期

当前 Runner 按组共享客户端生命周期。场景 YAML 只声明所需角色和能力，不写 mount、verify clients、unmount 等步骤，避免错误描述真实执行模型。

## 15. 后续扩展

首版稳定后可以增加：

- 中英文展示字段；
- 场景之间的 related cases；
- requirement 到环境能力探测的自动适用性判断；
- 用例覆盖矩阵和静态网站；
- 设计变更 diff 和报告定义哈希审计。

这些扩展不能改变首版原则：YAML 不成为执行 DSL，环境配置不进入场景定义，静态契约不在 Go 中重复维护。
