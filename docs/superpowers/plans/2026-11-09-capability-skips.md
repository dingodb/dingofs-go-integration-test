# Capability based execution Implementation Plan

Goal: 同一用例集合在 Attached 与 Managed 中按能力执行，不支持项保留 SKIP。
Architecture: Case requirements 声明能力，独立 applicability 包解析环境能力并匹配角色；Config、Plan、Run 共用判断。能力不支持不等于环境运行失败。适用项全通过可退出 0，但存在跳过时 suite_complete=false；全跳过退出 3。
Tech Stack: Go、YAML、JSON、JUnit。

- [x] 补充失败测试：Attached 生命周期用例可加载，能力匹配、全跳过无需 Helper、报告与 JUnit 语义。
- [x] 实现能力声明、严格校验及共享匹配，保留适用用例的配置验证。
- [x] Plan 与 Run 在探测前过滤，保留顺序、跳过原因，整组跳过不准备环境。
- [x] 更新执行结果与覆盖完整性、文档；运行完整 Go 测试和用例定义验证。

决策：当前目录不是 Git 仓库，直接在工作区实施，无提交或 worktree。单客户端与双客户端角色不匹配也视为能力缺失；非法环境结构仍拒绝。缓存观测能力仅由 Managed 提供，具体 Profile 错误仍拒绝。

验证记录：能力、配置、Runner、报告测试通过；真实 Helper 执行 SKIP/PASS/SKIP 混合套件通过，JSON 顺序与 suite_complete=false 已核验；44 个用例定义校验及生成目录检查通过。独立审查未发现具体问题。
环境限制：完整测试中的两个 POSIX 缓存 API 测试需要监听本地 TCP，当前沙箱拒绝 socket；不修改测试掩盖该限制。用例包全量测试耗时约 180 秒，因此完整验证使用 5 分钟测试超时。
