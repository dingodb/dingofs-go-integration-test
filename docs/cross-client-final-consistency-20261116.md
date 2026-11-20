# 跨客户端统一 10 秒最终一致性

按本次确认，所有跨客户端用例（包括原严格 CTO 专项）统一使用 `consistency_contract: final-consistency` 和 `consistency_window: 10s`。旧契约和其他窗口值在配置加载时拒绝。单客户端操作、写端完成性、权限/传输错误及崩溃持久性要求保持原义。

正式可见性检查在发布完成后静默等待 10 秒，等待期间不执行读端 stat/read，随后启动一轮最终检查。覆盖写、追加和截断缩小用例的初始基线使用有界轮询，在 10 秒内首次完整匹配后进入下一次发布。多个读端共享同一发布阶段。专门验证并发读写的用例仍按其定义产生并发负载，最终检查保持 10 秒边界。

`data.truncate_append_visibility` 覆盖静默读端。根据确认后的产品契约，持续读取的客户端也应在发布后 10 秒边界读取到正确内容。独立回归 `data.truncate_append_continuous_visibility` 在重写阶段持续重新打开并读取文件，并在边界校验完整内容和大小。cluster16 可选择 `configs/experiments/16-tikv-truncate-append.yaml` 中的 `truncate-append-active` Group 执行。下文保留历史对照证据。

边界读取 RPC 可以稍后完成；报告分别记录 `phase_started_unix_nano`、`round_started_elapsed` 和 `elapsed`。这不能证明首次收敛恰好发生在 10 秒以内，也不证明严格 CTO。旧 Case ID 和部分 `first-open/stable/converged` 检查键保留兼容，名称、定义快照和 Markdown 报告说明采用最终一致性语义。逻辑窗口检查值不代替实际观测耗时。

## 静默等待修正前的 node16/node17 正式复测

使用新构建的 runner、已有 TiKV 挂载和原 `data.truncate_append_visibility` 正式用例，两次复测均失败，并未因新契约而转为通过。

- 首次：[report.json](../output/attached/16-tikv-truncate-append/11e88df7f357896580324c7776b92379/report.json)。此版本尚未记录 append 观察的完整轮次起点。
- 完整时间证据：[report.json](../output/attached/16-tikv-truncate-append/8c30439bd8eabcd216d744036983c5cb/report.json)。基线、截断到零通过；rewrite 最终轮在发布后 **10.000474 秒**开始、**10.014606 秒**完成，client2 仍返回 32768 字节全零。SHA-256 为 `c35020473aed1b4642cd726cad727b63fff2824ad68cedd7ffb73c7cbd890479`。追加与清理断言未执行。

Group 为 Closed，无基础设施及清理错误；环境锁 ready、未持有。失败测试数据按框架策略保留。此前独立诊断每阶段进行一次早期观察后停止读取，等到边界再检查，五阶段通过。它与上述持续轮询负载不同，也与当前完全取消早期观察的静默基础用例不同；不能混同三种读取时序的结果。

## 静默等待修正后的同版本对照

在同一 node16/node17 已有挂载、相同 seed 和数据规模下，分别运行两个独立 Case：

| 方式 | Case | 本轮结果 | 证据 |
| --- | --- | --- | --- |
| 完全静默等待 10 秒，无早期读取 | data.truncate_append_visibility | 五阶段 PASS | [静默报告](../output/attached/16-tikv-truncate-append/1ec1e9a5c3d48746e68d28d2e8727c32/report.json) |
| 持续 stat/read，10 秒边界判定 | data.truncate_append_continuous_visibility | rewrite FAIL | [持续读取报告](../output/attached/16-tikv-truncate-append-continuous/313ff9d55f4a2a4229477c51f7fc9bf1/report.json) |

静默报告只有五条观察，每阶段 attempt=1，全部在发布后至少 10 秒开始。rewrite 在 10.000828 秒开始、10.020233 秒完成，32 KiB 内容正确；append 为正确的 48 KiB，cleanup 的 stat/read 均为 ENOENT。该报告是专项 Group 执行，Case PASS 不代表完整 Suite 验收通过。

持续读取报告的 rewrite 第 89 轮在 10.000367 秒开始、10.014529 秒完成，仍是 32 KiB 全零。两轮 Group 均 Closed，Errors/CleanupErrors 为空，环境锁最终 ready 且未持有。静默轮已删除测试文件；失败专项按框架策略保留证据。

本轮控制了 runner、写入方式和最终检查方式，读取时序不同；结果支持读取负载影响现象，但不能单凭此对照认定具体缓存 TTL、预取或失效路径为根因。Managed 全套未在本轮现场重跑。

## 影响范围

生产配置、示例、注册契约、共用轮询、直接观察、原 CTO、目录并发采样、多读端及报告说明已迁移。原 CTO 套件路径和 ID 保留兼容；Attached 清单不自动扩充所有新近可适用用例。Managed 集群场景本次未现场重跑。

迁移没有修改 `/mnt/disk3/sun-ai/dingofs` 源码，没有重建文件系统或重启已有客户端。

## 验证记录

- config、runner、report、cli、applicability 包测试通过；全部 Go 包编译通过。
- 共用轮询、原 CTO 最终检查、直接元数据/xattr/双向/保留句柄/IO，以及并发目录中间重复、最终重复失败等专项通过。
- 四类原 CTO 变更通过真实 helper 集成测试（130.977 秒），检查 close 与 fsync+close 发布证据及读端操作顺序。
- 完整 cases 回归发现的旧注册契约期望已更新并专项复验通过；该断言修正后没有重复整个 cases 包回归。后续行为修正均执行了对应专项。
- [测试日志目录](../output/validation/final-consistency-20261116/)保存包测试、专项、helper 集成和编译结果。生成的用例目录与 Suite 覆盖清单校验通过。
