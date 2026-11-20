# 分布式缓存正常操作：10 个联合场景与 verify 对照

实现只执行正常读写、修改和优雅重新挂载，不执行故障注入。每组使用独占缓存组、在线 member1 和自主管理客户端；运行前比较实际渲染的 cache_group 与本次缓存会话组名。客户端清理未确认时保留缓存所有权。

| Case（前缀 `cache.joint_remote_`） | 操作与关键校验 |
|---|---|
| fill_write_read | CTO、fill=true，写入与远端填充、节点用量增长、首次读取命中、第二次读取路径 |
| lazy_fill_read | CTO、fill=false，写入不填缓存，两次读取均走远端；不强制首次 miss |
| repeated_hit | 填充并读取后，再执行三个独立的 100% 客户端命中窗口 |
| direct_read | 1MiB+1 测试边界，direct 读取、完整内容及远端命中 |
| remount_persistence | 优雅重新挂载，校验新进程/挂载身份、相同缓存组、新指标基线及原内容 |
| writeback_flush | remote stage 写入、优雅重新挂载、内容与远端读取路径；回刷完成证据不足时整体 INCONCLUSIVE |
| overwrite_refresh | 读取 v1 后等长覆盖 v2，第一次读取必须返回 v2，后续读取要求命中 |
| truncate_refresh | 缩短为一半，完整读取必须等于原内容前缀且无旧尾部，后续要求命中 |
| rename_visibility | 旧路径不存在，新路径完整内容与远端读取路径，后续要求命中 |
| delete_recreate | 删除后确认不存在，以一半大小的 v2 重建，第一次读取拒绝旧内容/旧长度 |

默认数据为 64KiB。`direct_read` 的 1MiB+1 是测试边界，不代表实际文件系统块大小。所有数据读取使用 direct I/O，平台返回 EINVAL/EOPNOTSUPP 时报告 INCONCLUSIVE，不替换成缓冲读取。报告的 VerifiedBytes 累计所有已校验读取的数据量；内容不匹配立即 FAIL，不通过重试掩盖。

## 旧项目 verify 来源

参考根目录：`/mnt/disk3/sun-ai/auto/dingofs-integration-test`。

- `testcases/client_test_cases/verify_client/cache/mode/remote_only_fill_true_cto.yaml`
- 同目录 `remote_only_fill_false_cto.yaml`、`remote_only_fill_true_writeback.yaml` 和 `remote_only_fill_false_writeback.yaml`。
- `src/client_test/mixins/io_dd_ops.py`：读写观测及 verify 语义。
- `src/client_test/mixins/cache_usage_ops.py`：节点 `/vars/*disk_cache*used_bytes*` 用量观测。

以下指标使用操作前后累计计数差值，不能把缺失指标当作 0。

| 旧 verify 字段 | 本实现指标/观测 | 预期 |
|---|---|---|
| checksum | 每次读取逐字节比较、累计 SHA-256 与已验证字节数 | 内容与长度完全一致 |
| fuse_write | 实际写操作返回字节数（替代旧速率非零判据） | 等于 payload 长度 |
| object_put | `dingofs_block_write_block_bps_total_count` | CTO 写入增量 >0 |
| remotecache_cache | `dingofs_remote_cache_cluster_cache_total_bytes` | fill CTO 写入 >0；lazy CTO =0 |
| remotecache_stage | `dingofs_remote_cache_cluster_put_total_bytes` | CTO =0；writeback >0 |
| blockcache_stage | `dingofs_disk_cache_group_stage_total_bytes` | 所有模式写入 =0 |
| blockcache_cache | `dingofs_disk_cache_group_cache_total_bytes` | 所有模式写入 =0 |
| remotecache_load | `dingofs_remote_cache_cluster_range_total_bytes` | 每次读取 >0 |
| remotecache_hit | `dingofs_remote_cache_hit_count` / `dingofs_remote_cache_miss_count` | 要求命中的阶段 hits>0 且 misses=0 |
| object_get | `dingofs_block_read_block_bps_total_count` | 每次读取 =0 |
| blockcache_load | `dingofs_disk_cache_group_load_total_bytes` | 每次读取 =0 |
| total_delta_gt | 节点 `dingofs_disk_cache_N_used_bytes` | fill CTO 写入后至少一个目录增长，所有目录无减少 |

旧项目 50MiB 工作负载要求用量增长 >10MB；这里默认 64KiB，采用最小 1 字节增长条件，不能据此声称完整文件已驻留。用量按目录保留，不只记录汇总值。异步填充在最多 30 秒内等待计数增长并稳定；用量增长另外最多等待 30 秒，均保持写前基线。普通操作前有安静窗口，未知背景流量、指标重置、版本或身份改变均不可判 PASS。

旧实现命中率取最后一个远端活动行；本实现命中约束覆盖整个测量窗口，属于更严格的判据。lazy 模式沿用旧 YAML 的两次远端读取路径断言，不擅自增加“首次必须 miss”。修改后的首次读取允许冷远端路径，但仍立即校验内容；下一次读取才要求命中。

## 证据范围

JSON CaseResult 保存 `joint_phases`（完整前后快照、差值与判定）、`cache_bindings`（预期/渲染组和挂载身份）、`cache_usage`（会话、节点、进程身份、目录索引和采样时间），以及现有 `cache_session`/组生命周期记录。

客户端 remote hit 不等同于服务端磁盘命中；客户端 object_get=0 不证明服务端没有回源。

2026-11-12 增加 `server_flush` 证据及必需检查 `backend-flush`。从独占缓存服务进程读取成功后端写入字节/请求、错误计数、各目录 stage 块数和在途指标。写前必须安静且排空；首次内容读取后、重挂载前，最多等待 30 秒，要求成功字节增量覆盖 payload、成功请求增长、错误不增长，且连续两次 stage/在途均为零。旧 StorageClient 模型还要求队列 gauge 清零；reactor 模型如下。缺必需指标、身份改变、计数重置或超时返回 INCONCLUSIVE；后端写入错误返回 FAIL。

源码依据：DingoFS `f018b8dc2` 和 `fe4384a0b` 的 `common/blockaccess/block_accesser.cc`、`common/metrics/metric_guard.h` 在成功回调才增加 `dingofs_block_write_block_bps_total_count` / `qps_total_count`；`cache/local/block_cache_uploader.cc` 在成功 Put 后释放 stage。`dingofs_storage_num_async_put` 是提交期 gauge，并非累计成功次数，因此不能独立用作上传完成证明。还需要 `eps_total_count`、`block_put_async_num`、`block_put_sync_num`、`dingofs_storage_pending_async_put` 及各目录 `stage_blocks`。报告保存版本、节点进程身份和所有采样；此证明是成功后端写入与 staging 排空，不等于独立读取后端对象并校验摘要。

实跑适配：当前 reactor 引擎没有旧 StorageClient 的两个队列 gauge，stage 覆盖其全部排队/重试任务，成功上传后才释放。只有匹配 `rpc_server_PORT_dingofs_pb_blockcache_cache_service_put_count` 指纹、本次端口和已核实 revision 时才采用该模型；报告明确 `QueueGaugesObserved=false`。旧模型仍要求完整队列指标。版本从已验证身份的运行进程 `/proc/PID/exe --version` 获取。上传判定在首次内容读取后、重挂载前完成，避免 `.owner` 和新挂载健康探针写入污染字节门槛；后续仍验证正常重挂载读取，不宣称是卸载触发了上传。

reactor 的 stage gauge 每 1000ms 发布，首次判定前及连续判定之间均至少等待 1100ms，不能通过缩短安静窗口跳过刷新周期。

历史实跑结果不可冒充新判据已通过。CI 的 diagnostic 分类暂时保留，本次验证结果另存。

## 配置与本地验证

Suite：`configs/suites/managed/cache-client-lifecycle.yaml`，子集 `baseline`（4）、`lifecycle`（2）、`mutation`（4）、`all`（10）。示例环境：`configs/environments/40-dingostore.yaml`。该示例在节点 40 本机运行，使用 cluster40 锁域；离线校验不会探测地址或部署服务。

```sh
go run ./cmd/dingofs-test-runner validate --config configs/suites/managed/cache-client-lifecycle.yaml --environment configs/environments/40-dingostore.yaml
go test ./... -count=1
go run ./cmd/dingofs-test-runner-cases-doc --check
go run ./cmd/dingofs-test-runner-suite-doc --check
```

本地测试包括指标矩阵、配置与注册约束、参数化内容/字节数、错误内容立即失败、分批异步填充、HTTP 响应边界，以及真实 helper 的保留/重挂载/重新接管/清理链路。集成测试替代缓存计数与挂载发现，文件 I/O 和 helper 协议真实执行；不代表真实 DingoFS 集群验收结果。

2026-11-11 验证结果：全仓 `go test ./... -count=1` 退出 0；随后补充的节点进程身份保护通过 cachegroup 全包测试，最终五包联合场景定向回归退出 0。两份生成文档的 `--check` 退出 0；专用配置离线校验输出 `VALID (configuration only; environment not probed)`。没有真实集群 PASS 报告。
