# 一致性判定前三项修补验证（2026-11-05）

本轮仅处理用户确认的审查问题 1、2、3：CTO 独立大小期望、收敛与回退判定、严格 CTO 覆盖。没有修改 DingoFS 产品或既有 bounded 套件的选择、Profile、10 秒时限。

## 改动

- 原 16 MiB CTO 场景新增 writer-size，reader-size 也直接比较 payload 长度，避免两端 stat 同错仍通过。
- 普通可见性轮询首次匹配完整目标后继续采样 200 ms；目标回退立即 FAIL。收敛检查记录首次完整匹配耗时，稳定观察不会延长首次收敛时限。
- 合法内容按发布操作选择：覆盖写/重建允许目标前缀与完整旧版，单次截断只允许完整旧版/目标，rename 只允许完整已发布版本。未知内容不能通过后续一次成功覆盖。
- 截断缩小、扩展及 rename 基线每轮重新采集内容与属性；单目录最终 manifest 重新读取已见文件；chunk 边界阶段增加内容、属性、边界字节的稳定采样。
- 目标不变量错误由 Runner 分类为 FAIL；取消和传输错误保持 ERROR。提前发现错误时保留路径及摘要证据。
- 新增 `data.close_to_open_overwrite_visibility`：同一路径依次发布三个 1 MiB 版本，v1 预热、v2 仅 close、v3 fsync+close；各阶段 reader 首次 open/read 在 stat 前，首次陈旧不重试。
- 独立 `configs/suites/40-strict-cto.yaml` 的 `strict-cto-all` 覆盖四种缓存配置，共 8 项实例。新场景只支持 close-to-open，不能降为 bounded-convergence。

## 反例与本地验证

新增/修订行为测试先在修补前记录失败，再验证修补后的结果，包括：两端 stat 同错、未知字节恢复后通过、内容回退、删除后重现、不同轮内容/属性拼接、合法写入前缀、非法 truncate/rename 空态、单目录最终内容回退、chunk 内容回退、CTO 首轮陈旧以及 close/fsync+close 边界。

验证使用 Go 1.24 和本机缓存的 YAML v3.0.5；依赖通过 `/tmp/dingofs-test-gopath/pkg/mod` 离线加载，没有修改 go.mod/go.sum。Git 元数据在当前沙箱内不可用，修改前快照保存于 `/tmp/go-auto-consistency-fix-n941bbvm/before`，构建使用 `-buildvcs=false`。

| 验证 | 结果 |
| --- | --- |
| 定向反例与严格 CTO 场景/配置加载 | 通过 |
| `go test ./... -count=1` 最终复跑 | 12 个测试包通过；POSIX 包的两个 HTTP 测试受 socket 沙箱限制失败 |
| `go vet ./...` | 通过 |
| 相关 race 定向复验 | cases、config、runner、executor 的相关反例和集成测试全部通过；首轮完整 config、runner、check race 通过 |
| CLI `cases validate` | 37 个场景定义有效 |
| 严格 CTO CLI plan | 正确展开 4 组、8 项；当前执行环境全部 BLOCKED |

两个受限测试为 `TestClearLocalCacheViaAPIRestoresFlagsAndConfirmsZero` 与 `TestClearLocalCacheViaAPIRejectsMissingUsageAndRestoresFlags`，均在 `listen tcp 127.0.0.1:0` 时返回 `socket: operation not permitted`。没有跳过或修改它们以制造全量通过。

首轮完整 cases race 在已修复的 `TestBatchNamespaceVisibility/same-size_files_swapped` 路径证据断言处失败；修复后全量普通测试及包含该例的相关 race 定向复验均通过。定向复验用例名单及完整命令保存在本地证据目录的 `race-final-command.json`，输出为 `/tmp/go-auto-consistency-race-final.log`；这不宣称完整 cases race 全量已通过。

CLI plan 的 BLOCKED 原因为当前环境不能执行配置中 `/home/dingofs` 下的客户端和 dingo 二进制；它不代表集群现场验收失败或通过。本轮没有连接真实集群、部署客户端或执行严格 CTO 现场用例。

独立只读审查发现合法写入状态遗漏与单次截断错误放行空态两项 Important，均已补正反例并修补。单目录与 chunk 稳定观察由作者另行核查及反例验证。200 ms 仅是有限采样观察，不证明之后永久稳定；同轮顺序查询不构成原子快照。

本地证据位于 `/tmp/go-auto-consistency-fix-n941bbvm/`，包括修改前文件、差异、测试新增清单、二进制、场景定义和 CLI plan。完整测试输出为 `/tmp/go-auto-consistency-full-final.log`，独立审查修补反例输出分别保留于 `/tmp/go-auto-consistency-*-red.log` 与对应 `*-green.log`。
