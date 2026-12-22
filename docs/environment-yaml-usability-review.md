# 环境 YAML 易用性复核

> 本文记录 v2 下的维护实验。后续决策见[环境 YAML 最终设计](environment-yaml-final-design.md)，正式入口已升级到 v3。

2026-12-16 · [16-TiKV](../configs/environments/16-TiKV.yaml) · [40-dingofs-DingoStore](../configs/environments/40-dingofs-DingoStore.yaml) · [原简化方案](environment-yaml-simplification.md)

**推荐保留一套环境一份 v2 清单，同一份清单可登记已有挂载、可启动客户端或两者。** 套件的每个测试组合选择使用方式。新增场景先确认现有资源能否满足需求，只有物理资源或访问条件发生变化时才改清单。

上版低估了从简写切换到完整写法、查找继承值和判断操作范围的成本。以当前两套环境为依据，优先改进配置导引、主机绑定预览和跨模式校验，暂缓 `slots` 和 `attached_defaults`。以下是离线实验和设计建议，正式清单与 Runner 未改动。

## 1. 同一台机器可以同时提供两种能力

[16 的串行回归](../configs/runs/16-tikv-regression.yaml)只引用一次环境，依次选择[已有挂载套件](../configs/suites/filesystem/existing-mounts.yaml)和[动态客户端套件](../configs/runs/16-tikv-regression.yaml)。两种方式共用环境 ID 和锁。可以在清单中同时声明两种能力，串行执行不等于允许两个任务并发操作同一环境。

| 使用方式 | 16 集群的实际绑定 | 管理范围 |
|---|---|---|
| Attached | `client1` 借用 node16 的挂载，`client2` 借用 node17 的挂载 | 可以读写和清理本次测试数据，保留原挂载及客户端进程 |
| Managed | 套件声明 `client_placement: same-host`，需要时在 node16 创建 1～3 个独立客户端 | 管理本次创建的客户端、挂载和工作目录。仍使用已有文件系统 |
| 仅测缓存成员 | 同一 Managed 套件还有 8 项无需客户端 | 仅管理本次分配的专用缓存成员，借用组不回收 |

**更换 node17 的已有挂载路径时，只改 `clients.attached.client2.mount`。** Managed 下的 `client2` 属于另一个测试组合，仍由 node16 动态创建。不要从已有挂载名单自动推导可启动客户端的主机，也不要在资源缺失时自动切换使用方式。

### 按维护动作查字段

| 操作 | 应修改的位置 | 要注意的影响 |
|---|---|---|
| 机器登录地址或 SSH 端口变更 | `hosts.<名称>` | 复核引用该主机的挂载、动态客户端、缓存和 Worker。监听地址可能走独立网卡 |
| 接入已有挂载 | `clients.expected_mount`、`clients.attached.<角色>` | 每个角色明确主机与路径。按需填实际配置文件及指标端口 |
| 新增动态客户端能力 | `mds`、`filesystem`、`dingo_binary`、`clients.managed_hosts`、`clients.settings` | 主机顺序影响角色分配。工作目录与已有挂载隔离。多客户端要规划端口 |
| 调整清理预算 | `clients.settings.lifecycle.cleanup_timeout` | [两种方式都会读取](../internal/config/environment_file.go#L338)。健康检查、卸载和停止超时用于动态客户端 |
| 切换已有挂载与动态客户端 | Suite 的 `environment_profiles`，Run 负责选择套件和顺序 | v2 公共清单不设全局 `mode`。使用已有挂载写 `mode: attached`。动态组合可以显式写 `mode: managed` |
| 增加缓存或节点本地专项 | 按需补充 `remote_cache` 或 `workers`，Run 指定节点及允许的资源 | 进程故障、磁盘夹具和文件系统管理仍需各自授权 |

## 2. 比较配置成本

| 维护任务 | 保留 v2 完整资源条目 | 上版两种简写 | 判断 |
|---|---|---|---|
| 单独改 slot2 端口 | 修改一个值 | 修改一个值 | 操作成本相同 |
| 三个成员一起换主机和监听 IP | 改三个成员，共六个值 | 修改共享的两个值 | 整池迁移时 `slots` 有优势 |
| 仅把 slot2 换到另一台主机或独立磁盘 | 修改该成员 | 按上版互斥规则，整池从 `slots` 改回 `nodes` | 单成员变更时原结构更稳定 |
| 修改两台相同挂载的公共路径 | 修改两个值 | 修改一个默认值 | 共享改动有收益 |
| 排查 node17 采集的配置文件和端口 | 查看 `client2` 一处 | 对照默认值和角色覆盖，还要区分空值与未设置 | 当前只有两个挂载，建议逐个写清 |

两份清单共 112 个显式值。省略与框架一致的 SSH 端口、SSH 连接超时、文件系统超时后剩 100 个。继续引入两项简写可降到 85 个，但只覆盖 5 个专用池中的 2 个和一对已有挂载。后续有大量同构节点时，可先用生成工具输出完整 v2 条目，评估实际编辑成本后再决定是否扩展语法。

保留字段含义和分区注释。简单列表可以单行写，有多个路径或覆盖项的节点用分行格式。默认值必须有文档和回归测试，现场已调整的生命周期参数保留。

## 3. 从一份可验证的双模式配置开始

下面的 v2 示例使用 16 集群现有资源。为展示首次接入，省略了可选采集字段和专用缓存池。它适用于下述离线示例，完整回归继续使用仓库正式清单。

```yaml
version: 2
environment:
  id: cluster16
  driver: dingofs
  lock: {directory: /mnt/disk3/sun-ai/go-auto/output/environment-locks}
  hosts:
    node16: {address: sunjj@10.220.32.16}
    node17: {address: sunjj@10.220.32.17}

  # 动态客户端使用这个已有文件系统。单独借用挂载时可省略这三项。
  mds: [10.220.32.16:6910]
  filesystem: {mode: existing, name: dingofs-main-auto}
  dingo_binary: /home/sunjj/pkg/dingofs/tools-v2/sbin/dingo

  clients:
    # Attached 只借用挂载。路径相同，主机不同。
    expected_mount: {source: "DingoFS:dingofs-main-auto", root: /}
    attached:
      client1: {host: node16, mount: /home/sunjj/dingofs-tikv}
      client2: {host: node17, mount: /home/sunjj/dingofs-tikv}

    # Managed 只在 node16 启动，使用独立工作目录。
    managed_hosts: [node16]
    settings:
      binary: /home/sunjj/.dingo/components/dingo-client/main/dingo-client
      work_root: /tmp/go-auto-tikv-remote-only-20261118/client-work
      runtime:
        ports: {range: [51400, 51428]}
      lifecycle:
        health_timeout: 60s
        cleanup_timeout: 5m  # 两种方式都使用这项清理预算
```

使用临时副本验证了这个示例。[双模式示例套件](../internal/cli/testdata/binding/environment-suite.yaml)的 `attached` 和 `managed` 各生成 2 项计划。16 的 Attached 集成套件生成 58 项，Managed 的 `no-cache` 组合生成 1 项。完整 Managed 集成套件需要补充专用缓存池。省略采集字段会减少可获得的配置和指标证据。

## 4. 优先解决运行前看不出的配置问题

以下结果来自本地 Runner 的 `validate` 和 `plan --dry-run`，变更只发生在临时副本中。没有连接集群，不能据此判断远端真实挂载、端口占用或清理行为。

| 实验 | 当前表现 | 推荐改进 |
|---|---|---|
| 把 node16 的 Managed 工作根设为已有挂载点 | 独立校验和两套离线计划都通过 | 优先拒绝同主机工作根等于或位于借用挂载内。反向包含时应核对实际分配和清理范围，主机别名与路径别名在线复核 |
| 调换 40 的前两台 `managed_hosts` | 日常 75 项的 `--summary` 完全相同，完整 JSON 有 31 处资源目标发生变化 | 在[现有摘要](../internal/cli/plan_summary.go)增加一次按组合去重的角色、主机、挂载或工作根及回收范围预览 |
| 把 16 的 `client2.mount` 设为相对路径 | 两种计划都被拦截，错误同时列出四个可能字段 | 精确到 `clients.attached.client2.mount`，说明须为绝对路径，并标明全清单检查或当前组合检查 |
| 16 的 Managed 端口范围倒置 | 独立校验与 Managed 失败，Attached 仍能生成 58 项 | 区分完整清单检查和所选组合检查。公共字段、未知键和跨模式资源冲突始终严格检查 |
| 从 16 删除专用缓存池 | 独立校验和 Attached 通过，完整 Managed 报池不存在或成员不足 | 显示需要哪个池、要求多少成员和实际数量。不要用一个通用错误覆盖两种原因 |

建议摘要样式如下，尚未实现。只展示选定组合的资源，禁止打印凭据和凭据文件路径。

```text
cluster16  ·  共用环境锁
Attached  cross-client    client1 → node16   client2 → node17   保留已有挂载
Managed   three-clients   client1、client2、client3 → node16    同机、独立端口和目录
缓存成员   cache-members   member-tests 共 3 个成员             无客户端
```

## 5. 验收顺序

1. 先补同主机目录隔离、角色映射预览和具体字段错误。避免格式调整让[现有字符串替换测试](../internal/config/inventory_test.go#L88)漏掉注入条件。
2. 统一两个文件的阅读顺序，保留主机、挂载、动态客户端、缓存和 Worker 五类信息。只写该环境提供的资源。相同默认值能省略，保留少数有操作意义的注释。
3. 用同一文件分别验证每种方式，再验证组合。正式 16 清单的离线基线为 Attached 58 项，Managed 32 项（动态客户端 24 项、纯缓存 8 项），串行合计 90 项。单独删除一类能力时，依赖它的组合应指出缺失资源，不得改用另一种方式。

```bash
runner=./bin/dingofs-test-runner
env16=configs/environments/16-TiKV.yaml
"$runner" validate --environment "$env16"
"$runner" plan --summary --environment "$env16" --config configs/suites/filesystem/existing-mounts.yaml --suite integration
"$runner" plan --summary --environment "$env16" --config configs/suites/cache/member-lifecycle.yaml --suite integration
"$runner" plan --summary --run-file configs/runs/16-tikv-regression.yaml
```
