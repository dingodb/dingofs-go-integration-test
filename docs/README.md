# DingoFSTest 文档中心

[项目首页](../README.md) · [配置关系](../configs/README.md) · [维护工具](../tools/README.md) · [历史评审与实测](#历史评审与实测)

首次使用先完成[构建与离线预览](../README.md#快速开始)。复现问题时先查[执行报告](reporting.md#按执行查看测试结果)，记录当次环境、构建和场景 ID，再查对应操作指南。

## 运行与验收

| 要完成的任务 | 操作指南 | 判定与排查 |
|---|---|---|
| 测试本地构建或已有挂载 | [开发自测](dev-selftest.md) · [自测档位](../configs/runs/selftest/README.md) | [模块范围](generated/module-index.md) · [功能索引](generated/feature-index.md) |
| 选一个用例或一组场景 | [功能回归与定位](functional-test-workflow.md) · [套件选择](suite-selection.md) | [计划比较与去重](scenario-analysis.md) |
| 冒烟、日常、全量、发布 | [Run 选择](../configs/runs/README.md) · [全量与续跑](full-regression.md) | [回归质量与验收](regression-quality.md) |
| 追查失败或归档结果 | [报告与失败定位](reporting.md) · [历史归档](report-archiving.md) | [断言有效性审计](assertion-audit.md) |
| 接入环境 | [当前 v4 环境](../configs/environments/README.md) · [SSH](../configs/credentials/README.md) · [服务端准备](server-preparation.md) | [环境锁与恢复](environment-lock.md) · [端口](client-runtime-ports.md) |
| 修改用例与配置 | [YAML 草稿到回归](case-authoring/README.md) · [矩阵入门](matrix-quickstart.md) | [用例实现与断言](../internal/cases/README.md) · [Suite 职责](suite-responsibilities.md) |

## 专项测试

| 目标 | 入口与边界 |
|---|---|
| 元数据 | [常规回归](../configs/runs/metadata/README.md) · [覆盖与实测](scenario-design/metadata/metadata-overview.md) · [崩溃一致性](scenario-design/metadata/crash-consistency.md) |
| 多端一致性 | [数据版本变换](scenario-design/data-transitions.md) · [目录并发](scenario-design/namespace-parallel.md) · [联合发布](scenario-design/joint-publication.md) |
| 缓存 | [机制与证据](../configs/suites/cache/README.md) · [覆盖补测](../configs/runs/cache/README.md) · [缓存节点 P0](cache-node-p0.md) |
| 客户端 | [客户端回归](../configs/runs/client/README.md) · [启动兼容性](dingo-cli-startup-compatibility.md) · [客户端专项工具](../tools/client_matrix/README.md) |
| 持久化与恢复 | [先确定测试对象](../configs/suites/recovery/README.md) · [通用进程故障](../configs/runs/fault/README.md) |
| 独立故障注入 | [按主题选取](../configs/specials/README.md) · [授权与恢复](fault-testing.md) · [Go 工作流](fault-workflow-go.md) · [完整性判据](fault-integrity.md) |
| 文件系统与应用 | [管理操作](filesystem-admin.md) · [卷生命周期](filesystem-lifecycle.md) · [POSIX 工具](posix-tools.md) |

## 查询当前覆盖

[用例目录](generated/case-catalog.md)按分类查定义。[Suite 与 Run 索引](generated/suite-index.md)列出参考环境、规模、资源和权限。[详细覆盖清单](generated/suite-coverage.md)用于反查参数和 Case。

可在本地浏览器打开[套件浏览页](generated/suite-topics.html)、[模块索引](generated/module-index.html)或[覆盖矩阵](generated/coverage-matrix.html)。需要离线分析可下载 [Case 与 Profile 配对表](generated/case-profile-matrix.csv)和[缓存矩阵](generated/coverage-matrix.csv)。环境切换后请重新预览计划。

## 框架与场景设计

- 从[框架设计](framework-design.md)了解分工，再查 [Session](session-design.md)、[Helper](helper-design.md)和[并行调度与隔离](group-parallel-execution.md)。
- 资源配置见[客户端拓扑](client-topology.md)、[资源声明](resource-usage.md)和[并发验收](resource-concurrency.md)。
- 设计新场景先看[场景设计总览](scenario-design/README.md)和[测试矩阵模板](scenario-design/test-matrix-template.md)。覆盖缺口见[功能审计](functional-coverage-audit.md)。
- [开发自测设计](dev-selftest-design/README.md)、[客户端迁移](client-test-migration/README.md)与[分布式文件系统对照](dfs-testing-review/README.md)记录设计依据。当前入口和范围以操作指南及本次计划为准。

## 历史评审与实测

以下材料按当时的代码、环境和采样范围解读。历史路径、行号、执行规模和结果可能已变化。引用的 `output/`、`results/` 及其他仓库文件需另行取得原始资料。

| 主题 | 记录 |
|---|---|
| 框架评估 | [12 月 15 日综合评估](assessment-2026-12-15/README.md) · [12 月 16 日架构评审](assessment-2026-12-16/README.md) · [12 月 22 日可维护性复核](maintainability-review-2026-12-22/README.md) |
| 配置与迁移 | [环境 YAML 评审](environment-yaml-review-2026-12-16/README.md) · [Suite 维护成本](suite-maintenance-review-2026-12-16/README.md) · [旧框架对比](legacy-comparison-2026-12-16/README.md) |
| 报告中心 | [使用复盘](assessment-2026-12-21/report-ux/README.md) · [实施记录](assessment-2026-12-21/report-ux/implementation/README.md) · [复核](assessment-2026-12-21/report-ux/recheck/README.md) · [验收](assessment-2026-12-21/report-ux/acceptance/README.md) |
| 环境与性能 | [40 集群并发试验](validation/concurrency/README.md) · [16 集群验证](validation-16-tikv-20261222.md) · [客户端矩阵实测](client-matrix-40.md) · [缓存验证](cache-validation-20261222.md) |
| 发布与恢复 | [历史发布清单使用规则](../internal/regression/releasehistory/README.md) · [env79 故障实测](scenario-design/metadata/fault-79-20261230.md) |
