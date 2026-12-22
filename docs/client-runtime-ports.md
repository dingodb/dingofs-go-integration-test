# Managed 客户端动态端口

公共环境在 `managed.port_range` 声明动态端口。以下为 v3 片段，完整示例见 [16 双模式清单](../configs/environments/16-TiKV.yaml)。

```yaml
version: 3
environment:
  # 其他主机、文件系统和 MDS 字段照常填写。
  managed:
    hosts: [node1]
    binary: /opt/dingofs/bin/dingo-client
    work_root: /var/tmp/dingofs-test
    port_range: [12000, 12100]
```

同一主机上已有挂载的指标端口和 SSH 端口需要预留。已知的 MDS 与缓存端点也会从候选范围扣除。独立环境校验拒绝没有可用端口的主机，套件校验进一步核算各组在同一主机上的角色数。多个并行组最终以运行时租约为准。

省略 `dummy_server_port` 的 managed 客户端在 Group 执行时获得范围内的端口，不需要为并发组各写一套 alpha/beta。套件仍明确指定角色及 Profile。参考 [40 环境](../configs/environments/40-dingofs-DingoStore.yaml) 与[双端一致性 Suite](../configs/suites/consistency/namespace.yaml)，先做离线预演。

```bash
./bin/dingofs-test-runner validate --config configs/suites/consistency/namespace.yaml --environment configs/environments/40-dingofs-DingoStore.yaml
./bin/dingofs-test-runner plan --summary --config configs/suites/consistency/namespace.yaml --environment configs/environments/40-dingofs-DingoStore.yaml --suite integration
./bin/dingofs-test-runner run --config configs/suites/consistency/namespace.yaml --environment configs/environments/40-dingofs-DingoStore.yaml --suite integration
```

运行前替换示例资源并核对协调节点。这些命令不是现场验收结果。

固定端口优先：环境客户端实例已有 `dummy_server_port` 时使用原值。attached 客户端不参与动态分配。混合模式文件中的范围仅作用于 managed 组。

## 分配与并发

- 范围为闭区间，限于 1024–65535；默认不猜测系统允许使用的端口范围。
- 动态客户端使用 `<work_root>/runtime-<RunID>/<SessionID>-<client>/` 下的独立工作目录。各 Group 不会仅因使用相同实例声明或基础 work_root 而串行。
- 在每个实际执行主机上预留本组端口；范围不足时明确失败，并撤销已经完成的预留，不等待形成死锁。整个 Group 准备完成前不启动客户端。
- 排除已知固定客户端和缓存服务端口，并检查目标主机 TCP IPv4/IPv6 监听冲突。固定客户端端口不自动换号。
- 分配与运行保留主机、用户范围内的端口记录。相同用户使用不同 SSH 别名访问同一主机仍共享记录；不同用户应使用不同端口范围。
- 重启/重挂载沿用本组已分配端口；只有客户端会话确认安全关闭后才释放记录。重启期间不会重新分配。
- 共享缓存、已有挂载、严格一致性及故障测试的冲突和独占限制仍生效。端口独立并不保证每种测试都允许并发。

端口记录协调本框架的分配，不能阻止其他程序竞争端口。预留 socket 在启动前关闭，未采用客户端继承 socket 的方式。动态客户端就绪检查会确认其进程实际拥有指定监听端口；竞争导致启动失败时按原逻辑回滚，不对未知启动错误自动重试。

## 证据与异常

`plan` 展示请求范围和独立目录策略，不占用端口。校验基础配置时，计划渲染使用范围起点作为示例端口，并以 `port_allocation_pending: true` 标记；这不是已分配端口，不能直接启动。`run` 的 `Groups[].client_ports`、`EffectiveGroups`、资源使用策略和 `Environment["<group>.client_port_leases"]` 记录实际分配结果与占用目录。启动前还会将分配证据保存到输出目录的 `<SessionID>-client-ports.json`，便于中断后核查；该文件不是回收成功证明。

占用记录位于目标主机 `/tmp/dingofs-test-client-ports-<UID>/<port>.json`，包含会话、角色、端口和预留 helper PID。正常结束删除记录；客户端清理不确定、交接后的连接断开或运行器崩溃时保留。分配请求超时或 helper 被强杀时，即使尚未交接端口、尚未启动客户端，也可能留有记录。记录不等同于客户端仍然存活，也不会自动过期。只有核对报告、资源日志、进程身份和监听状态，确认相关客户端已退出后才能人工删除对应记录；不要整体清空目录。helper PID 只是分配证据，不能单独用于判断客户端已退出。

远程运行需要目标主机安装支持 `--internal-port-lease` 的新版 helper；旧 helper 不会降级为不受协调的分配。本次代码测试使用本地进程与模拟 SSH，不代表远程 DingoFS/FUSE 现场验收。

40 日常环境和 CI 模板已启用 `[12000, 12100]`，对应套件直接声明角色与 Profile，不再绑定 alpha/beta/gamma。其他环境迁移时添加范围，并删除需要动态分配客户端的固定端口字段；真实的跨主机绑定可以保留。
