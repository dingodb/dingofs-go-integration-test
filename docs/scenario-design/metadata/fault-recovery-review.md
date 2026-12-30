# 元数据持久化与故障恢复联合评审

2026-12-30 · 测试工程基于 f505de7 的当前工作树 · dingofs-chaos-tool v5.2，ff1b9abf90947f6c7f4c4f01f38a3fd421c03303，与[依赖锁](../../../configs/dependencies.yaml)一致。

**[79 首轮验收](fault-79-20261230.md)整体未通过。** 正常重挂和定向重启通过，客户端强杀首次失败、补跑通过，MDS 强杀恢复后目录时间属性不同。 [复核记录](l5-evidence-79-20261230.csv)覆盖 5 种配置、7 次执行。P0 的 47 格均已有核心检查，不能据此判定产品通过。下表仅统计代码检查能力，配置级实测结果单列。详见[四种配置与离线验证](../../fault-workflow-go.md#元数据恢复首批验证)。

## P0 验收复核

2026-12-30 依据工作区 79 环境重新展开 [21 条元数据故障计划](../../../configs/specials/fault/suites/metadata.yaml)，另行展开正常重挂与 MDS 请求改道。47 个 P0 验证目标复用 4 个用例 ID、5 种配置。下表保留每次结果，同一工作流的失败不能直接归于所有关联操作。

| 配置 | 目标数 | 79 实测 | 判定 |
|---|---:|---|---|
| 正常重挂 | 10 | SH3STM5M，8/8 | 通过，使用 `--remount-control` |
| 客户端强杀 | 10 | RLZN64AX，8/11。EH6JDDPP，11/11 | 首轮 s09 失败，补跑通过，保留失败 |
| MDS 定向重启 | 10 | GNCG5TVR，8/8 | 通过 |
| MDS 强杀 | 10 | PPOWCSCC，12/15 | s13 时间属性摘要不一致 |
| MDS 请求改道 | 7 | IUVOY4WW 旧版 s07b 超时。YTZDAKY4 新版 13/19 | 7 项 RPC 证据齐全，独立读端 s10b 失败 |

逐份核对 RunID、计划摘要、工作流、执行契约、环境契约、修订和步骤顺序。6 份与当前计划匹配，3 次通过、3 次失败。旧版请求改道的工作流与执行契约不同，单独保留。7 份最终报告均确认 WorkflowReleased，旧版改道经过显式恢复。仅使用现有报告，未再次注入。持续变更时强杀 MDS 的 DUR-META-02 另见[专项记录](crash-consistency.md)，不能用静态重启结果代替。

## 首轮盘点范围

[109 条用例和工具绑定](fault-inventory.csv)来自 [all](../../../configs/specials/fault/suites/all.yaml)、[适用表](../../../internal/fault/external/applicability.yaml)和双环境计划。全量表用于查找可复用能力，含缓存、S3 等非元数据用例。

| 环境 | 计划结果 | 限制 |
|---|---|---|
| 79-dingostore | 105 条，80 条 Go 工作流、25 条原生 | TC-FAULT-DUR-NODE-01 禁止机器重启，TC-FAULT-BACKEND-FAULT-03 禁止实跑。其余仅完成计划展开 |
| 40-tikv-plan | 4 条，仅规划 | 计划只给适用信息。工具绑定从 workflows.json 静态提取，不能外推至 16-tikv |

106 条有工具绑定，去重后 69 组 plan 文件与 scene 名在锁定版本中存在。两条 S3 非法配置和一条隔离缓存容量场景无外部绑定。名称存在不能证明现场目标、权限或恢复成功。

## 分工与源码依据

Go Runner 负责挂载、角色、业务时序、断言与资源释放。[工作流](../../../internal/fault/external/workflows.json)由 `--workflow-go` 选择，历史执行器不自动获得新增检查。工具侧路径相对 dingofs-chaos-tool 仓库。其 `common/lifecycle.py` 负责 precheck、注入、状态、租约及恢复，Runner 记录执行归属并编排恢复。受管进程的替代实例由 Runner 拉起，工具验证。未确认恢复须保留 pending 及原始证据。

| 类型 | 复用入口，编号均省略 TC-FAULT- | 结论与缺口 |
|---|---|---|
| 正常重挂 | stop_and_umount_clients、mount_clients | DUR-DIR-01 增加 --remount-control，单独报告无注入对照 |
| 客户端强杀 | CONSISTENCY-009、010，chaos_scripts/managed_process.py | 009 校验发布目录、文件清单、内容和 nlink，010 关注负目录项。009 追加独立子目录，比较同一同步边界和跨挂载身份基线 |
| MDS 定向重启 | DUR-DIR-01，chaos_scripts/targeted_mds_restart.py | fs1 准备，mds2 重启，fs2 验证。工具调用受管 restart --force，不能据此宣称优雅退出 |
| MDS 强杀 | DUR-DIR-01-EXT，chaos_scripts/metadata_host_process_fault.py | 单实例 KILL，恢复后重新挂载再验证。metadata_host_40 是别名，按 [checkTargets](../../../internal/fault/external/config.go) 对照实际主机 |
| MDS 切换 | EXTERNAL-CHAOS-006、008、030 | 防火墙隔离或丢响应只能制造切换条件。须确认请求原服务端、实际接管端及接管期间成功请求。架构不支持时单列不适用 |
| 存储故障 | DUR-STORE-01、TIKV-FAULT-01/02/03/05 | Store 的 fdatasync 数据读回仅为部分证据。TiKV 工具含 tikv_process_fault.py、tikv_network_loss.py，独立评审副本恢复 |
| 网络故障 | EXTERNAL-CHAOS-005、006 | 明确方向、端口、命中规则与解除证据。业务在解除后成功无法证明故障期间已切换 |

## 覆盖判定

[91 格明细](fault-recovery-matrix.csv)沿用讨论中的 13 项操作与 7 类事件，含正常重挂对照。该表细化原 84 格矩阵的恢复层，不能相加。一个工作流可覆盖多格。优先级为建议值。

| 优先级 | 已实现 | 部分 | 待补 | 合计 |
|---|---:|---:|---:|---:|
| P0 | 47 | 0 | 0 | 47 |
| P1 | 0 | 9 | 35 | 44 |
| 合计 | 47 | 9 | 35 | 91 |

[第二批](mds-switch.md)新增的 7 格按客户端请求改道口径统计。79 首轮 s07b 超时。功能复验 7 项均取得改道成功证据，fs1 复核旧目标别名属性失败，整组未通过。

已实现表示找到跨事件的准备、恢复及核心断言。部分表示只覆盖部分条件。待补表示本轮未找到满足该契约的直接证据，可参考编排列仅供复用。MDS 切换、网络、存储按故障族举例，不能向族内所有注入类型外推。[旧版 79 重启](../metadata-rollout-20261230.md)仅验证当时的文件集合和内容。当前扩展工作流没有据此标为实测通过。

[业务代码](../../../internal/fault/external/workflow_io.py)中 directory_boundary 对初态和变更后分别同步父目录，检查目录集合及 ENOENT。recovery_objects 检查跨父覆盖、硬链接和截短。[控制端](../../../internal/fault/external/workflow_steps.go)比较卷外摘要，通过后才发起 reextend 并验证零尾。

- 普通 source → final 增加改名前后对象身份检查，跨父覆盖已比较原 inode。恢复后比对卷外摘要。
- UID/GID、mtime、ctime 已进入摘要，未执行显式改属主或设时。目录 fchmod 有固定值检查。普通文件 chmod 与目录权限分开扩展。
- 新增 recovery_xattrs 在故障前同步两代属性，恢复后核对键集合、值和删除 errno。建议保留逐路径字段明细，便于定位摘要差异。

## 补测顺序与验收

| 批次 | fault 开发与验证 | 工具侧 |
|---|---|---|
| P0 A 已开发 | 保存改名前 inode，覆盖同内容换 inode 反例。抽取共用准备、只读验证、再扩展步骤。正常重挂先验证，随后用 DUR-DIR-01、EXT 分开取证 | 复用两种 MDS 动作，分别核验实例身份变化和 KILL 命中 |
| P0 B 已开发 | 对同一键分别验证 xattr 新增、更新、删除，保留未变键。纳入正常重挂、客户端强杀及两种 MDS 事件。用受管客户端退出重挂补齐其余操作，保留原 009 语义 | 复用 managed_client_sigkill，核对旧进程退出和新挂载归属 |
| P0 C 已开发 | 对 create、mkdir、unlink、rmdir、rename、覆盖、truncate 采集切换前后服务实例和请求证据 | [006 专项](mds-switch.md)验证客户端请求改道，未验证服务端角色变更 |
| P1 | 补符号链接、显式属主及时间修改，再按后端和网络方向分别扩展。身份权限不满足时记受阻 | TiKV 独立环境接入与恢复核验，不沿用 DingoStore 结论 |

每批先有合法样本和可检出的反例。恢复后先只读检查，再允许修改。无故障命中证据、无独立视图、清理失败均不能通过。未同步操作和故障中响应丢失另列允许结果，不套用已同步的唯一终态。

## 离线复核

在仓库根目录构建后执行下列命令。两份 matrix 按 Applicable 筛选后与 plan 的 ID 集合逐一比较。TiKV 的 PlanOnly 必须为真。

```bash
set -eu
out=$(mktemp -d)
go build -buildvcs=false -o "$out/runner" ./cmd/dingofs-test-runner
for env in 79-dingostore 40-tikv-plan; do
  set -- --workflow-go --environment "configs/environments/dedicated/$env.yaml" --chaos-tool-path "$(realpath ../dingofs-chaos-tool)"
  "$out/runner" fault matrix "$@" > "$out/$env.json"
  "$out/runner" fault plan "$@" --suite configs/specials/fault/suites/all.yaml > "$out/plan-$env.json"
done
go test -buildvcs=false -count=1 ./internal/fault/...
```

本轮两个包均通过。另单独复核 TestDirectoryBoundaryRejectsIncompleteRecovery、TestDirectoryEvidenceRequiresOriginalIdentity、TestWorkflowRecoveryGuards，三项通过。未执行集群预检、故障注入或真实恢复。
