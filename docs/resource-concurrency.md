# 资源配置与两组并行试点

项目同时覆盖文件系统回归和缓存服务专项。普通回归默认动态创建客户端，按需使用已部署的测试缓存；缓存成员、容量、故障恢复及联合测试使用测试专用缓存。已有普通挂载用于正式的跨节点和开发测试。

## 配置分工

| 配置 | 维护内容 |
| --- | --- |
| Environment | 主机、程序、端口、目录、已有挂载、常驻缓存、专用缓存池和同名客户端实例 |
| Profile | 客户端被测参数 |
| Group | 用例、client1/client2/client3、Profile、一致性；缓存专项另声明成员、初始状态和磁盘布局 |
| Suite | 选择运行的 Group |

普通执行者选择环境和 Suite，无需另选一套开发环境模式。常规 Managed Group 继承 `environment.mode: managed`；显式 `Group.mode` 仍优先。Attached/Managed 描述客户端生命周期，borrowed/isolated 描述缓存归属，二者不是四种平级运行模式。

常驻缓存通过 Profile 的 `cache_group_ref` 和环境 `remote_cache.bindings` 引用，不要求每组再声明 borrowed。缓存专项的成员、初始状态和容量参数仍显式配置，因为它们决定测试含义。Group 的 `clients` 与环境 `clients.instances` 使用相同的 client1/client2/client3 名称，不再配置绑定映射或候选槽位。缓存池仍按既定节点顺序绑定，不会自动从大池中寻找空闲子集。

`binding`、`client_slots` 和旧 client/writer/reader 键均被拒绝。正式 Managed 套件应配对 Managed 环境；目录名不替代配置校验。特殊拓扑的主机、挂载和程序在环境的同名实例中声明。固定共享实例串行；动态 Managed 客户端通过独立运行目录和端口租约支持跨 Group 并行。

## Runner 验证夹具

- `internal/runner/testdata/resource-concurrency/clients.yaml`：两个独立客户端 Group 的调度夹具。
- `internal/runner/testdata/resource-concurrency/cache.yaml`：两个不相交单成员池的调度夹具。
- [data-metadata.yaml](../internal/runner/testdata/resource-concurrency/data-metadata.yaml) 将双客户端可见性检查分成数据和元数据两组，每组 3 例，共需 4 个独立端口。
- `internal/runner/testdata/resource-concurrency/environment.yaml`：动态客户端端口池和独立缓存池测试输入，不是用户环境模板。

这些文件用于 Runner 自动化测试和历史试点复核。用户并发入口使用 `configs/runs/regular.yaml`；动态客户端配置参考 `examples/dynamic-client-ports/`。

```bash
./bin/dingofs-test-runner validate --config internal/runner/testdata/resource-concurrency/clients.yaml --environment internal/runner/testdata/resource-concurrency/environment.yaml
./bin/dingofs-test-runner validate --config internal/runner/testdata/resource-concurrency/cache.yaml --environment internal/runner/testdata/resource-concurrency/environment.yaml
```

试点为 `group_jobs: 2`、`jobs: 1`，正式环境默认并发不变。共享固定客户端、缓存成员、固定工作根目录或端口仍互斥。联合测试、容量和严格时序用例仍按原有政策执行；本次没有放开它们的保护。

## 串并行配对验收

三个夹具共用 [run_resource_concurrency.py](../tools/run_resource_concurrency.py)，需要 Python 3 和 PyYAML。工具只接受自包含的本地配置，不支持 SSH 主机或升级适配器。以下命令离线检查三轮串并行计划，验证选中的组和用例一致。`static_validation_only` 表示计划校验通过，未探测资源、启动客户端或测量性能。

```bash
fixtures=internal/runner/testdata/resource-concurrency
python3 tools/run_resource_concurrency.py --dry-run \
  --binary ./bin/dingofs-test-runner \
  --config "$fixtures/data-metadata.yaml" \
  --environment "$fixtures/environment.yaml" \
  --output "$(mktemp -d)/comparison"
```

实测时在资源所在机器使用已配置的专用环境。原双客户端试点的残留检查已合入 `--check-resources`，执行前后通过 `ss` 和 `/proc` 核对本机专用端口、挂载点和可见进程，发现占用即阻断并保存检查结果。该选项检查环境文件声明的所有池，只适用于本次试验独占的资源。缓存进程故障用例需要显式授权。

```bash
export DINGOFS_ENV_LOCK_DIR=/absolute/shared-lock-directory
python3 tools/run_resource_concurrency.py \
  --binary /absolute/dingofs-test-runner \
  --config internal/runner/testdata/resource-concurrency/clients.yaml \
  --environment /absolute/pilot-environment.yaml \
  --output /absolute/new-client-comparison --check-resources

python3 tools/run_resource_concurrency.py \
  --binary /absolute/dingofs-test-runner \
  --config internal/runner/testdata/resource-concurrency/cache.yaml \
  --environment /absolute/pilot-environment.yaml \
  --output /absolute/new-cache-comparison --check-resources --allow-process-fault
```

默认三轮，每轮分别跑一次串行和两组并行，轮次交替执行顺序。输出目录必须不存在。工具先使用原始 YAML 做离线校验，防止复制/规范化掩盖重复字段；保存程序、输入和依赖程序/基础配置哈希。每次执行前运行在线 plan，环境锁占用时立即停止，不自动恢复锁。

每轮只改变 Group 并发数与报告输出位置。工具要求用例、必要断言、验证字节、Profile、seed、一致性和超时保持一致，所有 Case PASS、Group 清理完毕、环境可复用，并且并行报告确实观测到两个 Group。任何失败、SKIP、覆盖变化或残留都会阻止宣称提速。

`summary.json` 保存各次报告位置、完整命令耗时、并发峰值及排队/Group 耗时之和。并发时各 Group 耗时有重叠，不能将它们相加当总耗时。退出码 0 表示完成配对且总耗时中位数下降，1 表示配对完成但中位数未下降，2 表示验收被阻断，130 表示 SIGINT 取消，143 表示 SIGTERM 取消（均等待测试进程清理后退出）。中位数下降不代表已验证所有套件；还需检查波动、主机内存与 I/O，收益不稳定时继续对照。

工具不清理借用缓存，也不通过延长超时或减少断言获得通过。首次现场结果与推广边界见[验证记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/resource-concurrency-20261112-validation.md)。

2026-11-09 的双客户端独立对照共 6 次运行，36 个用例实例通过。串行和并行中位耗时分别为 114.36 秒和 80.97 秒。这一结果只适用于该次独立对照。原始默认缓存试验有一轮未完整执行，无法据此判断提速幅度。两组原始记录都可从[报告历史归档](report-archiving.md)中的 `experiments` 批次查阅。

## 计划与运行证据

在线 plan 的 `group_resources` 列出每个 Group 的 `group_id` 和 `scheduling`（内部 `slot_id` 字段不代表用户可配置槽位）：

- `resource_claims`：客户端、端口、工作根目录、缓存池节点等互斥资源键。它是声明，不是已取得的租约；Attached 的真实挂载身份会在执行前补充核验。
- `exclusive_reasons`：`joint-cache`、`strict-close-to-open`、`missing-client-port:ROLE`、`unreviewed-case:ID` 等保守独占依据。

运行报告 `Groups[].scheduling` 保存实际资源和 `wait_reasons`，后者记录调度过程中遇到的原因，不表示各原因的独立耗时：

- `group_jobs`：当时已达到并发上限。
- `resource:KEY`：资源被其他 Group 占用。
- `exclusive-group:ID`：已有全局独占 Group 执行。
- `exclusive-request`：该 Group 需要全局独占，正在等待其他 Group 完成。
- `exclusive-barrier:ID`：等待先出现的独占任务，不能越过屏障。

对于未启动的 Group，没有实际分配资源，结合 plan 资源声明和报告错误判断原因。新增字段只解释原有调度，不改变资源争用、屏障、取消和隔离行为。

`Groups[].execution_start_offset` 与 `execution_end_offset` 是相对该 Run 调度起点的单调时间偏移（纳秒），覆盖实际回调准备至清理返回。`peak_group_jobs` 保留派发未回收峰值的原语义；验收工具另外根据区间正交集计算 `actual_peak_group_jobs`，拒绝仅派发计数达到 2 而实际串行的结果。

## 受控客户端的串并行验收

### 先看批次和生命周期

```bash
./bin/dingofs-test-runner plan --summary --strict-coverage \
  --config configs/suites/managed/client/consistency.yaml --suite integration \
  --environment configs/environments/40-dingostore.yaml
```

`--summary` 隐含 `--dry-run`，不访问集群，也不申请环境锁。使用 `--run-file configs/runs/regular.yaml` 可以查看整个日常回归。脚本仍用 `plan --dry-run` 获取 JSON。按 `group_id` 关联 `batch_plans`、`group_resources` 和 `Items` 就能查到每批的配置、资源互斥条件与单项策略。只有可执行的任务计入批次。需要步骤说明时使用 `--dry-run --describe`。

一份配置统一选择任务。同一批次内兼容的用例共享客户端，每项用例仍单独创建实例目录、文件句柄和检查记录。不同客户端参数、指定全新客户端的用例、临时缓存联合测试会产生独立批次。借用已有挂载时保留挂载。纯缓存批次按用例创建和回收缓存会话。

以 40 参考环境为例，`client/consistency.yaml` 的 `integration` 有 26 项任务、4 个双端批次，预计 8 次初始挂载。第一批 `dual.no-cache.stage-on` 有 23 项任务，共享一对客户端。20 项可以在 `jobs` 上限内并发。其余 3 项等同批其他任务完成后单独执行。

| 用例 | 单独执行的原因 | 对其他批次的影响 |
| --- | --- | --- |
| `meta.readdir_pagination_large_dir` 第 2 版 | 创建 5000 个文件、双端分页比对和抽样检查时独占本批客户端 | 允许与资源独立的受控批次并行。涉及远端缓存时，保留对缓存组和成员的互斥。借用客户端时仍全局独占 |
| `data.chunk_boundary_partial_overwrite` | 重挂两端后检查分片边界的内容 | 复用当前批次会话，后续用例使用重挂后的客户端身份 |
| `data.remount_persistence` | 重挂两端后检查持久性 | 同上 |

上述两个重挂用例成功执行时，实际挂载比初始估算多 4 次。首次准备和最终关闭各记一次。未评审的新版本仍采用保守独占策略。严格关闭重开、客户端故障和联合缓存的独占要求不变。正常的动态客户端可在不同子目录并行运行，清理异常后禁止后续批次继续使用受影响的工作根目录。

### 对比两次运行

`tools/run_managed_concurrency.py` 支持两个目标。默认的 `consistency` 只选双端一致性集成套件。`regular` 复用日常清单，在 40 参考环境中选中 75 项任务，另外核对 89 项静态排除。脚本在新输出目录的 `inputs/` 保存本次选中的套件和引用的 Profile 文件，两份清单引用相同的快照路径，防止编辑源文件影响第二轮。环境文件只在原路径读取，脚本核对文件摘要，不复制 SSH 凭据。两轮环境、用例、Profile、种子、超时和批内 `jobs=2` 保持一致，依次使用 `group_jobs=1` 和 `group_jobs=2`。

```bash
python3 tools/run_managed_concurrency.py --target regular --dry-run \
  --environment configs/environments/40-dingostore.yaml \
  --output output/managed-concurrency/regular-plan-$(date +%Y%m%d-%H%M%S)
```

现场执行时使用该集群实际共享的 `DINGOFS_ENV_LOCK_DIR`。脚本通过 Runner 分别获取两次环境锁，遇到占用立即退出。不会升级集群、清空已有远端缓存或授权故障注入。

```bash
python3 tools/run_managed_concurrency.py --target consistency \
  --environment configs/environments/40-dingostore.yaml \
  --output output/managed-concurrency/consistency-$(date +%Y%m%d-%H%M%S)
```

查看输出目录下的 `summary.json` 和各自的 `groups-1`、`groups-2` 目录。原始计划在 `plan.stdout`，进度在 `run.stderr`，详细报告在 `results/<RunID>/report.json`。

- `static_validation_only` 仅验证两份计划。
- `complete` 要求两轮全部通过，且输入、任务、断言、验证字节数、缓存路径证据和生命周期相符。脚本按实际执行区间验证并发峰值为 1 和 2，检查分页所在批次与其他批次有交叠，批内独占任务与其他用例没有交叠。执行区间包含准备和回收。单次配对的耗时变化只描述本次测量。
- `failed` 表示存在功能断言失败，退出码为 1。若首轮只有功能失败且回收安全，仍执行第二轮以定位差异。两轮相同的失败仍计为失败，不计算提速。
- `blocked` 表示配置、资源、运行错误或证据校验阻止了验收。先检查具体错误和环境锁状态。清理异常时不会自动进入下一轮。

`client_lifecycle` 是驱动记录的启动和回收证据。排查节点现场残留时还应核对资源日志、实际挂载、进程和端口。动态目录及端口在核对所属会话与端口范围后才从两轮配置对比中排除。
