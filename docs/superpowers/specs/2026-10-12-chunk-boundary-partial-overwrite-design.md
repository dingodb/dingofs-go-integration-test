# 跨 64 MiB chunk 边界局部覆盖与截断场景设计

## 目标与范围

迁移老项目 `dfs_chunk_boundary_partial_overwrite_multiclient` 的核心操作与断言到新框架。两个独立 Managed 客户端挂载同一文件系统；writer 对三个独立文件分别在 `64 MiB − 1`、`64 MiB`、`64 MiB + 1` 处执行 4 KiB `pwrite`，另对三个独立文件分别截断到这三个精确长度。reader 在原挂载与两端客户端受控重挂载后，分别校验每个文件的大小、完整 SHA-256、覆盖段前后 guard 字节、截断尾字节和 EOF。运行使用无数据缓存、无远程缓存、无 writeback 的 Profile。断电与服务故障不在本场景内。

用户目标是新框架保持统一的 conf/Profile 生命周期和清楚的场景 YAML。该场景属于现有无缓存双客户端 group；仅在执行此用例时受控重启两端客户端，组中的其他用例仍复用同一组生命周期。场景在 Attached 模式不可执行。

## 文件与数据模型

用例隔离目录中使用六个平级普通文件，命名为 `overwrite-minus-1`、`overwrite-exact`、`overwrite-plus-1`、`truncate-minus-1`、`truncate-exact`、`truncate-plus-1`。平级命名便于对目录全集和文件身份做安全接管；与老项目的 `overwrite/`、`truncate/` 子目录布局不同，但每个文件的操作与断言相同。另有一个 runner 创建并 `fsync` 的随机 `.owner` 标记。

初始长度为 `64 MiB + 64 KiB`。三个覆盖文件初始内容全为 `A`，随后分别在上述 offset 以 `B`、`C`、`D` 重复 4 KiB 做一次 `pwrite` 并 `fsync+close`，长度必须保持初始长度。三个截断文件初始内容分别全为 `Q`、`R`、`S`，各自 `truncate` 到目标长度并 `fsync+close`。writer 先完成六个文件，再由 reader 验证；不宣称并发写原子性。

每个文件的期望长度、SHA-256 和 guard 内容从上述确定性计划独立计算，不从文件系统读取结果回填预期值。SHA-256 按固定大小流式计算，避免同时持有六个大文件。reader 的完整文件摘要从文件开头读至 EOF，必须核对精确字节数；覆盖文件还用定位读取检查覆盖前 1 字节、4 KiB 覆盖段和覆盖后 1 字节，截断文件检查最后 1 字节以及 EOF 处定位读取为空。每个原挂载和新挂载阶段都执行全部六文件检查。两阶段累计完整校验量为 **805,699,584 字节**；check ledger 增加摘要检查，只有实际完整读取长度与期望一致、SHA-256 匹配时才计入已验证字节数。

## helper 与 POSIX 边界

新增有界 `pwrite_sync`、`truncate_sync`、`digest_file` 和 `read_at` 操作。`pwrite_sync` 每次只允许一个已归属本 actor 的普通文件、4 KiB 数据和非负 offset；打开前后核对文件身份，使用 `O_NOFOLLOW`，循环 `WriteAt` 直到写满，执行 `fsync` 并关闭。`truncate_sync` 复用现有所有权与身份检查，截断后在同一 FD 上 `fsync` 再关闭。`digest_file` 对已归属文件或只读 joined reader 的文件流式读取，返回 SHA-256、读到 EOF 的总字节数；施加 65 MiB + 64 KiB 的单文件上限，超限拒绝。`read_at` 限定偏移非负、请求长度不超过 4 KiB；EOF 以空数据明确返回，不把截断尾端的 EOF 当作传输错误。helper 协议版本与 Build 标识递增，旧 helper 必须在握手时拒绝。

现有 `ReadFile` 维持 16 MiB 上限，本场景不扩大整文件缓冲上限。reader 通过摘要和定位读取完成验证。所有新操作继续记录 supervisor event；未知响应按现有写操作策略将 mutation 标记为未知并保留现场。

## 重挂载与所有权接管

扩展现有 `runRemountCase`，使场景可提交六个 `ExpectedFile{name,size,sha256}` 的不可变 manifest。现有单 `payload` 场景仍走同一接管引擎，行为和报告语义保持。runner 在停止旧 helper 前写入随机 `.owner` 标记并同步关闭；按现有 Session 顺序停止、卸载并重新启动同一组客户端，校验 writer/reader 的 PID、进程启动标识、挂载 ID 与文件系统来源均符合受控重启要求。此场景使用全新客户端缓存目录，不触发 writeback stage 复用或排空逻辑。

新 writer helper 只在目录项集合精确等于 `.owner` 加 manifest 六文件、标记内容正确、每个文件为普通文件且身份在摘要校验前后未变、大小和摘要全正确时接管清理权。任一文件缺失、额外文件、符号链接、大小或摘要不符，均拒绝接管并保留目录；绝不递归删除未知文件。成功接管后，reader 在新挂载再次执行全部六文件检查；最后由已接管 writer helper 清理。重启失败隔离 group 并跳过该组后续用例。报告保留原挂载与新挂载的观察结果、每文件摘要/长度/guard/EOF 检查、重启身份和清理结果。

## YAML 与配置

新增 `data.chunk_boundary_partial_overwrite` 场景 YAML，明确六文件计划、每个 offset 与目标长度、原挂载验证、受控重挂载、再次验证及清理。`requirements.operations` 包含 `write`、`pwrite`、`truncate`、`fsync`、`read_at`、`digest`、`stat`、`remount`；角色要求独立 writer/reader，且要求 Managed 生命周期。每个文件的大小、摘要和 guard/EOF 检查均为必需项，最低完整校验字节数为两轮六文件实际长度之和。定义与 handler 一一对应，目录生成工具必须验证。

该用例加入 40 集群的无缓存双客户端 group 及严格必测清单，覆盖版本递增。因约 384 MiB 的六文件准备和每阶段约 384 MiB 的完整读取可能超过当前全局 15 分钟运行上限，40 集群配置的总运行时限需提高到 45 分钟。每阶段先在现有最多 10 秒一致性窗口内等待六个文件的元数据尺寸可见；随后对每个文件各做一次完整摘要、guard 与 EOF 校验，完整读取的耗时计入总运行时限，不计入元数据收敛窗口。摘要或 guard 错误立即判 FAIL，不靠反复读取等待通过。正式集群运行前先用临时选中配置做单场景验收。

## 验收与限制

先用 POSIX 与 helper 测试覆盖：三个边界 offset、短写/非法 offset、未归属或身份变化文件拒绝修改、完整摘要与 EOF、guard 损坏、超限文件拒绝、manifest 缺项/多项/符号链接/摘要不符时拒绝接管并保留。runner 测试覆盖新旧进程与挂载身份、重启失败保留、成功接管后清理。`go test ./...`、`go vet ./...`、场景目录检查、40 集群 `plan` 和单场景实际运行通过后，才把覆盖清单由“缺失”改为“核心已覆盖”。

本场景不覆盖并发 `pwrite`、稀疏写、共享远程缓存、writeback、断电或服务端故障恢复。老项目的双客户端重挂载语义保留，但目录布局不同；这项差异在覆盖清单中明示。
