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
- `internal/runner/testdata/resource-concurrency/environment.yaml`：动态客户端端口池和独立缓存池测试输入，不是用户环境模板。

这些文件用于 Runner 自动化测试和历史试点复核。用户并发入口使用 `configs/runs/regular.yaml`；动态客户端配置参考 `examples/dynamic-client-ports/`。

```bash
./bin/dingofs-test-runner validate --config internal/runner/testdata/resource-concurrency/clients.yaml --environment internal/runner/testdata/resource-concurrency/environment.yaml
./bin/dingofs-test-runner validate --config internal/runner/testdata/resource-concurrency/cache.yaml --environment internal/runner/testdata/resource-concurrency/environment.yaml
```

试点为 `group_jobs: 2`、`jobs: 1`，正式环境默认并发不变。共享固定客户端、缓存成员、固定工作根目录或端口仍互斥。联合测试、容量和严格时序用例仍按原有政策执行；本次没有放开它们的保护。

## 串并行配对验收

在资源所在机器运行 [run_resource_concurrency.py](../tools/run_resource_concurrency.py)，需要 Python 3 和 PyYAML。这个窄范围验收入口只接受无外部导入、无 SSH 主机、无升级适配器、同名客户端实例配置，不替代通用 CLI。支持两个试点文件，分别运行并比较。

```bash
export DINGOFS_ENV_LOCK_DIR=/absolute/shared-lock-directory
python3 tools/run_resource_concurrency.py \
  --binary /absolute/dingofs-test-runner \
  --config internal/runner/testdata/resource-concurrency/clients.yaml \
  --environment /absolute/pilot-environment.yaml \
  --output /absolute/new-client-comparison

python3 tools/run_resource_concurrency.py \
  --binary /absolute/dingofs-test-runner \
  --config internal/runner/testdata/resource-concurrency/cache.yaml \
  --environment /absolute/pilot-environment.yaml \
  --output /absolute/new-cache-comparison
```

默认三轮，每轮分别跑一次串行和两组并行，轮次交替执行顺序。输出目录必须不存在。工具先使用原始 YAML 做离线校验，防止复制/规范化掩盖重复字段；保存程序、输入和依赖程序/基础配置哈希。每次执行前运行在线 plan，环境锁占用时立即停止，不自动恢复锁。

每轮只改变 Group 并发数与报告输出位置。工具要求用例、必要断言、验证字节、Profile、seed、一致性和超时保持一致，所有 Case PASS、Group 清理完毕、环境可复用，并且并行报告确实观测到两个 Group。任何失败、SKIP、覆盖变化或残留都会阻止宣称提速。

`summary.json` 保存各次报告位置、完整命令耗时、并发峰值及排队/Group 耗时之和。并发时各 Group 耗时有重叠，不能将它们相加当总耗时。退出码 0 表示完成配对且总耗时中位数下降，1 表示配对完成但中位数未下降，2 表示验收被阻断，130 表示 SIGINT 取消，143 表示 SIGTERM 取消（均等待测试进程清理后退出）。中位数下降不代表已验证所有套件；还需检查波动、主机内存与 I/O，收益不稳定时继续对照。

工具不清理借用缓存，也不通过延长超时或减少断言获得通过。首次现场结果与推广边界见[验证记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/resource-concurrency-20261112-validation.md)。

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
