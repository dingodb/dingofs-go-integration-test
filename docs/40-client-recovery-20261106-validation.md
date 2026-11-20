# 客户端重挂载与进程崩溃恢复验证（2026-11-06）

已完成40集群四种缓存配置的恢复验证。**正常重挂载合计8 PASS、1 INCONCLUSIVE；正式SIGKILL矩阵中4个fsync已确认样本恢复PASS，8个未声明持久性保证的样本完成诊断观察。** 无文件系统恢复断言FAIL。先期另有1个控制器ERROR，原记录保留，其数据已通过独立后续补验。测试未修改应用/产品代码或共享部署。

## 结果范围

| 模式 | 现有正常重挂载用例 | 补充正常元数据探针 | fsync+close后SIGKILL | 仅close后SIGKILL（诊断） | FD未关闭后SIGKILL（诊断） |
|---|---|---|---|---|---|
| 无数据缓存 | PASS | PASS | PASS | 完整16MiB | 空文件 |
| 本地读缓存 | PASS | PASS | PASS | 完整16MiB | 空文件 |
| 共享远程缓存 | PASS | PASS | PASS | 完整16MiB | 空文件 |
| writeback配置 | stage重启INCONCLUSIVE；排空后新缓存PASS | PASS | PASS | 完整16MiB | 空文件 |

现有CLI五个实例执行 `data.remount_persistence`，writeback则分别执行 `data.writeback_restart_recovery` 和 `data.writeback_remote_persistence`。stage重启用例因故障前指标为0而INCONCLUSIVE，不能将内容正确替代待上传块恢复覆盖；原报告 `suite_complete=false` 和非通过退出码保留。

补充的四个正常探针使用16MiB独立生成数据，严格核对内容摘要、长度、EOF、文件大小及mtime；禁止正常停止升级为SIGKILL，TERM超时即ERROR。它们补上原CLI正常场景主要核对内容/长度的覆盖差异。

正式崩溃矩阵每模式三样本，共12：

- **fsync+close已成功**：严格要求恢复后独立reader首次读取的16MiB摘要、长度、EOF和元数据与原始oracle/故障前mtime相符，并继续至少200ms稳定采样。
- **仅close**：记录恢复结果，不把close当作fsync持久性保证。本轮四例内容均完整。
- **open-unsynced**：所有write帧已应答，但FD尚未fsync或关闭。本轮四例均恢复为空文件；这是未完成发布的诊断结果，不按已确认持久化数据丢失判FAIL。未模拟写请求仍在进行或应答丢失的现场故障。

八个诊断样本的状态为 `OBSERVED`，不并入持久性PASS。正常探针与正式故障中的八个严格样本，恢复就绪后的首次完整观测最大 **317.242089ms**，最短稳定确认间隔 **293.222627ms**。这些数字不包括客户端启动及stage等待时间；保留10秒首次观测门禁，writeback重放单独使用2分钟有界预算。

## 崩溃边界及缓存证据

所有权 `.owner` 在payload之前写入并fsync关闭，避免在payload之后写标记时额外强化发布状态。各样本使用独立命名空间和确定性SHAKE-256数据；预期摘要不从目标文件反推。

故障只作用于专用writer：绑定任务目录、role、PID、boot/start token、exe及精确挂载记录，取得pidfd后复核再发SIGKILL。确认客户端已退出后才终止持有FD的helper，不在SIGKILL之前发送隐式close/fsync。丢失helper响应只记录Unknown，不重放变更。reader在恢复后使用新挂载和新缓存，writer保留原cache路径及设备/inode身份。

本轮writeback三个崩溃样本均在退出后留下 **1个4MiB合法stage块文件**，有路径、大小及摘要快照；重启writer后日志均确认加载1个stage块，随后连续两次stage指标与实际stage文件数为0，独立reader取得对应结果。临时`.tmp`和目录元文件不计为stage块。

该证据确认了残留stage的加载/重放路径。它**不能证明崩溃时远端对象一定尚不存在**：未对S3对象做缺失核验，已上传但尚未清理的stage也可能被再次加载。fsync样本的信号前stage指标为0、退出后有残留文件；采样时间不同，不把两者强行解释为同一瞬时状态。仅close及未关闭样本的信号前指标为1。

严格样本清理以独立oracle和原所有权标记为依据；诊断样本仅可使用观测摘要证明清理对象身份，不能据此改写预期或提升为PASS。所有探针均完成验证后的实例数据回收（payload、marker和实例目录）；空run目录可能按框架设计保留，日志和本地缓存证据保留。

## 先期ERROR及补验

首次无缓存fsync样本已成功发送SIGKILL，但控制器误要求重挂载ID必须不同，Linux回收ID 498后触发断言。实际新进程身份与挂载路径均已替换，资源清理完成。原 `ERROR` 和原始脚本保留。

修正验证为：旧挂载确认消失、新进程身份、新挂载路径、相同预期文件系统；不要求挂载ID永不复用。新增回归覆盖ID回收。随后使用原始oracle/token、原writer缓存及新reader对该样本补验PASS，并清理其数据；这是独立后续恢复验证，没有改写首次ERROR，也没有再次SIGKILL该样本。

后续正式12样本使用新的 `r2-` 目录和命名空间。**明确的故障注入共13次**（先期1次、正式12次）；补验与四个正常元数据探针不执行客户端SIGKILL。

## 版本、安全及验证

- 产品候选SHA256：`d7cd21cf7979ec726e2de1c618a26d228424dd71b57765a59bff406abf15b201`。
- CLI/helper SHA256：`0beafee545bb06ba5bb91873f82b6753ff6e91a4448bda4b1598983aac24e983`，协议17/r15，与前轮一致。
- 专用根目录：`/home/dingofs/dingofs-test/recovery-20261106-8jigibpu`；本地完整私有证据：`/tmp/go-auto-recovery-20261106-8jigibpu`。
- 70个被记录的专用客户端身份均已退出；最终测试进程/helper、挂载、端口为空。原3个挂载和共享客户端哈希与运行前一致。没有停止MDS、共享缓存或其他用户挂载，没有清除旧故障缓存。
- 准备配置经项目 `config.LoadSelectedFile` 校验；五个CLI实例均READY。真实helper测试覆盖持有FD、marker顺序、close-only帧边界；另有进程身份/作用域拒绝、响应丢失不重试、pidfd清理、禁止正常停止升级及stage文件过滤测试。
- 默认conda Python缺少pidfd绑定；本地和现场固定使用已验证支持pidfd的 `/usr/bin/python3`。未提供不安全的PID信号回退。独立审查指出的cleanup PID复用、正常停止可能升级KILL均已修正并回归。
- 应用原28个源码文件、产品目录17个既有用户修改文件哈希保持；本轮没有修改产品或Go应用代码，也没有重跑无关全套测试。

## 归档与限制

[结果汇总](40-client-recovery-20261106-reports/analysis-summary.json)、[分阶段CSV](40-client-recovery-20261106-reports/results.csv)、[诊断观察](40-client-recovery-20261106-reports/diagnostic-observations.json)、[stage加载证据](40-client-recovery-20261106-reports/stage-replay-analysis.json)、[先期补验](40-client-recovery-20261106-reports/initial-followup.json)、[最终审计](40-client-recovery-20261106-reports/final-audit.json)。

四份阶段归档及逐模式CLI报告、JUnit、脚本、回归日志见[证据目录](40-client-recovery-20261106-reports/)，[清单](40-client-recovery-20261106-reports/evidence-manifest.json)包含归档与逐文件哈希。归档在遍历前排除work/mount/cache数据树；完整flags模板和私有所有权token未纳入仓库，实际启动flags仅保留所需字段。

结论限于40节点、每模式有限样本、客户端进程故障和保留本地writer缓存的恢复。未验证断电、节点/磁盘丢失、MDS/S3故障或远端对象在cut时确认缺失的恢复；不能推断未fsync数据总会恢复或任意并发历史均正确。此前六个元数据边界FAIL按用户要求暂不复现，本轮未关闭。
