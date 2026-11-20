# writer 故障恢复期间持续读取：准备与执行状态（2026-11-06）

**脚本与本地验证已完成，现场验证尚未执行。** 当前会话的沙箱拒绝创建 SSH socket，返回 `socket: Operation not permitted`（退出码255，两次尝试）。连接尚未建立，不能由此判断 MDS 或集群是否在线。

本阶段已发出远端准备命令，但未取得其完成证据；远端目录、候选二进制和 `baseline.json` 是否创建成功均待核实。本阶段未发出 `continuous.py` 现场运行命令，现场用例计数为0，未声称完成远端资源审计。前一阶段的恢复结果不能替代本阶段证据。

## 已完成的工作

使用一个独立 reader 挂载和一个持续存活的 helper，在 writer 进程 SIGKILL、退出确认、复用原缓存重启期间反复读取已 fsync+close 的不可变16MiB文件。每轮先重新打开并读取摘要，再检查元数据及 EOF；预期摘要从确定性输入独立生成。四种配置按无缓存、本地读缓存、共享远程缓存、writeback顺序执行。

分类区分成功返回错误内容与 I/O errno，并保留瞬时错误，禁止后续正确结果覆盖先前的完整性失败。reader/helper身份必须贯穿观察窗口保持一致。恢复就绪后的首次观测按请求开始时间选取，跨越就绪点的在途请求不充当首次就绪后读取。

阶段覆盖门禁要求：故障前至少3轮正确且跨度至少200ms；确认writer退出后、重启开始前至少3轮；重启窗口至少1轮重叠；就绪后至少3轮且跨度至少2秒。缺少覆盖不能记PASS，传输断档或reader替换记ERROR。故障期间的errno单独报告；就绪后读取错误仍导致失败。

预审发现的三项问题均已处理：stage指标读取放入有界子进程；采样线程退出未经确认时保留reader资源；较早错误摘要不会被较晚的元数据传输失败掩盖。预审复核无阻断问题，现场证据复审尚未进行。

本轮重新运行 `/usr/bin/python3 -m unittest -v test_classify test_sampler test_readiness`，**12/12通过**，见[完整日志](40-continuous-reader-recovery-20261106-reports/unit-final.log)。包含真实Go helper在本地文件系统上的反复打开、摘要、元数据、EOF检查；其余覆盖错误分类、阶段交叉、单线程Peer使用、清理保护及探测超时。这些检查不构成分布式文件系统故障覆盖。

## 证据与版本

- [执行状态](40-continuous-reader-recovery-20261106-reports/execution-status.json)、[归档文件摘要](40-continuous-reader-recovery-20261106-reports/evidence-sha256.json)。
- [控制器及测试脚本](40-continuous-reader-recovery-20261106-reports/scripts/continuous.py)、[版本与配置清单](40-continuous-reader-recovery-20261106-reports/scripts/manifest.json)。归档不含二进制、私有所有权token或文件内容。
- 产品候选SHA256：`d7cd21cf7979ec726e2de1c618a26d228424dd71b57765a59bff406abf15b201`。
- CLI/helper SHA256：`0beafee545bb06ba5bb91873f82b6753ff6e91a4448bda4b1598983aac24e983`，协议17/r15。
- 本地执行包：`/tmp/go-auto-continuous-recovery-20261106-e62pdoop/package.tar.gz`；SHA256：`fa0aa7634cb05aa76172e6f87ce7efc5b1ce2be3b7ebfec27aaf90f5ceaa9fc7`。
- 真实helper单测依赖本地 `/tmp/go-auto-recovery-20261106-8jigibpu/fixture-helper.test`；归档的脚本目录不是自包含可执行包。恢复现场须使用完整执行包及清单固定的二进制。

## 恢复执行位置

网络可用后先读取远端准备状态，禁止盲目重跑 `setup.py`（候选文件和基线创建均有不可覆盖保护）：

```bash
ssh -o BatchMode=yes -o ConnectTimeout=8 sunjj@10.220.32.40 \
  'sudo -n -u dingofs /usr/bin/python3 /home/dingofs/dingofs-test/continuous-recovery-20261106-e62pdoop/node.py audit'
```

核实 `baseline.json`、固定二进制和脚本摘要，确认没有已有 `sequence.json`/故障结果、任务进程、挂载或端口占用。基线未完成则先检查已创建内容并完成准备，保留所有失败记录；不得覆盖基线或已有用例结果。基线完整且资源清空后再运行：

```bash
ssh -o BatchMode=yes -o ConnectTimeout=8 sunjj@10.220.32.40 \
  'sudo -n -u dingofs /usr/bin/python3 /home/dingofs/dingofs-test/continuous-recovery-20261106-e62pdoop/continuous.py'
```

控制器先执行无缓存模式，仅在资源清理确认后进入后续模式。结束后收集每轮结果与协议事件，核对reader连续性、首次就绪后请求、阶段覆盖和I/O错误；对比原有挂载、共享客户端摘要并完成最终资源审计。使用 `collect.py final` 导出脱敏证据，保留ERROR/INCONCLUSIVE原记录，随后进行独立证据复审。

本阶段边界是单一已发布版本、同主机独立挂载、仅writer故障。即使未来四例通过，也不能据此推断并发多版本原子性、MDS/共享缓存故障可用性或整个时段没有停顿；预热reader可能命中缓存。前轮保留的六个边界FAIL仍未关闭。
