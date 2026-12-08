# 两组、每组三例的并发试验

状态：2026-11-09 原始基线六轮未通过；完成计时和健康检查隔离修正后，独立对照六轮全部通过（36 PASS）。原始失败保留，详见下方最终处理记录。

目标环境沿用现有 40 Managed 集群：在 `10.220.32.40` 以 `dingofs` 用户运行，文件系统 `dingofs-main-auto`、MDS `10.220.32.42:26900`。四个客户端实例都运行于该节点，验证 Group 隔离与并发调度；不将结果解释为跨机器客户端验收。

| Group | 用例 |
|---|---|
| pilot-data | data.append_visibility、data.overwrite_visibility、data.truncate_visibility |
| pilot-metadata | meta.single_dir_create_visibility、meta.rename_visibility、meta.rename_recreate_old_visibility |

两个 Group 各有独立 writer/reader 槽位，串行与并行都固定相同的绑定，仅改变 `group_jobs`。组内 `jobs=1`；使用 `bounded-convergence`、10 秒窗口、seed=1。profile 沿用无数据缓存、不使用远程缓存组、关闭 writeback 的参数，不修改既有客户端。

四个拟用端口为 12231–12234，工作目录均位于 `/home/dingofs/dingofs-test/group-parallel-pilot/slot-{a,b}/{writer,reader}`。远端尚未验证端口空闲、二进制版本及文件系统可用性。正式 suites 未改动，此目录不计入正式回归覆盖。

## 执行

将本目录和本次构建的 dingofs-test 二进制复制到目标节点的独立目录，再以 dingofs 用户执行。不要覆盖共享客户端或已有测试程序。

```bash
python3 run.py --binary /absolute/path/to/dingofs-test \
  --output /home/dingofs/dingofs-test/group-parallel-pilot/acceptance-20261109
```

output 必须是新目录。需要 Python 3 和 `ss`，不需要第三方 Python 包。脚本会：

1. 创建六份配置，串行和并行各三轮，执行顺序为 1/2、2/1、1/2，降低固定先后顺序影响。
2. 每轮先校验配置、检查专用端口/挂载/进程，并执行 plan。
3. 记录整次 run 的墙钟耗时、原始标准输出、错误日志和完整报告。
4. 检查六例全 PASS、两个 Group Closed、实际槽位正确及峰值分别为 1/2；再次核查端口、挂载及客户端进程。
5. 任一检查失败即停止，不继续叠加执行，也不自动清理不明资源。
6. 全部成功后写 summary.json，比较两种模式墙钟耗时中位数和加速比。结果允许显示无收益，不设“必须更快”的伪通过条件。

报告的 `wall_duration` 是 Group 自身耗时，不能简单相加当作整次并行耗时；脚本用单调时钟测量整个 run。plan 不计入该时间。`peak_group_jobs=2` 证明调度期间有两个活动 Group，不表示每个文件操作都同时发生。

仅检查配置、完全不访问集群：

```bash
python3 run.py --binary /absolute/path/to/dingofs-test \
  --output /tmp/group-parallel-pilot-static --dry-run
```

## 初始准备记录（实测前）

- 本地构建成功；两个 Group 共六例、两个槽位共四个客户端。
- 六轮派生配置及原始配置均静态校验通过。
- 实际运行次数：0。没有部署远端二进制或启动测试客户端。
- 直接 SSH `dingofs@10.220.32.40` 认证失败；按已有环境记录使用 `sunjj` 访问时，沙箱返回 `socket: Operation not permitted`。需要在具备集群访问能力的执行环境运行上述命令后，才能填写成功率、耗时和加速比。

## 2026-11-09 实测记录

目标为 `dingofs@10.220.32.40`，通过 sunjj SSH + sudo 切换用户执行。原始 suite/environment 参数保持不变。测试程序从当前工作区构建（`-buildvcs=false`，当前工作区 Git 元数据不可用），SHA256 为 `9744a7ff5d8bab7c637e3d06108a9232ac80e80ba3c0ba80693e0f1f68b9e07a`。

| 轮次 | 串行耗时（秒） | 串行结果 | 并行耗时（秒） | 并行结果 |
|---|---:|---|---:|---|
| 1 | 172.38 | 3 PASS / 3 FAIL | 84.16 | 3 PASS / 3 FAIL |
| 2 | 221.94 | 3 PASS / 3 FAIL | 93.79 | 3 PASS / 3 FAIL |
| 3 | 175.17 | 6 INCONCLUSIVE | 88.80 | 3 PASS / 3 INCONCLUSIVE |

合计 15 PASS、12 FAIL、9 INCONCLUSIVE。前两轮两种模式的数据三例全部通过；元数据三例均失败：创建可见性未满足 10 秒收敛契约，两个 rename 场景旧路径仍可见。这与既有[元数据缓存调查](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/40-rename-vfs-cache-root-cause.md)的现象一致，但本次未执行隔离实验，不据此断言新的根因。

第三轮串行两个 Group 均 helper handshake 超时，数据组还报告客户端停止超时并进入 Quarantined；第三轮并行的数据组通过，元数据组 helper handshake 超时。准备超时的根因尚未查明。

六轮实际 Group 峰值分别符合串行 1、并行 2。前四轮两个 Group 均正常 Closed；第三轮不满足生命周期验收。六轮前后资源扫描均无专用端口、挂载和客户端进程残留；第三轮串行停止超时对应 PID 在后续复查时已不存在。

原脚本第一轮因断言失败停止。为完成指定的六轮采样，使用归档的临时续跑脚本保留用例失败并继续；生命周期异常仍触发停止，复核资源已释放后才启动最后一轮。未修改原 run.py，未覆盖或重跑失败轮次。

全部尝试的墙钟中位数为串行 175.17 秒、并行 88.80 秒，原始比值约 1.97。但第三轮未完整执行用例，**这些数字不能作为有效三轮性能验收或加速比结论**。

[本地汇总和完整证据](results-20261109/acceptance-20261109-1630/summary.json)包含各轮配置、plan、报告、事件及 stdout/stderr；远端原始目录为 `/home/dingofs/dingofs-test/group-parallel-pilot/acceptance-20261109-1630`。本地 summary 额外标注性能比较无效及用例总数，远端原始文件保留不变。

## 2026-11-09 后续诊断

- 当前从 40 节点访问 40/41/42 的 MDS 26900 TCP 端口均成功；不能以此排除历史瞬时网络问题。
- 使用独立 diagnosis-slots 和 12331–12334 端口完成两次数据组复测，均 3 PASS；第一次 GDB 抓栈超时，第二次主线程栈抓取成功但二进制无可解析符号，诊断耗时不作性能基准。
- 版本 f018b8dc2 的 StartProcessRuntime 在 Runtime 已启动与 ThreadPool 启动之间调用 BufferPool::InitOnAllShards。故此前长日志间隔定位到缓冲池初始化阶段；主线程 futex 等待与此相容。各 shard 的确切慢点尚未获得带符号栈，不将其归因于 MDS 或内存压力。
- 仅 reader dentry TTL=0 对照：两个 rename PASS；single_dir_create_visibility 仍 FAIL，final-converged=13.273577891s。原始基线保持不变。
- 创建用例在 writer 完成后执行完整 Stat+Read 校验，计入 final-converged。事件显示最后 rename 后两轮扫描：第一轮从 +0.013s 开始、耗时约 6.504s（991 次 stat、1982 次 read 协议请求）；第二轮从 +6.517s 开始、耗时约 6.757s（1000 次 stat、2000 次 read 请求）。两轮 helper 文件操作合计约 2.82s，其余包含校验/协议/调度等开销。这证明 13.27s 不能直接解释为文件系统目录可见性延迟；尚需将可见性观测与全量内容验证计时拆开后复验，不能据此修改断言使其直接通过。
- 对照 Group 正常 Closed，诊断结束端口、挂载、进程扫描均为空。

[诊断原始证据](results-20261109/diagnosis-20261109/)已归档。尚未得到稳定且三例均通过的元数据配置，因此未启动新的六轮性能验收。

## 2026-11-09 最终处理与复验

代码修正：

1. `single_dir_create_visibility` 分离目录首次收敛/200ms 稳定性检查与后续完整内容校验。目录仍要求 10 秒内首次匹配，之后重新 Stat/Read 全部文件，受用例总超时约束。补齐 writer 中途完成、迟到目录、最终校验超时、完成边界重复项的回归测试；原有内容退化测试仍通过。用例 YAML 的 version 是格式版本，保持 1；更新描述后的定义 SHA256 区分新旧语义。
2. 健康检查命名空间原为 `.dingofs-test/<RunID>/health-reader`，不同 Group 使用同一 RunID 时会竞争相同目录。首次对照第二轮并行中实际出现 MDS MkDir EEXISTED、helper EOF/exit 2。改为 `health-<SessionID>-<role>`，真实 POSIX 独占目录回归测试在修正前稳定失败、修正后通过；远端 Managed 路径复用同一实现。

启动诊断：版本对应源码和运行采样把长等待定位到缓冲池初始化。采到 13 个 `io_uring_register` 等待样本，覆盖两个客户端的 9 个线程，内核路径为 `io_sqe_buffer_register -> pin_user_pages_fast -> __gup_longterm_locked`。这支持缓冲区注册固定内存页阶段耗时，不能由此进一步断言 NUMA、内存碎片或内核缺陷。详见[采样摘要](results-20261109/timing-fixed-20261109/diagnosis-summary.json)。

独立对照仅使用试验目录：reader dentry TTL=0、每 shard buffer_pool_mb=32；仍保持 10 秒一致性窗口与 60 秒 health_timeout。未修改共享客户端、MDS 或原始基线文件。32 MiB 是试验缓解措施，不表示客户端默认配置的启动问题已修复。

| 轮次 | 串行耗时（秒） | 并行耗时（秒） | 用例结果 |
|---|---:|---:|---|
| 1 | 114.36 | 78.36 | 两种模式各 6 PASS |
| 2 | 129.19 | 81.69 | 两种模式各 6 PASS |
| 3 | 97.27 | 80.97 | 两种模式各 6 PASS |

六轮全部退出码 0，36 次用例全部 PASS。两个 Group 槽位绑定正确，峰值为串行 1、并行 2，所有 Group Closed，无运行/清理错误；每轮资源检查无残留。24 次客户端启动耗时 0.238–18.212 秒，未出现 60 秒启动超时。串行中位数 114.36 秒，并行中位数 80.97 秒，本次对照加速比 1.412，耗时降低 29.19%。这些数字仅适用于此独立对照配置及当前工作负载，不外推到原始默认缓存基线。

完整 Go 测试 `go test ./... -count=1` 通过，[测试日志](results-20261109/fix-validation/go-test-all.log)已归档；计时与健康检查修正经独立审查，无剩余阻塞项。当前工作区无可用 Git 元数据，未创建提交。

证据：

- [最终六轮汇总](results-20261109/control-six-isolated-results-20261109/summary.json)
- [启动及收敛补充证据](results-20261109/control-six-isolated-results-20261109/validation-details.json)
- [中途发现健康检查冲突的对照记录](results-20261109/control-six-results-20261109/runs.json)
- 最终二进制 SHA256：`668586710f7a131d56bda987bc5ce9b03e3af8fcbdc2fe53686c16d715c460b9`。
- 远端最终输出：`/home/dingofs/dingofs-test/group-parallel-pilot/control-six-isolated-results-20261109`。
