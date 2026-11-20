# 缓存资源与成员生命周期测试设计

状态：设计已获用户确认；第一阶段已实施并通过离线验证及独立代码评审，未进行真实集群验收。第二、三阶段尚未实施。

## 目标与范围

大多数用例在已就绪的缓存组上测试客户端；少数用例测试缓存成员启动、停止、注册、离组、解锁、删除和权重变化。两类用例共享资源描述、观测和报告能力，但不共用可变的缓存实例。

用户已接受：普通客户端测试借用现成组；缓存成员测试默认使用隔离测试组；明确需要时才操作现有组。继续使用已部署的 40-dingofs v5.1/dingo-store 集群。部署工具负责集群部署、升级、保留和回收，本设计只管理测试实例与测试期间的动作。不更改现有 client-gn-auto 的启动方式。

客户端 Managed/Attached 与缓存资源的生命周期相互独立。纯缓存测试不需要客户端挂载；客户端故障联动测试才同时请求客户端和缓存资源。

## 方案比较与选择

1. 全部借用并修改现有组：配置少，但删除成员、启动失败、修改磁盘等操作难以恢复原状，污染客户端测试基线。不作为默认。
2. 全部按测试重建缓存组：隔离直接，但普通客户端测试增加启动开销与环境要求，已有开发挂载也难以重绑定。不采用。
3. 借用现成组 + 管理测试专用实例：普通路径保持简单，变更用例独立生命周期；增加一套缓存会话实现。用户接受此方向。

实现建议：第一阶段只实现 borrowed 与 isolated 两条路径。对现有组的修改作为后续显式能力，不把 borrowed 隐式升级为可写。该分期按已确认设计实施。

## 当前实现与参考依据

- internal/cachegroup/observe.go：Spec 只支持现成成员清单及只读配置证据；Evaluate 同时解析响应和要求精确成员集合、state=1、weight>0，没有 locked 字段。
- internal/runner/cache_group.go：缓存依赖来自 Managed 客户端 Profile，Attached 及无客户端场景不能独立声明依赖。
- internal/config/load.go：测试 Group 必须包含一个客户端或 writer/reader；纯缓存场景不符合现有约束。
- internal/runner/group_resources.go：已有缓存组和端点资源占用声明，扩展它而非另建调度器。
- 参考工程 cache_node_test_cases 覆盖成员列表、权重、unlock、leave、delete、SIGTERM/SIGKILL、启动正反例和磁盘容量；src/cache_node_test/executor.py 已按运行/用例生成缓存组名及独立目录。

参考用例作为迁移需求，不直接复制 Python steps 执行器：本项目继续采用用例定义 YAML + Go handler。

## 配置职责与建议结构

以下为拟新增字段草案，不是当前可执行配置。正式实现保留已有版本 1 环境文件及版本 3 Suite 的含义，新增可选字段；旧 helper 遇到所需新协议应明确拒绝，不能忽略字段。

环境文件负责物理信息：

```yaml
# 与现有 environment、clients、cache_groups 并列的新增声明
cache_nodes:
  cache-slot-a:
    host: node40                 # 引用 hosts；沿用已有 SSH/helper 字段规则
    binary: /opt/dingofs/dingo-cache
    base_config: /etc/dingofs/cache-base.conf
    work_root: /var/tmp/dingofs-test/cache-a
    listen_ip: 10.220.32.40
    listen_port: 51020           # 测试专用，部署前核实；不是现场已确认值
  cache-slot-b:
    host: node41
    binary: /opt/dingofs/dingo-cache
    work_root: /var/tmp/dingofs-test/cache-b
    listen_ip: 10.220.32.41
    listen_port: 51021
cache_pools:
  member-tests:
    nodes: [cache-slot-a, cache-slot-b]
    group_prefix: go-auto-cache
    cluster_id: 40-dingofs-v5.1
    dingo_binary: /home/dingofs/.dingo/bin/dingo
```

池的 cluster_id 必须与 preparation 中的集群身份一致（如配置 preparation），MDS 来自同一环境。dingo_binary 在控制端执行，沿用现有 CLI 查询路径；节点 helper 承担远端进程操作。逻辑成员按声明顺序绑定池内可用槽位，分配结果持久化，失败重试不得默默换节点。

cache_nodes 表示可启动实例的槽位，不表示进程已经存在。固定端口、工作根目录先保守独占；组名随机化并不能解决端口和磁盘冲突。不得将生产/共享缓存目录直接作为测试数据目录。

原 cache_groups、cache_group_bindings 和 profiles 保持兼容。Suite 新增显式资源请求：

```yaml
groups:
  cache-member-delete:
    resources:
      cache:
        subject:
          mode: isolated
          pool: member-tests
          members: [member1, member2]  # 逻辑角色，绑定池内槽位
          initial_online: []          # 用例自己启动成员
          scope: case
    cases: [cache_node.member_delete]
```

borrowed 请求使用 mode: borrowed + binding: shared，不接受 pool、initial_online 或写操作；沿用现有 cache_group_bindings 解析。未显式声明时保留从现有 Profile 推导 borrowed 依赖的兼容路径，显式/隐式依赖归一化并去重。同名逻辑引用指向不同资源时 validate 报错。

纯缓存 Group 可省略 clients、mode、filesystem 和 client_binary；只要求缓存控制所需的 MDS 与 dingo CLI 等字段。环境内已有客户端默认配置仍可保留。用例元数据声明必需角色和能力，决定是否需要挂载，不能仅凭 clients 为空放行任意用例。

新联动用例 Profile 的 cache_group_ref 可指向当前 Group 的逻辑缓存资源 subject。解析次序：Group 资源引用优先、否则环境绑定；与环境同名但指向不同目标的声明报错，禁止静默遮蔽。validate 保留逻辑引用；run 分配实际组名后对本次 Profile 副本绑定，不能改写共享 Profile。plan 显示占位组名并说明尚未创建。

第一阶段 isolated 只支持 scope: case；借用资源保持原 Group 生命周期。每个需要 isolated 的用例都重新准备缓存会话，联动 Managed 客户端也随该用例重新准备，不能让上一用例客户端继续连接旧组。Attached 不能自动切换到动态组，第一阶段仅支持其显式 borrowed 观测。

## 生命周期和控制边界

isolated 会话流程：分配并加锁 → 校验槽位和节点身份 → 写启动意图及资源台账 → 创建私有配置/目录 → 启动 initial_online 指定成员 → 执行用例 → 清理 → 释放资源。

initial_online 为空是有效准备状态，不自动调用“所有成员在线”检查。每个用例定义明确初始条件、阶段转换及最终断言。框架不把准备动作误算为被测动作。

基础配置合并：二进制默认值 → 基础文件 → 用例允许的配置选项 → 框架分配的身份、组名、MDS、端口、目录和前台运行设置。生成新文件，原文件只读。任意身份覆盖默认禁止；重复 member ID、端口冲突等负例通过专门的候选实例 API 引用本会话资源，不允许任意跨组覆盖。配置解析、大小限制、脱敏和摘要复用 internal/configfile。

由缓存 Driver 执行进程生命周期，由成员控制适配器调用既有 dingo CLI；不复用升级入口来启停。两者共享节点身份及协议基础设施，所有动作必须有超时、目标身份验证和结构化证据，不允许用例提交任意 shell。

最小接口语义：Start、Stop（SIGTERM）、Kill（SIGKILL）、Leave、Unlock、Delete、SetWeight、Observe、Wait。信号退出与 CLI leave 分别执行和验证；若提供 graceful-stop 组合动作，必须保留子动作证据，不能冒充独立 leave 测试。

member1 是逻辑角色；框架启动前生成唯一 member ID 并写入意图台账及 --id，注册后解析结果并核对，不能把端点或进程 PID 当作永久 ID。同一会话的常规重启沿用 ID；删除后再次注册由专门用例明确选择沿用或生成新 ID，并记录预期映射。注册结果与分配身份不一致立即阻止后续操作。每次动作验证 HostID、进程启动标识、可执行程序和会话归属，防止 PID 重用或操作同节点的共享实例。

## 观测与断言

拆分 Query/Snapshot 与 EvaluatePolicy，保留现有 Observe 作为 borrowed 健康策略包装。新增状态至少包含进程是否存在、实际 member ID、端点、组归属、成员状态、locked、weight、采集时间；缺失和 false/0 必须区分。

borrowed 默认仍要求预期成员集合精确匹配、全部 online、权重大于零，不为支持故障测试放宽普通客户端基线。

isolated 用例按阶段断言，可查询指定组及 MDS 全量成员。必须分别表达“不在该组”和“成员全局不存在”，也不能把进程退出等同于成员离线。状态数字按二进制/API 能力明确映射；未知状态保留原值并使要求该状态的断言失败，不能猜测。

Wait 采用有截止时间的轮询，记录首次和最终状态及必要的转换证据。leave 后立即 kill 的旧场景属于组合行为，另设不停止进程的 leave 语义用例；若心跳会重新注册，应依据版本契约明确验证，不将最终数量变化作为唯一证据。

通信失败或缺失响应不是预期离线。负例必须同时证明失败原因与候选进程/注册副作用边界；命令非零退出本身不能证明产品行为正确。

## 调度、恢复与清理

复用现有资源声明，新增 cluster identity + group、规范化 HostID + 端口、槽位、目录、测试磁盘资源的占用。第一阶段保持现有保守独占规则，不顺带引入共享读锁优化。调度单位仍是测试 Group：开始前为其请求选定槽位，并在整组期间保留声明；Group 内用例串行，每例建立并关闭子会话。报告保持 Group 汇总，同时按 CaseID 关联缓存/客户端子会话，避免将首次准备成功误报为整组所有用例均就绪。

须覆盖跨 runner 进程的并发：节点 helper 在启动前持有槽位/端口/目录的进程级锁，按规范化键排序获取，失败释放已取得锁；已有残留状态不自动强制解锁。控制端名称或 SSH 别名不是物理身份。仅本地调度声明不足以保护跨进程执行。

每次外部副作用前先持久化意图；重启控制器后能根据台账定位 owned 资源。恢复使用独立清理超时，不因测试上下文取消跳过。必须幂等，并先查询后执行。

清理顺序：停止关联测试客户端并处理其写回/卸载 → 停止本会话缓存进程 → 等待成员状态 → 按产品前置条件清理本会话成员记录 → 清理本次目录/测试卷 → 释放锁。只删除明确记录且身份匹配的测试资源，不遍历删除共享组。若客户端清理失败且仍依赖缓存，保留缓存及租约、隔离资源并报告，不继续销毁依赖。若 MDS 不提供删除组对象接口，只要求没有本会话成员，不编造删组操作。

失败日志和脱敏配置证据先保存到报告再清理，原始配置和客户端日志按敏感文件管理。清理失败单独报告并使执行不成功，隔离受影响槽位；剩余不冲突资源是否继续执行沿用 runner 失败策略。故障可能影响 MDS 全局服务时隔离范围扩大到集群。

后续若支持修改 existing 组，需要单独声明允许的成员和动作、整组独占及基线恢复策略；delete 等不能保证无损恢复的动作不默认开放。owned 测试实例和 borrowed 资源的权限不可互相推导。

## validate / plan / run 与报告

validate：检查绑定、逻辑角色、资源数量、作用域、能力和 Profile 引用；拒绝无客户端用例错误调用文件系统 handler，以及 borrowed 请求写能力。

plan：只读检查版本、配置模板、配置文件、节点身份、端口占用、helper 能力和 MDS 可访问性；isolated 无需已有成员在线。报告需要的动作、候选槽位和未分配占位组名，不创建目录、挂载、组、进程或成员。run 在持锁后重新检查，plan 不作预留承诺。

run：绑定资源、执行动作和断言，并在成功/失败/取消路径清理；全流程不触发组件升级。

报告记录 CaseID/RunID、会话与实际组名、逻辑角色与成员 ID、配置摘要、进程身份、动作时序、前后状态、断言结果、清理结果及残留资源。用例断言失败与基础设施错误分开；所需静态能力缺失沿用现有适用性机制，运行时操作失败不能变成 SKIP。

## 分期与验收

第一阶段：资源模型、无客户端用例支持、隔离缓存会话、只读/可变能力区分、状态观测、动作台账和失败清理；迁移配置启动、成员数量变化、权重、SIGTERM/SIGKILL、unlock、leave、delete 的核心用例。只在已有集群与专用槽位上验收，不改变 client-gn-auto。

第二阶段：启动参数负例（含重复 ID、端口冲突）、磁盘独立卷与容量阈值；它们需要特殊候选实例和额外宿主机资源声明，不能直接向共享磁盘填充数据。

第三阶段：客户端在缓存成员变更中的真实读写、回源、恢复一致性；继续使用隔离组。修改现有共享组只有明确场景需要时另行设计，不作为前三阶段依赖。

验收要求：
- 旧配置保持有效，普通客户端流程不新增缓存启动和清理。
- 缓存成员测试可以不创建客户端，initial_online 空集合有效。
- 两个用例不共享成员记录、目录和进程，槽位端口冲突被阻止。
- offline、leave、delete、locked 和 weight 分别断言，不能以成员数替代身份验证。
- 原配置不被改写，未知敏感参数不进入 JSON 报告。
- 每个副作用阶段注入失败/取消，验证清理和隔离；覆盖控制进程中断后的恢复。
- 动态 Profile 绑定只影响本次会话，Attached 不被改挂。
- plan 无写入副作用，真实验收后共享组及集群版本保持原状。

实现者可决定 Go 类型命名、包拆分、轮询退避和日志布局；不得自行放宽 owned/borrowed 边界、跨进程隔离或失败清理要求。第一阶段实施记录见 ../plans/2026-11-09-cache-resource-lifecycle.md。

## 设计评审记录

独立评审已检查设计是否具备制定实施计划所需信息，结论为“nothing important left”。评审期间明确了启动前生成并记录成员 ID、Group 预留槽位且每例独立子会话、集群及 CLI 绑定等边界。此结论仅表示设计可规划，不代表代码已实现或现场验收通过。
