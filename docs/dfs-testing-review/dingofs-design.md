# DingoFS 测试组织方案

[返回目录](README.md) · [对照 go-auto](go-auto-review.md)

## 1. 六个概念

| 概念 | 回答的问题 | 例子 |
|---|---|---|
| Test Suite 测试套件 | 按什么目标组织用例 | 文件操作、缓存路径、配额、跨客户端一致性 |
| Test Case 测试用例 | 在哪些前提下执行哪些动作 | 写入 A、预热、覆盖为 B、重开读取 |
| Test Environment 测试环境 | 在什么资源和配置上执行 | 双客户端、本地与远程缓存、写回开关 |
| Test Data 测试数据 | 用什么输入 | 4 KiB、4 MiB、1 GiB、可复现随机种子与版本 |
| Expectation 预期结果 | 怎么判定 | 长度、内容、errno、可见性时限、命中路径 |
| Test Plan 测试计划 | 此次选择哪些组合 | PR、日常回归、发布、故障专项 |

测试类别可作为上层导航。Suite 通常按功能划分，跨模块场景按验证目标划分。Case 尽量只写一次，按 ID 被多个套件引用。Environment 可以分为物理资源清单、客户端参数 Profile 和角色拓扑。一次执行要能追溯到用例、有效配置、具体数据与断言。

| 类别 | 可组织的 Suite |
|---|---|
| 基础功能 | 文件、目录、软硬链接、权限、锁、xattr |
| 管理 | 挂载、配置、配额、回收站、备份恢复 |
| 缓存 | 预热、淘汰、过期、本地盘、远程组、分层回填、写回 |
| 分布式语义 | 并发竞争、跨端可见性、完整性 |
| 恢复 | 客户端、元数据、缓存节点、对象存储、网络 |
| 兼容和性能 | POSIX、内核、升级、fio、mdtest、IOR |
| 长稳和业务 | 资源泄漏、随机差分、训练读取、检查点 |

## 2. 从 CI 定位到一个用例

以 JuiceFS 的 [command.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L236) 为例，Test Quota 步骤将后端传给 [quota.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh#L14)。该脚本相当于一个 Suite，test_total_capacity 是其中一条 Case。

1. 创建容量 1 GiB 的卷并挂载，写满后等待配额统计刷新。
2. 继续追加必须失败，检查 No space left on device。
3. 扩容到 2 GiB，等待配置生效，再写 1 GiB，复查上限。
4. 删除文件，检查回收站占用和清空后的空间释放，再覆盖硬链接等情况。

脚本末尾加载 [run_test.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/common/run_test.sh)。无参数时扫描 test_ 函数，传参时只运行指定函数。每条在子 Shell 中执行、计时、检查退出码，失败中止该套件。Python 固定测试、Hypothesis 状态机、Go Test、外部 POSIX 套件各自使用对应的发现和执行方式。

## 3. 动态矩阵如何工作

在 GitHub Actions 中，以下片段是语法示例，非 go-auto 配置。

```yaml
strategy:
  fail-fast: false
  matrix:
    meta: [redis, mysql]
    storage: [s3, local]
    cache: [none, disk]
steps:
  - run: bash test.sh ${{ matrix.meta }} ${{ matrix.storage }} ${{ matrix.cache }}
```

矩阵是三层循环，2 × 2 × 2 展开为 8 个任务。某一组会得到 bash test.sh redis s3 disk，Shell 通过 $1、$2、$3 接收。matrix.meta 由 YAML 中的 meta 数组提供，suite 也可以是自定义字段。GitHub 不会据此自动发现测试套件，执行脚本必须知道如何解释参数。

静态矩阵提前列出组合。动态矩阵先用 build-matrix 根据事件或文件变化计算 JSON，将其写入 GITHUB_OUTPUT，声明 Job 输出，再由下游 needs 和 fromJson 展开。JuiceFS 集成测试在 PR、push 时选 3 种后端，定时、手动选 9 种。参数相互依赖时可显式列出 include 组合。若有 20 条用例和 3 种适配环境，全部跑完应有 60 次执行，代码只维护 20 条。资源不足应报告等待或未完成。

<a id="juicefs"></a>

## 4. JuiceFS 基本功能测试使用哪些缓存

已核对固定版本的 [挂载参数](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/cmd/flags.go#L168)、[缓存文档](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/docs/en/guide/cache.md)和[工作流步骤](juicefs-ci-steps.md)。

| 套件 | 配置判断 |
|---|---|
| pjdfstest、ltpfs | 常规挂载，沿用默认数据缓存 |
| fsrand、integrationtests、ltpsyscalls、xattr | 启用扩展属性，沿用默认数据缓存 |
| random-test | 按参数选择子目录，沿用默认数据缓存 |
| permission-check | 额外关闭 attr、entry、dir-entry 缓存，使用非默认权限检查 |
| cache.sh、crash_consistency.sh | 各用例自行挂载，覆盖正常及 Writeback 等配置，详见 CI 分析 |

Linux root 常规默认本地缓存目录 /var/jfsCache，容量上限 100G，客户端 --writeback 默认关闭，--open-cache 默认 0s，属性和目录项缓存默认 1s。上述基础工作流未显式配置远程缓存矩阵。默认 close-to-open 描述同一文件关闭再打开的语义，旧 FD、路径 stat、删后同名重建另测。启用 open-cache 会放宽可见性。默认配置、路径命中与跨端验证是三种不同证据。不可将这些默认值直接用于 DingoFS。

## 5. 基础测试和缓存专项共用环境

同一套文件操作放在多个环境运行。若测试目的变为淘汰、回填、命中或写回恢复，则单独组织专项 Suite，并继续引用合适的 Profile。

| 测试目标 | 无数据读缓存 | 仅本地 | 仅远程 | 本地与远程 |
|---|---|---|---|---|
| 基本读写、覆盖、截断、改名、删除、完整性 | 跑 | 跑 | 跑 | 跑 |
| 多客户端一致性与故障恢复 | 按契约 | 按契约 | 按契约 | 按契约 |
| 本地淘汰与磁盘异常 | 不适用 | 跑 | 不适用 | 跑 |
| 远程命中、节点故障 | 不适用 | 不适用 | 跑 | 隔离本地命中后跑 |
| 本地未命中、远程回填、复读本地命中 | 不适用 | 不适用 | 不适用 | 跑 |
| 配额、ACL、xattr | 以基线为主 | 按风险扩展 | 按风险扩展 | 按风险扩展 |

例如同一条覆盖写用例先写 A，再读 A 预热，等长写 B 并成功关闭，独立客户端重新打开校验 B。若仅分层模式读到 A，先用命中计数及元数据版本区分本地未失效、远端未更新、旧 inode 和读端尚未重新打开。功能断言看版本与内容，专项还要证明实际经过目标路径。

缓存配置可以复用。已部署实例的复用还要求数据、缓存冷热状态、计数器、客户端参数和故障状态可隔离或恢复。磁盘满、节点重启与损坏注入应使用隔离资源。普通场景可共享挂载、分配独立目录，并用计数增量取证。

## 6. Writeback、CTO 和参数覆盖

四种读缓存组合乘以写回开关和 CTO 开关，在三个维度完全独立时理论上有 16 组。先查产品支持关系。暂存 stage、本地读缓存、远端组、填充策略、写回后缀、元数据缓存均可能影响结果。不能用 Profile 名称推断 CTO 开关或落盘保证。

| 验证边界 | 判定原则 |
|---|---|
| CTO | A 成功关闭后通过独立屏障通知 B 重新打开同一文件，按契约校验最新版本。旧句柄另测 |
| 允许陈旧 | 记录首次看到新版本的时间，并在约定期限验收，不把任意等待当作通过 |
| fsync 后保持写端打开 | 单独约定这个同步点的跨端可见性，不与 CTO 混用 |
| 写回、暂存盘保留 | 确认有待上传数据，崩溃后重挂、补传、排空、冷端复验 |
| 暂存盘丢失 | 根据明确的持久性承诺分级判定，单列故障模型 |

例如，测试满盘可把容量调整到 100 MiB，过期测试用 5 秒，淘汰用 1 GiB 与 LRU。建议通过派生 Profile 或局部覆盖实现，合并后校验支持关系、记录生效配置、按需重新挂载，结束后恢复。这是设计建议，不假设已有任意覆盖字段。

## 7. 计划与报告

- PR 选择默认基线、无缓存对照和变更影响最大的模式。按源码变更触发相关套件，公共代码修改扩大覆盖。
- 每日优先覆盖全部支持的读缓存路径及高风险写回场景。发布覆盖适用核心组合、长稳和恢复，保留不适用原因。
- 每条结果至少能追踪计划、Suite、Case、角色拓扑、有效配置、数据尺寸及种子、预期契约、实际状态、证据与清理结论。将未执行、跳过、未命中故障和失败分开。
- 一个 Case 在多个环境下产生多个场景。同一场景被多个计划选中时保留执行记录，统计覆盖时按场景去重。计划表、执行报告、缓存路径证据分别回答选了什么、是否通过、实际走了哪条路径。
