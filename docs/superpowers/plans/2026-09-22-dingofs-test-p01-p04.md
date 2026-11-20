# DingoFSTest P01-P04 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans for native execution, or superpowers:subagent-driven-development only if the user selects delegation. Steps use checkbox (`- [ ]`) syntax. 先审阅本计划，再逐任务执行；不因本文件存在而跳过审批或真实目标确认。

**Goal:** 交付 R0 和 R1-A：已有挂载点可自测，同一套 Go 场景可在最小 Managed 环境执行，同一 client/cache 配置组只准备和回收一次。

**Architecture:** 普通 Go 场景通过受监督 helper 执行目标 I/O；Runner 私有持有必要检查和结果判定。Attached 与 Managed 通过 GroupSession 统一绑定逻辑角色，实例只拥有自己的目录、actor 和句柄；P01-P04 配置组及实例均串行。

**Tech Stack:** Linux、Go 1.24；P01-P02 标准库，P03 使用 `go.yaml.in/yaml/v3` 解析配置。单二进制 `dingofs-test`，根包 `dingofstest`，不引入流程 DSL。

**Spec:** [DingoFSTest 完整设计](../../../dingofs-test-design.md)，尤其第 2、5、6、7、12、13、15、16 节。本文仅覆盖 P01-P04，不代表 P05-P09 已实施。

## Global Constraints

以下为设计约束原文，适用于全部任务：

- 首版 Linux，Go 实现，单二进制 CLI 与小型 Go API 共用内核。
- 默认使用已有文件系统，不自动部署 MDS、不创建文件系统、不要求对象存储密钥。
- 场景仅表达逻辑角色、行为、语义和验证前提，不填写主机、挂载命令、物理锁或调度并发数。
- Attached 客户端和 borrowed 缓存不因普通测试被卸载、重启、改配置或全局清理。
- 准备、执行、恢复、回收均在资源保留范围内；取消不等于跳过恢复。
- 预期模型、日志和报告存放在被测文件系统之外。
- 缺能力、检查遗漏、执行失联和证据不足不得伪装为通过。
- 单端、多端、并发、缓存路径和持久性分别给出证据，不相互替代。
- 生命周期只在一次运行内复用；跨运行复用和多 Runner 协调不是首版前提。
- 真实测试必须显式选择目标；单元测试不自动扫描挂载点或连接集群。

本批工作在 `/mnt/disk3/sun-ai/go-auto` 中新增代码与文件，不修改之前的七份 MD，不搬迁目录、不初始化 Git 仓库、不自动提交。过程记录另建 `docs/p01-p04-progress.md`。

## Review Focus

1. 已有挂载被误当 owned、启动器自动处理旧挂载：拒绝占用目录，只控制本次身份匹配的进程/挂载；任务 2、6、7、8。
2. 用户路径包含空格、符号链接、bind 别名或指向被测文件系统的产物目录：不通过 shell 拼接，不越界写入/清理；任务 2、3、7。
3. 写入结果丢失、close 失败、部分写入或 helper 无法退出：保留实际结果和 unknown，不重发修改，不虚报清理；任务 2、4、7。
4. 场景漏检查、改契约、重复检查或全部被跳过：Runner 不可变清单与结果快照阻止假通过；任务 1、3、4、8。
5. 同组第二个客户端准备失败、一个实例失败、配置变更后误复用：回滚 owned 资源，区分断言失败与组污染；任务 5、6、7、8。

## 0. 开始条件与范围

- 已确认 `/usr/local/go/bin/go` 为 `go1.24.2 linux/amd64`；以下命令均从项目根执行，默认不改 shell PATH。
- 当前没有 Go 工程或 Git 仓库。用户已确认正式仓库地址尚未确定，首批使用 `module dingofs-test`；不发布、不冒用组织地址，正式发布前统一为真实仓库路径。根包始终为 `dingofstest`。
- 所有命令示例都是实施步骤，不表示本次已运行代码测试或挂载。真实验收前明确 client 二进制、文件系统、MDS、work_root、output 及是否允许创建本次客户端。
- 本批只做本机、已有文件系统、框架 owned client、无缓存服务控制；borrowed cache 作为禁止回收的资源边界测试。owned cache、远程命中、跨客户端一致性和并发属于 P05-P09。
- P04 用两个已核验的客户端缓存参数组合验证 Profile 复用，不用功能读写通过冒充缓存路径证明。
- P01 的缺失取消/清理能力必须显示为阶段限制；P01 不能单独宣称 R0 完成。P02 后才允许 R0 真实验收，P04 后才验收 R1-A。

### 0.1 已核对的本地依据

| 依据 | 影响实现的事实 |
| --- | --- |
| [client/main.cc](../../../../dingofs/src/client/main.cc) | 启动形状为 `dingo-client [OPTIONS] <meta-url> <mountpoint>`；有旧连接自动卸载逻辑，不能把用户挂载当启动目录 |
| [common/flag.cc](../../../../dingofs/src/common/flag.cc) | `--conf` 使用 gflags 文件，模板输出 `--key=value`；argv 后解析 |
| [fuse_server.cc](../../../../dingofs/src/client/fuse/fuse_server.cc) | 挂载和可能的升级接管在客户端内部执行；必须预先拒绝已有挂载 |
| [options/common.cc](../../../../dingofs/src/common/options/common.cc) | 存在 `daemonize` 参数，最小 Managed 显式要求前台运行 |
| [local_block_cache.cc](../../../../dingofs/src/cache/local/local_block_cache.cc) | 本地 cache_store、enable_cache、enable_stage 的来源 |
| [options/client.cc](../../../../dingofs/src/common/options/client.cc) | vfs_data_writeback 的来源 |

这些是当前源码，不代表待测二进制版本。P03 保存其实际 `--version`、`--help`、模板以及启动参数证据，不凭源码猜测所有部署版本均支持。

YAML 使用官方维护的 [go.yaml.in/yaml/v3](https://pkg.go.dev/go.yaml.in/yaml/v3)，利用结构化解码和 KnownFields；显式拒绝多文档、重复键和本批不支持的字段。计划固定 `v3.0.5`；其 [go.mod](https://github.com/yaml/go-yaml/blob/v3.0.5/go.mod) 声明 Go 1.16，可纳入当前 Go 1.24 工具链验证。P03 执行 `/usr/local/go/bin/go get go.yaml.in/yaml/v3@v3.0.5` 并固定 go.sum；本次只核对文档，不下载依赖。

### 0.2 任务执行纪律

每任务执行：写下反例和预期失败 -> 最小可编译接口 -> 运行看到语义失败 -> 实现最小行为 -> 定向测试与 `go test ./...` -> 记录证据。接口尚不存在产生的编译错误只能作为准备步骤，不冒充已经验证判定器。

每个复选步骤再按小提交粒度实施。代码中无故障测试开关，fixtures 留在 `_test.go` 或 `testdata`。无 Git 仓库时只记录修改和测试，不自动创建仓库；以后经确认建立 Git 后再按已完成任务提交。

## 1. 文件地图

下表中的生产 Go 文件均配同名 `_test.go`，按任务逐个创建，不先生成空包。

| 任务 | 文件 | 职责 |
| --- | --- | --- |
| 1 | `go.mod`、`internal/check/payload.go`、`ledger.go`、`internal/report/model.go` | 独立预期、私有契约、结果快照 |
| 2 | `internal/executor/protocol.go`、`supervisor_linux.go`、`helper_linux.go`、`testhelper_test.go`、`internal/drivers/posix/identity_linux.go`、`root_linux.go` | helper、结构化 I/O、目标边界 |
| 3 | `internal/cases/catalog.go`、`smoke.go`、`internal/runner/run.go`、`internal/report/json.go`、`internal/cli/cli.go`、`cmd/dingofs-test/main.go`、`dingofstest.go` | Attached 纵向闭环 |
| 4 | `internal/executor/cancel_linux.go`、`internal/environment/cleanup_linux.go`、`internal/report/junit.go`、`tests/r0_test.go` | 有界退出、专属清理、R0 验收 |
| 5 | `internal/environment/spec.go`、`internal/drivers/dingofs/profile.go`、`command.go`、`internal/config/load.go`、`profiles/README.md` | 配置、Profile 和命令构造 |
| 6 | `internal/environment/session.go`、`reservation.go`、`journal.go`、`attached.go` | 公共生命周期、保留和所有权 |
| 7 | `internal/environment/managed.go`、`internal/drivers/dingofs/process_linux.go` | 真实客户端启动/卸载适配 |
| 8 | `internal/cases/overwrite.go`、`tests/group_session_test.go`、`tests/real_environment_test.go`、`examples/local-managed.yaml`、`docs/p01-p04-usage.md` | 两配置、多场景、回滚及验收 |

依赖方向：root/CLI -> runner -> environment/cases/check/report；cases 只依赖逻辑 Client 接口与 check；executor 不依赖具体场景；DingoFS driver 不依赖 runner。公共 root 包不被 internal 包反向导入。

## Task 1: 独立数据与不可变判定（P01）

**Files:** 创建任务 1 对应文件和测试。

模块引导内容如下，不初始化仓库或搬迁目录：

```go
module dingofs-test

go 1.24.0
```

**Interfaces:** 本批的必要检查键使用稳定字符串，如 `content/v1`，不增加通用表达式；此命名同时区分代际。CaseResult 是结果快照，不传入场景。

```go
// internal/check
type Spec struct { Required []string; MinVerifiedBytes int64 }
type Ledger struct { /* 契约、记录、互斥与冻结状态均为未导出字段 */ }
func New(spec Spec) (*Ledger, error)
func Payload(seed uint64, object string, generation, offset uint64, size int) ([]byte, error)
func (l *Ledger) Content(key string, expected, actual []byte) error
func (l *Ledger) Length(key string, expected, actual int64) error
func (l *Ledger) Errno(key string, expected, actual int) error
func (l *Ledger) Bool(key string, expected, actual bool) error
func (l *Ledger) Finish() report.CaseResult

// internal/report
type Status string // 常量值 PASS, FAIL, SKIP, ERROR, INCONCLUSIVE
type CheckResult struct { Key string; Passed bool; Detail string }
type CaseResult struct {
    ID string
    Status Status
    Required []string
    Checks []CheckResult
    VerifiedBytes int64
    Errors []string
}
type Report struct {
    SchemaVersion int
    RunID string
    Seed uint64
    Cases []CaseResult
    Errors []string
    CleanupErrors []string
    Cancelled bool
}
func (r Report) ExitCode() int
func (r Report) Passed() bool
```

- [ ] 写下首个反例，测试文件用完整 import 编译；下例以 `package check` 执行：

```go
func TestContractIsCopiedAndMissingCheckCannotPass(t *testing.T) {
    s := Spec{Required: []string{"content/v1", "content/v2"}}
    l, err := New(s)
    if err != nil { t.Fatal(err) }
    s.Required[1] = "content/v1"
    if err := l.Content("content/v1", []byte("v1"), []byte("v1")); err != nil { t.Fatal(err) }
    if got := l.Finish(); got.Status != "INCONCLUSIVE" { t.Fatalf("got %s", got.Status) }
}
```

- [ ] 运行 `/usr/local/go/bin/go test ./internal/check ./internal/report -v`，记录契约被浅拷贝或遗漏检查被误判的红灯。
- [ ] Payload 使用固定字段编码和 SHA-256 分块派生；独立参数包含 seed、长度前缀 object、generation、块索引。按 offset 切片，负数长度和 offset 溢出返回错误。测试相同输入复现、跨块切片一致、不同代际/对象、零长度及坏参数。
- [ ] New 深拷贝 Required，拒绝空或重复必要键、负工作量。各检查方法实际比较并计量；重复或未知键记录协议错误，不能覆盖旧结果。Finish 冻结并返回深拷贝，重复 Finish 不改变结果；Finish 后写入返回错误并由 Runner 记录，不改既有快照。
- [ ] 写同长度翻转一位、只有 v1 没有 v2、重复 v1、内容不足、errno 成功但内容字节为零、结果快照修改不污染 Ledger 的测试。Ledger 未知/重复键 -> ERROR；已知内容不符 -> FAIL；纯遗漏 -> INCONCLUSIVE。
- [ ] ExitCode 测试取消 130、ERROR 2、FAIL 1、必测 SKIP/INCONCLUSIVE/空集合 3，其余必需项全 PASS 才为 0。Passed 必须与 ExitCode 为 0 一致。
- [ ] 全量 `/usr/local/go/bin/go test ./...`；进度记录 P01 判定部分完成，尚无目标 I/O。

## Task 2: 最小 helper 与 Attached 边界（P01）

**Files:** 创建任务 2 文件和测试；不实现第二套控制端直接 I/O 路径。

**Interfaces:** 以下类型定义在 executor，cases 在任务 3 定义相同方法集合的消费方接口。

```go
type Identity struct {
    MountID uint64
    Root string
    FSType string
    Source string
}
type OpResult struct { Bytes int64; Errno int }
type StartSpec struct {
    RunID, SessionID, InstanceID, ActorID string
    Mount, OutputDir string
    RequestTimeout time.Duration
}
type Supervisor struct { /* 子进程、协议序号与目标身份私有持有 */ }
func Start(ctx context.Context, executable string, spec StartSpec) (*Supervisor, error)
func Serve(ctx context.Context, input io.Reader, output io.Writer, stderr io.Writer) error
func (s *Supervisor) Identity() Identity
func (s *Supervisor) WriteFile(ctx context.Context, path string, data []byte) (OpResult, error)
func (s *Supervisor) ReadFile(ctx context.Context, path string) ([]byte, OpResult, error)
func (s *Supervisor) Remove(ctx context.Context, path string) (OpResult, error)
func (s *Supervisor) Exists(ctx context.Context, path string) (bool, OpResult, error)
func (s *Supervisor) Close(ctx context.Context) error
```

外层 error 表示执行/传输错误，目标 errno 位于 OpResult；失联修改的 unknown 保存到私有操作事件，不能用 Bytes=0 推断没有修改。Identity 仅为当前 Linux 挂载证据，不当作跨客户端全局 FS ID。

- [ ] 在 `testhelper_test.go` 建立 `startTestHelper(t *testing.T) (*Supervisor, string)`：创建临时目标与独立 output，启动当前测试二进制，TestMain 专用分支绑定测试根与 mountinfo fixture 后执行生产 Serve；返回已握手 Supervisor 和目标根，并用 t.Cleanup 有界回收。fixture 只替换挂载身份来源，读写真实文件；生产 CLI 无跳过身份检查开关。

```go
func TestMissingFilePreservesTargetErrno(t *testing.T) {
    s, _ := startTestHelper(t)
    data, got, err := s.ReadFile(context.Background(), "missing")
    if err != nil { t.Fatalf("unexpected transport failure: %v", err) }
    if got.Errno != int(syscall.ENOENT) || len(data) != 0 {
        t.Fatalf("result=%+v data=%q", got, data)
    }
}
```

- [ ] 追加真实 Serve 请求缺失相对文件的测试：确认收到 ENOENT 而非空内容成功；替换服务端实际读取为成功应使该测试失败。运行 `/usr/local/go/bin/go test ./internal/executor ./internal/drivers/posix -v` 观察红灯。
- [ ] 协议使用 JSON 帧，header 含版本、run/session/instance/actor、sequence 和固定命令枚举；unknown 字段、错身份、重复/乱序序号、超限帧拒绝。限制单帧 1 MiB、payload chunk 64 KiB；文件可跨帧，不把 64 KiB 当单文件上限。
- [ ] WriteFile 是完整写入+close 的高层方法：分块记录确认字节、短写继续已知剩余区间，无进展或 close 失败明确返回。ReadFile 首批最多 1 MiB，有界拒绝超限，不无限读被意外增长的文件；后续按场景扩展流式 API。R0 默认只用 64 KiB。
- [ ] posix 驱动解析 mountinfo，匹配挂载根并保存身份；准备在 helper 内完成。根与 `.dingofs-test` 的 symlink、`../`、绝对实例路径拒绝；目录句柄下操作，目标身份变更终止。output 的已有父目录必须能排除同一被测文件系统和别名，否则拒绝。
- [ ] mountinfo 解码测试含空格转义、bind 根和堆叠挂载；真实临时目录测试由内部测试工厂绑定受控根，不放宽生产挂载校验。目标探测也走 helper，控制端不得通过 Stat/EvalSymlinks 回退访问目标。
- [ ] argv 按 slice 调用，stdout 仅协议，stderr 有界。握手校验协议版本和兼容构建标识，不比较测试宿主可执行文件与 helper 全文件哈希。全量测试并记录 P01 helper 能力。

## Task 3: CLI/API 共用 Attached smoke（P01）

**Files:** 创建任务 3 文件及测试；使用任务 1、2，不能在场景内 mount/unmount。

**Interfaces:**

```go
// internal/cases，只列实际需要的方法。
type Client interface {
    WriteFile(context.Context, string, []byte) (executor.OpResult, error)
    ReadFile(context.Context, string) ([]byte, executor.OpResult, error)
    Remove(context.Context, string) (executor.OpResult, error)
    Exists(context.Context, string) (bool, executor.OpResult, error)
}
type Checks interface {
    Content(string, []byte, []byte) error
    Length(string, int64, int64) error
    Errno(string, int, int) error
    Bool(string, bool, bool) error
}
type CaseContext struct { Client Client; Checks Checks; Seed uint64 }
func Smoke(ctx context.Context, c *CaseContext) error

// root package dingofstest；runner 有对应内部输入，根包负责转换。
type Options struct {
    Mount, OutputDir, HelperPath string
    Seed uint64
    Timeout time.Duration
}
type Report = report.Report
func Run(ctx context.Context, options Options) (Report, error)
// internal/cli
func Main(ctx context.Context, args []string, stdout, stderr io.Writer) int
// internal/report
func WriteJSON(outputDir string, result Report) error
```

CaseContext 中的 Checks 是窄方法接口，**不包含 Finish**；Runner 保留 Ledger 指针并负责冻结和生成最终状态。场景不能通过公共上下文修改 Required 或 Report。

- [ ] 写 CLI 及场景失败测试：下例包装真实文件行为的内部测试 Client，包装器仅篡改读取结果，不替代业务操作。

```go
type corruptingClient struct { Client }
func (c corruptingClient) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
    b, r, err := c.Client.ReadFile(ctx, p)
    if err == nil && r.Errno == 0 && len(b) > 0 { b[0] ^= 1 }
    return b, r, err
}
```

- [ ] `/usr/local/go/bin/go test ./internal/cases ./internal/runner ./internal/cli -v`：正常读取通过；同长度损坏必须 FAIL，不能 ERROR 或 PASS。read errno 与 transport error 分别保留，JSON 写入失败退出 2。
- [ ] smoke 必要键固定为 `write-complete/v1`、`length/v1`、`content/v1`、`deleted`；payload 固定默认 64 KiB，最少校验 65536 字节。创建/写入/close 后 reopen/read，比较长度与内容，再 remove/确认不存在。无 fsync 断言，因此不标持久性覆盖。
- [ ] CLI 本阶段仅提供 `run --mount PATH [--output DIR] [--seed N] [--timeout D]` 和 help/version；默认 seed 1、timeout 30s。拒绝未知选项、多个目标、空路径、非正 timeout 及多余位置参数。CLI 显式把当前二进制绝对路径交给 helper；Go API 使用 HelperPath 或 PATH 查找。
- [ ] output 默认 `./output/<run-id>`，用户指定 output 时也在其下创建排他 run-id 目录；先经 helper 验证安全位置再写产物。参数校验失败不能写目标，创建报告失败不能继续测试。保存 run-id、seed、目标身份、契约、必要检查与实际结果。
- [ ] 写出临时 JSON 后 rename 发布；终端只有在最终产物成功时给出路径。Report.Passed 用于 Go API 示例，nil error 不等于通过。全量测试与 `/usr/local/go/bin/go build -o bin/dingofs-test ./cmd/dingofs-test-runner`。

## Task 4: 有界取消、清理与 JUnit（P02）

**Files:** 创建任务 4 文件，修改 executor/runner/report 及测试；此任务完成才形成 R0。

**Interfaces:** report 包新增 `WriteJUnit(outputDir string, result Report) error`；`Supervisor.Close(ctx)` 负责 helper 收尾，目标目录清理由 helper 执行，控制端不直接 RemoveAll。

- [ ] 写真实子进程 fixtures：握手后不响应、写请求收到后退出、晚到响应、stderr 持续输出、finalize 失败。用通知管道同步，避免固定 sleep 造成偶发结果。
- [ ] 写取消测试：每项记录请求计数和事件序号，写响应丢失后次数必须为 1，修改结果 unknown，Report 非 PASS；准备阶段和清理阶段同样覆盖超时。

```go
func TestEmptyRunCannotPass(t *testing.T) {
    r := report.Report{}
    if r.ExitCode() != 3 || r.Passed() { t.Fatal("empty run accepted") }
}
```

- [ ] `/usr/local/go/bin/go test ./internal/executor ./internal/environment ./internal/report ./internal/runner -v`，证明阻塞/清理/检查遗漏反例在修复前失败。
- [ ] 默认请求期限来自 run timeout，回收宽限默认 2s 后 kill，额外最多 2s 观察；另设独立 5s 清理 Context。进程等待和协议复制都需有界，未退出时保存 PID+启动标识+残留，不无限 Wait。以可控 fixture 验证 API 时限；不在普通测试中故意制造真实不可中断内核 I/O。
- [ ] 数据目录由随机 run/instance 排他创建并记录所有权；成功只回收日志内本次对象，失败默认保留证据。用户 sentinel、未知新文件、替换 symlink、被替换挂载一律不得误删；历史 `.fstest` 目录不接管。
- [ ] 添加 `CaseResult` 原始失败和 `Report.CleanupErrors` 同时存在的测试。必要检查冻结前停止所有 actor，迟到结果不得补 PASS；取消返回 130，其他错误仍保留。
- [ ] JUnit 用 encoding/xml：FAIL -> failure，ERROR -> error，INCONCLUSIVE -> error(type=inconclusive)，SKIP -> skipped；必测跳过及空集合另生成 coverage error，不能绿色。run 清理/产物问题单独 infrastructure testcase。
- [ ] 全量 `/usr/local/go/bin/go test -race ./...`、`/usr/local/go/bin/go vet ./...`；记录真实挂载“未验收”，直到显式目标测试完成。

## Task 5: 配置解析、Profile 与命令合同（P03）

**Files:** 创建任务 5 文件和测试，按需增加 go.sum。首版不支持 base conf 导入、任意参数覆盖、cache daemon 部署和远端节点，显式拒绝相关输入。

**Interfaces:** environment 只保存规范化配置；DingoFS driver 返回渲染命令，不启动进程。

```go
// internal/environment
type ClientSpec struct { Role, Profile, Mount string }
type GroupSpec struct {
    ID, Mode, Filesystem, ClientBinary, WorkRoot string
    RunID, SessionID string // Runner 生成，不从用户 YAML 接受。
    MDS []string
    Clients []ClientSpec
    Cases []string
}
type Config struct { Groups []GroupSpec; OutputDir string; Seed uint64 }
// internal/config
func Load(r io.Reader) (environment.Config, error)
// internal/drivers/dingofs
type Rendered struct {
    Binary string
    Args []string
    ConfigPath string
    Flags map[string]string
    Profile, Version string
}
type RuntimePaths struct { Mount, CacheDir, LogDir, ConfigPath string }
func Render(g environment.GroupSpec, c environment.ClientSpec, paths RuntimePaths, version string) (Rendered, error)
```

加载结构对应最终设计的 environment/groups/run，由 Load 转为上述内部记录。groups.clients 从 map 转为按 role 排序的 slice；首批每组支持一个 primary，任务 7 回滚测试内部可用两个角色，不能把多角色存在声称为跨端一致性已完成。

- [ ] 用实际 YAML 写失败测试，unknown 字段、重复 group 名、重复键、多文档、空 clients、未知 profile、未实现套件都拒绝；有 spaces 的路径保留完整字符串，不走 shell。

```go
func TestLoadRejectsUnknownField(t *testing.T) {
    const valid = `version: 1
environment:
  mode: managed
  driver: dingofs
  filesystem: testfs
  mds: ["127.0.0.1:6700"]
  client_binary: /opt/dingofs/dingo-client
  work_root: /tmp/dingofs-test-work
groups:
  - name: local
    clients:
      primary: {profile: "test:local-read-on"}
    cases: [fs.smoke]
run:
  output: /tmp/dingofs-test-results
`
    if _, err := Load(strings.NewReader(valid)); err != nil { t.Fatalf("valid config: %v", err) }
    bad := strings.Replace(valid, "  client_binary:", "  typo_binary: /tmp/client\n  client_binary:", 1)
    _, err := Load(strings.NewReader(bad))
    if err == nil || !strings.Contains(err.Error(), "typo_binary") {
        t.Fatalf("expected unknown field error, got %v", err)
    }
}
```

- [ ] `/usr/local/go/bin/go test ./internal/config ./internal/drivers/dingofs -v`，确认输入约束红灯后实施解码。读取上限 1 MiB，KnownFields(true)，拒绝 YAML merge/alias、多文档和重复键，避免隐藏合成来源；不要手写 YAML 解析器。
- [ ] 用两套窄 Profile：`test:local-read-off` 与 `test:local-read-on`。共同要求 cache_store=disk、enable_stage=false、cache_group 为空、vfs_data_writeback=false，仅 enable_cache=false/true 不同；cache_dir/log_dir 是本次独占路径。它们只证明两种本地读缓存参数组合，不命名为“所有用户态缓存都关闭”。实际二进制缺任一必需 flag 时不运行。
- [ ] 以目标二进制 version/help/template 的保存样本建立兼容 fixture；本地源码只决定第一种 dialect，真实二进制须重新核验。先做 argv 构造测试，不启动挂载：

```go
g := environment.GroupSpec{Filesystem: "testfs", ClientBinary: "/opt/dingofs/dingo-client", MDS: []string{"127.0.0.1:6700"}}
c := environment.ClientSpec{Role: "primary", Profile: "test:local-read-on"}
// version 参数由测试 fixture 明确提供，不使用任意版本绕过兼容检查。
// Render 返回 Args；最后两个参数必须是 meta-url 和独占 mount 路径。
```

- [ ] Render 使用 `mds://<已校验地址列表>/<已编码文件系统名>`，与目标版本解析规则逐项对照；P03 首版只支持一个 MDS 地址，多个地址显式拒绝，不猜测分隔语法。固定 `--daemonize=false`，配置通过已验证 flagfile 渲染为 `--name=value`，不能带换行或嵌套 flagfile 指令；本批没有 base 文件解析需求。
- [ ] requested、rendered 分别保存；argv 和 conf 不当 observed。observed 只能来自匹配进程启动标识的实际配置证据，记录采集时点；只拿到启动日志时标明“启动时观察”，不能声称运行期间始终无漂移。
- [ ] 全量测试。文档写清两个测试 Profile 的范围，以及扩展最终设计内置模式需另做版本/语义验证。

## Task 6: GroupSession 状态、保留与 Attached 适配（P03）

**Files:** 创建任务 6 文件和测试，runner 改为一次 Prepare 包围整组循环。默认一次运行配置组串行，不提前实现 P07 的通用调度策略。

**Interfaces:**

```go
// internal/environment
type Resource struct {
    Kind, ID, Role, Path, StartToken string
    PID int
    MountID uint64
    Owned bool
}
type Session struct { /* spec、资源日志、状态、epoch、close 结果私有 */ }
type Manager struct { /* 单次 Run 的保留表、隔离范围与日志私有 */ }
type Driver interface {
    Start(context.Context, GroupSpec, ClientSpec) (Resource, error)
    Ready(context.Context, Resource) (Resource, error)
    Stop(context.Context, Resource) error
}
func NewManager() *Manager
func (m *Manager) Prepare(ctx context.Context, spec GroupSpec, d Driver) (*Session, error)
func (s *Session) Close(ctx context.Context) error
func (s *Session) State() string
func (s *Session) Resources() []Resource
```

Runner 为每次 Run 创建一个 Manager。Manager.Prepare 内部先取得环境保留，再调用不对外开放的 Provider 准备过程；Session 关闭成功后释放保留，Quarantined 范围不释放给后续组。启动可能出现“已创建进程并返回错误”，此时 Start 必须同时返回带身份的 Resource；Prepare 无论 err 是否为空都先记录非空资源，再决定回滚。

Start 返回进程身份和预期挂载路径，Ready 返回补充实际 MountID 的资源快照；即使 Ready 返回错误，也要保存其已取得的身份。Runner 使用 Resources 的副本绑定实例 helper，场景看不到物理路径。具体 DingoFS driver 在 Runner 组合入口注入；environment 不反向 import drivers/dingofs，避免循环依赖。

- [ ] 使用测试内 recordingDriver 记录每次启动/停止的角色和身份；正常两角色成功后 Close 两次必须只停止每个 owned 资源一次。fake 用来注入生命周期结果，但断言针对 Session 状态、资源日志及用户资源是否被操作，而不仅是调用次数。

```go
// session_test.go：生命周期故障注入仅在测试中。
type recordingDriver struct { failRole string; stopped []string }
func (d *recordingDriver) Start(ctx context.Context, g GroupSpec, c ClientSpec) (Resource, error) {
    r := Resource{Kind: "client", ID: c.Role, Role: c.Role, Path: filepath.Join(g.WorkRoot, c.Role), PID: 1234, Owned: true, StartToken: g.SessionID}
    if c.Role == d.failRole { return r, errors.New("failed after process start") }
    return r, nil
}
func (d *recordingDriver) Ready(ctx context.Context, r Resource) (Resource, error) {
    r.MountID = 1
    return r, nil
}
func (d *recordingDriver) Stop(ctx context.Context, r Resource) error {
    d.stopped = append(d.stopped, r.ID)
    return nil
}
func TestRollbackIncludesResourceReturnedWithError(t *testing.T) {
    d := &recordingDriver{failRole: "reader"}
    g := GroupSpec{
        ID: "g", Mode: "managed", RunID: "run", SessionID: "session", WorkRoot: t.TempDir(),
        Filesystem: "testfs", ClientBinary: "/opt/dingofs/dingo-client", MDS: []string{"127.0.0.1:6700"},
        Clients: []ClientSpec{{Role: "writer", Profile: "test:local-read-on"}, {Role: "reader", Profile: "test:local-read-on"}},
    }
    _, err := NewManager().Prepare(context.Background(), g, d)
    if err == nil { t.Fatal("partial start accepted") }
    if !reflect.DeepEqual(d.stopped, []string{"reader", "writer"}) {
        t.Fatalf("rollback order=%v", d.stopped)
    }
}
```
- [ ] 增加第二个角色启动失败、失败同时返回资源、Ready 失败、Stop 失败的反例。预期逆序回滚 owned，borrowed Stop 永远不调用，Quarantined 不允许后续组取得相同保留范围。
- [ ] `/usr/local/go/bin/go test ./internal/environment ./internal/runner -v`；先观察公共资源被提前关闭或漏回滚的失败。
- [ ] Session 实现 Planned/Preparing/Ready/Running/Draining/Closing/Closed/Quarantined 转移；Close 记住结果，不因重复调用而对已复用 PID 操作。日志先记录启动意图，再记录实际 PID/启动标识及挂载身份；落盘失败停止新增资源并回滚可确认资源。
- [ ] GroupSpec 的稳定签名来自 environment、filesystem、角色、版本和 Profile 实际参数。case/seed/run-id/临时分配路径不造成误拆组；不同实际参数不合并。P03 不自动跨显式组去重，只验证同组复用。
- [ ] Attached Provider 使用任务 2 的探测能力建立 borrowed client 资源，实例 helper 仍 owned；Session.Close 仅回收本次 helper/目录，不调用 client Stop。测试两种资源同时存在时所有权判断正确。
- [ ] 调整 Runner 流程为 `Prepare -> for instance -> Close`；每个实例使用新的数据根和 helper，仍共用底层 client。正常断言失败但环境健康可以继续，执行失联/挂载失效则组隔离，所有剩余实例保留“未执行原因”。
- [ ] 全量测试与 race 检查，不在这一步连接真实 DingoFS。

## Task 7: 最小 Managed DingoFS 生命周期（P03）

**Files:** 创建任务 7 文件及测试；对任务 5 的 Render 与任务 6 的 Driver 接线。

**Interfaces:** `dingofs.Driver` 实现 environment.Driver；构造输入为已校验二进制、helper 路径及本次资源日志位置。Start/Ready/Stop 的目标侧路径 I/O 在监督边界内执行，控制进程不能重新直接 Stat 被测挂载。

- [ ] 先用 `_test.go` 子进程模拟客户端：正常前台进程、启动退出、就绪超时、停止无响应和启动后报错。挂载身份使用受控探测 fixture，明确这是协议/所有权测试，不是真挂载测试。
- [ ] 写“启动目录已有挂载不得启动二进制”的反例，sentinel 必须不变；写“同 PID 启动标识已变化不得停止”的反例。检查 Start argv 元素保留空格且没有 `/bin/sh -c`。

```go
// process_linux_test.go：sameProcess 是 Stop 的私有身份检查函数。
// 签名：sameProcess(expected, observed environment.Resource) bool。
func TestReusedPIDDoesNotMatchOwnedProcess(t *testing.T) {
    want := environment.Resource{PID: 1234, StartToken: "boot-a:100", Owned: true}
    other := want
    other.StartToken = "boot-a:200"
    if sameProcess(want, other) { t.Fatal("reused pid matched") }
}
```

随后将身份检查接入真实 Stop 的测试进程 fixture，确认拒绝信号发送且进程仍存活；不能仅凭纯比较函数通过就算卸载/停止安全已覆盖。
- [ ] `/usr/local/go/bin/go test ./internal/drivers/dingofs ./internal/environment -v`，确认失败来自危险启动/停止尚未阻止。
- [ ] 启动前保留配置组；在目标外 work_root 下排他创建 session/role 的 mount/cache/log 目录，拒绝已有内容、符号链接或挂载。避免触发客户端自动卸载旧连接和热升级接管逻辑。受控目录创建失败不能退回用户提供的共享路径。
- [ ] 二进制先作有界 version/help 探测；兼容证据不足则拒绝，不开始挂载。以前台 argv 启动，立即记录 PID、start token、程序路径与 run/session 身份。即使 Ready 超时，也必须保留并回收已启动进程。
- [ ] Ready 同时核验进程身份、真实挂载类型/身份与可用性。必要的读写 ready probe 只在本次独立健康目录运行，记录为 prepare，不计作场景数据覆盖；挂载迟迟未出现时停止等待并回滚。
- [ ] Stop 先停止实例 helper 并确认没有在途请求，再核验 owned 挂载和进程身份，调用可用的普通卸载命令的参数数组；不默认 force/lazy。卸载失败或身份变化时保留错误/残留，不宣称 clean，也不按进程名批量 kill。进程退出与 mount 消失分别验证。
- [ ] work_root 是目标外本地路径，cache 目录也按 role 独占；本批不启用 stage/writeback，不在后续扩展中沿用“删除缓存即恢复”的假设。borrowed cache/MDS 从不进入 Stop 目标。
- [ ] 全量测试、race、vet、构建通过后记录“Managed 本地机制验证完成”；没有真实目标则保持“真实挂载待验收”。

## Task 8: 两配置、多用例公共生命周期验收（P04）

**Files:** 创建任务 8 文件和测试；CLI 增加 `--config`、`plan`；root Options 增加 ConfigPath，Mount 与 ConfigPath 互斥。新增 `Plan(ctx, Options) (PlanReport, error)`，仅使用有界只读探测，不启动 Managed 客户端。

```go
type PlanItem struct {
    GroupID, ScenarioID, Applicability string
    Missing []string
}
type PlanReport struct { Items []PlanItem; Errors []string }
```

**Interfaces:** cases 新增 `Overwrite(ctx context.Context, c *CaseContext) error`；Run 使用任务 6 Session。report 包新增以下快照，Report 增加 `Groups []GroupResult`，CaseResult 增加 GroupID、SessionID、InstanceID，不能把可变 Session 指针塞入报告。

```go
type GroupResult struct {
    GroupID, SessionID, State string
    PrepareCount, CloseCount int
    ResourceJournal string
    Errors []string
}
```

- [ ] 先写用例反例：overwrite 对同一文件写入 v1、检查，再写入 v2、检查；必要键包含两个代际。fixture 返回旧 v1 时必须 FAIL，只执行 v1 时 INCONCLUSIVE；不能“最后一次 read 正确”抹掉前一次失败。
- [ ] 增加 group_session 集成测试：一个组选择 smoke+overwrite，期望 2 个实例与一次公共 prepare/close；两个不同 profile 的组期望 4 个实例与两次公共准备/回收。每个 profile 的 rendered 参数不同，结果分别归属，不能只改变显示名称。

在 `tests/group_session_test.go` 定义测试工厂 `runLocalMatrix(t *testing.T, profiles, cases []string) report.Report`：构建 environment.Config，经生产 Runner 执行任务 7 的受控 driver，底层文件操作走真实 helper；不是直接拼接 Report。其核心验收为：

```go
func TestTwoProfilesReuseOneSessionPerGroup(t *testing.T) {
    r := runLocalMatrix(t,
        []string{"test:local-read-off", "test:local-read-on"},
        []string{"fs.smoke", "data.overwrite"})
    if !r.Passed() || len(r.Groups) != 2 || len(r.Cases) != 4 {
        t.Fatalf("unexpected report: %+v", r)
    }
    for _, g := range r.Groups {
        if g.PrepareCount != 1 || g.CloseCount != 1 || g.State != "Closed" {
            t.Fatalf("lifecycle: %+v", g)
        }
    }
}
```

除上述计数，还须从底层 driver 的启动/停止事件与身份日志交叉核对，防止 Runner 计数正确但实际仍逐 case 启动。
- [ ] 本地组合使用任务 7 的受控 driver，实例仍经过真实 helper 和真实临时文件 I/O，报告写 `environment.kind=fixture`，不能显示 DingoFS 真实验收通过。Attached 对照同样的 Scenario 函数与必要检查集合，不复制“测试专用 smoke”。
- [ ] `/usr/local/go/bin/go test ./internal/cases ./internal/runner ./tests -v`，观察先前 per-case mount/unmount 或配置复用错误的失败。
- [ ] Runner 首批固定 `jobs=1`、`group_jobs=1`；大于 1 显式拒绝，不接受选项却串行执行。严格保存选择的实例列表，prepare 失败后原实例仍在报告中；不在 P04 实现 P07 的完整 manifest 优化和多组并发。
- [ ] 创建 `examples/local-managed.yaml`，用最终设计的 environment/groups/run 字段，两组分别为 `test:local-read-off`、`test:local-read-on`，每组 primary 和 `cases: [fs.smoke, data.overwrite]`。示例地址为本机示意值，默认测试不自动加载运行它。
- [ ] 写独立显式真实环境测试入口，使用 `//go:build realenv`；只有 `go test -tags=realenv` 且提供目标配置时执行。无配置时给出明确缺条件信息。默认 `go test ./...` 不读集群环境变量也不访问集群。
- [ ] 真实验收输出：Attached 与 Managed 同场景结果；每组 mount/unmount 次数；用户 sentinel；borrowed 服务身份不变；actual 配置证据；prepare 半失败的资源日志；结束无本次 owned 残留或准确列出残留。
- [ ] 使用说明清楚区分本地 fixture、真实挂载和缓存路径测试；两个 profile 的功能通过不能声称远程缓存命中或跨客户端一致性完成。保存所有证据到目标外。

## 2. 验证命令与门槛

实施阶段每个任务至少执行定向测试和全量测试；阶段末执行：

```bash
/usr/local/go/bin/go test ./...
/usr/local/go/bin/go test -race ./...
/usr/local/go/bin/go vet ./...
/usr/local/go/bin/go build -o bin/dingofs-test ./cmd/dingofs-test-runner
./bin/dingofs-test-runner --help
./bin/dingofs-test-runner plan --config examples/local-managed.yaml
```

最后一条在示例目标未提供时应准确报告缺少二进制/环境，不能偷偷启动客户端；它不是应当无条件成功的验证。真实命令必须替换为用户已确认的目标配置，然后显式执行 `run` 或 realenv 测试。计划阶段不执行这些命令。

| 里程碑 | 完成条件 | 不可宣称 |
| --- | --- | --- |
| P01 | CLI/helper/独立检查/JSON 纵向闭环；损坏可检出 | R0 完整安全验收 |
| P02 / R0 | 有界取消、安全清理、JUnit 和必要检查反例全部通过 | 真实分布式一致性已覆盖 |
| P03 | 配置解析、Attached/Managed、组级资源记录与失败回滚 | 只凭 fake 即称真实挂载通过 |
| P04 本地 | 两配置、两公共场景、prepare-once 和异常残留测试通过 | 远程缓存路径已验证 |
| P04 真实 / R1-A | 明确目标上同场景双接入、同组一次挂载/卸载、参数与所有权证据 | P05-P09 已完成或全量回归通过 |

真实环境未提供不阻止实现和本地测试，但进度必须保留真实验收欠项，不把缺环境记成已通过。

## 3. 覆盖检查与执行交接

- [x] 以最终命名为准，未修改旧七份文档。
- [x] P01 从第一笔目标 I/O 使用 helper，未保留直接 I/O 迁移路线。
- [x] P03/P04 提前验证 Managed 和组生命周期，不等待缓存观测平台。
- [x] Scene 不持有可变最终结果或物理生命周期权限。
- [x] 两套 Profile 只证明声明过的参数差异，不冒充无缓存或远程命中。
- [x] 五类 Review Focus 已分配到具体任务及反例。
- [x] P05-P09 的多端一致性、缓存路径、并发调度和 MDS 被明确排除，而非当作完成。
- [x] 用户确认暂用 `module dingofs-test`，正式仓库地址明确后再统一。
- [ ] 用户审阅计划并选择执行方式，再从 Task 1 开始。

推荐当前会话直接执行：八个任务共享紧密的结果、helper 和 Session 接口，集中实施便于保持边界一致。也可选择分任务子代理执行，但必须显式选择，不默认委派。
