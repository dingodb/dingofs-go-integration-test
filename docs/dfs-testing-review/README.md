# 分布式文件系统测试设计与 go-auto 对照

[文档中心](../README.md) · 测试设计对照资料。制定新场景时请同时核对[场景总览](../scenario-design/README.md)和[覆盖审计](../functional-coverage-audit.md)。

本文档包收录 JuiceFS 源码调研、分布式文件系统用例清单、DingoFS 测试设计建议及 go-auto 静态评审。仅增加资料，未改变项目运行配置。JuiceFS 部分固定到 4d73f9c3。go-auto 按 2026-12-21 现场目录核查，未取得 Git 提交号。

| 阅读目的 | 文档 |
|---|---|
| 判断当前项目是否需要重构 | [go-auto 六维评审与覆盖缺口](go-auto-review.md) |
| 理解 Suite、Case、环境复用、动态矩阵和 CTO | [DingoFS 测试组织方案](dingofs-design.md) |
| 了解分布式文件系统测试方法和工具 | [调研总报告](dfs-analysis.md) |
| 规划测试项与判定证据 | [59 条候选用例 CSV](dfs-cases.csv) |
| 了解 JuiceFS CI 组织、默认配置与故障场景 | [CI 分析](juicefs-ci.md)及[缓存配置核对](dingofs-design.md#juicefs) |
| 查具体触发条件、Job 和步骤 | [41 份工作流、89 个 Job、723 个步骤定义](juicefs-ci-steps.md) |
| 查 Shell 用例具体实现 | [221 个缓存及命令测试函数](juicefs-ci-functions.md) |

建议先读评审，再沿其中的相对链接查实际 Suite 和 Case。案例中的时间、资源、覆盖目标及示意参数不构成发布要求。项目原有的[覆盖计划表](../generated/case-profile-matrix.csv)和本目录的候选用例表用途不同，前者列项目的组合，后者列调研建议。两者均不能证明执行通过。
