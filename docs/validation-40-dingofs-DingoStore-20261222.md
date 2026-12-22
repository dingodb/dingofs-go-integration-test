# 16 TiKV 与 40-dingofs-DingoStore 开发自测对比

2026-12-22，在同一台控制机上对两个清单分别执行 15 个模块、3 种模式的离线计划。线上验证使用 40 的工作节点。16 的上一轮实测见[16 TiKV 验证记录](validation-16-tikv-20261222.md)。

## 结论

三种模式可共用功能套件。按最后一次执行统计，6 次运行的 8 个场景均通过，Dev 首次就绪失败单列保留。40 上的三客户端及缓存场景可以利用其额外资源。Dev 仍连接 16 的 MDS，需要同时确认两个环境有可用资源。对比用例数时请区分同一用例的多个配置。

## 测试目标

- Attached 使用 node40 和 node41 的既有挂载 `/home/dingofs/mount_dingofs`，卷为 `dingofs-main-auto`，客户端开启共享缓存 `client-gn-auto`。
- Integration 使用 node40、node41、node42 的受控客户端，连接 `10.220.32.42:26900` 所在的 DingoStore 集群，使用同一个既有卷。
- Dev 使用 node40 部署本地构建产物，按清单连接 `10.220.32.16:6910`，在 16 的 TiKV 集群新建临时卷。此次提交的客户端与缓存二进制来自此前保存的 node16 main 版本，没有重新编译。Dev 结果不能代表 40 的 MDS 后端。

## 40-dingofs-DingoStore 实测

执行前先用相同选择参数做在线预检。表中链接指向控制机本地的执行报告。

| 模式 | 用例或模块 | 结果 | 证据 |
|---|---|---|---|
| Attached | `data.fsync_visibility` | PASS  ·  通过 1/1  ·  资源 RELEASED  ·  38.291s | [报告](../output/executions/2026-12-22/20261222-180125_cluster40_data.fsync_visibility_4572e60d19694c287fb54bdc99171f43/report.html) |
| Integration | `data.fsync_visibility` | PASS  ·  通过 2/2  ·  资源 RELEASED  ·  2m2.185s | [报告](../output/executions/2026-12-22/20261222-180217_cluster40_data.fsync_visibility_37137fc2f91209d3e6978a4f6b9d7f71/report.html) |
| Dev | `data.fsync_visibility 首轮就绪超时` | ERROR  ·  通过 0/1  ·  资源 QUARANTINED  ·  1m1.946s | [报告](../output/executions/2026-12-22/20261222-180436_cluster40_full_8099a5649a80bafe1a47be4e0aa180f6/report.html) |
| Dev | `data.fsync_visibility 复测` | PASS  ·  通过 1/1  ·  资源 RELEASED  ·  10m13.48s | [报告](../output/executions/2026-12-22/20261222-181828_cluster40_full_7a323e12f06bf8406c5d4f5fbb22d3ae/report.html) |
| Integration | `data.overlap_ranges` | PASS  ·  通过 1/1  ·  资源 RELEASED  ·  7m37.601s | [报告](../output/executions/2026-12-22/20261222-180659_cluster40_data.overlap_ranges_f9fb7731b4ffa17f4582f628388fdbe2/report.html) |
| Integration | `cache.remote_read` | PASS  ·  通过 2/2  ·  资源 RELEASED  ·  3m22.459s | [报告](../output/executions/2026-12-22/20261222-181450_cluster40_cache.remote_read_68a6477783eb3d6b71c025adf94a240d/report.html) |
| Dev | `cache.joint_remote_direct_read` | PASS  ·  通过 1/1  ·  资源 RELEASED  ·  2m32.546s | [报告](../output/executions/2026-12-22/20261222-182900_cluster40_distributed-cache_5b17dfcaf70a83e6654a13628453c498/report.html) |

## Dev 首轮异常与回收

第一次 Dev 运行在客户端就绪阶段超时，未执行写入断言。等待客户端退出时也超时，Runner 隔离了执行环境和建卷环境，期间两项 Integration 预检被锁阻止。node40 日志记录了一次连接开发 MDS 的心跳超时，后续 TCP 检查 9 个地址均可达，无法据此判断持续网络故障。

检查客户端进程已退出、测试挂载已卸载、没有待写回文件，按本次会话名、FS ID、创建时间及挂载列表核实临时卷 `10126` 后删除。MDS 已标记删除。按原始运行 ID `77c01c130da8937b8a1254afaa38dcc4` 分别恢复 cluster40 和 cluster16 锁并留下审计记录。未删除常驻卷、修改共享 MDS 或停止已有客户端。

新增 `dev.client.lifecycle`，让 Dev 单独配置就绪、卸载和退出时间。40 的配置由默认 15 / 2 / 10 秒改为 60 / 10 / 30 秒。未改变测试断言或一致性等待时间。实际加载测试确认使用执行环境的时间参数，16 继续使用原默认值。

Dev 复测中两个客户端从启动到就绪分别耗时约 34 秒和 35 秒，均超过原 15 秒。4 MiB 的 `data.fsync_visibility` 用例通过，整次执行耗时 10 分 13 秒，读端步骤约 7 分 49 秒。读端 S3 日志出现低吞吐告警。18:23 从 node40、node41、node42 请求同一 MinIO 健康检查地址，均返回 HTTP 200，单次耗时约 7.0、5.7、1.1 秒。该探测仅确认当时可达，不能代替数据读写，也不足以定位瓶颈归属。

## 三客户端及缓存验证

`data.overlap_ranges` 在 node40、node41、node42 上运行，通过两端并发写入及跨端重开校验。运行期间客户端日志出现过 `AWS_ERROR_HTTP_CHANNEL_THROUGHPUT_FAILURE`，最终断言通过。单次成功不能证明对象存储或网络长期稳定。此用例在 16 上缺少第三台主机，显式选择时仍然阻断。

`cache.remote_read` 在 `single.shared-remote.fill-on-write` 和 `single.isolated-remote.fill-on-write` 两个配置下均通过。前者借用常驻组，后者运行受控缓存成员。

## 90 组离线计划

下表每列按 16 / 40 列出去重用例数。0 表示未生成可执行计划。Dev 两端都提供客户端和缓存二进制。未实际执行的计划不代表测试通过。

| 模块 | Attached | Dev | Integration |
|---|---:|---:|---:|
| `mount` | 0 / 0 | 1 / 1 | 3 / 3 |
| `namespace` | 16 / 16 | 5 / 5 | 11 / 18 |
| `attr` | 8 / 8 | 1 / 1 | 4 / 4 |
| `meta-cache` | 5 / 5 | 2 / 2 | 4 / 7 |
| `io` | 5 / 5 | 3 / 3 | 2 / 3 |
| `consistency` | 17 / 17 | 6 / 6 | 5 / 7 |
| `recovery` | 1 / 1 | 0 / 0 | 2 / 2 |
| `client-cache` | 0 / 0 | 1 / 1 | 3 / 3 |
| `distributed-cache` | 0 / 0 | 4 / 4 | 0 / 6 |
| `cache-member` | 0 / 0 | 0 / 0 | 0 / 0 |
| `cache-capacity` | 0 / 0 | 0 / 0 | 0 / 0 |
| `quota-stat` | 0 / 0 | 0 / 0 | 0 / 0 |
| `trash` | 0 / 0 | 0 / 0 | 0 / 0 |
| `warmup` | 0 / 0 | 0 / 0 | 0 / 0 |
| `tools` | 0 / 0 | 0 / 0 | 1 / 1 |

两套环境的 Attached 和 Dev 选中 ID 分别一致。Integration 在 40 上有 10 个模块可选，16 上有 9 个。40 比 16 多选中 19 个用例。新增加的样本如下。

- `namespace` 增加 7 个，包括 `meta.cross_parent_subtree`、`meta.mkdir_race`、`meta.rename_unlink_race`、`metadata.readdir_stat_manifest_consistency`、`metadata.rename_overwrite_identity`、`metadata.three_client_convergence`、`metadata.unlink_recreate_identity`。
- `meta-cache` 增加 3 个，包括 `meta.cross_parent_reuse`、`meta.directory_publish_cold`、`meta.exclusive_create_race`。
- `io` 增加 1 个，包括 `data.overlap_ranges`。
- `consistency` 增加 2 个，包括 `data.fsync_two_readers`、`data.multi_reader_visibility`。
- `distributed-cache` 增加 6 个，包括 `cache.joint_remote_direct_read`、`cache.joint_remote_fill_write_read`、`cache.joint_remote_lazy_fill_read`、`cache.joint_remote_repeated_hit`、`cache.remote_read`、`cache.remote_read_fill_false`。

## 配置修正与复验

初次检查能识别已有挂载，但缓存组查询失败，Integration 预检也无法列出文件系统。原清单中的管理工具在本控制机上没有访问权限。将 40 清单的 `integration.dingo_binary` 改为 `/home/dingofs/.dingo/bin/dingo` 后，卷查询及缓存组查询通过。其他控制机需要确认该路径存在且可执行。未更换服务端版本，未改变集群地址、目录归属或缓存池绑定。

```bash
builds="$HOME/.local/share/dingofs-test/builds/cluster16"
client="$builds/6e865e1102a93f25/dingo-client"
cache="$builds/687a04988036dd27/dingo-cache"
for target in 16-tikv 40-dingofs-DingoStore; do
  ./devtest modules check --target "$target" --client-binary "$client" --cache-binary "$cache"
done
./devtest environments inspect 40-dingofs-DingoStore
./devtest preflight --target 40-dingofs-DingoStore --attached --case data.fsync_visibility
./devtest preflight --target 40-dingofs-DingoStore --integration --case data.fsync_visibility
./devtest preflight --target 40-dingofs-DingoStore --dev --client-binary "$client" --case data.fsync_visibility
./devtest preflight --target 40-dingofs-DingoStore --integration --case data.overlap_ranges
./devtest preflight --target 40-dingofs-DingoStore --integration --case cache.remote_read
./devtest preflight --target 40-dingofs-DingoStore --dev --client-binary "$client" --cache-binary "$cache" --module distributed-cache --case cache.joint_remote_direct_read
```

将 `preflight` 改为 `run` 即可执行。使用自己的开发版本时应替换构建产物路径。

## 最终核对

18:31 两个环境锁均空闲，两边各两个原有挂载均通过身份核验，40 的共享组 `client-gn-auto` 为 READY。三份 Dev 临时卷（含首轮异常保留卷）均已在 MDS 标记删除。独立缓存会话均已关闭。检查本次运行文件和执行报告未发现本机配置的 MinIO 凭据明文。

配置、CLI、Runner、矩阵及 Suite 索引包测试通过。新增测试核对了 16 和 40 的三客户端选例差异、缓存路由、执行节点与 MDS 的归属以及 Dev 超时配置。
