# 元数据 L6 专项执行与验收

2026-12-31 [专项评审](final-review-20261231.md)补强旧路径检查及清理保护后，再次通过 Runner 离线验证。[规模清单](../../../configs/specials/scale/suites/metadata-all.yaml) 37 项和[长稳清单](../../../configs/specials/stability/suites/metadata-all.yaml) 4 项均返回 `OFFLINE_OK`，48 个临时目录均确认清理。**真实分布式验收待执行**。结果单列，不计入常规 P0。

## 从仓库根目录离线复现

Linux 环境需要 Go 1.24、可读的 /proc 和支持 user xattr 的本地 /tmp。以下命令不指定挂载，不访问集群。输出文件必须是新文件。

```bash
work=$(mktemp -d)
go build -buildvcs=false -o "$work/runner" ./cmd/dingofs-test-runner
"$work/runner" scale plan --suite configs/specials/scale/suites/metadata-all.yaml
"$work/runner" scale run --offline --suite configs/specials/scale/suites/metadata-all.yaml --output "$work/scale.jsonl"
"$work/runner" scale run --offline --suite configs/specials/stability/suites/metadata-all.yaml --output "$work/stability.jsonl"
"$work/runner" scale run --offline --case scale.metadata.hot_mixed_1m
go test -race -buildvcs=false -count=2 ./internal/metascale ./tests
```

[专项命令](../../../internal/cli/scale_linux.go)沿用现有 Suite 的选取顺序。计划读取编译时内嵌的定义，修改用例 YAML 后需重建 Runner。[参数检查](../../../internal/metascale/plan.go)和[执行代码](../../../internal/metascale/exercise_linux.go)由离线及正式路径共用。步骤说明仍需人工对照，普通回归不会自动选取这些专项。

| 范围 | 离线执行 | 专用卷执行 |
|---|---|---|
| 分页与计数边界 2 项 | 真实创建 256、257、258、513、514、515 项。计数边界三次各缩至 520 项。另由 [Go 测试](../../../tests/metadata_l6_linux_test.go)输入 65,535 至 65,537 个合成名称检查漏项 | 按全部九个原值建目录，分页至 EOF，重开核对并检查缺失编号 |
| 1 万和 10 万各 13 项，100 万 9 项 | 每项 520 个文件，每页最多 257 项，包含树移动、递归删除、扫描期间变更和热点竞争 | 按 YAML 数量执行。各端核对名称、重复项、内容和 inode。热点每侧 4、16 或 32 个协程，正式执行没有调用重叠即报错 |
| 同名重建、大目录轮换、热点、混合长稳各 1 项 | 每项两轮，验证旧句柄、代际内容、竞争后恢复、模式和 user.round | 每项 1 万个固定槽位，累计负载至少 24 小时。每小时在轮末核对，最终再核对。四项顺序执行至少 96 小时 |

## 正式执行前检查

- 用 `scale plan` 核对实际选取、数量和 Clients。单独的 [metadata-24h](../../../configs/specials/stability/suites/metadata-24h.yaml) 只选混合负载。
- 由调度方独占专用卷，确认容量、配额、缓存参数和无外部写入。正式模式需要 `--dedicated --mounts A,B --output 新文件路径`。A、B 是同机、同源同根、设备号不同的 fuse.dingofs 挂载绝对路径。部分热点要求 A,B,C，C 在终态前不读取测试数据。报告放在测试卷外。
- 长稳还需 `--client-pids PID_A,PID_B`、`--max-fd-growth`、`--max-rss-kib-growth` 和正值 `--request-timeout`。按挂载顺序提供本机客户端 PID，执行前核实对应关系。可用 `--mds-pid` 采集同机 MDS。未提供时 MDSPID 为 0，远端 MDS 另行采集。
- [执行与清理](../../../internal/metascale/run_linux.go)在写端挂载根创建唯一的 `.dingofs-meta-l6-*`，通过目录描述符操作。执行前核对整份清单所需的挂载。清理前复核各端测试目录身份，保留原始目录描述符直至清理完成。身份变化或目录替换时停止自动删除，保留 Roots 供人工核查。发布等待和清理静置均为 10 秒。离线跳过等待，同一路径上的多个描述符不能验证独立客户端的缓存行为。

## 如何读报告

JSONL 按用例顺序输出采样和结果，遇错停止。先核对结果 ID 与计划完整匹配，再看 Status、Error、CleanupConfirmed 和实际 Entries。没有最终结果、缺项、清理未确认均不能判通过。时间长度字段使用纳秒。

- 采样按分钟和结束时输出。[监控](../../../internal/metascale/monitor_linux.go)记录启动标识、累计 CPU ticks、RSS KiB 和 FD。Operations 与 OPS 按采样区间内完成的整轮逻辑操作统计，Calls 单列已计时操作的数量、P95、P99 和最大耗时。创建包括写入和关闭，扫描计一次完整遍历。
- Active 累计完成轮次的耗时，包含轮内可见性等待与校验，排除准备、额外整点核查、最终核查和清理。Elapsed 是总耗时。停压后按客户端分别检查 FD 和 RSS 增量。
- 超时阈值检查已计时操作的返回耗时，不能强制打断阻塞的内核调用。正式长稳仍需外部看护、核对监控缺口及异常退出。没有性能基线时不做性能达标判断。
