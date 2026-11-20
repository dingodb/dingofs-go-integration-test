# 元数据10秒边界重复与并行验证（2026-11-05）

**本轮48例实际执行结果为42 PASS / 6 FAIL，10秒观测契约仍未稳定达标。** 串行也出现失败，不能将问题简单归因于并发。6例都只触发首次完整正确观测超时（10.006663001–10.088433689秒）；末轮记录的路径、属性、目录与内容检查正确，没有记录到未知内容或传输错误。超时失败仍保留，没有放宽窗口或改TTL。

这些数据补充上一轮[29例通过报告](40-cache-budget-20261105-validation.md)，不改写历史结果，也不将单轮通过视为稳定性保证。

## 范围与结果

复用候选SHA256 `d7cd21cf7979ec726e2de1c618a26d228424dd71b57765a59bff406abf15b201`，测试器SHA256 `a9e95093432a06ea5fc491205930f5f3c9e598744e3045bfcd04092d72d5af70`；本轮没有修改产品或框架源码，没有重新构建客户端。

| 环境 | 轮数 / seed | 结果 | 组状态 | 运行/清理错误 |
| --- | --- | --- | --- | --- |
| 串行 | 4 / 11 | 20 PASS / 4 FAIL | 4 Closed | 0 / 0 |
| 并行A | 2 / 23 | 10 PASS / 2 FAIL | 2 Closed | 0 / 0 |
| 并行B | 2 / 37 | 12 PASS | 2 Closed | 0 / 0 |
| 合计 | 8组、48实例 | 42 PASS / 6 FAIL | 8 Closed | 0 / 0 |

RunID分别为 `223c2ef94c4860ebe269858943a65329`、`9fbc394e9183909a8f8e709a057b997d`、`082be4d4472d9d21b2befcaea7b0c8e0`。三个suite全部预检READY，每个实例实际启动并产生终态；失败用例在断言处返回，不继续后续阶段。串行/A的 `suite_complete=false` 来自框架将该字段与全部通过绑定，不表示缺少用例。48个InstanceID均唯一。

每组使用原有六项元数据用例和两个专用客户端。jobs/group_jobs均1，元数据Unknown策略继续组内独占；并发由两个隔离CLI提供，峰值4客户端。三个环境目录、16个端口、进程身份和测试命名空间分离。没有修改共享MDS、网络规则、缓存组或共享客户端。

16个客户端端口的8项实际flag均已逐项核对：inode/dentry TTL10秒、FUSE attr/entry1秒、readdir/keep_cache/auto_inval_data=true、direct_io=false。数据Profile仍为cache-mode-no-cache，与前轮元数据实验相同。

## 六个失败及观测边界

| 环境/轮次 | 用例 | 失败阶段首次完整正确观测 |
| --- | --- | ---: |
| serial-r2 | rename_visibility | 10.006663001s |
| serial-r2 | directory_tree_rename_visibility | 10.076177150s |
| serial-r3 | directory_tree_rename_visibility | 10.074786639s |
| serial-r4 | directory_tree_rename_visibility | 10.088433689s |
| parallel-a-r1 | directory_tree_rename_visibility | 10.009877270s |
| parallel-a-r2 | directory_tree_rename_visibility | 10.031371655s |

每例只有 `reader-rename-converged` 或 `rename/converged` 失败，其余已经记录的检查均通过。5例为目录树rename，1例为普通rename；首次正确观测已经超时，所以失败阶段没有进入后续200ms稳定性确认，不能把它们称为已稳定收敛。

相邻“末个有不匹配的整轮”和“首个完整正确的整轮”的完成时间间隔为116.7–199.2ms。目录树一轮串行执行多次stat/read/readdir，再加最多100ms轮询间隔；这些整轮完成时间不是底层真实状态变化时刻的上下界。某个旧状态可能在轮次更早时已读出，后续操作完成前状态就已变化。

已取回16份专用客户端access日志，并按父inode与old/old-tree名称匹配六例：[边界摘录](40-metadata-boundary-20261105-reports/access-boundary-excerpts.log)。3例的首个旧名NotExist回复距writer回调日志分别为9.994s、9.864s、9.982s，而完整观测更晚才完成；另外3例为10.027s、10.053s、10.004s。access日志只有毫秒精度，writer日志在FUSE回复与测试器 `mutationDone` 之前，不能直接把这些差值当作测试阶段耗时。本次按父inode和旧根名匹配的摘录，没有直接证明实际10秒边界后旧根名仍成功；内核缓存命中未必进入这些访问日志。这也不能反向证明所有路径都在10秒前已正确。

当前能确定的是：**端到端首次完整正确观测超过契约；现有证据不足把6例全部归为产品持续旧数据，或全部归为测试误报。** 保留FAIL是合理的。需要补充每个操作的起止时间后，才能分离缓存失效、FUSE/IPC、轮询和整轮检查耗时。

## 并行与资源隔离证据

不仅检查了CLI启动重叠。使用资源Ready/Stopped事件和同一组公共queuedAt下的queue_duration/run_duration，计算用例实际执行生命周期内的保守保证区间。两环境得到15对正重叠，最大重叠下界 **17.818780546秒**。

推导假设同主机墙钟无跳变、每组无重启且Jobs=PeakJobs=1；这证明的是用例生命周期重叠，不证明底层syscall同时执行，更不等于同文件rename原子性测试。资源事件、公式计算结果和输入全部归档。时钟边界不一致或缺少Ready/Stop会明确标记证据不足，不用零值伪装为没有并发。

8组均正常Closed，16个被跟踪客户端身份全部退出；三个作用域的进程/helper、挂载、监听端口与活跃身份为空。最终三个既有DingoFS挂载与预检记录逐项相同。共享客户端SHA256仍为 `eae964d831cca2aa75edbf3a894e33c8895dcd1e831eb9fdfa8f7c2fa1c8dab2`；三份专用候选均为d7cd21cf。用户原有17个修改文件和前轮产品补丁源哈希均未变。

## 分析器修正及后续

独立审查发现准备失败用例的Checks:null会使汇总器崩溃。本轮仅修正取证分析脚本：空Checks/observations保留为执行异常，ERROR不会因同时存在时长断言而被归为仅时长失败，缺失时序显式记录。48个INCONCLUSIVE空检查及ERROR混合时长失败的合成fixture分别完成RED→GREEN；这些合成数据不计入48个现场实例。分析器只读原始报告，不影响用例判定或客户端缓存。

下一步优先在helper事件中增加path、请求/操作起止时间及phase/attempt关联，保持10秒阈值和默认缓存不变，复现这六个边界场景，核对最后一次旧状态的实际完成时间。当前executor.Event只记录Seq/Op/Result/Unknown/Error，不能从既有事件精确还原单操作延迟。取得这些证据后再决定是否需要产品语义修补。

本轮约15分钟的有限重复和健康环境并行，不等同于跨节点、网络故障注入、持续负载长稳或硬时限保证。未精确控制writer提交的秒内相位。

逐例结果见[48行CSV](40-metadata-boundary-20261105-results.csv)，原始报告、JUnit、参数、资源事件、操作事件、分析脚本和审计见[证据目录](40-metadata-boundary-20261105-reports/)。本地完整证据为 `/tmp/dingofs-boundary-20261105-gez7hicz`，远端专用目录为 `/home/dingofs/dingofs-test/dingofs-boundary-20261105-gez7hicz`。完整flags模板未纳入报告，只保留选定参数。

后续已实现逐操作时序取证，首轮 42 PASS / 6 INCONCLUSIVE，独立补跑 12 PASS。此前六个边界 FAIL 尚未关闭，详见[操作时序与重放报告](40-operation-timing-20261105-validation.md)。
