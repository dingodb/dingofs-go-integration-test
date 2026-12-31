# 测试配置指南

[项目首页](../README.md) · [选择回归计划](runs/README.md) · [按目标选择 Suite](suites/README.md) · [环境接入](environments/README.md)

执行已有测试，先从 [Run](runs/README.md) 选范围，再核对环境。新增测试，先确定失败判据，再查是否已有可以复用的 Case 和 Profile。

## 应该修改哪个文件

| 需求 | 维护位置 | 核对内容 |
|---|---|---|
| 改读写行为、输入或断言 | [Case 定义](../internal/cases/definitions/) · [编写指南](../docs/case-authoring/README.md) | 角色、步骤、预期值、隔离要求。正式定义需重建 Runner |
| 改某个客户端的运行参数 | [客户端预设](profiles/clients/README.md) | 缓存、写回、TTL、直接 I/O |
| 改客户端数量、角色或组合 | [拓扑与 Profile](profiles/README.md#选择环境组合) | 每个角色的预设，是否借用或独占资源 |
| 改用例与组合的配对 | [Suite](suites/README.md) | `matrix` 或 `case_profiles` 中的 Case 和 Profile |
| 改执行范围、顺序或基线 | [Run](runs/README.md) | `selections`、环境、筛选条件、调度策略 |
| 改开发自测模块或样本 | [模块定义](modules.yaml) · [自测范围](runs/selftest/README.md) | 模块归属与默认样本 |
| 改挂载、客户端、缓存池或 Worker | [Environment](environments/README.md) | 入口、可用资源及隔离边界 |
| 改服务端部署或物理节点 | [Deployment](deployments/) · [部署配对](environments/README.md#部署清单与测试环境) | 部署 ID、MDS、已有卷与节点身份 |
| 配置控制机登录 | [Credentials](credentials/README.md) | 本机凭据、文件权限、账号匹配 |
| 按故障目标选用例 | [独立故障专项](specials/README.md#故障套件) | 专用清单、工作流、授权和恢复条件 |

## 从一条用例追到一次执行

以双端同步写可见性为例。下表沿着实际引用关系，从测试行为追到运行资源。

| 层次 | 示例 | 作用 |
|---|---|---|
| Case | [data.fsync_visibility](../internal/cases/definitions/data/fsync_visibility.yaml) | 定义写端与读端的动作和检查 |
| Client Profile | [local.yaml](profiles/clients/local.yaml) 中的 `no-cache` | 指定一个客户端的启动参数 |
| Environment Profile | [dual-client.yaml](profiles/topologies/dual-client.yaml) 中的 `dual.no-cache.stage-on` | 两个角色都使用 `no-cache` |
| Suite | [namespace.yaml](suites/consistency/namespace.yaml) 的 `smoke-io` | 将 Case 与双端组合配对 |
| Run | [smoke.yaml](runs/smoke.yaml) | 选择 `smoke-io` 和另一个 Suite，组合为一次冒烟回归 |
| Environment | [40-dingofs.yaml](environments/40-dingofs.yaml) | 提供运行所需的主机、客户端和共享缓存组 |
| Deployment | [40-dingofs 部署](deployments/40-dingofs.yaml) | 通过 `environment.deployment_ref` 关联实际服务端 |

在仓库根目录[构建 Runner](../README.md#构建与查看用例)后依次查询。第一条查行为，第二条查来源，第三条只预览这一个配对，最后一条看整份计划。

```bash
runner=./bin/dingofs-test-runner
"$runner" cases show data.fsync_visibility
"$runner" suites find --case data.fsync_visibility
"$runner" plan --summary --config configs/suites/consistency/namespace.yaml \
  --suite smoke-io --case data.fsync_visibility --environment-profile dual.no-cache.stage-on \
  --environment configs/environments/40-dingofs.yaml
./devtest plan --target 40-dingofs --run smoke --summary
```

## 怎样读计划和报告

- **Case、Scenario、Task** 分别表示用例、具体测试场景、计划执行项。同一 Case 可有多个场景。同一场景也可能按编排重复执行。统计唯一场景时以场景 ID 为准。
- **Selection、Group** 分别表示 Run 的一项 Suite 选择和共享执行资源的分组。一次选择可展开多个组。比较批次数时查看[生成索引的计数规则](../docs/generated/suite-index.md#run)。
- **Run、Execution** 分别指这里维护的执行计划和一次实际执行记录。一次执行可能包含多份原始运行报告。用执行编号查[完整证据](../docs/reporting.md#按执行查看测试结果)。
- **覆盖与验收** 依次核对目标、入选、实跑、通过和清理。已有基线选中的场景仍需同一构建和相应环境的通过证据。正式验收见[质量检查](../docs/regression-quality.md)。

## 修改后如何核对

1. YAML 内的引用通常相对声明文件解析。命令行示例从仓库根目录执行。环境、Suite、Run 各自维护版本号。
2. 用 `plan --summary` 比较资源和范围。需要逐项复核时，保存修改前后的 `plan --dry-run` 输出并[对比计划](../docs/scenario-analysis.md#对比两份离线计划)。
3. 用[检查工具](../tools/README.md)检查模块、索引和发布范围。带生成说明的文件应修改来源后重新生成。
4. 涉及重挂、进程异常或服务故障时，先查[恢复测试选择指南](suites/recovery/README.md)，再确定授权和验收条件。
