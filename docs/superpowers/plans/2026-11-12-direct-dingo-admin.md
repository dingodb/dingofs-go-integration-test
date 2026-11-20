# 直接使用 dingo 管理接口

已获用户批准：移除额外 dingofs-test-control 依赖，使用 environment.dingo_binary，由框架转换真实命令与输出。

依据：只读核实 dingodb/dingocli main 源码（/tmp/go-auto-dingocli-inspect，commit b216c94aaf0aa96ccaf43163ea9b355af04c92f8）。目录统计支持 fs dirstats info --format json 和 syncdir --repair；配额只支持整数 GiB，预热不提供原约定的结构化结果，trash restore 按小时批次操作。

Ruling: 不把 KiB 配额测试改为 GiB，不将单条 trash 恢复扩大为批次恢复。当前不兼容的 quota/warmup/trash 专项在资源准备之前返回明确错误。目录统计接入真实 CLI。旧 control_tool 字段明确拒绝迁移，不把自定义适配程序冒充 dingo。保持用例定义和断言不变。

- [x] 配置迁移及授权检查。
- [x] 真实 dirstats 命令、错误解析、实例路径隔离与操作证据。
- [x] 测试、文档和独立复核。

无需重复授权。当前目录无 Git 元数据，直接修改工作区；不部署、不执行真实管理操作。

专项验证：control/config/runner 全包通过；control/runner 针对管理路径的 race 回归通过；vet control/config/runner 通过。40 环境和当前 filesystem-features.yaml 离线 validate 通过。新增测试确认原生命令参数、实例目录隔离、递归 ground-truth、RPC 错误、坏 JSON/缺字段/计数溢出、旧字段迁移提示和未支持能力提前阻断。

检查发现原管理日志 Stdout/Stderr 重复 JSON tag 导致输出证据丢失，已修复并增加序列化回归。

最终验证：go test -buildvcs=false ./... 退出 0；后续日志字段修复与测试补充已通过 control/runner 回归及 vet。独立只读复核无阻断问题；非阻断建议为证据文件 rename 后补目录 fsync，当前沿用原有持久化边界，不宣称掉电级证据保证。未执行真实集群验收。
