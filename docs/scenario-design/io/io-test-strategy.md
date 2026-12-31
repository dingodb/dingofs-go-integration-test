# 数据 I/O 六层评审与建设顺序

[覆盖与历史结果](io-overview.md) · [36 格判据](io-coverage-matrix.csv) · [用例与核查函数](io-bindings.csv) · [逐场景映射](io-case-mapping.csv) · [运行入口](../../../configs/runs/io/README.md)

2026-12-31 离线评审。**本轮补齐正常写入返回值、追加边界和短写后首读的检查代码**。短写与延迟报错归入 L2。沿用现有常规计划和独立 Go 测试入口，未连接集群。实现状态只描述判据，真实环境结论单列。

## 现有用例如何复用

从[功能清单](../../generated/functional-coverage.csv)穷举 io 模块 46 个 Case，与全量计划实际选入的 [data Suite](../../../configs/suites/data/) 合并去重得到 76 个。再沿追加、发布首读、同步及重挂路径增补 10 个，常规共 86 个 Case。另列 12 个独立入口，包含两项客户端崩溃、一项容量配额、三项缓存盘异常、两项目录持久化，以及本轮三个挂载测试和一个驱动测试。

[基础 I/O 的 43 项行为](../basic-io.csv)和本次六层矩阵保留各自编号。IO01 至 IO37 每行至少一个 Go 参照进入本域常规计划，包含原有 32 项 P0。IO38 至 IO40 继续由缓存及一致性专项承接。IO41 至 IO43 保留容量、限速及工具验证的原有分工。引用同一 Case 不能保证所有角色、参数和时序均已验证。

[总体矩阵](../dfs-test-matrix.csv)中本域有 6 项操作，各按 L1 至 L6 评审。判定依据为实际检查代码。复用多端流程中的写入阶段不能单独证明单挂载场景已覆盖。关联表前缀 `~` 表示参考，不支持覆盖结论。

| 优先级 | 已覆盖 | 部分 | 缺失 | 合计 |
|---|---:|---:|---:|---:|
| P0 | 15 | 8 | 1 | 24 |
| P1 | 0 | 2 | 10 | 12 |
| 合计 | 15 | 10 | 11 | 36 |

## 写入与追加专项

按检查目标归类。单端调用异常归 `data`，跨端首读归 `consistency`，故障后的状态归 `recovery`。独立入口不计入常规 Runner 的场景数。

| 单元 | 分类 | 独立入口 | 关键判据 |
|---|---|---|---|
| io-05-L1 | data 基础 | `TestIOWriteResults/full` | 单次正常写入全部返回，偏移准确，分别检查 fsync 和 close，覆盖区之外逐字节不变 |
| io-03-L1、io-03-L2 | data 基础与边界 | `TestIOAppendBoundaries` | 空文件起步，每次回拨偏移再追加，零长写不移动偏移，只读追加返回 EBADF，逐轮复查内容及长度 |
| io-05-L2 | data 异常 | `TestIOWriteResults/short`、`TestPublicationPartialWriteErrors` | 一次短写、下一次写入报错，分别检查偏移、同步、关闭及实际成功区间。驱动另测补写和延迟报错 |
| io-05-L3 | consistency 首读 | `TestIOShortWriteVisibility` | B 先读旧版。A 短写、后续写失败、同步关闭成功后，B 等待 10 秒再首次重开，先读再查属性，复核 inode、长度、字节和 EOF，无轮询 |
| io-03-L5 | recovery 持久化 | 待独立专项 | 将已同步的记录序号和摘要保存在卷外，恢复后检查丢失、重复、乱序及断尾，单列未确认尾部 |

[Linux 测试](../../../tests/io_boundaries_linux_test.go)在子进程内设置 4096 字节的 `RLIMIT_FSIZE`。从偏移 3072 请求写入 2048 字节，首次返回 1024，下一次独立写入返回 `EFBIG`，偏移保持在 4096。初始长度 3072 时核对扩展后的 EOF，初始长度 8192 时核对未覆盖的旧尾。父进程按首次实际返回值建模。反例包含读到旧版、写入超出返回量、丢尾和 EOF 后多一个字节。

[驱动测试](../../../internal/drivers/posix/publication_linux_test.go)保留原有全写逻辑，首次部分成功后分别注入补写失败、同步失败、关闭失败及同步和关闭同时失败，断言返回量、调用顺序、错误和模拟文件内容。本地进程限额在客户端生效，不能证明后端资源耗尽时的行为。真实 `ENOSPC`、`EIO` 延迟报错及同步失败后的跨端允许状态仍需专项验收。

[挂载测试入口](../../../tests/io_boundaries_real_linux_test.go)需显式选择 Linux 的 `realenv` 构建标签和专用测试挂载。单端指定 `DINGOFS_IO_A`。双端还需 `DINGOFS_IO_B`，同一主机上两个挂载必须是同源、同根、设备号不同的 DingoFS 挂载。以下命令仅供真实环境验收，**本轮未执行**。

```bash
go test -tags realenv ./tests -count=1 -v -run '^TestIO(WriteResults|AppendBoundaries)$'
go test -tags realenv ./tests -count=1 -v -run '^TestIOShortWriteVisibility$'
```

## 部分覆盖的边界

- **偏移写**。已有 [Chunk 边界](../../../internal/cases/chunk_boundary_partial_overwrite.go)和独立字节模型。补单挂载版本及非法偏移失败后的完整性，核对配置边界是否等于实际卷布局。
- **稀疏和打洞**。[范围操作](../../../internal/cases/range_io.go)核对模式、长度、内容、inode 与尾部。物理占用需独立观测，不能从读零推断空间释放。
- **错误与持久化**。[配额探针](../../../internal/cases/control_semantics.go)检查 EDQUOT，[磁盘故障](../../../internal/fault/external/workflow_io.py)检查原子发布或失败不可见。两者均未提供原地写部分成功后每个阶段的证据。受控重挂、客户端崩溃与服务端掉电的保证分别评审。
- **文件与目录同步**。L4 已有顺序与随机并发、互斥区及重叠区写入检查。共享映射同步与截短竞争只覆盖 io-06-L4 的一部分，仍缺文件与父目录同步交错的直接证据。
- **规模稳定性**。大请求和多文件已有样本。长期混合负载、周期检查、积压和停压回收待专项设计。元数据 L6 结果不能迁入数据 I/O。

## 历史结果与离线验证

[历史表](io-history.csv)从本地归档中匹配 40-dingofs 的场景、定义摘要、契约、Case 和 Profile，合计 43 个 RunID、499 条实例记录。最近匹配的 140 个常规场景有 132 个通过、5 个失败、3 个缺证，详见[复测清单](io-retest.csv)。历史可能跨构建，未据此判定当前版本。独立专项仅核查入口，未导入常规统计。

原有用例和 POSIX 驱动定向测试覆盖错误摘要、短读、偏移、共同在途区间、写入历史、同步首读和重挂模型等反例。新增单端及首读模型在本机临时目录验证，两个打开句柄共用同一挂载，未验证跨客户端缓存失效。对 P0、full 离线计划逐项校验场景身份、重复项及资源隔离，并核查元数据原有计划没有扩选。

## 离线复核

在仓库根目录执行。省略 `--write` 时只校验。需要更新选取及派生表时，在第一条 Python 命令末尾加 `--write`。从本地运行档案补录匹配历史时再加 `--refresh-from output`。

```bash
go test -count=1 -race ./tests ./internal/drivers/posix -run '^Test(IOBoundariesLocal|IOShortWriteOracle|PublicationPartialWriteErrors|PublicationPreservesSyncAndCloseErrors)$'
go test -tags realenv ./tests -run '^$'
work=$(mktemp -d)
go build -buildvcs=false -o "$work/runner" ./cmd/dingofs-test-runner
python3 tools/review_test_matrix.py --prefix io --runner "$work/runner" --verify-retests
python3 -m unittest discover -s tools -p 'test_domain_runs.py'
python3 -m unittest discover -s tools -p 'test_review_test_matrix.py'
```
