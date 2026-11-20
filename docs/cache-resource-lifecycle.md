# 缓存资源生命周期

普通客户端用例继续借用已部署的缓存组：检查预期成员全部在线且权重大于零，不启动、停止或重配缓存服务。客户端的 Managed/Attached 模式只决定客户端生命周期。

缓存成员用例使用 `resources.cache.<名称>.mode: isolated` 请求测试专用缓存会话。它使用已部署的 MDS 和缓存二进制；框架管理本次测试实例，不部署、升级或回收集群。当前支持无客户端的成员功能 Group，以及 Managed 客户端与专用缓存联合测试。纯缓存采用 `scope: case`；联合测试采用 `scope: group`，需要已声明的初始在线成员和对应的 Profile 绑定。

## 配置分工

- `cache.isolated_pools.<池>.nodes`：可供测试启动实例的节点位置，声明 binary、work_root、listen_ip、listen_port，可选 base_config 和远端 SSH/helper 信息。
- `cache.isolated_pools`：测试节点的有序集合，以及 cluster_id、dingo_binary、group_prefix。控制端 dingo CLI 用于访问 MDS，节点 helper 管理远端进程。
- Group 的 `resources.cache`：声明 borrowed 或 isolated。borrowed 使用 binding 引用环境的 `cache.bindings`；isolated 使用 pool、members、initial_online 和 scope。
- `members`：本次会话中的逻辑角色，与 MDS 实际 member ID 分开。按池内节点顺序绑定。
- `initial_online: []`：用例从未启动成员的状态开始；不会被“所有成员必须在线”的借用组检查阻断。
- `scope: case`：每个用例新建独立会话。Group 仍是调度单位，组内串行运行，清理结束后才进入下一例。

当前一个纯缓存 Group 接受一个 isolated 请求。成员控制用例自己执行启动，要求 initial_online 为空；普通回归默认借用已有缓存，联合测试则按声明准备专用缓存。变更用例不能通过借用声明获得操作共享实例的权限。

正式测试定义见 [缓存成员生命周期 Suite](../configs/suites/managed/cache-member-lifecycle.yaml)，用户自建资源见[环境模板](../examples/cache-members/environment.yaml)。模板的地址和路径必须按现场替换；`configs/environments/40-dingostore.yaml` 已包含现场验证的 `member-tests` 池：三个槽位均位于 40 节点，端口为 51231–51233。该环境须在 40 节点以 dingofs 用户执行；声明资源不会自动启动实例，只有运行请求该池的 isolated 用例时才启动。

## 运行与证据

`validate` 仅做离线字段、角色、能力和引用检查。`plan` 只读检查配置、程序模板、helper、MDS 和端口，显示尚未分配的组名；它不启动实例、不写配置、不预留端口。`run` 必须在取得资源锁后重新检查。

每次启动先生成并持久化会话及成员身份，再生成私有配置，不覆盖基础文件。框架控制组名、成员 ID、MDS、端口、数据和日志目录；非框架参数由基础配置提供。Node 工作目录必须是独立测试路径，不能复用已有缓存的数据目录。

用例分别验证进程退出、成员 offline、是否属于组、全局是否存在、locked 和 weight。查询失败不会解释为成员已离线或已删除。leave 与 stop/kill 是不同动作；组合操作不能代替单独 leave 的断言。

报告 `Cases[].cache_session` 保存成员映射、配置摘要、操作时序、状态快照、清理错误和隔离状态。清理前将进程日志和组件日志移入节点工作根目录下的私有 artifacts 目录，资源证据的 `ArtifactDir` 记录位置；远端日志保留在所属节点，不自动复制到控制端。未知配置值脱敏；原始运行配置与组件自身日志仍属于敏感文件。

## 失败和恢复

框架在成功、失败、超时、取消后都尝试清理；测试取消不取消独立清理上下文。它只操作本会话明确登记的进程、成员和目录，不扫描删除其他组。清理失败使执行不成功，并阻止后续用例复用有残留的资源。

节点固定 `/tmp/dingofs-test-cache-leases-v1` 中的跨用户进程锁与持久化所有者记录用于阻止跨控制进程重复分配，进程身份核对用于避免 PID 重用造成误杀。控制端异常退出后的恢复使用会话台账；存在未确认残留时不会自动强制接管槽位。恢复命令如下（journal 使用报告输出目录下对应的绝对路径）：

```bash
./bin/dingofs-test-runner cache recover --journal /absolute/output/cache-sessions/SESSION_ID.json
```

恢复仅清理台账中的 owned 资源，不重新执行测试；节点 helper 必须与控制端版本匹配。

容量与空间阈值测试使用 `disk_layout` 和受控磁盘 fixture；客户端与缓存联合场景使用专用实例及客户端会话绑定。具体可用用例以当前用例目录为准，不通过临时脚本操作共享服务。容量和联合测试的现有独占规则保持不变。

## 40-dingofs 正式环境

缓存成员 Suite 可直接选择统一环境：

```bash
./bin/dingofs-test-runner validate --config configs/suites/managed/cache-member-lifecycle.yaml --environment configs/environments/40-dingostore.yaml
```

`cache.borrowed_groups.client-gn-auto` 用于借用已有服务；`cache.isolated_pools.member-tests.nodes` 的 slot1 至 slot3 用于独立测试实例。槽位沿用现场已验证的 `cache-node-validation-20261109/work/slot1` 至 `slot3` 目录，不使用已有缓存的数据目录。配置来源为该次现场验收环境，正式文件未声明远端 host，因此不能在控制端直接启动这些槽位。

旧的顶层 cache_nodes/cache_pools 和内联写法仍兼容，新的环境文件推荐集中使用 `cache`。两套独立资源的并发试点及等待原因见[资源配置与并发](resource-concurrency.md)。
