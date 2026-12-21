# Managed 测试入口

先选功能域，再选文件和 Suite。跨领域执行直接选 [Run](../../runs/README.md)，例如[日常回归](../../runs/regular.yaml)或[全量回归](../../runs/full.yaml)。每个入口的参考环境、任务数和授权见[生成索引](../../../docs/generated/suite-index.md#suite)。

| 功能域 | 文件 | 选择依据 |
| --- | --- | --- |
| 文件系统 `filesystem` | [basic-operations.yaml](filesystem/basic-operations.yaml) | 验证基础 I/O、inode、目录、链接和扩展属性。`continuous` 测连续截断追加，`tools` 测 rsync 和 tar |
| | [publication.yaml](filesystem/publication.yaml) | 检查错误操作、快速删建、清单首读、跨端目录发布、整树换代和 rsync 目录时间 |
| | [management.yaml](filesystem/management.yaml) | 验证子目录挂载、配额、目录统计、预热和回收站。仅测目录统计用 `accounting` |
| 客户端 `client` | [cache.yaml](client/cache.yaml) | 验证客户端缓存策略，`local-remote-cache` 单独核对本地和远程命中路径 |
| | [core-matrix.yaml](client/core-matrix.yaml) | 五个双端通用 Case 在五种配置下对照，另含非对称覆盖写 |
| | [consistency.yaml](client/consistency.yaml) | 验证写端发布后其他客户端看到的数据和元数据，含一写两读、关闭重开和缓存对照 |
| | [recovery.yaml](client/recovery.yaml) | 验证正常重启、限速积压和客户端崩溃后的恢复。`fault` 测已同步数据，`diagnostics` 只观察未同步写 |
| 分布式缓存 `distributed-cache` | [integration.yaml](distributed-cache/integration.yaml) | 验证客户端和临时缓存组的交互，包括节点命中、元数据、成员中断及写回恢复 |
| | [member.yaml](distributed-cache/member.yaml) | 验证成员创建、上下线、权重和回收，无需客户端挂载 |
| | [capacity.yaml](distributed-cache/capacity.yaml) | 验证多目录、容量比例和磁盘水位。复用布局时在对应的 `cases` 下追加用例 ID。新增布局改[磁盘预设](../../profiles/topologies/cache-capacity.yaml)。`privileged-integration` 需要特权磁盘夹具 |
| 集群专属 `cluster-specific` | [16-tikv.yaml](cluster-specific/16-tikv.yaml) | 保留 16 TiKV 的动态资源组合。两种资源模式连跑用 [16-tikv-regression.yaml](../../runs/16-tikv-regression.yaml) |

**新增用例按核心断言归类。** 例如 `cache.remote_read` 在 `client/cache.yaml` 中使用已有共享组，在 `distributed-cache/integration.yaml` 中验证独立创建的缓存组。只调整客户端参数或角色搭配时改 [Profile](../../profiles/README.md)，机器和资源库存放在[环境清单](../../environments/README.md)。新增集群优先复用通用 Suite 和 Run。

[日常回归](../../runs/regular.yaml) 还选入 `filesystem/basic-operations#regression` 和 `client/consistency#regression`，保留曾经失败的并发读写、tar 和目录树改名组合。变更时检查父入口和日常清单。

**资源与权限**　实际中断进程需要 `--allow-process-fault`，文件系统控制需要 `--allow-filesystem-control`，磁盘夹具需要 `--allow-disk-fixture`。当前适配的 `dingo quota` 只接受整数 GiB，容量边界用例需要 4–8 KiB，`filesystem/management.yaml` 的 `integration` 在严格预演中仍会报不支持。

## 发布与一致性测试

在项目根目录使用配置好 SSH 凭据的 40 环境文件。预演核对 11 个用例、20 个执行项，实跑要有可用的共享缓存组，客户端节点要有 python3 和 rsync。

```bash
runner=./bin/dingofs-test-runner
suite=configs/suites/managed/filesystem/publication.yaml
env40=configs/environments/40-dingostore.yaml
"$runner" plan --config "$suite" --suite integration --environment "$env40" --dry-run --strict-coverage --summary
"$runner" run --config "$suite" --suite integration --environment "$env40" --strict-coverage
```

[设计进度](../../../docs/scenario-design/README.md#首批开发进度)列出正式判据和诊断样本。只测冷端目录发布时可加 `--case meta.directory_publish_cold`。两组修改端配置在多个参数上有差异，需按实际挂载参数分析。

[跨端联合一致性](../../../docs/scenario-design/joint-publication.md)使用同一份配置，指定 `--suite joint-publication` 可运行目录发布、同名热树替换、小文件写回和三端重叠写。此套件包含 13 项，需为第二端提供跨挂载写权限。新增 [F06、D10、D06 和 M06](../../../docs/scenario-design/normal-functions.md) 可以按 Case 单独预演。

## 怎么选一致性测试

| 目标 | `client/consistency.yaml` 中的 Suite |
| --- | --- |
| 两端不使用数据读缓存，检查改名、同步写及基础可见性 | `smoke` 运行 2 项，`integration` 加入读端参数对照，共 26 项 |
| 一次发布后两个读端分别读取 | `multi-reader` |
| 发布后首次打开，或先持有旧句柄再关闭重开 | `close-to-open` 在四种缓存组合下各执行 7 项。单测旧句柄重开加 `--case data.overwrite_reopen_visibility` |
| 本地读、远程读、共享组与写回 | `cache-smoke` 运行 12 项，`cache-consistency` 运行 37 项 |
| 分析元数据可见性 | `metadata-cache` 用 `--case data.two_writer_truncate_append` 选择写回对照，用 `--case meta.remote_metadata_matrix` 选择远程对照。单变量诊断选 `metadata-single` |

`integration` 的双端无缓存组合保留暂存开关，使用 `--environment-profile dual.no-cache.stage-on`。`cache-consistency` 关闭暂存，使用 `--environment-profile dual.no-cache.stage-off`。[完整组合名对照](../../profiles/README.md#组合名迁移)

## 离线预览

在仓库根目录按目录查找入口、查看单文件声明，再离线预演所选范围。以下命令不会操作集群。

```bash
runner=./bin/dingofs-test-runner
"$runner" suites list --domain filesystem
"$runner" suites list --domain client
"$runner" suites list --domain distributed-cache
"$runner" suites list --domain cluster-specific
config=configs/suites/managed/client/consistency.yaml
env_file=configs/environments/40-dingostore.yaml
"$runner" suites list --describe --config "$config"
"$runner" plan --dry-run --strict-coverage --config "$config" --suite integration --environment "$env_file"
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/cache-consistency.yaml --environment "$env_file"
```

## 旧入口迁移

路径相对于 `configs/suites/managed/`。本次只调整目录、文件名和相对引用，所有 Suite 名保持不变。脚本中的 `--config` 和外部 Run 的 `config` 请按表更新。

| 迁移前 | 当前路径 |
| --- | --- |
| `filesystem.yaml`、`filesystem/semantics.yaml` | [filesystem/basic-operations.yaml](filesystem/basic-operations.yaml) |
| `filesystem-management.yaml` | [filesystem/management.yaml](filesystem/management.yaml) |
| `client-cache.yaml` | [client/cache.yaml](client/cache.yaml) |
| `consistency.yaml` | [client/consistency.yaml](client/consistency.yaml) |
| `recovery.yaml` | [client/recovery.yaml](client/recovery.yaml) |
| `cache-integration.yaml` | [distributed-cache/integration.yaml](distributed-cache/integration.yaml) |
| `cache-member.yaml` | [distributed-cache/member.yaml](distributed-cache/member.yaml) |
| `cache-capacity.yaml` | [distributed-cache/capacity.yaml](distributed-cache/capacity.yaml) |
| `16-tikv.yaml` | [cluster-specific/16-tikv.yaml](cluster-specific/16-tikv.yaml) |

`suites list --domain` 支持目录名、新旧文件名去掉扩展名后的查询。`filesystem` 覆盖两份文件，只查基本操作时传 `basic-operations`，旧查询 `semantics` 仍可用。`16-tikv` 仍可查两种资源模式。

[`plan diff`](../../../docs/scenario-analysis.md#对比两份离线计划)能标出新旧路径的对应关系。历史报告保留原始来源。恢复旧任务时，使用当时的 Runner、清单及配置快照。路径会影响批次标识及[发布矩阵摘要](../../../docs/regression-quality.md)，查询兼容不改变执行和续跑校验。

### 更早的 Suite 名称调整

**注意 `client/recovery.yaml` 的执行范围变化。** 旧脚本要验证进程崩溃，请改用 `--suite fault`。当前 `--suite integration` 运行三个普通写回恢复任务，不会主动中断写端进程。

| 文件 | 旧 Suite | 当前用法 |
| --- | --- | --- |
| `client/recovery.yaml` | `writeback` | `--suite integration` |
| `client/recovery.yaml` | `integration` | `--suite fault`，包含四项 fsync 和一项 fdatasync |
| `client/recovery.yaml` | `recovery` | `--suite fault --case data.fsync_crash_recovery` |
| `client/recovery.yaml` | `fdatasync` | `--suite fault --case data.fdatasync_open_crash_recovery` |
| `client/cache.yaml` | `layered` | `--suite local-remote-cache`，同名环境组合也已改名 |
| `client/consistency.yaml` | `reopen` | `--suite close-to-open --case data.overwrite_reopen_visibility` |
| `client/consistency.yaml` | `metadata-writeback`、`metadata-remote` | 选择 `metadata-cache`，按上表用 `--case` 复测 |
| `filesystem/basic-operations.yaml` | `rsync`、`tar` | `--suite tools --tag rsync` 选两项，`--suite tools --tag tar` 选一项 |
| `distributed-cache/capacity.yaml` | `full` | 分开运行 `integration` 和 `privileged-integration`，后者需要特权磁盘夹具 |
| `cluster-specific/16-tikv.yaml` | `remote-cache`、`client-cache`、`member-lifecycle`、`client-topology` | 完整回归用 `integration`，选特定资源加 `--environment-profile`，例如 `cache-members` 或 `three-clients` |

带筛选参数的复测只代表部分覆盖，不能与 `--strict-coverage` 同用。完整验收请选择未筛选的 Suite 或 Run 清单。

### 早期文件名对照

旧文件名没有自动别名。脚本中的 `--config` 和 `--suite` 应同时更新。表中的文件名省略 `.yaml`，未单独列出的 Suite 沿用原名。原始配置见[迁移前快照](../.archive/README.md)。

| 旧文件 | 新文件与选择方式 |
| --- | --- |
| `inode-metadata-io` | `filesystem/basic-operations` 的 `integration` |
| `file-tools` | `filesystem/basic-operations` 的 `tools`，按用例筛选 rsync 和 tar |
| `single-client-cache-modes` | `client/cache` 的 `integration` |
| `cache-path-validation` | 原 `layered` 改为 `client/cache` 的 `local-remote-cache`，`metadata-single` 在 `client/consistency` |
| `cross-client-consistency` | `client/consistency` 的 `smoke`、`integration` |
| `multi-reader-visibility` | `client/consistency` 的 `multi-reader` |
| `strict-close-to-open` | `client/consistency` 的 `close-to-open`，包含原 `reopen` |
| `cache-isolation` | `client/consistency` 的 `metadata-cache`，按上表用 `--case` 选择写回或远程 |
| `cache-consistency` | `smoke` 改用 `client/consistency` 的 `cache-smoke`。完整 `integration` 改用 `--run-file configs/runs/cache-consistency.yaml`，含 37 项缓存一致性和 3 项常规写回恢复 |
| `crash-boundaries` | `client/recovery` 的 `fault` 覆盖同步写，`diagnostics` 覆盖未同步写 |
| `cache-observation-regression` | `--run-file configs/runs/cache-observation-regression.yaml`，含 `client/recovery` 的 `writeback-limited` 和 `distributed-cache/integration` 的 `remote-metadata` |
| `cache-client-lifecycle` | `distributed-cache/integration` |
| `cache-member-lifecycle` | `distributed-cache/member` |
| `cache-capacity-topology` | `distributed-cache/capacity` |
| `filesystem-features` | `filesystem/management` |
| `16-tikv` | 保留 `smoke` 和 `integration`，通过 `--case` 或 `--environment-profile` 复测 |

使用 `--run-file` 时省略 `--config` 和 `--suite`。上述两份跨领域清单仍需传入 `--environment`。完整用例、批次与客户端参数对应关系可查[自动生成的覆盖清单](../../../docs/generated/suite-coverage.md)。
