# 按功能选择测试入口

按**用例的主要通过条件**选目录。七个目录直接存放可执行的 YAML。[查看用例、Profile 与 Run](../../docs/generated/suite-topics.html) · [各入口权限和资源](../../docs/generated/suite-index.md)

按预期结果找到文件。多 Suite 文件用 `--suite` 选择其中一组。下表也列出了只在专用环境运行的子集。

| 目标 | 常用入口 | 专门条件或补充入口 |
|---|---|---|
| 文件系统接口 | [句柄、链接与 xattr](filesystem/file.yaml)、[访问权限](filesystem/permission.yaml)、[名称与属性边界](filesystem/attribute.yaml) | [并发目录操作](filesystem/namespace.yaml)、[改名与发布错误码](filesystem/publication.yaml)、[已有挂载](filesystem/existing-mounts.yaml) |
| 数据正确性 | [普通读写](data/read-write.yaml)、[覆盖写](data/overwrite.yaml)、[内容完整性](data/integrity.yaml) | [并发覆盖、截断和回扩](data/concurrent-io.yaml) |
| 跨端一致性 | [内容可见性](consistency/visibility.yaml)、[关闭重开](consistency/close-to-open.yaml)、[目录项](consistency/namespace.yaml)、[元数据](consistency/metadata.yaml)、[发布首读](consistency/publication.yaml) | [连续修改](consistency/concurrent.yaml)、[一写多读](consistency/multi-reader.yaml)、[三端收敛](consistency/convergence.yaml)、[同机链接与属性](consistency/links-and-attributes.yaml)、[独立缓存组元数据](consistency/metadata-isolation.yaml) |
| 缓存机制 | [读路径和暂存](cache/read-path.yaml)、[填充](cache/fill-policy.yaml)、[失效](cache/invalidation.yaml)、[多级协同](cache/layered.yaml)、[隔离](cache/isolation.yaml) | [淘汰](cache/eviction.yaml)、[容量](cache/capacity.yaml)、[异常回退](cache/fallback.yaml)、[成员管理](cache/member.yaml)、[同机成员联测](cache/member-lifecycle.yaml)、[同机本地命中](cache/local-hit.yaml) |
| 恢复 | [重挂](recovery/remount.yaml)、[写回重放](recovery/writeback.yaml)、[同步后崩溃](recovery/client-crash.yaml) | [缓存成员重启](recovery/cache-restart.yaml)、[未同步崩溃诊断](recovery/crash-diagnostics.yaml) |
| 管理功能 | [子目录](management/subdir.yaml)、[配额](management/quota.yaml)、[统计](management/dirstat.yaml) | [预热任务](management/warmup.yaml)、[回收站](management/trash.yaml) |
| 应用兼容 | [tar 与 rsync](application/tools.yaml) | 依赖对应命令行工具 |

例如“本地缓存下覆盖写”可以有三个不同的验证目标。查覆盖后的内容选 data，查另一端能否看到新版本选 consistency，查旧版本失效后新版本是否命中本地缓存选 cache。三类测试共享[客户端预设和拓扑](../profiles/README.md)，各自通过 matrix 选择组合。

[同机自测](../runs/dev/)和 [16-TiKV 专用计划](../runs/16-tikv-regression.yaml)属于跨功能的环境入口，仍由框架管理资源。复用已有挂载时选择 [attached](filesystem/existing-mounts.yaml)。

**新增用例按核心断言归类。** 例如 `cache.remote_read` 在 `cache/read-path.yaml` 中使用已有共享组，在 `cache/fill-policy.yaml` 中验证独立创建的缓存组。只调整客户端参数或角色搭配时改 [Profile](../profiles/README.md)，机器和资源库存放在[环境清单](../environments/README.md)。新增集群优先复用通用 Suite 和 Run。

[日常回归](../runs/regular.yaml) 还选入 `filesystem/file#regression` 和 `consistency/visibility#regression`，保留曾经失败的并发读写、tar 和目录树改名组合。变更时检查父入口和日常清单。

**资源与权限**　实际中断进程需要 `--allow-process-fault`，文件系统控制需要 `--allow-filesystem-control`，磁盘夹具需要 `--allow-disk-fixture`。当前适配的 `dingo quota` 只接受整数 GiB，容量边界用例需要 4–8 KiB，`management/quota.yaml` 的 `integration` 在严格预演中仍会报不支持。

## 客户端问题排查

- 对照缓存模式下的文件内容与可见性，选择 [cache-baseline](consistency/visibility.yaml)。排查改名或旧路径可见性，选择 [metadata.yaml](consistency/metadata.yaml) 的 `diagnostics`。两者都是一致性测试，分别展开 10 和 18 个场景。
- 跨功能排查用 [client-baseline](../runs/client-baseline.yaml)，组合[双端可见性](consistency/visibility.yaml)、[数据完整性](data/integrity.yaml)、[写回重放](recovery/writeback.yaml)和[分层缓存读取](cache/layered.yaml)。已经跑过 regular 时选 [client-supplement](../runs/client-supplement.yaml)。

## 发布与一致性测试

在项目根目录使用配置好 SSH 凭据的 40 环境文件。预演核对 11 个用例、20 个执行项，实跑要有可用的共享缓存组，客户端节点要有 python3 和 rsync。

```bash
runner=./bin/dingofs-test-runner
suite=configs/suites/filesystem/publication.yaml
env40=configs/environments/40-dingofs-DingoStore.yaml
"$runner" plan --config "$suite" --suite integration --environment "$env40" --dry-run --strict-coverage --summary
"$runner" run --config "$suite" --suite integration --environment "$env40" --strict-coverage
```

[设计进度](../../docs/scenario-design/README.md#首批开发进度)列出正式判据和诊断样本。只测冷端目录发布时可加 `--case meta.directory_publish_cold`。两组修改端配置在多个参数上有差异，需按实际挂载参数分析。

[跨端联合一致性](../../docs/scenario-design/joint-publication.md)使用[单独的配置文件](consistency/publication.yaml)，指定 `--suite joint-publication` 可运行目录发布、同名热树替换、小文件写回和三端重叠写。此套件包含 13 项，需为第二端提供跨挂载写权限。新增 [F06、D10、D06 和 M06](../../docs/scenario-design/normal-functions.md) 可以按 Case 单独预演。

## 怎么选一致性测试

| 目标 | 源文件与 Suite |
| --- | --- |
| 两端不使用数据读缓存，检查改名、同步写及基础可见性 | [namespace.yaml](consistency/namespace.yaml) 的 `smoke` 运行 2 项，`integration` 加入读端参数对照，共 26 项 |
| 一次发布后两个读端分别读取 | [multi-reader.yaml](consistency/multi-reader.yaml) 的 `multi-reader` |
| 发布后首次打开，或先持有旧句柄再关闭重开 | [close-to-open.yaml](consistency/close-to-open.yaml) 的 `close-to-open` 在五种缓存组合下各执行 7 项。单测旧句柄重开加 `--case data.overwrite_reopen_visibility` |
| 本地读、远程读、共享组与写回 | [visibility.yaml](consistency/visibility.yaml) 的 `cache-smoke` 运行 12 项，`cache-consistency` 运行 37 项 |
| 分析元数据可见性 | [metadata.yaml](consistency/metadata.yaml) 的 `metadata-cache` 用 `--case data.two_writer_truncate_append` 选择写回对照，用 `--case meta.remote_metadata_matrix` 选择远程对照。单变量诊断选 `metadata-single` |

`integration` 的双端无缓存组合保留暂存开关，使用 `--environment-profile dual.no-cache.stage-on`。`cache-consistency` 关闭暂存，使用 `--environment-profile dual.no-cache.stage-off`。[完整组合名对照](../profiles/README.md#组合名迁移)

## 离线预览

在仓库根目录按目录查找入口、查看单文件声明，再离线预演所选范围。以下命令不会操作集群。

```bash
runner=./bin/dingofs-test-runner
"$runner" suites list --topic filesystem
"$runner" suites list --topic data
"$runner" suites list --topic consistency
"$runner" suites list --topic cache
config=configs/suites/consistency/namespace.yaml
env_file=configs/environments/40-dingofs-DingoStore.yaml
"$runner" suites list --describe --config "$config"
"$runner" plan --dry-run --strict-coverage --config "$config" --suite integration --environment "$env_file"
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/cache-consistency.yaml --environment "$env_file"
```

## 旧入口迁移

以下路径相对于 `configs/suites/`。多入口文件请保留原有 Suite 名。旧文件的路径兼容仅用于直接 CLI 选择，外部 Run 应更新到新路径。

| 原文件 | 现在从哪里进入 |
|---|---|
| filesystem/basic-operations | [file](filesystem/file.yaml) 选 integration 或 regression，[permission](filesystem/permission.yaml) 选 metadata-p0，[attribute](filesystem/attribute.yaml) 选 metadata-boundaries，[namespace](filesystem/namespace.yaml) 选 namespace 开头的入口 |
| data/file-io、client-integrity、data-transitions、session-io | 依次为 [read-write](data/read-write.yaml)、[integrity](data/integrity.yaml)、[concurrent-io](data/concurrent-io.yaml)、[overwrite](data/overwrite.yaml) |
| consistency/cache-visibility、cache-baseline、client-visibility、cross-client-visibility | [visibility](consistency/visibility.yaml) |
| consistency/consistency、continuous、joint-publication | [namespace](consistency/namespace.yaml)、[concurrent](consistency/concurrent.yaml)、[publication](consistency/publication.yaml) |
| consistency/reader-metadata、remote-metadata | [metadata](consistency/metadata.yaml) 的 diagnostics、[metadata-isolation](consistency/metadata-isolation.yaml) |
| consistency/session-visibility、three-clients | [links-and-attributes](consistency/links-and-attributes.yaml)、[convergence](consistency/convergence.yaml) |
| cache/cache-read-path、cache-refresh、cache-layered-read | [read-path](cache/read-path.yaml)、[invalidation](cache/invalidation.yaml)、[layered](cache/layered.yaml) |
| cache/integration、isolated-clients、node-read | [fill-policy](cache/fill-policy.yaml) |
| cache/peer-cache、session-read、isolated-paths | [isolation](cache/isolation.yaml)、[local-hit](cache/local-hit.yaml)、[member-lifecycle](cache/member-lifecycle.yaml) |
| cache/writeback-recovery、recovery/diagnostics | [cache-restart](recovery/cache-restart.yaml)、[crash-diagnostics](recovery/crash-diagnostics.yaml) |
| recovery/recovery、writeback-limited、writeback-replay | [writeback](recovery/writeback.yaml) 的 integration、writeback-limited、recovery |
| management/subdir-mapping | [16 TiKV Run](../runs/16-tikv-regression.yaml) 从 [subdir](management/subdir.yaml) 选择三项。直接运行完整 Suite 会额外执行重挂。 |

### 更早的目录迁移

双端可见性试点现用 [consistency/visibility.yaml](consistency/visibility.yaml)。直接调用时指定 `--suite cross-client-visibility`。Run 清单填 `suite: cross-client-visibility`。旧命令中的 `managed/client/core-matrix.yaml --suite core-matrix` 自动映射到当前入口。新增用例只改新文件。历史报告不改写，离线计划对比会标记该次迁移。

旧版直接命令的 `--config` 与 `--suite` 组合会解析到迁移后的文件。外部 Run、自编脚本及直接读取 YAML 的程序请更新文件路径。

下表中的其他路径相对于 `configs/suites/`，仅调整目录、文件名和相对引用，对应 Suite 名保持不变。脚本中的 `--config` 和外部 Run 的 `config` 请按表更新。

| 迁移前 | 当前路径 |
| --- | --- |
| `filesystem.yaml`、`filesystem/semantics.yaml` | [filesystem/file.yaml](filesystem/file.yaml) |
| `filesystem-management.yaml` | [management/](management/) |
| `client-cache.yaml` | [三个客户端缓存专项](cache/README.md) |
| `consistency.yaml` | [consistency/namespace.yaml](consistency/namespace.yaml) |
| `recovery.yaml` | [recovery/writeback.yaml](recovery/writeback.yaml) |
| `cache-integration.yaml` | [cache/fill-policy.yaml](cache/fill-policy.yaml) |
| `cache-member.yaml` | [cache/member.yaml](cache/member.yaml) |
| `cache-capacity.yaml` | [cache/capacity.yaml](cache/capacity.yaml) |
| `16-tikv.yaml` | [cluster-specific/16-tikv.yaml](../runs/16-tikv-regression.yaml) |

`suites list --topic` 按测试目标筛选。`--domain` 保持旧版筛选范围，以兼容迁移前的脚本。

[`plan diff`](../../docs/scenario-analysis.md#对比两份离线计划)能标出新旧路径的对应关系。历史报告保留原始来源。恢复旧任务时，使用当时的 Runner、清单及配置快照。路径会影响批次标识及[发布矩阵摘要](../../docs/regression-quality.md)，查询兼容不改变执行和续跑校验。

### 更早的 Suite 名称调整

**注意 `recovery/writeback.yaml` 的执行范围变化。** 旧脚本要验证进程崩溃，请改用 [client-crash.yaml](recovery/client-crash.yaml) 的 `--suite fault`。当前 `--suite integration` 运行三个普通写回恢复任务，不会主动中断写端进程。

| 文件 | 旧 Suite | 当前用法 |
| --- | --- | --- |
| `recovery/writeback.yaml` | `writeback` | `--suite integration` |
| `recovery/client-crash.yaml` | `integration` | `--suite fault`，包含四项 fsync 和一项 fdatasync |
| `recovery/client-crash.yaml` | `recovery` | `--suite fault --case data.fsync_crash_recovery` |
| `recovery/client-crash.yaml` | `fdatasync` | `--suite fault --case data.fdatasync_open_crash_recovery` |
| `client/cache.yaml` | `layered`、`local-remote-cache` | [cache/layered.yaml](cache/layered.yaml)，省略 `--suite` |
| `consistency/close-to-open.yaml` | `reopen` | `--suite close-to-open --case data.overwrite_reopen_visibility` |
| `consistency/metadata.yaml` | `metadata-writeback`、`metadata-remote` | 选择 `metadata-cache`，按上表用 `--case` 复测 |
| `application/tools.yaml` | `rsync`、`tar` | `--suite tools --tag rsync` 选两项，`--suite tools --tag tar` 选一项 |
| `cache/capacity.yaml` | `full` | 分开运行 `integration` 和 `privileged-integration`，后者需要特权磁盘夹具 |
| `cluster-specific/16-tikv.yaml` | `remote-cache`、`client-cache`、`member-lifecycle`、`client-topology` | 完整回归用 `integration`，选特定资源加 `--environment-profile`，例如 `cache-members` 或 `three-clients` |

带筛选参数的复测只代表部分覆盖，不能与 `--strict-coverage` 同用。完整验收请选择未筛选的 Suite 或 Run 清单。

### 早期文件名对照

旧文件名没有自动别名。脚本中的 `--config` 和 `--suite` 应同时更新。表中的文件名省略 `.yaml`，未单独列出的 Suite 沿用原名。旧配置可从对应版本的 Git 历史中获取。

| 旧文件 | 新文件与选择方式 |
| --- | --- |
| `inode-metadata-io` | `filesystem/basic-operations` 的 `integration` |
| `file-tools` | `filesystem/basic-operations` 的 `tools`，按用例筛选 rsync 和 tar |
| `single-client-cache-modes` | `cache/read-path.yaml` |
| `cache-path-validation` | 原 `layered` 改为 `cache/layered.yaml`，`metadata-single` 在 `consistency/metadata` |
| `cross-client-consistency` | `consistency/namespace` 的 `smoke`、`integration` |
| `multi-reader-visibility` | `consistency/multi-reader` 的 `multi-reader` |
| `strict-close-to-open` | `consistency/close-to-open` 的 `close-to-open`，包含原 `reopen` |
| `cache-isolation` | `consistency/metadata` 的 `metadata-cache`，按上表用 `--case` 选择写回或远程 |
| `cache-consistency` | `smoke` 改用 `consistency/visibility` 的 `cache-smoke`。完整 `integration` 改用 `--run-file configs/runs/cache-consistency.yaml`，含 37 项缓存一致性和 3 项常规写回恢复 |
| `crash-boundaries` | `recovery/client-crash` 的 `fault` 覆盖同步写，`recovery/crash-diagnostics` 的 `diagnostics` 覆盖未同步写 |
| `cache-observation-regression` | `--run-file configs/runs/cache-observation-regression.yaml`，含 `recovery/writeback` 的 `writeback-limited` 和 `cache/integration` 的 `remote-metadata` |
| `cache-client-lifecycle` | `cache/fill-policy` |
| `cache-member-lifecycle` | `cache/member` |
| `cache-capacity-topology` | `cache/capacity` |
| `filesystem-features` | [管理目录](management/) |
| `16-tikv` | 保留 `smoke` 和 `integration`，通过 `--case` 或 `--environment-profile` 复测 |

使用 `--run-file` 时省略 `--config` 和 `--suite`。上述两份跨领域清单仍需传入 `--environment`。完整用例、批次与客户端参数对应关系可查[自动生成的覆盖清单](../../docs/generated/suite-coverage.md)。
