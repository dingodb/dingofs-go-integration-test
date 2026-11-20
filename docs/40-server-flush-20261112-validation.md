# 40 集群回刷验证与正常十场景验收（2026-11-12）

最终完整执行 **10/10 PASS，71 项检查通过**，内容校验 3,604,482 字节。writeback 已通过新增的 `backend-flush` 检查，不再因缺少实现而固定返回 INCONCLUSIVE。

- RunID：`91a174686ae67d56b1288e891493e63f`，退出码 0，suite_complete=true。
- [逐项汇总](40-server-flush-20261112-reports/validation-summary.json)、[完整报告](40-server-flush-20261112-reports/all-results/91a174686ae67d56b1288e891493e63f/report.md)、[机器报告](40-server-flush-20261112-reports/all-results/91a174686ae67d56b1288e891493e63f/report.json)。
- 程序 SHA256：`43ea88a4c5859ec4cc94b83703dc912a374878bf970158d479b6f2f7e2e32c30`；[当前源码重新构建一致](40-server-flush-20261112-reports/rebuild-verification.json)。
- [源码归档](40-server-flush-20261112-reports/source.tar.gz)、[源码清单](40-server-flush-20261112-reports/source-manifest.json)、[全仓 Go 测试](40-server-flush-20261112-reports/local-full-test.log)。后续配置超时修改及定向测试、生成文档检查也通过。

## 回刷证据

缓存运行版本为 `main, ci/cd build-main:f018b8dc2 + relwithdebinfo`，识别为 reactor-stage 模型。成功上传字节增量 **65,536**，成功请求增量 **1**，与本次 64KiB payload 相符；错误计数无增长，各目录 stage 与在途请求连续清零，采样间隔跨过指标发布周期。报告保存全部前后快照、进程身份和引擎模型。

上传判定在首次内容校验后、重挂载前完成，排除 `.owner` 和新挂载健康探针的写入；随后正常重挂载并再次校验完整内容及远端读取路径。因此证明的是后台上传完成及随后重挂载可读，不宣称卸载促成上传，也不等同于独立读取后端对象并校验摘要。

旧 StorageClient 模型需要两个队列 gauge；reactor 没有这两个指标，其排队/重试数据持续占用 stage，成功上传后才释放。仅在已核实 revision、明确 RPC 指纹与本次端口匹配时采用该模型，报告明确 QueueGaugesObserved=false。未知版本或缺少模型所需指标仍为 INCONCLUSIVE，后端写入错误为 FAIL。

## 环境与清理

节点 10.220.32.40、用户 dingofs，MDS 10.220.32.42:26900；existing 测试 FS `ci-fs40-c00460b6fc58f3081e60f11f819f9f64`。独立目录 `/home/dingofs/dingofs-test/server-flush-20261112-5`，客户端端口 11295，缓存端口 51252，共享 cluster40 环境锁。

全部组 Closed，无清理错误，运行前后资源清单一致；[独立收尾审计](40-server-flush-20261112-reports/final-runtime-audit.json)确认本次客户端、缓存及 helper 进程、挂载和端口均无残留。实际配置/plan/命令输出位于 [effective](40-server-flush-20261112-reports/effective)。历史诊断目录按框架策略保留，不将进程回收等同于所有诊断数据删除。

## 诊断过程与修正

1. 初次版本 HTTP 查询返回 404：改为对已验证身份的运行进程 `/proc/PID/exe --version` 取证，并修复参数绑定复制上下文时报告指针丢失。
2. 真实 reactor 引擎没有旧队列指标：根据对应源码验证 stage 生命周期后增加显式模型区分，没有把缺指标直接当作零。
3. 单项诊断 PASS 后，全量首次遇到套件整体 5m 超时：前四 PASS、后六未启动，清理正常。专用 suite 预算改为 30m，以相同二进制重新完成十项。原报告保留在 `initial-results`、`second-results`、`diagnostic-results`、`timeout-results`，未覆盖历史结论。

当前 CI diagnostic 分类暂未调整；本轮范围为回刷判据和正常十场景验收。
