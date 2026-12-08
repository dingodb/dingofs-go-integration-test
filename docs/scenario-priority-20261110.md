# DingoFS 场景补充优先级（2026-11-10）

参考 `/mnt/disk3/sun-ai/auto/dingofs-integration-test` 中的 `dfs_scenarios` 和 `dfs_data_consistency_test_cases.md`，按数据风险、现有覆盖缺口、双客户端执行条件与运行成本排序。所有场景使用独立测试实例；当前 40 集群验收仅覆盖同主机、双挂载、无缓存 Profile。

| 优先级 | 场景 | 选择依据 | 当前落地 |
| --- | --- | --- | --- |
| P0 | 删除路径后旧 FD 仍可读 | 同时触及 unlink 语义和跨客户端目录可见性，现有用例未保留 FD。 | `data.unlink_open_fd`，40 集群 PASS，见[验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-p0-scenarios-20261110-validation.md)。 |
| P0 | 大目录分页遍历 | 可直接发现漏项、重复项及目录分页边界错误；5000 项使分页跨越多轮。 | `meta.readdir_pagination_large_dir`，40 集群 PASS，见同一验收记录。 |
| P1 | 64 MiB 空洞 seek 写 | 补足大偏移、零填充、文件长度和跨客户端数据可见性，运行成本高于 P0 小文件场景。 | `data.sparse_seek_write`，独立摘要、空洞样本、尾部和 EOF 检查。 |
| P1 | 双客户端不重叠定位写 | 验证两个独立客户端同时写同一文件，要求受约束的第二写入角色和完整最终数据预言机。 | `data.disjoint_pwrite`，两端交错写 8 个 4 KiB 区段。 |
| P1 | 并发目录变更时分页遍历 | 覆盖稳定目录分页之外的 rename、unlink、create；最终精确集合与文件内容必须收敛。 | `meta.readdir_mutation`，500 个初始文件、200 轮变更。 |
| P2 | 更大矩阵与故障注入 | 需扩展到不同缓存模式、跨主机以及崩溃/重启，准备和环境成本较高；应在 P1 无缓存基线稳定后执行。 | [40 集群缓存矩阵](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-p2-cache-matrix-20261110-validation.md) 9/9 PASS；[17/18 跨主机](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/16-p2-cross-host-20261110-validation.md) 3/3 PASS。故障注入尚未纳入本轮。 |

P1 独立套件为 `cross-client-p1-scenarios`，定义在 [cross-client-consistency.yaml](../configs/suites/managed/cross-client-consistency.yaml)。各组可单独运行，避免一项失败遮挡其他结果。
