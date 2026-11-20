# 下一批 20 个文件系统语义用例设计

## 目标

在现有 `dingofs-test` 统一 Case、Managed Group、报告与资源清理模型中，实现已确认的下一批 20 个正常路径场景。新增覆盖集中在：大规模元数据清单、硬链接、软链接、xattr、子目录挂载、quota、dirstat、warmup 和 trash。

每个场景必须执行真实操作，并通过独立客户端、权威统计或控制面查询形成可判定的 oracle。单元测试通过只代表 handler 契约正确；只有真实集群报告才能标记集群 PASS。

## 范围

按实施和验收顺序实现以下 Case：

1. `metadata.cross_client_manifest_10k`
2. `data.hardlink_inode_coherence`
3. `data.symlink_semantics`
4. `xattr.lifecycle_matrix`
5. `xattr.cross_client_visibility`
6. `xattr.namespace_mutation_matrix`
7. `xattr.unlink_recreate_isolation`
8. `xattr.large_value_boundary`
9. `mount_subdir.bidirectional_visibility`
10. `mount_subdir.remount_persistence`
11. `quota.fs_capacity_boundary`
12. `quota.fs_inode_boundary`
13. `quota.subdir_capacity_inode_matrix`
14. `quota.mutation_reclaim_matrix`
15. `quota.cross_directory_move_accounting`
16. `dirstat.basic_delta_matrix`
17. `dirstat.rename_accounting`
18. `dirstat.recursive_reconcile`
19. `warmup.directory_filelist_matrix`
20. `trash.delete_restore_integrity`

## 非目标

- 不加入 SIGKILL、网络隔离、MDS/缓存节点异常、命令中断或热升级。
- 不把参考仓库的任意 shell 字符串直接搬入新协议。
- 不在共享生产文件系统上修改 quota、trash 或 dirstat 全局配置。
- 不以固定 sleep 代替明确的完成状态、首次打开判定或有界收敛检查。
- 不把性能提升作为 warmup 的 PASS 条件；性能仅作为诊断数据。

## 方案比较

### 方案 A：逐 Case 增加专用协议

每个 Case 增加一组只服务该场景的 helper 操作。短期开发直观，但会重复路径校验、errno、输出解析和安全限制，后续维护成本高。

### 方案 B：开放通用远程命令执行

让 Case 直接执行 `dingo`、`setfattr`、`ln`、`dirstat` 等命令。迁移参考仓库最快，但命令参数和路径难以证明安全，报告也难以获得结构化证据，不适合现有严格 helper 协议。

### 方案 C：能力优先的结构化协议，按功能族分阶段落地

先增加少量可复用、受限的能力接口，再由 20 个 handler 编排。POSIX 数据面操作只接受测试命名空间内的相对路径；控制面操作只接受环境中显式声明的工具、文件系统和参数。推荐采用此方案，因为它延续当前 `Root` 所有权、协议帧校验、Case 契约和 Managed 生命周期模型，同时避免开放任意命令执行。

## 总体设计

### 1. POSIX 数据面能力

在 `internal/drivers/posix` 和 executor 协议中增加结构化操作：

- `Link(old, new)`、`Symlink(target, link)`、`Readlink(path)`；
- `Lstat(path)`，扩展元数据包含 inode、nlink、mode、size、mtime、ctime；
- `SetXattr(path, key, value, flags)`、`GetXattr`、`ListXattr`、`RemoveXattr`；
- 受限的批量树创建和 manifest 遍历，用于 10k 元数据清单，结果以分块摘要和计数返回，避免突破协议帧大小；
- 子目录挂载场景使用 Managed driver 建立第二个挂载资源，不让 helper 直接执行 mount 命令。

所有路径操作基于已打开的测试根目录，拒绝绝对路径、`..`、未知对象和 symlink 逃逸。xattr key 只允许 `user.` 命名空间，单值大小限制为 64 KiB，返回列表有数量和总字节上限。

### 2. 控制面能力

新增独立的结构化 controller，不复用文件 helper 的任意命令通道：

- quota：设置、查询和清除文件系统/目录 quota；
- dirstat：info、recursive info、sync/reconcile；
- warmup：目录预热和文件列表预热，读取完成状态和缓存计数证据；
- trash：查询回收站条目和执行指定测试条目的恢复。

环境 YAML 必须显式声明工具路径、MDS 地址、目标文件系统及能力开关。controller 对命令模板和参数逐字段构造，保留 stdout/stderr 摘要和退出码，不接受 Case 传入 shell 文本。

### 3. 可变配置隔离

quota、dirstat 和 trash Group 只能使用标记为 `mutable_test_filesystem: true` 的专用测试文件系统。Session 启动时读取基线状态并写入 journal；结束时恢复 quota/dirstat/trash 配置并复查。如果恢复失败，Group 标记清理失败并隔离该环境，不继续运行后续可变配置用例。

普通数据面、xattr、link 和 warmup 用例仍使用当前每实例随机命名空间。warmup 文件列表由 runner 在受控临时目录生成，列表只能引用当前实例中的文件。

### 4. 子目录挂载模型

扩展 Managed ClientSpec，允许角色声明由同一文件系统中的测试子目录作为 mount root。准备流程为：完整挂载创建唯一子目录并取得 inode，随后启动 subdir 挂载，校验 mountinfo 的 source 相同、root 等于预期子目录且 inode 对应。两个角色分别通过各自 helper 操作，同一数据必须在完整路径与子目录相对路径之间建立一一映射。

### 5. 报告和能力声明

新增能力标签：

- `posix.link`
- `posix.symlink`
- `posix.xattr`
- `client.subdir-mount`
- `control.quota`
- `control.dirstat`
- `control.warmup`
- `control.trash`
- `metadata.manifest`

不具备工具、专用文件系统或挂载能力时，plan 明确返回缺失能力；运行时不得用跳过的断言生成 PASS。报告记录结构化操作证据、配置基线/恢复结果、manifest 摘要、quota/dirstat 前后值、warmup 缓存增长以及 trash 条目身份。

## 20 个场景的判定边界

### 元数据、链接和 xattr

- 10k manifest：writer 创建确定性树；reader 按相同排序计算路径、类型、inode、mode、size、mtime 和内容摘要清单，必须与 writer ground truth 完全相同。
- hardlink：路径 inode 相同、nlink 正确；写入/截断/改名的内容和元数据传播正确；删除一个名字后另一个仍完整。
- symlink：验证相对与绝对目标、`lstat`/`stat`、目标 rename 和 unlink 后的行为，不允许测试链接逃出实例目录。
- xattr：覆盖生命周期、跨客户端首次读取、rename/move/truncate 保留、unlink/recreate 隔离、接近 64 KiB 边界；值通过长度和 SHA-256 判定。

### 子目录挂载

- 双向可见性：subdir 与 full mount 分别创建、覆盖、rename、unlink，另一端首次打开和 readdir/stat 必须得到精确状态。
- 重挂载：fsync+close 后正常卸载 subdir 挂载并复用相同 subdir 重新挂载，首次读取核对摘要、大小、inode 和目录清单。

### quota

- 容量与 inode 边界分别验证限额内、恰好达到和超出限额的结果，并核对 errno。
- 父文件系统与子目录 quota 同时存在时，验证实际生效的更严格边界。
- truncate、append、unlink、rmdir、同名重建后查询计费值，确认额度准确回收。
- 跨目录 move 保持 inode 和内容，源计费减少、目标计费增加；目标超限时 rename 原子失败且源状态不变。

### dirstat、warmup 和 trash

- dirstat delta：对 mkdir/create/append/truncate/unlink/rmdir 逐步查询，核对 files、dirs、inodes、length 的精确差值。
- rename accounting：同目录 rename 总量不变，跨目录 rename 的源/目标及递归父目录差值正确。
- recursive reconcile：普通 info、权威递归扫描和 sync/reconcile 的根节点结果一致。
- warmup：目录模式和 filelist 模式分别执行；被选文件缓存增长达到其总大小的合理下界，未选 guard 文件不进入目标缓存，随后内容摘要正确。
- trash：仅操作当前实例文件；删除后根据父 inode、文件 inode 和文件名定位唯一条目，恢复后内容、大小和摘要相同，条目消失。

## 实施阶段

1. 增加 link/symlink/xattr/manifest 协议及本地驱动测试，实现场景 1–8。
2. 扩展 Managed subdir mount 资源模型，实现场景 9–10。
3. 增加可变测试文件系统声明、journal 和 quota controller，实现场景 11–15。
4. 增加 dirstat、warmup、trash controller，实现场景 16–20。
5. 建立专用 Suite，每个场景独立 Group；更新 catalog、覆盖文档和 20 项选择测试。
6. 运行定向测试、`go test ./... -count=1`、配置/生成文档检查；具备环境能力时执行真实集群验收并归档原始报告。

## 测试策略

- 每个新协议操作先写失败测试：路径逃逸、symlink 替换、未知 inode、重复请求、超限响应和 errno 传播。
- 每个 Case 至少包含一个成功 fixture 和一个能证明 oracle 会拒绝旧值、错误 inode、错误统计或错误条目的失败 fixture。
- 控制面 controller 使用伪工具验证参数构造、输出解析、超时、journal 和恢复失败隔离。
- 子目录挂载使用临时模拟 driver 验证资源顺序、root 身份和清理；真实 FUSE 行为只在 Managed 集群验收。
- 全量测试通过后仍将未执行的集群场景标为“本地实现待现场验收”。

## 风险与约束

- 当前环境未声明 quota、dirstat、trash 所需专用可变文件系统和控制工具；实现完成后，真实验收仍依赖环境补齐这些声明。
- 10k manifest 不应通过单个 JSON 帧传输全部条目，应使用稳定排序后的分块摘要和抽样详情。
- 绝对 symlink 只能指向当前 Managed mount 中的测试实例路径；跨主机 Attached 场景不运行绝对 symlink Case。
- trash 恢复与 quota 配置属于控制面写操作，必须由专用测试文件系统授权，不能根据普通 Managed Group 自动获得权限。
