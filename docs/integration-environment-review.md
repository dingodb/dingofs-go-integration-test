# DingoFS 集成测试环境配置评审与执行方案

2026-12-17 · [v3 字段说明](../configs/environments/README.md) · [设计依据](environment-yaml-final-design.md) · [回归入口](../configs/runs/README.md)

**保留 v3，每套物理集群一份正式清单。日常测试选 Run，环境维护者登记资源，CI 按实际绑定、授权和回收结果判定能否执行与验收。** 本方案不引入新字段，现有集群无需迁移即可开展离线检查。以下在线验收项是运行要求和改进建议，尚未在现场验证。

## 1. 日常选哪个入口

| 目标 | 环境与 Run | 重点核对 |
|---|---|---|
| 开发自测、已有挂载的跨机可见性 | [16 串行回归](../configs/runs/16-tikv-regression.yaml) 自带环境 | 先借用 node16、17 上的挂载，再在 node16 启动动态客户端。只想测已有挂载时选 [Attached 套件](../configs/suites/filesystem/existing-mounts.yaml) |
| 变更后快速验证 | [40](../configs/environments/40-dingofs-DingoStore.yaml) + [smoke](../configs/runs/smoke.yaml) | 确认目标卷、角色和缓存策略 |
| 日常回归 | 40 + [regular](../configs/runs/regular.yaml) | 三台受控客户端主机、共享缓存组和 tar 工具 |
| 覆盖审计、专项排查 | 40 + [full](../configs/runs/full.yaml) | 查看诊断项、能力缺口、节点路由及专项授权 |
| 发布必测 | 40 + [release](../configs/runs/release.yaml) | 校验与 full 的矩阵摘要，必测全部通过且回收确认。另列诊断与能力缺口 |

**日常离线检查**。在仓库根目录运行，切换 40 的任务只需修改 run。16 的串行清单已绑定环境，直接使用最后一条命令。

```bash
r=./bin/dingofs-test-runner
env40=configs/environments/40-dingofs-DingoStore.yaml
run=configs/runs/regular.yaml
"$r" validate --environment "$env40"
"$r" environment inspect --summary --environment "$env40" --run-file "$run"
"$r" plan --dry-run --summary --environment "$env40" --run-file "$run"
"$r" plan --dry-run --summary --run-file configs/runs/16-tikv-regression.yaml
```

看到资源缺失时先核对入口。缺程序或权限找环境维护者，未知用例先核对 Runner 与源码版本。保留原始报错和运行 ID，避免通过降低客户端数量、替换测试模式或跳过场景来获取通过结果。

## 2. 三个视角的取舍

| 视角 | 主要风险 | 评审决策与验收依据 |
|---|---|---|
| 分布式文件系统测试专家 | 同机进程被当作独立故障域，缓存命中掩盖持久化问题 | 检查角色到物理主机的绑定。跨机可见性记录写端同步点和读端缓存状态。持久性专项在约定提交点后用独立冷读端复核内容，未同步写入的崩溃观察单列 |
| 资深测试工程师 | 共享资源被误清、异常恢复失去原始身份、环境漂移难复现 | 同一集群共用锁，保留历史池 ID、端口顺序和目录。按会话核对创建、回收及残留。记录实际二进制和生效配置摘要 |
| 日常测试工程师 | 修改多份 YAML、选错环境、看不懂失败归因 | 每个目标提供固定入口，直接预览挂载、主机与回收边界。新集群用现有 environment init 生成模板，避免维护平行模板 |

两套集群的后端、客户端分布和基础配置不同。比较 TiKV 与 DingoStore 前，核验实际后端并固定版本、角色分布、Profile、数据集、缓存冷热状态和负载。条件不一致时只报告各自回归结果。单个 MDS 地址不足以判定服务端副本数，单机三个缓存成员只能验证进程级成员行为。跨机失效、MDS 切换和网络分区需要另行准备真实拓扑与隔离条件。

## 3. 配置归属与当前决策

| 改动 | 唯一维护位置 | 本次决策 |
|---|---|---|
| 集群身份、SSH、MDS、管理程序、卷、挂载、可用主机、工作根、端口、缓存和 Worker | [环境清单](../configs/environments/) | 保留两份清单。按需登记资源，不从 Attached 推导 Managed 主机 |
| 客户端缓存、预读、写回 | [Profiles](../configs/profiles/) | 基础配置提供起点，保存实际应用后的关键值。核对 40 远端 base_config 与仓库文件，不假设二者自动同步 |
| 客户端数量、使用模式、同机要求、断言 | [Suites](../configs/suites/) | 16 的 Managed 套件明确要求 same-host。只增加 node17 无法获得跨机覆盖，新增跨机组合需单独验证角色绑定 |
| 顺序、并发、节点路由与资源白名单 | [Runs](../configs/runs/) | 沿用现有并发与独占规则。端口余量仅表示候选地址数量 |
| 协调节点、凭据、专项授权 | 控制端及实际执行节点 | 按部署注入，凭据文件仅属主可读写。运行时授权遵循现有专项入口 |

暂缓新增 metadata、capabilities、resources、safety 等 YAML 分区。v3 严格解析，已登记资源可由 inspect 与 plan 核查，实时空闲量需在线探测。以后只有发现无法通过现有信息表达的调度需求，再增加对应字段与校验。

### 需要保留差异的配置

- **环境协调**。16-tikv 和 40-dingofs 分别使用 node16 和 node40，正式清单不再声明锁目录。详见[环境使用状态与恢复](environment-lock.md)。
- **超时**。16 与 40 的健康检查均为 60s，总清理预算均为 5m。16 卸载和停止沿用 2s、10s，40 为 10s、30s。先分别采集普通退出、写回积压和故障恢复耗时。若 16 出现正常退出被过早中断，在受控任务试用 10s、30s，并复核总耗时和残留。若进程卡死，保留现场定位。
- **存储**。现有卷使用 existing，不能从相同的 MinIO 建卷默认值推断卷实际共用对象。仅在 create 且未显式提供 filesystem.s3 时读取 minio.s3。先核对实际卷、桶、权限和删除范围。动态建卷优先独立测试桶，隔离未确认时串行安排涉及共享后端的变更，暂停危险清理。不同环境 ID 的锁无法保护共享后端。详见[文件系统生命周期](filesystem-lifecycle.md)。
- **工作根与缓存**。保留 isolated.existing 的节点身份和目录。新环境使用稳定工作根与按用途分配的专用端口。迁移前停止调度、核对未回收资源，用 environment diff 和两份计划比较绑定。切换失败且无新资源遗留时恢复原清单及锁来源，存在残留时先按原会话恢复。

## 4. 执行与验收

| 阶段 | 检查与判定 | 失败后动作 |
|---|---|---|
| 离线 | validate 通过，inspect 的 resource_check.missing 为空，目标 plan 成功，必选场景、角色与实际目标匹配 | 阻止进入在线阶段，区分配置错误、资源缺失与 Runner 不匹配 |
| 开始执行 | 确认主控锁与节点路由。按所选场景检查卷和挂载身份、程序版本、工作根、端口租约、实际可用磁盘与 inode、缓存成员及授权 | 身份不明、授权缺失或资源不足时阻止相关操作，记录环境原因 |
| 运行中 | 用独立测试目录记录写端、读端、同步点、实际 Profile 和失败证据。进程、磁盘及管理操作限已授权对象 | 断言失败、环境阻塞、能力缺口和诊断观察分开呈现 |
| 结束或中断 | Attached 保留原进程与挂载，借用缓存组保持原状，existing 保留原卷。核对本次客户端、临时挂载、专用实例、租约和测试数据。需要回收的动态卷按策略核验 | 回收不明时停止复用，保留现场并按恢复流程核查。禁止删除锁、批量杀进程或清空整个工作根 |

建议 CI 留存 Runner 摘要、环境与 Run 版本、服务及客户端版本、角色与端点、脱敏生效配置、计划摘要、结果分类和回收证据。已具备的报告字段直接复用，缺项逐步补齐。日志不记录密钥或完整凭据文件。

## 5. 离线复核记录

本次使用仓库 bin/dingofs-test-runner，SHA-256 为 `1e8280611f6fa61ceaa3b2d10c86952e42ec54f2d6ba31fe0caa983cc1d1303a`。两份环境均通过 validate。数据为本次计划快照，后续根据矩阵及场景身份评审变更，避免硬编码数量。

| 计划 | 本次离线结果 |
|---|---|
| 16 串行 | Attached 58 个场景，Managed 32 个场景 |
| 40 smoke / regular | 分别 14、75 个场景 |
| 40 full | 271 个场景，295 个执行项，包含 8 个诊断场景及 7 个能力受限项 |
| 40 release | 256 个断言场景，280 个执行项。另列 8 个诊断和 7 个缺口，未计入通过 |

**反例**。将 16 清单与 full.yaml 搭配，inspect 返回码为 0，但 JSON 列出 6 项缺口，涉及主机数、节点路由与归属、容量池、联合池和借用组。plan 返回码为 2，指出 node40 未注册。CI 必须检查报告内容，并独立运行计划。

以下为 40 全量计划的离线 CI 检查示例，需要 Bash 和 Python 3。它只校验资源匹配和计划生成，发布验收仍需执行 release 并检查回收。

```bash
set -euo pipefail
r=./bin/dingofs-test-runner
e=configs/environments/40-dingofs-DingoStore.yaml
run=configs/runs/full.yaml
"$r" validate --environment "$e"
"$r" environment inspect --environment "$e" --run-file "$run" |
  python3 -c 'import json, sys
missing = json.load(sys.stdin)["resource_check"].get("missing", [])
if missing:
    sys.exit("资源缺口 " + str(missing))'
"$r" plan --dry-run --summary --environment "$e" --run-file "$run"
```
