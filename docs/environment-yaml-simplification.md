# 公共环境 YAML 简化方案

> 本文为早期方案。[易用性复核](environment-yaml-usability-review.md)评估了两种使用方式的维护成本。[最终设计](environment-yaml-final-design.md)保留逐项资源声明，不采用下文第二步的两项简写。

2026-12-16 · 评审稿 · [40-dingofs-DingoStore](../configs/environments/40-dingofs-DingoStore.yaml) · [16-TiKV](../configs/environments/16-TiKV.yaml)

**建议先省略已有默认值，再为重复最多的两类资源提供简写。** 保留每套集群一份公共清单。新增场景继续由 Suite、Profile 和 Run 选择资源，不新增场景环境文件。本文仅保留早期评估记录。正式 YAML 和 Runner 已升级到 v3。

| 集群 | 现用 | 第一步，兼容现有 Runner | 第二步，需扩展解析器 |
|---|---:|---:|---:|
| 40-dingofs-DingoStore | 60 个值，88 行 | 53 个值，73 行 | 47 个值，65 行 |
| 16-TiKV | 52 个值，76 行 | 47 个值，64 行 | 38 个值，52 行 |
| 合计 | 112 个值，164 行 | 100 个值，137 行 | 85 个值，117 行 |

每个标量值计一次，列表逐项计数，键名不计。行数只统计包含配置的行，受排版影响。两步合计少维护 27 个值，约 24%。其中 12 个来自默认值，12 个来自两个三成员缓存池，3 个来自已有挂载。

## 第一步　先让常用信息容易找到

按集群入口、主机、节点执行程序、客户端、缓存的顺序排版。短条目放一行，路径、超时和多个成员分行。保留关于锁、资源归属和异常配置的注释，字段解释统一放在[维护说明](../configs/environments/README.md)。

```yaml
# 40 集群节选，现有 v2 支持
version: 2
environment:
  id: 40-dingofs
  driver: dingofs
  mds: [10.220.32.42:26900]
  filesystem: {mode: existing, name: dingofs-main-auto}
  dingo_binary: /home/sunjj/pkg/dingofs/tools-v2/sbin/dingo

  hosts:
    node40: {address: dingofs@10.220.32.40}
    node41: {address: dingofs@10.220.32.41}
    node42: {address: dingofs@10.220.32.42}
```

| 处理方式 | 字段与依据 |
|---|---|
| 等于默认值才省略 | 五台主机各省略 `ssh_port: 22` 和 `ssh_connect_timeout: 8s`。见 [SSH 命令默认值](../internal/executor/supervisor_linux.go#L95) |
| 等于默认值才省略 | 两套环境各省略 `filesystem.timeout: 60s`。见[文件系统超时](../internal/filesystem/lifecycle.go#L44) |
| 保留现场值 | 两套环境都需要 `health_timeout: 60s` 和 `cleanup_timeout: 5m`，框架默认均为 15 秒。40 还需要卸载 10 秒、停止 30 秒，默认分别是 2 秒和 10 秒。见[客户端生命周期](../internal/config/load.go#L358) |
| 保留资源边界 | 环境 ID 与锁来源、文件系统模式、MDS、客户端节点顺序、端口预算、已有挂载身份、借用组成员、专用池和 Worker 范围。40 控制机与 node40 的 `dingo_binary` 路径不同，分别保留 |

**实施时先改测试夹具。** [清单测试](../internal/config/inventory_test.go#L88)用字符串替换 `ssh_port: 22` 和带固定缩进的主机行。删除默认值后，非法端口测试可能无法造出错误，凭据隔离测试也可能没有注入测试凭据。建议按 YAML 字段路径修改临时样本，并断言修改确已生效。

## 第二步　只为两类重复资源提供简写

下面两个字段均为建议扩展，当前 Runner 无法直接读取。现有完整写法继续有效。先在内存中展开为原有结构，再走相同的校验、角色绑定和 Worker 资源筛选流程。磁盘上只维护一份源文件。

### 1. 同机缓存池的三个成员

40 和 16 的 `member-tests` 都在各自同一台主机上，三个成员的工作目录末级名称与成员 ID 一致。建议为这种池增加可选的 `slots`，成员名称和端口仍由维护者指定。

```yaml
# 位于 environment.remote_cache.isolated_pools 下
member-tests:
  group_prefix: go-auto-cache-node-20261109
  slots:
    host: node40
    listen_ip: 10.220.32.40
    work_root_parent: /home/dingofs/dingofs-test/cache-node-validation-20261109/work
    ports:
      slot1: 51231
      slot2: 51232
      slot3: 51233
```

- `slot2` 的工作目录为 `work_root_parent/slot2`，监听端口为 51232。修改一个端口只改一行。成员 ID 与顺序无关，禁止按端口起点或列表下标生成。
- 一个池选择 `slots` 或 `nodes`，同时填写时报错。跨主机、目录不规则、成员有独立基础配置时沿用 `nodes`。例如 40 的容量池成员 ID 是 `capacity-tests-slot1`，实际目录末级为 `slot1`，必须保留原路径。
- 主机与监听 IP 分别声明。校验成员名为安全的单级目录名，展开后检查工作根重叠、端口冲突和借用组端点冲突。只允许回收本次创建的成员目录，父目录不作为清理目标。

### 2. 多台主机上的同构挂载

16 的两个客户端挂载点、配置文件路径和指标端口相同。建议增加仅作用于已有挂载的 `attached_defaults`。

```yaml
# 位于 environment.clients 下
expected_mount: {source: "DingoFS:dingofs-main-auto", root: /}
attached_defaults:
  mount: /home/sunjj/dingofs-tikv
  config_file: /mnt/disk7/jenkins/jenkins_workdir/dingofs-client-tikv/client1/client.conf
  cache_metrics_port: 10062
attached:
  client1: {host: node16}
  client2: {host: node17}
```

仅允许上面三个字段共享，角色显式值优先。每个角色都要指定主机并独立校验挂载身份。更换 node17 上的挂载点时只覆盖 `client2.mount`。动态客户端不继承这些字段，已有挂载不获得启动、卸载和缓存管理权限。

## 验证与上线顺序

1. **已做的离线验证。** 在临时副本中应用第一步，原版和简化版均通过两份环境与 10 个套件校验。对比七份 `plan --dry-run` 结果，除输入相关摘要外内容一致。40 全量 274 项、发布 259 项、日常 75 项、进程故障 7 项、容量 2 项、诊断 8 项，16 回归 90 项。各清单有交集，数量不能相加。
2. **第二步已做结构验证。** 用临时脚本把两份草案展开，逐字段比对第一步清单，结果一致。尚未向 Go 解析器加入新语法，也未连接真实集群。
3. **实施验收。** 先合并第一步和默认值回归测试。第二步在[环境解析入口](../internal/config/environment_file.go)统一展开，复用[缓存校验](../internal/config/cache_resources.go)与 [Worker 筛选](../internal/config/worker_environment.go)。覆盖冲突写法、非法成员名、跨池端口和目录冲突、挂载覆盖、借用资源权限与凭据隔离，再复核七份计划及真实挂载、缓存清理。旧任务沿用原输入快照。
