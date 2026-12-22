# 正常功能补测与 40 环境专项结果

## 第一批设计

本批使用 [publication.yaml](../../configs/suites/filesystem/publication.yaml) 的两个现有套件，增加 5 条用例、9 个唯一场景、30 个注册检查。沿用普通 Managed 客户端和现有缓存配置。无需故障工具、磁盘夹具或文件系统控制授权。

| 设计 | 可直接选测的 Case | 配置 | 能识别的反例 |
|---|---|---|---|
| F06 | [fs.open_offsets_eof](../../internal/cases/definitions/fs/open_offsets_eof.yaml) | 单端无缓存，stage 关 | 只读写入未报 EBADF，零长操作移动偏移，pread 改变顺序读位置，两个独立打开的描述符共享偏移，EOF 后仍返回数据或截断未生效 |
| D10 | [data.rename_held_write](../../internal/cases/definitions/data/rename_held_write.yaml) | 双端无缓存，stage 关 | 改名后原句柄写错对象，定位写破坏前后缀，同步后第二端仍能访问旧名，或新名指向不同 inode |
| M06 | [meta.publish_peer_changes](../../internal/cases/definitions/metadata/publish_peer_changes.yaml) | 三端无缓存，stage 关 | 第二端新增或删除未随目录发布，第三端旧根首查成功，目录清单正确但叶身份或内容错误 |
| D06 | [data.reopen_sample](../../internal/cases/definitions/data/reopen_sample.yaml) | 双端无缓存、本地读、共享远端填充 | 保留首次打开时的旧版、错读和打开错误，检查到期是否仍然错误 |
| D06 | [data.reopen_quiet](../../internal/cases/definitions/data/reopen_quiet.yaml) | 同上，另启会话 | 首次查询导致缓存修复，原本存在的终态问题只在静默对照中出现 |

## 开发自测

在仓库根目录执行下列预览。显式指定 Case 会展开匹配的配置，重复传入 `--case` 可合并选测。单独验证一个目标时只保留对应参数。需要真实挂载时将 `plan` 改成 `run` 并去掉 `--summary`。

```bash
./devtest plan --target 40-dingofs-DingoStore --managed \
  --case fs.open_offsets_eof --case data.rename_held_write \
  --case meta.publish_peer_changes \
  --case data.reopen_sample --case data.reopen_quiet --summary
```

开发自测可选范围从 164 条用例、274 个场景扩大到 169 条用例、283 个场景。全量计划从 335 项增至 344 项，发布必测从 320 项增至 329 项。原有执行项按套件、分组、角色配置、场景、检查摘要和隔离声明逐项核对。日常与冒烟仍为 75 和 14 项。

按 40 全量原始批次的 `initial_mounts` 求和，预计初始挂载由 253 次增至 265 次。D06 两条用例分别使用三种配置，每次新建双端会话，共增加 12 次挂载。这样可以避免采样组的首读干扰静默组。其余新增项沿用已有会话。该估计不含重试和运行期重挂，也不能直接换算为实际耗时。

## 读报告时注意

- F06 在同一 Linux 助手内保留两个独立文件描述符，直接检查系统调用返回值。通过已核验文件描述符重新打开并截断，避免按可能被替换的路径截断其他对象。
- D10 从始至终保留写端句柄，写端同步成功后开始计时。先确认写端内容，第二端在一致性窗口到期时同时核对新名、旧名、链接数和完整字节。
- M06 中 A 创建目录并记录身份，B 在同一实例内改写一项、排他新增一项、删除另一项。B 只能操作固定叶和已核验的目录。A 确认交接后改名，C 首次查旧根，10 秒后核对全树并复读。这里验证跨客户端资源归属，未模拟不同用户身份。需要 B 对目标目录具有正常写权限。
- D06 的两组都预热旧版并关闭。写端覆盖关闭后，以控制端收到成功响应为时间起点。采样组直接打开读取，不先查属性或重试。静默组不在窗口内访问读端目标。检查 `observations` 中的 `reopen/first` 和 `reopen/final`，按 Profile 对照时间、errno、长度和 SHA256。首读记录的是控制端调度时间与返回时间，无法给出远程系统调用的精确时刻。发起时已错过窗口则记无结论。现有契约只要求到期返回完整新版，首读为旧版单独保留诊断。

## 第一批 40 环境专项结果

2026-12-21 北京时间 12:01:15 至 12:07:37，[40-dingofs-DingoStore 专项报告](http://10.220.32.16:8890/view/executions/4ec979997590db85dfefacf798d4c7ee)记录 5 条用例、9 个场景全部通过。F06、D10、M06 各通过 1 项。M06 第三端首查旧名返回 ENOENT，新名存在，复查整棵树通过。18 个客户端全部释放，5 份子报告无清理错误，环境恢复 ready。6 分 22 秒包含专项独立准备与清理，不能直接计入全量增量。

D06 的两个用例分别使用独立会话。时间为控制端相对发布点的采样时间，V1 和 V2 分别为完整旧版和完整新版。

| 缓存配置 | 采样组首读 | 采样组窗口后 | 静默组窗口后首读 |
|---|---|---|---|
| 无缓存 | 1.48 ms V1 | 10054.76 ms V2 | 10049.24 ms V2 |
| 本地读 | 1.53 ms V1 | 10049.54 ms V2 | 10067.58 ms V2 |
| 共享远端 | 1.39 ms V1 | 10004.15 ms V2 | 10004.31 ms V2 |

三组均满足当前 10 秒窗口后的终态判据，但首读都未立即看到新版。两次采样之间没有连续观测，无法确定收敛耗时或归因于具体缓存层。

## 第二批实现与验收范围

- M14 加强现有 metadata.cross_client_manifest_10k。根据创建计划独立计算名称及内容摘要，写端和读端分别与期望比较，每 512 条及末尾不足一段的记录均有摘要。已在本地验证万文件流程及两端共同读错的反例。
- D14 为 data.writer_return 保留三端无缓存基线，新增 triple.local-writeback.all-suffixes。A、B、A 顺序写入并同步，C 逐代检查。已通过本地助手测试，写回配置的在线结果见下表。用例不判断每次写是否命中暂存。
- 第二批结束时全量 197 条用例、321 个场景、345 个执行项。发布必测 306 个场景、330 个执行项。开发可点选 169 条用例、284 条路由。日常和冒烟规模保持不变。

2026-12-21 12:30:07 至 12:42:28，[第二批 40 环境报告](http://10.220.32.16:8890/view/executions/bb06b2d31c52019e5956892bdf66a678)记录三个场景全部通过，专项耗时 12 分 21 秒。8 次挂载全部释放，3 个批次均无清理错误。

| 用例和配置 | 用例耗时 | 报告证据 |
|---|---:|---|
| M14 双端无缓存 | 499.35 秒 | 创建与发布 142.37 秒，双端扫描比对 308.66 秒，4 项检查通过 |
| D14 三端无缓存 | 55.03 秒 | A→B→A 交接步骤 30.43 秒，预读端和观察端最终重开通过 |
| D14 三端全后缀本地写回 | 54.88 秒 | 同一交接步骤 30.21 秒，预读端和观察端最终重开通过 |

M14 运行时间包含助手准备与回收等步骤外开销。对照 12 月 19 日 integrated 记录，创建与发布为 148.91 秒，扫描比对为 311.70 秒。此次两个步骤合计少 9.58 秒。两次负载不同，单次对比不能分离新增校验开销。扫描比对占本次用例耗时约 62%，后续可用相同集群负载、交替运行两版的方式复测。D14 验证写回配置下的内容发布，未采集每次写入的暂存命中证据。

复跑命令如下。

```bash
./devtest run --target 40-dingofs-DingoStore --managed --case metadata.cross_client_manifest_10k --case data.writer_return --keep-report
```

### D21 产品边界与同机独立实验

当前不支持两个客户端跨机器并发 O_APPEND 追加同一个文件。该场景从正常补测清单移除。同机三挂载实验不验证跨机器语义。实验仅通过本地校验和竞态检测，未进入开发自测或发布必测。使用同一主机上同一文件系统的三个独立 DingoFS 挂载，前两端每轮各用一次 write 追加一条 64 字节记录，共 64 轮。第三端在关闭后等待 10 秒检查记录总量、内容和各写端内部顺序。未观察到写调用时间区间重叠时标记跳过。调用重叠不能证明服务端同时处理。

```bash
DINGOFS_APPEND_A=/mnt/a DINGOFS_APPEND_B=/mnt/b DINGOFS_APPEND_C=/mnt/c \
  go test -tags realenv -run '^TestCrossMountAppend$' -count=1 -v ./tests
```

## 第三批跨端边界验证

新增 4 条用例和 16 个注册检查，沿用 data-transitions。无缓存三端执行全部 4 条，全后缀本地写回三端执行 3 条。两个配置分批挂载，每个批次内串行，每条用例有独立目录。原 345 个执行项的用例、配置、检查契约和隔离声明保持不变。

| 设计组和用例 | 交接过程 | 关键判据 |
|---|---|---|
| D03 [data.shrink_sparse_patch](../../internal/cases/definitions/data/shrink_sparse_patch.yaml) | A 将 16 KiB 文件截短至 4097 字节，再从偏移 12291 写 257 字节 | B 和 C 读到 12548 字节，旧前缀不变，中间 8194 字节全部为零，尾部逐字节匹配 |
| D04 [data.seam_handoff](../../internal/cases/definitions/data/seam_handoff.yaml) | A 跨 4 MiB 位置写 4096 字节，B 核验第一版后覆盖中间 1025 字节 | A、B、C 核对整文件，第二次覆盖区、两侧第一版和外部原始字节均正确 |
| D14 [data.empty_peer_rewrite](../../internal/cases/definitions/data/empty_peer_rewrite.yaml) | A 清零，B、C 先确认空文件，B 再写 513 字节 | 旧写端和两读端检查新内容、长度、EOF，旧尾部不可见 |
| M16 [data.linked_name_reuse](../../internal/cases/definitions/data/linked_name_reuse.yaml) | B 预读原名和硬链接，A 删除原名并等长重建 | B、C 确认两名各自链接数为 1，别名保留原 inode 和内容，重建名称指向新 inode 和新内容 |

上述场景在发布窗口后检查可见结果。D03 检查逻辑空洞，未测物理占用。D04 使用固定偏移，实际分块大小需要结合客户端配置判断。M16 的旧 inode 在整个重建过程中仍有别名持有。

```bash
./devtest plan --target 40-dingofs-DingoStore --managed \
  --case data.shrink_sparse_patch --case data.seam_handoff \
  --case data.empty_peer_rewrite --case data.linked_name_reuse --summary
```

### 第三批 40 环境结果

2026-12-21 12:43:50 至 12:49:31，[第三批 40 环境报告](http://10.220.32.16:8890/view/executions/647ec944bcc8f15bea91fb409fb6d415)记录 7/7 通过，运行器计时 340.914 秒。两个批次各准备 3 个客户端，6 次挂载全部释放，无清理错误，集群回到 ready 且未持锁。

| 用例 | 三端无缓存 | 三端本地写回 |
|---|---:|---:|
| data.shrink_sparse_patch | 24.75 秒 | 24.76 秒 |
| data.seam_handoff | 40.40 秒 | 38.39 秒 |
| data.empty_peer_rewrite | 35.27 秒 | 34.63 秒 |
| data.linked_name_reuse | 44.87 秒 | 未选取 |

表中为用例执行时间。专项总耗时还包含客户端准备和回收等开销。第三批在全量计划中沿用第二批已有的无缓存和写回批次，不增加新的挂载配置。每个配置只有一次样本，不能据此判断写回性能。

### 三批覆盖汇总

三次专项分别通过 9、3、7 个场景，合计 84 次运行时检查全部通过，32 次挂载全部释放。逐项核对三批报告的场景 ID、用例定义摘要和检查契约摘要，均与矩阵 `ac72bc38f2f4c40778d9b96de8c7a12fb11fc3aad15c938c3fc00103a91e1f83` 一致。按报告内计时相加为 24 分 23 秒，不含批间开发和等待。三批共选中 11 条不同用例，其中 9 条新增，2 条扩展了已有检查或配置。相对 192 条用例、311 个场景的历史基线，本次增加 9 条用例、17 个唯一场景、47 个注册检查。19 次场景实测包含已有的万文件和三端无缓存写端交接两个基线。

第三批结束时共 201 条用例、1746 个注册检查、328 个唯一场景和 352 个执行项。开发入口可选 173 条用例、291 条场景路由。日常回归仍为 75 项，冒烟仍为 14 项。发布必测 313 个场景共 337 项，本轮仅执行补测专项。

[设计清单](scenarios.csv)的 88 组中 80 组已有实现，47 个 P0 组均有实现。第三批扩大了已有组的边界验证，未增加设计组数量。剩余 8 组分开跟踪。

- F12、F13、F14 需要配额控制、回收条目精确恢复和预热完成证据。
- F21 需确认跨挂载锁约定。D21 跨机器并发追加不支持。M26 需要独立身份、测试组和可控 umask。
- D24 保持观察，D30 列入独立异常专项。两者均未进入本轮普通挂载测试。

## 第四批创建权限与跨端身份映射

2026-12-21 在 40 环境执行普通双端无缓存专项。使用固定文件系统 `dingofs-main-auto`，不改变用户、组、文件系统或挂载配置。

| 设计组与用例 | 本次实际检查 | 复跑用例耗时 |
|---|---|---:|
| M26 [metadata.creation_mask](../../internal/cases/definitions/metadata/creation_mask.yaml) | 普通父目录下按 0666、0777 创建文件和目录。0022 产生 0644、0755，0077 产生 0600、0700。两端核对对象身份、各自视图下的 UID/GID、实际文件读取和目录列举 | 13.69 秒 |
| M20 [metadata.alias_permission](../../internal/cases/definitions/metadata/alias_permission.yaml) | 从原名收紧权限，从别名恢复。两个名称始终同 inode 且链接数为 2，实际写打开均按允许、拒绝、允许变化 | 34.38 秒 |
| M03 [metadata.replace_permission](../../internal/cases/definitions/metadata/replace_permission.yaml) | 等长私有源覆盖已预读的公开目标。旧名消失，目标继承源 inode、0400 和完整源内容。恢复 0644 后再次核对 | 33.97 秒 |

[首轮 0/3](http://10.220.32.16:8890/view/executions/fd48a742a848ee32f8bd79d6eb395e70)暴露了用例的身份假设错误。node40 和 node41 的登录名和主组名均为 dingofs，数字 ID 分别为 1005:1005、1003:1003。只读查询确认该文件系统启用了 `enable_uid_gid_map`。同一个 inode 在两端呈现各自本地的 ID。首轮用例要求两端数值相同，因此提前失败。

[修正后 3/3](http://10.220.32.16:8890/view/executions/752f4b057529341034ef4b0124f4bdf5)在 14:03:46 启动，计时 108.676 秒。15 次检查通过，两次专项各释放 2 个挂载，无清理错误。两条权限变更用例共做 9 次无截断只写打开，6 次允许，3 次返回 EACCES。打开后直接关闭，没有写入数据。

预期身份来自两端助手的登录名和主组名。相同用户名和组名按映射属主验证，要求本地 ID 与各自挂载视图一致。同名异号且禁用映射的环境不适用这一预期。独立非属主分支要求非特权用户、不同账号和数字身份、读端不属于写端主组，检查私有资源拒读及恢复。该分支本轮仅在本地模拟验证。M26 保留部分覆盖，尚缺补充组变更与 setgid 目录继承。创建专用助手在创建后恢复 umask，避免常规创建逻辑的 chmod 修正影响结果。

复跑命令如下。

```bash
./devtest run --target 40-dingofs-DingoStore --managed --keep-report \
  --case metadata.creation_mask --case metadata.alias_permission --case metadata.replace_permission
```

四批与[当前矩阵](../generated/functional-coverage.md)匹配的专项报告覆盖 14 条用例、22 个唯一场景、99 次运行时检查。本次只执行第四批专项，前三批沿用已核实的报告。当前开发入口可选 176 条用例、294 条场景路由。冒烟仍为 14 项，日常仍为 75 项。

## 第五批改名与页内并发写

三条用例复用 `data-transitions` 的三端无缓存与三端全后缀本地写回配置。每个配置按顺序运行三条用例，使用相互独立的目录。A 创建原始数据，B 先读过全部基线，C 在最终发布窗口结束后首次按名读取。A、B、C 都核对文件长度和完整字节。

| 设计组及用例 | 核心判据 |
|---|---|
| M03 [data.replace_linked_pair](../../internal/cases/definitions/data/replace_linked_pair.yaml) | 源和目标各有一个硬链接。改名覆盖后旧源名须返回 ENOENT，目标与源别名应共同指向源 inode，链接数为 2。旧目标别名仍指向原 inode，链接数降为 1，保留原始字节。 |
| D12 [data.rotate_then_patch](../../internal/cases/definitions/data/rotate_then_patch.yaml) | A 经临时名交换两个等长文件，B 确认两个路径的 inode 和内容均已交换。A 从偏移 3967 写 259 字节，三端只应在对应对象上看到修改，临时名须消失。 |
| D19 [data.same_page_writes](../../internal/cases/definitions/data/same_page_writes.yaml) | 8 个 8192 字节文件各执行一轮双端定位写。区间为 [127,1664) 和 [1665,3456)，偏移 1664 的保护字节、外围及后一页必须保留。两端每轮必须完整写入，至少一轮请求时间区间重叠。 |

M03 和 D12 验证发布后的名称、身份与内容。D12 的三步改名允许中间状态，未要求交换过程具备单次原子操作语义。D19 的重叠判据取控制端发起和完成请求的时间，不能确定服务端的调度顺序。写回配置验证可见结果，不单独断言缓存命中或暂存量。

专项复跑命令如下。

```bash
./devtest run --target 40-dingofs-DingoStore --managed --keep-report \
  --case data.replace_linked_pair --case data.rotate_then_patch --case data.same_page_writes
```

### 第五批 40 环境结果

2026-12-21 14:13:09 至 14:18:04，[第五批专项报告](http://10.220.32.16:8890/view/executions/744a3c66b5835ba0015e0037113f4b8f)记录 6/6 通过，24 次检查全部通过。运行器总计 295.096 秒，包含两个批次的客户端准备与清理。6 次挂载均已释放，集群恢复 ready 且未持锁。

| 用例 | 三端无缓存 | 三端本地写回 |
|---|---:|---:|
| data.replace_linked_pair | 34.73 秒 | 35.35 秒 |
| data.rotate_then_patch | 35.91 秒 | 34.62 秒 |
| data.same_page_writes | 27.40 秒 | 26.76 秒 |

按文件名关联两端的定位写日志，检查每轮返回字节数，并取两次请求中较早的完成时刻减去较晚的开始时刻。无缓存 8/8 轮重叠，重叠时间 43.782 至 62.687 毫秒。本地写回 8/8 轮重叠，重叠时间 9.589 至 49.784 毫秒。单轮专项无法评估长期故障概率。

五批与当前矩阵匹配的通过报告合计覆盖 17 条用例、28 个唯一场景、123 次运行时检查。已按场景 ID、定义摘要和契约摘要核对。第五批新增 3 条用例、6 个场景，加深 3 个已有 P0 组的覆盖。开发入口可选 179 条用例、300 条场景路由，日常 75 项、冒烟 14 项保持不变。

## 第六批　连续覆盖、截短扩展和硬链接双路径

| 设计 | 用例 | 操作与判定 |
|---|---|---|
| F15 | [cache.refresh_local_cycles](../../internal/cases/definitions/cache/refresh_local_cycles.yaml) | 双端本地读缓存。A 写入 64 KiB，连续等长覆盖两次，删除并立即同名重建，再覆盖一次。B 在各代发布窗口后直接读两次，每次校验完整内容和长度，首读要求对象回源，复读要求本地命中。 |
| D03 | [data.truncate_patch_cycles](../../internal/cases/definitions/data/truncate_patch_cycles.yaml) | 将 8192 字节文件截到 4097 字节再扩回，在偏移 3967 写 259 字节。B 验证后截到 2047 字节再扩回，在偏移 6143 写 259 字节。检查首轮补丁和旧尾全部消失，新补丁外的扩展区全零。 |
| M16 | [data.alias_patch_refresh](../../internal/cases/definitions/data/alias_patch_refresh.yaml) | B 预读硬链接两名。A 经别名在偏移 3840 写 512 字节，B 双路径复验。A 经原名在偏移 3968 写 512 字节。检查同一 inode、两条链接、第一次写入保留的 128 字节和重叠区域的最终内容。 |

D03、M16 均在三端无缓存及三端全后缀本地写回下运行。A 是写端，B 读过中间版本，C 仅在终态首次打开。三端均核对内容、大小和 EOF。这里的首次打开只描述访问顺序，无法推断缓存命中或写回暂存。只有 F15 独占观测客户端计数器，测量窗口不与其他用例并发。

```bash
./devtest run --target 40-dingofs-DingoStore --managed \
  --case cache.refresh_local_cycles --case data.truncate_patch_cycles \
  --case data.alias_patch_refresh --keep-report
```

### 第六批 40 环境结果

2026-12-21 14:28:36 至 14:35:00，[第六批专项报告](http://10.220.32.16:8890/view/executions/0dbfda3d192d0e7f750e8dcdf40a1b04)记录 5/5 通过，41 次检查全部通过。总耗时 383.948 秒，8 次挂载和 8 个客户端均已释放，环境恢复 ready 且未持锁。

| 配置 | 五代覆盖重建 | 截短扩展交替写 | 硬链接双路径写 | 客户端准备 |
|---|---:|---:|---:|---:|
| 双端本地读 | 68.59 秒 | — | — | 40.41 秒 |
| 三端无缓存 | — | 34.71 秒 | 45.19 秒 | 40.13 秒 |
| 三端本地写回 | — | 34.62 秒 | 45.37 秒 | 28.24 秒 |

五代共比对 640 KiB，首读每次仅对象读取增加 64 KiB，复读每次仅本地读取增加 64 KiB。[逐代路径判据](cache-refresh.md)使用客户端计数器。三批准备累计 108.78 秒，约占专项总耗时 28.3%。各用例耗时含发布等待，总耗时另含准备、回收、批次切换及报告处理。

六批通过记录按场景 ID、用例定义及契约摘要和当前矩阵比对，共 20 条用例、33 个唯一场景、164 次运行时检查。本批加深三个已有设计组，未改变已实现组数。当前开发入口可选 182 条用例、305 条场景路由，日常 75 项、冒烟 14 项保持不变。

## 第七批　共享远端和分层缓存五代失效

A 在同一路径依次写入初版、等长覆盖、缩短为一半、删除后立即同名重建为原长、再次等长覆盖。默认长度依次为 64、64、32、64、64 KiB。每次发布后等待 10 秒，再由 B 重新打开并直接读两次，每次逐字节比对当前版本。第 3 代检查旧尾消失，第 4 代检查恢复原长且不返回旧文件内容，第 5 代检查重建后的文件仍能正常更新。

| 设计及用例 | Profile | 每代首读 | 每代复读 |
|---|---|---|---|
| F16 [cache.refresh_remote_cycles](../../internal/cases/definitions/cache/refresh_remote_cycles.yaml) | dual.shared-remote.fill-on-write | 远端命中 | 远端命中 |
| F19 [cache.refresh_layered_cycles](../../internal/cases/definitions/cache/refresh_layered_cycles.yaml) | dual.layered-cache | 远端命中 | 本地命中 |

两个批次各自在独占窗口借用已有缓存组。判定使用 B 端直接读取前后的客户端指标差值，混入其他读取路径不能通过。这里不统计共享组总容量，不推断服务端物理磁盘访问，也不判断 10 秒发布窗口内的瞬时可见性。

```bash
./devtest run --target 40-dingofs-DingoStore --managed \
  --case cache.refresh_remote_cycles --case cache.refresh_layered_cycles --keep-report
```

### 第七批 40 环境结果

2026-12-21 14:39:16 至 14:43:03，[第七批专项报告](http://10.220.32.16:8890/view/executions/3599b36fc46cd47c7faa2197ce623b25)记录 2/2 通过，50 项检查全部通过，总耗时 226.806 秒。4 次挂载和 4 个客户端均已释放，环境恢复 ready 且未持锁。

| 配置 | 客户端准备 | 用例执行 | 客户端实际读取路径 |
|---|---:|---:|---|
| 共享远端 | 29.04 秒 | 65.38 秒 | 10 次远端命中，576 KiB |
| 分层 | 30.82 秒 | 70.40 秒 | 5 次首读远端、5 次复读本地，各 288 KiB |

20 次直接读取均未增加对象读取量和远端未命中计数。每次读取的目标路径字节增量与该代长度一致。七批通过记录已按场景 ID、定义摘要、契约摘要与当前矩阵核对，共 22 条用例、35 个唯一场景、214 次运行时检查。开发入口可选 184 条用例、307 条场景路由，日常 75 项、冒烟 14 项。

## 第八批　M26 组权限掩码和 setgid 继承

A 在用例私有目录内创建 0666 文件与 0777 目录，分别使用 umask 0002 和 0027，创建后不再修正子项权限。A 立即检查，B 等待 10 秒后通过另一挂载检查 inode、类型、属主、主组、权限、文件内容及目录访问。setgid 位从 stat 单独采集。

| 用例 | 父目录 | 文件权限 | 子目录权限 |
|---|---|---|---|
| [metadata.group_mask](../../internal/cases/definitions/metadata/group_mask.yaml) | 0755 | 0664、0640 | 0775、0750 |
| [metadata.setgid_directory](../../internal/cases/definitions/metadata/setgid_directory.yaml) | 2755 | 0664、0640 | 2775、2750 |

40 和 41 的 dingofs 账号主组相同，数字 UID/GID 分别为 1005 和 1003。两端只加入自己的主组。因此本次可以验证映射属主访问及特殊权限位，不能区分新对象的 GID 来自父目录还是创建者主组。补充组成员访问及不同父组继承仍需独立测试身份，M26 保留部分覆盖。

```bash
./devtest run --target 40-dingofs-DingoStore --managed --keep-report \
  --case metadata.group_mask --case metadata.setgid_directory
```

### 第八批 40 环境结果

2026-12-21 14:51:50 至 14:52:46，[第八批专项报告](http://10.220.32.16:8890/view/executions/aedbf668b6cf984970ef9ad0a29fd7d6)记录 2/2 通过，10 项检查全部通过。普通父目录场景耗时 14.65 秒，setgid 场景耗时 13.74 秒。双端无缓存共用一个批次，总耗时 55.879 秒，2 个客户端及挂载均已释放，环境恢复 ready 且未持锁。

八批通过记录按场景 ID、定义摘要和契约摘要核对，共 24 条用例、37 个唯一场景、224 次运行时检查。此处统计仅覆盖新增专项及相关复验。

## 第九批　文件生命周期与双端写入

每项在三端无缓存和全后缀本地写回各执行一次。A 创建 8192 字节基线，B 预读。终态等待发布窗口后 A、B、C 分别重开，校验完整内容、EOF 和 stat 长度。除 D14 外，C 仅在终态首次打开。

| 设计及用例 | 操作和判断依据 |
|---|---|
| D19 [data.shrink_prefix_race](../../internal/cases/definitions/data/shrink_prefix_race.yaml) | 8 个独立文件。A 截到 4097 字节，B 同时写入 [3583,4096)。检查保留区、补丁及新 EOF 前的单字节。两种操作顺序均有相同终态。 |
| M03 [data.replace_alias_race](../../internal/cases/definitions/data/replace_alias_race.yaml) | B 先核对源、目标和目标硬链接。A 改名覆盖目标时，B 通过硬链接写入跨页补丁。目标名应指向源 inode，补丁只出现在保留的旧目标上，源名消失。 |
| D11 [data.recreate_dual_write](../../internal/cases/definitions/data/recreate_dual_write.yaml) | A 持旧 FD 删除重建，B 确认新 inode。A 经旧 FD、B 经新路径在相同偏移并发写不同内容，重复四轮。每轮检查两个对象的完整内容，旧 FD 关闭后再检查新对象。 |
| D14 [data.sliding_handoff](../../internal/cases/definitions/data/sliding_handoff.yaml) | A、B、A、B 依次写 769 字节，起点每轮移动 257 字节。前三轮均由下一写端和 C 验证，终态保留前三段各 257 字节与末段完整内容。 |

并发项要求至少一轮控制端请求时间区间重叠。事件日志只能证明请求同时在途，无法确定 MDS 内部执行次序。写回配置下检查数据和文件身份，未测量缓存命中率。

```bash
./devtest run --target 40-dingofs-DingoStore --managed --keep-report \
  --case data.shrink_prefix_race --case data.replace_alias_race \
  --case data.recreate_dual_write --case data.sliding_handoff
```

### 第九批 40 环境结果

2026-12-21 15:10:21 至 15:16:55，[第九批专项报告](http://10.220.32.16:8890/view/executions/5417c544de1461ed2720967a66c5082f)记录 8/8 通过，32 项检查全部通过。总耗时 393.45 秒，其中客户端准备累计 51.76 秒。6 个客户端与挂载均已释放，环境恢复 ready 且未持锁。

| 用例 | 三端无缓存 | 三端本地写回 |
|---|---:|---:|
| data.shrink_prefix_race | 27.21 秒 | 26.30 秒 |
| data.replace_alias_race | 35.55 秒 | 34.67 秒 |
| data.recreate_dual_write | 36.95 秒 | 35.15 秒 |
| data.sliding_handoff | 56.01 秒 | 55.28 秒 |

按客户端事件配对，用较早完成时刻减去较晚开始时刻。两种配置的截短与写入均为 8/8 轮重叠，改名覆盖与别名写为 1/1，旧 FD 和新路径写为 4/4。无缓存重叠时间 2.946 至 117.952 毫秒，本地写回 2.412 至 10.240 毫秒。另核对两种配置的四代交接顺序均为 A、B、A、B，每次完整写入 769 字节。

九批通过记录按场景 ID、定义摘要和契约摘要核对，共 28 条用例、45 个唯一场景、256 次运行时检查。开发入口可选 190 条用例、317 条场景路由，日常 75 项、冒烟 14 项。

## 第十批　远端缓存跨端复用与同名文件隔离

每项使用两个独立挂载。常驻组借用现有服务，临时组每个用例申请一个成员并在结束后回收。所有批次串行，变化量以实际读端的客户端计数为准。使用相同功能对比两类缓存组时，两次执行使用各自的文件，无法据此判断同一对象在两个组之间的可见性。

| 设计及用例 | 配置 | 关键断言 |
|---|---|---|
| F16 [cache.remote_lazy_reuse](../../internal/cases/definitions/cache/remote_lazy_reuse.yaml) | 常驻组，按需填充 | A 写入时观察对象存储写入且无主动远端填充，B、A 两个挂载先后完整读取，客户端远端 Get 成功。 |
| F16 [cache.remote_node_reuse](../../internal/cases/definitions/cache/remote_node_reuse.yaml) | 临时组，按需填充 | 额外要求独占节点上 B 冷读未命中并回源，A 热读命中且后端 GET 次数及字节增量均为零。 |
| D15 [cache.remote_peer_handoff](../../internal/cases/definitions/cache/remote_peer_handoff.yaml) | 常驻组、临时组，写入填充 | A 写后 B 预读，B 同步覆盖前 4 KiB，A 读整个文件后等长重写，B 再读。每次读取均检查内容和远端路径。 |
| F16 [cache.remote_path_isolation](../../internal/cases/definitions/cache/remote_path_isolation.yaml) | 常驻组、临时组，写入填充 | 左右目录中创建同名等长文件，预读后只改左侧。右侧应保持原文，左侧两次均为新版。 |
| F19 [cache.layered_path_isolation](../../internal/cases/definitions/cache/layered_path_isolation.yaml) | 本地读与常驻远端组 | 两文件首读及左侧更新后首读走远端，右侧未改的复读和左侧新版复读走本地。 |

```bash
./devtest run --target 40-dingofs-DingoStore --managed --keep-report \
  --case cache.remote_lazy_reuse --case cache.remote_node_reuse \
  --case cache.remote_peer_handoff --case cache.remote_path_isolation \
  --case cache.layered_path_isolation
```

### 第十批首轮记录与判定修正

[首轮记录](http://10.220.32.16:8890/view/executions/817ec1376e83e09a63ece5e089fbc36f)保留两项通过、一项失败和一项未判定。首轮仍在运行时更新了临时组套件，旧执行器无法解析新增的节点用例，余下三项未启动。已逐批核对首轮 6 个客户端与挂载全部释放，环境恢复 ready 且未持锁。

- 初版用客户端未命中判断缓存节点冷读。DingoFS 的 `src/blockcache/remote/remote_cache.cc` 中，`RemoteCache::Get` 在远端调用成功时累计 hits，失败时累计 misses。成员成功回源也可能表现为客户端命中。常驻组只验客户端路径，独占组额外使用成员的冷热及后端 GET 指标。
- 分层场景首次读取左侧后，在右侧首读前检测到后台填充，缓存写入量和对象读取量均增加 65536 字节，结果未判定。修订后在相邻两次远端首读之间等待本地填充计数稳定，再开始独立测量。未重放直接读取，计数器重置或无法稳定仍不计通过。

### 第十批 40 环境完整复验

2026-12-21 15:35:04 至 15:47:40，[完整复验报告](http://10.220.32.16:8890/view/executions/e7f7a18de46d48b4826630c319cf4ab3)记录 7/7 通过，71 项检查全部通过，耗时 755.129 秒。12 个客户端、12 个挂载与 3 个不同临时组均确认释放，环境恢复 ready 且未持锁。

| 测试 | 常驻组用例耗时 | 临时组用例耗时 |
|---|---:|---:|
| 按需读取，临时组另查节点 | 18.21 秒 | 19.93 秒 |
| 交替写后对端读 | 37.94 秒 | 37.11 秒 |
| 两目录同名文件 | 41.74 秒 | 40.19 秒 |
| 两目录同名文件，分层读取 | 42.54 秒 | — |

逐次核对 25 次直接读取，其中 23 次从远端服务成功读取，2 次本地读取。独占节点在 B 端首次读取 64 KiB 时出现 2 次未命中和 3 次后端 GET，合计 128 KiB。随后 A 端复读时节点命中 2 次，未命中和 GET 增量均为零。这证明本次同组跨端复用。单次采样尚不足以解释冷读的额外后端流量。

三个临时组批次分别耗时 137.37、184.54、158.85 秒，合计 480.76 秒，约占本次专项的 63.7%。其中用例自身合计 97.23 秒，其余时间包括客户端和缓存组准备、回收及批次管理。评估复用收益时应保留冷读的空缓存前提、节点身份与静默窗口检查。

十批通过记录按场景 ID、定义摘要及契约摘要核对，共 33 条用例、52 个唯一场景、327 次运行时检查。开发入口可选 195 条用例、324 条场景路由，日常 75 项、冒烟 14 项。

## 第十一批 · 跨层移动、大小文件换名与跨缓存组隔离

```bash
./devtest plan --target 40-dingofs-DingoStore --managed --case data.deep_tree_move --case data.mixed_seam_swap --case cache.remote_group_isolation --summary
./devtest run --target 40-dingofs-DingoStore --managed --case data.deep_tree_move --case data.mixed_seam_swap --case cache.remote_group_isolation --keep-report
```

| 用例 | 核验内容 | 三端无缓存 | 三端本地写回 |
|---|---|---:|---:|
| M05 · [data.deep_tree_move](../../internal/cases/definitions/data/deep_tree_move.yaml) | A 移动文件，B 预读，再跨层移动目录树。A、B、C 核对旧根消失、两层目录和文件的 inode、类型、权限及文件内容 | 36.39 秒 | 34.93 秒 |
| D04 · [data.mixed_seam_swap](../../internal/cases/definitions/data/mixed_seam_swap.yaml) | 257 字节与 4 MiB + 8 KiB 文件换名，核对 inode 后改写小文件最后一字节和大文件从 4 MiB 前 255 字节开始的 513 字节，检查完整数据和 EOF | 54.74 秒 | 49.36 秒 |

表内为用例耗时。两个批次分别耗时 125.85、143.20 秒，其中客户端准备分别为 23.47、49.02 秒。各用例在同一客户端组内串行运行。

F16 · [cache.remote_group_isolation](../../internal/cases/definitions/cache/remote_group_isolation.yaml) 使用固定文件系统，两个挂载读取同一版本的 64 KiB 文件。A 借用已有共享组并开启写填充，B 只接入新建的单成员缓存组并按需填充。仅临时组授予成员控制权限。该场景全局独占，独占节点计数用于判定回源，共享组总容量和全局计数不参与断言。

[40 环境专项报告](http://10.220.32.16:8890/view/executions/1102f1193930658e0206fd004a952538)记录 5/5 个场景通过，26/26 项检查通过，用时 7 分 04.582 秒。8 次挂载全部释放，临时组释放成功。启动参数确认 A 使用 `client-gn-auto`，B 使用 `go-auto-joint-normal-49b00542fab931a7a54cd30b63ec3db8`。

- A 对象写入和远端填充分别增加 65,536 字节，直接回读内容正确。
- B 两次直接读取均在客户端记录远端读取 65,536 字节。独占节点首次读 0 命中、2 次未命中、3 次后端 GET 共 131,072 字节。复读 2 次命中、0 次未命中、0 次后端 GET。次数和字节数是本次观测值，断言允许后端读放大。
- 缓存批次 138.34 秒，用例本身 22.44 秒。其余时间包括资源准备、回收和调度。当前验证方向为共享组写填充到独占组读，未验证反向、跨组淘汰和容量隔离。

十一批通过记录按场景 ID、定义摘要和契约摘要复核，累计 36 条用例、57 个唯一场景、353 项运行时检查。当前开发入口可选 198 条用例、329 条路由，日常 75 项、冒烟 14 项。本次仅执行新增场景。

## 第十二批 · 七个核心方向的正常链路

本批从已有断言中找缺口，给混合挂载和缓存容量增加专项，沿用同一个文件系统。未扩大跨缓存组矩阵、日常和冒烟范围。

| 方向 | 既有验证 | 本批新增断言 |
|---|---|---|
| 多客户端一致性 | D14 同模式双写交接 | [data.mixed_tail_handoff](../../internal/cases/definitions/data/mixed_tail_handoff.yaml) 由无缓存端扩尾，再由写回端跨原 EOF 局部改写，三端均须保留两侧新数据 |
| 写回生命周期 | D07 同步后保持打开 | [data.sync_rename_close](../../internal/cases/definitions/data/sync_rename_close.yaml) 在 fsync 后、close 前由 B 读取并记录 inode，关闭改名后三端核对身份和字节。观察关闭后的行为，未单独跟踪 FUSE flush 回调 |
| 多级缓存 | F19 同一写端连续发布 | [cache.layered_peer_handoff](../../internal/cases/definitions/cache/layered_peer_handoff.yaml) 双端交换读写角色，核对三代远端读和复读的本地与远端字节 |
| 大文件 | D04 单一边界覆盖及截短 | [data.sparse_double_seam](../../internal/cases/definitions/data/sparse_double_seam.yaml) 在 64 MiB、4 MiB 前 255 字节逆序写入 513 字节，三端校验完整 SHA-256、空洞补零、边界保护字节及 EOF。偏移固定，未自动探测集群块大小 |
| 元数据缓存 | M01 创建与改名发布 | [data.negative_alias_publish](../../internal/cases/definitions/data/negative_alias_publish.yaml) 先查别名不存在并预热原名、目录和权限，再建立硬链接并经别名将权限从 0664 改为 0644，核对目录集合、inode、链接数和两名权限 |
| 分布式缓存 | S03 多目录配置、F18 冷热读 | [cache.joint_remote_capacity_cycle](../../internal/cases/definitions/cache/joint_remote_capacity_cycle.yaml) 验证独占节点实际容量、逐个入缓存、受限占用和淘汰后的回源及再命中 |
| 文件系统语义 | M16 硬链接和同名重建 | [data.held_alias_rename](../../internal/cases/definitions/data/held_alias_rename.yaml) 持有 FD，删除原名并改名剩余别名，再经原 FD 跨页写，关闭后仅新路径保留原 inode 和更新 |

### 复跑新增项

```bash
./devtest run --target 40-dingofs-DingoStore --managed --keep-report \
  --case data.mixed_tail_handoff --case data.sync_rename_close \
  --case data.sparse_double_seam --case data.negative_alias_publish \
  --case data.held_alias_rename
./devtest run --target 40-dingofs-DingoStore --managed --keep-report \
  --case cache.layered_peer_handoff --case cache.joint_remote_capacity_cycle
```

### 40 环境证据

[首轮报告](http://10.220.32.16:8890/view/executions/6e7a19158bd89a25a6f5722b956fc5f6)中三端混合挂载 5 项全部通过，A 本地全后缀写回、B 无缓存、C 本地读加共享远端。五项依次为 42.8、34.9、48.6、38.3、25.1 秒。首轮另有一条双端分层用例首次复读失败，磁盘异步填充尚未完成。改为仅轮询计数，实际复读仍只执行一次。

[第二轮报告](http://10.220.32.16:8890/view/executions/03dc29eddf6154fffeec67a83a8338d9)中等待局部覆盖后的整文件填充超时。核查两个客户端的退出记录、进程与挂载后按运行 ID 恢复环境。局部覆盖只有 4096 字节，因此复读要求本地读取至少 4096 字节，剩余允许共享组命中，合计覆盖载荷。客户端计数只能验证字节总量，无法把某个计数归属到具体偏移。内容另做逐字节比对。

[缓存专项复测](http://10.220.32.16:8890/view/executions/4aedea1f673047c1be4320ccb4d0f8bb)中分层交接通过。三代首读均为远端 64 KiB。初版和整文件重写后的复读均为本地 64 KiB，局部写后的复读为本地 4 KiB 加共享组 60 KiB。六次读取均未发生客户端对象 GET。

同一轮的容量初测使用 512 KiB 文件，第二次读取仍有节点回源。与节点报告的 `main-1c98d6ee1` 对应的代码在 `src/cache/local/disk_cache_manager.h` 设置 32 个分片，`disk_cache_manager.cc` 按分片执行容量清理。2 MiB 对应的分片预算只有 64 KiB，因此将单文件缩小到 32 KiB，保留超过总容量的压力要求。

[容量专项复测](http://10.220.32.16:8890/view/executions/b3dc9852f01366efec43079c99ea46a1)使用 72 个 32 KiB 的不同文件。运行时容量为 2,097,152 字节。冷读和紧接着的热读逐个验证，累计读入 2.25 MiB 后，独占成员的使用量为 1,605,632 字节。再次探测之前已热的文件，观察到未命中回源，再读命中且无回源。该结论适用于当前配置，未推断特定淘汰算法、顺序或瞬时容量峰值。未改变共享组的配置或数据清理策略。

最终 146 个节点读取窗口全部通过。最后一次回源为 1 次 GET、32,768 字节，随后 1 次命中、0 次 GET。容量专项墙钟用时 4 分 05.848 秒，用例执行 112.55 秒，临时组释放成功。该用例进入发布必测，未加入默认开发抽样。

按当前矩阵的场景 ID、定义摘要和契约摘要核对各轮通过记录，本批 7 条用例、7 个场景、50 项运行时检查通过，对应 6 次挂载均已释放。含失败和评估超时的尝试保留在原始报告中。十二批累计 43 条用例、64 个场景、403 项运行时检查。开发入口可选 205 条用例、336 条路由。本次未做全量回归。

## 第十三批 · 单写端追加、同步替换和跨 Chunk 截短

三项共用 `triple.writeback-plain-layered`。node40 的 A 使用本地写回，是唯一写端。node41 的 B 无数据缓存，node42 的 C 使用分层缓存。只按发布窗口后的读取结果判定，不推断缓存命中率或故障后持久性。

| 设计与用例 | 操作和判据 |
|---|---|
| D02 [data.alias_append_after_cut](../../internal/cases/definitions/data/alias_append_after_cut.yaml) | 截至 4095 字节后仅 A 经别名、原名、别名依次打开、追加、关闭。EOF 应依次为 4098、8195、8452。三端重开两条路径，核对内容、原 inode 和 2 个链接。跨机器并发追加 D21 排除在外。 |
| D07 [data.fdatasync_replace](../../internal/cases/definitions/data/fdatasync_replace.yaml) | A 写临时文件并 fdatasync，保持打开时 B 核对新旧文件。A 关闭后改名覆盖，三端确认临时名消失，目标指向新 inode 且只保留新内容。 |
| D04 [data.chunk_cut_regrow](../../internal/cases/definitions/data/chunk_cut_regrow.yaml) | B、C 预读跨 64 MiB 边界的非零标记。A 截至边界前 1 字节再扩回原长。三端核验前 512 字节保留、后 1026 字节补零、全文件摘要、大小和 EOF。 |

```bash
./devtest run --target 40-dingofs-DingoStore --managed --keep-report \
  --case data.alias_append_after_cut --case data.fdatasync_replace \
  --case data.chunk_cut_regrow
```

[40 环境专项报告](http://10.220.32.16:8890/view/executions/e2f1d5c64e12d90a571880b779e15d49)记录本批 3 项全部通过，12 项检查通过，总耗时 2 分 26.683 秒。各用例按上表顺序耗时 25.16、35.11、40.15 秒。3 个客户端均已释放，环境锁已归还。十三批累计核对 46 条用例、67 个场景和 415 项运行时检查，逐项核对了当前矩阵中的场景 ID、定义摘要和契约摘要。仅统计专项通过记录。
