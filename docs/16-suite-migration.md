# 16 集群 Attached 套件

16 TiKV Attached 共用 attached/16-tikv.yaml 和环境 16-tikv.yaml。tikv-local 使用 node16，tikv-cross-node 和 cross-node-recheck 使用 node16/node17，attached-regression 顺序执行完整清单。[Suite 成员与实例数](generated/suite-coverage.md)

运行输出位于 `output/attached/16-tikv`。

## 历史现场结果（不代表当前版本验收）

### 2026-11-10 扩充用例现场结果

配置校验、迁移基线测试和两个 Suite 的 plan 均通过。扩充后的 [tikv-local 报告](../output/attached/16-tikv/5983365ede9c431ee1a3c334c7675a6f/report.json) 为 5 PASS、2 FAIL；[tikv-cross-node 报告](../output/attached/16-tikv/70dc961d46b29890106e6158ba25c06c/report.json) 为 3 PASS、2 FAIL。两个 Group 均已关闭，报告无清理错误。

两种拓扑均在 `data.append_visibility` 的删除可见性检查失败：追加后的长度和内容已通过，删除后 reader 在 10 秒内仍报告文件存在。`meta.rename_visibility` 的新路径属性和内容已通过，但旧路径在 10 秒内仍报告存在。`data.truncate_visibility` 和 `data.unlink_recreate_visibility` 在两种拓扑均通过。保留失败用例与 10 秒契约，以便追踪实际的删除和改名旧路径可见性问题；这些结果不证明故障位于框架、客户端缓存还是服务端。

随后在 18 节点启动独立 reader 挂载，仅将 `vfs_meta_dentry_cache_ttl_s` 与 `vfs_meta_inode_attr_ttl_s` 从现场值 10 秒改为 1 秒，使用临时环境文件重跑跨节点 Suite 三轮。三轮均为 5 PASS，Group `Closed`，无执行或清理错误：[第 1 轮](../output/attached/16-tikv/b9c405299aa064987917a8ba0ef684b3/report.json)、[第 2 轮](../output/attached/16-tikv/ae8c3ebbb34e9968d2a77a1b1291d5df/report.json)、[第 3 轮](../output/attached/16-tikv/b71133627674cadfca231445e3c143f8/report.json)。追加删除后 reader 收敛分别为 258.5、1261.5、256.6 毫秒；改名旧路径消失分别为 2097.0、2192.7、2215.8 毫秒。此对照支持读端元数据 TTL 是主要影响因素，但尚未隔离 dentry 与 inode TTL 各自的贡献，也不证明三轮以外的时延上界。对照挂载、进程及临时资源已清理；原 reader 挂载保持运行。
