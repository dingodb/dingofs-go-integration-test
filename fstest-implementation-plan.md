# Go 分布式文件系统测试框架 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans for inline implementation, or superpowers:subagent-driven-development when that execution method is explicitly selected. Steps use checkbox (`- [ ]`) syntax for tracking. 本文只规定后续实施，本轮不执行这些任务。

**Goal:** 构建开发可直接测试挂载点/MDS、测试人员可管理 client/cache 配置矩阵与生命周期的 Go 测试框架。

**Architecture:** Scenario 描述逻辑行为，Profile 描述配置，Environment 绑定实际目标及所有权，Planner 根据操作适配器推导能力、资源影响和执行计划。Attached 与 Managed 共用 Runner、Oracle 和报告；同组环境复用，独立实例按资源冲突与预算并行执行。

**Tech Stack:** Go 标准库、Linux 文件系统接口、按需引入 `golang.org/x/sys/unix`、严格 YAML 解析器；历史线性化检查采用 Porcupine；远端传输首版使用系统 SSH 与版本化 JSONL。DingoFS MDS 使用通过兼容验证的协议适配器，必要时使用可选进程桥接。

**Spec:** [完整分析与设计](fstest-design-analysis.md)。

**Revision:** 本次结合 `dingofs-new-autotest` 补充 Recipe/Suite、client/cache 配置合成、Verifier 注册、阶段化健康基线和离线报告。新增要求落实到 T03-T07、T12-T15，不另建执行引擎。分析依据与取舍见设计文档第 16 节。

## Global Constraints

- 首版运行平台为 Linux，提供 CLI 与 Go API，共用执行内核。
- 默认使用已有文件系统，不创建文件系统，不要求对象存储密钥。
- 场景不得包含物理资源标识、资源锁模式和环境部署步骤；被测生命周期行为除外。
- Attached 资源不得因普通运行被卸载、重启、修改配置或全局清理缓存。
- Profile、实际生效配置、语义契约与覆盖证据必须进入报告。
- 不支持、配置未知、环境错误、验证失败、无法判定不得合并成通过。
- 默认关闭故障注入，不自动改变场景语义以适配能力不足的环境。
- 预期模型、操作历史与报告必须写在被测文件系统之外。
- 本轮仅交付设计和实施文档，不修改原测试项目，不执行真实集群操作。

## Review Focus

| 重点输入或故障 | 期望行为 | 所属任务 |
| --- | --- | --- |
| 两个路径是同客户端别名，或共享服务被不同环境重复引用 | 不误判独立客户端，不允许资源冲突并发 | T03、T06 |
| Profile 声明与生效配置不符，或特性探测失败 | 保留来源与未知状态，不能静默降级覆盖 | T03、T07、T10 |
| 路径包含 symlink/父目录逃逸、挂载运行期间失效 | 不写出测试根，不误删宿主目录 | T04、T05 |
| Worker 丢事件、响应超时但写入可能成功、残留进程 PID 被复用 | 不虚报通过、不重复非幂等操作、不误杀其他进程 | T05、T08、T09、T11 |
| 缓存统计被其他负载污染、清理影响未上传 stage、恢复失败 | 路径无法判定、禁止不当清理、隔离环境 | T12、T13 |

---

## 1. 实施目录与基础约定

建议在 `/mnt/disk3/sun-ai/auto/fstest` 新建独立项目。该目录是拟议实现目标，本轮不创建。下文文件路径均相对此目录。原 `auto/dingofs-integration-test` 作为迁移依据，默认不修改其代码。

模块初始名使用 `fstest`，内部导入形如 `fstest/pkg/spec`；发布为远程 Go module 时统一调整为实际仓库路径。当前机器未检测到 `go` 命令，实际开发前需要安装团队支持的 Go 工具链，并将采用的确切版本写入 `go.mod`/CI。不得把文档中的验证命令当作已执行结果。

依赖在引入任务中核对维护状态、许可与工具链兼容性，锁定版本并提交 `go.sum`。首版不需要 Web 框架、RPC 服务框架或数据库；超大规模清单采用排序分片文件，避免过早引入持久化服务。

```text
cmd/fstest/main.go                    CLI 入口
internal/cli/                        参数解析和子命令
pkg/spec/                            不依赖执行层的公共值类型
pkg/scenario/                        场景目录和逻辑流程构建
pkg/profile/                         Profile 解析、指纹、矩阵
pkg/selection/                       Recipe/Suite 展开和实例选择来源
pkg/environment/                     目标身份、能力、所有权和 Provider 契约
pkg/operation/                       操作注册、参数模式、逻辑效果描述
pkg/verify/                          证据消费型校验器注册与参数校验
pkg/planner/                         角色绑定、能力匹配、资源需求推导
pkg/scheduler/                       claims、预算、公平队列
pkg/runner/                          生命周期、实例执行、取消
pkg/testkit/                         testing.T 适配层
internal/provider/attached/          已有挂载点接入
internal/provider/managed/           配置组环境创建和复用
internal/driver/posix/               本地文件操作
internal/driver/dingofs/             MDS、参数、生效配置和缓存观测
internal/driver/dingofs/config/      client/cache 配置解析、合成和来源
internal/health/                    按阶段、资源身份和所有权检查
internal/executor/                   子进程监督与 SSH Worker
internal/protocol/                   JSONL 帧和校验
internal/oracle/                     数据、命名空间、历史模型
internal/report/                     JSON、JUnit、HTML 和退出码
internal/artifact/                   流式证据、脱敏和资源日志
suites/                             functional、metadata、data、cache、durability
profiles/dingofs/                    内置版本化 Profile
recipes/                            配置绑定与共享 Scenario 列表
suites/definitions/                 命名选择集合，不含测试步骤
matrices/                           smoke、regression、nightly 选择规则
migration/                          原用例到新实例映射
tests/contract/                     跨模块契约测试
tests/e2e/                          CLI 和隔离环境验收
tests/fakes/                        假 Provider、Driver、Worker 和错误模型
docs/                               操作指南、协议记录、覆盖与基准
```

## 2. 公共模型与接口契约

先建立下列最小契约；后续扩展需保持职责划分，不能将所有实现细节塞入公共结构。

### 2.1 值类型

以下为 `pkg/spec` 初始类型设计。各字段的 JSON 名称在实现时显式固定并纳入协议快照测试；示例省略 tag 以突出类型关系。

```go
package spec

import (
    "encoding/json"
    "time"
)

type Status string // PASS, FAIL, SKIP, ERROR, INCONCLUSIVE
type Support string // supported, unsupported, unknown
type Ownership string // borrowed, owned
type Access string // shared, exclusive
type Role string
type ResourceID string

type Evidence struct {
    Source string // observed, declared, version-contract
    Detail string
    Artifact string
}
type Capability struct {
    State Support
    Evidence Evidence
}
type SemanticContract struct {
    ID string
    Visibility string // single-client, immediate, close-to-open, bounded
    Convergence time.Duration
    PublishBoundary string
    DurabilityBoundary string
    FaultModel string
    Source Evidence
}
type RoleRequirement struct {
    Role Role
    Capabilities []string
}
type Preconditions struct {
    Roles []RoleRequirement
    SameFilesystem [][]Role
    DistinctClients [][]Role
}
type Call struct {
    ID string
    Op string
    Roles []Role
    Input json.RawMessage // 按注册操作的具体类型严格解码
    Checks []CheckSpec
}
type CheckSpec struct {
    ID string
    Verifier string
    Input json.RawMessage // 只引用已采集输出和预期值
}
type EvidenceSet struct {
    Values map[string]json.RawMessage
    Provenance []Evidence
}
type Node struct {
    Kind string // call, sequence, parallel, repeat
    Call *Call
    Children []Node
    Repeat int // 有界；repeat 节点恰好一个子节点
}
type Params struct {
    Seed uint64
    Files int
    Bytes int64
    Actors int
    Contract SemanticContract
}
type Scenario struct {
    ID string
    Version int
    Tags []string
    Preconditions Preconditions
    Flow Node
}
type Profile struct {
    ID string
    Version int
    Driver string
    Component string // client, cache
    Flags map[string]string
}
type EffectiveProfile struct {
    Requested Profile
    Rendered map[string]string // 完整合成值，尚不等于 observed
    Actual map[string]string
    Evidence map[string]Evidence
    Unknown []string
}
type Client struct {
    ID ResourceID
    HostID string
    FilesystemID string
    Mount string
    Ownership Ownership
    Profile EffectiveProfile
    Capabilities map[string]Capability
    Dependencies []ResourceID
}
type Resource struct {
    ID ResourceID
    Kind string
    Ownership Ownership
    Dependencies []ResourceID
}
type Environment struct {
    ID string
    Clients map[Role]Client
    Resources map[ResourceID]Resource
    CacheProfiles map[ResourceID]EffectiveProfile
    Capabilities map[string]Capability
    MetadataTarget string // MDS-only 模式可以没有 Clients
}
type Claim struct {
    Resource ResourceID
    Access Access
}
type Budget struct {
    Jobs int
    IOSlotsByHost map[string]int
    MDSRequests int
    Files int
    Bytes int64
}
type Instance struct {
    ID string
    Scenario Scenario
    Params Params
    EnvironmentID string
    Claims []Claim // Planner 生成，场景作者不填写
    Demand Budget
    Eligibility Status // 空值为 eligible；其他取 SKIP/ERROR/INCONCLUSIVE
    Reason string
}
type Assertion struct {
    Name string
    Status Status
    Detail string
    Evidence []Evidence
}
type Result struct {
    InstanceID string
    Status Status
    Assertions []Assertion
    Verified int64
    CleanupErrors []string
}
```

`Client.ID` 代表真实客户端身份，不能直接用挂载路径充当。服务级能力保存在 Environment，MDS-only 不伪造挂载点。公共类型不记录密码、密钥明文。

### 2.2 核心 API

| 包/接口 | 签名或类型 | 语义 |
| --- | --- | --- |
| `scenario.Factory` | `func(spec.Params) (spec.Scenario, error)` | 参数构造逻辑流程，不能连接目标环境 |
| `profile.Fingerprint` | `func(spec.Profile) (string, error)` | 规范化、稳定排序后生成配置指纹 |
| `profile.Expand` | `func(Matrix, []spec.Profile) ([]Binding, error)` | Matrix 含分级选择与必测 ID；Binding 含 Clients（role 到 Profile）和 Caches（逻辑组到 Profile） |
| `selection.Expand` | `func(SuiteDefinition, Catalog) ([]Recipe, error)` | 展开 Suite 引用、过滤与参数，保留选择来源，拒绝循环与不存在引用 |
| `environment.Provider` | `Acquire(context.Context, Request) (Lease, error)` | Request 包含目标与角色绑定；Lease 保存资源所有权 |
| `environment.Lease` | `Snapshot() spec.Environment`、`Release(context.Context) error` | 归还资源幂等，borrowed 不回收 |
| `operation.Registry` | `Describe(spec.Call) (Description, error)` | Description 含参数校验、所需能力和逻辑效果 |
| `verify.Registry` | `Validate(spec.CheckSpec) error`、`Check(spec.CheckSpec, spec.EvidenceSet) spec.Assertion` | 参数检查及纯证据判断，不能隐式访问目标 |
| `planner.Build` | `func(spec.Scenario, spec.Params, spec.Environment, *operation.Registry, *verify.Registry) (spec.Instance, error)` | 绑定、验证步骤和断言、推导 claim 与预算 |
| `scheduler.Manager` | `Acquire(context.Context, []spec.Claim, spec.Budget) (Release, error)` | 原子获得 claim/预算，Release 为幂等 `func()` |
| `runner.Engine` | `Run(context.Context, spec.Instance) spec.Result` | 使用已获取环境和统一执行接口 |
| `testkit.Run` | `func(context.Context, *testing.T, Options)` | Options 含 Factory、Params、Provider、Request 和 ArtifactDir |
| `report.ExitCode` | `func([]spec.Result, Coverage) int` | Coverage 包含 required、executed、missing 实例 ID |

各包局部类型在对应任务中定义，不在公共 spec 中堆积传输细节。以上为目标接口，实施时任何修改需要同时更新调用方和契约测试。

### 2.3 操作注册与执行边界

内置操作至少分为：文件读写、元数据、同步/屏障、内容校验、缓存状态准备、路径观测、受控生命周期。每个操作在注册表维护：输入模式、能力、逻辑影响、幂等性、执行实现和版本。

其中“内容校验”拆成显式读取/生成摘要操作与纯证据 Verifier，不能在 verifier 中偷偷重新读取文件。Verifier 注册同样有类型模式和版本；重复注册、未知名称、非法变量引用均在执行前拒绝。Check 返回结构化 Assertion，缺少必要证据是 INCONCLUSIVE 或采集 ERROR，不把缺值自动当成零。所有 Checks 都是必要断言，纯诊断信息另走 artifact，不以可选 Checks 稀释通过标准。

Flow 构建时可生成 sequence、parallel 和有界 repeat，所有潜在操作预先可见。按运行结果分支的扩展必须在编译前暴露所有分支效果；首版不接受任意回调绕过执行内核访问文件系统或服务。

调用结果可以绑定为实例内变量，后续输入只允许使用经过类型检查的变量引用。文件描述符等句柄归属具体 Worker 和 actor，不能跨 Worker 序列化成可直接使用的整数；退出时由拥有者回收。

## 3. 接入配置与运行参数

### 3.1 Attached

重复 `--mount` 按参数顺序绑定场景预设角色；需要更精确绑定时使用配置文件：

```yaml
version: 1
environment:
  mode: attached
  driver: dingofs
  clients:
    writer:
      mount: /mnt/client-a
    reader:
      mount: /mnt/client-b
run:
  suites: [functional, consistency]
  jobs: 2
```

能力由探测补充。可选 `declared_profile` 仅用于补充未探测信息，报告中仍标为 declared，不能自动满足要求 observed 证据的路径测试。

### 3.2 Managed

```yaml
version: 1
environment:
  mode: managed
  driver: dingofs
  mds: [127.0.0.1:6700]
  filesystem: devfs
  client_binary: /opt/dingofs/dingo-client
  clients:
    writer:
      profile: local-cache
    reader:
      profile: remote-cache
  cache:
    mode: borrowed
    group: test-cache
run:
  matrix: regression
  jobs: 4
```

默认本机启动客户端，自动生成挂载路径、日志和专用本地缓存目录；远端增加 `host`。远程路径以目标主机为作用域，不能把控制机路径不加转换地传给 Worker。缓存 `mode: owned` 才要求 `binary` 与节点列表，创建专用组并管理其进程。

此示例体现用户输入接口，不代表这些 Profile 对所有 DingoFS 版本均合法。实施的 schema 必须严格拒绝拼写错误和未知字段。

### 3.3 Recipe/Suite 的规范化接口

以下为自动化组合配置示例，Scenario ID 和 contract ID 由实际实现目录注册后校验。测试步骤仍来自 Go Factory，不从 YAML 执行任意脚本：

```yaml
version: 1
recipes:
  local-writer-remote-reader:
    clients:
      writer: {profile: local-cache}
      reader: {profile: remote-cache, cache: shared}
    caches:
      shared: {profile: remote-default}
    scenarios: [data.overwrite_visibility, data.truncate_visibility]
    contract: dingofs-cto-verified
    params: {files: 16, bytes: 4194304, actors: 2}
suites:
  ci-gate:
    recipes: [local-writer-remote-reader]
```

`selection.Recipe` 定义 ID、Clients、Caches、ScenarioIDs、ContractID、Params、Sources；Clients 项包含 ProfileID 与逻辑 Cache 引用；Caches 项包含 ProfileID。`SuiteDefinition` 定义 ID、Recipes、IncludeSuites、ExcludeScenarios、Tags；`Catalog` 保存 Recipe、Suite、Scenario、Profile 与 Contract 注册目录。物理 cache group 来自 Environment，不写进 Scenario 或共享 Recipe。

`Profile.Component` 防止把 cache Profile 绑定给客户端。`remote-default` 的容量和淘汰参数由版本化 cache Profile 提供；borrowed 缓存只能匹配和观测，不能直接套用参数修改服务。矩阵档位决定选择多少合法组合，Suite 决定测试什么功能，两者不互相代替。

开发者仍只传 `--mount`；内部合成默认 Recipe。`--suite` 既可匹配内置功能套件，也可匹配已注册命名定义，名称冲突在 validate 阶段拒绝。`list --suites`、`list --scenarios` 和 `plan` 分别展示选择集合、行为目录和绑定后的执行实例。

### 3.4 base conf 与配置证据

Managed 可选增加 `client_base_conf: {source: remote, path: /opt/dingofs/client.conf}`，cache 配置使用对应 `base_conf`，也支持 `source: local`。读取位置是显式字段，不通过控制机文件是否存在猜测。所有目录路径在其来源主机作用域解析。

配置合成 API 置于 `internal/driver/dingofs/config`：`Compile(BaseSnapshot, spec.Profile, Overrides, Allocation) (Bundle, error)`。BaseSnapshot 含来源、版本和解析内容；Overrides 是显式行为参数；Allocation 是实例/组的保留运行参数；Bundle 含生成配置、argv、字段来源、脱敏差异和摘要。探测实际进程后再填写 EffectiveProfile.Actual。

普通参数优先级 `base < Profile < 显式覆盖`；端口、身份、专属目录由 Allocation 管理。实际 argv 高于 conf 的规则按目标版本解析并检查冲突。指定 base 读取失败、重复键/冲突别名、未知参数和保留字段覆盖都应拒绝，不能保留两份互相矛盾的生效值。

### 3.5 运行阶段和健康契约

统一阶段枚举为 `validate/precheck/plan/acquire/verify-ready/execute/recover/postcheck/release/verify-released/report`。`PhaseRecord` 放在 `pkg/runner`，包含 Name、State（pending/running/succeeded/failed/skipped）、Start、End、Error、Artifact；不是 spec.Status，避免将“阶段未执行”误计为场景 SKIP。

`internal/health.Check(ctx, snapshot, expectation)` 返回每资源状态、实际身份、证据和差异。Expectation 按阶段从所有权与 before-state 推导：Attached 结束应仍挂载，owned 资源 release 后应消失。检查只针对本次相关身份，不用 `pgrep` 的所有同名进程判定全机 dirty。

流水线在部分初始化失败、断言失败和取消时仍根据资源日志执行必要恢复、释放与阶段报告。静态 validate 不连接远端；precheck 不要求当前场景未使用的工具，例如单挂载点 smoke 不检查 Allure、cache 二进制或 S3 密钥。

## 4. 开发任务及验收

任务按依赖实施；每个任务先运行针对性测试暴露缺失行为，再实现，再验证。所有命令均为后续执行指令。新仓库中的提交由实际实施会话执行，本轮不创建提交。

### T01：公共模型、结果语义与项目骨架

**阶段：** M0。**依赖：** 无。

**文件：** 创建 `go.mod`、`cmd/fstest/main.go`、`pkg/spec/{types,validate}.go`、`internal/report/{status,exitcode}.go`、`internal/report/exitcode_test.go`、`README.md`。

**接口：** 实现第 2 节 spec 值类型和 `report.ExitCode(results, coverage)`。Coverage 为 required/executed/missing ID 集合，空执行集合判为覆盖不足。

- [ ] 建立测试：PASS 但 Verified=0 被结果验证器拒绝；无实例退出 3；FAIL + cleanup error 保留 FAIL 与清理证据；ERROR/FAIL/INCONCLUSIVE 混合汇总按 2 > 1 > 3 > 0。
- [ ] 运行 `go test ./pkg/spec ./internal/report`，确认缺失行为导致失败。
- [ ] 实现类型校验和统一状态汇总，不在各套件自行决定退出码。
- [ ] 重跑针对性测试；构建 `go build ./cmd/fstest`；记录工具链与依赖版本。
- [ ] 形成独立提交，包含测试、接口与 README 中的当前可用范围。

示例验收断言：

```go
func TestEmptyExecutionIsNotSuccess(t *testing.T) {
    if got := report.ExitCode(nil, report.Coverage{}); got != 3 {
        t.Fatalf("empty execution exit = %d, want 3", got)
    }
}
```

### T02：DingoFS MDS 协议兼容验证

**阶段：** M0。**依赖：** T01；不阻塞通用 POSIX 开发。

**文件：** 创建 `docs/dingofs-mds-compatibility.md`、`internal/driver/dingofs/mds/{protocol,errors}.go`、`tests/contract/mds_protocol_test.go`、`tests/fixtures/mds/`。

**接口：** 定义 `MetadataAPI.Call(context.Context, MetadataRequest) (MetadataResponse, error)`。Request 包含 method、filesystem ID、client/session identity、typed payload；Response 包含原始错误码、归一化结果及服务身份，不能把服务错误写成传输成功。

- [ ] 检查目标服务对应源码、proto 与客户端版本，列出服务发现、BRPC、路由、鉴权、MountFs、Heartbeat、Open/Release 的要求。
- [ ] 固定错误码和请求/响应样本，写协议解析测试：未知错误保留原值、错误响应不能通过、分页游标不能混淆。
- [ ] 在专用现有文件系统内完成 GetFsInfo、mkdir/create、lookup/getattr、分页、unlink/rmdir 闭环，验证是否能采用 Go 直接传输。
- [ ] 若直接传输不兼容，选择版本化进程桥接，并记录附加二进制、调用范围、会话清理及重试规则；不得以服务健康检查代替文件级 API 验收。
- [ ] 运行 `go test ./tests/contract -run MDSProtocol`，把真实兼容结果、服务版本和脱敏证据写入记录后提交。

协议样本判定核心：

```text
transport failure -> ERROR, preserve possible mutation outcome
transport success + service error -> preserve service errno/code
unknown method/version -> unsupported, never fabricate a successful response
```

真实服务暂不可用时，本任务标记未验收，不能将记录写成已兼容；T03-T06 可以继续实施。

### T03：配置解析、Profile 与 Attached 身份发现

**阶段：** M1。**依赖：** T01。

**文件：** 创建 `internal/cli/{config,list,validate}.go`、`pkg/profile/{profile,fingerprint}.go`、`pkg/selection/{catalog,recipe,suite}.go`、`pkg/environment/{types,provider,identity}.go`、`internal/provider/attached/{provider,probe}.go` 及对应 `_test.go`。

**接口：** `profile.Fingerprint`、`environment.Provider`、`Lease`；Request 包含 mode、driver、filesystem、角色到目标的绑定、client desired profiles、逻辑缓存组到实际目标的绑定及 cache desired profiles。

- [ ] 写测试：YAML 未知字段拒绝；CLI 优先；flags 顺序不影响指纹；两个 mount alias 不满足 DistinctClients；实际配置无法读取保持 unknown；请求与实际配置不符保留双方证据。
- [ ] 增加 Recipe/Suite 测试：未知引用与循环 include 拒绝、client/cache Profile 误绑定拒绝、相同实例去重保留选择来源、不同 seed/契约/显式重复不去重；单挂载入口自动生成组合且无需 YAML。
- [ ] 运行 `go test ./pkg/profile ./pkg/environment ./internal/provider/attached ./internal/cli`。
- [ ] 实现只读 mount/客户端身份发现；通过显式测试子目录探针验证写权限及同文件系统共享视图，能力报告区分只读发现与实际写探针。
- [ ] 实现 `selection.Expand`、`validate` 与 `list`；用拒绝所有网络调用的 fake 验证静态校验只读本地目录和 schema，运行 `go test ./pkg/selection ./internal/cli`。
- [ ] 区分两个命令阶段：`plan` 仅做静态/只读探测，可能输出需 Acquire 后确认；`run` 建立专属目录后做写探针，并重新验证执行资格。
- [ ] 验证 Attached.Release 重复调用也不会卸载、重启或删掉测试根之外的数据，提交。

Profile 指纹采用结构化规范化：

```text
canonical = {driver, component, profile_version, sorted(flags)}
fingerprint = SHA256(canonical JSON)
```

Profile 名称用于展示，实际配置和客户端版本共同参与环境复用键。

### T04：逻辑场景、操作注册与 POSIX 行为

**阶段：** M1。**依赖：** T01、T03。

**文件：** 创建 `pkg/scenario/{catalog,flow}.go`、`pkg/operation/{registry,description}.go`、`pkg/verify/{registry,schema,basic}.go`、`internal/driver/posix/{files,metadata,handles}.go`、`suites/functional/{basic,links,permissions}.go` 和测试。

**接口：** `scenario.Factory`、`Registry.Describe`；Description 由具体参数模式、能力需求、逻辑角色效果与执行实现组成。具体文件操作输入使用 Go struct，JSON 只承担协议编码。

- [ ] 写场景构造测试：同一 Factory 绑定不同 Profile 时逻辑步骤与断言不变；Flow 中不含 host、mount、cache group、claim 字段。
- [ ] 写 Verifier 测试：未知/重复注册、未产生输出的引用、参数类型不符在执行前拒绝；缺失摘要不等同空文件；Check 只接受 EvidenceSet，无法访问 Provider/Executor，执行前后输入证据保持不变。
- [ ] 写 POSIX 行为测试：create/write/read、rename、unlink-open-fd、链接、权限失败、短写、errno；利用假 syscall 层注入真实难复现结果。
- [ ] 运行 `go test ./pkg/scenario ./pkg/operation ./internal/driver/posix ./suites/functional`。
- [ ] 实现有类型操作、实例变量、actor 句柄表和能力检查；原生 errno 保留，unsupported 特性不能转换为成功。
- [ ] 将数据读取和路径采集作为显式 Operation，将值比较作为 Checks；断言失败保存具体 Check ID、expected/actual 和证据引用。运行 `go test ./pkg/verify`。
- [ ] 对 symlink/`..` 逃逸写和删除做负向测试；基于已打开测试根的 dirfd 与受限解析实现访问。符号链接功能用例只跟随其显式允许的沙箱内目标。
- [ ] 测试挂载消失后不会继续写宿主目录；无法绝对消除的内核竞态在 Managed 使用专用挂载 namespace 或隔离环境缓解，检测失效立即终止实例，提交。

### T05：Runner、受监督子进程与初始开发闭环

**阶段：** M1。**依赖：** T03、T04。

**文件：** 创建 `pkg/runner/{engine,lifecycle,phases,cancel}.go`、`internal/health/{checks,expectations}.go`、`internal/executor/{local,supervisor}.go`、`internal/artifact/{store,resources}.go`、`pkg/testkit/testing.go`、`internal/cli/{run,precheck}.go`、`tests/e2e/attached_test.go`。

**接口：** `Engine.Run` 和 `testkit.Run`；Executor 的 `Execute(ctx, CallFrame) (OperationResult, error)` 中 CallFrame 含 run/instance/actor ID、操作、绑定与 deadline。OperationResult 含 outcome、errno、成功字节数、payload 和 evidence，outcome 区分 ok/error/unknown。

- [ ] 写测试：child 阻塞超时、取消后停止新步骤、资源登记后崩溃、重复清理、PID 复用、父进程退出、缺失结果文件、测试产物落在目标文件系统时拒绝。
- [ ] 写阶段与健康测试：Attached 的原挂载运行后仍存在应通过；precheck 失败不 Acquire；无 Allure 的普通 smoke 可运行；部分 Acquire 失败、取消和断言失败仍记录 phases 并执行已登记资源的收尾。
- [ ] 运行 `go test ./pkg/runner ./internal/executor ./internal/artifact ./pkg/testkit ./tests/e2e -run 'Attached|Cancel|Cleanup|Supervisor'`。
- [ ] 实现持久子进程执行一组 actor 操作，避免每个 syscall 启动进程；异常时终止其进程组并核实结束，保留 unknown 修改结果。
- [ ] 实现 stdout 协议/stderr 日志分离、输出上限、超时升级与环境 taint；无法结束的进程必须报告残留身份。
- [ ] 打通 `fstest run --mount`、`--case`、`--seed` 和 Go testkit，默认 smoke 不改变用户挂载配置。
- [ ] 实现第 3.5 节阶段状态机与 `precheck`；阶段记录逐步落盘，健康检查按 expected state 判断。用 fake 外部进程验证同名无关进程不被判残留，运行 `go test ./internal/health ./pkg/runner`。
- [ ] 实现 `cleanup --run`，核对 owned 资源、进程 start identity 和运行状态；保留失败数据不等于保留故障，提交。

实例级 Runner 执行顺序如下；组级准备、健康基线和最终报告由第 3.5 节流水线包围：

```text
acquire namespace -> record ownership -> execute flow
-> collect assertions -> restore fault state -> finalize artifacts
-> cleanup owned runtime resources -> aggregate result
```

### T06：Planner、资源依赖与有界并行调度

**阶段：** M1 基本能力，M2 完善。**依赖：** T04、T05。

**文件：** 创建 `pkg/planner/{bind,capabilities,effects,plan}.go`、`pkg/scheduler/{claims,budget,queue}.go`、`internal/cli/plan.go` 和测试。

**接口：** `planner.Build`、`scheduler.Manager.Acquire`。逻辑效果由操作描述提供，驱动解析为具体 ResourceID 及其依赖，Planner 生成实例级 claim 集合。

- [ ] 写测试：普通文件写入不同 namespace 可并行；RestartClient 阻塞所有 alias 的读写；MDS 故障阻塞两个文件系统的访问；两个文件系统共享 cache group 时缓存独占冲突。
- [ ] 写公平与预算测试：同时占用 client+cache 不死锁；独占任务不会被新共享任务饿死；取消等待不泄漏预算；2 个实例各 4 actor 不能超过节点 4 槽限制。
- [ ] 运行 `go test -race ./pkg/planner ./pkg/scheduler`。
- [ ] 实现合并同资源 claims（exclusive 优先）、补齐依赖共享 claims、一次性原子获得完整集合和预算；Lease release 幂等。
- [ ] Planner 先校验 Call.Checks 和其证据来源，确保路径采集操作已包含在 Flow；聚合计数与请求级证据绑定不同 claims，Verifier 名称本身不得隐藏资源访问。
- [ ] 使用假时钟和通道屏障测试时序，不用依赖机器速度的 sleep 断言；未知扩展效果拒绝或独占完整已知目标范围。
- [ ] 实现 `plan` 输出冲突原因、身份来源、预计准备和不适用原因；运行前配置漂移时重新编译，提交。

互斥判定伪代码：

```text
can_start(candidate):
  normalize aliases and expand dependency claims
  reject if any same-resource pair contains an exclusive access
  reject if any capacity budget would be exceeded
  reject if this would indefinitely bypass an earlier exclusive waiter
  otherwise reserve all claims and budgets atomically
```

调度槽是运行配置，场景中不允许出现 `clients: shared` 或 `cache_group: exclusive`。

### T07：Managed Provider、配置组环境池和回滚

**阶段：** M2。**依赖：** T03、T05、T06。

**文件：** 创建 `internal/provider/managed/{provider,mount,cache,pool,rollback}.go`、`internal/driver/dingofs/{flags,effective_profile}.go`、`internal/driver/dingofs/config/{source,parse,compile,provenance}.go`、`profiles/dingofs/`、`tests/contract/managed_lifecycle_test.go`。

**接口：** 实现同一个 `environment.Provider`；池条目状态为 preparing/ready/in-use/tainted/quarantined/closed，Lease.Snapshot 返回验证后的环境。

- [ ] 用假 process/mount backend 测试：准备第三个资源失败时只回滚前两个 owned 资源；borrowed cache 永不停止；不支持 flag 拒绝；实际 flags 不符合请求时不能进入 ready。
- [ ] 写配置合成测试：远端与本地同名文件仍按 source 读取；重复键、冲突别名和未知字段拒绝；base 不被修改；指定 base 缺失不回退；base/Profile/argv/实际值不同均保留来源；保留目录和端口不可被 flags 覆盖。
- [ ] 运行 `go test ./internal/provider/managed ./internal/driver/dingofs ./tests/contract -run 'Managed|Profile|Rollback'`。
- [ ] 实现配置指纹+实际版本+文件系统+拓扑+所有权+健康条件的复用键，借用缓存与创建缓存分别处理。
- [ ] 复用键同时包含 client 与 cache Profile/配置摘要；单独改变 cache 容量也须生成不同配置组。实现 Compile、脱敏 Bundle 和观测端点推导，按实际进程身份复核，不只读取配置中的端口。
- [ ] 按参数数组执行进程，不拼接任意 shell 文本；SSH 命令只启动固定 Worker，结构化参数走协议。
- [ ] 在隔离目标验证：同 Profile 多用例只挂载一次；另一个 Profile 创建独立客户端；普通实例失败保留证据但释放资源；恢复失败从池中隔离。
- [ ] 测试同机两个客户端端口冲突自动避免；测试 owned release 后不存在、borrowed 保持 ready。运行 `go test ./internal/driver/dingofs/config ./internal/health`，检查配置副本权限和脱敏产物。
- [ ] 增加 Managed YAML、环境池使用指南及验证记录，提交。

### T08：远端 Worker 与多机操作协议

**阶段：** M2。**依赖：** T05、T06。

**文件：** 创建 `internal/protocol/{frame,codec,validate}.go`、`internal/executor/{ssh,worker}.go`、`internal/cli/worker.go`、`tests/contract/worker_protocol_test.go`。

**接口：** 与本地 Executor 共用 CallFrame/OperationResult；Envelope 定义 `protocol_version/run_id/instance_id/worker_id/seq/type/payload`，事件类型为 hello/call/result/event/cancel/closed。

- [ ] 写协议测试：版本不匹配、超大帧、重复/缺失序号、错误 run-id、提前 EOF、日志污染 stdout、发送调用后断线、Worker 只发完成不发校验结果。
- [ ] 运行 `go test -race ./internal/protocol ./internal/executor ./tests/contract -run 'Worker|Protocol|Disconnect'`。
- [ ] 实现 SSH stdio 通道、握手身份、bounded buffer 与背压；优先使用目标已安装二进制，可选传输确切版本并校验摘要。
- [ ] 接收方在发送执行确认前记录 call，结果按唯一 operation ID 去重；恢复连接不自动重发可能执行过的修改调用。
- [ ] 验证句柄只能在原 Worker/actor 使用、元数据和摘要回传受限，大文件不经控制机复制；对 2 台隔离主机做闭环，提交。

协议完整性判定：

```text
expected operation IDs != completed operation IDs -> ERROR
mutation sent but response missing -> operation outcome unknown
zero verified objects -> no PASS
```

### T09：确定性数据与元数据 Oracle

**阶段：** M1 基础数据，M3 扩展。**依赖：** T04、T05。

**文件：** 创建 `internal/oracle/{payload,ranges,namespace,manifest}.go`、`suites/data/{overwrite,truncate,sparse}.go`、`suites/metadata/{readdir,links,identity}.go` 和测试。

**接口：** `payload.Fill(seed, fileID, generation, offset, dst)` 按偏移生成；`ranges.Model.ApplyWrite(offset, successfulBytes, generation)` 更新真实成功区间；namespace 模型记录路径到逻辑对象及链接关系。

- [ ] 写破坏性假数据测试：旧版本、跨块混合、短写、截断后残留、零区非零、两客户端相同错误内容、缺失/多出目录项、hardlink 计数错误。
- [ ] 运行 `go test ./internal/oracle ./suites/data ./suites/metadata`。
- [ ] 实现区间预期与独立命名空间模型，错误时输出首个差异路径/偏移、预期版本和实际摘要。
- [ ] 实现流式分片清单与排序合并；总分片数、对象数和覆盖范围必须对账，大目录不能全部驻内存。
- [ ] 为 inode 跨端映射、时间戳精度、并发 readdir 的允许结果提供契约选项；静态全量验证必须在写入屏障后执行，提交。

区间模型验收案例：

```text
initial: [0, 8192) is generation 1
write generation 2 at offset 4096 requests 4096, returns 1024
expected: [0,4096)=g1, [4096,5120)=g2, [5120,8192)=g1
truncate to 2048, then extend to 4096
expected: [0,2048)=g1, [2048,4096)=zero
```

### T10：MDS API 实现与挂载视图交叉检查

**阶段：** M2。**依赖：** T02、T05、T09。

**文件：** 创建 `internal/driver/dingofs/mds/{client,routing,session,bridge}.go` 中与 T02 选定路线相符的文件、`suites/metadata/mds_api.go`、`tests/e2e/mds_test.go`。未采用桥接时不创建空 bridge 实现。

**接口：** 实现 T02 的 MetadataAPI；环境使用 MetadataTarget 与 capability map，MDS-only 不要求伪造 POSIX client。

- [ ] 测试 leader/路由变更、分页漏项/重复项、会话失效、未知 errno、请求超时、错误文件系统身份和 partial response。
- [ ] 运行 `go test ./internal/driver/dingofs/mds ./suites/metadata`。
- [ ] 实现能力发现和支持的 API，非幂等请求超时保留 unknown；自动重试仅允许协议明确保证幂等的调用。
- [ ] 在真实隔离环境完成 MDS-only 套件，以及停止写入后 POSIX/MDS 属性交叉检查；桥接模式必须标记额外依赖和 transport。
- [ ] 记录已实现 API 清单、尚不支持的能力及真实协议版本，提交。

### T11：多客户端历史与语义契约

**阶段：** M3。**依赖：** T08、T09、T10 中需要的接口。

**文件：** 创建 `internal/oracle/history/{events,checker,single_file,namespace,range}.go`、`pkg/runner/barrier.go`、`suites/data/visibility.go`、`tests/fixtures/history/`、`internal/cli/check_history.go`。

**接口：** Checker 输入完整事件历史和 SemanticContract，返回 valid/violation/unknown 与反例；valid 只有在事件完整且必要属性均检查后才可形成 PASS。

- [ ] 从旧 history 模型提取合法/非法样本，增加响应丢失、旧版本返回、跨路径 rename、两机时钟反向、检查器超时、未知修改结果分支。
- [ ] 运行 `go test ./internal/oracle/history ./pkg/runner ./suites/data`。
- [ ] 接入 Porcupine 处理适用的原子操作模型，其他场景使用明确的有限状态或区间校验；超时返回 unknown，不能当作未发现错误。
- [ ] 协调器在发请求前记录 invoke，收响应后记录 return；跨机顺序通过显式屏障建立，报告外层区间的保守性。
- [ ] 实现 immediate/CTO/bounded 三类断言，不允许简单重试把 immediate 失败转换为成功。
- [ ] 实现离线 `check-history`，用同一反例输入输出稳定的违规解释，提交。

### T12：缓存 Profile 矩阵、状态准备与分层观测

**阶段：** M3。**依赖：** T07、T09、T11。

**文件：** 创建 `pkg/profile/matrix.go`、`internal/driver/dingofs/cache/{observer,state,effects}.go`、`suites/cache/{fill,invalidation,fallback,eviction}.go`、`matrices/{smoke,regression,nightly}.yaml` 和测试。

**接口：** CacheObserver 的 `Snapshot(ctx, scope) (Observation, error)` 与 `Evaluate(before, after, expectation) Assertion`；Observation 包含层级、作用域、值、counter epoch、采集窗口和归因证据。state 操作通过 Description 暴露所需效果。

- [ ] 写组合测试：非法 flags 不进入矩阵；必测异配置方向不能被两两覆盖消掉；Attached 不创建替代客户端；声明配置与 observed 配置不混淆。
- [ ] 从参考项目选取共享文件系统语义清单，转成多个 Recipe 对相同 Scenario ID 的引用；增加 cache daemon 容量/淘汰 Profile 与 client 参数分别绑定的测试，禁止对同一 borrowed 组要求相互矛盾配置。
- [ ] 写观测测试：客户端 object_get=0 但远程服务器回源不能判远程命中；后台流量使计数增长时不能伪通过；counter reset 不能出现负增量假结论。
- [ ] 测试缺失 counter、端点身份错误、过期采样、counter/gauge 混用以及日志正常但必要路径证据缺失。以采集器契约区分类型与 epoch，不把所有 bvar 都当作累加计数器。
- [ ] 运行 `go test ./pkg/profile ./internal/driver/dingofs/cache ./suites/cache`。
- [ ] 实现每个版本 Profile 的读写路径预期；路径专项固定必要内核配置，端到端套件保留正常缓存行为。
- [ ] 实现冷/热/驱逐状态准备；新文件只用于冷对象语义；涉及未上传 stage 时拒绝不安全清理或等待已确认的持久化边界。
- [ ] 验证同一个 invalidation 场景绑定多个配置，无需复制测试步骤；缺少归因证据时单独输出数据 PASS、路径 INCONCLUSIVE，整体不 PASS，提交。

必测案例：预热 v1 -> 覆盖/截断/重建/rename 发布 v2 -> 按契约读端检查 v2；分别验证本地缓存、远程缓存、同组异配置及跨组。

### T13：生命周期场景、故障与恢复隔离

**阶段：** M4。**依赖：** T07、T08、T10、T12。

**文件：** 创建 `internal/driver/dingofs/fault/{controller,recovery,external}.go`、`suites/durability/{client_restart,mds_restart,cache_rejoin}.go`、`tests/contract/fault_recovery_test.go`。

**接口：** FaultController 的 `Apply(ctx, Action) (Receipt, error)`、`Restore(ctx, Receipt) error`、`VerifyRecovery(ctx, Receipt) error`。Action 为逻辑目标和故障类型；Receipt 保存具体目标、原状态、运行身份及外部执行 ID。

- [ ] 写测试：没有控制权拒绝故障；准备中取消也恢复；Restore 成功但健康检查失败仍隔离；恢复错误不覆盖原违规；旧 PID 或过期租约不能直接接管。
- [ ] 写差异恢复测试：未改变节点不重启、变更已恢复不重复恢复、外部用户已改变状态时不覆盖、缓存驱逐不宣称恢复原热度；Receipt 必须携带 before-state 和本次变更身份。
- [ ] 运行 `go test ./internal/driver/dingofs/fault ./suites/durability ./tests/contract -run 'Fault|Recovery|Ownership'`。
- [ ] 实现外部 chaos 调用适配，使用固定结构协议和资源身份；默认故障关闭。
- [ ] 对 client/fsync、MDS 命名空间恢复、旧缓存成员保留目录重加入分别定义契约，不共用一个宽泛“故障后数据必须存在”断言。
- [ ] 用专用资源验证故障执行、效果证据、恢复、连续健康与下一实例可运行；不能只检验控制命令退出码。
- [ ] 将被测生命周期操作留在场景，把普通 setup/teardown 留在 Provider，提交。

### T14：完整报告、覆盖门禁和运行诊断

**阶段：** M1 有 JSON 基础，M4 完整。**依赖：** T05、T06、T11、T12。

**文件：** 创建 `internal/report/{json,junit,html,allure,coverage,timings,rebuild}.go`、`internal/cli/{summarize,report}.go`、`internal/artifact/redact.go`、`tests/contract/report_test.go`。

**接口：** `report.Write(ctx, RunReport, outputDir) error`；RunReport 包含实例、断言、配置证据、语义契约、覆盖集合、阶段耗时、资源等待与残留资源。

- [ ] 写测试：必测 SKIP 非零退出；零实例非零退出；INCONCLUSIVE 在 JUnit 不伪装为普通通过；HTML 转义文件名和服务错误；秘密不出现在配置与命令附件中。
- [ ] 写离线测试：禁用网络后从完整原始事件重建 summary/报告；缺失事件明确标为不完整；suite 失败仍输出阶段和健康报告；未要求 Allure 时缺工具无影响，显式要求时生成失败记录 ERROR。
- [ ] 运行 `go test ./internal/report ./internal/artifact ./tests/contract -run 'Report|Coverage|Redact'`。
- [ ] 实现控制台、JSON、JUnit、独立 HTML；用同一 RunReport 避免不同输出的通过数漂移。
- [ ] 实现 `summarize --run`、`report --run` 和可选 Allure 导出，统一读取 RunReport 或完整事件；保留 phases、precheck、health-before/after 与配置证据，重新生成报告不重复运行用例。
- [ ] 把准备、排队、执行、校验、恢复和清理耗时分开，原始实例结果与重试结果分别保留。
- [ ] 报告生成失败仍保留原始 JSONL；最终退出码反映报告错误，不抹掉已有测试失败，提交。

已知 issue 首版只作为诊断元数据，原始 FAIL 仍使必测门禁失败。以后启用豁免策略时，需增加独立 `gate` 层及测试：按 issue/到期时间/版本/Profile/Check ID/失败签名精确匹配，环境 ERROR 不豁免，误匹配失败和意外通过均可见，绝不能实现用例级“任何失败都允许”。

### T15：旧用例迁移、外部工具与效率验收

**阶段：** M4。**依赖：** T10-T14。

**文件：** 创建 `migration/{catalog,mapping}.yaml`、`internal/driver/external/{command,results,effects}.go`、`tests/e2e/migration_test.go`、`docs/{migration,usage,performance-baseline}.md`。

**接口：** 映射包含 old ID/path、new scenario/version、Profile bindings、contract、parameters、assertion equivalence、status/reason。ExternalTool adapter 提供版本探测、输入隔离要求、结构化结果和影响描述。

- [ ] 静态提取原场景目录，人工核对代表性用例的意图与断言；不根据文件名自动判断语义等价。
- [ ] 对 `dingofs-new-autotest` 的 seed 场景建立 `design-only/seed/behavior-verified/migrated` 成熟度记录；其中 concurrent_flush 现有写后读步骤不得计为并发 flush，补齐行为与 Oracle 后才能升级覆盖。
- [ ] 优先迁移基础文件、overwrite/truncate、远程缓存失效、writeback 持久性、旧缓存重加入、元数据清单等代表场景。
- [ ] 写对账测试：原用例 ID 无丢失或重复归属；未迁移项有原因；新实例 Profile 和契约明确；MDS-only 不被计作数据测试覆盖。
- [ ] 运行 `go test ./tests/e2e -run Migration`；真实对比使用隔离环境和相同 seed 集合，逐项核对断言与证据。
- [ ] 接入所需 fsx/fsstress/pjd-fstest/xfstests，按工具实际隔离需求授权；需要 scratch 设备的工具不能运行在任意挂载点。
- [ ] 需要临时运行 Python legacy 时仅通过可选外部进程入口，对环境生命周期按独占依赖推导；标注 engine=legacy 和原始结果，不把旧代码复制进 Go 内核或冒充原生覆盖。
- [ ] 对相同实例集合分别运行 jobs=1 与 jobs>1，记录总时间、准备次数、资源等待、校验量和结果差异；并行没有收益时定位瓶颈，不删除断言。
- [ ] 完成开发者指南、自动化指南、新增场景/驱动/操作指南及支持矩阵，提交。

效率验收记录格式：

```text
environment fingerprint | profile set | scenario set | seeds
jobs | prepare count | prepare seconds | queue seconds | wall seconds
verified objects/bytes | PASS/FAIL/SKIP/ERROR/INCONCLUSIVE
peak IO slots | resource conflicts | cleanup/recovery outcomes
```

## 5. 依赖顺序与交付门槛

```mermaid
flowchart LR
    T01 --> T02
    T01 --> T03 --> T04 --> T05 --> T06
    T06 --> T07
    T06 --> T08
    T05 --> T09
    T02 --> T10
    T09 --> T10
    T08 --> T11
    T09 --> T11
    T10 --> T11
    T07 --> T12
    T11 --> T12
    T12 --> T13
    T12 --> T14
    T13 --> T15
    T14 --> T15
```

图仅表示主要依赖，精确依赖以各任务说明为准。执行时优先完成一个可交付闭环：

1. **M0：** T01、T02 的协议路线结论。
2. **M1：** T03-T06、T09 基础数据校验、T14 基础 JSON/退出码；开发可单挂载自测。
3. **M2：** T07、T08、T10；配置组生命周期、多机与 MDS 接入可用。
4. **M3：** T09 扩展、T11、T12；配置矩阵和一致性证据完整。
5. **M4：** T13-T15；故障恢复、报告、迁移和效率验收完成。

这是一份分阶段总实现方案，不要求一次提交全部子系统。每个里程碑可独立评审和交付，未实现的能力在 CLI 中明确不可用。

## 6. 框架自身验证策略

### 6.1 不依赖真实集群的验证

- fake Driver 注入 stale read、丢写、短写、错误 errno、重复目录项和延迟生效。
- fake Provider 注入部分启动失败、配置不符、清理失败与重复资源身份。
- fake Worker 注入乱序/丢失事件、断线、重复结果与卡住的操作。
- scheduler 使用假时钟与显式通道同步检查互斥、公平、取消和预算。
- 使用临时本地目录检查功能行为，但它不证明分布式语义或远程缓存正确。

### 6.2 真实隔离环境的验证

按 Attached 单客户端、Attached 双客户端、Managed 客户端+借用缓存、Managed 专用缓存、MDS-only、两机 Worker、异配置矩阵、专用故障环境顺序验收。每次记录客户端/服务版本与实际配置。

只有在用户为实际执行提供目标后才运行远端或故障验证；本文的设计授权不等于选定了某个真实集群。执行阶段沿用明确指定的目标和权限，不重复询问已经提供的信息。

### 6.3 发布前命令

```bash
go test ./...
go test -race ./pkg/... ./internal/...
go vet ./...
go build ./cmd/fstest
```

真实环境测试默认不随 `go test ./...` 自动连接集群，使用显式环境参数或 integration build tag。所有验证应保留失败输出；在修复后重跑受影响范围，发布门禁再执行完整检查。

## 7. 需求到任务的覆盖对照

| 设计要求 | 实现任务 | 验收证据 |
| --- | --- | --- |
| 一个挂载点即可测试、Go API 共用 | T03-T05 | CLI/API 同场景结果一致，borrowed 不被回收 |
| MDS-only 与端到端区分 | T02、T10 | API 闭环与范围清单，MDS-only 无伪造挂载 |
| client/cache 多配置与异配置 | T03、T07、T12 | 实际配置、合法矩阵、双向组合清单 |
| 同配置生命周期复用 | T07 | 多实例单次准备、回滚与恢复隔离测试 |
| 场景不写资源声明 | T04、T06 | 逻辑 Flow 不含 claims，效果由操作与适配器推导 |
| 并行和效率 | T06、T15 | 无冲突时并行、冲突时互斥、同覆盖效率基线 |
| 数据与元数据 Oracle | T09 | 已知损坏检出，校验完整性对账 |
| 并发历史和语义契约 | T11 | 合法/非法/unknown 样本、离线反例 |
| 分层缓存路径与状态 | T12 | 有归因命中证据，污染指标不通过 |
| 故障恢复与持久性 | T13 | 注入生效、正确恢复、失败环境隔离 |
| 可信状态与覆盖报告 | T01、T14 | 零执行非成功、必测缺失非零退出 |
| 旧用例维护和工具复用 | T15 | ID/断言映射、未迁移原因、工具隔离说明 |
| Recipe/Suite 共享与命名边界 | T03、T12 | 同 Scenario 多配置、未知/循环引用拒绝、选择来源和完整实例去重 |
| Action/Verifier 分离 | T04、T06 | Check 不隐藏 I/O、证据采集影响进入 Plan |
| base/effective/runtime 配置来源 | T07 | client/cache 合成、重复键与端口冲突测试、配置来源证据 |
| 分阶段健康与差异恢复 | T05、T07、T13 | Attached 保持挂载、owned 无残留、未改变节点不重启 |
| 离线报告与可选 CI 导出 | T14 | 无网络重建、报告失败保留原始结果、Allure 非强制依赖 |

## 8. 文档完成标准与实施边界

本文给出了模块位置、核心接口、任务依赖、测试输入、执行命令和验收门槛。实现前先阅读配套分析文档，不能只按任务标题开发而忽略契约。

当前未创建 Go 项目、未安装依赖、未启动服务、未执行真实用例。MDS 协议兼容、Profile 的版本行为和并发加速收益均有明确的实施验证任务，不能提前标记为已支持或已验证。
