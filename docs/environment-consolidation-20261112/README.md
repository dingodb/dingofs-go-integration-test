# 环境整理验证记录（2026-11-12）

本记录保留上一轮“四入口”整理结果；现已由 [一集群一环境](../../configs/environments/README.md) 取代。上一轮完成了 10 份配置向 4 个长期入口和 1 个 CI 模板的迁移。入口、选择规则、旧文件映射及现场前置条件见 [环境说明](../../configs/environments/README.md)。

- 原始配置：[十份原样快照](original-environments/)，[SHA256](original-sha256.json)。
- 全项目 Go 测试：[PASS](verification/go-test.log)。
- Python 测试：[30 项 PASS](verification/python-tests.log)。
- 套件覆盖生成文档检查：退出码 0，[输出](verification/docs-check.log)。
- 独立复核：无 Important/Critical 问题。
- [40 节点只读探测](verification/node40-probe.json)：环境 ready、锁未持有、所查端口空闲；管理专项控制工具不可执行。
- 16/17/18 三个节点稳定 helper 均返回 `dingofs-test dev (protocol 17)`；17/18 的旧 P2 临时路径也是协议 17。当前本地程序协议 20，运行前需准备匹配 helper。

本次现场仅做只读探测，未运行工作负载、部署 helper 或更改共享服务。离线校验通过不代表上述现场前置条件已满足。历史机器报告和哈希清单未改写；历史说明文档的配置链接已指向归档。
