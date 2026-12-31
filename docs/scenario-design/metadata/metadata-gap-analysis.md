# 元数据覆盖缺口分析

2026-12-30 快照 · [评审口径](metadata-test-strategy.md) · [84 格详细判据](metadata-coverage-matrix.csv) · [补测计划](metadata-p0-plan.md)

**P0 的 53 个单元中，52 个已具备核心断言，1 个仍待长稳取证。** 本轮补强原有 18 个部分覆盖单元中的 17 个。L6 大目录已能采集每轮资源和停压回收数据，专用卷长稳验收仍待完成。用例检错能力与产品实测结果分开统计。

## 判据覆盖

表内“已”表示已覆盖列出的核心判据，“部”表示部分覆盖，“缺”表示无直接断言。优先级与原矩阵一致。层级从左到右依次为基础、异常、多端、并发、恢复、规模。

| 操作 | L1 | L2 | L3 | L4 | L5 | L6 |
|---|---|---|---|---|---|---|
| create | P0·已 | P0·已 | P0·已 | P0·已 | P0·已 | P1·部 |
| mkdir | P0·已 | P0·已 | P0·已 | P0·已 | P0·已 | P1·部 |
| stat / lookup | P0·已 | P0·已 | P0·已 | P1·缺 | P0·已 | P1·部 |
| readdir | P0·已 | P0·已 | P0·已 | P0·已 | P1·已 | P0·部 |
| unlink | P0·已 | P0·已 | P0·已 | P0·已 | P0·已 | P1·部 |
| rmdir | P0·已 | P0·已 | P0·已 | P0·已 | P0·已 | P1·部 |
| rename | P0·已 | P0·已 | P0·已 | P0·已 | P0·已 | P1·部 |
| hardlink | P0·已 | P0·已 | P0·已 | P1·已 | P0·已 | P2·缺 |
| symlink | P0·已 | P0·已 | P1·已 | P2·缺 | P1·缺 | P2·缺 |
| chmod | P0·已 | P0·已 | P0·已 | P1·部 | P1·缺 | P2·缺 |
| chown / chgrp | P1·缺 | P1·缺 | P1·缺 | P2·缺 | P1·缺 | P2·缺 |
| truncate | P0·已 | P0·已 | P0·已 | P0·已 | P0·已 | P1·部 |
| xattr | P0·已 | P0·已 | P0·已 | P1·部 | P1·缺 | P2·缺 |
| 时间属性 | P0·已 | P1·缺 | P0·已 | P1·缺 | P1·缺 | P2·缺 |

| 优先级 | 已覆盖 | 部分 | 缺失 | 合计 |
|---|---:|---:|---:|---:|
| P0 | 52 | 1 | 0 | 53 |
| P1 | 3 | 9 | 11 | 23 |
| P2 | 0 | 0 | 8 | 8 |
| 总计 | 55 | 10 | 19 | 84 |

## 实测证据

2026-12-31 [专项评审](final-review-20261231.md)复核了[最新匹配记录](metadata-overview.md)。full 为 140 通过、8 失败、3 缺证，P0 为 130 通过、8 失败、3 缺证。复测应从当前 [11 条复测入口](metadata-retest.csv)选取，历史换序失败另行保留。

### 12 月 30 日早期验收快照

[映射表](metadata-case-mapping.csv)覆盖 106 个正式 Case、151 个去重场景。smoke 选入 4 条用例的 5 个场景，regular 选入 28 条的 34 个场景，full 和 release 均包含这 151 个场景。按三个元数据模块单独计数为 97 条、141 个场景，其他 9 条跨模块用例提供 10 个场景。不能用这些场景数除以 84 个评审单元。

[40-dingofs 本轮验收](../metadata-acceptance-40-20261230.md)的新增及补强场景 7/7 通过。将复测纳入[历史执行记录](metadata-history.csv)后，共 559 条记录，542 条匹配当前计划，涉及 128 个 RunID。按场景取最近完成的匹配记录，**142 个 PASS，6 个 FAIL，3 个无匹配记录**。按环境、场景 ID、Case、Profile、定义摘要与执行契约摘要匹配。产品构建、主机顺序与实际挂载参数仍需核对原报告。

**本轮综合结果保留任一角色顺序的失败。** 换序后 meta.cross_parent_replace_read 通过，当时只看最近一次结果会漏掉原序失败。合并两种顺序后，以下前六项为已知问题复现。仅 meta.swap_layered 待排查，尚未确认新增缺陷。

| 本轮失败场景 | RunID 前缀 | 失败检查及判断 |
|---|---|---|
| meta.rename_unlink_race | bdb906ed | [YFXM31-45444](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45444)。交换角色首轮双成功，重叠 4,871,242 ns。删除 RPC 返回 ENOT_FOUND，客户端返回成功 |
| meta.unlink_unlink_race | 1fc74026 | 同 [16-tikv MC-01](../metadata-atomic-20261230.md) 关联 YFXM31-45444。两端删除同一名称都成功，重叠 3,436,642 ns。node40 的删除 RPC 同样返回 ENOT_FOUND |
| xattr.namespace_mutation_matrix | 07708511 | [YFXM31-45446](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45446)。已有键 CREATE 成功并覆盖原值，缺失键 REPLACE 成功并多出 user.missing。需同时复核 errno 和状态 |
| meta.cross_parent_subtree | a7023cf9 | 预热端仍可从旧路径查询子树并读取文件，冷端正确。暂关联 [YFXM31-45440](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45440)，同根因待确认 |
| meta.cross_parent_replace_read | 34544671 | 原序参与端终态仍可读旧源 4096 字节，换序 cba9a9f9 通过。复验必须包含原序 |
| metadata.tar_backup_restore | e212f306 | [YFXM31-45439](../../cluster40-stable25-20261229.md)。硬链接 mtime 期望 1700000000，实测 1798613595，需复核时间设置与别名关系 |
| meta.swap_layered | 52d3cc0c | 预热首读出现额外 GET，未执行替换。需核对流量归属及缓存路径 |

[首轮实测记录](../metadata-rollout-20261230.md)和[夜间记录](../../cluster40-overnight-20261229.md)保留早期证据。data.held_alias_rename 的历史失败仍可在映射表追溯。

缺证的三个原配置为 metadata.access_revocation、metadata.denied_mutations、metadata.directory_access_cycle。独立身份直接启动同版客户端已 3/3 通过，但启动方式改变了场景 ID，未计入原配置通过数。[本轮逐项表](../metadata-acceptance-40-20261230.csv)记录了原始启动受阻及专项明细。

<details>
<summary>验收前的六条失败证据</summary>

| 验收前失败场景 | RunID 前缀 | 失败检查及判断 |
|---|---|---|
| meta.rename_unlink_race | 7b2c43c4 | 已确认关联 [YFXM31-45444](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45444)。检查项 `atomic`。互换写端首轮双成功，重叠 4,907,536 ns。删除 RPC 返回未找到，客户端返回成功。不能据此认定两个服务端提交都成功。16-tikv 的 [MC-01 双端删除](../metadata-atomic-20261230.md) 也关联此缺陷 |
| xattr.namespace_mutation_matrix | e9220058 | 已确认关联 [YFXM31-45446](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45446)。已有键 CREATE 成功且覆盖原值，缺失键 REPLACE 成功且多出 user.missing。需同时修复 errno 和状态 |
| meta.cross_parent_subtree | 4eb8acad | `hot`。预热端仍可列、查、读源树，冷端正确。16-tikv [追加诊断](../../cluster40-16-cross-parent-20261230.md)确认枚举新父后旧路径从 ENOENT 恢复可读，定位为客户端目录项缓存一致性缺陷。暂关联 [YFXM31-45440](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45440)，同根因待确认 |
| meta.cross_parent_replace_read | cd25f051 | `peer`。参与端终态仍能 stat 源路径。该项证据针对终态，不能直接认定覆盖过程破坏原子性 |
| metadata.tar_backup_restore | f2457502 | `archive-manifest`。硬链接 mtime 期望 1700000000，实际 1798603097。需分别验证时间设置顺序及别名 |
| meta.swap_layered | e361a51d | `warm/first`。预热取证失败，尚未证明替换后返回旧数据。先核对流量归属、缓存命中及环境干扰 |

</details>

## 本轮核查重点

1. [目录重建](../../../internal/cases/metadata_directory_reuse.go)分别预热不存在的路径和两个空目录，验证新建、删除、原名重建。冷端首次检查，预热端在约定窗口后复查。新目录内的标记文件可以识别旧代，允许 inode 回收复用。
2. [变更中遍历](../../../internal/cases/readdir_mutation.go)保留控制端扫描与变更请求的重叠区间。无重叠时证据不足。最终一致模式放宽过程页形态与重复项检查，停写后仍核对精确集合、类型、大小和内容。
3. [单端基础](../../../internal/cases/metadata_single.go)与异常场景独立运行。设时按纳秒检查两个字段及交替省略，显式 chown 或 chgrp 的六格仍缺失。创建权限、组继承与改属主分开评审。
4. [目录恢复](../../../internal/fault/external/workflow_io.py)增加跨父覆盖、硬链接、截短和逐路径属性。恢复后先由 fs2 只读复核，再由控制端比较卷外基线，通过后单独发起再扩展检查。[79 专项](../metadata-rollout-20261230.md)旧版结果不能为新增检查提供证据。
5. [万文件清单](../../../internal/cases/metadata_manifest.go)有 40 环境通过记录。[双挂载分页](../../../tests/metadata_scale_real_linux_test.go)仍需目标环境完成十万、百万和 24 小时运行，核对客户端 PID、增长预算及回收。单机文件系统自测只验证程序行为。
