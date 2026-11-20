# 本机动态客户端角色配置简化

用户已确认实施：本机 managed 套件直接声明角色和 Profile；环境提供动态端口范围，删除仅用于固定端口的 alpha/beta/gamma 清单。保留 attached 与实际跨主机绑定。

- [x] 40 环境与 CI 模板启用 12000–12100 端口范围。
- [x] 正式 managed 套件与 CI 套件移除中间 binding。
- [x] 更新迁移断言、环境说明和生成的覆盖说明。
- [x] 配置、运行器、CI 渲染回归与独立复核。

Ruling: 当前目录没有 Git 元数据，直接在共享工作目录完成已授权修改，不创建 worktree 或提交。历史快照保持原样；资源默认值测试仅在临时输入中去除本次废弃的绑定，以继续严格比较其余有效配置。并发默认值、缓存配置、用例及 Profile 保持不变。

验证：internal/config、internal/runner 全包通过；executor TestDynamicManaged 两项并发/重挂载测试通过（4.292s）；CI Python 渲染两项测试通过；生成 CI 环境离线 validate 通过；suite-doc --check 通过。12 份 YAML 的结构比较只出现获准的绑定与端口变更。独立复核无阻断问题，指出的旧 alpha/gamma 注释已修复。未执行真实集群测试或远程部署。
