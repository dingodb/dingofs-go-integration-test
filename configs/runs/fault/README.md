# 通用故障回归

这里的 Run 负责组合已有 Suite 和安排执行节点。单独验证重挂或写回恢复、定向注入 MDS 故障时，先看 [recovery 与 fault 选用指南](../../suites/recovery/README.md)。

[process-fault](process-fault.yaml) 串行验证客户端崩溃恢复和缓存成员中断。需要本地写端、共享缓存组和独立的 lifecycle-tests 池。先使用[独立故障环境模板](../../environments/templates/local-fault.yaml)离线预演。

```bash
./bin/dingofs-test-runner plan --dry-run --strict-coverage \
  --run-file configs/runs/fault/process-fault.yaml \
  --environment configs/environments/templates/local-fault.yaml
```

实际执行前核实环境和授权，见[隔离故障回归](../README.md#隔离故障回归)。使用环境绑定的控制节点时选择 [Worker 故障回归](worker-process-fault.yaml)。该入口先执行缓存成员中断，再在 client-control 节点验证客户端崩溃，启动重试为零。[诊断入口](diagnostics.yaml) 单独观察未同步写入的崩溃边界。独立故障注入专项见 [specials](../../specials/README.md)。
