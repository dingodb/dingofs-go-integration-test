# DingoFSTest

Go 分布式文件系统自动化测试运行器，命令名为 `dingofs-test-runner`。

现已支持[已有环境与统一升级](docs/unified-environment-upgrade.md)：通过 `--environment` 选择环境、`--upgrade` 显式协调服务端/缓存/客户端升级，再接入已有挂载或创建 Managed 客户端（支持本机与 SSH 远端）。升级需接入符合 JSON 协议的现有工具包装器；框架不创建或回收集群。可用 `validate` 离线校验、`groups/suites list` 查看选择，以及 `--mount PATH --case data.overwrite` 做单端自测。

缓存隔离专项使用 [cache-isolation.yaml](configs/suites/managed/cache-isolation.yaml)：`cache-isolation-all` 包含13个不重复的 Group（含两个原始配置对照），也可选择 `cache-isolation-writeback`（7组）或 `cache-isolation-remote`（6组）。用于按需诊断及修复回归，关闭缓存后的 PASS 不替代原始配置的验收结果；重复验证通过再次运行同一 Suite 完成。示例：`./bin/dingofs-test-runner run --config configs/suites/managed/cache-isolation.yaml --environment configs/environments/40-dingostore.yaml --suite cache-isolation-all`。历史现场配置和报告继续保留在 `docs/40-acceptance-ledger-20261116/`。

当前统一使用 **Case（测试用例）→ Group（测试配置组）→ Suite（测试套件）**。运行配置只接受 `version: 3`；选择配置时必须显式指定 `--group` 或 `--suite`，两者互斥。旧运行格式及 `--scenario` 已移除，历史验收记录中的旧命令仅用于对照。

run 和在线 plan 现在要求稳定的 environment.id 与共享锁目录；同一环境的 CI/手动任务互斥，默认等待 10 分钟。仓库环境配置已设置 ID，运行前需设置 DINGOFS_ENV_LOCK_DIR。迁移、占用查询和异常恢复见[环境锁使用说明](docs/environment-lock.md)。

```bash
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks # 所有控制端共用、支持跨主机 flock 的目录
/usr/local/go/bin/go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./bin/dingofs-test-runner cases list
./bin/dingofs-test-runner cases show data.overwrite_visibility
./bin/dingofs-test-runner plan --config configs/suites/managed/cross-client-consistency.yaml --environment configs/environments/40-dingostore.yaml --group writer-reader-baseline --describe
./bin/dingofs-test-runner run --config configs/suites/managed/cross-client-consistency.yaml --environment configs/environments/40-dingostore.yaml --group writer-reader-baseline
./bin/dingofs-test-runner run --config configs/suites/managed/cross-client-consistency.yaml --environment configs/environments/40-dingostore.yaml --suite cross-client-regular-all
```

`plan` 会探测配置所指环境；`run` 执行测试。Managed 运行需要执行主机上实际存在的客户端程序、工作目录及可用集群；Attached 使用已有挂载。首次使用建议阅读[当前配置与执行说明](docs/environment-yaml-configuration.md)。推荐的资源配置分工和两组并行试点见[资源配置与并发](docs/resource-concurrency.md)。普通 `go test ./...` 验证框架自身，默认不连接集群。`docs/` 的历史 Go 片段通过独立模块边界排除在当前构建之外，原始证据不改写。

组内展开的用例统一保留在报告中；缺少环境能力或客户端角色的项目自动 SKIP，适用项仍为必测项；报告 schema 为 2，记录 `selected_group`、`case_name` 和 `case_definition_*`。仅完整成功执行所选 Suite 才设置 `suite_complete=true`，单组成功通过退出码及用例结果判断。


## 查找测试用例

- 想知道有哪些用例：查看[按分类排列的用例目录](docs/generated/case-catalog.md)，或运行 `./bin/dingofs-test-runner cases list`。
- 想看某个用例的用途、步骤和检查项：运行 `./bin/dingofs-test-runner cases show <用例 ID>`；详细设计与判定见[用例说明](internal/cases/README.md)。
- 想修改用例：YAML 定义位于 [`internal/cases/definitions/`](internal/cases/definitions/)，Go 实现和对应单元测试位于 [`internal/cases/`](internal/cases/)。 `parameters` 驱动实际执行和预期校验，修改定义后需重新构建；参数规则见[用例说明](internal/cases/README.md)。

当前提供已有挂载点自测、最小 Managed 客户端生命周期、组内场景复用、独立数据校验和 JSON/JUnit 报告。
现有场景包括 smoke、单客户端 overwrite、双客户端覆盖写、fsync 后保持写端 FD 打开的可见性、重挂载持久性与追加可见性、截断重写后追加、删除后同路径重建、unlink 后已打开 FD 继续读取、截断缩小与扩展零填充可见性、双客户端 rename 元数据可见性、改名后旧路径重建、负目录项预热后的 rename 发布、批量创建改名删除后的目录集合一致性、大目录分页遍历、目录树改名与子路径可见性，以及单客户端和双客户端的远程缓存读取路径；其中双端共用远程缓存组的覆盖写场景分别测量旧版与新版路径。已加入 Managed 客户端重挂载持久性场景；服务端故障恢复验证尚未实现。

- [当前使用说明](docs/environment-yaml-configuration.md)
- [用例设计、步骤与判定](internal/cases/README.md)
- [用例 YAML 目录](docs/generated/case-catalog.md)
- [老项目一致性场景覆盖清单](docs/legacy-consistency-coverage.md)
- [环境相关 YAML 字段](docs/environment-yaml-configuration.md)
- [历史实施记录与验证边界](docs/p01-p04-progress.md)
- [16-tikv 双客户端覆盖写验证结果](docs/16-tikv-overwrite-visibility.md)
- [16 集群跨节点覆盖写验证结果](docs/16-tikv-cross-node-validation.md)
- [16 集群 Attached Suite 迁移与运行方式](docs/16-suite-migration.md)
- [40 集群 Managed Profile 验收结果](docs/40-managed-profile-validation.md)
- [40 集群 P0 打开 FD 与大目录分页验收](docs/40-p0-scenarios-20261110-validation.md)
- [40 集群 fdatasync 打开 FD 崩溃恢复验收](docs/40-fdatasync-open-crash-20261110-validation.md)
- [场景补充优先级与 P1 套件](docs/scenario-priority-20261110.md)
- [40 集群 P1 稀疏写、双客户端定位写与并发目录变更验收](docs/40-p1-scenarios-20261110-validation.md)
- [40 集群 P2 缓存矩阵验收](docs/40-p2-cache-matrix-20261110-validation.md)
- [17/18 节点 P2 跨主机验收](docs/16-cross-node-file-operations-20261110-validation.md)
- [历史远程缓存读取路径验证（旧配置）](docs/p06-cache-path-usage.md)
- [40 集群远程缓存读取路径验收](docs/40-remote-cache-validation.md)
- [40 集群缓存组声明与预检验收](docs/40-cache-group-declaration-validation.md)
- [40 集群统一 YAML 验收](docs/40-unified-matrix-validation.md)
- [40 集群双客户端远程缓存可见性验收](docs/40-managed-cache-visibility-validation.md)
- [40 集群双端共用远程缓存组覆盖写验收](docs/40-shared-remote-cache-overwrite-validation.md)
- [40 集群首批数据与元数据一致性扩展](docs/40-first-consistency-expansion-validation.md)
- [40 集群跨客户端扩展零填充验证](docs/40-truncate-extend-zero-fill-validation.md)
- [40 集群读端元数据缓存隔离验证](docs/40-metadata-cache-isolation-validation.md)
- [40 集群删除后同路径重建可见性验收](docs/40-unlink-recreate-visibility-validation.md)
- [40 集群负目录项改名发布验收](docs/40-negative-dentry-publish-validation.md)
- [40 集群删除可见性缓存参数隔离](docs/40-negative-dentry-isolation-validation.md)
- [40 集群改名后旧路径重建验收](docs/40-rename-recreate-validation.md)
- [40 集群批量目录集合一致性验收](docs/40-batch-namespace-validation.md)
- [40 集群目录树改名与子路径可见性验收](docs/40-directory-tree-rename-validation.md)
- [40 集群追加写入可见性验收](docs/40-append-visibility-validation.md)
- [40 集群截断重写后追加可见性验收](docs/40-truncate-append-visibility-validation.md)
- [40 集群历史单文件配置](configs/.legacy/40-dingostore.yaml)
- [环境入口与迁移说明](configs/environments/README.md)
- [40 集群共享环境配置](configs/environments/40-dingostore.yaml)
- [40 集群 Suite 迁移与运行方式](docs/40-suite-migration.md)
- [40 集群单客户端配置矩阵](configs/suites/managed/single-client-cache-modes.yaml)
- [40 集群双客户端配置与重挂载场景](configs/suites/managed/cross-client-consistency.yaml)
- [40 集群缓存模式配置覆盖](docs/40-cache-mode-config-coverage.md)
- [40 集群缓存模式对象存储观测](docs/40-cache-mode-object-metrics-validation.md)
- [40 集群无缓存模式路径验证](docs/40-cache-mode-no-cache-validation.md)
- [40 集群 remote-only fill=false writeback 路径验证](docs/40-cache-mode-remote-only-fill-false-writeback-validation.md)
- [40 集群 remote-only fill=true writeback 路径验证](docs/40-cache-mode-remote-only-fill-true-writeback-validation.md)
- [历史设计方案（2026-09-22）](dingofs-test-design.md)
- [示例目录与场景选择](examples/README.md)
- [专项试验目录](experiments/README.md)
- [小范围 Group 并发试验与记录](experiments/group-parallel-pilot/README.md)
- [本机 Attached 开发自测示例](examples/local-attached.yaml)
- [本机 Managed 动态挂载示例](examples/local-managed.yaml)
- [本机双客户端 Attached 示例](examples/writer-reader-attached.yaml)

普通测试不连接集群，真实环境必须显式配置。

已有开发挂载可直接使用 `examples/local-attached.yaml`：将 `groups.developer.clients.client.mount` 改为实际挂载根目录，然后执行：

```bash
./bin/dingofs-test-runner validate --config examples/local-attached.yaml
./bin/dingofs-test-runner run --config examples/local-attached.yaml --group developer
```

该示例运行 `fs.smoke` 和 `data.overwrite`，会创建并清理本次测试数据，复用已有客户端，不负责挂载或卸载。执行用户须有测试目录写权限；这两个基础用例无需配置 MDS 地址、客户端程序或 Profile。`validate` 仅离线检查配置，不证明挂载可用。个人路径也可保存到仓库外环境文件，通过 `--environment` 传入，见[本机 Attached 配置](docs/environment-yaml-configuration.md#本机-attached-开发自测)。

历史文档阅读说明：根目录中的早期设计与实施方案、P01–P04/P06 阶段说明、既有验收记录、旧计划及 `docs/generated/scenario-catalog.md` 保留当时的术语、配置和命令，不能直接作为当前操作指南。当前接口与运行方式以[配置与执行说明](docs/environment-yaml-configuration.md)、[用例说明](internal/cases/README.md)和[用例目录](docs/generated/case-catalog.md)为准；历史记录中出现旧名称不表示程序仍提供兼容入口。

多客户端组默认按发布后 10 秒边界的观察判定最终一致性。16 集群的截断重写回归分别覆盖静默和持续读取，旧 CTO 入口沿用同一判定。[一致性契约与报告解读](docs/environment-yaml-configuration.md#一致性契约)

```bash
go build -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
./bin/dingofs-test-runner cases validate
./bin/dingofs-test-runner plan --config configs/suites/managed/strict-close-to-open.yaml --environment configs/environments/40-dingostore.yaml --suite strict-cto-all --describe
./bin/dingofs-test-runner run --config configs/suites/managed/strict-close-to-open.yaml --environment configs/environments/40-dingostore.yaml --suite strict-cto-all
```

真实运行前按环境配置设置客户端路径、工作目录和端口。strict-cto-all 在四种缓存配置下各执行六项用例，共 24 个实例，依据发布后 10 秒边界的观察判定。

正式崩溃恢复用例 `data.fsync_crash_recovery` 使用独立套件 [managed/crash-boundaries.yaml](configs/suites/managed/crash-boundaries.yaml)，四种缓存配置各执行1例。先准备所有权标记，再将16MiB文件fsync关闭；通过pidfd仅SIGKILL本组writer，确认退出后复用原writer缓存重启，并由全新 reader 在恢复后的 10 秒边界检查摘要、长度、EOF、大小及 mtime。用例独占生命周期；进程、挂载或清理状态不明时隔离该组。需要支持pidfd的Linux amd64/arm64；不会回退到裸PID发送信号。

```bash
./bin/dingofs-test-runner plan --config configs/suites/managed/crash-boundaries.yaml --environment configs/environments/40-dingostore.yaml --suite crash-recovery-all --describe
./bin/dingofs-test-runner run --config configs/suites/managed/crash-boundaries.yaml --environment configs/environments/40-dingostore.yaml --suite crash-recovery-all
```

该套件会终止其自行创建的专用writer客户端，只支持Managed环境。JSON的 `remount.crash` 记录故障目标、退出确认、原缓存设备/inode及各阶段耗时（纳秒）；`started_at` 是包含意图日志在内的故障调用起点，不表示精确内核信号时刻。旧helper通过自有子进程句柄终止，不访问失效FUSE；故障确认失败时也只终止helper，保留客户端与数据并隔离。writeback恢复后等待stage指标连续清零；没有故障前非零stage证据时，不声称验证了待上传块重放。内容错误立即FAIL并保留数据，回收所有权只在fresh reader验证成功后获取。仅close和未关闭FD的诊断结果不计入该用例PASS。本次框架接入尚未现场验收。

## 组内用例并发

在套件 YAML 的 `run` 中设置 `jobs`，控制一个已准备配置组内同时运行的用例数：

```yaml
run:
  jobs: 2
  group_jobs: 1
```

`jobs` 省略时为 1，可设为 1–4；`group_jobs` 默认 1、可设为 1–4，独立客户端槽位上的 Group 可以并行，共享资源的 Group 自动排队。建议先使用 `group_jobs: 2`、`jobs: 1`，详见 [Group 并行与资源槽位](docs/group-parallel-execution.md)。同组内连续的 `Parallel` 用例可按 `jobs` 并行执行。`RunAlone` 用例独占该组的执行时段，包括缓存指标观测、重挂载和未审核场景。按用例 ID 和定义版本查阅[并发策略表](internal/runner/concurrency_policy.go)及 [cluster40 审核清单](docs/cluster40-case-concurrency-audit.md)。每个并行用例使用独立实例目录和 helper。`jobs` 用于缩短回归时间，不表示用例已经验证同一文件上的并发正确性。

新增重挂载或恢复用例时，须在 Runner 策略表中按用例 ID 和定义版本登记为 `RunAlone / ClientLifecycle`，并验证其为双客户端用例。该登记同时决定重挂载执行路径；定义版本变化后调度策略会回退到独占，已知重挂载用例仍使用重挂载执行路径。建议在 Suite 中将这类用例放入独立 Group，以便单独准备和关闭客户端。

JSON 报告按配置顺序列出用例，并记录每项的 `queue_duration`、`run_duration` 、`concurrency_mode` 和 `isolation_reason`，以及每组的 `Jobs`、`PeakJobs`、`wall_duration`。时长值以纳秒表示。用例出错或 helper 清理失败时，Runner 停止派发新用例、等待在运行用例结束并隔离该组；普通断言失败仍继续后续用例。

查看负目录项发布用例设计：`dingofs-test-runner cases show meta.negative_dentry_rename_publish`。
运行前修改双客户端 Attached 示例中 `environment.clients.instances.client1/client2` 的挂载路径，使其指向同一文件系统的两个独立客户端，再执行 `dingofs-test-runner run --config examples/writer-reader-attached.yaml --group writer-reader-visibility`，验证覆盖写可见性和负目录项改名发布。默认占位路径不存在时预检会 BLOCKED；示例不改变客户端缓存参数。

## 未 fsync 写入的崩溃诊断

`data.close_only_crash_diagnostic` 和 `data.open_unsynced_crash_diagnostic` 分别在普通close后、写FD仍打开时SIGKILL专用writer。payload不执行fsync；所有权marker在payload之前fsync关闭。后者使用已有write协议且所有帧 `Final=false`，writer退出确认后才终止旧helper。恢复复用writer缓存并启用fresh reader，仅记录一次摘要读取及随后的metadata/EOF，不做收敛重试。

[managed/crash-boundaries.yaml](configs/suites/managed/crash-boundaries.yaml) 使用统一version 3配置，提供 `crash-diagnostics-all`（四模式×两边界，共8实例）和 `crash-boundaries-all`（再加四个严格fsync实例，共12实例）。每个实例独立 Managed 组和挂载，串行复用环境实例端口；同一文件中的 `crash-recovery-all` 提供4例严格恢复验收。

```bash
./bin/dingofs-test-runner run --config configs/suites/managed/crash-boundaries.yaml --environment configs/environments/40-dingostore.yaml --suite crash-diagnostics-all
./bin/dingofs-test-runner run --config configs/suites/managed/crash-boundaries.yaml --environment configs/environments/40-dingostore.yaml --suite crash-boundaries-all
```

完成的诊断记 `OBSERVED`，完整/部分/空/缺失/读取错误等只表示本次观测，不声明持久性。`diagnostic` 保存独立预期、实际摘要/长度/errno和metadata/EOF，`diagnostics` 单独汇总；协议、身份、故障或清理错误保留ERROR/INCONCLUSIVE。存在OBSERVED时退出码3且 `suite_complete=false`，JUnit明确标注诊断并保持非绿色，不能统计为fsync持久性PASS。诊断实例从不Reclaim；`retain_namespace` 表示保留策略，payload仍可能缺失。实际FUSE/集群尚未验收。

## Attached 与 Managed 共用用例集合

用例在 Go 注册项中声明所需客户端数量、独立挂载及同文件系统关系，以及 `client.remount`、`client.crash`、`cache.observe` 等能力；Group 直接选择 `client1/client2/client3`。YAML 不再重复声明角色或固定能力要求，`cases show` 仍展示完整执行要求。Managed 提供这些能力；Attached 使用已有挂载，不提供客户端生命周期控制和框架管理的缓存观测。Runner 根据模式与客户端身份匹配，plan 显示 SKIP 及缺失项，run 保存 `environment_mode`、`missing_capabilities` 和 `skip_reason`。未知或重复能力声明会被拒绝。

同一 case_sets/Suite 的选择集合可以在两种环境下复用；环境中的挂载路径、客户端 Profile 等配置仍需按模式提供。整组都不适用时不探测挂载、不启动 Helper、不准备客户端。适用用例的非法 Profile、契约冲突及环境故障仍报错，不转为 SKIP。

适用项全部通过且无运行错误时退出码为 0；有任何跳过时 `suite_complete=false`。全部跳过退出码为 3。JUnit 将能力跳过记录为 skipped，并包含原因；全部跳过还记录覆盖不足。发布验收如要求完整覆盖，应同时检查 `suite_complete`，不能只检查退出码。

## 跨主机客户端资源池

环境文件通过 `hosts` 和 `clients.instances` 定义跨机器客户端，Group 使用相同的 `client1/client2/client3` 名称直接选择实例，不再支持 `binding`、`writer/reader` 或 `client_slots`。Attached 实例提供已有挂载；Managed 实例描述框架要创建、停止和重挂载的远端专用客户端。同主机与跨主机要求由不同 environment 拓扑表达。

见[跨主机客户端拓扑说明](docs/client-topology.md)及[共享套件示例](examples/topology/suite.yaml)。远程 crash 取证及超过双端组的生命周期操作尚不支持，对应能力用例会 SKIP；普通启动和挂载错误仍为错误。

40 的正式配置直接声明客户端身份与 Profile，环境通过 `environment.clients.settings.runtime.ports.range: [12000, 12100]` 提供自动分配范围。每个 Group 创建独立客户端与工作目录；同一主机、同一用户的并发运行通过端口租约协调。16 的已有挂载按单客户端和跨节点拓扑分别登记。缓存池等共享资源仍受原有锁与独占规则约束。

套件组合、避免重复执行及旧入口迁移见[回归套件选择](docs/suite-selection.md)，配置覆盖见[自动覆盖清单](docs/generated/suite-coverage.md)。

Managed 文件系统可显式选择已有资源预检或按组动态创建；配置、失败保留与清理说明见 [文件系统生命周期](docs/filesystem-lifecycle.md)，CI 示例见 [ci-managed-filesystem.yaml](examples/ci-managed-filesystem.yaml)。

Managed 客户端现支持绑定动态创建的 isolated Cache 执行客户端与分布式缓存故障集成测试：每个 Group 一个用例，独占调度，先清理客户端再清理缓存。示例与当前范围见[客户端与分布式缓存集成测试](docs/client-cache-integration.md)。

资源来源、生命周期范围与回收责任可查看 plan JSON 和运行报告中的资源使用策略，详见[资源使用策略说明](docs/resource-usage.md)。

Managed 客户端可通过显式端口范围按 Group 分配独立端口与工作目录，见[动态客户端端口](docs/client-runtime-ports.md)和[并发示例](examples/dynamic-client-ports/suite.yaml)。固定端口配置仍兼容。

### rsync 增量同步专项

在同一台测试机上准备同一 DingoFS 文件系统的两个独立挂载，并在两端选择同一个测试目录。需要 Python 3.9+、支持 xattr 的 `rsync`，以及支持用户 xattr 的本地临时目录。

```bash
python3 tools/rsync_incremental.py /mnt/writer/qa /mnt/reader/qa
```

专项在独立临时子目录中执行首次导入和增量同步，每轮发布后静默等待 10 秒，再由读端比对源目录清单。校验路径、文件 SHA-256、权限、秒级 mtime、软硬链接和用户 xattr。两轮分别输出 JSON 结果，差异通过退出状态及路径和字段报告。专项结束会清理自己的临时目录。

Go Runner 的 `rsync-regression` Suite 包含增量同步 `metadata.rsync_incremental` 和小文件数据集导入 `metadata.rsync_small_file_dataset`。后者在两层目录中导入 1024 个小文件，验证跨客户端目录遍历、文件内容和元数据。使用同机双客户端配置可运行该 Suite，Runner 按 Case 生命周期清理测试数据。

```bash
./bin/dingofs-test-runner run \
  --environment configs/environments/40-dingostore-same-host.yaml \
  --config configs/suites/managed/rsync-regression.yaml \
  --suite rsync-regression
```

### tar 备份恢复专项

`tar-regression` Suite 将本地测试目录打包并恢复到写端 DingoFS 挂载，读端在发布 10 秒后比对恢复内容和元数据。执行节点需要 Python 3.9+，写端需要支持 xattr 的 GNU tar。

```bash
./bin/dingofs-test-runner run \
  --environment configs/environments/40-dingostore-same-host.yaml \
  --config configs/suites/managed/tar-regression.yaml \
  --suite tar-regression
```
