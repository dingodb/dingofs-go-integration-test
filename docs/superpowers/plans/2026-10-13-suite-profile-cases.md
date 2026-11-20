# Suite 绑定 Profile 与用例清单实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 让一个 Suite 固定一套按角色指定的 Profile，并执行其选择的 cases；可选 `case_sets` 只复用用例清单。

**Architecture:** 在现有 Suite 加载器旁增加版本 2 解析与展开，将每个新 Suite 合成为一个现有 `environment.Config` group，继续走已有语义校验、runner 和报告。版本 1 与旧单文件格式保持可用。按领域迁移 40 集群 Suite，并用有效参数对照保护行为。

**Tech Stack:** Go、`go.yaml.in/yaml/v3`、现有 `internal/config`、`internal/runner`、`internal/report`。

**Spec:** `docs/superpowers/specs/2026-10-13-suite-profile-cases-design.md`

## Global Constraints

- 版本 2 Suite 固定一套角色 Profile；不得在同一 Suite 内切换 Profile 或混合单、双客户端 cases。
- `case_sets` 仅保存 case ID 列表；最终清单按引用顺序展开再接直接列出的 cases，重复 case 报错。
- Profile 只保存客户端 `conf`；端口、二进制和一致性条件属于 Suite。
- 新旧 Suite 表达不得同文件混用；版本 1 和旧单文件配置仍可加载。
- 版本 2 每个 Suite 合成一个有效 group，ID 为 Suite 名称；所有 cases 都写入严格必测清单。
- `.git` 在当前工作区不可写；不要把提交作为完成条件。

## Review Focus

- 使用了多个 case set 且直接列出 case 的 Suite：顺序固定，重复项报错；见 Task 1。
- 未选中的版本 2 Suite 配置错误：加载所选 Suite 时也必须报错；见 Task 1。
- 双客户端 Suite 中仅一个角色给出端口或 Profile：不能依赖默认值悄悄启动；见 Task 1。
- `--group` 搭配版本 2 Suite：明确拒绝，版本 1 行为不变；见 Task 2。
- 旧综合 Suite 拆分后，不能把其中任意一个新 Suite 的 PASS 当作原综合验收 PASS；见 Task 4 的迁移表与报告校验。

---

### Task 1: 版本 2 Suite 加载与展开

**Files:**
- Create: `internal/config/suites_v2.go`, `internal/config/suites_v2_test.go`
- Modify: `internal/config/suites.go`, `internal/environment/spec.go`

**Interfaces:**
- `LoadSelectedFile(path, suiteName string) (environment.Config, error)` 按版本分发。
- `LoadSuiteFile(path, suiteName string) (environment.Config, error)` 保持调用入口并分发版本 1/2。
- `environment.Config.SuiteVersion int` 让 runner 能区分版本 2 的选择语义。
- 版本 2 Suite 字段：`coverage_version`、`profiles`、`ports`、`cases`、`case_sets`、可选 `client_binary`、`consistency_contract`、`consistency_window`、`output`；顶层 `case_sets` 为 `map[string][]string`。
- 版本 2 当前限 Managed 模式；Attached 保持版本 1 格式。

- [ ] **Step 1: 写失败测试**：有效版本 2 文件中的两个 Suite 共享一个 case set，并有不同直接 cases；断言展开顺序、一个有效 group、Profile/端口/必测清单/来源哈希。加入重复 case、未知/未引用 case set、缺失角色/端口、单/双客户端混用、跨 Suite 重复端口、未选中 Suite 错误及新旧字段混用的负例。
- [ ] **Step 2: 运行** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/config -run 'TestSuiteV2' -count=1`；确认因版本 2 功能缺失而失败。
- [ ] **Step 3: 实现** 严格解析与展开。复用 `readStrictNode` 的键/别名/文件大小检查、现有环境/Profile 路径校验；为每个 Suite 合成一个版本 1 风格 group 和 `required` 后走 `loadWithLimit`。验证文件内全部 Suite，再返回所选 Suite。
- [ ] **Step 4: 重跑** `go test ./internal/config`（使用上述 GOCACHE/GOMODCACHE）；确认版本 1 和版本 2 测试均通过。

### Task 2: CLI、选择与报告边界

**Files:**
- Modify: `internal/runner/run.go`, `internal/runner/plan.go`, `internal/runner/plan_test.go`
- Modify: `internal/cli/cli_test.go`, `internal/report/model_test.go`

**Interfaces:**
- `configuration(Options)` 对版本 2 且 `GroupName != ""` 返回明确错误；版本 1 与旧配置继续支持 `--group`。
- 版本 2 报告 `SuiteName`、`CoverageVersion`、`Required`、`EffectiveProfiles`、`EffectiveGroups`、`SuiteComplete` 均对应唯一有效 group。

- [ ] **Step 1: 写失败测试**：版本 2 `--suite` 的计划只含选中 Suite 的 cases；`--group` 被拒绝；旧版 `--group` 仍可用；报告 JSON 保留 Profile 与 Suite 来源证据及严格必测结果。
- [ ] **Step 2: 运行** `go test ./internal/runner ./internal/cli ./internal/report`；确认新增断言失败。
- [ ] **Step 3: 使用 `SuiteVersion` 实现** 选择和报告语义，不改动客户端执行流程。
- [ ] **Step 4: 重跑** 相关包测试；确认通过。

### Task 3: 迁移 40-visibility 与 40-metadata

**Files:**
- Modify: `configs/suites/40-visibility.yaml`, `configs/suites/40-metadata.yaml`
- Modify: `internal/config/suite_migration_test.go`
- Modify: `docs/40-suite-migration.md`, `docs/environment-yaml-configuration.md`

**Interfaces:**
- visibility 中每个旧 group 变成一个版本 2 Suite；相同 cases 可通过 `case_sets` 复用。
- metadata 中每个旧 group 变成一个版本 2 Suite；保留当前 `11135–11144` 端口及 Profile。
- 旧版本 1 Suite 到新 Suite 集合的映射写入迁移表；不可沿用旧 `coverage_version` 表示单个新 Suite 已覆盖整个旧矩阵。

- [ ] **Step 1: 先写迁移对照测试**，逐个旧 group 对照新 Suite 的有效客户端 Profile、二进制、端口、用例顺序、契约与窗口；断言所有旧 group 都有且只有一个对应新 Suite。
- [ ] **Step 2: 运行对照测试**；确认因新 Suite 尚不存在而失败。
- [ ] **Step 3: 迁移两个文件** 并更新文档命令、覆盖版本和旧到新映射。保留旧 `configs/local/` 文件作历史对照。
- [ ] **Step 4: 运行** `go test ./internal/config ./internal/runner ./internal/cli`；确认迁移与选择行为通过。

### Task 4: 拆分 40-cache 综合 Suite 并总体验证

**Files:**
- Modify: `configs/suites/40-cache.yaml`, `internal/config/suite_migration_test.go`
- Modify: `docs/40-suite-migration.md`, `README.md`, `profiles/README.md`

**Interfaces:**
- 原 `dingostore-regression` 15 个有效 group 转成 15 个固定配置的版本 2 Suite，或合并仅当角色 Profile、二进制、端口及运行前提完全相同；本次优先一对一以保护报告追溯。
- 迁移表明确原综合验收由哪些新 Suite 共同覆盖；单个新 Suite 的结果不能代表原综合验收。

- [ ] **Step 1: 写失败迁移测试**：对原 15 个 group 建立完整映射；比较最终有效 Profile、角色、二进制、端口、cases、运行时限，并检查所有新 Suite 的用例并集覆盖原必测矩阵。
- [ ] **Step 2: 运行测试**；确认缺少新 Suite 导致失败。
- [ ] **Step 3: 迁移配置和文档**。对每个新 Suite 给独立覆盖版本；保留原 Profile 文件和现有端口，避免引入新的集群参数变更。
- [ ] **Step 4: 运行** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./...`；确认全部通过。
- [ ] **Step 5: 审核** 新旧 Suite 映射、报告覆盖语义和文档示例；记录集群实机尚未验证的边界。
