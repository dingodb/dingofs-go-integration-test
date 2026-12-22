# 客户端与分布式缓存集成测试

集成测试 Group 使用配置指定的客户端资源与专用 Cache pool，不引入 Case 级 slot 分配。环境锁仍覆盖整个任务。框架准备文件系统后创建缓存，确认初始成员在线，将实际组名注入客户端配置，再启动客户端执行测试。

## 当前边界

- managed 模式，一个 isolated 缓存资源，scope: group。
- 每个集成测试 Group 恰好一个 Case；多个故障组织成多个 Group，由 Suite 汇总。
- 集成测试 Group 独占任务调度，组内 jobs 固定为 1，不受更大的并发参数影响。
- 客户端 Profile 通过 cache_group_ref 引用该资源名。不能配置已有组名或借用共享缓存执行故障。
- 成员中断要求各端为纯远程缓存、开启 fill、关闭 writeback。普通联合读写另有写回诊断。暂不支持联合磁盘容量夹具。
- 保留原有 attached/borrowed 路径，以及无客户端的 isolated scope: case 路径。

## 独占缓存容量专项

`bounded-capacity` 仅选 [cache.joint_remote_capacity_cycle](../internal/cases/definitions/cache/joint_remote_capacity_cycle.yaml)。它通过临时成员的 `disk_layout.cache_size_mib: 2` 设置进程参数 `cache_size_mb=2`，运行时读取节点的 `dingofs_disk_cache_0_capacity` 确认实际生效。不使用特权磁盘夹具，不修改共享服务。该字段限定为本用例单成员、单客户端的独占组。若环境已覆盖该参数则拒绝运行。

用例把 72 份不同的 32 KiB 数据依次放进 2 MiB 节点，检查每份数据冷读回源和热读命中、压力后的实际占用，再逐个查找曾命中又重新回源的文件，验证下一读重新命中。逐次检查节点进程身份、命中、未命中、后端读取和错误增量。无需假定固定的淘汰顺序。容量只在填充前后取样，不能推断瞬时峰值。

```bash
./devtest run --target 40-dingofs-DingoStore --managed --case cache.joint_remote_capacity_cycle --keep-report
```

## 示例

正式测试定义在 `configs/ci/client-cache-integration.yaml`，环境模板在 `configs/environments/dedicated/local-fault.yaml`。修改环境占位值并准备程序、专用端口和目录；此旧版模板使用未登记的环境 ID，所有控制端需指定同一共享锁目录。使用已登记的 16-tikv 或 40-dingofs 时省略下方 export。

```bash
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks
./bin/dingofs-test-runner validate --config configs/ci/client-cache-integration.yaml --environment configs/environments/dedicated/local-fault.yaml
./bin/dingofs-test-runner plan --config configs/ci/client-cache-integration.yaml --environment configs/environments/dedicated/local-fault.yaml --suite recovery
./bin/dingofs-test-runner run --strict-coverage --allow-process-fault --config configs/ci/client-cache-integration.yaml --environment configs/environments/dedicated/local-fault.yaml --suite recovery
```

validate 仅做静态校验；plan 检查资源但不创建缓存和客户端，缓存名称以 PLAN-ONLY 标识；run 才创建实例。无需额外创建命令。示例采用已有文件系统，也可以在统一 `filesystem` 对象中选择 `mode: create`。

新用例 cache.member_outage_read 写入并读回确定性数据，停止 member1，等待离线并解锁，检查原文件内容，然后重启成员并再次读取。它证明该成员故障及恢复阶段的读取内容正确；不证明实际命中缓存、回源路径、内核缓存失效或写回持久性，也不覆盖写入过程中的故障。

## 清理与恢复

正常结束时先清理客户端，再清理缓存，最后按文件系统生命周期策略处理测试文件系统。客户端停止不确定时，缓存节点会停止，但缓存数据、成员元数据与所有权记录保留，不释放给下一次测试；环境进入待恢复状态。缓存清理失败也会隔离环境。

报告同时记录实际客户端配置中的缓存组名和 Case 的 cache_session。先依据客户端资源日志及缓存会话日志核查和恢复资源，再恢复环境锁；environment recover 本身不会清理集群资源。

本功能的自动测试使用模拟缓存控制器和真实辅助进程协议验证编排与文件读写，不等同于真实 DingoFS 集群故障验收。

## 验证记录

2026-11-11：全项目 go test -buildvcs=false ./... 通过；联合生命周期、配置、故障用例及辅助进程集成测试的竞态检查通过；相关包 go vet 通过。示例通过 CLI 静态校验，二进制已构建。随后已在 40 集群完成该单客户端用例的两轮真实验收，详见[40 集群验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-joint-cache-20261111-validation.md)。


## 双客户端故障覆盖写

两条成员中断用例可通过 [Managed 套件](../configs/suites/cache/fill-policy.yaml) 的 `fault` 或 [CI 套件](../configs/ci/client-cache-integration.yaml) 的 `recovery` 选择。单独复现可用 `--suite recovery --case cache.member_outage_overwrite_visibility`，省略整套验收参数 `--strict-coverage`。

写读端挂载同一文件系统，绑定同一个本次创建的临时缓存组。读端先读 v1，成员离线后写端覆盖为 v2 并关闭。读端在约定边界首次重开必须读到 v2，恢复后再读仍为 v2。正式配置使用 final-consistency 和 10 秒窗口。用例也支持 close-to-open。三次完整读取均不重试旧数据。该断言只覆盖内容正确性和可见性。

两条用例都在注入前登记恢复，失败或取消后由控制器用独立超时尝试重启。恢复无法确认时隔离该会话并保留日志。已有挂载和借用缓存组不能充当停机目标。

2026-11-11：该双客户端用例已在 40 集群连续两轮通过，每轮 13 项检查通过，资源正常回收、环境锁恢复 ready。详见[双客户端故障验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-dual-joint-cache-20261111-validation.md)，其中同时记录了当前工作区并行改动导致的全量回归限制。
