# 配置示例入口

[用两份 YAML 新增普通用例](step-preview/README.md)包含可直接预览的单端连续读回用例、Suite 和跨客户端六步覆盖写。

查看 v2 测试用例的写法，可从[正式定义 fs.smoke](../internal/cases/definitions/fs/smoke.yaml) 开始。运行 `./bin/dingofs-test-runner cases show fs.smoke --format yaml` 可导出当前程序使用的定义。

[data.overwrite](../internal/cases/definitions/data/overwrite.yaml) 展示同一路径上写入 v1、读回 v1、覆盖为 v2、读回 v2 和删除文件的五步。

以下命令均在项目根目录执行。地址、挂载点和程序路径是占位值，真实运行前必须替换。`validate` 只做离线配置检查，`plan` 会探测现场，`run` 会写入并清理本次测试数据。

[报告上下文样例](report-context.yaml) 供 `--report-context` 使用。配置版本和已知缺陷时参阅[报告指南](../docs/reporting.md)。

## 只跑一个场景

[scenario](scenario) 是一个 Python 3 示例，调用[已构建的 Runner](../README.md#构建与查看用例)。示例的 `plan` 只做离线预览。40 环境从[一致性套件](../configs/suites/managed/client/consistency.yaml)选取场景，16 环境从[已有挂载套件](../configs/suites/attached/filesystem.yaml)选取场景。

```bash
# 同一用例在 40 环境有四种候选拓扑
./examples/scenario plan --env 40-dingostore --case data.close_to_open_visibility

# 选中双端本地读缓存，预计初始挂载两次
./examples/scenario plan --env 40-dingostore --case data.close_to_open_visibility \
  --topology dual.local-read.stage-off

# 16 环境只有一种候选拓扑，直接预览两个已有挂载
./examples/scenario plan --env 16-tikv --case data.close_to_open_visibility
```

把 `plan` 换成 `run` 即可实际执行。40 环境先将 `DINGOFS_ENV_LOCK_DIR` 设为[集群共用的锁目录](../docs/environment-lock.md)。存在多种候选时，省略 `--topology` 只会列出选项。多个 Suite 选中同一拓扑时，示例先核对场景 ID，出现歧义就停止。ID 相同时优先选择对该用例覆盖拓扑最多的 Suite，数量相同时按名称排序。单项调试只运行一次，不复现整批的前序操作和并发负载。

## 按场景选择

| 场景 | 运行配置 | 配套环境文件 | 选择参数 |
|---|---|---|---|
| 开发复用本机已有挂载 | [local-attached.yaml](local-attached.yaml) | 已内联，可用个人环境覆盖 | `--suite smoke` |
| 本机动态挂载与缓存参数对照 | [local-managed.yaml](local-managed.yaml) | 已内联 | `--suite smoke` 或 `--suite integration` |
| CI 动态创建文件系统 | [ci-managed-filesystem.yaml](ci-managed-filesystem.yaml) | 已内联，凭据只写入私有副本 | `--suite smoke` 或 `--suite integration --environment-profile no-cache` |
| 两个已有客户端的可见性测试 | [writer-reader-attached.yaml](writer-reader-attached.yaml) | 已内联 | `--suite integration` |
| 同一套件切换已有挂载/动态挂载 | [environment-suite.yaml](environment-suite.yaml) | [existing-environment.yaml](existing-environment.yaml) | `--suite attached` 或 `--suite managed` |
| 联合升级后测试 | [upgrade-suite.yaml](upgrade-suite.yaml) | [upgrade-environment.yaml](upgrade-environment.yaml) | `--suite smoke --upgrade` |
| 跨主机、多读端与远端动态挂载 | [topology/suite.yaml](topology/suite.yaml) | [topology/environment.yaml](topology/environment.yaml) | `--suite integration` |
| 缓存成员上线、下线、离组和删除 | `configs/suites/managed/distributed-cache/member.yaml` | [cache-members/environment.yaml](cache-members/environment.yaml) | `--suite integration` |
| 动态客户端资源并发 | [dynamic-client-ports/suite.yaml](dynamic-client-ports/suite.yaml) | [dynamic-client-ports/environment.yaml](dynamic-client-ports/environment.yaml) | `--suite integration` |
| 客户端与缓存故障环境模板 | `configs/ci/client-cache-integration.yaml` | [joint-cache/environment.yaml](joint-cache/environment.yaml) | `--suite recovery` |

环境文件本身不能作为 `--config` 运行，需通过 `--environment` 与运行配置配对。单文件示例用于快速入门；拆分环境的示例用于复用测试定义，两者有意保留。

## 如何阅读配置注释

YAML 只保留用途、运行入口和易误解处的注释；通用字段说明集中在下表。建议按“Suite → 覆盖策略 → 客户端配置 → 环境清单”的顺序阅读。

| 字段或概念 | 含义与注意事项 |
|---|---|
| `version` | Suite 运行配置使用 4；独立环境清单直接以 `environment` 开头；不是 DingoFS 的产品版本 |
| `environment.mode` / `environment_profiles.<配置名>.mode` | 环境提供默认模式，客户端配置可显式覆盖；Attached 借用挂载，Managed 管理测试客户端 |
| `hosts` / 环境中的 `clients` | 声明机器地址和可复用客户端资源；地址、端口、路径属于环境信息 |
| `environment_profiles` 中的 `clients` | 以 client1/client2/client3 选择环境中的同名客户端；具体读写步骤由用例定义 |
| 环境中的 `clients.instances` | 定义每个客户端所在主机和挂载资源；客户端配置按角色名引用实例 |
| `client_runtime.ports` | Managed 客户端从范围内动态申请端口；并发客户端批次 同时持有各自租约 |
| `profile` | 为 Managed 客户端选择参数预设；仅改预设名称不会产生新的测试语义 |
| `coverage_rules` | 在 Suite 内按覆盖范围组织用例。一个用例与一个组合只能配对一次 |
| 规则中的 `profiles` 和 `cases` | `profiles` 填环境组合名称列表或 `all`，`cases` 填用例 ID 列表。正式验收时可为 `all` 指定 `required_profiles` |
| `jobs` / `group_jobs` | 分别限制组内用例数和同时执行的组数；提高上限不保证资源允许并行 |
| `consistency_window` / `run.timeout` | 前者控制可见性收敛窗口，后者限制整次测试运行；不能将两者互换 |
| `preparation` / `--upgrade` | 前者声明组件与适配器，后者才显式请求升级；升级会影响清单中的真实组件 |

`validate` 通过只说明配置合法，不代表挂载已存在、SSH 已连通、端口空闲或目标版本已就绪。占位值替换完成后，先使用与 `run` 相同的 `--config`、`--environment` 和选择参数执行 `plan`。缺少运行能力的用例可能报告 SKIP，不能将其算作已通过的测试。

## 本机入门

```bash
./bin/dingofs-test-runner validate --config examples/local-attached.yaml
./bin/dingofs-test-runner run --config examples/local-attached.yaml --suite smoke

./bin/dingofs-test-runner run --config examples/local-managed.yaml --suite smoke
./bin/dingofs-test-runner run --config examples/writer-reader-attached.yaml --suite integration
```

Attached 复用现有挂载，不启动、卸载或重配客户端。基础读写无需 MDS 地址、客户端程序或 Profile。双客户端示例要求 writer/reader 是同一文件系统的两个独立挂载，包含 `data.overwrite_visibility` 和 `meta.negative_dentry_rename_publish`。

Managed 需要已部署的文件系统、可用 MDS 和客户端程序；Profile 控制新客户端的参数。个人环境文件的写法见[配置说明](../docs/environment-yaml-configuration.md#本机-attached-开发自测)。

## 环境复用与进阶场景

```bash
./bin/dingofs-test-runner validate --config examples/environment-suite.yaml --environment examples/existing-environment.yaml
./bin/dingofs-test-runner run --config examples/environment-suite.yaml --environment examples/existing-environment.yaml --suite attached
./bin/dingofs-test-runner run --config examples/environment-suite.yaml --environment examples/existing-environment.yaml --suite managed

# 升级前只读探测；替换适配器路径及精确版本后使用
./bin/dingofs-test-runner plan --config examples/upgrade-suite.yaml --environment examples/upgrade-environment.yaml --suite smoke --upgrade
# 确定执行升级时，将上面的 plan 改为 run

./bin/dingofs-test-runner validate --config examples/topology/suite.yaml --environment examples/topology/environment.yaml
./bin/dingofs-test-runner run --config examples/topology/suite.yaml --environment examples/topology/environment.yaml --suite integration

./bin/dingofs-test-runner validate --config examples/dynamic-client-ports/suite.yaml --environment examples/dynamic-client-ports/environment.yaml
./bin/dingofs-test-runner run --config examples/dynamic-client-ports/suite.yaml --environment examples/dynamic-client-ports/environment.yaml --suite integration
```

升级由显式组件清单和适配器执行，涉及服务端、分布式缓存及客户端；配置目标版本不会自动升级。跨节点运行会自动准备匹配版本的远端 helper，也可显式使用预装路径。组并发需要可独立分配的端口和工作目录，共享资源仍会串行调度。旧的客户端 `binding` 和 `client_slots` 配置不再接受。

详细说明：[统一环境与升级](../docs/unified-environment-upgrade.md)、[客户端拓扑](../docs/client-topology.md)、[组并发](../docs/group-parallel-execution.md)、[Profile 与环境绑定](../configs/profiles/README.md)。

## 缓存成员功能测试

新建共享环境可用 [v3 端口列表和模板生成命令](../configs/environments/README.md#新环境如何配置专用缓存)，三成员池只需登记三个端口并指定公共资源。以下命令演示旧版单机环境的逐节点写法。

缓存成员示例使用已部署的 MDS 和缓存程序。每个用例创建独立缓存组名、成员 ID、配置和目录，不挂载客户端。请预留测试专用的端口和目录，避免占用现有缓存资源。

```bash
./bin/dingofs-test-runner validate --config configs/suites/managed/distributed-cache/member.yaml --environment examples/cache-members/environment.yaml
./bin/dingofs-test-runner plan --config configs/suites/managed/distributed-cache/member.yaml --environment examples/cache-members/environment.yaml --suite integration
# 确认使用专用节点并配置共享锁目录 DINGOFS_ENV_LOCK_DIR 后，显式允许进程故障测试
./bin/dingofs-test-runner run --config configs/suites/managed/distributed-cache/member.yaml --environment examples/cache-members/environment.yaml --suite integration --allow-process-fault
```

先替换占位环境，再执行现场 plan/run。原有客户端测试继续借用已有缓存组。详细边界见[缓存资源生命周期](../docs/cache-resource-lifecycle.md)。
