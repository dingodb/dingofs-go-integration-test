# Close-only / open-unsynced crash diagnostics

用户确认将两个诊断边界接入正式框架，延续直接执行授权。复用Managed故障控制、原writer缓存重启及fresh reader；不重新尝试已跳过的现场测试。

新增 `data.close_only_crash_diagnostic`、`data.open_unsynced_crash_diagnostic`。先fsync关闭marker，再写独立16MiB payload。close-only使用普通write最终关闭，不调用payload fsync。open-unsynced通过已有write帧全部Final=false写完，直到writer被SIGKILL且退出确认前不释放FD，不查询payload属性或预热reader。新增Supervisor方法仅编排已有协议，保持17/r15兼容。

恢复后只做一轮fresh-open摘要观测；成功时再记录metadata及EOF。分类为FULL、PARTIAL（与原数据前缀摘要相符）、EMPTY、MISSING、READ_ERROR、OTHER_CONTENT或OVERLONG。记录原始大小/摘要/errno、独立预期、metadata/EOF状态及时间，不用后续重试覆盖。系统调用读取错误是已观察的诊断结果；丢失协议响应/身份错误/恢复或清理失败仍ERROR/INCONCLUSIVE，不能升级OBSERVED。诊断不对未声明的持久性或稳定性作断言。

结果增加OBSERVED状态、独立diagnostic字段及汇总，与fsync PASS分开。包含OBSERVED的报告退出码3、suite_complete=false；JUnit明确标记诊断并保持非绿色，避免CI当成持久性验证通过。系统/清理错误和真实FAIL优先级沿用现有规则。

选择在Go内扩展既有case/runner与报告，不调用外部Python。诊断实例始终保留数据，禁用Reclaim；不将观测摘要变成验证oracle或删除授权。该选择可处理空文件、缺失、未知内容及读取错误，代价是留下供排查的隔离目录，后续需独立回收。

三个边界以独立Scenario隔离：原fsync套件仍4实例；新增四模式诊断套件8实例；组合套件12实例。每实例独立Managed组与端口，故障/残留状态不明则隔离。已确认fsync用例的严格断言与回收不变。现场受环境限制，本轮交付本地验证与运行入口，不声称实际FUSE/集群通过。
