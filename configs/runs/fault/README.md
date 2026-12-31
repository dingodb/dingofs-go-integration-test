# 通用故障回归

[全部 Run](../README.md) · [恢复与故障选用指南](../../suites/recovery/README.md) · [独立故障注入](../../specials/README.md)

这里的 Run 组合已有 Suite，指定执行顺序和控制节点。只验证正常重挂时选 [remount](../../suites/recovery/remount.yaml)。定向重启 MDS 和网络故障走独立专项。

## 选择计划

| 计划 | 适用条件 | 结果边界 |
|---|---|---|
| [process-fault](process-fault.yaml) | 本地写端、共享缓存组和独立的 `lifecycle-tests` 池 | 先验证同步后客户端崩溃恢复，再检查缓存成员中断期间的读写 |
| [worker-process-fault](worker-process-fault.yaml) | 使用环境绑定的 `client-control` 节点 | 先中断缓存成员，再到 Worker 验证客户端崩溃。启动重试为零 |
| [diagnostics](diagnostics.yaml) | 观察未同步写入的崩溃边界 | 诊断结果单列，不能证明已同步写入的持久性 |

## 离线预览

第一条使用带占位值的[本地模板](../../environments/templates/local-fault.yaml)，仅供离线预演。第二条检查 40 环境的节点路由。该清单是 v3 回归，不接受 `--strict-coverage`，请核对两个选择的实际任务和授权。

```bash
runner=./bin/dingofs-test-runner
"$runner" plan --dry-run --strict-coverage --run-file configs/runs/fault/process-fault.yaml \
  --environment configs/environments/templates/local-fault.yaml
"$runner" plan --summary --run-file configs/runs/fault/worker-process-fault.yaml \
  --environment configs/environments/40-dingofs.yaml
```

## 实际执行与恢复

1. 本地模板先复制到私有位置，替换环境 ID、MDS、程序路径、卷、写端和专用池。用真实清单重新预览。Worker 模式还要检查主控和工作节点的环境锁、工作目录与输出位置。
2. 只允许操作本次创建的受管客户端和隔离成员。实际执行使用 `run --allow-process-fault`，明确传入已核实的 Run 和环境路径。授权仅本次有效，已有挂载和共享组保持原状。
3. 对照[全量路由与报告](../../../docs/full-regression.md)检查各子报告的审计结论、缓存会话、重启记录和数据断言。核对共享组、临时端口、挂载和进程已回到基线。状态不明时保留现场，按[恢复指南](../../../docs/environment-lock.md)处理。
