# DingoFS 测试报告

RunID：f71b4d5c140ed2d5002b4ebe54a36747；Suite：pilot；Suite 完整性标记：true；取消：false。

检查名称使用原始检查 ID。缺失结果显示为未记录，不推断已经通过或尚未执行。内容检查的 Detail 中数字是长度，Passed 来自 checker 的内容判定。耗时只展示报告已有的用例耗时和观察时间，不推算单项检查耗时。

## 资源使用策略：cache-a

以下是配置意图，不表示资源已经创建或清理成功；实际状态见 Group 状态、资源日志和观测结果。创建资源不代表后端或机器完全独占。

| 资源 | 名称 | 来源 | 配置目标 | 范围 | 回收责任与条件 |
|---|---|---|---|---|---|
| 分布式缓存 | subject | 本次创建 | cache-a | case | 框架回收；不安全状态下保留，详见资源日志 |

## 资源使用策略：cache-b

以下是配置意图，不表示资源已经创建或清理成功；实际状态见 Group 状态、资源日志和观测结果。创建资源不代表后端或机器完全独占。

| 资源 | 名称 | 来源 | 配置目标 | 范围 | 回收责任与条件 |
|---|---|---|---|---|---|
| 分布式缓存 | subject | 本次创建 | cache-b | case | 框架回收；不安全状态下保留，详见资源日志 |

## cache\_node.start\_conf — 配置文件启动缓存成员

结果：PASS；Group：cache-a；Instance：3074b8c1f02b5e88f7e3681202ce6002；耗时：373.629µs；已验证字节：0。

定义版本：1；SHA-256：772b3d596f1e5c1afc277ae9bd375594d36f9221b270f0b8aff2acaedcc94b77。

在独立测试缓存组中验证配置文件启动缓存成员，不要求客户端挂载。各阶段检查成员身份及状态，框架随后执行会话清理。

客户端需求：none；独立挂载：false；同一文件系统：false。

所需能力：cache.member.observe, cache.member.control。

所需缓存成员：member1。


### initial-empty：确认测试组初始没有成员。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-empty | PASS | expected=true actual=true |

### initial-online：启动成员并确认注册在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-online | PASS | expected=true actual=true |


## cache\_node.sigterm\_restart — 缓存成员正常停止后恢复

结果：PASS；Group：cache-a；Instance：f4690e1726e513ff485b33f95fcc9750；耗时：38.711µs；已验证字节：0。

定义版本：1；SHA-256：5eb2a19bdc80b215933682e280a025c3a087032d1a51708043bddc936d412a59。

在独立测试缓存组中验证缓存成员正常停止后恢复，不要求客户端挂载。各阶段检查成员身份及状态，框架随后执行会话清理。

客户端需求：none；独立挂载：false；同一文件系统：false。

所需能力：cache.member.observe, cache.member.control。

所需缓存成员：member1。


### initial-empty：确认测试组初始没有成员。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-empty | PASS | expected=true actual=true |

### initial-online：启动成员并确认注册在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-online | PASS | expected=true actual=true |

### after-signal：验证发信号后预期的成员归属或锁定状态。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| after-signal | PASS | expected=true actual=true |

### offline：等待全量成员列表中目标进入 offline。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| offline | PASS | expected=true actual=true |

### unlocked：执行 unlock 并确认 locked=false。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| unlocked | PASS | expected=true actual=true |

### restarted-online：重启同一成员并确认注册在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| restarted-online | PASS | expected=true actual=true |


## cache\_node.start\_conf — 配置文件启动缓存成员

结果：PASS；Group：cache-b；Instance：bb939639e1648eb0b79ab50eec4cd1dd；耗时：89.551µs；已验证字节：0。

定义版本：1；SHA-256：772b3d596f1e5c1afc277ae9bd375594d36f9221b270f0b8aff2acaedcc94b77。

在独立测试缓存组中验证配置文件启动缓存成员，不要求客户端挂载。各阶段检查成员身份及状态，框架随后执行会话清理。

客户端需求：none；独立挂载：false；同一文件系统：false。

所需能力：cache.member.observe, cache.member.control。

所需缓存成员：member1。


### initial-empty：确认测试组初始没有成员。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-empty | PASS | expected=true actual=true |

### initial-online：启动成员并确认注册在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-online | PASS | expected=true actual=true |


## cache\_node.sigkill\_restart — 缓存成员异常退出后恢复

结果：PASS；Group：cache-b；Instance：c2a266db399dd31d9577ae684c4a8b1a；耗时：44.323µs；已验证字节：0。

定义版本：1；SHA-256：4d8818bd057c1a3050cf92679e4ac08b1a6603cb759e9e5bdb622dc8d42b5b1a。

在独立测试缓存组中验证缓存成员异常退出后恢复，不要求客户端挂载。各阶段检查成员身份及状态，框架随后执行会话清理。

客户端需求：none；独立挂载：false；同一文件系统：false。

所需能力：cache.member.observe, cache.member.control。

所需缓存成员：member1。


### initial-empty：确认测试组初始没有成员。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-empty | PASS | expected=true actual=true |

### initial-online：启动成员并确认注册在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-online | PASS | expected=true actual=true |

### after-signal：验证发信号后预期的成员归属或锁定状态。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| after-signal | PASS | expected=true actual=true |

### offline：等待全量成员列表中目标进入 offline。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| offline | PASS | expected=true actual=true |

### unlocked：执行 unlock 并确认 locked=false。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| unlocked | PASS | expected=true actual=true |

### restarted-online：重启同一成员并确认注册在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| restarted-online | PASS | expected=true actual=true |


## 组与清理

- cache-a：Closed
- cache-b：Closed
