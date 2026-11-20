# Resource Defaults Implementation Plan

**Goal:** 用显式套件默认资源减少重复缓存声明，不改变资源选择。
**Architecture:** version 3 新增可选 group_defaults.resources。解码严格检查后、环境绑定前展开；显式 resources 整块覆盖，空对象取消继承，null 拒绝。客户端、角色与 Profile 不默认分配。
**Tech Stack:** Go，现有严格 YAML 解码。

## Tasks
- [x] 编写缺省继承、整块替换、空对象、null、严格字段及行为等价测试，先确认失败。
- [x] 实现默认资源展开，确保各组副本独立。
- [x] 精简正常缓存生命周期与 CI 集成套件，保留全部 Group、Case、Profile。
- [x] 比较迁移前后的有效配置，运行 config/runner/report/cli 测试，更新说明。

不改变环境定义、客户端权限、缓存作用域或文件系统管理授权。无 Git 元数据，保存本地文件而不提交。

## 验证记录
新增测试先因缺少展开函数失败，实现后通过。两份迁移配置与旧快照完整有效配置等价（仅忽略源文件路径及哈希）。独立只读审查无阻断项。config/runner/report/cli 最新非缓存回归通过。首次回归中 suite coverage 稳定性测试失败一次，单项复测与连续输出比较未复现，根因未确定；没有修改文档生成器。
