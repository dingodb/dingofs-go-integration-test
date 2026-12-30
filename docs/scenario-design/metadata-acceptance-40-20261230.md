# 40-dingofs 元数据 P0 验收记录

2026-12-30，北京时间。[逐项证据](metadata-acceptance-40-20261230.csv) · [复测计划](metadata/metadata-p0-plan.md) · [用例映射](metadata/metadata-case-mapping.csv)

**整体未通过。** 新增及补强的 7 项全部通过。验收前[复测清单](metadata-acceptance-40-targets-20261230.csv)的 37 个场景中，34 个按原场景 ID 完成。计入 3 次角色互换共 37 次执行，按场景去重且任一顺序失败即保留失败，27 项通过、7 项失败。其余 3 个权限场景在直接启动同版客户端的独立身份配置下通过，原始启动方式缺证。未做故障注入或大目录长稳。

**7 个失败场景中，6 个为已知问题复现，1 个待排查。** 以下分类来自验收后的确认。用[40 集群报告规则](../../configs/ci/cluster40-known-issues.yaml)离线回放了 7 个失败实例，6 个命中。原始报告和退出码保持不变。详见[逐项证据](metadata-acceptance-40-20261230.csv)的“验收后分类”和“关联编号”列。

| 分类 | 场景 | 已确认的关联 |
|---|---|---|
| 已知问题复现 | `meta.rename_unlink_race`、`meta.unlink_unlink_race` | [YFXM31-45444](../cluster40-rename-unlink-20261230.md) |
| 已知问题复现 | `meta.cross_parent_subtree`、`meta.cross_parent_replace_read` | 暂无确认编号，分别按场景跟踪 |
| 已知问题复现 | `xattr.namespace_mutation_matrix` | [YFXM31-45446](../cluster40-16-xattr-20261230.md) |
| 已知问题复现 | `metadata.tar_backup_restore` | [YFXM31-45439](../cluster40-stable25-20261229.md) |
| 待排查 | `meta.swap_layered` | 预热首读的对象 GET 增量异常。目录替换尚未执行，暂不能认定为新增产品缺陷 |

本轮审计 21 份报告，包含一次启动受阻的记录。共 64 次挂载，均已回收。共有 33 次执行通过、7 次执行失败。启动受阻不计入已执行任务。

| 批次 | 通过 | 失败 | 受阻 | 挂载回收 | 说明 |
|---|---:|---:|---:|---:|---|
| 新增与遍历 | 7 | 0 | 0 | 12 | 单端、三端与双端四个配置 |
| 历史复测及补测 | 3 | 5 | 0 | 15 | 六个历史失败、硬链接异常与目录竞争 |
| 角色互换 | 2 | 1 | 0 | 6 | 已在复测批次出现，单独保留 |
| 追加竞争 | 7 | 1 | 0 | 3 | M30–M37 |
| 非属主首次准备 | 0 | 0 | 1 | 0 | 首批挂载前中止，另两项未调度 |
| 非属主独立配置 | 3 | 0 | 0 | 6 | 直接启动同版客户端，单独取证 |
| 时间与截断 | 2 | 0 | 0 | 4 | ctime 和带种子的混合截断 |
| 元数据缓存 | 9 | 0 | 0 | 18 | 独占远端、本地写回及共享远端 |

## 新增和补强的正式场景

**7 项全部通过，29 步、45 个检查项通过，12 次挂载全部释放。** 覆盖单端基础与失败保护、三端目录缓存失效和四种双端并发遍历配置。Runner 的执行编号为 `2784d147ee2b838e35eee1928177a4a3`。使用临时托管挂载，节点为 10.220.32.40、41、42。客户端 `main-1c98d6ee1`，MDS `main-1c98d6e`，种子 1。应用层负载按各自工作流派生。

| 用例或配置 | 检查项 | 结果与关键证据 | RunID 前缀 |
|---|---:|---|---|
| fs.metadata_single | 6 | 空目录、硬链接引用、相对软链接跨父移动、改权限、显式纳秒设时与保留省略字段、截断归零再扩展均通过 | a72a05da |
| fs.metadata_errno | 15 | 基线及 7 次失败的 errno、失败后完整性均通过。首次和重复删除缺失名称都返回 ENOENT | a72a05da |
| meta.directory_reuse_visibility | 4 | 写端结果、第三端首查和预热端到期查询均正确。新目录标记与身份匹配，已删除目录不可列举 | a72a05da |
| 遍历，无缓存且 stage 开启 | 5 | 首对重叠 978,586 ns，最终校验通过 | 721efcdc |
| 遍历，本地读缓存 | 5 | 首对重叠 1,276,037 ns，最终校验通过 | 4c5a7386 |
| 遍历，共享远端缓存 | 5 | 首对重叠 1,167,248 ns，最终校验通过 | 4c5a7386 |
| 遍历，本地写回 | 5 | 首对重叠 1,043,501 ns，最终校验通过 | 4c5a7386 |

每种 `meta.readdir_mutation` 配置先创建 500 个文件，然后执行 200 轮改名、删除和创建，另一端按 128 项分页扫描。重叠时间取报告中两次请求最早结束时刻减去最晚开始时刻，只能说明控制端观察到同时在途。停写后独立检查集合与字节。

## 历史失败复测和双写端角色对照

同一场景只要本轮有一次失败，就按失败列示。复测批次原序为 40、41、42，交换序为 41、40、42。换序时只调整 integration 参与端的角色，保留 node40 独占锁、卷、种子、客户端及 MDS 构建。六个历史失败均再次出现。

| 场景 | 原序 | 交换序 | 关键观察 |
|---|---|---|---|
| meta.rename_unlink_race | 通过 4efc29a7 | 失败 bdb906ed | 原序 8 轮均为改名 ENOENT、删除成功。交换后首轮双成功即停止 |
| meta.cross_parent_replace_read | 失败 34544671 | 通过 cba9a9f9 | 原序并发检查通过，终态参与端仍能 stat 并读取 from/item-0 的 4096 字节，写端和冷端通过 |
| meta.cross_parent_subtree | 失败 a7023cf9 | 未选 | 移动后约 10 秒，预热端仍从 left/tree/item 读取 4096 字节，冷端对旧路径返回 ENOENT。参见[独立诊断](../cluster40-16-cross-parent-20261230.md)。暂关联 [YFXM31-45440](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45440)，同根因待确认 |
| xattr.namespace_mutation_matrix | 失败 07708511 | 未选 | [YFXM31-45446](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45446)。对已有 user.middle 做 CREATE 应返回 EEXIST，实际成功并将 1 字节改成 10 字节。对缺失 user.missing 做 REPLACE 应返回 ENODATA，实际成功并多出该键 |
| metadata.tar_backup_restore | 失败 e212f306 | 未选 | 解包完成，约 10 秒后独立读端核对硬链接 mtime，期望 1700000000，实测 1798613595 |
| meta.swap_layered | 失败 52d3cc0c | 未选 | 预热首读观测 remote_bytes 增加 4096、命中 1、未命中 0、local_bytes 增加 0，但对象 GET 同时增加 4096，违反[首读判据](../../internal/cachepath/joint.go)。未执行替换，仍需核实流量归属 |
| fs.hardlink_failure_integrity | 通过 a7023cf9 | 未选 | 目标已存在和源缺失的错误码与源、目标状态检查通过 |
| meta.rmdir_create_race | 通过 4efc29a7 | 通过 bdb906ed | 原序 8 轮创建成功且删除 ENOTEMPTY，交换后 8 轮删除成功且创建 ENOENT。两侧均检查终态 |

### 同源改名与删除的双成功证据

与 [YFXM31-45444](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45444) 的[历史分析](../cluster40-rename-unlink-20261230.md)一致。RunID 为 `bdb906ede174726729d86b699343a9c9`，实例 `f297c5de9b5537c87749a61bd181e351`。见[逐轮请求区间](metadata-acceptance-40-races-20261230.csv)。

- 14:55:38，源 inode 为 1130192420237693136。node41 的事件 58 将 src-0 改为 dst-0，node40 的事件 42 删除 src-0。两个调用 errno 均为 0。控制端请求重叠 4,871,242 ns。
- 远端该次会话的 FUSE 访问日志显示改名和删除均返回 OK。node40 客户端日志中，UnLink 请求 `1798613738243450164` 指向 10.220.32.42:26900，fs_id 为 10078，parent 为 1127254525168157493，名称为 src-0，RPC 返回 `ENOT_FOUND`。该响应和应用所见删除成功不一致。现有证据不能证明服务端两次提交均成功。
- Runner 的失败日志摘录未包含这次 UnLink。上述 RPC 证据来自本轮受管客户端原会话目录中同一请求的日志，重复打印只算一次。按首次请求、重试及服务端请求编号复核错误转换逻辑。

## 追加的 8 条竞争用例

[16-tikv 专项](metadata-atomic-20261230.md)中的 8 条新增用例在 40-dingofs 执行，RunID 为 `1fc74026ac35f67912c82ed1206bf51c`。7 条通过，双端删除同一名称失败。

| 操作 A 和 B | 实际返回组合（A，B） | 结论 |
|---|---|---|
| 同名双删除 | 第 1 轮（成功，成功），随后停止 | 失败。客户端事件 50 和 34 重叠 3,436,642 ns，第三端已查不到 mc-0 |
| 同源双改名、同名双删空目录 | 各 8 轮（ENOENT，成功） | 通过。只观察到 B 胜出 |
| 改名覆盖与创建 | 8 轮（成功，成功） | 通过。创建后被改名覆盖是合法次序 |
| 独占重建与删除 | 6 轮（EEXIST，成功），2 轮（成功，成功） | 通过。核对名称映射和对象代次 |
| 建硬链接与删除源 | 8 轮（ENOENT，成功） | 通过。未观察到先建别名的分支 |
| 撤权与打开读取 | 8 轮（成功，成功） | 通过。竞争期间均得到完整内容，撤权终态均拒绝，恢复后内容正确 |
| 双端更新同一 xattr | 8 轮（成功，成功） | 通过。核对最终值为一个完整版本 |

双端删除的实例为 `3c6b135a225949cc12403c9e4284b3d0`。14:58:29，两个节点的 FUSE 日志均对父目录 1129198461726140655 下的 mc-0 返回 OK。node40 会话中的 UnLink 请求 `1798613909415208770` 访问 10.220.32.42:26900，响应为 `ENOT_FOUND`。与改名和删除竞争一起复查客户端如何处理删除未找到。上述两个用例都在第一组非法结果处停止，不据此估算失败概率。

逐轮表使用控制端事件的起止时间。撤权与读的读区间从首次读请求开始，覆盖同一路径的 EOF 检查。表内记录的 errno 是首次读请求结果。三端目录覆盖读另见对应流程报告。


## 非属主、时间和截断

- 复用 40 集群的 node41 和 node40-sunjj。写端 UID/GID 为 1003，读端为 1006，附加组不交叉。首次用默认 dingo 启动器时，读取端账号的活动组件与指定客户端不一致，Runner 拒绝启动。RunID 前缀 7b6eb88f，未派发业务调用。未变更用户的活动组件、登录配置或常驻挂载。
- 按历史权限专项的做法，使用两端相同路径下的独立临时程序直接启动。两侧 SHA-256 均为 `35d73abd13fab3eb213eceb170167a9ce6e4937ea1e7c1361720f568e48111b0`。因启动方式变更，三个场景 ID 均不同，结果单列。事后临时程序副本已核对并移除。
- 文件访问撤销及恢复（a4d5ab9c）、非属主修改拒绝（69329336）、目录权限撤销与恢复（0a097e98）共 20 个检查项通过。非属主 fchmod 返回 EPERM，写入、改名、删除被拒绝，双端复核通过。
- 读端关闭 FUSE 元数据缓存的 ctime（d5184f3e）和无缓存混合截断（f6548a97）均通过。后者对两轮缩短、扩展、文件内覆盖和超 EOF 回写逐次验证，最后检查补丁截去再扩展的结果。

## 元数据缓存配置

9 个 `meta.remote_metadata_matrix` 场景通过，共 162 项检查，18 次挂载全部回收。独占远端 1 项（1bf13709）、本地写回 5 项（ebf8c749）和共享远端 3 项（776b70e6）分别验收创建、覆盖、截断与改名等阶段。窗口后的元数据检查通过不能证明分层缓存预热读路径正确，`meta.swap_layered` 的失败独立保留。

## 验收范围与复核

使用当前工作树编译的 Go Runner，按 `configs/environments/40-dingofs.yaml` 管理客户端，集成卷为 `dingofs-devtest40-minio-bj`。复测使用原套件与 Profile。缓存与随机变更套件筛选指定配置后逐一比对原场景 ID、定义及契约摘要。未运行完整的 full 或 release。历史匹配表的“最近结果”按时间取一条，同一场景换角色后的通过不能关闭原序失败。复验失败时须对照本报告中的节点顺序。

[原始选择](metadata/metadata-p0-followup.yaml)的 7 个场景可在仓库根目录复跑。对其他结果，逐项表中的 RunID 对应执行机 `output/runs/<RunID>/` 下的 report.json、事件文件和诊断记录。CSV 中按 Run 统计的挂载、回收与审计数量在同一 Run 的多行重复，合计时按 RunID 去重。旧任务存在停机后文件发生变化的保留提示，保留记录供排查。

```bash
work=$(mktemp -d)
go build -buildvcs=false -o "$work/runner" ./cmd/dingofs-test-runner
"$work/runner" run --keep-report --lock-wait 3m --strict-coverage \
  --environment configs/environments/40-dingofs.yaml \
  --run-file docs/scenario-design/metadata/metadata-p0-followup.yaml
"$work/runner" audit --report output/runs/a72a05da03e41e0df4ec3d7161b54a61/report.json
```

**未验收项**。40-dingofs 是常规集成环境，[故障驱动](../fault-testing.md)没有为该部署提供可实跑的专用清单。40-tikv-plan 是另一环境的离线配置。未重启或强杀 MDS。当前没有为本次任务分配同机双独立挂载的专用卷和客户端资源预算，未执行十万、百万文件或 24 小时长稳测试。L5 的真实恢复和 L6 的资源回收仍需专项证据。
