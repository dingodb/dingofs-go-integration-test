# DingoFS 测试报告

RunID：ad6cc83c2ad16ec80d938f341720874f；Suite：pilot；Suite 完整性标记：true；取消：false。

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

结果：PASS；Group：cache-a；Instance：c00799ba9c9a63f4d383c14462e675e8；耗时：165.732µs；已验证字节：0。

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

结果：PASS；Group：cache-a；Instance：ddcc844243317c7e6f39a46eb08de72a；耗时：55.178µs；已验证字节：0。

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

结果：PASS；Group：cache-b；Instance：5ac7cefe22779038d6852b90c52bf303；耗时：149.555µs；已验证字节：0。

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

结果：PASS；Group：cache-b；Instance：45d3a5f4943f301804fcdd8f09744f03；耗时：65.221µs；已验证字节：0。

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
