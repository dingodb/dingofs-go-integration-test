# 跨节点严格 CTO 验证（2026-11-06）

40 节点写、42 节点读，四种缓存模式下的四类变更场景共 **16 PASS**。每例覆盖预热基线、仅 close 发布、fsync 后 close 发布；四个 attached 配置组均 Closed，无用例执行或清理错误。本轮未修改应用代码、产品候选或共享部署。

## 现场覆盖

| 模式 | 缩小 | 扩展补零 | 追加 | 跨 64 MiB chunk 局部覆盖 |
|---|---|---|---|---|
| 无数据缓存 | PASS | PASS | PASS | PASS |
| 本地读缓存 | PASS | PASS | PASS | PASS |
| 共享远程缓存 | PASS | PASS | PASS | PASS |
| writeback 配置 | PASS | PASS | PASS | PASS |

每个模式单独启动 writer/reader，两端均使用新挂载和新本地缓存目录；不清理借用的共享远程缓存组。场景规模和实现沿用[严格 CTO 变更覆盖](40-strict-cto-mutations-20261106-validation.md)：缩小 1MiB→256KiB→64KiB、扩展 256KiB→1MiB→2MiB、64KiB 后两次追加32KiB，以及64MiB边界附近两次4096字节局部写。

- 两端实际主机标识分别为 writer `e0f3d013-a73f-468f-a725-9c4ce98b2a88`、reader `cb1faba3-5d58-43f8-a783-335ac0941dd9`。四份现场报告都记录了这两个不同的标识，不能仅凭 SSH 地址字符串认定跨节点。
- dingofs UID 分别为 1005、1004。采用已有跨主机目录0755/文件0644配置；48个首次观测的 reader stat 事件均确认文件权限0644。
- 新增16次 close-only 和16次 fsync+close变更均收到成功响应，无 Unknown。48个 v1/v2/v3阶段的首次读取均正确，读事件顺序为 `digest_first_open → stat → read_at`，保留完整摘要、精确长度、mtime及EOF校验。
- 最慢首轮完整观测 **529.151415ms**；最短稳定确认间隔 **211.375422ms**。保留10秒窗口和至少200ms稳定采样，没有通过等待首次错误重试来放宽严格CTO。
- 两端8个客户端的模式参数均从启动时实际flags核对，另外8份HTTP快照确认默认元数据/FUSE缓存：inode/dentry TTL10s、attr/entry1s，readdir/keep_cache/auto_inval_data=true、direct_io=false。

四份报告采用 `selection_scope=config`，因此 `suite_complete=false`；本轮逐配置核对显式 `required` 的四个用例全部执行且通过，不宣称项目完整套件通过。

## 版本与资源

测试器 SHA256：`0beafee545bb06ba5bb91873f82b6753ff6e91a4448bda4b1598983aac24e983`（协议17/r15）。
产品候选 SHA256：`d7cd21cf7979ec726e2de1c618a26d228424dd71b57765a59bff406abf15b201`。
两端专用副本在准备和最终审计中均匹配；与此前同机验证使用同一版本。

现有 managed 模式不接受远端host，本轮用专用生命周期脚本启动两端测试客户端，再用已有 attached SSH helper执行。主执行目录为两端 `/home/dingofs/dingofs-test/cross-node-cto-20261106-8shk13s4-retry3`，端口14421–14428。本地完整证据保留于 `/tmp/go-auto-cross-node-cto-20261106-8shk13s4`。

最终审计包含四次准备/执行目录×两端，共8个作用域：测试进程/helper、挂载和端口均为空。成功轮8个客户端与此前准备轮4个客户端均有停止记录。40节点原3个挂载、42节点原4个挂载逐项保持；每台主机共享客户端的哈希均与运行前一致。借用 `client-gn-auto` 缓存组只做成员查询，没有停止或修改共享服务。

## 准备失败与修正

成功轮之前有三次准备失败，均保留独立目录及原始记录，**都未执行一致性用例**：

1. HTTP行没有 `(R)` 标记，脚本误判格式。
2. HTTP值含 `none (default:disk)` 注释，脚本误判值不符。
3. YAML生成器写出了项目不支持的别名，plan阻断。

前两项最终改为复用既有Go驱动的启动日志flags语义核对模式参数，HTTP仅检查八个默认缓存参数；第三项禁用YAML别名，并在启动新轮次前用项目 `config.LoadFile` 对四份配置全部静态校验。准备轮客户端均已清理；这些失败属于本轮编排问题，不作为文件系统功能FAIL或已执行实例计数。参数解析与配置校验的回归日志均已归档。

生命周期脚本独立审查另外修正两处问题：收集证据时在遍历前剪除work/mount/cache，避免清理异常时遍历共享文件系统；报告异常、未关闭组及fatal必须持久化并纳入最终退出码。复审无阻断问题。停止操作限定PID、boot/start身份、可执行路径和记录的挂载身份。

## 证据及限制

[16行CSV](40-cross-node-strict-cto-20261106-reports/results.csv)、[结果汇总](40-cross-node-strict-cto-20261106-reports/analysis-summary.json)、[48个首轮观测](40-cross-node-strict-cto-20261106-reports/first-observations.json)、[发布边界](40-cross-node-strict-cto-20261106-reports/publication-boundaries.json)、[实际参数](40-cross-node-strict-cto-20261106-reports/client-flags.json)、[八作用域最终审计](40-cross-node-strict-cto-20261106-reports/final-all-scopes.json)、[准备失败记录](40-cross-node-strict-cto-20261106-reports/historical-preparation-errors.json)。

逐模式JSON、JUnit和八份两端原始证据归档位于[证据目录](40-cross-node-strict-cto-20261106-reports/)，[清单](40-cross-node-strict-cto-20261106-reports/evidence-manifest.json)提供归档及文件哈希。归档不递归数据挂载，不包含完整flags模板或文件内容。

本轮是两个节点、固定写读方向、健康环境的有限样本，未包含故障注入或崩溃持久性。缓存模式flags正确不等于证明每次读取实际命中某个缓存层，也不保证文件名触发了writeback异步路径；未增加路径命中指标断言。所有收敛/稳定耗时来自控制端单调时钟并包含SSH成本，不跨主机相减墙钟时间，不套用前轮同机的操作位置界限分析。此前六个元数据边界FAIL按用户要求暂不复现，本轮没有关闭它们。
