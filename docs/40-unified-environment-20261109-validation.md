# 40-dingofs 统一环境流程现场验收（2026-11-09）

目标环境为 dingofs 用户管理的 `v5.1`，MDS 为 10.220.32.40/41/42:26900，文件系统 `dingofs-main-auto`，缓存组 `client-gn-auto`。只处理明确清单中的 3 个 MDS、3 个缓存和节点 42 的已有客户端；节点 40 的独立客户端程序供动态挂载使用。未创建、销毁或回收集群。

## 验证结果

| 路径 | 结果 | 证据 |
|---|---|---|
| 不升级，远端已有挂载 | fs.smoke、data.overwrite 通过 | [报告](40-unified-environment-20261109-reports/baseline-attached.json) |
| 不升级，本机动态挂载 | fs.smoke、data.overwrite 通过 | [报告](40-unified-environment-20261109-reports/baseline-managed.json) |
| plan --upgrade | 8 个组件探测健康，4 项用例标记 PENDING_UPGRADE；未升级 | 远端适配器 journal |
| 联合升级到 fe4384a | MDS 启动失败；缓存、已有客户端未继续升级，测试未执行 | [失败报告](40-unified-environment-20261109-reports/upgrade-failed.json) |
| 按用户选择恢复 f018b8d | 三个 MDS 恢复，已有挂载/动态挂载共 4 项基础用例通过 | [恢复后报告](40-unified-environment-20261109-reports/recovery-baseline.json) |

“最新”按现有 main 分支解析为 `fe4384a`，三个节点预拉取同一镜像，客户端和缓存程序 `--version` 输出 `main-fe4384a0b [local]`。精确版本写入清单，执行阶段不再解析 latest。Docker Hub 查询时间为本次验收，标签地址为 `https://hub.docker.com/v2/repositories/dingodatabase/dingofs/tags/?page_size=30&ordering=last_updated`；其他分支的 v5.2 标签未用于本次 main 升级。

## 升级故障与隔离

第一次执行因非交互 config commit 返回非零，运行组件未改变。补齐 `-f`，并针对已部署集群使用 `cluster upgrade --role mds --local -f`；新增回归测试。见[第一次失败报告](40-unified-environment-20261109-reports/adapter-first-failure.json)。

第二次执行将三个 MDS 镜像换成 fe4384a，但部署工具返回 `410015: container is abnormal`。独立探测记录三个 MDS 的新容器身份与新版本，同时明确 healthy=false，26900 连接被拒绝。容器重启计数持续增长，不能用短暂的 running 状态判定成功。

镜像启动入口为 `/dingofs/scripts/clean_start.sh`。现场持久化 `log/pid` 内容为 `2`，新容器 PID 1 为 podman-init，PID 2 为 clean_start.sh。入口调用 stop.sh，后者读取旧 PID 文件并执行 kill 2，终止启动脚本，产生循环重启。日志同时有 `FLAGS_role: readonly variable`，但未出现新 MDS 正常启动记录。原文件系统和缓存数据未清理。

框架正确停止后续步骤，缓存和已有客户端保持 f018b8d；报告保留 before/after 和错误，四项用例均为 INCONCLUSIVE，而非断言失败或通过。用户随后明确选择恢复原版本 f018b8d，恢复是此次人工决定，不是框架自动回滚策略。

恢复旧镜像后，陈旧 PID 标记仍导致相同启动故障，因此不能将故障简单归因为 fe4384a 程序缺陷。按恢复授权校验三个目标容器的旧镜像和日志挂载路径，停止异常容器，将仅含 `2` 的 pid 文件重命名备份，再启动。40/41/42 的备份后缀分别为 `1794208144299878027`、`1794208177487645432`、`1794208143040478988`，均保存在对应日志目录的 `pid.stale-before-recovery-*`。服务启动后，原缓存和客户端保持原进程身份，已有挂载与动态挂载用例全部通过。

这次手工恢复逻辑没有偷偷加入通用升级流程。再次验收升级前，应补充启动残留检查与单节点升级健康关卡，避免原生全量 MDS 升级同时触发相同故障。

最终连续 35 秒观测三个 MDS：镜像均为 f018b8d，26900 均可连接，容器身份和启动时间不变，RestartCount 均保持 0。缓存组 3 个原成员均为 online（state=1）、weight=100，成员 UUID 不变。见[恢复健康证据](40-unified-environment-20261109-reports/recovery-health.json)。新客户端/缓存程序仍只保存在 acceptance 的独立 artifacts 目录中，恢复后的动态挂载使用原 main 程序。

## 实现及测试

- 新增命令适配器与节点工具，支持完整清单比对、逐项真实探测、串行升级、失败停止、flock 和落盘 journal。
- 节点重启按程序、配置、MDS/缓存组或挂载范围匹配进程；使用 pidfd 发送信号，拒绝模糊匹配和命令行覆盖，不使用全局 pkill 或懒卸载。
- Go 取消适配器时先发送 SIGTERM，留出清理命令进程组的时间，然后清理残留进程组。
- Python 适配器和节点工具 22 项测试通过；Go config、preparation、runner 测试与命令构建通过，相关 go vet 通过。
- 两项本地沙箱禁止 TCP 监听的既有 POSIX API 测试，在节点 40 实际执行通过。

已有挂载最初因测试目录权限失败，随后只创建 dingofs 用户拥有的独立测试子目录，再次运行通过；未改变挂载根目录权限。

## 证据与边界

远端工作目录：`/home/dingofs/dingofs-test/acceptance-20261109`。其中 inventory.json、upgrade-env.yaml 保存精确清单；upgrade-journal.jsonl 保存命令和探测；results 保存报告。拓扑和启动脚本修改前保留备份。清单和日志按现场权限保存，包含路径和诊断，不能视为可公开的通用配置。

本次未完成新版本联合升级成功路径，不能宣称 fe4384a 下的缓存重启、客户端重挂或升级后测试已通过。也未验收升级期间持续读写、混合版本兼容性或自动回滚。框架不应绕过失败的 MDS 继续升级其他组件。
