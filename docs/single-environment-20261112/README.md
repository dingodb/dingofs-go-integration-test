# 一集群一环境：实现与验证（2026-11-12）

正式环境只有 `40-dingostore.yaml` 和 `16-tikv.yaml`。普通回归、缓存专项和文件系统管理使用同一份 40 资源清单，由 Suite/Group 选择所需资源。CI 模板位于 configs/ci，生成的环境作为运行产物保存。

使用方式和迁移影响见[环境说明](../../configs/environments/README.md)。本次新增管理操作的每次执行授权：plan/run 的 `--allow-filesystem-control`。未授权、缺少工具或工具不可执行时，在准备资源前失败；旧 mutable YAML 字段不绕过授权。普通用例不会初始化管理工具，报告记录授权参数。

## 验证结果

- [完整 Go 测试](verification/go-test.log)：PASS。
- [Python 测试](verification/python-tests.log)：30 项 PASS。
- [针对性 race](verification/race.log)：PASS。
- 生成文档 --check：退出码 0。
- [CLI 检查](verification/cli-check.json)：管理 plan/run 未授权时拒绝；普通、缓存生命周期、容量和管理套件使用同一环境离线校验通过；运行时生成的 CI 环境通过校验。
- 独立代码复核：无 Important/Critical 问题。
- [旧入口快照](previous-environments/)与[哈希](previous-sha256.json)：原样保留；全部专用缓存池定义与原配置相同，16 环境仅重命名。

统一客户端 work_root 使用原普通环境的 /work；退出预算采用原联合测试 60s/10s/30s/5m。两套套件中原有的两个子目录挂载场景继续保留，去重测试仅明确豁免这两个已知跨套件重叠。用例超时、断言和并发默认值不变。

本次未运行现场工作负载，也未升级远端程序。上一轮只读探测中的前置条件仍需满足：16 helper 协议17与控制器20需匹配；40管理工具需准备。历史机器报告及既有验收数据未改写，本次不新增现场 PASS 声明。
