# DingoFS 测试报告

RunID：18924abb7ace945f2747db560ed1c8b7；Suite：thresholds；Suite 完整性标记：false；取消：false。

检查名称使用原始检查 ID。缺失结果显示为未记录，不推断已经通过或尚未执行。内容检查的 Detail 中数字是长度，Passed 来自 checker 的内容判定。耗时只展示报告已有的用例耗时和观察时间，不推算单项检查耗时。

## cache\_node.free\_space\_threshold\_10pct — 缓存磁盘 10% 空闲水位

结果：INCONCLUSIVE；Group：cache-threshold-10pct；Instance：；耗时：0s；已验证字节：0。

定义版本：1；SHA-256：9a6e5bc45af3de13d47123a835930e49a9d452edd94bde1d4c9e9cc227d246b1。

在隔离的 500MiB 本地磁盘夹具上将空闲空间降至 10% 以下，验证缓存满状态和 90% 使用率日志。

客户端需求：none；独立挂载：false；同一文件系统：false。

所需能力：cache.member.observe, cache.member.control, cache.disk-fixture。

所需缓存成员：member1。


### initial-empty：确认隔离缓存组初始为空。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-empty | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |

### initial-online：启动使用隔离磁盘夹具的缓存成员并确认在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-online | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |

### threshold-observation：验证夹具空闲率、cache\_full、高使用率停止标记和 90.00 水位标记。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| fixture-below-threshold | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |
| disk-0-full | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |
| high-usage-stop | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |
| threshold-marker | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |

- 用例错误：not executed

## cache\_node.free\_space\_threshold\_5pct — 缓存磁盘 5% 空闲水位

结果：INCONCLUSIVE；Group：cache-threshold-5pct；Instance：；耗时：0s；已验证字节：0。

定义版本：1；SHA-256：b897bf095561da7c1e7e70dd755c4ac1f8008603c1cc59512c3b3c5c97199aca。

在隔离的 500MiB 本地磁盘夹具上将空闲空间降至 5% 以下，验证缓存满状态和 95% 使用率日志。

客户端需求：none；独立挂载：false；同一文件系统：false。

所需能力：cache.member.observe, cache.member.control, cache.disk-fixture。

所需缓存成员：member1。


### initial-empty：确认隔离缓存组初始为空。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-empty | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |

### initial-online：启动使用隔离磁盘夹具的缓存成员并确认在线。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| initial-online | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |

### threshold-observation：验证夹具空闲率、cache\_full、高使用率停止标记和 95.00 水位标记。

| 检查 | 结果 | 预期与实际 / 证据原文 |
|---|---|---|
| fixture-below-threshold | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |
| disk-0-full | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |
| high-usage-stop | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |
| threshold-marker | 未记录 | 不可计为通过；请结合用例状态及错误判断原因。 |

- 用例错误：not executed

## 组与清理

