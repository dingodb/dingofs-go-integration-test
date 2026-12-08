# 16 TiKV Attached 用例选择

16 TiKV Attached 共用 attached/16-tikv.yaml 和环境 16-tikv.yaml。tikv-local 使用 node16，tikv-cross-node 和 cross-node-recheck 使用 node16/node17，attached-regression 顺序执行完整清单。[Suite 成员与实例数](../../../docs/generated/suite-coverage.md)

## 新增元数据与扩展属性专项

`16-tikv.yaml` 新增两个 Group，共 10 项，已纳入 `tikv-cross-node`。这两个 Group 的跨客户端检查均在发布后静默等待 10 秒，再检查最终状态。

| Group | 检查内容 |
| --- | --- |
| cross-node-inode-metadata | ctime、mtime、目录 chmod、rename 覆盖的 inode 身份、unlink 重建的 inode 身份 |
| cross-node-xattr | 属性创建/更新/删除的跨端可见性、改名/跨目录移动/截断后属性保留、硬链接共享属性 |

两组仅复用 node16/node17 已有挂载，无需客户端重启、重新挂载或文件系统管理操作。独立复测入口：

```bash
./bin/dingofs-test-runner plan --environment configs/environments/16-tikv.yaml --config configs/suites/attached/16-tikv.yaml --suite cross-node-inode-xattr --describe
./bin/dingofs-test-runner run --environment configs/environments/16-tikv.yaml --config configs/suites/attached/16-tikv.yaml --suite cross-node-inode-xattr
```

2026-11-16 node16/node17 现场验证：10 项预检全部 READY，正式执行 10 PASS，`suite_complete=true`。两个 Group 均 Closed，Errors、CleanupErrors 为空，环境锁 ready 且未持有。[正式报告](../../../output/attached/16-tikv/44a3bcc5b904fb1e18010d20441f8f11/report.json)。此结果覆盖新增专项，不代表扩充后的 34 项跨节点套件已全量通过。配置与适用性包测试通过。

## 2026-11-16 迁移前完整基线实跑

失败观测的 SHA-256 为 `c35020473aed1b4642cd726cad727b63fff2824ad68cedd7ffb73c7cbd890479`，与独立计算的 32768 字节全零数据摘要一致；根因仍需进一步定位。

重建并开启 UID/GID 映射后，两套 plan 共 30 项全部 READY，实际运行结果如下：

| 套件 | 结果 | 报告 |
| --- | --- | --- |
| tikv-local | 6 PASS，suite_complete=true | [单端报告](../../../output/attached/16-tikv-local/50beeb366bd4a86a47addf78575b65c4/report.json) |
| tikv-cross-node | 23 PASS、1 FAIL，suite_complete=false | [跨节点报告](../../../output/attached/16-tikv/fe5a0d5f1fa393ee2b40c8d745e3fc68/report.json) |

唯一失败为 `data.truncate_append_visibility`：基线及截断到零均通过，重写 32 KiB 后 reader 在约 235ms 时读到大小正确但内容不属于已发布状态的数据，`rewrite/content` 断言失败；尚未执行追加阶段。此项仍适用于 Attached，保留在套件中，不应作为能力不足而跳过。所有 6 个 Group 均 Closed，执行基础设施 Errors 和 CleanupErrors 均为空，环境锁 ready 且未持有。失败用例证据按框架策略保留；正常关闭不表示失败数据被删除。新增 `data.disjoint_pwrite` 在此次跨节点套件中再次 PASS。

`data.disjoint_pwrite` 最初因 UID 1003/1005 不同而被现场写权限预检阻塞。2026-11-16 经授权重建 `dingofs-main-auto`（旧 FS ID 10000，新 FS ID 10006），查询确认 `enable_uid_gid_map=true`，三个原挂载均恢复。保持 0755/0644 权限的专项 plan 为 READY，专项 run 为 PASS，Group Closed、无执行和清理错误，环境锁回到 ready。用例已恢复到 `cross-node-file-operations`。实跑报告：[report.json](../../../output/attached/16-tikv-disjoint-pwrite/e4eeb92aaa9577db67e21c2e5fa71946/report.json)。该结果仅代表此次专项，不代表整个 Attached 套件已通过。

其余用例按以下要求排除（可用 `cases show ID` 查看精确要求）：

| 要求 | 当前 16 Attached 未纳入原因 |
| --- | --- |
| writer-readers | 当前环境仅绑定两个客户端；例如 data.multi_reader_visibility |
| client.remount/crash/role-stop/role-restart/subdir-mount | 框架不拥有已有客户端生命周期 |
| cache.observe | 当前普通挂载未配置所需缓存观测条件 |
| cache.member.* / cache.disk-fixture | 未配置测试专用缓存资源或故障设施 |
| control.* | 当前 Attached 不提供文件系统管理能力 |
| none 客户端模式 | 纯缓存节点测试需独立缓存资源，不属于已有挂载回归 |

全部跨客户端用例已统一为 `final-consistency` / `10s`，包括保留旧 CTO ID 的用例。清单仍是已选择的现场回归范围，不自动纳入所有新近满足能力的用例；新增用例需另行现场验证。

两份 16 环境配置已设置共用锁目录，可直接执行：

```bash
./bin/dingofs-test-runner plan --environment configs/environments/16-tikv.yaml --config configs/suites/attached/16-tikv.yaml --group cross-node-file-operations --describe
```

READY 表示前提检查通过，SKIP 表示缺少能力，BLOCKED 表示现场检查受阻。plan 成功后使用同样参数将 plan 替换为 run；通过必须以实际报告及清理结果为准。

16 的两份环境配置已固定 `environment.lock.directory: /mnt/disk3/sun-ai/go-auto/output/environment-locks`，本控制机执行不再需要额外 export。其他控制机需使用同一共享存储才能互斥。单独复测双端写用例时，将上述配置改为 `configs/experiments/16-tikv-disjoint-pwrite.yaml`、Group 改为 `disjoint-pwrite`。

## 10 秒最终一致性迁移后的专项结果

新 runner 两次正式复测 `data.truncate_append_visibility` 仍 FAIL。完整时间证据显示 rewrite 最终轮在 10.000474 秒开始，client2 仍返回 32 KiB 全零。基线、截断通过，追加未执行；Group Closed、无清理错误。见[迁移说明及报告](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/cross-client-final-consistency-20261116.md)。迁移前的 23 PASS 不能代替新契约下全套回归结果。

上述两轮使用持续轮询。随后按确认修正：原 Case 每阶段静默等待 10 秒再检查，完全取消早期观察，最新 node16/node17 专项五阶段 PASS。同次对照中，持续读取用例在 rewrite 阶段 FAIL。正式回归的 cross-node-filesystem-semantics 组依次执行静默和持续读取两例，分别记录结果。两种读取时序的现场报告见上面的迁移说明。
