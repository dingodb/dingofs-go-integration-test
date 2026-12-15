# Managed 测试入口

40 集群全量执行见[全量回归与断点续跑](../../../docs/full-regression.md)。日常回归直接选 [regular.yaml](../../runs/regular.yaml)。定位单项问题时，先按下表选文件，再用 `--suite` 选择测试范围。`integration` 只执行该文件的常规集成项。要看所有可选项，可用 `suites list --describe`。

| 想验证什么 | 配置文件 | 建议选择 |
| --- | --- | --- |
| 读写、目录、链接和扩展属性 | [filesystem.yaml](filesystem.yaml) | `integration` 测基础功能，`continuous` 测连续截断追加。`tools` 需要 rsync 和 tar，复测一项用 `--case` |
| 单个客户端如何读写缓存 | [client-cache.yaml](client-cache.yaml) | `integration` 遍历 11 种常规配置。`local-remote-cache` 验证本地与远程读路径，会清理自管客户端的本地缓存 |
| 写端发布后，其他客户端读到了什么 | [consistency.yaml](consistency.yaml) | 双端用 `integration`，一写两读用 `multi-reader`。其他组合见下表 |
| 重启、积压或中断后数据是否完整 | [recovery.yaml](recovery.yaml) | `integration` 验证常规写回，限速积压选 `writeback-limited`。已同步数据的进程中断选 `fault`，未同步写观察选 `diagnostics` |
| 客户端与临时缓存组的联动 | [cache-integration.yaml](cache-integration.yaml) | `integration` 测读写与版本更新，`node-read` 看节点指标，`isolated-clients` 对照临时组下的客户端组合，`remote-metadata` 看元数据。中断专项选 `fault` 或 `writeback-recovery` |
| 缓存成员创建、上下线和回收 | [cache-member.yaml](cache-member.yaml) | `integration` 只管理专用缓存成员，无需挂载客户端 |
| 缓存容量和磁盘水位 | [cache-capacity.yaml](cache-capacity.yaml) | `integration` 测多目录和容量比例。`privileged-integration` 运行时须显式传入 `--allow-disk-fixture`，需要特权磁盘夹具 |
| 子目录挂载、配额及目录统计 | [filesystem-management.yaml](filesystem-management.yaml) | `integration` 用同机拓扑和专用文件系统，单测目录统计选 `accounting` |
| 16 TiKV 专用资源 | [16-tikv.yaml](16-tikv.yaml) | 搭配 [16-tikv-managed.yaml](../../environments/16-tikv-managed.yaml)。连同已有挂载一起回归用 [16-tikv-regression.yaml](../../runs/16-tikv-regression.yaml) |

同一类功能的不同缓存组合由 Profile 描述。跨领域回归由 [Run 清单](../../runs/README.md)组合。管理、进程故障和磁盘夹具分别有独立的资源条件，执行前请查看 YAML 文件头和离线计划。实际中断进程需要 `--allow-process-fault`，文件系统控制需要 `--allow-filesystem-control`。

**配额限制**　当前项目适配的 `dingo quota` 只接受整数 GiB，而容量边界用例需要 4–8 KiB。因此 `filesystem-management.yaml` 的 `integration` 在严格预演中会报不支持。目录统计可单独选择 `accounting`。

## 怎么选一致性测试

| 目标 | `consistency.yaml` 中的 Suite |
| --- | --- |
| 两端不使用数据读缓存，检查改名、同步写及基础可见性 | `smoke` 运行 2 项，`integration` 加入读端参数对照，共 26 项 |
| 一次发布后两个读端分别读取 | `multi-reader` |
| 发布后首次打开，或先持有旧句柄再关闭重开 | `close-to-open` 在四种缓存组合下各执行 7 项。单测旧句柄重开加 `--case data.overwrite_reopen_visibility` |
| 本地读、远程读、共享组与写回 | `cache-smoke` 运行 12 项，`cache-consistency` 运行 37 项 |
| 分析元数据可见性 | `metadata-cache` 用 `--case data.two_writer_truncate_append` 选择写回对照，用 `--case meta.remote_metadata_matrix` 选择远程对照。单变量诊断选 `metadata-single` |

`integration` 的双端无缓存组合保留暂存开关，使用 `--environment-profile dual.no-cache.stage-on`。`cache-consistency` 关闭暂存，使用 `--environment-profile dual.no-cache.stage-off`。[完整组合名对照](../../profiles/README.md#组合名迁移)

## 离线预览

在仓库根目录执行。第一条查看可选项，第二条预演双端基础回归，第三条预演完整缓存一致性回归。三条命令都不会操作集群。

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/managed/consistency.yaml
env_file=configs/environments/40-dingostore.yaml
"$runner" suites list --describe --config "$config"
"$runner" plan --dry-run --strict-coverage --config "$config" --suite integration --environment "$env_file"
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/cache-consistency.yaml --environment "$env_file"
```

## 旧入口迁移

**注意 `recovery.yaml` 的执行范围变化。** 旧脚本要验证进程崩溃，请改用 `--suite fault`。当前 `--suite integration` 运行三个普通写回恢复任务，不会主动中断写端进程。

| 文件 | 旧 Suite | 当前用法 |
| --- | --- | --- |
| `recovery.yaml` | `writeback` | `--suite integration` |
| `recovery.yaml` | `integration` | `--suite fault`，包含四项 fsync 和一项 fdatasync |
| `recovery.yaml` | `recovery` | `--suite fault --case data.fsync_crash_recovery` |
| `recovery.yaml` | `fdatasync` | `--suite fault --case data.fdatasync_open_crash_recovery` |
| `client-cache.yaml` | `layered` | `--suite local-remote-cache`，同名环境组合也已改名 |
| `consistency.yaml` | `reopen` | `--suite close-to-open --case data.overwrite_reopen_visibility` |
| `consistency.yaml` | `metadata-writeback`、`metadata-remote` | 选择 `metadata-cache`，按上表用 `--case` 复测 |
| `filesystem.yaml` | `rsync`、`tar` | `--suite tools --tag rsync` 选两项，`--suite tools --tag tar` 选一项 |
| `cache-capacity.yaml` | `full` | 分开运行 `integration` 和 `privileged-integration`，后者需要特权磁盘夹具 |
| `16-tikv.yaml` | `remote-cache`、`client-cache`、`member-lifecycle`、`client-topology` | 完整回归用 `integration`，选特定资源加 `--environment-profile`，例如 `cache-members` 或 `three-clients` |

带筛选参数的复测只代表部分覆盖，不能与 `--strict-coverage` 同用。完整验收请选择未筛选的 Suite 或 Run 清单。

### 早期文件名对照

旧文件名没有自动别名。脚本中的 `--config` 和 `--suite` 应同时更新。表中的文件名省略 `.yaml`，未单独列出的 Suite 沿用原名。原始配置见[迁移前快照](../.archive/README.md)。

| 旧文件 | 新文件与选择方式 |
| --- | --- |
| `inode-metadata-io` | `filesystem` 的 `integration` |
| `file-tools` | `filesystem` 的 `tools`，按用例筛选 rsync 和 tar |
| `single-client-cache-modes` | `client-cache` 的 `integration` |
| `cache-path-validation` | 原 `layered` 改为 `client-cache` 的 `local-remote-cache`，`metadata-single` 在 `consistency` |
| `cross-client-consistency` | `consistency` 的 `smoke`、`integration` |
| `multi-reader-visibility` | `consistency` 的 `multi-reader` |
| `strict-close-to-open` | `consistency` 的 `close-to-open`，包含原 `reopen` |
| `cache-isolation` | `consistency` 的 `metadata-cache`，按上表用 `--case` 选择写回或远程 |
| `cache-consistency` | `smoke` 改用 `consistency` 的 `cache-smoke`。完整 `integration` 改用 `--run-file configs/runs/cache-consistency.yaml`，含 37 项缓存一致性和 3 项常规写回恢复 |
| `crash-boundaries` | `recovery` 的 `fault` 覆盖同步写，`diagnostics` 覆盖未同步写 |
| `cache-observation-regression` | `--run-file configs/runs/cache-observation-regression.yaml`，含 `recovery` 的 `writeback-limited` 和 `cache-integration` 的 `remote-metadata` |
| `cache-client-lifecycle` | `cache-integration` |
| `cache-member-lifecycle` | `cache-member` |
| `cache-capacity-topology` | `cache-capacity` |
| `filesystem-features` | `filesystem-management` |
| `16-tikv` | 保留 `smoke` 和 `integration`，通过 `--case` 或 `--environment-profile` 复测 |

使用 `--run-file` 时省略 `--config` 和 `--suite`。上述两份跨领域清单仍需传入 `--environment`。完整用例、批次与客户端参数对应关系可查[自动生成的覆盖清单](../../../docs/generated/suite-coverage.md)。
