# Environment Mode Case Matrix Implementation Plan

> 历史实施计划：本计划的三文件布局已被确认后的[双客户端重挂载合并计划](2026-10-15-dual-client-lifecycle-consolidation.md)调整。当前可执行入口见 [40 集群 Suite 配置迁移](../../40-suite-migration.md)。

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将 40 Managed 环境现有 33 个执行单元整理成按有效客户端配置和生命周期边界组织的单客户端、双客户端、重启恢复三套 Scenario 矩阵，保持原有用例覆盖和可追溯的覆盖版本。

**Architecture:** 只用现有 v2 `scenarios` + `suites` 格式，三个 YAML 各引用同一个 `40-dingostore` environment；每个 Scenario 固定角色 Profile、运行条件和有序 cases。迁移按文件逐步移动原定义，阶段结束时不保留活动的重复入口；严格覆盖由 `LoadSuiteFile` 展开的有效 Group 验证。

**Tech Stack:** Go、`go.yaml.in/yaml/v3`、现有 `internal/config`/`internal/runner`、YAML、Markdown。

**Spec:** `docs/superpowers/specs/2026-10-15-environment-mode-case-matrix-design.md`

## Global Constraints

- 一个 Scenario = 一套固定角色 Profile + 一次 Prepare/Close + 有序 cases；Suite 在同一文件内选择 Scenario。
- 不从 `tags`、`run_level` 生成 Profile × case 笛卡尔积；13 个 `cache.*` 定义按设计文档的显式矩阵映射。
- 保留 40 Managed 环境的 36 个不同 case ID；只消除 `remote-cache-read` 与 `cache-mode-remote-only-fill-true-cto` 的重复 case 入口。两个 remote-only writeback 组合都运行 `cache.remote_writeback_read`。
- 重挂载路径的四个 case 各有独立 Scenario：`data.chunk_boundary_partial_overwrite`、`data.remount_persistence`、`data.writeback_restart_recovery`、`data.writeback_remote_persistence`。
- 所有三个新文件维持 `coverage: strict`、`jobs: 1`、`group_jobs: 1`；不同 Scenario 的端口在全部 `40-*.yaml` 中唯一。
- 旧覆盖报告保留历史身份；新组合使用新 `coverage_version`。11 个 cache mode 的版本仍带 `-config-`，不可宣称旧参考用例对象存储和 `used_bytes` 已完整覆盖。
- 不修改 `configs/suites/16-tikv.yaml`、Runner 生命周期、case 定义或旧 `configs/local/` 历史配置；跨文件聚合不是本次范围。
- 当前工作区的 `.git` 是空目录，并非有效 Git repository，无法创建 worktree 或提交；用文件检查和测试结果记录每个任务的完成状态。

## Review Focus

- 聚合 Suite 选择多个 Scenario：每个 Group 必须有自己的 cases、角色 Profile 和 Required；见 Task 1/2/3 的聚合断言。
- 文件迁移期间端口重复：按最终解析出的全部 Group 检查每个 `file + scenario + role`，同一 Scenario 被多个 Suite 引用只计一次；见 Task 2。
- 同名 Profile 的实际参数不同，或异名 Profile 的参数相同：比较解析后的角色参数、二进制和收敛条件；见 Task 1/2。
- 一个普通用例依赖此前重启/缓存清理的副作用：合并前确认其目录与计数器独立；集群抽样不成立时保持独立 Scenario；见 Task 2/4。
- 迁移后历史命令和文档链接指向已删除 YAML：更新当前用法与源文件链接，历史报告仍说明当时版本；见 Task 1/2/3。

---

## File map and chosen names

| 文件 | 职责 |
| --- | --- |
| `configs/suites/40-single-client-modes.yaml` | 11 个 `cache-mode-*` Scenario、`local-read-off-v1`、`local-read-on-v1`；同名单场景 Suite、`cache-mode-all`（11 个）与 `single-client-all`（13 个）。 |
| `configs/suites/40-dual-client-modes.yaml` | 9 个普通双客户端 Scenario；同名单场景 Suite 与 `dual-client-all`。 |
| `configs/suites/40-lifecycle-modes.yaml` | 4 个重挂载/恢复 Scenario；同名单场景 Suite 与 `lifecycle-all`。 |
| `internal/config/cache_mode_suite_test.go` | 11 个缓存模式的参数、专项 cases 与聚合断言；迁入新路径。 |
| `internal/config/suite_migration_test.go` | 源→目标用例集合、有效配置、全部场景端口唯一及每个 Suite 可加载的校验。 |
| `internal/config/visibility_suite_test.go` | 两套旧 visibility 五用例在新双客户端矩阵中的覆盖和实际配置对照。 |
| `internal/config/mode_matrix_suite_test.go` | 三个新文件的 Scenario 身份、case 顺序、角色、端口、必测清单、聚合与生命周期隔离。 |
| `internal/cli/cli_test.go`, `internal/runner/plan_test.go` | 将原 `40-visibility.yaml` 的计划/CLI 用例指向迁移后的双客户端入口，保持选择和报告边界断言。 |
| `docs/40-suite-migration.md`, `docs/40-cache-mode-config-coverage.md`, `profiles/README.md`, `internal/cases/README.md`, `README.md` | 当前命令入口和迁移表；历史验收记录只修正失效链接并注明新旧配置来源。 |

迁移中删除 `configs/suites/40-cache-mode.yaml`、`40-cache.yaml`、`40-metadata.yaml`、`40-visibility.yaml`，不留下活动的重复 Scenario。Profile 仍由原 `profiles/*.yaml` 提供；目标双客户端文件使用 `test:local-read-off` 和 `test:metadata-cache-off` 作为 baseline/metadata-off 的规范名称。

### Task 1: 单客户端矩阵与旧入口移动

**Files:**
- Create: `configs/suites/40-single-client-modes.yaml`, `internal/config/mode_matrix_suite_test.go`
- Modify: `configs/suites/40-cache.yaml`, `internal/config/cache_mode_suite_test.go`, `internal/config/suite_migration_test.go`
- Modify: `docs/40-cache-mode-config-coverage.md`, `profiles/README.md`, `internal/cases/README.md`
- Modify: `docs/40-cache-mode-fill-false-cto-validation.md`, `docs/40-cache-mode-remote-read-validation.md`（当前配置链接）
- Delete: `configs/suites/40-cache-mode.yaml`

**Interfaces:**
- 新文件引用 `../../profiles/cache-mode.yaml`、`../../profiles/40-common.yaml`、`../../profiles/40-cache-modes.yaml`。
- 原 11 个 `cache-mode-*` Scenario 和各自有序的 `fs.smoke`, `data.overwrite`, 专项 cache case 保持原参数/端口；两个 v1 Scenario 分别是 `local-read-off-v1` 和 `local-read-on-v1`，二进制均为 `/home/dingofs/.dingo/components/dingo-client/v1/dingo-client`，cases 为 `fs.smoke`, `data.overwrite`。
- 11 个单模式 Suite 的覆盖版本从 `...-config-v1` 改为 `...-config-v2`；`cache-mode-all` 为 `40-cache-mode-all-config-v2`，只包含 11 个缓存模式；`single-client-all` 为 `40-single-client-all-v1`，再追加两个 v1 Scenario。v1 两个单入口的版本为 `40-local-read-off-v1binary-v1`、`40-local-read-on-v1binary-v1`。
- 从旧 `40-cache.yaml` 移除 `local-read-off`、`local-read-on`、`remote-cache-read` 三个 Suite；后者的 `cache.remote_read` 已由 `cache-mode-remote-only-fill-true-cto` 覆盖。

- [ ] **Step 1: 写失败测试。** 在 `mode_matrix_suite_test.go` 添加 `TestFortySingleClientModeMatrix`：逐个加载 13 个单入口，断言 11 个缓存模式的 Profile 参数和 cases 与 `cache_mode_suite_test.go` 的既有表一致，两个 v1 入口的二进制/参数/cases 正确；断言 `cache-mode-all` 恰有 11 个 Group、`single-client-all` 恰有 13 个 Group，顺序、Required 和覆盖版本准确。
- [ ] **Step 2: 运行红灯。** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/config -run 'TestFortySingleClientModeMatrix' -count=1`；预期因为新文件不存在而失败。
- [ ] **Step 3: 迁移 YAML。** 新建目标文件并沿用旧单模式 Scenario ID、case 顺序和专用端口 `11505/11506`；把两个 v1 Suite 改为 Scenario + 单入口；从 `40-cache.yaml` 删除已迁/重复的三个 Suite，再删除旧 `40-cache-mode.yaml`。对新文件设 `run.timeout: 120m`，作为 13 组合聚合的起始预算；其余 run 字段沿用旧值。
- [ ] **Step 4: 更新受影响测试和当前文档。** 将 `cache_mode_suite_test.go` 的路径及版本断言改为目标文件；`suite_migration_test.go` 中把两个 v1 源 group 映射到新入口，并不再期待旧 `remote-cache-read` 有独立 Suite；更新上述文档的可执行命令及失效链接。历史报告 JSON 的原始路径、哈希不回写。
- [ ] **Step 5: 运行绿灯。** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/config -count=1`；预期全部通过，且 `16-tikv` 迁移测试仍通过。

### Task 2: 双客户端普通组合及端口校验

**Files:**
- Create: `configs/suites/40-dual-client-modes.yaml`
- Modify: `configs/suites/40-cache.yaml`, `internal/config/mode_matrix_suite_test.go`, `internal/config/suite_migration_test.go`, `internal/config/visibility_suite_test.go`
- Modify: `internal/cli/cli_test.go`, `internal/runner/plan_test.go`
- Modify: `docs/40-suite-migration.md`, `profiles/README.md`, `README.md`
- Delete: `configs/suites/40-metadata.yaml`, `configs/suites/40-visibility.yaml`

**Interfaces:**
- 双客户端普通 Scenario、端口及 cases 按下表固定。case ID 的精确顺序采用设计文档“完整 case ID 分配”一节的顺序；每个单入口 Suite 与 Scenario 同名，覆盖版本为 `40-<scenario-id>-v1`，`dual-client-all` 为 `40-dual-client-all-v1`。

| Scenario ID | writer → reader | 端口 writer/reader | case 数 |
| --- | --- | --- | --- |
| `dual-baseline` | `test:local-read-off` → 同名 | 11135/11136 | 16 |
| `dual-reader-metadata-off` | `test:local-read-off` → `test:metadata-cache-off` | 11027/11028 | 8 |
| `dual-local-read-on` | `test:local-read-on` → 同名 | 11031/11032 | 3 |
| `dual-remote-reader` | `test:local-read-off` → `remote-cache-fill` | 11021/11022 | 3 |
| `dual-remote-shared` | `remote-cache-fill` → 同名 | 11023/11024 | 3 |
| `dual-writeback` | `test:local-writeback` → 同名 | 11045/11046 | 3 |
| `dual-reader-vfs-dentry-off` | `test:local-read-off` → `dentry-off` | 11139/11140 | 1 |
| `dual-reader-vfs-inode-off` | `test:local-read-off` → `inode-off` | 11141/11142 | 1 |
| `dual-reader-fuse-off` | `test:local-read-off` → `fuse-off` | 11143/11144 | 1 |

- 新文件引用 `40-common.yaml`、`40-cache-modes.yaml`、`40-metadata-isolation.yaml`，所有双客户端组使用 `bounded-convergence`、`10s` 和 `main` 二进制。普通组含 `cache.remote_overwrite_visibility`、`cache.remote_shared_overwrite_visibility`、`cache.rename_overwrite_atomicity` 各一次。
- 迁移完本任务后，`40-cache.yaml` **临时只保留**三个直接 Suite：`consistency-baseline` 只含 `data.chunk_boundary_partial_overwrite`，`remount-persistence` 只含原 case，`rename-overwrite-writeback` 只含两个重启/持久化 case；原端口和 Profile 暂保持，Task 3 再移动。

- [ ] **Step 1: 写失败测试。** `TestFortyDualClientModeMatrix` 逐个加载九个单入口，断言角色的有效 Profile、二进制、契约/窗口、端口、cases、Required、覆盖版本；加载 `dual-client-all`，断言九个 Group 顺序和全部必测项。`TestFortyDualMatrixCoversLegacyCases` 从旧 `configs/local/` 的 40 配置及可见性用例来源汇总对应普通 case，验证每个角色配置下的 case 集合与目标一致，四个重挂载 case 留给 Task 3。
- [ ] **Step 2: 运行红灯。** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/config -run 'TestFortyDual' -count=1`；预期新双客户端文件缺失。
- [ ] **Step 3: 迁移 YAML。** 建立九个 Scenario 和十个 Suite，`run.timeout: 120m`；从 `40-cache.yaml` 移除普通组，缩减两个混合组的 case 清单但保留其旧端口，并把临时 Suite 的覆盖版本改为 `40-consistency-baseline-chunk-migration-v1`、`40-rename-overwrite-writeback-restart-migration-v1`；删除两个已迁空文件。按表设置新的独立端口，不使用已被临时生命周期组占用的端口。
- [ ] **Step 4: 修正配置测试。** 改 `TestFortySuitePortsDoNotOverlap` 为遍历所有所选 Suite 的**全部** Group，以 `文件 + Group ID` 去重后检查端口；将 `TestFortyV2SuitesPreserveEachEffectiveGroup` 改成按源 group 的每个 case 核对目标组合的角色有效参数、二进制、契约与窗口，允许显式记录的端口变化，重挂载 case 则对照临时 Suite。将旧 visibility 测试指向 `dual-baseline`、`dual-reader-metadata-off`，比较那五个 ID 与实际 Profile，而非要求目标 Scenario 只有五个 case；同步更新 CLI/Runner 的计划测试路径和 Suite 名。
- [ ] **Step 5: 更新文档并运行绿灯。** 更新 40 当前命令入口和迁移表；运行 `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/config ./internal/runner ./internal/cli -count=1`，预期全部通过。

### Task 3: 独立生命周期组合与清理旧文件

**Files:**
- Create: `configs/suites/40-lifecycle-modes.yaml`
- Modify: `internal/config/mode_matrix_suite_test.go`, `internal/config/suite_migration_test.go`
- Modify: `docs/40-suite-migration.md`, `docs/40-cache-mode-config-coverage.md`, `README.md`
- Delete: `configs/suites/40-cache.yaml`

**Interfaces:**
- 四个 Scenario 分别是：`lifecycle-chunk-boundary-baseline`（baseline/baseline、11025/11026、`data.chunk_boundary_partial_overwrite`）；`lifecycle-remount-baseline`（baseline/baseline、11035/11036、`data.remount_persistence`）；`lifecycle-writeback-restart`（local-writeback/local-writeback、11043/11044、`data.writeback_restart_recovery`）；`lifecycle-writeback-persistence`（local-writeback/local-writeback、11037/11038、`data.writeback_remote_persistence`）。全部是双客户端、`bounded-convergence`、`10s`、`main` 二进制。
- 每个同名单入口 Suite 的覆盖版本为 `40-<scenario-id>-v1`；`lifecycle-all` 为 `40-lifecycle-all-v1`。目标文件引用 `40-common.yaml`、`40-cache-modes.yaml`，`run.timeout: 90m` 起步；聚合超时应按四个独立用例的实际预算复核并调整，不能沿用任一旧单用例的上限当作整套矩阵上限。

- [ ] **Step 1: 写失败测试。** `TestFortyLifecycleModeMatrix` 断言四个单入口各仅一项 case 和一个独立 Group、上述角色/端口/窗口及 Required；`lifecycle-all` 恰有四个不同 Session/Group，顺序与版本准确。加用例清单断言：三个新文件合计覆盖设计文档的全部 36 个 case ID，且双客户端专项 cache ID 各有一个目标组合。
- [ ] **Step 2: 运行红灯。** `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./internal/config -run 'TestFortyLifecycle' -count=1`；预期新文件缺失。
- [ ] **Step 3: 迁移 YAML。** 将临时 `40-cache.yaml` 的四个 case 移入四个 Scenario，按上表为第二个 writeback 重启路径分配已释放端口，再删除旧文件；保留 `cache_groups` 的 borrowed 环境来源，不在 Suite 里管理缓存组生命周期。
- [ ] **Step 4: 更新文档并运行绿灯。** 修正活跃入口与失效的旧文件链接；运行 `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./... -count=1`，预期全部通过。

### Task 4: 计划输出、端口与集群验收

**Files:**
- Modify: `internal/config/suite_migration_test.go`（若端到端检查暴露了校验遗漏）
- Modify: `docs/40-suite-migration.md`（记录执行证据与已知未验证项）

**Interfaces:**
- 不引入新配置格式；三个文件各自的 `*-all` 只覆盖本文件，报告 `SuiteName`、`CoverageVersion`、`Required`、`EffectiveGroups` 和 Group 的 Prepare/Close 次数必须对应实际选择。

- [ ] **Step 1: 本地验收。** 对三个文件的所有单入口与聚合入口逐个 `LoadSuiteFile`；运行 `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go test ./... -count=1`，再对三个 `*-all` 执行 `go run ./cmd/dingofs-test-runner plan --config <file> --suite <name>`，检查入口可选且没有未知/重复端口、缺失用例或无效 Profile。
- [ ] **Step 2: 40 集群抽样运行。** 依次运行一个无缓存模式、一个 remote-only writeback、`dual-baseline`、`dual-remote-shared` 和一个独立重挂载 Suite；逐份报告核对每个 Group 的 PrepareCount/CloseCount 均为 1、EffectiveGroups 与 Required 匹配，记录原有功能失败与迁移错误的区别。若普通合并组出现跨 case 的缓存/指标污染，将受影响 case 拆成同配置的独立 Scenario，更新聚合和覆盖版本后重跑对应验证。
- [ ] **Step 3: 聚合与文档核查。** 在集群运行三个 `*-all` 时按实际耗时调整各文件 `run.timeout`，确认 13 个 `cache.*` 定义均被选中，36 个不同 case ID 无遗漏；文档记录每个 Suite 的报告链接及未完成的 S3/缓存服务指标对账。

集群运行会触发 Managed 客户端挂载及缓存路径测试，执行前按会话中的集群操作授权与环境状态处理。
