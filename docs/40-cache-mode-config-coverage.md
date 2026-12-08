# 40 集群缓存模式配置覆盖

参考目录：`/mnt/disk3/sun-ai/dingofs-integration-test/testcases/client_test_cases/verify_client/cache/mode/`。其中 11 个 YAML 的 `mount_client.override_args` 已映射到 [`profiles/client-cache-modes.yaml`](../profiles/client-cache-modes.yaml)，每个模式在 [`single-client-cache-modes.yaml`](../configs/suites/managed/single-client-cache-modes.yaml) 中有一个 Group，可用 `--group` 直接选择。`single-client-all` 执行这 11 个当前客户端缓存模式 Group，旧别名 `cache-mode-all` 已退役；旧版 v1 客户端场景不再属于活动 Suite。

| 参考用例 | Group | 缓存模式 |
| --- | --- | --- |
| `no_cache.yaml` | `cache-mode-no-cache` | 无本地/远程缓存组 |
| `local_disk_cache_cto.yaml` | `cache-mode-local-disk-cache-cto` | 本地磁盘缓存、CTO |
| `local_disk_cache_writeback.yaml` | `cache-mode-local-disk-cache-writeback` | 本地磁盘缓存、writeback |
| `local_stage_remote_fill_false_cto.yaml` | `cache-mode-local-stage-remote-fill-false-cto` | 本地 stage、远程组、fill=false、CTO |
| `local_stage_remote_fill_false_writeback.yaml` | `cache-mode-local-stage-remote-fill-false-writeback` | 本地 stage、远程组、fill=false、writeback |
| `local_stage_remote_fill_true_cto.yaml` | `cache-mode-local-stage-remote-fill-true-cto` | 本地 stage、远程组、fill=true、CTO |
| `local_stage_remote_fill_true_writeback.yaml` | `cache-mode-local-stage-remote-fill-true-writeback` | 本地 stage、远程组、fill=true、writeback |
| `remote_only_fill_false_cto.yaml` | `cache-mode-remote-only-fill-false-cto` | 仅远程缓存、fill=false、CTO |
| `remote_only_fill_false_writeback.yaml` | `cache-mode-remote-only-fill-false-writeback` | 仅远程缓存、fill=false、writeback |
| `remote_only_fill_true_cto.yaml` | `cache-mode-remote-only-fill-true-cto` | 仅远程缓存、fill=true、CTO |
| `remote_only_fill_true_writeback.yaml` | `cache-mode-remote-only-fill-true-writeback` | 仅远程缓存、fill=true、writeback |

Profile 明确设置 `cache_store`、`enable_cache`、`enable_stage`、`cache_group`、`fill_group_cache`、`vfs_data_writeback`；五种 writeback 模式还显式设置空的 `vfs_data_writeback_suffix`。参考用例没有在 `override_args` 中写出远程组名，但描述要求环境共享远程缓存组，因此这些 Profile 引用 40 集群现有的 `client-gn-auto`。参考用例中的 `cache_dir` 为测试进程路径；新框架仍由 runner 为每次运行生成隔离缓存目录。

这 11 个 Group 共用 `fs.smoke`、`data.overwrite`，验证客户端能以指定 `conf` 启动并完成小数据读写。`cache-mode-remote-only-fill-true-cto` 另运行 `cache.remote_read`，检查再次直接读取的远程命中；`cache-mode-remote-only-fill-false-cto` 另运行 `cache.remote_read_fill_false`，检查写入未向远程组填充，以及首次和再次直接读取均由远程组返回数据；`cache-mode-local-disk-cache-cto` 另运行 `cache.local_disk_read`，检查首读本地缓存写入和次读本地缓存加载；`cache-mode-local-disk-cache-writeback` 另运行 `cache.local_disk_writeback_read`，检查写入进入本地 stage 和两次本地缓存读取；`cache-mode-local-stage-remote-fill-false-cto` 另运行 `cache.local_stage_remote_fill_false_cto_read`，检查写入绕过本地 stage/cache 与远程填充、两次从远程组读取；`cache-mode-local-stage-remote-fill-false-writeback` 另运行 `cache.local_stage_remote_fill_false_writeback_read`，检查本地 stage 写入、本地首读与清理后远程次读。`cache-mode-local-stage-remote-fill-true-cto` 另运行 `cache.local_stage_remote_fill_true_cto_read`，检查写入填充远程组和两次远程读取。`cache-mode-local-stage-remote-fill-true-writeback` 另运行 `cache.local_stage_remote_fill_true_writeback_read`，检查写入本地 stage、清理前两次本地读取和清理后远程读取。`cache-mode-no-cache` 另运行 `cache.no_cache_read`，断言客户端对象存储 PUT/GET 与无缓存路径。两个 remote-only writeback Group 运行同一个 `cache.remote_writeback_read`，断言远程 stage 写入、连续两次远程读取，且客户端对象存储 GET/PUT 不增加。它们仍不等价于参考用例：参考用例写读 50 MiB，并检查远程缓存服务上传/回源及节点 `used_bytes`；其中两项还通过 API 清理本地缓存后再读。[对象存储观测核查](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-cache-mode-object-metrics-validation.md)说明目前的证据与限制。Group 的 PASS 不能表示旧缓存模式用例全部通过。

示例：

```bash
dingofs-test-runner plan --config configs/suites/managed/single-client-cache-modes.yaml --group cache-mode-no-cache
dingofs-test-runner run --config configs/suites/managed/single-client-cache-modes.yaml --group cache-mode-no-cache
dingofs-test-runner run --config configs/suites/managed/single-client-cache-modes.yaml --suite single-client-all
```

40 集群其他普通双客户端配置与重挂载/恢复用例见[Suite 迁移与运行方式](40-suite-migration.md)中的双客户端矩阵。两个文件各自提供聚合入口，目前没有跨文件的单命令全量入口。

本地 `TestFortyCacheModeSuitesMatchReferenceConfMatrix` 检查 11 个 Group 的有效参数与用例清单。前八种模式的验收链接沿用上文相关记录；新增三种模式的 40 集群结果见[无缓存](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-cache-mode-no-cache-validation.md)、[remote-only fill=false writeback](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-cache-mode-remote-only-fill-false-writeback-validation.md)和[remote-only fill=true writeback](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-cache-mode-remote-only-fill-true-writeback-validation.md)。11 种模式均已有客户端路径专项实测；共享缓存服务端的上传、回源及占用仍待单独对账。
