# 第四批数据读写与一致性测试

[模块索引](../generated/module-index.html) · [Suite](../../configs/suites/managed/client/consistency.yaml) · [覆盖清单](coverage.csv)

以下统计保留第四批实测时的配置。[后续 D14 补测](normal-functions.md)为 data.writer_return 增加了三端本地写回配置。

用例按业务风险归入 `io` 和 `consistency`。本批复用一个双端用例，新增九个三端用例。新增用例统一通过 `data-transitions` 选择。写端 A 创建文件，B 在一致性窗口后预读。变更完成后，B、C 分别重新打开，核对实际读取字节数、每个字节、文件末尾和 stat 大小。C 在双写交接和 fsync 用例中还会检查中间状态。

| 目标 | 用例与定义 | 关键判据 |
|---|---|---|
| 不相交写 D19 | [data.disjoint_pwrite](../../internal/cases/definitions/data/disjoint_pwrite.yaml) | 复用双端用例。交错写入八个 4 KiB 块，核对摘要与每块内容 |
| 重叠写 D20 | [data.overlap_ranges](../../internal/cases/definitions/data/overlap_ranges.yaml) | 八个 8 KiB 文件，A 写前 4 KiB，B 从 2 KiB 写到 6 KiB。独占区必须来自各自写端，重叠区每个字节只能来自 A 或 B，尾部 2 KiB 应保持原值 |
| 覆盖与读 D01 | [data.overwrite_read_race](../../internal/cases/definitions/data/overwrite_read_race.yaml) | 八次 4 KiB 覆盖与定位读竞争。逐次检查完整旧版或新版，最终只允许新版 |
| 截短与读 D02 | [data.shrink_read_race](../../internal/cases/definitions/data/shrink_read_race.yaml) | 八次截短与定位读竞争。只允许 4096 字节原文或 1057 字节准确前缀 |
| 扩展清零 D02 | [data.regrow_cycles](../../internal/cases/definitions/data/regrow_cycles.yaml) | 三轮分别缩至 4097、4095、0 字节，扩回 8192 字节后逐轮检查前缀和零区 |
| 随机覆盖 D04 | [data.seeded_boundary_patches](../../internal/cases/definitions/data/seeded_boundary_patches.yaml) | 24 次按种子生成的非对齐写穿过 4 KiB 边界和 4 MiB 位置，按顺序在内存计算完整期望文件。另有独立的 64 MiB chunk 用例 |
| 交替覆盖 D14 | [data.writer_return](../../internal/cases/definitions/data/writer_return.yaml) | A、B、A 依次覆盖中段，C 每轮都验证最新版本和未改首尾 |
| 改名覆盖 D08 | [data.replace_held_updates](../../internal/cases/definitions/data/replace_held_updates.yaml) | B 连续重开 16 次，与 A 改名竞争。A 再对旧句柄写读四轮，每轮验证新路径未受影响 |
| 同名重建 D11 | [data.recreate_held_updates](../../internal/cases/definitions/data/recreate_held_updates.yaml) | 保留可写 FD，删除并立即重建。核对 inode 分离，逐次检查旧 FD 更新和新文件内容 |
| 同步可见性 D07 | [data.fsync_two_readers](../../internal/cases/definitions/data/fsync_two_readers.yaml) | A 完成 fsync 后保持文件打开，B、C 分别多次重开。验证同步可见性，崩溃持久性另测 |

## 执行和判读

40 环境需要可写入同一文件的两个独立客户端，以及一个独立观察端。使用站点锁和启用身份映射的私有动态卷配置。每组由 Runner 单独挂载并回收。成功后检查报告和卷台账。失败时保留证据并按运行 ID 核对回收状态。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
suite=configs/suites/managed/client/consistency.yaml
env40=.local/40-metadata-writers.yaml
"$runner" cases list --tag data-transitions
"$runner" plan --dry-run --environment "$env40" --config "$suite" --suite data-transitions
"$runner" run --environment "$env40" --config "$suite" --suite data-transitions --keep-report
"$runner" run --environment "$env40" --config "$suite" --suite integration --case data.disjoint_pwrite --keep-report
```

并发用例至少需要一轮控制端请求区间重叠。改名用例以整段重开循环计时，无法据此推断单次系统调用或服务端重叠。覆盖读要求 4 KiB 样本为单一完整版本，属于本套件的严格验收条件。D20 先在 A 检查重叠区字节来源，再以该区样本对照 B、C，其他区域始终按独立模型检查。即使通过，也无法证明对齐写整块原子性。D14 的写回模式交接仍需专项验证。

## 2026-12-17 在 40-dingofs 的执行记录

[新增三端用例 HTML 报告](../../output/runs/59604e81a4e7644637f159013a54f557/report.html)记录 9 项通过、0 项失败，共 27 个业务步骤，用时 5 分 42 秒。审计确认资源已回收。使用 `triple.no-cache.stage-off`，动态卷 ID 为 10042。

本轮实测使用 [本地归档 Runner](../../output/data-four-20261217/runner)，SHA-256 为 `fe67e5652eba2601b58af5efaa63d35e73a72b7ca94b00ddad8b3f5bda6c0601`。工作区有并行开发，后来构建的 bin 版本与实测二进制摘要不同。已核对两者的发布计划矩阵和批次完全相同。

[复用双端用例 HTML 报告](../../output/runs/991050dbdb55019d019b5fd5743546f2/report.html)记录不相交写 1 项通过，用时 48 秒。只选择 integration 中的该用例，配置为 `dual.no-cache.stage-on`，动态卷 ID 为 10044。两份报告审计通过，两个临时卷均已从活动卷列表移除。
