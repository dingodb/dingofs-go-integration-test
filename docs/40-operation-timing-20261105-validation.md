# 40 集群：操作时序取证与边界重放（2026-11-05）

本轮完成测试器时序取证能力；产品候选保持不变。新增证据用于区分请求排队、helper 挂载校验、操作执行与整轮观测耗时，不改变 10 秒收敛阈值、200ms 稳定确认、轮询间隔或原有 I/O 顺序。上一轮的 42 PASS / 6 FAIL 记录仍有效，尚不能宣布边界问题修复。

## 变更与验证

- Event 增加请求路径、phase/attempt、阶段起点及单调时钟相对耗时；保留 metadata/names/exists 状态快照，深拷贝输出，不保存文件内容。
- helper 分别记录校验和操作耗时；响应丢失仍保留 Unknown，未执行操作不伪造执行证据。内部协议升至 16，构建标识 r14；旧 helper 握手拒绝。
- rename、目录树 rename、文件可见性与删除观测关联阶段和轮次。writer mutation 没有被误标为 reader 观测。
- TDD RED/GREEN、真实 helper/文件 I/O 集成测试、相关 executor/cases/report race 通过。本地全套 Go 测试仅有两个既有 POSIX localhost HTTP 监听测试被 sandbox EPERM 阻断；完整 POSIX 测试二进制在远端执行通过。不能将本地全套记为通过。
- 独立审查 Critical/Important 为 0；保留一项 Minor：挂载校验失败分支缺少专门的时序测试。分析器修复了将无效时序误计入确定超时证据的问题，负残差、错误起点、真实迟到三种回归场景通过。

产品候选 SHA256：`d7cd21cf7979ec726e2de1c618a26d228424dd71b57765a59bff406abf15b201`。
新测试器 SHA256：`5a90fc59ac38d5f1efc58bf8b52cfd9a39886a76bd83c721671d16ccd5b27e52`。
[12 文件补丁](40-operation-timing-20261105-reports/operation-timing.patch)、[源码清单](40-operation-timing-20261105-reports/source-manifest.json)及测试日志可用于复核；补丁重建哈希一致。

## 首轮同序 48 槽位

沿用上一轮 6 类用例顺序、seed 11/23/37、串行四组与并发各两组，独立目录、端口 142xx。

| 阶段 | PASS | FAIL | INCONCLUSIVE | 组状态 |
|---|---:|---:|---:|---|
| 串行 | 24 | 0 | 0 | 4 Closed |
| 并发 A | 6 | 0 | 6 | 1 Closed / 1 Quarantined |
| 并发 B | 12 | 0 | 0 | 2 Closed |
| 合计 | 42 | 0 | 6 | 42 实际执行，6 未完成准备 |

并发 A 第二组错误为 `helper handshake: context deadline exceeded`；同时记录客户端停止超时（PID 3024573，含 start identity）。随后最终审计确认该身份退出、各测试作用域资源清空。历史清理错误保留，不能因最终清空而抹去。后续只读探测 MDS41 `/vars` 返回 HTTP 200，但不能据此认定握手超时由 MDS 引起。

15 个可观测客户端端口的 8 项实际参数均核对一致；未准备完成组的 14223 未采到参数，明确保留缺口。inode/dentry TTL=10s、FUSE attr/entry=1s，readdir/keep_cache/auto_inval_data=true、direct_io=false。两个并发测试的用例生命周期交叠下界为 15.570 秒；这不证明每个系统调用同时执行。

目标 rename/目录树 rename 共 16 个槽位，14 个实际执行且 PASS；关联 2,122 个观测轮、23,852 个请求，执行目标无 helper 时序缺失。另两个目标因未执行而缺 reader events。没有发现旧状态请求在 10s 后开始、确定操作在 10s 后开始、或旧状态响应在 10s 后返回；已执行目标均曾在 10s 前分别观测到所需旧路径消失。分别消失的观测不等价于同一瞬间的完整命名空间状态，也不保证未来无回退。

首轮最慢收敛 `serial-r2 / meta.directory_tree_rename_visibility`：9.983630945s，距阈值仅 16.369ms。对应首个完整匹配轮（attempt 50）从 9.904915417s 开始，约 78.797ms；其中父请求合计 78.590ms、helper 校验 34.924ms、操作 39.004ms、请求剩余开销 4.660ms，轮间等待约 100.240ms。随后继续进行 attempt 51、52 的稳定性确认，最后一轮结束于 10.278655662s；现有收敛断言使用首匹配时间，不能把稳定确认结束超过 10s 误判为超时。上述成本足以影响边界观测余量，不能据此解释上一轮全部超时，更不能据此放宽判定。

[首轮结果](40-operation-timing-20261105-reports/initial-analysis/analysis-summary.json)、[逐轮时序](40-operation-timing-20261105-reports/initial-analysis/round-timing.json)、[逐例属性证据](40-operation-timing-20261105-reports/initial-analysis/case-timing.json)、[缺口](40-operation-timing-20261105-reports/initial-analysis/timing-evidence-gaps.json)。

## 并发末组补跑

新目录 `operation-trace-retry-20261105-keywga4x`、端口 14261/14262/14281/14282，各补跑原 A/B 第二组六例，顺序、seed、候选、阈值保持。结果 **12 PASS，2 Closed，运行及清理错误均为空**；4 个端口的 8 项实际参数均验证一致，两阶段合计 19 个端口，首轮 14223 缺口保留。此阶段独立统计，不替换首轮 INCONCLUSIVE，也不具有完整前序组的缓存背景。

补跑最慢收敛 9.867713844s；4 个目标实例关联 606 轮、6,824 个请求，无时序缺口，也没有旧状态越过 10s 的操作证据。两组用例生命周期交叠下界 20.639 秒。加上首轮，共 60 个槽位、54 个实际执行且 PASS、6 个 INCONCLUSIVE；18 个目标实例、2,728 轮、30,676 个请求。

[补跑结果](40-operation-timing-20261105-reports/retry-analysis/analysis-summary.json)、[时序汇总](40-operation-timing-20261105-reports/retry-analysis/timing-summary.json)。最终五个测试作用域均无进程、挂载、监听端口和活跃客户端身份残留，三个既有挂载逐项保持；共享客户端、专用候选及新测试器哈希均符合预期。原产品目录 17 个用户修改文件及候选源码 11 文件哈希保持。首轮历史清理错误仍计入结果。见[最终核验](40-operation-timing-20261105-reports/final-verification.json)及[现场快照](40-operation-timing-20261105-reports/final-snapshot.json)。

## 时序证据限制及下一步

父请求耗时从 Supervisor 锁内开始，到响应解码结束；不含入锁前等待。helper 操作体不是单个 syscall 的线性化时间。helper 绝对墙钟只保留作关联，不与父时钟直接相减；利用同主机单调时钟耗时给出操作所在区间。请求减 helper 的剩余开销包含传输、调度、序列化等，不能全部称为网络延迟。重复读取同一已打开句柄的后续分片不当作新的路径打开。

上一轮六个边界 FAIL 未在首轮已执行实例中复现，原因仍未闭合。下一步应按相同前序输入持续采集失败的逐操作区间，再决定产品缓存传播还是观测成本需要优化。保持默认参数和现有门禁；任何校验缓存或减少观测开销的改动均须维持挂载身份安全和原有一致性断言。

完整原始归档保留于私有 `/tmp`；仓库中的[首轮原始证据](40-operation-timing-20261105-reports/initial-evidence.tar.gz)和[补跑原始证据](40-operation-timing-20261105-reports/retry-evidence.tar.gz)剔除完整 flag 模板，仅保留所需 8 项运行参数。归档逐文件解压哈希已核对，[清单](40-operation-timing-20261105-reports/evidence-manifest.json)列出文件、哈希及省略项。
