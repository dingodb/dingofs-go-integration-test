# 客户端与分布式缓存集成测试

集成测试 Group 使用配置指定的客户端资源与专用 Cache pool，不引入 Case 级 slot 分配。环境锁仍覆盖整个任务。框架准备文件系统后创建缓存，确认初始成员在线，将实际组名注入客户端配置，再启动客户端执行测试。

## 当前边界

- managed 模式，一个 isolated 缓存资源，scope: group。
- 每个集成测试 Group 恰好一个 Case；多个故障组织成多个 Group，由 Suite 汇总。
- 集成测试 Group 独占任务调度，组内 jobs 固定为 1，不受更大的并发参数影响。
- 客户端 Profile 通过 cache_group_ref 引用该资源名。不能配置已有组名或借用共享缓存执行故障。
- 当前仅支持非 writeback 配置；暂不支持联合磁盘容量 fixture。
- 保留原有 attached/borrowed 路径，以及无客户端的 isolated scope: case 路径。

## 示例

正式测试定义在 `configs/ci/client-cache-integration.yaml`，环境模板在 `examples/joint-cache/environment.yaml`。修改环境占位值并准备程序、专用端口和目录；所有使用同一环境的控制端统一配置锁目录。

```bash
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks
./bin/dingofs-test-runner validate --config configs/ci/client-cache-integration.yaml --environment examples/joint-cache/environment.yaml
./bin/dingofs-test-runner plan --config configs/ci/client-cache-integration.yaml --environment examples/joint-cache/environment.yaml --group member-outage
./bin/dingofs-test-runner run --config configs/ci/client-cache-integration.yaml --environment examples/joint-cache/environment.yaml --group member-outage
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

双客户端故障 Group `member-outage-overwrite` 也在同一正式配置中，writer/reader 从环境的动态端口范围分配；将上述命令的 Group 改为 `member-outage-overwrite` 即可。

writer 和 reader 挂载同一文件系统，绑定同一动态缓存组；reader 首先读取 v1 预热旧内容。缓存成员离线后，writer 覆盖写并关闭 v2，reader 首次重开必须是 v2；成员恢复后再次读取仍须是 v2。整个用例只有三次 reader 完整读取，不重试陈旧结果，不调用 fsync，不证明缓存命中、回源或持久性。限定 close-to-open 和非 writeback；仍保持一个 Group 一个 Case、独占执行。

2026-11-11：该双客户端用例已在 40 集群连续两轮通过，每轮 13 项检查通过，资源正常回收、环境锁恢复 ready。详见[双客户端故障验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-dual-joint-cache-20261111-validation.md)，其中同时记录了当前工作区并行改动导致的全量回归限制。
