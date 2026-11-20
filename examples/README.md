# 配置示例入口

以下命令均在项目根目录执行。地址、挂载点和程序路径是占位值，真实运行前必须替换。`validate` 只做离线配置检查，`plan` 会探测现场，`run` 会写入并清理本次测试数据。

## 按场景选择

| 场景 | 运行配置 | 配套环境文件 | 选择参数 |
|---|---|---|---|
| 开发复用本机已有挂载 | [local-attached.yaml](local-attached.yaml) | 已内联，可用个人环境覆盖 | `--group developer` |
| 本机动态挂载与缓存参数对照 | [local-managed.yaml](local-managed.yaml) | 已内联 | `--group local-read-off` 或 `--group local-read-on` |
| 两个已有客户端的可见性测试 | [writer-reader-attached.yaml](writer-reader-attached.yaml) | 已内联 | `--group writer-reader-visibility` |
| 同一套件切换已有挂载/动态挂载 | [environment-suite.yaml](environment-suite.yaml) | [existing-environment.yaml](existing-environment.yaml) | `--suite existing-mount` 或 `--suite dynamic-mount` |
| 联合升级后测试 | [upgrade-suite.yaml](upgrade-suite.yaml) | [upgrade-environment.yaml](upgrade-environment.yaml) | `--suite existing-mount --upgrade` |
| 跨主机、多读端与远端动态挂载 | [topology/suite.yaml](topology/suite.yaml) | [topology/environment.yaml](topology/environment.yaml) | `--suite topology` |
| 缓存成员上线、下线、离组和删除 | `configs/suites/managed/cache-member-lifecycle.yaml` | [cache-members/environment.yaml](cache-members/environment.yaml) | `--suite cache-members` |
| 动态客户端资源并发 | [dynamic-client-ports/suite.yaml](dynamic-client-ports/suite.yaml) | [dynamic-client-ports/environment.yaml](dynamic-client-ports/environment.yaml) | `--suite parallel` |
| 客户端与缓存故障环境模板 | `configs/ci/client-cache-integration.yaml` | [joint-cache/environment.yaml](joint-cache/environment.yaml) | `--group member-outage` |

环境文件本身不能作为 `--config` 运行，需通过 `--environment` 与运行配置配对。单文件示例用于快速入门；拆分环境的示例用于复用测试定义，两者有意保留。

## 如何阅读配置注释

YAML 只保留用途、运行入口和易误解处的注释；通用字段说明集中在下表。建议按“环境 → 客户端资源 → Group → Suite → run”的顺序阅读。

| 字段或概念 | 含义与注意事项 |
|---|---|
| `version` | Suite/Group 运行配置使用 3；独立环境清单直接以 `environment` 开头；不是 DingoFS 的产品版本 |
| `environment.mode` / `groups.<组名>.mode` | 环境提供默认模式，Group 可显式覆盖；Attached 借用挂载，Managed 管理测试客户端 |
| `hosts` / 环境中的 `clients` | 声明机器地址和可复用客户端资源；地址、端口、路径属于环境信息 |
| Group 中的 `clients` | 以 client1/client2/client3 选择环境中的同名客户端；具体读写步骤由用例定义 |
| 环境中的 `clients.instances` | 定义每个客户端所在主机和挂载资源；Group 无需额外绑定字段 |
| `client_runtime.ports` | Managed 客户端从范围内动态申请端口；并发 Group 同时持有各自租约 |
| `profile` | 为 Managed 客户端选择参数预设；仅改预设名称不会产生新的测试语义 |
| `cases` / `case_sets` | 分别声明具体用例和可复用用例集合；它们不创建额外机器或客户端 |
| `jobs` / `group_jobs` | 分别限制组内用例数和同时执行的组数；提高上限不保证资源允许并行 |
| `consistency_window` / `run.timeout` | 前者控制可见性收敛窗口，后者限制整次测试运行；不能将两者互换 |
| `preparation` / `--upgrade` | 前者声明组件与适配器，后者才显式请求升级；升级会影响清单中的真实组件 |

`validate` 通过只说明配置合法，不代表挂载已存在、SSH 已连通、端口空闲或目标版本已就绪。占位值替换完成后，先使用与 `run` 相同的 `--config`、`--environment` 和选择参数执行 `plan`。缺少运行能力的用例可能报告 SKIP，不能将其算作已通过的测试。

## 本机入门

```bash
./bin/dingofs-test-runner validate --config examples/local-attached.yaml
./bin/dingofs-test-runner run --config examples/local-attached.yaml --group developer

./bin/dingofs-test-runner run --config examples/local-managed.yaml --group local-read-off
./bin/dingofs-test-runner run --config examples/writer-reader-attached.yaml --group writer-reader-visibility
```

Attached 复用现有挂载，不启动、卸载或重配客户端。基础读写无需 MDS 地址、客户端程序或 Profile。双客户端示例要求 writer/reader 是同一文件系统的两个独立挂载，包含 `data.overwrite_visibility` 和 `meta.negative_dentry_rename_publish`；原 `negative-dentry-attached.yaml` 已由此文件替代，原 Group 名 `negative-dentry-publish` 改为 `writer-reader-visibility`。

Managed 需要已部署的文件系统、可用 MDS 和客户端程序；Profile 控制新客户端的参数。个人环境文件的写法见[配置说明](../docs/environment-yaml-configuration.md#本机-attached-开发自测)。

## 环境复用与进阶场景

```bash
./bin/dingofs-test-runner validate --config examples/environment-suite.yaml --environment examples/existing-environment.yaml
./bin/dingofs-test-runner run --config examples/environment-suite.yaml --environment examples/existing-environment.yaml --suite existing-mount
./bin/dingofs-test-runner run --config examples/environment-suite.yaml --environment examples/existing-environment.yaml --suite dynamic-mount

# 升级前只读探测；替换适配器路径及精确版本后使用
./bin/dingofs-test-runner plan --config examples/upgrade-suite.yaml --environment examples/upgrade-environment.yaml --suite existing-mount --upgrade
# 确定执行升级时，将上面的 plan 改为 run

./bin/dingofs-test-runner validate --config examples/topology/suite.yaml --environment examples/topology/environment.yaml
./bin/dingofs-test-runner run --config examples/topology/suite.yaml --environment examples/topology/environment.yaml --suite topology

./bin/dingofs-test-runner validate --config examples/dynamic-client-ports/suite.yaml --environment examples/dynamic-client-ports/environment.yaml
./bin/dingofs-test-runner run --config examples/dynamic-client-ports/suite.yaml --environment examples/dynamic-client-ports/environment.yaml --suite parallel
```

升级由显式组件清单和适配器执行，涉及服务端、分布式缓存及客户端；配置目标版本不会自动升级。跨节点运行会自动准备匹配版本的远端 helper，也可显式使用预装路径。组并发需要可独立分配的端口和工作目录，共享资源仍会串行调度。旧的客户端 `binding` 和 `client_slots` 配置不再接受。

详细说明：[统一环境与升级](../docs/unified-environment-upgrade.md)、[客户端拓扑](../docs/client-topology.md)、[组并发](../docs/group-parallel-execution.md)、[Profile 与环境绑定](../profiles/README.md)。

## 缓存成员功能测试

缓存成员示例使用已部署的 MDS 和缓存程序，但每个用例创建独立缓存组名、成员 ID、配置和目录，不挂载客户端。环境中的节点是专用测试槽位，不能填写已有缓存实例的数据目录或占用端口。

```bash
./bin/dingofs-test-runner validate --config configs/suites/managed/cache-member-lifecycle.yaml --environment examples/cache-members/environment.yaml
./bin/dingofs-test-runner plan --config configs/suites/managed/cache-member-lifecycle.yaml --environment examples/cache-members/environment.yaml --suite cache-members
./bin/dingofs-test-runner run --config configs/suites/managed/cache-member-lifecycle.yaml --environment examples/cache-members/environment.yaml --suite cache-members
```

先替换占位环境，再执行现场 plan/run。原有客户端测试继续借用已有缓存组。详细边界见[缓存资源生命周期](../docs/cache-resource-lifecycle.md)。
