# 正常路径一致性 20 场景覆盖审计

本文逐项核对 2026-11-10 已确认的 20 场景。`已有`表示场景的关键操作和判定已由当前 Case 加指定 Profile 覆盖；`部分`表示只有相邻行为，仍需新增判定；`缺口`表示没有对应执行序列。不能把缓存 Profile 替换当作新增行为判定。

| 序号 | 场景 | 当前状态 | 现有证据或主要缺口 |
| --- | --- | --- | --- |
| 1 | writeback 旧 stage 不回放 | 本地实现；现场 INCONCLUSIVE | `data.writeback_stale_stage_no_replay` 经过三次 40 集群执行，均因旧写端 staged blocks=0 而不具备判定前提；见 `40-normal-consistency-20-20261110-reports/`。 |
| 2 | writeback 多代失效 | 本地实现待现场验收 | `data.generation_invalidation_matrix` 执行 50 代，热读端逐代检查，冷读端和保留缓存重挂载热读端检查最终版；writeback Group 已配置。 |
| 3 | writeback rename 立即可见 | 本地实现待现场验收 | `data.writeback_rename_publish` 预热目标，fsync 临时文件后改名替换，热读端首次打开核对全量摘要、大小、EOF。 |
| 4 | writeback 小文件预热 rename | 本地实现待现场验收 | `data.writeback_rename_held_fd` 使用第三端保留旧 FD，热读端首开新版并核对旧 FD 仍为旧版。 |
| 5 | writeback fsync 可见性 | 已有 | `data.fsync_visibility` 已在 `dual-writeback` Group 中执行，见 [40-writeback-split-v13-validation.md](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-writeback-split-v13-validation.md)。 |
| 6 | writeback 串行严格矩阵 | 本地实现；现场 FAIL | `data.serial_strict_matrix` 的五阶段首开判定；40 集群初次执行在 v2 首开读到 v1。 |
| 7 | 远程缓存跨端失效 | 已有 | `data.remote_shared_cache_overwrite_visibility` 已在 `dual-remote-shared` Group 中执行。 |
| 8 | 远程缓存目录树改名 | 已配置待验收 | `meta.directory_tree_rename_visibility` 已在 `normal-remote-tree-rename` Group 中选用远程缓存 Profile；基线读取预热旧树，改名后验证新旧子路径。 |
| 9 | writeback 跨块边界 | 本地实现待现场验收 | `data.chunk_cache_matrix` 的 writeback Group 已配置，热读端逐阶段、冷读端最终验证全量摘要和 guard。 |
| 10 | writeback 长度转换 | 本地实现待现场验收 | `data.size_transition_matrix` 的 writeback Group 已配置。 |
| 11 | writeback 截断追加 | 本地实现待现场验收 | `data.two_writer_truncate_append` 正常交接写端所有权；第二写端依次同步截断为 0、重写、追加，读端逐阶段首开校验。 |
| 12 | writeback 删除重建 | 本地实现待现场验收 | `data.writeback_recreate_inode` 保留旧 FD，再删除重建；检查新路径 inode 不同、新版首开正确、旧 FD 保持旧版。 |
| 13 | writeback rename 覆盖 | 已有 | `meta.rename_overwrite_atomicity` 已在 `dual-writeback` Group 中执行并有 40 集群 PASS 报告。 |
| 14 | 远程缓存严格矩阵 | 本地实现；现场 FAIL | `data.serial_strict_matrix` 的远程缓存 Group 在 40 集群 v2 首开读到空文件。 |
| 15 | 远程缓存元数据矩阵 | 本地实现待现场验收 | `meta.remote_metadata_matrix` 在同步创建、覆盖、截断和改名后交叉核对大小、inode、权限、内容及目录项。 |
| 16 | 本地读缓存跨端失效 | 已配置待验收 | `data.overwrite_visibility` 已在 `normal-local-read-invalidation` Group 中选用本地读缓存 Profile。 |
| 17 | 本地读缓存跨块边界 | 本地实现待现场验收 | 同一跨块矩阵的本地读缓存 Group 已配置。 |
| 18 | 本地读缓存严格矩阵 | 本地实现；现场 FAIL | `data.serial_strict_matrix` 的本地读缓存 Group 在 40 集群 v2 首开读到空文件。 |
| 19 | 分层缓存多代失效 | 本地实现待现场验收 | 同一 50 代用例配置了本地读缓存叠加远程缓存的独立 Group。 |
| 20 | 无缓存多尺寸转换 | 本地实现待现场验收 | `data.size_transition_matrix` 的无缓存 Group 已配置，覆盖空、4 KiB、4 MiB、64 MiB。 |

实现顺序见 [20 场景实施计划](superpowers/plans/2026-11-10-normal-consistency-20.md)。

现场限制：本轮当前环境无法以可用 SSH 凭证连接 40 节点，因此新增五个场景未执行实机复测；已有 40 集群原始报告保留原结论，不把本地契约测试视为集群 PASS。

## 本地验收

- `go test ./... -count=1`：PASS（2026-11-10；新增失败注入测试及 20 场景配置选择测试另行定向执行并通过）。
- `dingofs-test-runner validate --config configs/suites/managed/cache-consistency.yaml --environment configs/environments/40-dingostore.yaml`：VALID，仅检查配置，未探测环境。
- `dingofs-test-runner-suite-doc --check` 与 `dingofs-test-runner-cases-doc --check`：PASS。
