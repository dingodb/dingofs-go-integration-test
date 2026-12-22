# 16 TiKV 开发自测验证记录

2026-12-22，控制机 aurora-dingofs-0002，测试目标 `16-tikv`。通过 SSH 连接 node16、node17。已有挂载使用原有客户端，集成测试使用新启动的客户端连接已有卷 `dingofs-devtest16-minio`。开发模式从 node16 复制二进制到控制机后交给 Runner 发布，使用 `10.220.32.16:6910` 创建临时卷。本次验证的是发布和执行流程，未编译新的开发版本。

## 结论与环境状态

三种入口均能在本环境按模块选择兼容用例，无需为每个模式维护一份功能套件。原有挂载选 Attached，提交本地客户端到 node16 并连接开发 MDS 选 Dev，需要受控重挂或多机客户端选 Integration。Dev 验证分布式缓存需额外提交缓存二进制。

最终 `io` 分别通过 5/5、3/3、2/2，`data.fsync_visibility` 分别通过 1/1、1/1、2/2，Dev 分布式缓存通过 4/4。表中保留首次异常与每次重试，不重复累计。以上均为样本结果。

17:35 检查时环境锁空闲，node16 和 node17 的原有挂载均通过身份核验，原卷仍有效。本次创建的 11 个临时卷均在 MDS 标记为已删除。9 个 MDS 端点中仍有 1 个离线，`10.220.32.17:6912` 需要单独排查。复测通过不能证明 MinIO 吞吐波动已消失。

## 集群实测

| 方式 | 范围 | 执行结果 | 本机执行报告 |
|---|---|---|---|
| Attached | io 默认样本 | PASS  ·  通过 5/5  ·  资源 RELEASED  ·  4m43.322s | [查看报告](../output/executions/2026-12-22/20261222-165646_cluster16_io_97267e1b931ff91390e4b2b7b712b8f9/report.html) |
| Dev | io 默认样本 | PASS  ·  通过 3/3  ·  资源 RELEASED  ·  2m51.602s | [查看报告](../output/executions/2026-12-22/20261222-165946_cluster16_full_86e47d8687a84d2818773aa08956e92d/report.html) |
| Integration | io 默认样本 | PASS  ·  通过 2/2  ·  资源 RELEASED  ·  10m57.073s | [查看报告](../output/executions/2026-12-22/20261222-170139_cluster16_io_a39d9f5c163f4623238035776808a889/report.html) |
| Attached | data.fsync_visibility | PASS  ·  通过 1/1  ·  资源 RELEASED  ·  31.655s | [查看报告](../output/executions/2026-12-22/20261222-171237_cluster16_data.fsync_visibility_abc57446bba48fb79391a0e8fff23009/report.html) |
| Dev | data.fsync_visibility | PASS  ·  通过 1/1  ·  资源 RELEASED  ·  1m5.335s | [查看报告](../output/executions/2026-12-22/20261222-171309_cluster16_full_96b1e04549772eb47599179ca6ba2543/report.html) |
| Integration | data.fsync_visibility | FAIL  ·  通过 1/2  ·  资源 RELEASED  ·  4m41.841s | [查看报告](../output/executions/2026-12-22/20261222-171415_cluster16_data.fsync_visibility_18264b2a76f6f8fac524984f09c45d22/report.html) |
| Integration | 写回复测被环境锁阻止，未执行 | ERROR  ·  通过 0/1  ·  资源 UNKNOWN  ·  3.238s | [查看报告](../output/executions/2026-12-22/20261222-172541_cluster16_data.fsync_visibility_9ec4570c14408d8a52fe9eade8fdc406/report.html) |
| Integration | data.fsync_visibility，恢复后写回复测 | INCOMPLETE  ·  通过 1/1  ·  资源 RELEASED  ·  24.65s | [查看报告](../output/executions/2026-12-22/20261222-172801_cluster16_data.fsync_visibility_8ffa203ac8e27f27830bc5abebaed5ad/report.html) |
| Dev | distributed-cache，含缓存二进制 | ERROR  ·  通过 3/4  ·  资源 QUARANTINED  ·  6m35.125s | [查看报告](../output/executions/2026-12-22/20261222-171905_cluster16_smoke_a8859f9a03e73170dc1e5835af6b02e5/report.html) |
| Dev | distributed-cache，恢复后整组复测 | PASS  ·  通过 4/4  ·  资源 RELEASED  ·  5m51.753s | [查看报告](../output/executions/2026-12-22/20261222-172826_cluster16_smoke_4d05855081e539414957846470af24ec/report.html) |
| Integration | 修复汇总后单独重跑写回场景 | PASS  ·  通过 1/1  ·  资源 RELEASED  ·  31.296s | [查看报告](../output/executions/2026-12-22/20261222-173419_cluster16_data.fsync_visibility_47635366b55dc5ed11500f88b16138aa/report.html) |
| Integration | data.fsync_visibility，两种配置完整复验 | PASS  ·  通过 2/2  ·  资源 RELEASED  ·  53.236s | [查看报告](../output/executions/2026-12-22/20261222-173450_cluster16_data.fsync_visibility_417a2a82549f78f6b8b5fbcbd4958c4c/report.html) |

## 写回失败排查

首次执行 `data.fsync_visibility` 时，Integration 的 `dual.no-cache.stage-on` 通过，`dual.local-writeback.default-suffix` 失败。node16 的 S3 客户端三次上传同一 4 MiB 块均报 `AWS_ERROR_HTTP_CHANNEL_THROUGHPUT_FAILURE`，node17 读取该块返回 `NoSuchKey`，最终读操作返回 `EIO`。写端的 stage 文件按失败保留策略留存。MinIO 健康检查曾超过 5 秒，从两台节点再次直连 MinIO 均收到 HTTP 200，响应分别用时约 1.3 秒和 12 秒。现有证据无法区分网络问题和存储端延迟。

使用 `./devtest rerun 18264b2a76f6f8fac524984f09c45d22 --lock-wait 2m` 仅复测失败项，未调整断言、用例大小或超时。首轮结果单独保留。报告链接指向这台控制机的本地运行产物。

首次成功复测的执行级报告为 `INCOMPLETE`。实际选测的一个场景已通过，进程退出码为 0。排查确定原逻辑把重跑筛选前的两批计入计划，修复为按筛选后的批次统计。原报告保持不变，修复后的执行结果单独列出。

## 缓存用例与环境恢复

首次 Dev 缓存运行通过 3 项。`cache.joint_remote_direct_read` 尚未挂载时，建卷就绪检查等待 `10.220.32.17:6912` 达到 60 秒上限。Runner 保留临时卷并隔离环境，期间首次写回复测未执行。随后确认该端口停止监听，MDS 列表将其标为离线。其他 8 个端点确认了同一临时卷 ID 和创建时间。

检查 3 个已启动客户端均停止、3 个缓存会话均关闭、临时卷无挂载后，仅删除本次临时卷 `10112`，再次核对 4 个测试卷均已标记删除。按原运行 ID `95291cb0a18d65900c11c1bc6fb89388` 执行环境恢复并保留审计记录。未变更共享集群服务或跳过在线 MDS 检查。锁恢复后单独复测写回场景，并使用原始二进制重跑整个缓存模块样本。

## 默认模块预演

数字是 `plan --summary` 选中的去重用例数量。横线表示该入口未生成可执行计划。预演没有连接实际挂载，不能推断表中其他用例均能通过。Dev 列只提交客户端，未提交缓存二进制。最后一列是三组默认样本的用例交集。

| 模块 | Attached | Dev | Integration | 共同用例 |
|---|---:|---:|---:|---|
| `mount` | — | 1 | 3 | — |
| `namespace` | 16 | 5 | 11 | `data.hardlink_inode_coherence`、`data.symlink_semantics` |
| `attr` | 8 | 1 | 4 | `xattr.cross_client_visibility` |
| `meta-cache` | 5 | 2 | 4 | — |
| `io` | 5 | 3 | 2 | — |
| `consistency` | 17 | 6 | 5 | `data.fsync_visibility` |
| `recovery` | 1 | — | 2 | — |
| `client-cache` | — | 1 | 3 | — |
| `distributed-cache` | — | — | — | — |
| `cache-member` | — | — | — | — |
| `cache-capacity` | — | — | — | — |
| `quota-stat` | — | — | — | — |
| `trash` | — | — | — | — |
| `warmup` | — | — | — | — |
| `tools` | — | — | 1 | — |

45 组预演中，Attached、Dev、Integration 分别有 6、7、9 个模块能生成计划。三种方式都能选出样本的模块为 `namespace`、`attr`、`meta-cache`、`io`、`consistency`。按模块选测时应先查看覆盖清单。需要比较完全相同的用例时请指定 `--case` 并检查客户端配置及拓扑。

环境提供两台受控客户端主机。Integration 选测 `io` 时，`data.overlap_ranges` 需要三台独立主机，记作未覆盖。显式请求此用例或指定 `--require-all` 时会阻断。已有挂载不能替换客户端或重挂。Dev 同机自测受同机 Run 范围限制。16 没有常驻共享缓存组，独立缓存池名为 `remote-only-test`，不能代替 Integration 默认样本要求的 `lifecycle-tests`。成员、容量、管理等专项需另选有相应资源及权限的正式入口。

## 复验

在仓库根目录执行。将 `plan` 改为 `run` 并移除 `--summary` 可实际运行。跨方式比较时，可将前三条命令的 `--module io` 替换为 `--case data.fsync_visibility`。切换到开发版本时将二进制路径替换为本地构建产物。

```bash
builds="$HOME/.local/share/dingofs-test/builds/cluster16"
client="$builds/6e865e1102a93f25/dingo-client"
cache="$builds/687a04988036dd27/dingo-cache"
./devtest plan --target 16-tikv --attached --module io --summary
./devtest plan --target 16-tikv --dev --client-binary "$client" --module io --summary
./devtest plan --target 16-tikv --integration --module io --summary
./devtest plan --target 16-tikv --dev --client-binary "$client" --cache-binary "$cache" --module distributed-cache --summary
```

MinIO 地址和桶名来自 [storage.yaml](../configs/environments/storage.yaml)。本机凭据保存在用户配置目录下的 `dingofs-test/credentials/cluster16/minio.yaml`，权限为 `0600`。控制端使用 `/home/dingofs/.dingo/bin/dingo`，其他机器需确认可用路径。

## 框架检查

- 修复控制机 CLI 路径和集群凭据查找顺序，补充凭据优先级测试。已有挂载和借用卷不读取建卷密钥。
- 默认模块样本遇到可识别的主机数量或借用缓存资源缺口时，记录未覆盖原因并继续选取兼容场景。显式用例和严格覆盖保留阻断语义。
- 修正重跑时执行报告的计划批次计数，新增测试复现并验证修复。配置、CLI、Suite 索引和矩阵包测试通过。
- 全仓 Go 测试仅执行器包触发默认 10 分钟超时。按测试名分成 16 组重跑该包，179 个顶层测试中 175 个通过，4 个按自身条件跳过。

## 追加验证（统一自测入口）

在同一控制机和集群重新执行 `./devtest modules check --target 16-tikv --client-binary "$client" --cache-binary "$cache"`。15 个模块共 45 组计划。Attached、Integration 和 Dev 分别有 6、9、8 个模块可选。与上表相比，多出的 Dev 模块为 `distributed-cache`，提供缓存二进制后选出 4 个用例。用 `--integration --domain cache` 选测时，缺少指定缓存池和共享组的样本会列入未覆盖，剩下的 3 个本地缓存用例能正常生成计划。

- 三种模式的 `preflight --module io` 和 Dev 双二进制的 `preflight --module distributed-cache` 均通过。在线预检未执行测试用例。
- [Dev attr 实际执行报告](../output/executions/2026-12-22/20261222-175420_cluster16_full_12ffe4931bfab6bf33685b5e265486e4/report.html)显示 `xattr.cross_client_visibility` 通过 1/1，另 19 个用例未纳入同机计划。在终端、执行 JSON 和 HTML 中核对了未覆盖项。新增的临时卷已删除。
- 17:56 再次检查环境锁为空闲，两个原有挂载均通过身份核验，MDS 列表中 9 个端点均在线。本次未重启服务。CLI、Runner、配置、Suite 索引和矩阵包回归测试通过。
