# DingoFS 基础 I/O 功能测试场景设计

[六层复核与缺口](io/io-test-strategy.md) · [逐项设计与覆盖矩阵](basic-io.csv) · [当前 Case 和 Profile](coverage.csv) · [旧入口与验收要点](../client-test-migration/cases.csv) · [独立专项映射](../../tools/client_matrix/legacy.csv)

**单端 IO03–07、跨端 IO10 和异文件混合 IO12 已进入日常、全量和发布清单。双端 IO03、IO11、IO13、IO14、IO16、IO18、IO19、IO21、IO28–32 和 IO34–36 的新增用例进入全量和发布清单。IO38–40 追加 8 个 Case、12 个组合，其中本地读缓存的 5 个组合也进入日常。** IO04–07 四项单端用例逐次检查返回长度和内容，遇到首个差异立即停下，防止后续覆盖掩盖错误。独立的[基础 I/O 套件](../../configs/suites/data/basic-io.yaml)按缓存配置扩展选测。[40-dingofs 实测记录](../client-test-migration/validation-40.md)分别列出选测配置、首开偏差、最终可见性及后缀策略复测。未执行的组合仍需独立验证。

## 1. 如何读这份矩阵

2026-12-29 以旧项目 `faa1f90` 的 `testcases/client_test_cases` 与当前 Go 工作树为基准。矩阵的 43 行是要验收的行为。IO 编号用于追溯细分检查，不改变[总体设计](scenarios.csv)的主归属，正式用例统一登记到原场景组。

| 处置 | 行数 | 判定依据 |
|---|---:|---|
| 复用 | 40 | 现有 Go 已能检验该行核心目标。旧参数、角色和时序仍需对照 |
| 增强 | 0 | 已有相近流程，欠缺指定分支、配置或证据 |
| 新增 | 0 | 正式回归缺少独立的目标判据。可复用部分组件、专项或本地试点 |
| 专项 | 2 | 保留原容量和 QoS 条件，单独准备资源和执行 |
| 合并 | 1 | 保留 fio 工具冒烟，数据内容另验。承接后再评估旧入口退役 |

32 项 P0 的核心行为均有 Go 用例承接。旧入口退役仍需同版本、同配置对跑。P1 的 IO31、IO32、IO34–36 和 IO38–40 已有实现，剩余 1 项限速专项，P2 保留 1 项专项和 1 项合并。

**现状和目标分开查。** 从矩阵的 `Go参照` 到 [coverage.csv](coverage.csv) 按完整 Case 名查实际 Profile、运行层级、套件、定义和场景 ID。`目标缓存` 和 `建议范围` 只表示建议。以 IO03 为例，原有双端模式矩阵使用 128 KiB 分块，新用例使用 4 KiB 分块。日常只选单端无缓存组合，其他组合可从[独立文件套件](../../configs/suites/data/file-patterns.yaml)选择。

本次对照了 [io 模块](../dev-selftest-design/case-modules.csv) 的全部 46 个 Case，并交叉引用一致性、缓存和恢复等模块，合计 112 个不同 Case。旧清单有 232 个入口，直接关联基础数据读写、边界、相邻的可见性、缓存路径及负载检查共 109 个，含全部 24 个 `client_io`。同一 ID 可以支撑多项设计。目录操作、身份权限、挂载管理、故障注入、应用工具等按各自主目标保留，未关联项不作废弃判断。

| 检索范围 | 要回答的问题 | 首选落点 |
|---|---|---|
| IO01–09 | 单端顺序、随机、交替、重叠和偏移行为是否正确 | F01、F05、F06 |
| IO10–14 | 同步后的读端能否定位到正确版本，多端任务是否真的交叠 | F05、D05、D06、D12、D19 |
| IO15–23 | 请求与文件大小、跨界、追加、截短、空洞是否正确 | F05、D02–04、D14 |
| IO24–33 | 并发返回是否合法，首读、同步、重挂后是否保留正确内容 | D01、D05–09、D14、D19–20、D22 |
| IO34–37 | 直接读写、预分配、映射及大清单首读能否检出错误 | POSIX 能力、D29 |
| IO38–43 | 如何证明缓存路径，哪些负载需独立环境 | F15–19、D11、D13、专项 |

## 2. 先保留旧操作，再补检错能力

| 旧入口 | 对照结论 | 处置 |
|---|---|---|
| SC-001、MC-007 | 顺序写后顺序读，三端各自读写不同文件 | IO11 保留 1 MiB 直接读写请求，每个文件缩为 8 MiB。原 1 GiB 文件规模保留专项 |
| SC-002、MC-008 | 8M 文件，4k 缓冲随机写后顺序读，MD5 校验 | IO03 保留原操作，IO04–07 另加随机读和交替操作 |
| MC-009 | 三端轮换写不同文件，另外两端直接读 | IO14 保留按端独立文件。专项 rotate_direct 在同一路径换代，两种都测 |
| MC-010 | 两端读各自的旧文件，第三端写新文件 | IO12 复原异文件并发。IO13 另测三端写同一文件的互斥分区并读保护区 |
| SC-003–008、MC-001–006 | 六种请求大小，各有单端与三端 | IO16 保留原请求。IO15 只验文件长度与摘要 |
| SC-009–011、MC-011–013 | 1G、20G、100G 三档 | IO41 按任务和文件分别计量与核验，容量正确性与速度分列 |
| SMOKE-007 | 另有 1M 文件的 randwrite、randread，未声明 verify_data | IO43 验工具可用性，IO05 每次读都验内容 |

表中 SC、MC 省略前缀 `TC-CLIENT-IO-`。旧脚本中的 M、G、k 沿用原配置。可对照[四种写入模式](../../internal/cases/definitions/io/random_sequential_pattern_matrix.yaml)、[分块实现](../../internal/drivers/posix/io_matrix_linux.go)、[最终摘要](../../internal/cases/io_integrity_matrix.go)和[三端专项](../../tools/client_matrix/scenarios.py)。专项 `mixed64` 的[实际读写](../../tools/client_matrix/worker.py)在同一文件内，不能用它的历史 PASS 直接验收 MC-010。

## 3. 基础数据和判定规则

- A、B、C 对应 client1、client2、client3。跨端试验需确认同一文件系统、不同挂载实例，记录主机、挂载代次、实际生效参数和参与角色。只操作本实例拥有的文件及缓存目录。
- 每次试验保存运行种子、用例、配置、角色、文件、数据代次和操作序号。读序与写序使用独立随机流，重放时保持初态和顺序。不同文件和写入代次必须能按字节区分。记录实际偏移序列，避免仅凭相同种子假定不同版本生成器等价。
- 独立模型按成功操作更新。已知底稿之外先补零，定位写只替换写入范围，追加从写前 EOF 开始，缩短丢弃尾部，扩展补零。短写或错误立即保留，整次写成功才推进完整版本。读取结果不能用来反推期望。
- 对静态普通文件，偏移为 `p`、请求长度为 `n`、当前大小为 `s`，本组完整定位读预期长度为 `max(0, min(n, s-p))`。逐字节核对该范围、首个差异和 EOF。读写错误需保留 errno。定位读不得改变顺序偏移，保护区必须与初态一致。整文件摘要单独收尾。
- 区分一次系统调用和上层循环补齐。[ReadAt 和 PwriteSync](../../internal/drivers/posix/boundary_linux.go) 每次请求上限 4096 字节，写入可循环补齐且会同步。要求单次写长度时记录原始调用，例如 D20 的 PwriteBlockOnce。更大请求需有对应能力及实际调用证据。不能把应用请求长度推断成内核或后端单次传输长度。
- 4 KiB 测试边界、4 MiB Block、64 MiB Chunk 是这批设计的基准值。记录实际文件系统布局，边界不同则重算变体或单列不适用。对每个边界 B，分别执行大小 B−1、B、B+1，偏移 B−1 写 2 字节，偏移 B−255 写 513 字节，再验两侧保护字节。非对齐操作用缓冲路径，直接 I/O 按设备对齐。
- 同一时序的操作依次更新模型。并发覆盖按调用和返回的先后关系枚举合法结果。IO25 中逐字节来源、整段同源、八阶段历史是三种不同承诺。跨机器并发 O_APPEND 仍遵循 D21 的产品边界。

## 4. 五组首批试点

| 设计 | 初态、动作与验收 | 必须检出的反例 |
|---|---|---|
| IO04–07 单端 | 1 MiB 底稿，4 KiB 请求，用两个不同排列各读遍 256 块。乱序写满后再换序逐块读，交替执行 128 写和 128 读。强制重写块 0、读最后一个保护块和非对齐范围。最后从 EOF−17、EOF、EOF+1 分别读取 | 等长错块、短读、中间一次读错后恢复、后写覆盖掉早期错误 |
| IO10 双端 | A 写完后带外通知。B 在无额外 stat 的前提下打开并首先读取选定偏移，再乱序覆盖全文件。分别测 close 与 fsync 加 close。首次热读、冷读、静默到期使用独立路径或会话 | 已发布的不同代拼接、短读、过期后仍读到旧块 |
| IO12 三端异文件 | A、B 先写好不同旧文件，C 目标不存在。屏障放行两个读和一个写。记录三个实际任务区间，结束后重新核验三份独立摘要、长度和路径身份 | 跨文件误写、错读其他端的等长文件、未发生并发 |
| IO13 三端同文件 | 64 MiB 底稿。端号 k 为 0、1、2，各按打乱的 i=0…15 写第 3i+k 个 MiB，再读第 48+i 个 MiB 的原文。三端同步后重开全文 | 写偏一块、漏写、只读区被污染、缺少某端证据 |
| IO14 三端交接 | 依次由 A、B、C 写各自文件，另外两端同时直接读并校验本轮。另建相同路径反复覆盖的对照 | 读到前一代、读到错误路径、仅一个读端执行 |

**IO03、IO11 随机写与独立文件。** [独立文件套件](../../configs/suites/data/file-patterns.yaml)共 18 个可选组合。全量和发布选择下表的四项 N，日常只取第一项。SC-002 和 MC-008 在旧 YAML 中先执行 randwrite，再执行 read。乱序读作为额外阶段单独记录。

| 编号 | Case | 角色与读取方式 | 可选配置 |
|---|---|---|---|
| IO03 | [io.random_write_sequential_read](../../internal/cases/definitions/io/random_write_sequential_read.yaml) | 单端随机写满 8 MiB，重开顺读 | N L W R H |
| IO03 | [io.random_write_peer_read](../../internal/cases/definitions/io/random_write_peer_read.yaml) | A 随机写，B 在发布窗口到期后按名打开顺读 | N L W R H |
| IO03、IO11 | [io.parallel_files_single](../../internal/cases/definitions/io/parallel_files_single.yaml) | 同一挂载三个并行任务各自写读独立文件 | N L W R |
| IO03、IO11 | [io.parallel_files_triple](../../internal/cases/definitions/io/parallel_files_triple.yaml) | 三端各自写读独立文件，A 到期后再复核 B、C 的文件 | N L W R |

[执行流程](../../internal/cases/file_patterns.go)按运行种子和文件编号独立生成数据及块排列。缓冲路径按 4 KiB 请求乱序写满 2048 块，fsync 后关闭，再顺序读至 EOF。核对每次偏移、返回长度和实际内容，按逻辑偏移重组整文件比较 SHA-256 和 MD5。原 fio 的分块校验头仍留在专项。并发两组另换序读遍全部块，再用新文件执行八次 1 MiB 顺序直接写和直接读，覆盖 MC-007 的请求大小与直接 I/O 方式。

[单端三任务](../../internal/drivers/posix/file_patterns_linux.go)在同一助手内按阶段统一放行，检查三段读写循环的时间交集。三端比较控制端记录的助手请求区间。随机写、顺读、换序读、直接写和直接读五个阶段分别验收。没有共同区间时记无结论。两类时间证据均不代表底层设备请求同时执行。文件 inode、内容和写入排列各自独立，重开后逐份核对。单端三任务和三端用例各创建六份 8 MiB 文件。

**单端正式用例。** [执行流程](../../internal/cases/basic_io.go)按 F05 注册四项。每项以单个助手请求执行[本机读写](../../internal/drivers/posix/basic_io_linux.go)，固定 1 MiB 文件，按 4 KiB 发出单次 Linux 系统调用。逐次检查实际返回，写入完整才更新模型。助手记录运行种子、读写偏移序列和顺序偏移检查次数。Runner 检查覆盖范围，最后独立重开核对长度和 SHA-256。

| 编号 | Case | 初始 256 次写入之后的操作 | 可选配置 |
|---|---|---|---|
| IO04 | [io.sequential_write_random_read](../../internal/cases/definitions/io/sequential_write_random_read.yaml) | 两轮乱序遍历和首尾重读，共 514 次定位读 | N L W |
| IO05 | [io.random_write_random_read](../../internal/cases/definitions/io/random_write_random_read.yaml) | 换序读 256 块，再探测 EOF 前 17 字节、EOF 处和之后 | N L W R |
| IO06 | [io.sequential_mixed](../../internal/cases/definitions/io/sequential_mixed.yaml) | 同一 FD 顺序写 256 块，定位读 511 次，核对顺序偏移 256 次 | N L W |
| IO07 | [io.random_mixed](../../internal/cases/definitions/io/random_mixed.yaml) | 同一 FD 交替 128 次写和 128 次读，重开后另测三处 EOF | N L W R H |

日常、全量和发布清单选 N。独立套件含这 4 项及 11 项附加配置。附加配置检查文件内容与接口语义，未对缓存命中、带宽或延迟设门槛。[执行器测试](../../internal/executor/functional_cases_test.go)使用真实助手进程，[反例测试](../../internal/cases/basic_io_test.go)注入错序、遗漏操作、越界写和错误摘要等证据。

**多端正式用例。** [多端套件](../../configs/suites/data/client-io.yaml)完整选跑 23 个组合。全量和发布选下表的六项无缓存组合，日常取前四项。其余 17 项用不同缓存配置复核数据，不能由文件内容正确推断已命中缓存。

| 编号 | Case | 独立验收目标 | 可选配置 |
|---|---|---|---|
| IO10 | [io.random_reopen_hot](../../internal/cases/definitions/io/random_reopen_hot.yaml) | 预热旧版，覆盖关闭后立即首读，到期复读 | N L W R H |
| IO10 | [io.random_reopen_cold](../../internal/cases/definitions/io/random_reopen_cold.yaml) | 旧版不在读端打开，覆盖关闭后首次访问，到期复读 | N L W R H |
| IO10 | [io.random_reopen_quiet](../../internal/cases/definitions/io/random_reopen_quiet.yaml) | 预热旧版，覆盖关闭后静默至到期 | N L W R H |
| IO12 | [io.mixed_files_direct](../../internal/cases/definitions/io/mixed_files_direct.yaml) | 三个 8 MiB 文件，A、B 读旧文件，C 新建并写，结束后 A 复核三份、C 回读新文件 | N W |
| IO13 | [io.mixed_partitions](../../internal/cases/definitions/io/mixed_partitions.yaml) | 每端交替执行 16 次分区写和 16 次保护区读，最后三端分别读遍 64 MiB | N W |
| IO14 | [io.rotate_direct](../../internal/cases/definitions/io/rotate_direct.yaml) | 两组三轮直接读写，每轮一个写端和两个并发读端，检查本轮版本和对象身份 | N L W R |

[执行流程](../../internal/cases/client_io.go)为 IO10 的每种策略单独创建客户端会话。每个会话使用四份 1 MiB 文件，先后测试顺序定位写和乱序定位写，每种都覆盖仅关闭、同步后关闭。每条路径独立计时。读端打开目标前不查属性，按 4 KiB 乱序读遍 256 块，重组逻辑文件计算 SHA-256。助手逐次记录偏移以及 O（旧版）、N（新版）、X（其他内容或短读）。当前环境按最终一致性执行，早期版本和错误只作诊断，缺少窗口内采样证据记无结论，到期仍有错误则失败。

[客户端助手](../../internal/drivers/posix/client_io_linux.go)限定角色、路径、轮次和允许操作。IO12 和 IO14 使用页对齐缓冲区，读取文件描述符实际标志确认 O_DIRECT，不回退到缓冲 I/O。IO13 使用缓冲定位读写。三组的每次数据请求均为 1 MiB，检查单次调用返回值、区间、内容及最终 EOF。IO12 仅迁入旧 MC-010 的小规模语义，原 512 MiB 和 fio 参数保留在专项。协议版本为 36，需使用同版本 Runner 和助手。

**IO16 单次请求大小。** [请求大小套件](../../configs/suites/data/request-size.yaml)分为两组。各组均可选单端和三端，分别支持 N、W、R。全量与发布选择四个 N 组合，日常保持不变。W 和 R 验收内容正确性，缓存命中另需路径证据。

| 套件 | 单端与三端用例 | 单次请求 | 每端每档完整写次数，读次数相同 | 每端每档文件大小 |
|---|---|---|---|---|
| request-size | [单端](../../internal/cases/definitions/io/request_sizes_single.yaml)、[三端](../../internal/cases/definitions/io/request_sizes_triple.yaml) | 4 KiB、128 KiB、256 KiB、4 MiB | 1024、32、16、2 | 4、4、4、8 MiB |
| large-requests | [单端](../../internal/cases/definitions/io/large_requests_single.yaml)、[三端](../../internal/cases/definitions/io/large_requests_triple.yaml) | 16 MiB、64 MiB | 2、2 | 32、128 MiB |

旧 12 个入口使用 fio 顺序写后读，执行器默认 psync、direct 和写后同步。[助手](../../internal/drivers/posix/request_size_linux.go)使用对齐缓冲区和 O_DIRECT，每个完整请求只调用一次 pwrite 或 pread。每个文件 fsync 后关闭再重开，记录每次调用的偏移、请求长度和返回长度。完整读取后按至多 1 MiB 的片段生成期望数据，逐字节比较并核对整文件 SHA-256 和 MD5。额外从末尾前 4 KiB 发起跨尾读，4 KiB 档改用 8 KiB 探测，其余用本档长度。只允许返回最后 4 KiB，再从 EOF 读必须返回 0。两次探测不计入整文件摘要。原 fio 每块校验头及每端 512 MiB 至 4 GiB 的文件规模留给专项。

[三端流程](../../internal/cases/request_size.go)按角色生成独立内容，检查三份文件的 inode 和摘要各异。所有写端关闭后，各自重开读回。写阶段和读阶段分别要求控制端观察到三次助手请求同时在途，缺少证据时记无结论。该区间只能证明助手请求重叠。发布窗口到期后，A 再读取 B 和 C 的文件。最大档每端使用 64 MiB 的对齐缓冲区，三端大请求用例合计创建 480 MiB 文件，需预留空间。

**IO18、IO19、IO21 边界与跨端交接。** [边界套件](../../configs/suites/data/boundary-io.yaml)可选 11 个组合，全量和发布共选四项，日常不增加任务。[执行流程](../../internal/cases/boundary_io.go)按发布后终态判定。读端到期重开，先顺序读至 EOF 计算 SHA-256，再查长度、inode 和末尾，避免提前查属性刷新视图。

| 编号与用例 | 操作与证据 | 可选配置 | 全量与发布 |
|---|---|---|---|
| IO18 [同组跨块首读](../../internal/cases/definitions/data/chunk_remote_first.yaml) | B 预读旧版，A 从 64 MiB 前一字节起覆盖 4 KiB。B 重读，C 首次打开。随后截到 64 MiB 少一字节再扩回，两端核对前缀和零区 | R | 三端 R |
| IO19 [尺寸往返](../../internal/cases/definitions/data/size_boundary_transitions.yaml) | 先做 0→1→0，再按 4 KiB、4 MiB、64 MiB 递增，每级检查边界前后各一字节和整界值。写入三字节非零标记后逐级缩回空文件 | N L W R H | 双端 N |
| IO21 [截断重写后追加](../../internal/cases/definitions/data/truncate_append_handoff.yaml) | B 建立 4096 字节，A 用 O_TRUNC 重写 2048 字节，B 重开以 O_APPEND 追加 128 字节。各次均同步关闭，双方最终只应读到 2176 字节 | N L W R 和 direct | 双端 N 及双端 direct |

IO18 对三个挂载要求相同远端组和写入填充。C 此前没有打开过目标文件。用静默区间及首次读取前后的客户端计数，核对远端命中增加、远端与 VFS 读取字节均等于文件长度、无未命中、本地读取或对象回源。验收按[读取归因](../assertion-audit.md)重算，并核对 C 端首读事件的时间、路径和挂载身份。缺少计数或归因不清时记无结论。其他偏移与受控重挂仍由已有用例分别验证。临时目录测试模拟计数器，不能证明集群命中。

IO21 的 B 为 client1，负责建立文件及清理。A 为 client2，[核对文件身份后截断重写](../../internal/drivers/posix/publication_linux.go)。这里的 direct 指[挂载时启用 FUSE direct I/O](../../configs/profiles/clients/cto.yaml)，应用按普通文件接口打开。跨 UID/GID 授权和第三端观察由独立场景处理。两端用例只验内容和可见性。

**IO28–30 跨端可见性。** [发布后读取套件](../../configs/suites/consistency/publication-reads.yaml)提供六种组合。每条用例使用独立客户端会话。全量和发布运行下表四项，另可选 IO28 本地读缓存或共享远端配置。日常继续跑原有到期检查。

| 编号与用例 | 发布与首次访问 | 验收判据 | 全量配置 |
|---|---|---|---|
| IO28 [旧句柄立即重开](../../internal/cases/definitions/data/held_reopen_first.yaml) | B 只读旧版前 64 KiB 并持有句柄。A 等长覆盖 4 MiB 并关闭，B 关闭旧句柄后立即重开 | 严格检查首次读到完整新版。记录首次差异偏移、前 64 KiB 和剩余内容的摘要 | N |
| IO29 [同步未关闭采样](../../internal/cases/definitions/data/fsync_open_sample.yaml) | A 同步关闭 4 MiB 旧版，B 预读。A 不截断文件，定位覆盖并 fsync，B 立即打开并在到期时再次重开 | 首次只能读到完整旧版或新版。到期必须读到完整新版，随后 A 才关闭原写句柄 | N、W |
| IO30 [写回串行历史](../../internal/cases/definitions/data/writeback_close_history.yaml) | A 和 B 串行执行 7 次定位写、4 次调整长度及 8 次重开读取，最后由 C 独立验收 | 每次变更均在原 inode 上同步关闭，每次读都使用新进程核对长度及全部字节 | W |

[IO28 和 IO29 的读流程](../../internal/cases/publication_reads.go)在第一次打开目标前不查文件属性，数据读至 EOF 后才确认普通文件类型。窗口从写端完成返回开始计时。首次请求过晚不能证明立即采样。IO28 复现历史旧前缀问题，旧 SCENARIO-014 的写中读观测仍单独保留。IO29 沿用 SCENARIO-011、027 共用执行器对完整旧版的过渡规则，选取首次和到期两个时点，不连续轮询。

[IO30 执行流程](../../internal/cases/close_history.go)按 CONS-DATA-02 原有顺序执行。基线由四个代次不同的 4 KiB 块组成，保留同长度 truncate、连续覆盖和截短后重新扩展。每次写满一个 4 KiB 块，[同步和关闭](../../internal/drivers/posix/close_history_linux.go)都成功后才更新模型。九次读取均在原挂载启动[新助手](../../internal/executor/close_history_linux.go)，记录角色、阶段、进程号和每块 SHA-256。缺乏新进程证据时记无结论。末态为第 7 代与第 6 代两个块。专用 triple.local-writeback.history 配置启用独立本地磁盘写回，关闭预取、FUSE 属性和目录项缓存、readdir 缓存及直接 I/O。该测试不证明缓存实际命中或并发写入的线性一致性。

**IO31、IO32 随机修改与重挂。** [随机修改套件](../../configs/suites/data/random-mutation.yaml)的五个组合都进入全量和发布清单，本批未增加日常项。读写顺序及输入由运行种子确定，[独立模型](../../internal/cases/random_mutation.go)只根据计划操作更新。该组按数据正确性判定，不设性能阈值。

| 编号与用例 | 操作与验证 | 全量与发布 |
|---|---|---|
| IO31 [随机覆盖与截断交替](../../internal/cases/definitions/data/seeded_truncate_mix.yaml) | A 从 64 KiB 底稿开始。两轮各将缩短、扩展、覆盖、越过 EOF 写入打乱。每次同步关闭后，B 等待终态窗口再重开，先读至 EOF，后查长度和 inode。最后确认末尾 4 KiB 非零补丁可见，整段截去再扩回，检查全零 | 双端 N、W |
| IO32 [关闭后直接重挂](../../internal/cases/definitions/data/random_overwrite_remount.yaml) | 文件大小沿用旧 SCENARIO-007 的 4 MiB 加 1 字节、64 MiB 加 1 字节。每份定位覆盖十二次，每次 4 KiB。最后一次同步关闭后直接启动双端正常重挂 | 双端 N、W |
| IO32 [写回排空后重挂](../../internal/cases/definitions/data/random_overwrite_drained.yaml) | 同样的尺寸和覆盖规则。先将清理标记排空并记录基线，再写测试文件。重挂前要求暂存块连续两次为零、旧写端日志出现新增成功上传且暂存目录无待传块。重挂后检查新写端暂存为空 | 双端 W |

[重挂执行器](../../internal/runner/remount.go)核对两端进程代次、原主机和文件系统、新挂载路径及缓存目录。内核允许复用挂载号，单独更换挂载号也不足以证明换代。B 先对两份文件各乱序抽查十二处，覆盖重复写入的块、末尾保护区及最后一个字节，再核对全量 SHA-256、属性长度和 EOF。A 在 B 读完后才依据预先生成的摘要清单接管并清理文件。

直接重挂不主动等待排空，正常卸载本身可能完成上传。排空对照要求有新增上传证据，单次上传记录无法证明每个补丁都单独上传。两条用例均不模拟进程崩溃。本地测试使用独立助手和真实临时文件，挂载代次、暂存计数、上传日志由测试环境模拟。

**IO34、IO35 直接与缓冲路径、区间操作。** [range-io 套件](../../configs/suites/data/range-io.yaml)的 6 项进入全量和发布回归。两端使用[独立挂载](../../configs/profiles/topologies/range-io.yaml)，关闭数据缓存、暂存、写回、预取和目录读取缓存。沿用旧 POSIX-05、06 的 FUSE 参数，另将 VFS inode、目录项与 chunk 的缓存时间置零，关闭小文件预热。启动证据或运行参数必须符合所选路径。写端 fsync 并关闭后，对端立即重开，不先 stat 或重试。读取后核对实际字节数、全文件 SHA-256、inode、长度、EOF。

[IO34](../../internal/cases/definitions/io/direct_buffered.yaml) 使用 `dual.no-cache.direct-buffered`。A 启用 FUSE 直接 I/O，通过 O_DIRECT 写入，B 关闭 FUSE 直接 I/O，普通读回后在同一 inode 覆盖第二代，A 再用 O_DIRECT 读回。4、8、16、32 KiB 各用独立文件。记录 F_GETFL、4096 字节对齐检查及每次请求偏移、请求长度与返回长度。缓冲端只核对配置和实际打开标志，不据此声明页缓存命中。

IO35 使用 `dual.no-cache.range-direct`，两端均启用 FUSE 直接 I/O。A 建立 64 KiB 种子底稿，B 预读并关闭。每种模式各用两份文件，先由 A 操作、B 验证，再由 B 操作、A 验证。每次操作长度均为 16 KiB，表中区间左闭右开。另加一轮跨尾置零，验证未设置 KEEP_SIZE 时会扩展文件。

| 用例 | 操作起点 | 预期逻辑内容及长度 |
|---|---|---|
| [普通预分配](../../internal/cases/definitions/io/fallocate_extend.yaml) | 64 KiB | 长度 80 KiB，新增部分全零 |
| [KEEP_SIZE](../../internal/cases/definitions/io/fallocate_keep_size.yaml) | 64 KiB | 长度 64 KiB，原文不变 |
| [PUNCH_HOLE 与 KEEP_SIZE](../../internal/cases/definitions/io/punch_hole.yaml) | 32 KiB | 长度 64 KiB，32–48 KiB 全零 |
| [ZERO_RANGE](../../internal/cases/definitions/io/zero_range.yaml) | 16 或 56 KiB | 内部置零 16–32 KiB，长度 64 KiB。跨尾置零 56–72 KiB，长度 72 KiB |
| [ZERO_RANGE 与 KEEP_SIZE](../../internal/cases/definitions/io/zero_range_keep_size.yaml) | 56 KiB | 长度 64 KiB，末尾 8 KiB 全零 |

[控制端模型](../../internal/cases/range_io.go)从种子和预定操作计算整份期望内容，覆盖区间外的保护字节。只检查逻辑数据，不推断物理预留或回收。各模式独立报告。直接 I/O 打开或读写返回 EINVAL、EOPNOTSUPP、ENOSYS，或 fallocate 返回 EOPNOTSUPP、ENOSYS 时记录具体调用与 errno，标为 BLOCKED，不回退到普通读写。合法区间调用返回 EINVAL、数据不符或同步错误仍会失败。受阻项不能满足发布必测要求。

[本地套件测试](../../internal/executor/range_io_integration_test.go)模拟两个挂载及其启动参数，使用实际配置、独立助手进程和临时文件，检查两批执行记录及清理。[反例](../../internal/cases/range_io_test.go)覆盖直接标志丢失、缓冲端意外启用直接 I/O、对齐证据缺失、短读、错误区间及实际文件中的单字节损坏。

**IO36 共享映射与并发截短。** [mapped-io 套件](../../configs/suites/data/mapped-io.yaml)沿用两端无缓存的 `range-buffered` 预设。启动时核验 FUSE 直接 I/O 和保留页缓存均已关闭。两项均进入全量和发布。原专项的局部覆盖、循环映射写仍保留，新增用例独立核对同步范围、解除映射和新开只读映射的内容。

| 正式用例 | 操作与验收 |
|---|---|
| [io.mmap_msync](../../internal/cases/definitions/io/mmap_msync.yaml) | A 建立四份有种子的独立底稿。4、16 KiB 由 A 映射写，8、32 KiB 由 B 映射写。对端先普通读旧版。写端用 MAP_SHARED 覆盖全文件，显式调用 msync(MS_SYNC)，解除映射并关闭。对端立即重开普通读到 EOF，关闭后再用全新只读共享映射读取。两次都核对同一 inode、长度和全量 SHA-256 |
| [io.mmap_truncate](../../internal/cases/definitions/io/mmap_truncate.yaml) | A 保持 32 KiB 可写共享映射，B 打开同一 inode。两端就绪后同时放行 A 的首 4 KiB 映射写及同步、B 截短至 16 KiB 及 fsync。两端都返回后才解除映射和关闭。A、B 分别用普通读与新映射检查 4 KiB 新数据和 12 KiB 原数据。屏障能证明截短发生在映射存活期间，不能证明两次内核调用在同一时刻执行 |

[控制端](../../internal/cases/mapped_io.go)按种子生成预期值。目标区间和字节数由用例确定。[助手](../../internal/drivers/posix/mapped_io_linux.go)限制角色、轮次及允许的操作，保留文件与映射的身份。正常流程不碰截短后的尾页，失败退出也释放映射和文件。[负向测试](../../internal/cases/mapped_io_test.go)包括 MAP_PRIVATE、MS_ASYNC、同步长度错误、未释放映射、普通读与新映射间的单字节损坏。

**IO36 能力观察。** 沿用[客户端专项](../../tools/client_matrix/README.md)的 `mapped_truncate`。同端对照必须触发 SIGBUS。跨端由独立子进程检查存活映射的前缀，再读 24 KiB 处的尾页。返回一个字节或收到 SIGBUS 均只记录观察结果。控制失败、异常信号、保留区损坏或清理失败均判失败。能力观察不计入 Go 发布必测。

**缓存场景如何选择改动方式。** 保持原有的操作顺序、配置和通过条件时，直接补充原用例的证据。需要改变预热顺序、挂载方式或独立报告失败原因时，优先复用执行器，在单独的配置或用例中验证。

| 编号 | 正式入口 | 判定与边界 |
|---|---|---|
| IO38 | [同端缓存](../../configs/suites/cache/local-invalidation.yaml) | 本地读模式把追加、覆盖、截短、删建、改名后复用旧名分为五项。每项先证明复读命中再修改。写回模式按五个独立文件逐一确认 stage 和本地加载，立即重开两次。改名后交替读取保留名和重建名，核对 inode、大小和内容。 |
| IO39 | [多代变更](../../internal/cases/generation_matrix.go) | 保留原 50 代静默终态对照。独立的五代用例在 N、L、W、R、H 下依次原地覆盖开头 4 KiB、O_TRUNC 重写、截短、删除重建、改名替换。每代发布后立即发起一次摘要读取，记录首开偏差。终态从发布时间计时，按 10 秒边界复核身份、摘要、长度和 EOF。冷端和复用原缓存目录重挂的读端复核末代。预读过的端不保证仍物理命中。 |
| IO40 | [选择后缀](../../internal/cases/definitions/cache/writeback_suffix.yaml) 和[原路径对照](../../configs/suites/cache/read-path.yaml) | 原配置分别验证无缓存、本地读、全局写回、远端和分层路径。新配置关闭全局写回，指定 `.txt:.yaml`。两个匹配文件暂存后两次本地加载。`.dat` 透写，首读只允许一份 VFS 载荷、一次完整填充，回源量为一份或计入独立填充的两份，复读必须本地加载。计数不足以归因时单列。 |

[40 集群实机记录](../client-test-migration/validation-40.md)保留首轮与复测。旧 [local_hot 和 stage_policy](../../tools/client_matrix/scenarios.py) 中的独立角色、改名和重挂仍可用于差异复核。

**本地试点。** [Go 驱动测试](../../internal/drivers/posix/basic_io_linux_test.go)使用种子 20261229，覆盖 IO04、05、07 的逐次重开变体。逐次重开时写调用 PwriteSync，读调用 ReadAt。IO06 单独保持读写 FD，每次顺序写 4 KiB，定位回读本段和下一段未修改内容，再检查顺序偏移。反例只改变一次返回的数据，后续真实读正常。该测试验证本机判据，不同主机缓存和直接 I/O 还需在集群验证。

**并发证据。** 在控制端同一单调时钟记录每个操作的发出和返回。需要三任务共同重叠时要求最大开始时刻小于最小结束时刻。只证明请求曾同时在途，不从不同主机的本地时间推断服务端同时执行。缺少重叠、身份、缓存归因时记 INCONCLUSIVE。已发现的数据错误仍为 FAIL。

**首次访问证据。** 区分操作返回、首读、窗口到期三个时刻。严格首读不得自动重试。普通终态沿用各 Case 的[一致性规则](../environment-yaml-configuration.md)，按有效配置取值。40 环境曾在[部分预读后立即重开](../cluster40-reopen-bug-20261229.md)连续 11 次读到旧前缀和新后缀。保留预读 64 KiB、覆盖 4 MiB、关闭旧 FD、立即重开及实际首差偏移。晚到的正确结果单独记录。

## 5. 缓存适用矩阵和运行安排

每行的目标缓存按下表选实际拓扑。N 为基础对照，按读写路径风险追加配置。目标组合没有正式 Case 时仍算缺口。组合的实际生效值以运行证据为准。

| 代码 | 条件 | 单端 / 双端 / 三端示例 | 额外证据 |
|---|---|---|---|
| N | 无客户端数据缓存 | `single.no-cache.stage-off`、`dual.no-cache.stage-off`、`triple.no-cache.stage-off` | 另记 stage、内核页缓存、direct 和元数据 TTL |
| L | 本地读缓存 | `single.local-read.stage-on`、`dual.local-read.stage-off`、`triple.local-read.stage-off` | 预热后测实际本地加载，区分页面命中与客户端缓存 |
| W | 本地写回 | 三种拓扑均可选 `local-writeback.all-suffixes` 后缀 | 证明真实 stage 写入、同步及排空时点。默认后缀另查 |
| R | 共享远端 | 三种拓扑均可选 `shared-remote.fill-on-write` 后缀 | 核实组绑定、填充方式与客户端增量。需要服务端证据时改用隔离组 |
| H | 分层缓存 | 三种拓扑均可选 `layered-cache` 后缀 | 分开验证本地、远端和后台预取，记录测量区间与请求字节数 |
| X | 混合拓扑 | `triple.writeback-plain-layered` | 按 A、B、C 各自的配置和访问顺序取证 |
| 默认 | 工具短测 | 配置文件默认挂载 | 保存工具版本、命令和有效挂载参数 |

查阅[单端](../../configs/profiles/topologies/single-client.yaml)、[双端](../../configs/profiles/topologies/dual-client.yaml)和[三端配置](../../configs/profiles/topologies/triple-client.yaml)。同一个文件读对和从指定缓存层读出是两个断言。对照[分层预取复测](../cluster40-layered-cache-20261229.md)与[干扰审计](../assertion-audit.md)，不能仅凭后台 GET 计数推断前台读取路径。

| 目的 | 建议安排 | 通过条件 |
|---|---|---|
| 冒烟与日常 | smoke 保留短顺序读写，regular 选小数据、固定种子的随机和混合测试及高风险历史复现 | 确认数据、返回值、覆盖范围、时序和清理。验收稳定后再调整实际清单 |
| 全量功能 | full 覆盖适用组合、跨界、三端交接、重挂及异常边界 | 按独立操作模型判定。release 仍由正式必测集推导 |
| 容量与性能 | 原大小矩阵、任务数、1G/20G/100G 及并发扩展按资源选跑 | 先验数据完整性。另记录带宽、IOPS、P99 延迟、基线、离散度和资源使用，无可比基线不下退化结论 |
| 稳定性 | 复用混合读写，循环换代、截短、恢复，按阶段保存种子与清单 | 每阶段内容正确，监测资源趋势、stage 积压、错误和挂载回收。保留首个异常 |

性能与稳定性[目录](../../configs/specials/README.md)仍在规划。独立[客户端专项](../../tools/client_matrix/README.md)有专用环境及资源要求，不能直接与普通 Runner 共享调度。任何性能数据都不能抵消内容校验失败。

## 6. 复核命令和后续模块模板

在仓库根目录用 Go 1.24 或以上版本执行。以下命令只使用本机临时目录、编译产物与离线计划。

```bash
work=$(mktemp -d)
runner="$work/dingofs-test-runner"
go build -o "$runner" ./cmd/dingofs-test-runner
python3 -m unittest discover -s tools -p test_check_scenario_design.py
python3 tools/check_scenario_design.py --runner "$runner"
go test ./internal/drivers/posix -run 'TestMappedIO|TestRangeIO|TestBoundaryIO|TestFilePattern|TestPublicationReads|TestRequestSize|TestClientIO|TestBasicIO|TestDeterministicIO' -count=1
go test ./internal/cases -run 'TestMappedIO|TestRangeIO|TestRandomMutation|TestBoundaryIO|TestFilePattern|TestPublicationReads|TestRequestSize|TestClientIO|TestBasicIO|TestPatternMatrix|TestIOIntegrity' -count=1
go test ./internal/executor -run 'TestFunctionalCases/^(io\.|data\.(seeded_truncate_mix|chunk_remote_first|size_boundary_transitions|truncate_append_handoff|held_reopen_first|fsync_open_sample|writeback_close_history))' -count=1
go test ./internal/executor -run 'TestMappedIOManagedSuite|TestRangeIOManagedSuite|TestRandomMutation|TestIOPattern|TestSharedPwrite|TestPwriteHistory' -count=1
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/basic-io.yaml --suite basic-io --strict-coverage --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/file-patterns.yaml --suite file-patterns --strict-coverage --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/client-io.yaml --suite client-io --strict-coverage --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/request-size.yaml --suite request-size --strict-coverage --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/request-size.yaml --suite large-requests --strict-coverage --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/consistency/publication-reads.yaml --suite publication-reads --strict-coverage --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/boundary-io.yaml --suite boundary-io --strict-coverage --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/random-mutation.yaml --suite random-mutation --strict-coverage --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/range-io.yaml --suite range-io --strict-coverage --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/mapped-io.yaml --suite mapped-io --strict-coverage --summary
python3 -B -m unittest discover -s tools/client_matrix
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/read-write.yaml --suite cache-file-io --summary
"$runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/data/concurrent-io.yaml --suite data-transitions --summary
```

离线检查会拒绝未知引用、遗漏的 io 模块 Case 或 client_io 入口、重复编号及缺失判据，并复核实际编译与正式计划。它不能证明两个实现检出同类错误。十二个独立套件预演分别选中 15 项、18 项、23 项、6 项、6 项、6 项、11 项、5 项、6 项、2 项、40 项和 47 项，不可相加推算新增覆盖。

**下一模块沿用同一行结构。** 先写“在哪种初态、哪个确认点，会漏掉什么错误”，再填角色、输入、操作、允许结果、反例、当前差异和建议执行范围。Go 参照与旧 ID 各自允许多值。新能力没有旧 ID 时留空，禁止借用相近用例冒充已实现。仅更换配置时优先扩展 Profile，改变观测时机或成功条件时独立验收。

旧入口退役前，在同版本、后端、角色和缓存初态下对跑，保存正常样本、单一错误样本、必要证据缺失样本及清理记录。记录新 Case、Profile、实际场景 ID、报告和未覆盖分支。出现差异时保留旧入口并说明原因。后续按[迁移复审](../client-test-migration/review.md)核查目录发布、同名删除及跨端身份。
