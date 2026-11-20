# Suite 绑定 Profile 与用例清单设计

## 意图

一个 Suite 表示一次明确的验收配置：一套按客户端角色指定的 Profile，加一批要执行的 cases。不同 Suite 可以选不同 cases，也可以复用部分 cases。Profile 文件只保存客户端或缓存 `conf` 参数。可选的 `case_sets` 只复用用例清单，不是运行层级。运行时继续合成既有 `environment.GroupSpec`，以复用生命周期、场景执行和报告逻辑。

## 用户配置

保留旧 `groups` + `suites.NAME.required` 格式作为兼容输入。新格式在 Suite 文件顶层可声明 `case_sets`，每个 Suite 直接声明 `profiles`、`cases` / `case_sets`、运行条件和 `coverage_version`。新旧格式不得在同一文件混用；新格式必须明确版本标记，以便严格解析并在报告中追溯。`profile_files` 仍引用现有客户端 Profile 定义。示例：

```yaml
version: 2
environment_file: ../environments/40-dingostore.yaml
profile_files: [../../profiles/metadata-cache-off.yaml]
case_sets:
  basic-visibility: [data.append_visibility, data.truncate_append_visibility]
suites:
  baseline-visibility:
    coverage_version: 40-baseline-visibility-v1
    profiles: {writer: baseline, reader: baseline}
    ports: {writer: 11057, reader: 11058}
    consistency_contract: bounded-convergence
    consistency_window: 10s
    case_sets: [basic-visibility]
  metadata-off-append:
    coverage_version: 40-metadata-off-append-v1
    profiles: {writer: baseline, reader: reader-metadata-off}
    ports: {writer: 11059, reader: 11060}
    consistency_contract: bounded-convergence
    consistency_window: 10s
    cases: [data.append_visibility]
run:
  output: /home/dingofs/dingofs-test/results
  timeout: 5m
  coverage: strict
```

Suite 的最终 cases 是按 `case_sets` 引用顺序展开后接上直接列出的 `cases`。两处都可省其一，不可同时为空；同一 Suite 内出现重复 case 时报错，不静默去重。没有隐式 Profile × case 笛卡尔积。每个 Suite 只启动一套固定角色配置；单客户端 Suite 只设 `primary`，双客户端 Suite 设 `writer` 和 `reader`。同时需要单、双客户端场景时拆成两个 Suite。`case_sets` 仅有名字与 case ID 列表，不承载 Profile、端口或一致性参数。

端口、客户端二进制、收敛契约和窗口属于 Suite 的运行条件，不属于 Profile。版本 2 目前只用于 Managed 模式；Attached 的挂载与远端 helper 继续使用版本 1 格式。`ports` 以角色映射表示 `dummy_server_port`。集群默认二进制仍从 environment 继承，Suite 可显式覆盖。Profile 引用按角色解析，不复制配置值。环境与缓存组声明仍在 `configs/environments/`。

## 运行与报告语义

每个新 Suite 合成一个有效 group，ID 为 Suite 名称；其 cases 及 `Required[ID]` 均来自最终 cases 清单，全部是必测项。保留 `--suite NAME`，`--group` 仅用于旧格式；对新格式的 `--group` 明确报错，避免把 Suite 与有效 group 混淆。报告继续记录 Suite 名、覆盖版本、有效 Profile、环境和来源哈希，`suite_complete` 只有全部必测项通过才为 true。旧格式的 `--group`、报告结构和历史结果不回写。

## 校验

严格拒绝未知字段、重复 YAML 键、空/重复 case、未知 case set、空或未引用 case set、未知 Profile、角色与 case 类型不一致、无效端口、跨 Suite 端口重复，以及不适用于所选 Profile 的远程缓存场景。新格式还要走现有配置和场景兼容性校验；不得因只选择一个 Suite 而跳过同文件其他 Suite 的校验。Profile 的语义约束沿用现有 `loadWithLimit`，例如远程缓存读取必须使用相应 Profile。所有路径仍受现有根目录和符号链接限制。

## 迁移顺序与限制

先用 `40-visibility.yaml` 的 append 场景验证新格式：基线与读端关闭元数据缓存分别成为一个 Suite，用相同 case ID；对照原有效 Profile、端口、用例、收敛参数。随后迁移其余 visibility 和 metadata 场景。`40-cache.yaml` 的 `dingostore-regression` 当前混合多种 Profile、二进制和角色数量，必须拆成多个独立 Suite；不允许为了保留旧 Suite 名称而让一个 Suite 在运行中切换 Profile。拆分会改变验收身份和覆盖版本，应在迁移对照表中记录旧到新的映射，不能宣称新 Suite 单独等价于旧综合验收。`16-tikv.yaml` 使用 Attached 挂载，没有 Managed Profile，暂保留旧格式。

## 验证

测试覆盖新旧解析、case set 展开和重复检测、Profile/角色兼容性、端口与来源校验、覆盖清单、Suite 选择以及迁移前后的有效参数对照。更新环境配置、Profile 与 Suite 使用文档。执行 `go test ./...`；本地配置测试不替代集群实机验收。
