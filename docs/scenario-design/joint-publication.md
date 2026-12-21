# 第七批跨客户端元数据与数据联合一致性

[Suite](../../configs/suites/managed/filesystem/publication.yaml) · [模块索引](../generated/module-index.html) · [正式覆盖表](coverage.csv) · [反例测试](../../internal/cases/publication_joint_test.go)

## 选测与执行

`joint-publication` 包含 13 个用例，按客户端拓扑和缓存配置分为 5 批，顺序运行。全量和发布必测都包含该套件。冒烟、日常回归和模块默认抽样保持原范围。按标签查完整名单，按 Suite 预演和执行。

```bash
runner=bin/dingofs-test-runner
suite=configs/suites/managed/filesystem/publication.yaml
env40=configs/environments/40-dingostore.yaml
"$runner" cases list --tag joint-publication
"$runner" plan --dry-run --config "$suite" --suite joint-publication --environment "$env40"
"$runner" run --config "$suite" --suite joint-publication --environment "$env40" --keep-report
```

执行前核对各端对同一测试目录的访问权限。三端用例的第二端需要跨挂载定位写权限。新增的跨端增删还需对临时树中的文件目录有写入和搜索权限。分层组借用已有共享缓存。无需进程故障、专用磁盘或额外管理操作授权。40 实测采用站点私有的多写端环境清单，每批创建独立临时文件系统。

## 验收与证据

| 设计与模块 | 用例 | 检查方法 |
|---|---|---|
| M06 · meta-cache | `meta.publish_add`、`meta.publish_delete`、`meta.publish_edit`、`meta.publish_first` | A 建树，B 预热并同步写，A 改名。前三项要求 C 首次查询旧根返回 ENOENT，最后一项先查新根并核对 inode。10 秒后检查旧路径、精确目录集合、文件内容、大小、链接数和身份，再读新树 |
| M06 · meta-cache | [meta.publish_peer_changes](normal-functions.md) | A 建树，B 改写、创建和删除，A 验证变更的 inode 后发布。C 首查旧根，窗口到期后核对完整目录和每个文件身份，再次读回 |
| M07 · meta-cache | `meta.publish_positive`、`meta.publish_negative` | B 参与修改，负项分支还预查不存在的目标叶。要求 B 在开始查询后 1 秒内看到旧根消失和正确的新根，发布满 10 秒另验终态 |
| M08 · meta-cache | `meta.swap_plain`、`meta.swap_local`、`meta.swap_layered` | B 预读 48 个文件。A 移走旧树并发布新树，B 在 240 秒预算内按名逐一读回。看到新版后禁止回退。最早在 10 秒边界核对新旧两棵树，并重复检查新树 |
| D18 · recovery | `data.hot_replace`、`data.hot_replace_held` | 文件大小为 1 字节。B 列目录并反复开读 16 次，再预热 1 秒。A 同步并关闭临时文件、原子改名、同步父目录。B 在 10 秒内须读到新版字节 `0x42`，期间允许旧版字节 `0x41`或 ENOENT。持有句柄分支同时检查旧 inode 和旧内容 |
| D20 · io | `data.overlap_serial` | 8 个独立文件各 8192 字节。A 和 B 从偏移 0、2048 各同步写 4096 字节。独占区必须属于对应写端，重叠区必须完整来自同一写端，尾部不变。A 全量复核，再由 B、A、C 各自重开验证 |

报告中展开步骤查看操作和断言。JSON 中的 `observations` 记录查询尝试、相对耗时、错误码和读取摘要，时间单位为纳秒。对分阶段用例分别检查 `early`、`final`、`repeat`。早期判定失败仍保留后续核验结果。文件内容由完整字节比较验证，布尔检查不会增加报告的 `VerifiedBytes` 计数。

## 验证边界

- M06 的增删由拥有目录的 A 执行，B 可覆盖或延长已有文件。未开放 B 对 A 目录的任意增删权限。旧设计中 B 直接增删 A 的树仍为部分覆盖。
- M07 预查缺失项可复现应用访问顺序。是否建立内核负目录项取决于挂载配置。1 秒判据针对根路径，完整叶数据按最终窗口验收。
- M08 的本地和分层配置通过 `joint_phases` 验证旧树首个文件的两次直接读取。本地组先回源再本地命中，分层组先远端再本地命中。其他文件检查身份和完整内容。240 秒轮询可能延后终态检查，原有 `meta.warm_tree_replacement` 保留静默等待 10 秒的对照。
- D20 要求至少一轮控制端请求区间重叠。测试检查指定写入模式的终态，无法据此判断单次内核调用的重叠或所有写入历史的线性一致性。原有 `data.overlap_ranges` 继续逐字节检查来源。

## 2026-12-17 在 40-dingofs 的观测

[本地运行报告](../../output/runs/49d86d4cdaeef66897d69b1cbc19bcd2/report.html)的执行器 SHA-256 为 `8e221de0764159d35a270a253d8db899f605e5d31494f730a5d5b354351e26f8`。两项 M07 首次查询旧根仍成功，下一次采样时旧根已消失，新根身份正确。相对改名返回，正项组和负项组分别在 55.06 和 55.27 毫秒完成这轮观测。

下表按 M08 的逐次打开摘要统计。三项首轮都读到旧树。扫描过程中不同文件一度返回不同代，未发现单个文件内容拼接或已更新的文件回退。

| 配置 | 首轮旧版文件数 | 首次新旧并存的扫描轮次 | 该轮新版文件数 | 首次整轮均为新版 | 发布到该轮结束 |
|---|---:|---:|---:|---:|---:|
| 无数据缓存 | 48 | 3 | 9 | 4 | 1.848 秒 |
| 本地读缓存 | 48 | 3 | 40 | 4 | 1.001 秒 |
| 分层缓存 | 48 | 4 | 1 | 5 | 0.786 秒 |

每轮逐个打开 48 个文件，表中用时包含扫描和轮间等待。单次运行无法精确确定切换时刻或比较缓存性能。三项均在 10 秒后通过完整核验和复读。这些结果不能证明目录替换后立即可见或多文件快照一致。

两项 D18 首次重开都读到旧版本。普通重开连续 158 次读到旧字节，第 159 次在 8.278 秒读到新字节。保留旧句柄时前 159 次按名打开读到旧字节，第 160 次在 8.308 秒读到新字节。两项均在 10 秒内达到可见性目标，终态和复读保持新版。旧句柄保留旧 inode 和旧字节。本轮保留采样证据，未定位原因。

本轮实测在新增 `meta.publish_peer_changes` 之前，仅执行当时的本套件。12 个用例、36 个步骤、64 个检查项全部通过，没有排除项。报告审计确认资源已回收。5 个临时卷均已删除，40、41、42 节点未残留本次挂载和辅助进程，借用缓存组仍在，环境锁已释放。

将实测计划与公共 40 环境的套件预演逐项比对，12 项的用例、Profile、分组及来源相同。公共清单使用已有文件系统，本次使用临时文件系统，场景 ID 包含文件系统生命周期，因此两份计划的 ID 不同。此次通过只对应临时卷，未执行整份发布清单。
