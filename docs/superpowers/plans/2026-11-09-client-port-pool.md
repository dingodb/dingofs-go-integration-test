# Client instance port ownership implementation plan

Goal: 正式环境集中维护客户端实例端口，Group 通过 binding 引用，保留旧格式兼容。
Architecture: 40 本机 Managed alpha=11135、beta=11136，单端复用 alpha，组串行并各自管理进程。16 Attached 挂载与 SSH 迁入主机/实例清单，不虚构管理端口。绑定端口冲突报错，同一端点端口跨组只能由同一实例复用。

- [x] 添加正式配置契约测试并确认旧配置不满足。
- [x] 迁移两个正式环境与全部六个套件，保留用例、Profile、生命周期及拓扑。
- [x] 加强绑定端口冲突验证，更新原端口基线测试。
- [x] 执行配置、CLI、Runner 测试，静态校验正式配置，更新说明。

边界：不连接集群、不修改实际部署；独立进程之间的分布式租约不在本次范围，多任务需独立资源池。

验证：六个正式套件与迁移前原始 YAML 的归一化对比通过；保留历史 baseline，只调整明确批准的实例标签和端口期望。config/cli/runner/environment 测试通过，独立审查未发现问题。未执行真实集群测试或改变实际部署。
