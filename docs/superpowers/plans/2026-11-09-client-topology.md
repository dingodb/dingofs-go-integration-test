# Cross host client topology implementation plan

Goal: 一套集群和文件系统上的跨主机客户端资源池，独立身份与用例角色绑定，兼容已有配置。
Architecture: 环境文件 hosts/clients 声明资源；Group clients 的 binding 绑定实例，角色不再是实例身份。现有单/双端保持；增加 writer+reader+reader2 多读端场景验证真正三客户端。远程 Managed 通过持久 SSH 控制代理持有本地主机 Driver，禁止裸 PID 控制。

- [x] 远程 Managed Driver、协议入口、探测与生命周期测试。
- [x] 通用角色/多客户端编排、三端可见性用例与身份验证。
- [x] 主机清单、实例绑定、配置校验与示例；对接两项实现。
- [x] 集成测试、独立审查、文档及全量验证。

边界：保留现有客户端进程/挂载身份、所有权和异常隔离；真实 SSH/FUSE 验收不由单元测试替代。网络受限时保留明确验证限制。不修改用户已有环境部署，不连接真实集群。

实现记录：增加主机清单、实例绑定与报告追溯；Managed 持久 SSH 生命周期；一写多读并发校验；资源池全部端点的隔离预留。原有配置及用例保留。
设计边界：remote client.crash 缺少远端缓存身份完整取证，明确 SKIP；超过双端组的生命周期用例 SKIP，需独立双端配置组。远程证据暂存远端。
审查修复：SSH Start ACK 丢失改为 typed residual 并隔离；重启 Start uncertainty 保留 holdErr；Attached 忽略 inventory Managed 路径；主机路径覆盖不再要求冗余全局路径；单端 helper 强制完整身份；Managed 显式跨主机验证实际 HostID。
验证：host/binding 配置测试、三 Helper Engine 集成、远程 fake SSH 启停重启与不确定性隔离、race 测试、45 用例定义、生成目录、示例 validate 和 go vet 通过。完整回归结果见最终交付说明；未连接真实集群。

回归适配：新用例目录计数更新为 45；测试 matrixDriver 现在提供与 Helper 一致的完整身份，挂载替换拒绝测试继续通过。完整测试发现两个原有 POSIX 缓存 API 测试因沙箱禁止 listen tcp 失败；最终回归显式排除这两个环境受限测试，其余测试正常执行。该排除不代表真实网络/FUSE 已验收。
