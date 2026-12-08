# 跨客户端追加写入可见性设计

日期：2026-10-10。状态：用户已确认；Native 实施与 40 集群双组验收完成，详见[验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-append-visibility-validation.md)。

## 目标与范围

新增 `data.append_visibility`，使用户能在场景 YAML 和生成目录中直接看到用途、操作步骤、检查点与限制。writer 创建并关闭 64 KiB 文件，reader 读取以建立基线；writer 通过真正的 `O_APPEND` 追加 96 KiB 并关闭文件；reader 验证最终 160 KiB 的大小、旧前缀、新尾部及完整内容；writer 删除文件后，reader 验证消失。使用已有独立 writer/reader actor、检查账本、可见性观测和报告机制。

参考项目 `local_cache_consistency_append.yaml` 涉及本地缓存一致性。本场景只验证跨客户端追加后的内容与元数据可见性，不将“读过基线”解释为缓存命中证明，也不宣称覆盖参考用例的缓存路径。并发追加原子性、截断后追加和故障恢复留给独立场景。

## 当前约束与方案

现有 `Root.OpenFile(name, true)` 对已拥有文件执行 `Truncate(0)`；`Supervisor.WriteFile` 和 helper 的 `write` 操作均使用此路径，不能用它模拟追加。选择沿用安全 Root、helper 帧协议和 Supervisor 数据传输，在每层增加专门的追加操作。`Client`、`MutationClient` 等旧接口保持兼容，新增小接口 `AppendClient` 并注入 `CaseContext.WriterAppend`。YAML 描述意图与检查点，Go handler 执行操作和断言；不提供任意 shell 步骤。

## 安全 Root 与协议

`Root.AppendFile(name)` 仅在可变更的 writer Root 上打开**已经由该 actor 创建并登记**的普通文件。通过 `boundPath(name, true)` 固定父目录；要求账本中存在 `name`，`Lstat` 类型为普通文件且身份与账本一致；使用 `O_WRONLY | O_APPEND | O_NOFOLLOW | O_NONBLOCK` 打开；随后通过文件描述符 `Stat` 再次核对普通文件类型和身份。任何缺失、符号链接、替换对象、只读 actor 或不安全 Root 状态均报错，不创建新文件、不截断、不接管外来对象。安全保证延续当前描述符和身份核验模型，不声称消除恶意并发替换的全部竞争。

helper 新增 `append` 操作，沿用 64 KiB 帧上限、`OpResult.Bytes/Errno` 和现有单文件状态机。首次 append 帧获取一个追加文件描述符；后续帧使用同一描述符，最后一帧或错误时关闭。追加和读写不能交错。空追加由 Supervisor 直接拒绝，不创建空操作。`Supervisor.AppendFile(ctx, path, data)` 将 96 KiB 拆为不超过 64 KiB 的帧，累计确认字节数；目标端 errno 与传输中断分别报告。丢失回复时写入结果未知，不自动重试，保留现场与事件供调查。helper 协议从 8 升到 9，Build 从 `dingofs-test-r6` 升到 `dingofs-test-r7`；新旧二进制握手必须拒绝，不能静默执行部分兼容能力。

## 场景操作与判定

固定相对文件名 `payload`。`v1` 为按 seed、文件名和代次生成的 65,536 字节确定性内容；`tail` 为不同代次生成的 98,304 字节内容，`expected = v1 || tail`。两段内容应可重复生成，且不能只凭长度判断成功。

1. **基线创建和预热。** writer 写入 `v1` 并关闭；从写入返回时计时。reader 在一轮观察中 `Stat` 和完整 `ReadFile`，确认普通文件、size 与实际读取长度均为 65,536，内容等于 `v1`。读端成功读取后才能开始追加。
2. **追加和可见性。** writer 调用 `AppendFile` 写入 `tail` 并关闭；从追加返回时重新计时。reader 在同一轮中取得 `Stat` 和完整 `ReadFile`，确认普通文件、size 与读取长度均为 163,840，前 65,536 字节等于 `v1`，末 98,304 字节等于 `tail`，完整内容等于 `expected`。即使部分内容来自不同读请求，也不能拼凑成成功结果；所有判断基于这一次 `ReadFile` 的同一缓冲区。
3. **删除。** writer 删除自有 `payload`；从删除返回时重新计时。reader 确认 `Stat` 返回 `ENOENT` 且 `ReadFile` 返回 `ENOENT`，不能以空内容或其他 errno 代替不存在。

`bounded-convergence` 可在已有窗口内重试，但只有某一轮全部条件同时成立才算通过；`close-to-open` 只接受首次观察。窗口沿用已有上限 10 秒，不延长。每轮记录 phase、attempt、elapsed、errno、长度和读得内容的摘要；失败时保留最后一轮证据。传输失败、安全拒绝和非预期 errno 立即失败；内容或大小不匹配走正常收敛判定。检查账本只在阶段结束时提交最终一轮结果，避免用不同轮次的成功项拼成通过。

YAML 精确列出以下 15 个检查键，handler 实际执行的键必须与定义相符：

| 阶段 | 检查键 | 判定 |
| --- | --- | --- |
| baseline | `write-complete`, `converged`, `size`, `length`, `content` | 写入字节数、收敛时间、reader 属性和完整内容 |
| append | `write-complete`, `converged`, `size`, `length`, `prefix`, `suffix`, `content` | 追加字节数、reader 属性、旧前缀、新尾部和完整内容 |
| cleanup | `remove-complete`, `converged`, `absent` | 删除成功，reader 的 stat 和 read 均为 `ENOENT` |

账本最低 `verified_bytes` 为 229,376，即 reader 基线完整内容 65,536 字节加追加后完整内容 163,840 字节。前缀和尾部使用独立布尔断言，不重复计入内容验证字节数。`cleanup/absent` 同时检查 stat 与 read 的 errno。YAML 的用途、步骤、预期、检查键和限制应由 `dingofs-test-runner-cases-doc` 生成到用例目录。

## 接入和验收

`AppendClient` 只定义 `AppendFile(context.Context, string, []byte) (executor.OpResult, error)`；runner 在双 actor 场景将 writer Supervisor 注入 `WriterAppend`。registry 登记新 handler，场景定义声明独立 append 能力，文档生成器、配置验证和用例目录同步更新。旧场景无须实现新接口。

本地验证覆盖 Root 的自有文件追加、只读/未拥有/链接/替换对象拒绝、数据不被截断；helper 两帧追加与协议版本拒绝；Supervisor 传输未知结果不重试；场景正确、旧前缀损坏、新尾部损坏、错误 size/length、延迟收敛、首次观察失败和删除可见性。至少使用两个独立 helper 做端到端验证，再运行相关包测试、全量测试、race、vet、构建、定义验证与文档生成检查。

40 集群沿用 `40-directory-tree-rename.yaml` 的 Managed 客户端基线与关闭读端元数据缓存 Profile，新增 append 专用配置和独立端口，在 `dingofs-main-auto` 上分别执行两个组；通过组重复一次。记录实际挂载参数、完整报告、二进制摘要、日志、进程和挂载退出证据。若某组失败，明确阶段和观测数据，保留证据，不把元数据缓存组结果解释为本地数据缓存命中证据。

## 后续流程

本设计跨 Root、协议、Supervisor、runner 和场景定义，按架构扩展处理。实施计划与最终测试记录已完成；当前工作区无可用 Git 元数据，以文件检查点留痕，未执行提交。
