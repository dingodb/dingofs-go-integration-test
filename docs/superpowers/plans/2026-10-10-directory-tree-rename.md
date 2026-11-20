# Directory Tree Rename Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 安全扩展目录树操作，新增可直观阅读的跨客户端目录树改名场景，并在 40 集群留下可核验的验收证据。

**Architecture:** 扩展已有描述符约束的 POSIX Root，再通过版本化 helper 协议暴露目录操作。用独立 DirectoryClient 接入现有双 actor；YAML 继续负责用例说明和检查契约，Go 负责执行，不引入 shell DSL。

**Tech Stack:** Go 1.24、Linux openat/no-follow 与 renameat2 no-replace、现有 JSON helper 协议、go.yaml.in/yaml/v3、Go test/race/vet。

**Spec:** `docs/superpowers/specs/2026-10-10-directory-tree-rename-design.md`（用户已确认）。

## Global Constraints

- 新 ID：`meta.directory_tree_rename_visibility`；现有 13 个场景 ID 和行为保持兼容。
- 协议从 7 升到 8，Build 从 `dingofs-test-r5` 升到 `dingofs-test-r6`；混合版本握手必须拒绝。
- 不接管既有目录、不覆盖改名目标、不跟随路径父目录符号链接、不提供 RemoveAll。
- writer 变更必须匹配所有权与身份；reader 只能读取；失败后身份不确定时保留现场。
- 树为 old-tree/{root.bin,left/data.bin,right/data.bin}，分别 4/8/12 KiB；顶层改名为 new-tree；最低校验量 49,152 字节。
- 40 集群使用 dingofs-main-auto、MDS 10.220.32.42:26900；两个独立 Managed 客户端，10 秒 bounded-convergence。默认组和关闭读端元数据缓存组分别记录结果；通过组重复一次。
- 不诊断此前缓存问题，不修改产品客户端，不放宽窗口；不宣称并发原子快照、目录分页、故障恢复或内部缓存命中。
- 本工作区没有可用 Git 元数据，不执行虚构的提交。每任务验证后更新 `.superpowers/sdd/2026-10-10-directory-tree-rename/progress.md`；如将来进入 Git 工作区，才另行执行明确范围的提交。
- 本地命令统一使用 `GOCACHE=/tmp/go-auto-cache GOMODCACHE=/tmp/go-auto-mod /usr/local/go/bin/go`；以下命令中的 `go` 表示该前缀下的可执行文件。

## Review Focus

- 合法但非规范的路径（重复分隔符、尾斜杠）不能绕过所有权索引；Task 1 表驱动拒绝测试。
- 目录改名后保留原前缀的条目不能清理错误对象；Task 2 验证所有后代迁移及 old/new 前缀边界。
- 目录里混入外来文件时不能递归清理用户数据；Task 2 验证拒绝改名、保留外来内容并汇总清理错误。
- 未知写入结果或改名后身份验证失败不能重试操作或猜测清理；Task 2 不安全状态测试和 Task 3 丢响应测试。
- 空目录列表和不存在目录不能序列化成同一种证据；Task 4 报告 round-trip 测试固定两者的表示。

## 文件边界

新增 `internal/drivers/posix/path_linux.go`：严格相对路径、固定父目录描述符解析。新增 `directory_linux.go`：目录创建/删除、树所有权迁移和验证；原 `root_linux.go` 只接入这些辅助函数，不做无关重构。

新增 `internal/cases/directory_tree_rename.go` 与测试/YAML。已有 protocol/helper/supervisor、catalog、runner/dual、report/model 作有界增量修改。各任务的测试与生产文件一起完成，不单独设脚手架任务。

---

### Task 1: 严格子路径与描述符约束

**Files:** Create `internal/drivers/posix/path_linux.go`, `path_linux_test.go`; modify `root_linux.go`; test `root_linux_test.go`.

**Interfaces:**
- Produces `SafeRelativePath(path string) bool`，不接受根目录占位符。
- Produces `(*Root).openParent(path string, mutation bool) (parent *os.File, leaf string, err error)`；成功后调用方必须关闭 parent。mutation 检查父目录所有权；父目录通过逐分量 directory/no-follow 打开并固定。
- Existing file methods retain signatures. Single-level paths remain valid. Task 2 supplies owned directory records; until then nested writes without owned parents are rejected.

- [ ] 写 `TestSafeRelativePath`：接受 `file`、`tree/left/data.bin`；拒绝空串、绝对路径、`.`、`..`、`a/../b`、`a//b`、`a/`、反斜杠、NUL 和换行。
- [ ] 写 `TestNestedPathsRefuseSymlinkParents` 与 `TestPinnedParentDoesNotEscapeInstance`：实例外 sentinel 在读写/删除尝试后内容不变；父目录符号链接被拒绝；固定的父描述符不因路径替换而指向实例外。
- [ ] 跑 `go test ./internal/drivers/posix -run 'TestSafeRelativePath|TestNestedPaths|TestPinnedParent' -count=1`，确认新增校验/解析缺失导致 RED，而非环境故障。
- [ ] 实现路径解析，使用 fd-relative no-follow 逐层打开，不以 Clean 后的路径替代原输入校验。接入 OpenFile、OpenFileDirect、Stat、Exists、Remove、Truncate；所有写端叶对象身份检查仍保留。SafeName 及 namespace 校验不变。
- [ ] 跑上述测试及 `go test ./internal/drivers/posix -count=1`，确认 GREEN；记录检查点。不存在目录保留原始 ENOENT，安全拒绝返回普通 error。

### Task 2: 目录所有权、改名与可控清理

**Files:** Create `internal/drivers/posix/directory_linux.go`, `directory_linux_test.go`; modify `root_linux.go`, test `root_linux_test.go`.

**Interfaces:**
- Consumes Task 1 SafeRelativePath/openParent。
- Produces `(*Root).Mkdir(path string) error`, `ReadDirAt(path string) ([]string,error)`, `Rmdir(path string) error`。
- Extends `Rename(oldName,newName string) error`, `Close(clean bool) error`；保留原 ReadDir()。
- Root 增加 `dirMode os.FileMode`, `ownedDirs map[string]os.FileInfo`, `unsafeMutation bool`。不安全状态拒绝变更/自动删除；只读关闭不删除 writer 对象。

- [ ] 写 `TestOwnedDirectoryTreeRename`：通过 Mkdir 建三层对象，排他创建文件，改名后所有 old 前缀索引消失，new 前缀身份不变；删除文件、由深到浅 Rmdir 后实例为空。目录权限普通实例为 0700，跨主机沿用配置权限。
- [ ] 写 `TestDirectoryMutationSafety`：reader 操作拒绝、未拥有源拒绝、目标存在不覆盖、自身子树目标拒绝、替换目录拒绝、非空 Rmdir 不删除内容。`old-tree-extra` 不得被前缀迁移误改。
- [ ] 写 `TestDirectoryTreeForeignEntriesArePreserved` 和 `TestCloseCleansOwnedTreeDeepestFirst`：混入 sentinel 时改名拒绝，清理不删除 sentinel，返回清理错误；正常树可在未运行用例显式清理时回收。
- [ ] 写 `TestRenameIdentityFailureRetainsTree`：用最小私有 syscall/确认钩子模拟 rename 成功后身份验证失败，unsafeMutation=true，后续写/rename/remove/rmdir 与自动清理拒绝；原数据保留，不能重新发 rename。钩子仅测试注入，默认真实系统调用。
- [ ] 跑 `go test ./internal/drivers/posix -run 'TestOwnedDirectory|TestDirectoryMutation|TestDirectoryTreeForeign|TestCloseCleansOwned|TestRenameIdentity' -count=1`，确认 RED。
- [ ] 实现排他 Mkdir、空目录 Rmdir、排序 ReadDirAt、树身份预检和原子 no-replace Rename；成功确认后统一迁移目录与文件索引。Close 文件优先、目录深度逆序，错误用 errors.Join 汇总；不要变更 runner 的失败现场保留策略。
- [ ] 跑 `go test ./internal/drivers/posix -count=1` 和 `go test -race ./internal/drivers/posix -count=1`，确认 GREEN，记录检查点。

### Task 3: 协议与双 actor 接入

**Files:** Modify `internal/executor/protocol.go`, `helper_linux.go`, `supervisor_linux.go`, `protocol_test.go`, `internal/cases/catalog.go`, `internal/runner/dual.go`; test `internal/executor/group_session_integration_test.go`, `internal/runner/scenario_metadata_test.go`.

**Interfaces:**
- Consumes Task 2 Root operations。
- Produces Supervisor `Mkdir(ctx context.Context,path string) (OpResult,error)`, `ReadDirAt(ctx context.Context,path string) ([]string,OpResult,error)`, `Rmdir(ctx context.Context,path string) (OpResult,error)`。
- Produces `cases.DirectoryClient` with these three methods；CaseContext 增加 `WriterDirectory, ReaderDirectory DirectoryClient`，dual runner 传入 writer/reader Supervisor。
- Protocol=8、Build="dingofs-test-r6"；ops="mkdir","readdir_at","rmdir"，仅使用既有 Path。原 readdir 仍禁止非空 Path。

- [ ] 写 `TestDirectoryProtocolRoundTrip`：两个独立 helper 创建树、reader 列举子目录、writer 改名、reader 新路径可读/旧路径 ENOENT，reader mkdir/rmdir 拒绝；原无参数 ReadDir 不回归。
- [ ] 扩展握手测试 `TestDirectoryProtocolRejectsPreviousVersion`：版本 7 或旧 Build 被拒绝，不能开始目标变更。
- [ ] 写/扩展丢响应测试 `TestLostDirectoryMutationIsUnknownAndNotRetried`，事件 Unknown=true，无隐式重试；目标实例保留。与已有 lost-write 用同类真实 helper 故障夹具。
- [ ] 跑 `go test ./internal/executor ./internal/runner -run 'TestDirectoryProtocol|TestLostDirectoryMutation' -count=1`，确认 RED。
- [ ] 添加三个 Supervisor/helper 操作和 DirectoryClient 接线，保留状态检查、超时、传输错误与 OpResult.Errno 分层；不新增 shell 执行入口。
- [ ] 跑 `go test ./internal/executor ./internal/runner -count=1`，确认 GREEN；记录检查点。

### Task 4: YAML 用例、逐路径判定与报告

**Files:** Create `internal/cases/directory_tree_rename.go`, `directory_tree_rename_test.go`, `internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml`; modify `internal/cases/registry.go`, `internal/cases/registry_test.go`, `internal/report/model.go`, `internal/report/model_test.go`, `internal/cli/cases_test.go`, `internal/cases/README.md`, `docs/generated/scenario-catalog.md`; test `internal/executor/group_session_integration_test.go`.

**Interfaces:**
- Consumes DirectoryClient + existing Client/MetadataClient/Checks。
- Produces `DirectoryTreeRenameVisibility(ctx context.Context,c *CaseContext) error`，注册 ID `meta.directory_tree_rename_visibility`。
- VisibilityObservation 增加 `DirectoryEntries map[string][]string` (`json:"directory_entries,omitempty"`)。用 `""` 表示实例根，值为 [] 表示存在的空目录；不存在目录不加入 map，PathMismatches 记录 `<path>:readdir-ENOENT`，errno 与检查键保留预期/实际。不改变既有字段语义。

- [ ] 写 `TestDirectoryTreeRenameVisibility` 表驱动替身：正常、旧目录/旧文件 stat 残留、旧文件仍可读取、缺新文件、额外目录项、错误目录类型/权限、错误文件大小、等长错误内容、旧目录列举仍成功、bounded 延迟通过与 close-to-open 首次失败。每种异常不能 PASS，证据包含具体路径。
- [ ] 写成功契约断言：三个阶段顺序 baseline/rename/cleanup，内容 VerifiedBytes=49152，全部检查键恰好与 Definition.RequiredChecks 对应，最终实例空。先 Lookup 新 ID，缺场景时 RED。
- [ ] 跑 `go test ./internal/cases -run TestDirectoryTreeRename -count=1`，确认 RED。
- [ ] 实现 YAML 与 handler，写入 4/8/12 KiB 确定性内容；baseline 预热新名 ENOENT；rename 检查旧 stat/open/readdir ENOENT 和全部新树条件；cleanup 检查全部新旧路径消失。每轮重新观测全部条件，计时从最后变更返回开始，最终轮才记账，逐文件长度和完整内容分别验证，min_verified_bytes=49152。
- [ ] 实现 report DirectoryEntries；新增 `TestDirectoryEntriesRoundTrip` 于 `internal/report/model_test.go`：空列表编码为 []，不存在目录没有 map 项且存在相应 mismatch，旧报告无该字段仍可解析。写 baseline/rename 四个目录实际列表，不填入预期清单冒充观测。
- [ ] 更新 YAML operations 为 write/read/stat/readdir/rename/unlink/mkdir/rmdir；当前 validator 没有 operation 枚举或预检能力表，不为本例引入新能力子系统。只验证非空声明且保持既有语义；定义模型不变。
- [ ] 两 helper 测试接入新场景与 DirectoryClient；更新注册 ID、CLI 14 definitions、设计说明，运行 `go run ./cmd/dingofs-test-runner-cases-doc`。
- [ ] 跑 `go test ./internal/cases ./internal/report ./internal/cli ./internal/executor -count=1` 与生成文档 `--check`，确认 GREEN；记录检查点。

### Task 5: 全量验证与 40 集群验收

**Files:** Create `configs/local/40-directory-tree-rename.yaml`, `docs/40-directory-tree-rename-validation.md`, `40-directory-tree-rename-report.json`, `40-directory-tree-rename-repeat-report.json`, `40-directory-tree-rename-evidence.json`; modify README and task ledger。

**Interfaces:** Consumes Tasks 1–4 binary; produces reproducible local checks plus independently labelled profile evidence。实机 FAIL 是验收结果，不代表本任务可以把测试改到 PASS。

- [ ] 配置沿用 `configs/local/40-batch-namespace.yaml` 环境和 lifecycle；组名 `directory-tree-rename-baseline`、`directory-tree-rename-reader-metadata-off`；端口 11053/11054、11055/11056。timeout=5m，coverage=strict，两个组均 required 新 ID，coverage_version=`40-directory-tree-rename-v1`。SSH 只读确认端口未占用；有占用时选择并记录未占用端口，不停止其他服务。
- [ ] 跑 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`，全部 exit 0；异常先处理本实现的回归，不借机处理旧产品缓存问题。
- [ ] 构建 `go build -buildvcs=false -o /tmp/dingofs-test-directory-tree-rename ./cmd/dingofs-test-runner`；运行 `cases validate`（14 个）、`cases show meta.directory_tree_rename_visibility`、生成目录 `--check`，核对步骤/用途和最低字节量。
- [ ] 算 SHA256，将 binary/config 上传 40 节点，并以 dingofs 身份安装到新的 `/home/dingofs/dingofs-test/directory-tree-rename-<hash8>/`，文件权限 binary=0700、config=0600。不覆盖旧版本；从专用目录 cd 后执行 plan，两个组必须 READY。
- [ ] 运行两个组，完整保存 RunID/exitcode/原报告，按组判定。任一通过组单独重复一次；若无组通过，记录无可重复通过组，不修改契约。失败时记录实际到达阶段、失败键和路径，不推断后续阶段。
- [ ] 读取实际 writer/reader 启动参数、资源日志与报告；保存过滤后的缓存/元数据参数证据。核对本地/远端报告 SHA256 一致，检查全部测试 PID 不存在及对应 session 挂载无残留。失败实例可能按 runner Retain 留下数据，应明确说明，不删除其他用户数据。
- [ ] 写验收文档及 README 链接，说明逐组结果、失败现场保留、顺序观察边界与缓存命中限制；填写全部任务检查点。无实机全部 PASS 证据时不能称“全场景通过”。
- [ ] 最后审查所有权/符号链接/失败清理和契约对应关系，复跑受影响测试及生成目录检查，交付已完成实现和真实验收结论。

## 计划自审与执行方式

覆盖核对：安全约束→Tasks 1/2；接口与协议→Task 3；树场景/证据→Task 4；实机与资源→Task 5。依赖顺序固定，不并行修改相邻接口。保留现有失败实例 Retain 行为，资源回收与数据清理分别表述。

建议沿用此前用户选择的 Native：本会话逐任务实现、执行 TDD 与验证，最后独立审查安全边界。当前只完成计划；用户审阅通过后再使用 executing-plans 技能开始代码实现。
