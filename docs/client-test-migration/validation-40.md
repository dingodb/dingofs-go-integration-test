# 40-dingofs 新增 IO 用例验证 · 2026-12-29

[逐次执行记录](validation-40.csv) · [25 次立即首开](first-open-40.csv) · [前期 35 个用例的选测配置](io-first-35.yaml) · [迁移复审](review.md)

**47 个组合中，46 个有通过记录，1 个仍失败。** [部分预读后重开](#立即重开读到混合版本)时，前 128 KiB 为旧数据，剩余部分为新数据。建议优先跟踪。

本轮在 `40-dingofs` 实际挂载并读写，客户端版本为 `main-1c98d6ee1 [local]`。按最新指定环境执行，未在 16-tikv 重复运行。下表按用例和配置组合计数。每次复测保留初次结果。

| 范围 | 独立用例 | 组合 | 结果 |
|---|---:|---:|---|
| IO38 同端热块 | 6 | 6 | 本地读 5 项和全后缀写回 1 项通过 |
| IO39 跨端五代 | 1 | 5 | 5 项最终一致性通过。立即首开 25 次均为上一代 |
| IO40 选择后缀 | 1 | 1 | 首轮路径断言失败，修正计数判据后单项复测通过 |
| 前期新增 IO | 35 | 35 | 34 通过，`data.held_reopen_first` 混读失败 |

43 个独立用例的首轮结果为 45 PASS、2 FAIL。另有 1 条复测通过，共 48 条执行记录。8 份运行报告均已复核，均确认本轮资源清理完成。

IO38–40 增量共 12 个组合，首轮 11 PASS、1 FAIL。修正后 12 个组合均有通过记录。IO40 沿用的其他读写配置、IO39 的 50 代对照和原项目并未随这一轮全部对跑。

## IO39 的首开与终态

A 写，B 已读过上一版，C 仅在最后打开。五个配置分别是无数据缓存、本地读、全后缀写回、共享远端和分层缓存。每个配置连续做五次变更。发布操作返回后，控制端立即向 B 发出一次完整读取，事先不在 B 上 stat 或重试。时间从控制端收到发布成功回执起算，包含通信开销。

- 25 次首开在 5.02–17.06 ms 内返回，errno 均为 0。长度和 SHA256 均与上一代相同，和目标版不同。未观察到新旧混合或额外短读。只有完整文件的长度和摘要相符时才标为上一代。
- 4 KiB 原地覆盖和截断重写时，读到同长度的旧数据。收缩时仍读到 4 MiB，删除重建时仍读到 1 MiB，改名替换时读到同长度的上一版。仅比较大小会漏掉覆盖、重写和替换三种等长差异。
- 每次在发布后约 10 秒发起一次终态检查，核对目标长度、摘要、文件大小、EOF 和 inode。原地操作保持 inode，删除重建与改名替换更新 inode。25 次均通过。每个配置的 C 冷读和 B 保留缓存目录重挂复核也通过。

本轮确认了热读端立即打开仍可见旧版。10 秒最终一致性达标，不能推出严格的关闭后立即可见，也不能据此确定失效的精确时延或根因。建议将这个样本和[部分预读后混合版本](../cluster40-reopen-bug-20261229.md)分开保留，先按产品契约核实两者的处理顺序。

## IO38 与 IO40 的路径证据

IO38 的本地读模式对覆盖、追加、截短、删除重建、改名后复用旧名逐项验证。写回模式用五个独立文件，在每次修改前证明已暂存并从本地加载。改名后交替核对保留名与新建名，避免只检查新路径。

IO40 关闭全局写回并配置 `.txt:.yaml`，每个文件 65,536 字节。首轮 `.dat` 写入对象存储，首次读内容正确，但对象 GET 为 131,072 字节。原断言要求恰好 65,536 字节，在 `dat/first/path` 失败，两个命中后缀未执行。

复测等待异步填充计数稳定，期间不重新打开文件。只接受前台读取一份、完整填充一份、远端缓存零流量，且对象 GET 为一份或两份。两份时还要求 GET 次数至少增加两次。缺失计数或无法归因时不能判通过。聚合计数无法逐请求证明额外 GET 的来源。

| 复测文件 | 写入证据 | 首读 | 复读 |
|---|---|---|---|
| payload.dat | 对象 PUT 65,536，暂存 0 | VFS 65,536，填充 65,536，GET 131,072 | 本地加载 65,536，GET 0 |
| payload.txt | 暂存 65,536 | 本地加载 65,536，GET 0 | 本地加载 65,536，GET 0 |
| payload.yaml | 暂存 65,536 | 本地加载 65,536，GET 0 | 本地加载 65,536，GET 0 |

## 前期新增 IO

选取本轮工作树中此前新增的 35 个 data 和 io 用例，每个用例执行一个代表配置，涵盖随机和混合读写、跨块边界、写回重挂、读写交接、范围操作、映射、请求大小及发布历史。共 10 个套件、16 个批次。配置见选测文件，未覆盖这些用例的所有变体。

### 立即重开读到混合版本

`data.held_reopen_first` 在 `dual.no-cache.stage-off` 下失败。运行 `f507d3c311f071f602e2b1da027d1c72`，实例 `36c724b300910fcc80cb86c6652de420`，检查 `first`。建议优先按客户端一致性问题跟踪，保留现有判据。

1. A 写入 4 MiB 的 0x35。B 等待基线可见，读取前 64 KiB 并保留旧句柄。
2. A 等长覆盖为 0xca 并成功关闭。B 关闭旧句柄，在覆盖关闭回执后约 1.06 ms 发起按名读取。
3. B 读到 4,194,304 字节，errno 为 0。前 131,072 字节为 0x35，余下 4,063,232 字节为 0xca，仅一次版本切换。按上述两段重算的 SHA256 为 `b0b9e0631639c9746a5f26bae328634517547b5c47500b14100ceb1bd68246fe`，与报告相同。

这与[历史部分预读复现](../cluster40-reopen-bug-20261229.md)的切换偏移一致。它与 IO39 的整版旧值不同。此例验证的是重开后读到的内容，单凭结果无法确定客户端失效的根因或后端持久化状态。修复后先按相同默认参数复测，再单独比较未预读、完整预读和部分预读。不要用延时重试替代首次读取。

### 对照结果

- `io.random_reopen_cold` 与 `io.random_reopen_hot` 分别在四份文件上比较顺序和定位写、仅关闭和同步后关闭。8 次随机首读的摘要均与各自终态一致。这组文件、读取顺序和句柄状态与部分预读用例不同。
- `data.fsync_open_sample` 写端同步后保持打开，读端首开为完整旧版，终态为完整新版，符合该用例的允许结果。
- `data.writeback_close_history` 在 `triple.local-writeback.history` 下的 20 个阶段通过，包括 9 次新进程读取。此次通过不能消除旧项目在其他时序和条件下的失败记录。

## 复现和复查

在项目根目录使用项目执行器的环境锁和受管挂载。配置文件的相对路径按其所在目录解析。

```bash
go build -buildvcs=false -o bin/dingofs-test-runner ./cmd/dingofs-test-runner
runner=bin/dingofs-test-runner
$runner devtest run --target 40-dingofs --suite cache/local-invalidation
$runner devtest run --target 40-dingofs --case data.generation_first_open --all-profiles
$runner devtest run --target 40-dingofs --case cache.writeback_suffix --all-profiles
$runner devtest run --target 40-dingofs --case data.held_reopen_first --profile dual.no-cache.stage-off
$runner run --environment configs/environments/40-dingofs.yaml \
  --run-file docs/client-test-migration/io-first-35.yaml --lock-wait 35m
$runner audit --report output/runs/71d37cb89c37d46b190c7747fd9b50c0/report.json
```

逐次表的 Run ID 对应本机 `output/runs/<Run ID>/report.json`。原始报告和运行程序留在本地，表中记录用例定义和执行程序摘要。首轮缓存套件 `26066ee7d46e78affad3bcb449c46eb8` 用当时的程序复核得到 6 PASS、1 FAIL。当前程序核实其中 6 项通过，对旧后缀定义报告契约变化。单项复测 `71d37cb89c37d46b190c7747fd9b50c0` 由当前程序复核通过。两次记录独立保留。

本机 `output/io-review-20261229/audit/` 留有各运行的审计 JSON 及对应程序。可用 `local-runner` 复核缓存首轮，用 `live` 复核五份 IO39 报告，用 `retest` 复核后缀复测和前期 35 条。目录外的 `audit.sha256` 可核对本地副本。执行器源码包的本地测试约需 20 分钟，单独运行可用 `go test -timeout 30m ./internal/executor`。
