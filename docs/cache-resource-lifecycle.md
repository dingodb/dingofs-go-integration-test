# 缓存资源生命周期

普通客户端用例继续借用已部署的缓存组：检查预期成员全部在线且权重大于零，不启动、停止或重配缓存服务。客户端的 Managed/Attached 模式只决定客户端生命周期。

缓存成员用例使用 `resources.cache.<名称>.mode: isolated` 请求测试专用缓存会话。它使用已部署的 MDS 和缓存二进制；框架管理本次测试实例，不部署、升级或回收集群。当前支持无客户端的成员功能 Group，以及 Managed 客户端与专用缓存联合测试。纯缓存采用 `scope: case`；联合测试采用 `scope: group`，需要已声明的初始在线成员和对应的 Profile 绑定。

## 配置分工

- v3 在 `environment.remote_cache.isolated.ports` 中按用途登记测试端口。高级部署可以保留 `isolated_pools`。参阅[新环境配置](../configs/environments/README.md#新环境如何配置专用缓存)。
- Group 的 `resources.cache` 声明资源申请。`borrowed` 通过 `binding` 引用已有组，`isolated` 使用 `pool`、`members`、`initial_online` 和 `scope`。
- `members` 是测试角色。简写池按端口列表顺序绑定，显式节点按 ID 字典序绑定。MDS 中的真实成员身份按会话生成。
- `initial_online: []` 让用例从成员未启动的状态开始。`scope: case` 为每个用例新建会话，组内串行执行，清理完成后进入下一例。

当前一个纯缓存 Group 接受一个 isolated 请求。成员控制用例自己执行启动，要求 initial_online 为空；普通回归默认借用已有缓存，联合测试则按声明准备专用缓存。变更用例不能通过借用声明获得操作共享实例的权限。

新建共享环境时，可以根据[缓存成员生命周期 Suite](../configs/suites/managed/distributed-cache/member.yaml) 生成[三成员模板](../configs/environments/README.md#新环境如何配置专用缓存)。[旧版单机示例](../examples/cache-members/environment.yaml)保留逐节点写法。模板的地址和路径需要按现场替换。声明资源不会启动实例，只有运行申请该池的 isolated 用例时才启动。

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

## 40 DingoStore 正式环境

缓存成员 Suite 可直接选择统一环境：

```bash
./bin/dingofs-test-runner validate --config configs/suites/managed/distributed-cache/member.yaml --environment configs/environments/40-dingostore.yaml
```

40 集群的 `remote_cache.borrowed` 借用常驻组 `client-gn-auto`。专用池 `member-tests` 在 node40 上使用 51231 至 51233 三个独立端口。迁移段 `isolated.existing.members.node_ids` 保留原有 slot1 至 slot3 的身份与目录。容量专项通过 Worker 在节点上执行。资源并发规则见[资源配置与并发](resource-concurrency.md)。
