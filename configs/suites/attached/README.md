# 16 TiKV Attached 用例选择

16 TiKV Attached 使用[套件配置](16-tikv.yaml)和[已有挂载环境](../../environments/16-tikv.yaml)。`tikv-local` 使用 node16，`tikv-cross-node` 和 `cross-node-recheck` 使用 node16/node17 的独立挂载。`attached-regression` 顺序执行这三部分的完整清单。当前各套件的成员和实例数可查[生成的覆盖清单](../../../docs/generated/suite-coverage.md#attached16-tikvyaml)。

## 元数据与扩展属性专项

`cross-node-inode-xattr` 选择以下两个 Group，共 10 项。`tikv-cross-node` 也包含这两个 Group。这两个 Group 的跨客户端检查均在发布后静默等待 10 秒，再检查最终状态。

| Group | 检查内容 |
| --- | --- |
| cross-node-inode-metadata | ctime、mtime、目录 chmod、rename 覆盖的 inode 身份、unlink 重建的 inode 身份 |
| cross-node-xattr | 属性创建/更新/删除的跨端可见性、改名/跨目录移动/截断后属性保留、硬链接共享属性 |

两组仅复用 node16/node17 已有挂载，无需客户端重启、重新挂载或文件系统管理操作。独立复测入口：

```bash
./bin/dingofs-test-runner plan --environment configs/environments/16-tikv.yaml --config configs/suites/attached/16-tikv.yaml --suite cross-node-inode-xattr --describe
./bin/dingofs-test-runner run --environment configs/environments/16-tikv.yaml --config configs/suites/attached/16-tikv.yaml --suite cross-node-inode-xattr
```

## 环境与执行条件

以下能力会影响 16 TiKV Attached 的用例选择。可用 `cases show ID` 查看单条用例的要求。

| 要求 | 当前 16 Attached 的条件 |
| --- | --- |
| writer-readers | 当前环境仅绑定两个客户端；例如 data.multi_reader_visibility |
| client.remount/crash/role-stop/role-restart/subdir-mount | 框架不拥有已有客户端生命周期 |
| cache.observe | 环境为两端配置了 `cache_metrics_port`。`cache.remote_read` 使用 client1，`data.remote_cache_overwrite_visibility` 使用 client2。当前 Attached 套件未选择这两项，单独运行还需预检挂载身份、有效缓存配置及指标。 |
| cache.member.* / cache.disk-fixture | 未配置测试专用缓存资源或故障设施 |
| control.* | 当前 Attached 不提供文件系统管理能力 |
| none 客户端模式 | 纯缓存节点测试需独立缓存资源，不属于已有挂载回归 |

全部跨客户端用例已统一为 `final-consistency` / `10s`，包括保留旧 CTO ID 的用例。清单仍是已选择的现场回归范围，不自动纳入所有新近满足能力的用例；新增用例需另行现场验证。

两份 16 环境配置已设置共用锁目录，可直接执行：

```bash
./bin/dingofs-test-runner plan --environment configs/environments/16-tikv.yaml --config configs/suites/attached/16-tikv.yaml --group cross-node-file-operations --describe
```

`READY` 表示前提检查通过，`SKIP` 表示缺少声明的能力，`BLOCKED` 表示预检受阻。正式执行时将 `plan` 改为 `run` 并移除仅供预检使用的 `--describe`。结果以本次报告及清理状态为准。

16 的两份环境配置已固定 `environment.lock.directory: /mnt/disk3/sun-ai/go-auto/output/environment-locks`，本控制机执行不再需要额外 export。其他控制机需使用同一共享存储才能互斥。单独复测双端写用例时，将上述配置改为 `configs/experiments/16-tikv-disjoint-pwrite.yaml`、Group 改为 `disjoint-pwrite`。

## 历史结果的适用范围

2026-11-16，node16/node17 的 inode 与 xattr 专项 10 项全部通过。同日、10 秒契约迁移前的跨机基线为 23 PASS、1 FAIL，失败用例是 `data.truncate_append_visibility`。复核当时的 RunID、清理状态和原始报告位置，可查[当日执行记录](https://github.com/dingodb/dingofs-go-integration-test/blob/cecd584f053e3db700085f29272a5ad66d72ddfe/configs/suites/attached/README.md)。

契约迁移后的对照测试中，截断重写后静默等待 10 秒再读的用例通过，持续读取的用例在重写阶段仍失败。当前 `cross-node-filesystem-semantics` 保留这两条用例，分别验收。评估当前版本时，应使用相同定义和读取时序的本次报告。[契约迁移与对照报告](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/cross-client-final-consistency-20261116.md)
