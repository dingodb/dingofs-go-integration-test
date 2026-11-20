# 已有环境与统一升级设计

用户已确认实现：已有环境包含服务端、分布式缓存、客户端。升级是统一环境变更，Attached / Managed 仅表示测试阶段客户端所有权。不创建、回收或自动降级集群。

## 实现决策

保留 version 3 运行配置和 version 1 环境文件。新增 --environment 显式选择个人环境，外部环境整体替换旧环境引用，环境 clients 绑定逻辑角色，Group 保存测试需求。环境 mode 提供默认值，Group 可选 mode，以便同一环境既有 Attached 组也有 Managed 组。客户端绑定包含已有 mount/host/helper 和 Managed 程序准备所需路径；每种模式仅取适用字段。保持现有本机 Managed 驱动，跨节点 Attached 继续使用已部署的 helper；本轮不在缺乏远端进程所有权协议时冒充远端 Managed。

统一升级通过环境 preparation.adapter 的 argv 调用现有升级工具包装器；不用 shell 拼接。stdin 为 version 1 JSON，请求包含 action inspect/upgrade、cluster_id、明确 components 清单（id、kind server/cache/client、target_version、client_state running/prepared）。stdout 返回 version 1、cluster_id 及逐组件 id/version/healthy/runtime_id/state。客户端 running 必须提供实际运行进程身份，prepared 只表明程序准备完成，不能冒充已有挂载升级。适配器负责节点位置映射、升级顺序、cache 处理及已有客户端重挂载。目标版本必须是适配器可核验的精确版本。

默认 keep；只有 run --upgrade 才请求 upgrade。已有 preparation 时 keep 也执行 inspect 并验证完整清单及健康，不强制当前版本等于升级目标。升级顺序为 inspect → upgrade → inspect；升级动作失败后仍尝试 inspect 记录部分状态，不进入用例。成功必须目标版本全部吻合，running 客户端版本变化必须有新的 runtime_id。输出记录前后观测、阶段与错误；不自动回滚。请求与响应最大 1 MiB、工具有独立超时和进程组取消，失败也保存报告。plan 不执行 upgrade，可显示升级计划与当前 inspect 状态。

新增 validate 离线校验、groups/suites list、--mount --case 快捷单端测试。提供通用套件与环境样例，说明动态客户端在升级后才启动、Attached 在升级后重新探测。所有真实升级由用户显式执行 CLI，本轮仅使用本地假适配器验证，不访问真实集群。

## 验收

旧配置兼容；外部环境替换缺失旧引用；同一环境可绑定不同模式；默认不升级；缺少清单成员、版本不符、非健康、集群身份不符、超时、升级失败均阻断且保存证据；升级后才探测 Attached/启动 Managed；CLI 与 API 一致；全量普通测试通过。

## 审查后补充

客户端清单包含位置：running 提供 mount/host，prepared 提供 binary（本轮为本机）。配置绑定与观测均核对位置，禁止升级另一程序后测试旧路径。环境端口绑定允许顺序组复用，组隔离/清理错误后停止后续组。适配器主进程结束后统一终止进程组残留，覆盖 WaitDelay 只关闭管道的情况。
