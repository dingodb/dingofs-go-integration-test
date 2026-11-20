# 资源配置收敛与并发验证（2026-11-12）

状态：实现、独立复核、客户端和纯缓存三轮配对验收、最终资源审计均已完成。两个试点验证支持独立资源下的两组并行，不改变正式套件默认并发。

## 交付

- 9 份 Managed Suite 删除 126 处重复 mode，其余解析后的 YAML 字段不变；用例、Profile、角色、断言和套件覆盖保留。
- plan 增加候选资源/独占原因；report 增加实际资源、等待原因及含清理的单调执行区间。不修改原有资源键、选择顺序、全局独占和隔离规则。
- 两个现有格式的试点：独立客户端与不重叠的缓存池；没有新增 mode、资源分配语言或全局默认并发。
- 三轮配对工具固定程序/输入/组件哈希，交替串并行，核对覆盖、参数、断言和真实区间重叠；SIGINT/SIGTERM 会转发取消并等待清理。

## 本地验证

Go 全项目测试、针对性 runner race 检查、修改包的 go vet、28 个 Python 测试通过。Case/Suite 生成文档检查通过。两项独立复核问题均有 RED/GREEN 回归，修复后复核无剩余 Important 问题。日志保存在[本地验证证据](resource-concurrency-20261112-reports/local/)，交付文件记录在[文件哈希清单](resource-concurrency-20261112-reports/local/implementation-files.json)。

全局 go vet 仍报告本次未改动的 `internal/control/controller.go:33`：stdout/stderr 重复 JSON tag。未顺带修改该组件。

## 现场条件

在 40 节点以 dingofs 用户执行；MDS 10.220.32.42:26900，文件系统 dingofs-main-auto。复用既有 cluster40 环境 ID 和 `/home/dingofs/dingofs-test/environment-locks`。测试专用根为 `/home/dingofs/dingofs-test/resource-concurrency-20261112-1`。

客户端与缓存程序版本均为现有 f018b8dc2；客户端私有基础配置固定 `--buffer_pool_mb=32`，两种并发模式完全相同。该配置沿用此前启动诊断的可控试验设置，不代表默认 buffer pool 的启动行为已被修复。客户端端口 11251/11252，缓存端口 51351/51352；未升级组件、修改共享服务配置或清理借用缓存。

测试程序 SHA256：`2d01aa52c132d7644a9ea80074904ecbbd23d8f859e68d05f2b4359be3f86e7b`。

## 三轮现场结果

每次固定 `jobs: 1`，只改变 `group_jobs: 1/2` 和报告目录；执行顺序依次为串/并、并/串、串/并。耗时为完整 run 命令的墙钟时间，包含准备和清理；未使用 Group 耗时之和替代总耗时。

| 试点 | 第一轮串/并（秒） | 第二轮串/并（秒） | 第三轮串/并（秒） | 中位数串 → 并（秒） | 中位数下降 |
| --- | --- | --- | --- | --- | --- |
| 独立客户端 smoke/overwrite | 8.523 / 3.576 | 6.877 / 3.444 | 5.721 / 3.847 | 6.877 → 3.576 | 48.00% |
| 独立缓存启动/停止后重启 | 396.883 / 198.593 | 396.497 / 194.819 | 408.647 / 202.227 | 396.883 → 198.593 | 49.96% |

两类试点各六次运行、24 次 Case 执行，共 48 次全部 PASS；没有 SKIP。所有串行运行的真实区间峰值为 1，并行运行均为 2；配对的用例覆盖、必要断言、验证字节、Profile、seed、一致性及超时检查通过。两个验收工具退出码均为 0。

原始汇总：[客户端](resource-concurrency-20261112-reports/live/clients-comparison/summary.json)、[纯缓存](resource-concurrency-20261112-reports/live/cache-comparison/summary.json)。各汇总中的相对路径可定位完整报告、计划、命令日志和输入快照；二进制通过哈希引用，未重复归档。

## 清理与运行条件

[最终审计](resource-concurrency-20261112-reports/live/audit.json)通过：24 个缓存会话全部关闭，无 quarantine 或清理错误；24 个测试成员均已从 MDS 移除。未发现测试专用进程、挂载或四个试点端口的监听。既有三个借用缓存成员的身份、地址、端口、权重、状态、锁定标志及组名与运行前一致；cluster40 环境状态 ready，锁已释放。测试日志和结果目录保留供追溯。

全程 vmstat 采样 929 次：最低空闲内存约 46.3 GiB，无换入/换出，最低 CPU idle 为 40%，最高 I/O wait 为 40%。I/O 等待存在波动，不能据此声称运行期间没有主机竞争；本次每一对试验均获得明显耗时下降。原始监控在[vmstat.log](resource-concurrency-20261112-reports/live/vmstat.log)。

## 推广边界

结果仅覆盖本次用例、固定客户端基础配置、两套独立资源和现场负载，不能外推为所有套件的固定提速比例。共享缓存、联合测试、容量和严格时序用例仍保留原有保护。后续按具体用例与资源条件扩大验证；不因本次成功自动提高全局并发或放开独占规则。使用方式见[资源配置与并行试点](resource-concurrency.md)。
