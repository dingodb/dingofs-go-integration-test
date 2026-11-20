# Append Visibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 增加真实 `O_APPEND` 能力和直观可读的跨客户端追加写入可见性场景，并取得 40 集群逐组验收证据。

**Architecture:** POSIX Root 用所有权和文件身份保护追加打开；版本化 helper 协议分块传输追加数据；双 actor runner 把专门的 AppendClient 交给场景 handler。YAML 记录设计与检查契约，Go 实现操作和断言。

**Tech Stack:** Go 1.24、Linux `O_APPEND`/`O_NOFOLLOW`、现有 JSON helper 协议、YAML 场景定义、Go test/race/vet。

**Spec:** `docs/superpowers/specs/2026-10-10-append-visibility-design.md`（用户已确认）。

## Global Constraints

- 新场景 ID `data.append_visibility`；文件名 `payload`；基线 65,536 字节、追加 98,304 字节、最终 163,840 字节；最低内容校验量 229,376 字节。
- 必须使用一个持有 `O_APPEND` 的文件描述符完成追加帧，不能调用会 `Truncate(0)` 的现有写入路径。
- 只允许 writer 追加自己的、身份未变化的普通文件；不跟随符号链接、不创建或接管外来文件、不允许 reader 修改。
- 协议 8→9，Build `dingofs-test-r6`→`dingofs-test-r7`；混用二进制时握手拒绝。
- `bounded-convergence` 窗口最多 10 秒；`close-to-open` 首轮判定；单轮同时满足 stat、read、内容条件；不能跨轮拼接结果。
- 40 集群采用 `dingofs-main-auto`、MDS `10.220.32.42:26900`，两个独立 Managed 客户端；默认组和关闭读端元数据缓存组分别执行，通过组重复一次；不把预热当作缓存命中证据。
- 当前目录没有 Git 元数据：逐任务记录文件检查点和验证输出，不运行虚构的 git commit。如执行时已经有 Git 元数据，可按明确修改文件提交。
- 本地 Go 命令使用 `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go`；下文 `go` 均指此前缀下的 Go 可执行文件。

## Review Focus

- 空追加输入不能创建文件或留下未关闭的 helper 文件状态；Task 2 的空输入测试固定此行为。
- 成功写入部分帧后丢失回复不能自动重试，事件必须标记 Unknown；Task 2 的故障注入测试覆盖。
- 已拥有路径被同名替换时不得追加到替换对象；Task 1 的身份替换测试覆盖。
- reader 的 stat 为 ENOENT 但 read 成功，或反过来时不能判定删除成功；Task 3 的删除分歧测试覆盖。
- 最终内容长度正确但旧前缀或新尾部损坏时不能通过；Task 3 的独立损坏测试覆盖。

## 文件边界

`internal/drivers/posix/root_linux.go` 只添加安全追加打开，测试放在 `root_linux_test.go`。`internal/executor/helper_linux.go` 和 `supervisor_linux.go` 分别处理目标文件状态与传输账本；`protocol.go` 只维护版本。`internal/cases/append_visibility.go` 专注阶段观测和判定，配套 YAML、测试和生成目录；`catalog.go` 定义小接口，`runner/dual.go` 注入它。40 集群配置与验收报告独立于场景逻辑。

---

### Task 1: 安全追加打开

**Files:** Modify `internal/drivers/posix/root_linux.go`; Test `internal/drivers/posix/root_linux_test.go`.

**Interfaces:** Produces `(*Root).AppendFile(name string) (*os.File, error)` for Task 2. Existing `OpenFile` semantics unchanged.

- [ ] 写 `TestAppendFilePreservesPrefix`：创建 `payload` 并写入 65,536 字节；追加 98,304 字节后读取恰好 163,840 字节，前后两段逐字节匹配；文件描述符的追加标志可由测试验证。
- [ ] 写 `TestAppendFileRejectsUnsafeTargets`：只读 Root、未拥有文件、缺失文件、符号链接、同名替换对象和不安全 Root 状态全部拒绝，外来内容不变。
- [ ] 运行 `go test ./internal/drivers/posix -run 'TestAppendFile' -count=1`，确认因缺少接口而 RED。
- [ ] 实现 `AppendFile(name string) (*os.File,error)`：`boundPath(name,true)`、所有权和 `Lstat` 身份校验、`O_WRONLY|O_APPEND|O_NOFOLLOW|O_NONBLOCK` 打开、`f.Stat` 二次校验；失败关闭描述符，不创建或截断。
- [ ] 运行上述用例和 `go test ./internal/drivers/posix -count=1`，确认 GREEN；记录检查点。

### Task 2: helper 协议和 Supervisor 追加传输

**Files:** Modify `internal/executor/protocol.go`, `helper_linux.go`, `supervisor_linux.go`; Test `internal/executor/protocol_test.go`, `directory_protocol_test.go`, `group_session_integration_test.go`.

**Interfaces:** Consumes Task 1 `AppendFile`；produces `(*Supervisor).AppendFile(ctx context.Context, path string, data []byte) (OpResult,error)`；new op `append`, Protocol=9, Build=`dingofs-test-r7`.

- [ ] 写 `TestAppendProtocolTwoFrames`：两个独立 helper 中 writer 先写 65,536 字节，再追加 98,304 字节；reader 完整读回 163,840 字节，writer 结果 `Bytes=98304`，验证两帧共用文件状态并成功关闭。
- [ ] 写 `TestAppendProtocolRejectsOldHandshake`：version 8 或旧 Build 均在目标变更前拒绝。
- [ ] 写 `TestAppendEmptyAndLostReply`：空输入报错且无目标变更；追加首帧已发而回复丢失时不重试、事件 `Unknown=true`、目标现场保留。
- [ ] 运行 `go test ./internal/executor -run 'TestAppendProtocol|TestAppendEmptyAndLostReply' -count=1`，确认 RED。
- [ ] 在 helper 增加 `append` 文件状态，与 `write` 一样验证相对路径、每帧 `Data<=64KiB`、跨帧同路径与 Final 关闭；在 Supervisor 按 64KiB 分块，累计已确认字节、拒绝空输入与短写，传输未知不重试；`exchange` 将 append 纳入未知变更操作。
- [ ] 更新协议常量，运行新增测试及 `go test ./internal/executor -count=1`；确认 GREEN，记录检查点。

### Task 3: YAML 场景和双 actor 接线

**Files:** Create `internal/cases/append_visibility.go`, `append_visibility_test.go`, `internal/cases/definitions/data/append_visibility.yaml`; Modify `internal/cases/catalog.go`, `registry.go`, `contract_test.go`, `registry_test.go`, `internal/runner/dual.go`, `internal/runner/scenario_metadata_test.go`, `internal/cases/README.md`, `docs/generated/scenario-catalog.md`.

**Interfaces:** Consumes Task 2 `Supervisor.AppendFile`；produces `cases.AppendClient` with the same signature, `CaseContext.WriterAppend AppendClient`, and `AppendVisibility(ctx context.Context,c *CaseContext) error` registered as `data.append_visibility`.

- [ ] 写 `TestAppendVisibility` 成功测试：writer 写 65,536、reader 预热，writer 追加 98,304、reader 同轮 stat/read 验证 163,840、旧前缀、新尾部、完整内容，删除后 reader stat/read 都是 ENOENT；账本 15 键与 YAML 完全一致，`VerifiedBytes=229376`。
- [ ] 写表驱动失败测试：旧前缀损坏、新尾部损坏、等长错误内容、stat/read 大小分歧、删除 stat/read 分歧、非预期 errno、传输错误、延迟收敛和 close-to-open 首轮失败；只对最终观察轮提交账本检查。
- [ ] 写 runner 接线测试，确认 `WriterAppend` 是 writer Supervisor；测试 `contract_test.go` 的成功夹具能执行新场景，原 14 个场景仍通过。
- [ ] 运行 `go test ./internal/cases ./internal/runner -run 'TestAppendVisibility|TestEmbeddedDefinitionsMatchSuccessfulHandlers' -count=1`，确认 RED。
- [ ] 实现 YAML：operations `[write, append, read, stat, unlink]`；步骤 baseline/append/cleanup；精确 15 检查键和 `min_verified_bytes: 229376`。实现 handler，确定性生成两段不同代次内容；每阶段从 writer 返回时计时，同轮读取并记录 phase/attempt/elapsed/errno/metadata size/length/digest，失败保留最后观测。close-to-open 不重试；bounded 最多 10 秒。接入 registry、AppendClient 与 runner。
- [ ] 更新用例说明、目录计数和生成目录；运行 `go run ./cmd/dingofs-test-runner-cases-doc`，再运行 `go test ./internal/cases ./internal/runner ./internal/cli -count=1` 与 `go run ./cmd/dingofs-test-runner-cases-doc --check`，确认 GREEN；记录检查点。

### Task 4: 本地端到端验证

**Files:** Test `internal/executor/group_session_integration_test.go`, `internal/cases/append_visibility_test.go`; Modify affected tests only where new required interface is relevant.

**Interfaces:** Consumes Tasks 1–3；produces a two-helper end-to-end acceptance test and verified local binary.

- [ ] 加入真实双 helper 附加环境测试：两个独立 actor 经 Root、协议、runner 执行完整 `data.append_visibility`；断言全部 15 检查 PASS、`VerifiedBytes=229376`、最终 writer/reader 无残留目标文件。
- [ ] 运行该新测试；若失败，按证据补齐接线或修正实现后复跑至 GREEN。若 Task 1–3 的实现已满足端到端契约，直接 GREEN 是预期结果。
- [ ] 运行 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go build -buildvcs=false -o /tmp/dingofs-test-append-visibility ./cmd/dingofs-test-runner`，确认命令退出 0。
- [ ] 运行二进制 `cases validate`、`cases show data.append_visibility` 和目录生成 `--check`，核对 15 个定义、步骤说明和 229,376 字节；记录检查点。

### Task 5: 40 集群验收与交付

**Files:** Create `configs/local/40-append-visibility.yaml`, `docs/40-append-visibility-validation.md` and report/evidence JSON under `docs/`; Modify `README.md`.

**Interfaces:** Consumes Task 4 binary；produces reproducible two-profile evidence. 实机失败是验收结果，不通过改变断言、窗口或客户端实现掩盖。

- [ ] 基于 `configs/local/40-directory-tree-rename.yaml` 建两个独立组：`append-visibility-baseline`、`append-visibility-reader-metadata-off`；两组 required 新 ID、10s bounded、5m timeout、strict coverage、`40-append-visibility-v1`。先只读检查目标端口和资源；使用未占用的端口并在报告注明。
- [ ] 计算二进制/config SHA256，上传 40 节点，安装在新的专用版本目录，保留已部署验收程序；运行 plan，两个组均须 READY。
- [ ] 执行两组，保存原始报告、退出码、RunID 和各阶段观测；每个通过组独立重复一次。失败组不扩大清理范围，按 runner Retain 规则记录现场。
- [ ] 收集实际 writer/reader 启动参数、日志、进程和挂载退出证据；比对本地与远端报告摘要；确认没有本次测试的客户端或挂载残留。
- [ ] 写验收文档和 README 链接，逐组标明 PASS/FAIL、失败键、未执行阶段与缓存证据限制；交付场景 YAML、Go 实现、测试与报告。

## 自审与执行方式

规格覆盖：安全 Root→Task 1；协议和未知结果→Task 2；15 键及单轮判定→Task 3；双 helper/本地质量门→Task 4；40 集群证据→Task 5。Task 2 接口依赖 Task 1，Task 3 依赖 Task 2，顺序执行。

沿用用户此前选择的 Native 执行方式。书面计划审阅确认后，用 `superpowers:executing-plans` 在本会话逐任务实施。
