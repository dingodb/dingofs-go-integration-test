# DingoFS 自动化测试框架第二阶段：执行引擎与用例解耦

2026-12-22 更新。分析基于 `d137b07` 和当日工作区的第一阶段改动。本文记录改造建议，表中待办项尚未实施。

**下一步先审计按用例 ID 决定执行行为的分支，首个改造对象是双客户端 fsync 阶段日志。** 直接从现有用例开始，跳过先开发一批新用例的试用环节。长期目标是让用例从当前 236 条增长到 1,000 条时，复用已有能力的场景仍可独立接入，Runner 无需为每条用例增加判断。

## 当前进度

| 阶段 | 目标 | 进度 |
| --- | --- | --- |
| 一 | 简化普通用例开发 | 已支持[单文件草稿校验、计划、运行与接入检查](case-authoring/README.md#直接调试草稿)，草稿证据与正式验收隔离 |
| 二 | 执行引擎与用例解耦 | 已完成 fsync 同一命名空间根要求的试点。下一步审计其余业务分支 |
| 三 | 复用测试动作和校验能力 | 待实施。优先提取重复的文件操作、独立数据校验和一致性观察 |
| 四 | 简化场景组合与回归维护 | 待实施。明确组合的维护位置，展示范围和执行成本变化，保留发布审核 |

## 职责如何划分

| 维护位置 | 负责的内容 |
| --- | --- |
| Case YAML 和专用 Go 工作流 | 测试步骤、输入、数据版本、预期结果和失败判据 |
| [用例注册](../internal/cases/registry.go)与[执行要求](../internal/cases/execution.go) | 声明客户端角色、挂载、缓存、能力和一致性契约。身份、证据和生命周期需求经过审计后再决定是否增加字段 |
| Environment、Profile、Suite、Run | 分别提供可用资源、客户端配置、覆盖组合和本次执行范围 |
| Runner | 校验适用性、申请资源、准备会话、调用用例、采集证据、处理异常和回收资源 |
| Executor 与 Helper | 执行受控操作，核对操作、角色、会话状态及权限 |

保留现有 `Registration`、`ExecutionRequirements`、`CaseContext` 和执行计划。相同要求由同一份声明驱动。只有现有字段确实无法表达某项执行需求时，才扩展契约。普通 YAML 不开放任意脚本、身份切换或故障授权。

## 首轮审计清单

逐条记录引用位置、涉及的用例、触发行为、现有契约字段、错误放行的风险和验证用例。下表是首轮已知位置，完整审计还需沿调用链检查 Helper 和报告处理。

| 优先级 | 代码位置 | 现有行为 | 建议与验收重点 |
| --- | --- | --- | --- |
| P0 | [dual.go](../internal/runner/dual.go#L41) | 通过 `data.fsync_visibility` 决定是否记录执行模式、创建阶段日志 | 将证据需求放到注册层。两种模式、阶段顺序、日志失败处理和资源回收均须保持一致 |
| P0 | [dual.go](../internal/runner/dual.go#L60)、[group_case.go](../internal/runner/group_case.go#L162)、[helper_linux.go](../internal/executor/helper_linux.go#L365) | 权限、创建掩码等用例通过 `MetadataCase` 指定允许的操作 | 先列出每个角色允许执行的操作。保留 Helper 的角色、操作和状态检查，增加未授权角色的拒绝测试 |
| P1 | [multi.go](../internal/runner/multi.go#L62)、[协议字段](../internal/executor/protocol.go#L55) | 部分竞态用例允许 client2 修改共享目录，特定写回用例允许 client3 接管写端 | 分开声明共享修改和写端接管，验证其他角色及错误会话仍被拒绝 |
| P2 | [remount.go](../internal/runner/remount.go#L492) | 部分流程要求重挂后更换挂载路径和缓存目录，同时保持文件系统来源一致 | 按实际复用情况提取生命周期要求，保留恢复、独立读取和回收失败的不同判据 |
| 保留审核 | [group_policy.go](../internal/runner/group_policy.go)、[concurrency_policy.go](../internal/runner/concurrency_policy.go)、[environment_lock.go](../internal/runner/environment_lock.go#L143) | 按已评审范围允许并发或共享环境 | 新用例继续默认独占。并发、共享和危险操作权限分别审核，禁止按 ID 前缀自动放行 |

可从仓库根目录运行下列命令，获得候选引用。搜索结果还需人工分类。

```bash
rg -n -g '*.go' -g '!*_test.go' \
  'testCase\.ID|caseID\s*==|switch .*ID|MetadataCase|AllowSharedMutation|AllowWriterHandoff|"(data|meta|metadata|fs|cache)\.' \
  internal/runner internal/config internal/executor
```

- **保留身份引用。** 用例查找、日志标识、报告关联、失败重放和发布清单需要稳定 ID。
- **迁移重复业务判断。** 当两个用例需要相同执行行为时，检查能否复用同一项声明，避免在多个包中同步维护用例列表。
- **单独评审授权。** 声明执行需求并不会获得权限。涉及身份、写入接管、故障注入或共享资源时，还要检查运行授权及 Helper 约束。

## 已完成的试点与下一次改造

### 已完成：fsync 同一命名空间根

[注册项](../internal/cases/registry.go#L102)通过 `withSameNamespaceRoot(pairRegistration(FsyncVisibility))` 声明需求。[配置加载器](../internal/config/load.go#L779)统一读取 `testCase.Execution.Clients.SameNamespaceRoot`。其他用例可复用该要求。双端打开同一路径时，改变任一端命名空间根的延迟子目录挂载仍会被拒绝。

### 待实施：fsync 阶段日志

1. 盘点 [双端执行流程](../internal/runner/dual.go#L54)中日志创建、角色启动、阶段记录、关闭和最终报告的依赖，记录 `operations` 与 `stages` 两种模式的基线。
2. 在用例注册层声明阶段证据需求。让 Runner 依据声明创建日志和记录执行模式，保留 fsync 时点、持有写端文件句柄和读端核验等业务语义。
3. 验证日志写入失败、写请求响应丢失、窗口内取消和控制进程退出。写入结论未知时禁止重放，普通双端用例不应额外生成 fsync 日志。
4. 对比正式计划和报告，确认角色、时序、失败分类、清理结果与原行为一致。若契约摘要改变，列出受影响场景，独立审核后再更新发布基线。

## 验收与回归

新增一个复用现有能力的跨客户端用例时，作者应能用一份 YAML 调试。正式接入时维护业务模块、Suite 和必要的回归选择。复杂逻辑可在 `internal/cases/` 编写 Go 工作流。无需为同类行为修改 `internal/runner/`、`internal/executor/`、`internal/environment/`、`internal/config/` 或 `internal/report/`。

从仓库根目录运行以下本地测试与离线检查。

```bash
go test -timeout 45m ./internal/cases ./internal/config ./internal/executor \
  -run '^Test(FsyncRegistrationRequiresSameNamespaceRoot|CasesRequiringSameNamespaceRoot|FsyncVisibility.*|FsyncRunner.*)$'
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./bin/dingofs-test-runner cases check data.fsync_visibility
python3 tools/check_regression_quality.py
```

以第一阶段结束时的 40-dingofs-DingoStore 离线计划为对照。smoke 选中 14 项，regular 选中 75 项，full 有 376 个场景、400 个执行项，release 有 361 个场景、385 个执行项。数字用于本次改造前后比对，不能替代逐项核对用例、Profile、场景 ID、执行契约和必测属性。离线计划不能证明真实集群的时序和回收行为。

相关文档包括[框架设计](framework-design.md)、[长期可维护性复核](maintainability-review-2026-12-22/README.md)、[用例接入约定](../internal/cases/README.md#新增用例的接入约定)和[发布审核](regression-quality.md)。
