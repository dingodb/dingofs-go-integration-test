# 环境与 Suite 分层配置设计

## 意图与范围

40 集群当前有八份环境 YAML，重复声明 MDS、文件系统、客户端路径和工作目录。目标是让集群参数只有一个权威来源，同时保留不同验收任务的独立组集合、严格覆盖版本及报告对应关系。最终仍允许多个按领域划分的 suite 文件；文件数量随独立测试领域增长，不随集群参数或单个场景增长。

既有单文件配置格式保持兼容。首批迁移 40 集群配置；16 集群配置不变。历史报告和原始 YAML 不作改写，迁移对照记录旧文件与新 suite 名称。

## 文件边界

新增 `configs/environments/40-dingostore.yaml`，只保存 `version: 1`、`environment` 和 `cache_groups`。这里的默认 `client_binary` 取 main 版本；原综合矩阵中要求 v1 的组使用现有组级 `client_binary` 覆盖。环境文件不包含 `groups`、`run`、`profiles` 或 `profile_files`。

新增按领域命名的 suite 文件，首批可用 `configs/suites/40-cache.yaml`、`40-metadata.yaml`、`40-visibility.yaml`。每个文件含 `version: 1`、`environment_file`、可选 `profile_files` / 内联 `profiles`、`groups`、`suites` 和 `run`。`environment_file` 路径相对 suite 文件所在目录；`profile_files` 继续使用同一规则。suite 文件不得重新声明 `environment` 或 `cache_groups`，避免第二个参数来源。

示例：

```yaml
version: 1
environment_file: ../environments/40-dingostore.yaml
profile_files: [../../profiles/metadata-cache-off.yaml]
groups:
  - name: append-visibility-baseline
    clients:
      writer: {profile: baseline, dummy_server_port: 11057}
      reader: {profile: baseline, dummy_server_port: 11058}
    cases: [data.append_visibility]
suites:
  append-visibility:
    coverage_version: 40-append-visibility-v1
    required:
      append-visibility-baseline: [data.append_visibility]
run:
  output: /home/dingofs/dingofs-test/results
  timeout: 5m
  coverage: strict
```

每个 suite 内的 `required` 显式列出其全部组和必测场景；每个组恰好属于一个 suite。suite 名称在同一文件内唯一，跨文件可重复但 CLI 以文件路径与名称共同确定身份。组合后的 group 名称在单个文件内唯一。

## CLI 与运行语义

新格式必须指定 `--suite NAME`；可再指定 `--group NAME`，但该组必须属于选中的 suite。未指定 `--suite` 时拒绝执行，避免无意运行整个领域矩阵。旧单文件格式继续接受现有 `--config` 和可选 `--group`，不允许 `--suite`。

加载器先严格解析环境文件及 suite 文件，再合成既有 `environment.Config`：只把选中 suite 的组和 `required` 交给 runner。现有 Managed 生命周期、Profile 渲染、缓存组校验与用例执行不变。`plan` 和 `run` 使用同一选择逻辑；`plan` 不创建客户端配置。

报告记录环境文件相对路径和 SHA-256、suite 文件路径和 SHA-256、suite 名称、`coverage_version`、选中组及最终有效环境/Profile 参数。配置签名继续依据最终合成参数，不以文件名代替参数。

## 校验和错误处理

环境文件和 suite 文件均为单文档、版本 1、严格已知字段、无重复键，各自不超过 1 MiB。只允许相对 `environment_file` 路径；解析真实路径后必须位于配置仓库的 `configs/environments/`，拒绝路径及符号链接逃逸。拒绝递归引用、缺失文件、同名组、空 suite、suite 引用不存在的组、组属于多个 suite、未归属组及跨来源冲突。环境文件中的缓存组由既有校验验证，Profile 的 `cache_group` 在合成后验证。

## 迁移与验证

先建立共享环境文件，再按缓存、元数据、可见性领域迁移八份 40 集群配置中的全部组与必测清单。保留原组名、场景、端口、超时、参数及独立 `coverage_version`；若合并发现组名或端口冲突，先列出并作有证据的最小调整。建立旧文件到新文件与 suite 名称的对照表，更新 README 与运行示例。对每个旧配置和新 suite 比较最终有效组参数与必测清单；运行加载、CLI、runner 及全项目测试。集群实机验收另行执行，不把本地 `plan` 的二进制访问失败解释为配置失败。
