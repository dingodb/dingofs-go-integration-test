# 40 集群全量回归

从仓库根目录使用 [full.yaml](../configs/runs/full.yaml)。控制机按清单顺序调度套件，套件内部沿用自己的 `jobs`、`group_jobs`、端口分配、缓存资源租约和客户端生命周期。已完成的套件不持有环境锁。调度器在每次进入套件前重新检查环境状态。

需要单独验收可断言任务时使用 [release.yaml](../configs/runs/release.yaml)。[发布必测与证据审计](regression-quality.md)说明清单范围、证据要求和复测方式。

## 先查看范围

```bash
runner=./bin/dingofs-test-runner
full=configs/runs/full.yaml
env40=configs/environments/40-dingofs.yaml
"$runner" validate --run-file "$full" --environment "$env40"
"$runner" plan --run-file "$full" --environment "$env40" --summary
```

以上检查离线进行，不需要锁目录。去掉 `--summary` 可获得 JSON。预检会展开套件和配置，检查全部登记用例是否都在清单内、路由是否属于同一环境，以及节点能否收到不含凭据的配置。实时 SSH 连通性、挂载、工具、端口和缓存资源由实际执行时的预检确认。

当前选中 **240 个测试用例、390 个测试场景**。382 个断言场景包含 7 个能力受限场景，另有 8 个诊断场景。8 个场景各有两个执行来源，共 398 个计划执行项。发布必测保留 375 个场景、383 个执行项。[核对重复来源](scenario-analysis.md)

### 一致性检查

全量和发布必测都包含以下 31 项。

- [CTO 矩阵](../configs/suites/consistency/cto-matrix.yaml)复用 7 个用例，覆盖同挂载、跨挂载各自的无缓存和默认缓存配置，共 28 项。清单仅为这一批设置 `cto_mode: auto`。同挂载、无缓存和首次创建立即校验。跨挂载更新已预热的缓存文件时，按读端参数等待后首次读回，当前默认值对应 11 秒。详见[判断时机](environment-yaml-configuration.md#复用同一套用例按配置判断)。
- [缓存过期专项](../configs/suites/consistency/cache-expiry.yaml)在同机独立挂载上执行 3 项，分别按 Inode TTL、Dentry TTL 加 1 秒和 Chunk 启动新鲜期加 1 秒检查。

独立执行 CTO 矩阵默认使用 `strict_cto`。原四档双端配置的 24 项严格更新检查移至[缓存补测](../configs/runs/cache/README.md)，可用[严格专项](../configs/suites/consistency/close-to-open.yaml)单独运行。`cache-consistency` 已覆盖 `cache-smoke` 的 12 项，全量不再重复调度这批冒烟。

| 路由 | 执行位置和场景 |
| --- | --- |
| main | 控制机经 SSH 管理 40、41、42，执行普通跨端、共享和临时缓存、缓存成员等用例 |
| same-host | 控制机管理 node40 上的缓存过期专项、双端子目录和目录统计等场景 |
| local-clients | node40 本机运行故障恢复和未同步写诊断，管理本机启动的客户端进程 |
| local-disk | node40 本机启动专用缓存成员，验证 10% 和 5% 磁盘水位 |

四条路由使用同一份 `--environment`。同机路由通过 `use_main: true` 使用公共资源，套件选择同机部署。节点路由通过环境中的 `worker_bindings` 解析 `client-control` 和 `disk-control`，再按资源白名单投影配置。表中节点名对应 40 环境。单独预检可使用[客户端诊断](../configs/runs/fault/diagnostics.yaml)或[磁盘水位](../configs/runs/cache/capacity.yaml)。旧版显式环境路由仍可读取。

## 执行与权限

先按[环境安装说明](../configs/environments/README.md)确认测试文件系统、已有缓存组、专用缓存池、客户端配置、SSH 主机密钥和程序。所有控制机通过同一固定节点协调任务。

**磁盘水位测试会在 node40 使用非交互 sudo 创建、格式化和挂载专用 loop 设备。** 运行全量清单前请确认测试机允许操作这些夹具。单套件、各版本 Run 文件和续跑均要求本次显式授予 `--allow-disk-fixture`。单套件和 v1、v2 在准备资源前检查。v3 在调度对应批次前检查，未授权时标记该批次为 `BLOCKED`。

```bash
"$runner" run --run-file "$full" --environment "$env40" \
  --allow-process-fault --allow-filesystem-control --allow-disk-fixture
```

- 不传故障授权时，25 个故障任务显示 `BLOCKED`。不传管理授权时，3 个目录统计任务显示 `BLOCKED`。不传磁盘授权时，2 个水位任务显示 `BLOCKED`。三个授权都不传时有 363 项具备调度条件。
- 当前工具无法按用例要求提供字节级配额、预热完成计数和单条回收站恢复。相关 7 项直接报告 `BLOCKED`，不创建客户端。带齐授权最多有 393 项进入执行流程。
- 断言失败不会停止后续独立任务。[已知问题](../configs/ci/cluster40-known-issues.yaml)按用例、配置、步骤、检查项或最终观测匹配。覆盖写重开旧版本和改名后旧路径可见单列，仍为 `FAIL`。tar 时间戳异常按新失败处理。
- 仅在任务尚未开始执行步骤且资源安全释放时，自动重试临时 SSH、端口分配、客户端或缓存初始化异常。清单默认重试一次，可设为 0 至 2 次。部署节点程序失败且尚未下发任务时也允许有限重试。执行中超时、断言失败或清理不明不会自动重试。

## 中断与续跑

启动时终端打印 `regression_id`，使用该 32 位 ID 续跑。子报告中的单次 Run ID 用于查证据。

```bash
"$runner" resume --run-id "$regression_id" \
  --allow-process-fault --allow-filesystem-control --allow-disk-fixture
```

续跑需要相同的工作目录、二进制、清单、套件、配置、环境文件和锁目录。修改输入后请新开一轮。授权只对本次命令有效。默认补测未启动、阻塞、中断、超时、证据不足和执行异常的任务。跳过已通过、已观测和已有断言失败的任务。加 `--retry-failed` 可补测新的断言失败，报告保留原失败和最新结果。已知问题留待下轮全量测试。

每次调度前原子写入检查点。子报告已完成而调度器中断时，续跑先导入子报告。没有完整子报告时，按该次派发的未确认任务恢复，不能从某个文件操作步骤继续。已分配的资源槽位会按原选择复用，需要重新创建客户端会话。

节点本地套件同时使用固定协调节点上的环境锁和 node40 的 `/home/dingofs/dingofs-test/environment-locks`。节点证据留在报告所列的远端目录。失联、清理失败或锁状态未确认时暂停该环境，未派发任务列为阻塞。先核验控制机和节点的锁所有者、受管进程、挂载、端口、临时缓存组和磁盘夹具，按[环境锁恢复指南](environment-lock.md)处理。程序不会自动解锁，也不会清理其他任务的资源。

## 看报告

在项目根目录执行 `./bin/dingofs-test-runner-report --history output`，打开 `output/index.html`，从右上角选择全量回归 ID。按功能查找场景、追溯执行来源及查看失败步骤、缓存路径和生命周期的方法见[交互报告中心](reporting.md#交互报告中心)。

打开 `output/regressions/<regression_id>/report.html`。同目录的 `report.json` 供 CI 读取，`state.json` 用于恢复。不要把检查点或节点工作目录对外发布。

- 首页按本轮清单显示[用例与场景](reporting.md#测试用例与测试场景)。`scenario_summary.items[].indices` 是指向 `tasks` 的零起始下标，可回查每个来源的套件、批次、配置名和判定。
- `task_counts` 保留断言失败，`latest_task_counts` 反映补测时新出现的阻塞或错误。按用例汇总时，任一组合失败都会保留该失败。
- 执行覆盖按真实启动过的步骤统计。首次执行和补测耗时分别累计，不计两次命令间的停顿。并发峰值、挂载、卸载和清理状态来自子报告。
- 退出码按优先级为取消 130，基础设施异常、清理未确认或阻塞 2，断言失败 1，只有观测或证据不足等未完成情况 3，全部通过 0。因此当前全量清单含 7 个已知能力缺口，不能得到全绿结论。
- 版本 3 的 `run` 默认保留子报告，`plan` 始终离线。原版本 1、2 的日常回归和多环境执行方式不变。
