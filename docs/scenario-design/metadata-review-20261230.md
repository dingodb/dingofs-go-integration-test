# DingoFS 元数据基础操作评审与回归提案

2026-12-30 · 源码基线 `f505de7` · 预演环境配置 `40-dingofs`

本文保留实施前的评审快照。正式套件、实测数据与待修问题请看[元数据回归落地记录](metadata-rollout-20261230.md)。

**建议先独立试跑 9 条已有用例，同时跟进改名与删除双成功、恢复后 mtime 错误和 MDS 持久化断言缺口。** 试跑稳定后再把这 9 条并入日常。权限拒绝、双写竞争和故障注入分别安排环境，避免混用账号或把重启带进普通回归。

本次复核了用例注册、执行代码、挂载配置、历史报告及离线计划。没有连接集群，没有修改正式回归、CI 或发布配置。下文的批次和准入条件是评审建议。

## 1. 覆盖范围和统计方法

按用例 ID 与 [功能清单](../generated/functional-coverage.csv) 关联，按 scenario_id 与 [场景清单](coverage.csv) 去重。三模块 ID 无重叠。以下数字是 40 配置的选入数。

| 模块 | 注册用例 | 冒烟用例 / 场景 | 日常用例 / 场景 | 全量用例 / 场景 | 日常增加 |
|---|---:|---:|---:|---:|---:|
| namespace | 42 | 2 / 3 | 11 / 14 | 42 / 53 | 7 |
| attr | 20 | 0 / 0 | 1 / 1 | 20 / 21 | 2 |
| meta-cache | 22 | 1 / 1 | 4 / 7 | 22 / 54 | 0 |
| 合计 | 84 | 3 / 4 | 16 / 22 | 84 / 128 | 9 |

这三个模块共 612 个注册检查，full 和 release 分别有 128 个唯一场景、130 个来源执行项。日常 attr 只有 `xattr.cross_client_visibility`。按设计编号 M01–M28 另统计到 71 条用例，其中 66 条与三模块重合，另 5 条包括万文件清单、tar 和 rsync。故障专项和外部 POSIX 工具另计。请勿将 84、71 相加，或用选入数计算产品覆盖率或通过率。

## 2. 三个审阅方向

| 方向 | 证据 | 决策 |
|---|---|---|
| POSIX 基础语义 | [失败保护](../../internal/cases/failed_operations.go#L26-L90) 已分目录验证 EEXIST、ENOENT、ENOTEMPTY、ENOTDIR，并复查目录、inode、大小和内容。[软链接](../../internal/cases/link_semantics.go#L164-L193) 已有 readlink、lstat、跟随查询和读内容 | 保留已有组合，按能否检出具体错误来拆分断言。优先补覆盖类型冲突、同 inode 改名和属性失败后状态 |
| 并发和持久化 | [同源改名与删除](../cluster40-ttl-review-20261229.md#L9-L15) 的 8 次历史失败中 7 次为旧路径仍可见，1 次为双方都成功。[后续复测](../cluster40-stable25-20261229.md) 未复现双成功，同轮 tar 恢复仍有 mtime 错误 | 立即核对系统调用结果，按各端实际缓存配置检查终态。复测通过仍保留原始失败及版本。单独追踪 MDS 故障触发证据 |
| 回归组织 | [日常清单](../../configs/runs/regular.yaml) 通过 filesystem/file.yaml 的 regression 子集运行。[全量](../../configs/runs/full.yaml#L19-L32) 还选入权限、边界及并发套件。旧文档中部分示例仍指向 file.yaml | 按当前 YAML 解析套件。metadata-p0 在 permission.yaml，namespace-races、namespace-integrity、namespace-parallel 在 namespace.yaml，metadata-boundaries 在 attribute.yaml |

## 3. 第一步，试跑现有 9 条

[可校验清单](metadata-review-20261230.yaml) 按来源分三批，保留现有 Profile 和断言。四条单端、一条双端、四条三端配置。三端配置中部分用例仅由两个角色执行断言。

| 用例 | 主要判据 |
|---|---|
| `fs.cross_parent_lifecycle` | 跨目录移动后旧名 ENOENT，新名保持身份和内容，删除后两目录可清空 |
| `fs.directory_failure_integrity` | 重复 mkdir、非空 rmdir 失败后父子对象及目录集合完整 |
| `fs.failed_operations_preserve_state` | 四个错误码准确，原文件及旁路状态未变 |
| `xattr.lifecycle_matrix` | 创建、替换、列举、删除，删除后取值返回 ENODATA |
| `data.symlink_semantics` | 区分链接与目标，校验链接文本和读取内容 |
| `metadata.readdir_stat_manifest_consistency` | 名称集合正确，逐项 inode 有效且互异，双方分别对照预期清单 |
| `metadata.rename_overwrite_identity` | 覆盖后的目标指向源 inode，原目标身份不再占用该路径 |
| `metadata.unlink_recreate_identity` | 保持旧 FD 时，同名新对象与旧对象分离，旧 FD 仍指向原 inode |
| `metadata.permission_change_visibility` | 两个读端看到 0640 和同一 inode。实际访问授权另测 |

在仓库根目录可重放离线检查。默认环境示例可通过 `--environment` 指定其他兼容配置。

```bash
runner=./bin/dingofs-test-runner
plan=docs/scenario-design/metadata-review-20261230.yaml
"$runner" validate --run-file "$plan"
"$runner" plan --dry-run --run-file "$plan"
```

**离线验证**

validate 识别 3 个选择批次，dry-run 选中 9/9，实际执行 0。9 个场景 ID 都能在 release 找到，均未进入现有 regular。独立运行预计初始化 5 个挂载组，共 8 次初始挂载。

**合入方式**

在 filesystem/file.yaml 增加 `subset: true` 的 metadata-regression 套件，按清单使用原 case/profile 组合，在 regular.yaml 追加该套件。临时等价子套件离线预演保留原 95 个场景，增加 9 个，整个日常由 62 条用例增至 71 条、95 个场景增至 104 个，预计仍为 27 批、42 次初始挂载。三模块日常由 16 条增至 25 条。预演临时文件已移除。避免把 v2 的 cases 筛选段直接粘贴进当前 v1 日常清单，[调度校验](../../internal/config/reviewed_schedule.go#L65-L68) 会拒绝这种混用。

**建议的准入条件**

测试负责人先在受控环境连续试跑三轮，记录版本、配置、种子、首次失败、逐项耗时及回收。每轮 9 条都实际执行，断言通过，挂载和临时资源回收完整。再对合并方案运行日常对照，核对原 95 项未丢失，实测时长在 regular.yaml 现有 180 分钟上限内，并记录新增耗时。若出现产品错误，保留失败并单独跟踪，修复前持续跑专项。禁止通过延长统一等待、删断言或只保留重试结果来获得通过。

## 4. 与试跑并行的 P0 工作

| 责任方向 | 任务和执行方式 | 验收依据 |
|---|---|---|
| Client 与 MDS | 复测 [meta.rename_unlink_race](../../internal/cases/namespace_mutations.go#L241-L272)。复用历史版本和种子，交换双写端角色，保存两端请求区间、RPC ID、errno 和对象标识 | 每轮只有一个成功，另一方 ENOENT。任何双成功立即失败。按现有断言每组八轮至少一轮重叠，逐轮报告实际重叠数。冷端立即、热端按有效 TTL 检查集合、inode、内容。无重叠不能证明竞争通过 |
| Client 与工具测试 | 保留 `metadata.tar_backup_restore` 的历史失败 YFXM31-45439。复用 [时间设置顺序对照](../cluster40-overnight-20261229.md#L127-L133)，对比写后通过 FD 设置时间再关闭、同步后设置再关闭、关闭后按路径设置 | 固定预期时间，在声明精度下核对本端、独立读端和两条硬链接的 mtime。分别记录各阶段差异，最小复现与 tar 集成用例都要复验 |
| 故障测试 | 对齐 [TC-FAULT-DUR-DIR-01](../../internal/cases/definitions/fault/tc-fault-dur-dir-01.yaml#L4-L6) 与 [实际工作流](../../internal/fault/external/workflow_io.py#L250-L264)。目前只发布 final，创建再删除 removed，父目录同步一次，检查指定路径。先建源文件和待删文件，按定义同步文件及初始目录，再独立创建保留文件、改名、删除，最后同步父目录 | 独立挂载在 MDS 恢复后比对精确集合、逐项内容和旧名 ENOENT。注入多余条目、丢失保留文件、错误内容、查询 EIO 四类反例，均须检出。保留同步和重启完成证据 |
| 测试环境与权限 | 将已有 access_revocation、denied_mutations、directory_access_cycle 放入独立身份批次。[历史两轮](../cluster40-overnight-20261229.md#L137) 换非属主后 6/6 通过。运行前记录 UID、主组、附加组和有效映射，双写竞争另用可共同写入的配置 | 验证允许、拒绝、恢复的真实打开和读写结果，拒绝后核对原对象。身份前提不满足应标明环境原因并阻止计为通过 |

故障专项按[后端适用表](../generated/fault-applicability.csv)选择专用环境。上述 MDS 重启项属于 DingoStore 专项。[MDS-002](../../internal/cases/definitions/fault/tc-fault-mds-002.yaml#L37-L66) 在控制面恢复后才做后续变更。要证明重启期间行为，需核对请求与故障窗口确实重叠。要证明重试幂等性，还需关联同一个逻辑请求、提交记录、响应丢失和重试。无法命中时保留无结论。客户端重挂只验证新挂载视图。

## 5. 第二步，按错误模式补测

| 任务 | 先做的最小改动 | 能检出的错误 |
|---|---|---|
| 改名冲突与无操作语义 | 文件覆盖目录、目录覆盖文件、目录移入自身子树分别按 Linux 目标验证 EISDIR、ENOTDIR、EINVAL，核对两侧完整快照。两个硬链接同 inode 改名应成功且保留双名、nlink 和内容 | 错误码正确却破坏原目录，或错误删除别名。先核对 [RenameReplace 的路径跟踪](../../internal/drivers/posix/root_linux.go#L683-L695)，避免测试助手自身丢失源名记录 |
| 时间和链接断言 | [ctime](../../internal/cases/inode_metadata_semantics.go#L74) 现为非递减。确认文件系统精度并跨越时间粒度后检查 ctime 严格增大。将跟随软链接的 inode 与直接查目标的 inode 比较 | ctime 恒定，或同内容但指向不同对象 |
| 扩展属性失败保护 | 对已有键重复 XATTR_CREATE、对缺失键 XATTR_REPLACE，验证 EEXIST、ENODATA，复查原值、相邻键和键集合 | 覆盖已有键、额外生成键、误伤其他键 |
| 真实同组访问 | [当前角色筛选](../../internal/cases/access_publication.go#L50-L55) 只接受映射属主或无关用户。新增非属主同组成员和组外对照，父 GID 与创建者主组不同 | 0640 同组可读、0600 拒绝、恢复后可读，组外始终拒绝。setgid 子项应继承父 GID。chown/chgrp 成功路径另按支持范围和授权身份排期 |
| 重挂后元数据 | 复用 [受控重挂](../../internal/cases/definitions/data/remount_persistence.yaml)，核对改名、删除、硬链接、mode 和 user xattr | 重挂后旧路径复活、链接关系断裂、属性丢失 |

每个新增断言配一个本地反例。路径测试保留固定目录和受限探针，区分测试框架拦截与实际系统调用 errno。外部 [xfstests 清单](../../configs/posix/xfstests_allowlist.yaml) 中 generic/221 和 generic/423 已获准入，generic/633 为候选。单独核实能力与最近结果后再决定是否新增原生时间、特殊文件或属主测试。ACL 沿用现有专项排除范围。
