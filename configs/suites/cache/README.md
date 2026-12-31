# 缓存机制专项

[全部 Suite](../README.md) · [缓存回归与补测](../../runs/cache/README.md) · [离线查询](#离线查看) · [新增用例](#如何增加用例)

本地、远程、分层由 Profile 选择。同一份配置能验证普通读写，也能验证机制。下表按验证目标查找实际 YAML，多个目标可以共享同一会话。

| 目标 | 选择文件和 Suite | 通过依据 |
|---|---|---|
| read-path · 读取路径 | [read-path.yaml](read-path.yaml) | 首读填充、复读命中，核对本地和远程的字节增量 |
| fill-policy · 填充策略 | [fill-policy.yaml](fill-policy.yaml) 的 integration | 对照写入时填充和首次读填充 |
| local-invalidation · 同端热缓存变更 | [local-invalidation.yaml](local-invalidation.yaml) | 先确认旧版本已命中本地磁盘，再由同一客户端变更文件并立即直读，检查内容、长度和 EOF |
| invalidation · 失效与刷新 | [invalidation.yaml](invalidation.yaml) | 使旧版本进入缓存，覆盖或重建后验证新版本及路径 |
| layered · 多级协同 | [layered.yaml](layered.yaml) | 远程首读、本地复读、清理后切回远程 |
| writeback · 写回与暂存 | [read-path.yaml](read-path.yaml) 的 cache.local_disk_writeback_read 等 | 检查暂存和读取计数。重启后的持久性见 [writeback.yaml](../recovery/writeback.yaml) |
| eviction · 淘汰 | [eviction.yaml](eviction.yaml) 的 bounded-capacity | 工作集超过容量后，已热文件重新回源并再次命中 |
| capacity · 容量与水位 | [capacity.yaml](capacity.yaml) | 目录比例与剩余空间阈值，特权夹具单独授权 |
| warmup · 预热 | [warmup.yaml](../management/warmup.yaml) 的 integration | 目标为请求、文件数量和内容。先核对[管理接口限制](../../../docs/filesystem-admin.md)，首次读取是否命中另验 |
| member · 成员管理 | [member.yaml](member.yaml) | 加入、权重、退出、重启和状态变化 |
| fallback · 异常回退 | [fallback.yaml](fallback.yaml) 的 fault | 已检查成员离线和恢复期间的读写正确性，具体回退来源仍需路径证据 |

组间或同名路径互不影响见 [isolation.yaml](isolation.yaml)。同机自测见 [local-hit.yaml](local-hit.yaml) 和 [member-lifecycle.yaml](member-lifecycle.yaml)。缓存成员重启后检查写回是否恢复，见 [cache-restart.yaml](../recovery/cache-restart.yaml)。

## 同端热缓存一致性

[本地失效专项](local-invalidation.yaml) 的 `single.local-read.stage-on` 包含等长覆盖、追加、截短、删除重建和改名后原名重建。5 项在同一受管挂载上串行执行，各自使用独立工作目录。变更后的首次读取允许复用未改变的缓存块，错误内容立即失败。详见[样本与验收记录](../../../docs/scenario-design/cache-gap-plan.md)。

先离线预览这个 Profile。确认可以写入测试卷并独占客户端计数器后，再用 `run` 执行相同范围。

```bash
./bin/dingofs-test-runner plan --summary --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/cache/local-invalidation.yaml \
  --environment-profile single.local-read.stage-on
```

[regular](../../runs/regular.yaml) 选取上述 5 项。完整 Suite 另外包含两个写回场景，由 [full](../../runs/full.yaml) 和 [release](../../runs/release.yaml) 一并选取。

## 客户端三个常用入口


先看想验证的行为。三个专项各有一个 YAML，Suite 名沿用历史报告标识。预览单个文件时可省略 `--suite`。

| 想验证什么 | 打开哪个文件 | 对应 Case 举例 | 常规 Run |
|---|---|---|---|
| 单端读请求是否走预期的本地或远程路径，写回和填充策略是否生效 | [read-path.yaml](read-path.yaml) | [cache.local_disk_read](../../../internal/cases/definitions/cache/local_disk_read.yaml) | regular、full、release |
| 写端更新文件后，读端能否刷新旧数据，不同目录的缓存是否隔离 | [invalidation.yaml](invalidation.yaml) | [cache.refresh_local_overwrite](../../../internal/cases/definitions/cache/refresh_local_overwrite.yaml) | full、release |
| 首读走远程、复读命中本地，清理本地后能否回到远程 | [layered.yaml](layered.yaml) | [cache.layered_read](../../../internal/cases/definitions/cache/layered_read.yaml) | full、release |

如果只关心文件内容、长度或路径，查看[文件 I/O 对照](../data/read-write.yaml)和[双端可见性](../consistency/visibility.yaml)。[缓存补测 Run](../../runs/cache/README.md)围绕这些通用行为及关闭重开计算缺口。查命中、刷新、清理证据时，直接选择上表中的专项。

## 离线查看

在项目根目录执行。下列命令不会挂载客户端或清理缓存。

```bash
runner=./bin/dingofs-test-runner
client=configs/suites/cache
env40=configs/environments/40-dingofs.yaml

# 查看缓存目录下各专项及资源要求
"$runner" suites list --domain cache

# 单独查看双端刷新矩阵，再查看一条用例的步骤与断言
"$runner" plan --summary --strict-coverage --config "$client/invalidation.yaml" --environment "$env40"
"$runner" cases show cache.refresh_local_overwrite

# 查看分层回读在哪些常规计划中执行
"$runner" coverage matrix --suite cache-layered-read
```

在 40 参考环境中，单端读取路径有 11 种候选配置。两条通用用例各执行 11 次，缓存路径专项按适用条件选择 11 项，合计 33 项。另有 89 个不适用组合。双端刷新有 5 个配置、16 项，分层回读有 1 个配置、1 项。三个专项共 50 项。实跑分层回读需要独立的客户端缓存目录和管理接口，测试会清理该客户端的本地读缓存。

## 如何增加用例

1. 在 [Case 定义目录](../../../internal/cases/definitions/cache/)查找现有行为。需要新操作或断言时按[上手指南](../../../docs/matrix-quickstart.md#4-增加一条用例)实现。
2. 在目标文件的 `matrix` 中选中适用的 `profiles` 行，把 Case ID 加到对应的 `cases`。例如在 `invalidation.yaml` 中为本地读缓存增加双端刷新检查，选择 `dual.local-read.stage-on` 行。对于单端读取路径，`profiles: all` 会遍历候选配置，只有适用的组合会执行。需要保证某一配置必须受测时使用显式列表或 `required_profiles`。
3. 用上面的 `plan --summary` 核对选择，再用 `coverage matrix --case 用例ID` 核对各档计划。若改变正式回归任务，请按[发布范围复核流程](../../../docs/regression-quality.md)评审差异。

## 其他缓存专项

- [正常重启](../recovery/writeback.yaml)文件的 `integration` 检查重启恢复，`writeback-limited` 检查限速积压。
- [元数据失效](../consistency/metadata.yaml)验证元数据缓存，[CTO](../consistency/close-to-open.yaml)验证关闭后重开。
- [填充策略](fill-policy.yaml)、[异常回退](fallback.yaml)和[远程写回恢复](../recovery/cache-restart.yaml)共用独立缓存组拓扑。[容量与水位](capacity.yaml)和[成员管理](member.yaml)各有独立文件。

## 旧命令如何迁移

旧 CLI 命令使用 `managed/client/cache.yaml` 时，需显式指定下表中的旧 Suite 名。Runner 会转到当前文件。历史报告复测仍需保留原二进制、环境清单及配置。

| 旧参数 | 新参数 |
|---|---|
| `--config …/cache.yaml --suite integration` | `--config …/read-path.yaml` |
| `--config …/cache.yaml --suite cache-refresh` | `--config …/invalidation.yaml` |
| `--config …/cache.yaml --suite local-remote-cache` | `--config …/layered.yaml` |


### 同端写回与后缀对照

[本地失效套件](local-invalidation.yaml)的全量选择另含两项。用 `single.local-writeback.all-suffixes` 选择同端写回热块的五种变更，用 `single.local-writeback.selected-suffixes` 验证指定后缀命中与未命中。两者均按写入、首读、复读分别保存计数。常规透写、无缓存和远端对照继续使用 [read-path.yaml](read-path.yaml)。
