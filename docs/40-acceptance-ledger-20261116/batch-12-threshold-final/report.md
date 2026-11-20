# DingoFS 测试报告

RunID：3d0f92c3fd43d237ef44bd85bbbe1682；Suite：thresholds；Suite 完整性标记：true；取消：false。

检查名称使用原始检查 ID。缺失结果显示为未记录，不推断已经通过或尚未执行。内容检查的 Detail 中数字是长度，Passed 来自 checker 的内容判定。耗时只展示报告已有的用例耗时和观察时间，不推算单项检查耗时。

## 资源使用策略：cache-threshold-10pct

以下是配置意图，不表示资源已经创建或清理成功；实际状态见 Group 状态、资源日志和观测结果。创建资源不代表后端或机器完全独占。

| 资源 | 名称 | 来源 | 配置目标 | 范围 | 回收责任与条件 |
|---|---|---|---|---|---|
| 分布式缓存 | subject | 本次创建 | capacity-tests | case | 框架回收；不安全状态下保留，详见资源日志 |

## 资源使用策略：cache-threshold-5pct

以下是配置意图，不表示资源已经创建或清理成功；实际状态见 Group 状态、资源日志和观测结果。创建资源不代表后端或机器完全独占。

| 资源 | 名称 | 来源 | 配置目标 | 范围 | 回收责任与条件 |
|---|---|---|---|---|---|
| 分布式缓存 | subject | 本次创建 | capacity-tests | case | 框架回收；不安全状态下保留，详见资源日志 |

## cache\_node.free\_space\_threshold\_10pct — 缓存磁盘 10% 空闲水位

结果：PASS；Group：cache-threshold-10pct；Instance：49e4413178f22ba57a5756234d7e54c1；耗时：1m9.338452515s；已验证字节：0。

定义版本：1；SHA-256：9a6e5bc45af3de13d47123a835930e49a9d452edd94bde1d4c9e9cc227d246b1。

在隔离的 500MiB 本地磁盘夹具上将空闲空间降至 10% 以下，验证缓存满状态和 90% 使用率日志。

客户端需求：none；独立挂载：false；同一文件系统：false。

所需能力：cache.member.observe, cache.member.control, cache.disk-fixture。

所需缓存成员：member1。


### initial-empty：确认隔离缓存组初始为空。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-empty | PASS | expected=true actual=true |

### initial-online：启动使用隔离磁盘夹具的缓存成员并确认在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-online | PASS | expected=true actual=true |

### threshold-observation：验证夹具空闲率、cache\_full、高使用率停止标记和 90.00 水位标记。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| fixture-below-threshold | PASS | expected=true actual=true |
| disk-0-full | PASS | expected=true actual=true |
| high-usage-stop | PASS | expected=true actual=true |
| threshold-marker | PASS | expected=true actual=true |


## cache\_node.free\_space\_threshold\_5pct — 缓存磁盘 5% 空闲水位

结果：PASS；Group：cache-threshold-5pct；Instance：59af5ca8c3c3307e2afb4d4e0885ff2f；耗时：1m10.237821977s；已验证字节：0。

定义版本：1；SHA-256：9a1933a6b0a4f79eb5cd9e7acc1d4e3b1c5e053851b1e7a89e675db004ce22b8。

在隔离的 500MiB 本地磁盘夹具上将空闲空间降至 5% 以下，验证缓存满状态及 cache、stage 同时停止写入的日志。

客户端需求：none；独立挂载：false；同一文件系统：false。

所需能力：cache.member.observe, cache.member.control, cache.disk-fixture。

所需缓存成员：member1。


### initial-empty：确认隔离缓存组初始为空。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-empty | PASS | expected=true actual=true |

### initial-online：启动使用隔离磁盘夹具的缓存成员并确认在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-online | PASS | expected=true actual=true |

### threshold-observation：验证夹具空闲率、cache\_full、stop(cache=Y,stage=Y) 标记和默认 90.00 cache 水位；stage 阈值为默认空闲率的一半。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| fixture-below-threshold | PASS | expected=true actual=true |
| disk-0-full | PASS | expected=true actual=true |
| high-usage-stop | PASS | expected=true actual=true |
| threshold-marker | PASS | expected=true actual=true |


## 组与清理

- cache-threshold-10pct：Closed
- cache-threshold-5pct：Closed
