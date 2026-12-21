# 批量重命名可见性排查与 CI 验收方案

提案，尚未执行集群验证。首批范围为 `meta.batch_namespace_visibility` 的 `dual.no-cache.stage-on` 组合。

## 复核依据

本地 output/runs 中三份报告的 RunID 为 `61fc619fb77581fa701cf7a1d9c52e56`、`601961e5e35d6cf695ca3012196ffae1`、`09c3606d6c3e8870dbb845e532f2b2be`。三次失败均在 verify-mutate，读端 Stat 旧路径 original-00 至 original-15 成功，随后 ReadDir 仅列出 new-00 至 new-15。已删除路径没有同类异常。检查从批量操作结束约 10 秒后开始，整轮耗时约 80 至 85 毫秒。两个接口按顺序调用，期间状态可能改变。三份记录不代表独立随机样本。

[用例实现](../internal/cases/batch_namespace.go)先改名再删除，整批完成后启动计时。原观察顺序、时间窗口、失败签名和清理策略保持不变。[现有对照](cluster40-regression-20261218.md)中串行和并发均有失败。

## 第一轮改造

| 负责人 | 任务 | 验收 |
|---|---|---|
| 测试框架 | 记录已有调用的开始和返回相对时间、角色、路径、errno、inode、nlink。保留基线、新名及旧名的映射，单列 ReadDir 差集 | 复用 Stat 返回值，正式路径不新增探测。模拟执行器校验调用序列，旧报告缺少字段显示未知 |
| 客户端开发 | 对齐挂载身份、缓存有效参数、客户端请求和 MDS 响应 | 能区分缓存返回、远端返回、证据不足。缺日志不得推断缓存命中 |
| 测试开发 | 用脱敏最小样本回放旧名残留、删除残留、混合异常、纯目录枚举异常和通过 | 仅符合原签名的失败标记已知，保留原始判定 |
| CI | 保存计划摘要、程序版本、原退出码、首轮与复测结果、审计和清理状态 | 已知失败、复测通过、缺少必测、清理未确认均不能让失败的发布任务转绿 |

## 排查顺序

1. 固定构建、环境、种子、数据规模与挂载方式，保留原批次顺序和同组任务。先验证基线能否复现，未复现则报告样本量和剩余不确定性。
2. 独立诊断任务按串行或双路并发、共享或独立挂载组成四组，每组先跑 5 轮，按轮随机交错。20 轮仅供筛查，零失败也不能单独证明修复。记录实际重叠、主机负载与缓存状态。每次使用新会话，清理确认后继续。单例仅用于缩小范围。
3. 独立试验交换 Stat 和 ReadDir 顺序，观察异常是否随先后变化。必要时引入未预热的第三客户端，核实相同 FSID。所有附加观测与正式验收隔离。
4. 修复后在同条件下交替运行旧版与候选版，报告每组失败次数和总次数、失败特征与证据缺失。最后重新执行受影响的正式套件及既有发布门禁。

[发布审计规则](regression-quality.md)与[已知问题规则](../configs/ci/cluster40-known-issues.yaml)继续生效。诊断附件按相对路径归档，移除凭据和无关日志。

## 第一阶段实现与本地验证

单次报告进入失败用例，先看首个异常步骤、预期、实际和差异明细，再展开“一致性观测”下的“命名空间操作”。完整证据页保留步骤和日志链接。诊断 JSON 中的 `diagnosis` 是只读摘要，判定仍由原断言与执行错误决定。

批量用例在已有调用上记录写端 Stat、Rename、Unlink 及读端 Stat、ReadDir。每轮完成时写入 `observations[].namespace_operations`，开始和结束时间是控制端相对用例起点的纳秒数，包含调用往返开销。inode 用十进制字符串保存，避免浏览器丢失精度。单用例最多保留 512 条操作，超出部分按轮记录 `namespace_omitted`，路径差异单独保留。未形成观测就中断的调用仍需查步骤日志。不同挂载的 inode 解释需结合 FSID 和客户端映射。

本地模拟用 1 秒窗口故意返回旧路径 Stat 元数据，实际目录枚举只返回新名。验证基线 65 条、变更阶段 81 条记录的顺序和 inode 关联。正式环境原 10 秒契约不变。可运行以下测试复核。

```bash
go test ./internal/cases -run 'TestBatch(NamespaceVisibility|RenameStaleStatEvidence|TraceLimit)$'
go test ./internal/report -run TestBatchDiagnosis
go test ./internal/regression -run TestDeletedPathsAreNewFailures
```

历史报告 601961e5 中相同定义和契约的读端 entry-zero 和 dentry-zero 组合各通过一次。参见[读端参数对照](../configs/experiments/client-migration/reader-metadata.yaml)。建议在后续对照中分别复测两项参数。现有样本无法区分缓存层、操作顺序或偶发波动。
