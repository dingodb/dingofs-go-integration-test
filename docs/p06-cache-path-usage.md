# 远程缓存读取路径验证

本页保留版本 1 配置的历史运行方式；40 集群当前入口见[Suite 迁移说明](40-suite-migration.md)。

`cache.remote_read` 在独立 Managed 客户端上写入确定性数据、直接读预热、等待一秒静默期，再直接读并校验内容。场景读取该客户端挂载根目录的 `.stats`，用测量窗口前后的原始计数器增量计算命中率。结果在 `report.json` 的 `Cases[].cache_path` 中记录四次快照、增量、命中率与原因；内容校验保留在 `Checks` 中。

40 集群使用统一的 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml)。其中本地读取组保留 `v1` 客户端和空 `cache_group`；三个远程缓存组使用 `main` 客户端，借用现有 `client-gn-auto`，不更改缓存成员。配置另含数据与元数据一致性基线组，以及独立的读端元数据缓存参数对照组；省略 `--group` 会运行全部七个组。

`cache.remote_overwrite_visibility` 使用两个独立 Managed 客户端：写端发布 v1 和 v2，读端每次直接读并在 10 秒内检查完整内容；读到 v2 后等待静默，再直接读 v2，使用读端 `.stats` 的增量判断远程命中路径。读取旧版超过契约期限为 FAIL；路径证据不足为 INCONCLUSIVE。加入本次专属目录的只读 reader 可以直接读取 writer 创建的普通文件，不允许写入或读取目录外文件。

`cache.remote_shared_overwrite_visibility` 使用两个都加入 `client-gn-auto` 的独立 Managed 客户端。读端先直接读取 v1，并在静默后再次读取，取得 `cache_path_baseline`；写端覆盖为 v2，读端在 10 秒内读到完整新版后，再测量 `cache_path`。两次路径证据均需远程字节与命中增加，且 miss、本地加载为零。新用例和旧项目双端共享组场景的行为更接近，当前数据量仍为 64 KiB。

一次真实运行的指标增量与清理记录见[40 集群验收](40-remote-cache-validation.md)。
加入缓存组声明与运行前成员核验后的结果见[缓存组预检验收](40-cache-group-declaration-validation.md)。
三个测试组合并到同一 YAML 后的完整运行结果见[统一配置验收](40-unified-matrix-validation.md)。
增加双客户端组后的七项完整运行结果见[40 集群双客户端缓存验收](40-managed-cache-visibility-validation.md)。
双端共用缓存组的单组与统一矩阵结果见[共享缓存组覆盖写验收](40-shared-remote-cache-overwrite-validation.md)。

在 40 节点以 `dingofs` 用户使用与当前代码一致的 `dingofs-test` 可执行文件：

```bash
dingofs-test-runner plan --config configs/.legacy/40-dingostore.yaml --group remote-cache-read
dingofs-test-runner run --config configs/.legacy/40-dingostore.yaml --group remote-cache-read
dingofs-test-runner plan --config configs/.legacy/40-dingostore.yaml --group remote-cache-visibility
dingofs-test-runner run --config configs/.legacy/40-dingostore.yaml --group remote-cache-visibility
dingofs-test-runner plan --config configs/.legacy/40-dingostore.yaml --group remote-cache-shared-overwrite
dingofs-test-runner run --config configs/.legacy/40-dingostore.yaml --group remote-cache-shared-overwrite
```

客户端必须支持 `cache_store=none`、`enable_cache=false`、`enable_stage=true`、`fill_group_cache=true`，并暴露四个缓存计数器。`plan` 核查客户端模板和声明的缓存组成员；`run` 在启动客户端前再次查询成员，运行时还会核查 `.stats`。控制端和 helper 的协议版本必须同为 6。当前示例指定 40 节点的 `main` 客户端二进制，2026-09-24 只读检查证实其模板有上述参数，现有挂载的 `.stats` 有所需指标且为 34,795 字节。缓存组声明格式见[环境 YAML 说明](environment-yaml-configuration.md)。

路径判定：测量窗口必须有远程范围读取字节及命中次数增加，远程 miss 与本地 cache load 增量必须均为零。`hit_rate_percent = Δhit / (Δhit + Δmiss) × 100`，以整段读操作为窗口，不使用最后一个采样行。有效的本地加载或 miss 记为 `FAIL`；缺少指标、计数器重置、静默期有背景流量、没有可归因远程读取或不支持直接读，记为 `INCONCLUSIVE`。数据内容不符单独记为 `FAIL`。退出码分别为 0、1、3。

这些结果证明专用客户端的读取经过远程缓存命中路径，并验证返回数据；双客户端场景还验证覆盖写后的新版内容。客户端指标没有对象存储 GET 总计数，不能据此断言缓存服务端从未回源。当前场景不验证跨节点并发、故障恢复或缓存淘汰。

## 16 TiKV Attached 观测

在环境的 `clients.instances` 中为执行缓存读取的客户端配置 `cache_metrics_port`。端口与该实例的主机绑定。预检通过 `/ClientStatService` 核对文件系统和挂载路径，再从 `/vars` 校验版本与缓存计数器。 然后从只读 `/flags` 读取生效配置，要求读端为 remote-only，且已绑定缓存组。读端启用本地缓存或运行时配置无法确认时，预检报告 BLOCKED，执行入口也会在运行用例前阻塞。用例执行期间仍通过挂载的 `.stats` 采样并判定缓存路径。

Attached Group 可以设置 `cache_metrics_servers`，填写缓存节点的 IP 和端口。runner 采集 `/vars/*disk_cache*` 作为辅助证据，记录采集失败。借用组如果另外声明为用例资源，仍按借用组规则检查成员健康。

```bash
./bin/dingofs-test-runner plan --config configs/experiments/16-tikv-remote-cache-observation.yaml --environment configs/environments/16-tikv.yaml --suite remote-cache-observation
./bin/dingofs-test-runner run --config configs/experiments/16-tikv-remote-cache-observation.yaml --environment configs/environments/16-tikv.yaml --suite remote-cache-observation
```
