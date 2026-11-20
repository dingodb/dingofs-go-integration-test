# 40 集群 Managed Profile 验收

日期：2026-09-23。执行主机为 `10.220.32.40`，用户为 `dingofs`。当时的 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml) 只有两个本地读取组，指定 `dingofs-main-auto` 文件系统、`10.220.32.42:26900` MDS、`v1/dingo-client` 二进制及独立的 `work_root` 和报告目录；远程缓存组后来才合并入该文件。运行的是 `dingofs-test run --config`；未运行 `TestExplicitEnvironment` 测试入口。

## 预检与修正

最初 YAML 指向 `10.220.32.40:26900`，该端口没有监听，首次真实运行的四个实例均为 `INCONCLUSIVE`，客户端日志显示 MDS 地址校验失败。40 节点可以连通 42 节点的 `26900`，42 节点只读查询确认目标文件系统存在，因此将单个 MDS 地址改为 `10.220.32.42:26900`。此配置只验证一个端点，不验证 MDS 高可用。

第二次真实运行越过 MDS 校验并挂载，但健康 helper 的单次请求在 2 秒内超时，清理又在 2 秒内把客户端正常退出误判为残留。客户端日志显示挂载启动约 8.34 秒、正常停止约 2.72 秒。检查报告记录的 PID 和挂载路径后，两者均已消失。框架随后把健康请求上限调至 15 秒、正常退出等待调至 10 秒、组清理上限调至 15 秒；较慢正常退出的回归测试经历失败到通过，全量测试、竞态测试和 `go vet` 通过。

## 真实运行结果

重新构建的 helper SHA-256 为 `441b735751f16cc05b9c64d430d8d27e85fdc894b11a5abe2c14a1374a59008b`，40 节点副本校验和一致。`plan` 将两个组、四个场景全部列为 `READY`。实际运行报告位于 40 节点：

`/home/dingofs/dingofs-test/results/dff09aa8945cf93848a7ac87982e310d/report.json`，工作区副本：[JSON 报告](40-managed-profile-report.json)。

| 配置组 | fs.smoke | data.overwrite | 资源状态 |
| --- | --- | --- | --- |
| `local-read-off` | PASS | PASS | Closed |
| `local-read-on` | PASS | PASS | Closed |

四个实例的 64 KiB 写入、长度、内容和删除检查全部通过；覆盖写实例的第二版内容检查也通过。报告的 `Errors`、`CleanupErrors` 均为空。两组各 Prepare/Close 一次，资源日志均记录了 `started`、`ready`、`stopped` 和真实 MountID。报告记录的 PID `2620789`、`2621459` 已消失，测试工作目录下没有剩余挂载。

渲染参数与客户端启动日志的实际参数一致：两个 Profile 均为 `cache_store=disk`、`enable_stage=false`、空 `cache_group`、`vfs_data_writeback=false`；`local-read-off` 的 `enable_cache=false`，`local-read-on` 的 `enable_cache=true`。两组均使用 YAML 指定的 `v1/dingo-client`，未复用已有生产挂载。

本次结果证明这些本机单客户端场景和 Managed 生命周期在该环境、该客户端版本下通过；不覆盖跨客户端一致性、分布式缓存命中、故障恢复或 MDS 高可用。`plan` 只验证静态前提，不能代替实际挂载。工作目录中的配置、日志和缓存文件按框架设计保留，后续可按资源日志确认后管理保留期。

## 生命周期 YAML 验收

2026-09-23 将健康检查、普通卸载、客户端停止和组清理时限写入当前的 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml)。协议 3 helper SHA-256 为 `258c44cb9a345eb42a5bc1ede37d7f32f3e0baeb2ac92a607bfa8bd556074d67`，40 节点副本一致。`plan` 的四个场景均为 `READY`。真实运行 [JSON 报告](40-managed-lifecycle-config-report.json) 位于 40 节点 `/home/dingofs/dingofs-test/results/7d33b07933c76c3250c2f968da68aa19/report.json`：四个场景全部 `PASS`，两组 `Closed`，无错误或清理错误。报告中的两个组均记录 `health=15s unmount=2s stop=10s cleanup=15s`；资源日志显示每组 `started`、`ready`、`stopped`。记录的 PID `2775970`、`2776314` 已退出，测试工作目录下没有挂载残留。本轮只验证 YAML 显式设置现有默认值；自定义较短停止时限由子进程回归测试验证。

协议 4 helper SHA-256 为 `8a539cc33eaa8cdf30e84f656a574abc36fbd587386ca6ece9cee230d00ee91e`，40 节点副本一致。原 Managed YAML 的 `plan` 仍将四个场景列为 `READY`；一轮真实运行 [JSON 报告](40-managed-host-identity-report.json) 位于 40 节点 `/home/dingofs/dingofs-test/results/8d440d87d0d6c07dabdc64d4709aeb01/report.json`：四项 `PASS`，两组 `Closed`，无错误或清理错误。资源日志记录的 PID `2821117`、`2821641` 已退出，测试工作目录下没有挂载残留。此轮验证协议升级没有影响 Managed YAML 的执行结果。

协议 5 helper SHA-256 为 `8aab2002ad625322edada93ebfd9f8054f88b839407538041f67264740c27c1e`，40 节点副本一致。`plan` 仍将四个场景列为 `READY`；真实运行 [JSON 报告](40-managed-prepared-identity-report.json) 位于 40 节点 `/home/dingofs/dingofs-test/results/1fc151f8db752f8fa55d120edd8364bb/report.json`：四项 `PASS`，两组 `Closed`，无执行或清理错误。此轮验证身份校验协议升级没有影响 Managed YAML 的执行结果。
