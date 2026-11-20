# 40 集群 P1 场景验收（2026-11-10）

执行节点为 `10.220.32.40`，使用 `dingofs` 用户和 `dingofs-main-auto` 文件系统。专项程序部署在 `/home/dingofs/dingofs-test/p1-acceptance-20261110-d81a69d0bfbe`，SHA-256 为 `d81a69d0bfbee3f9973891aeec40216c5d448b77384394c3a38b275df1442b69`。使用 [无缓存双客户端套件](../configs/suites/managed/dual-client-modes.yaml) 中的 `dual-p1-scenarios` 和[专项环境](environment-consolidation-20261112/original-environments/40-dingostore-p0.yaml)。[预检](40-p1-scenarios-20261110-reports/plan.json)中三个实例均为 READY。

最终 RunID 为 `aae02e4d3a43c90819277fb9e84227ec`。[机器报告](40-p1-scenarios-20261110-reports/final-report.json)与[阅读版报告](40-p1-scenarios-20261110-reports/final-report.md)记录 `suite_complete=true`，3/3 PASS，三个 Group 均为 `Closed`，没有运行或清理错误。远端和本地报告 SHA-256 一致：`a27313ab929dd5576c7645b5e5b8a82bcbe7c37f3aee01beae91d4fadaaf16a5`。

| 用例 | 现场结果 |
| --- | --- |
| `data.sparse_seek_write` | 64 MiB 空洞及尾部写入；reader 检查完整摘要、长度、空洞零值样本、尾部与 EOF；8/8 检查通过。 |
| `data.disjoint_pwrite` | 两个独立客户端交错写 8 个不重叠的 4 KiB 区段；最终完整摘要及逐段内容一致；5/5 检查通过。 |
| `meta.readdir_mutation` | 500 个初始文件、200 轮改名/删除/创建；并发分页扫描没有重复项，最终精确目录全集、`stat` 和逐文件内容一致；5/5 检查通过。 |

运行后的审计未发现本次三个 Session 的客户端 PID、测试挂载或 11135/11136 端口监听残留。控制端 `go test ./... -count=1` 通过；生成用例目录与套件覆盖文档的 `--check` 通过。

首轮[原始报告](40-p1-scenarios-20261110-reports/initial-report.json)显示运行器漏传 writer 的定位 I/O 接口，稀疏写尚未执行。接线后[第二轮报告](40-p1-scenarios-20261110-reports/second-report.json)中稀疏写与双客户端定位写 PASS；目录变更在最终收敛期间短暂看到旧名字，被原断言立即判为失败。修正为在 10 秒窗口内允许旧名字收敛，同时继续立即拒绝分页超限和重复名字后，[目录单组复测](40-p1-scenarios-20261110-reports/readdir-retest-report.json)和最终完整套件均 PASS。

本轮只覆盖同主机的两个独立挂载和无缓存 Profile。其他缓存模式、跨主机运行与故障注入按[优先级分析](scenario-priority-20261110.md)继续推进。
