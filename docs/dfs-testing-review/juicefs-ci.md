# JuiceFS 自动化 CI 场景与实现

本文核对 [JuiceFS 4d73f9c3 的工作流](https://github.com/juicedata/juicefs/tree/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows)、本地组合 Action 和测试脚本。共 41 个工作流，89 个 Job 定义，723 个步骤定义，含 16 个显式禁用的步骤。统计未展开矩阵和组合 Action，包含文档检查和发布。未执行上游 CI，也未核实仓库分支保护设置。

**查找方法**　从下表按场景进入[逐项执行清单](./juicefs-ci-steps.md)，查看触发路径、定时表达式、运行机、依赖、矩阵、超时和每一步源码。下表之后详解核心场景的脚本实现与失败判定。另附[命令和缓存测试函数索引](./juicefs-ci-functions.md)。

## 一次变更如何进入 CI

1. **选择工作流**。GitHub Actions 根据每份 YAML 的事件、目标分支与文件路径独立匹配。39 份声明 PR，37 份声明 push，37 份支持手动，35 份有计划任务，1 份监听 release。事件有重叠。比如目标为 main 且只修改 pkg 下普通 Go 文件的 PR，符合 integrationtests 的路径过滤，但不匹配 fsrand 或 command 的路径。推送 v* 标签另触发制品发布。
2. **拆分任务**。部分工作流先用 build-matrix 把后端数组写到 GITHUB_OUTPUT，后续 Job 通过 needs 和 fromJson 展开。静态矩阵直接写在 strategy.matrix。fail-fast 为 false 时某个组合失败后其余组合仍可执行。常见并发组使用工作流名和 PR 号，新提交可取消同一 PR 的旧运行。
3. **准备环境**。典型 Linux 挂载测试先 checkout，再由 [build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/actions/build/action.yml) 准备 Go、FUSE 与相关依赖，按编译目标执行 make 对应的 .cover 目标或使用指定二进制。需要 TiKV 等后端时使用 [cache-tiup](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/actions/cache-tiup/action.yml)。[start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh) 提供启动引擎、生成连接地址、建库等函数。
4. **运行测试**。挂载类场景通常先 format、mount，再读取挂载点的 .accesslog 确认 FUSE 可用。命令类通过 META 环境变量向 Shell 脚本传后端。SDK、单测与元数据直连任务有自己的入口。
5. **收集证据**。覆盖率任务将 GOCOVERDIR 指向 cover，借助 [挂载 Action](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/actions/mount-coverage-dir/action.yml) 和 [上传 Action](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/actions/upload-coverage/action.yml) 收集数据，用 go tool covdata percent、textfmt 及 go tool cover 生成报告。没有上传令牌时可跳过上传。部分任务另存日志、失败样本或 results.json。
6. **汇总结果**。23 份工作流有 success-all-test。以 fsrand 为例，汇总 Job 用 needs 等待上游，if: always() 保证失败后仍能执行，读取工作流结论，发现 failure 时退出 1，非手动运行失败时尝试通知 Slack。是否阻止合并还取决于仓库配置。


## 场景索引

点击场景查看逐步清单，点击文件名查看固定版本源码。PR 表示拉取请求，推表示 push，手表示手动，定表示计划任务，发表示 release 事件。事件仍受分支、标签、文件路径及条件限制。

| 场景与步骤 | 工作流 | 触发 | 执行方法与检查点 |
|---|---|---|---|
| [01 缓存](./juicefs-ci-steps.md#ci-01) | [cache.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml) | 推 PR 定 手 | cache.sh 逐项执行预热、写回、淘汰、校验与故障场景，检查客户端及临时日志。 |
| [02 变更日志回放](./juicefs-ci-steps.md#ci-02) | [changelog_replay.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml) | 推 PR | 组合源与目标引擎，建立独立数据库，changelog_replay.sh 调用 Python 测试套件，覆盖全部指定 dump 格式并归档结果。 |
| [03 故障注入](./juicefs-ci-steps.md#ci-03) | [chaos.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml) | 推 PR 手 定 | 在 kind 中部署 CSI 与依赖，启动 PVC 负载，按矩阵注入单项故障，检查完成状态、挂载与业务日志。 |
| [04 文档](./juicefs-ci-steps.md#ci-04) | [check-doc.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/check-doc.yaml) | 推 PR | 准备 Node.js，依次检查 Markdown 格式、文本规范、断链与锚点。 |
| [05 CodeQL](./juicefs-ci-steps.md#ci-05) | [codeql-analysis.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml) | 推 PR 定 手 | 按语言初始化并分析，过滤排除路径，上传 SARIF。分析任务完成与告警处置须分开看。 |
| [06 Windows 命令](./juicefs-ci-steps.md#ci-06) | [command-win.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml) | 推 PR 手 定 | 安装 WinFsp、winsw、MinGW 和 Redis，构建后执行 Windows 文件操作、GC、备份恢复、克隆、配额等（ACL 步骤已禁用），归档日志。 |
| [07 Linux 命令](./juicefs-ci-steps.md#ci-07) | [command.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml) | 推 PR 定 手 | 按事件生成后端列表，三个并行任务组依次调用命令脚本，分别覆盖通用命令、配额及升级与接口，最后汇总。 |
| [08 命令差分](./juicefs-ci-steps.md#ci-08) | [command2.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml) | 推 PR 定 手 | 以 Redis 为一端、矩阵后端为另一端，random.sh 先跑固定示例再跑随机命令，检查断言及客户端日志。 |
| [09 内核编译负载](./juicefs-ci-steps.md#ci-09) | [compile.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml) | 推 PR 定 手 | 格式化并挂载，在文件系统上并行编译 Linux 源码，检查构建结果与客户端致命错误。 |
| [10 覆盖率汇总](./juicefs-ci-steps.md#ci-10) | [coverage-report.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml) | 推 PR 手 定 | 清理旧数据，挂载覆盖率目录，按分支与测试类型选择日期，汇总并上传。部分无数据分支会成功退出。 |
| [11 依赖审查](./juicefs-ci-steps.md#ci-11) | [dependency-review.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dependency-review.yml) | PR | PR 中使用 dependency-review-action 审查依赖变化，判定由 Action 配置控制。 |
| [12 同引擎备份恢复](./juicefs-ci-steps.md#ci-12) | [dump_load.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml) | 推 PR 定 手 | 准备元数据与测试数据，分别运行二进制、快速 JSON、普通 JSON 模式的导出导入测试，检查日志。 |
| [13 备份恢复基准](./juicefs-ci-steps.md#ci-13) | [dump_load_bench.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml) | 推 PR 定 手 | 清理环境并准备后端，分格式执行 dump/load 基准，记录耗时及日志。 |
| [14 跨引擎迁移](./juicefs-ci-steps.md#ci-14) | [dump_load_cross_meta.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml) | 推 PR 定 手 | 选源和目标组合，分格式运行导入导出脚本，对比文件树、属性和泄漏检查结果，归档 dump。 |
| [15 文件系统差分](./juicefs-ci-steps.md#ci-15) | [fsrand.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml) | 推 PR 定 手 | 启用 ACL 与 xattr，先跑两个固定示例集，再由 Hypothesis 对两棵树执行相同操作，检查断言和致命日志。 |
| [16 Python fsspec](./juicefs-ci-steps.md#ci-16) | [fsspec.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml) | 推 PR 手 定 | 建虚拟环境、编译 libjfs、格式化卷，设置 JUICEFS_META 并执行 pytest。 |
| [17 S3 随机测试](./juicefs-ci-steps.md#ci-17) | [gateway-random.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml) | 推 PR 定 手 | 准备网关和后端，先执行示例再执行随机 S3 操作，检查断言日志。 |
| [18 网关同步](./juicefs-ci-steps.md#ci-18) | [gateway.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml) | 推 PR 手 定 | 按文件大小、隔离级别及后端启动网关，多进程同步后递归 diff，另测空目录行为。 |
| [19 挂载集成](./juicefs-ci-steps.md#ci-19) | [integrationtests.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml) | 推 PR 定 手 | 运行 gofslock 和 flock，编译 secfs.test 工具，运行 fsx 随机 I/O（fsracer 已编译，运行步骤禁用），检查日志。 |
| [20 Lance 测试样本](./juicefs-ci-steps.md#ci-20) | [lance-resolver-fixture-drift.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml) | 推 PR 手 | 准备 Go 和 Python，检查测试样本漂移、预热范围是否充分，再运行黄金样本比对。 |
| [21 LTP 文件系统](./juicefs-ci-steps.md#ci-21) | [ltpfs.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml) | 推 PR 定 手 | 启动 Redis 并挂载，构建 LTP，用 rm_fs 过滤列表，执行 fs-jfs 并检查 TCONF 与失败日志。 |
| [22 LTP 系统调用](./juicefs-ci-steps.md#ci-22) | [ltpsyscalls.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml) | 推 PR 定 手 | 选择后端与测试类型，挂载后构建 LTP，按 rm_syscalls 过滤并执行 syscalls-jfs，检查失败日志。 |
| [23 变异测试](./juicefs-ci-steps.md#ci-23) | [mutate-test.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml) | PR 手 | 生成测试文件矩阵，准备数据库，执行变异测试，汇总报告并按条件写入 PR 评论。 |
| [24 版本性能对照](./juicefs-ci-steps.md#ci-24) | [perf-test.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml) | 推 PR 定 手 | 按配置跑当前版本，清理后切换旧版本并重跑相同负载，比较结果。比较命令容许失败。 |
| [25 权限模式](./juicefs-ci-steps.md#ci-25) | [permission-check.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml) | 推 PR 定 手 | 禁用属性及目录项缓存并启用 non-default-permission，运行 pjdfstest 的 Perl 用例。 |
| [26 POSIX 接口](./juicefs-ci-steps.md#ci-26) | [pjdfstest.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml) | 推 PR 定 手 | 动态选择后端，格式化并挂载，构建 pjdfstest，使用 prove -rv tests/ 汇总断言。 |
| [27 Python SDK](./juicefs-ci-steps.md#ci-27) | [pysdk.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml) | 推 PR 定 手 | 独立运行流式回归，矩阵任务准备 SDK 与卷（挂载步骤禁用），执行基础、文件读写、SDK 示例与随机测试。 |
| [28 随机目录负载](./juicefs-ci-steps.md#ci-28) | [random-test.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml) | PR 手 定 | 按目录布局、热点和删除方式运行 random-test runOp，删除目录并检查残留与操作日志。 |
| [29 发布渠道核对](./juicefs-ci-steps.md#ci-29) | [release-distribution-check.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml) | 发 定 手 | 确定目标版本，检查分发元数据及超期不一致，分任务验证安装器、Homebrew、PPA、Scoop、Docker 和 Maven Central。 |
| [30 制品发布](./juicefs-ci-steps.md#ci-30) | [release.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml) | 推 | 匹配发布标签后准备 Go 和 Java，运行 GoReleaser 并上传和发布 SDK。此流程会产生外部发布动作。 |
| [31 递归删除](./juicefs-ci-steps.md#ci-31) | [rmfiles.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml) | 推 PR 定 手 | 生成测试树，分别执行单次删除和三个并发 rmr，最终确认目标目录消失。并发单次返回码被容忍。 |
| [32 Java SDK](./juicefs-ci-steps.md#ci-32) | [sdktest.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml) | 推 PR 手 定 | 准备 Java、Redis、挂载及 Kerberos，编译 libjfs，分组运行 Maven、Flink、Ranger、Kerberos 测试并打包。 |
| [33 安全回归](./juicefs-ci-steps.md#ci-33) | [security.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml) | 推 PR 定 手 | 分别执行 govulncheck、gosec、回归测试和模糊测试，按条件保存报告和失败输入。 |
| [34 数据同步](./juicefs-ci-steps.md#ci-34) | [sync.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml) | 推 PR 手 定 | 按普通、加密、随机文件树、MinIO、集群、排除规则六类分派脚本，按条件收集检查点日志。 |
| [35 随机单测](./juicefs-ci-steps.md#ci-35) | [unit-random-tests.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml) | 推 PR 手 定 | 将随机种子、检查次数、步数及后端地址传给 make unit-random-test，失败时打印复现信息。 |
| [36 Go 单元测试](./juicefs-ci-steps.md#ci-36) | [unittests.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml) | 推 PR 手 定 | 按六个 Make 目标拆分，准备对应数据库及所需外部服务，再执行目标并采集覆盖率。 |
| [37 Vdbench 长负载](./juicefs-ci-steps.md#ci-37) | [vdbench.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml) | 推 PR 手 定 | 选择元数据与存储组合，执行 Vdbench，上传结果，检查 RuntimeException、成功结束标志和客户端日志。 |
| [38 代码与构建验证](./juicefs-ci-steps.md#ci-38) | [verify.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml) | 推 PR 手 定 | 并行运行 lint 和 Go 版本矩阵，检查模块、Linux、精简版、Windows、动态库及可选存储构建。 |
| [39 版本兼容](./juicefs-ci-steps.md#ci-39) | [version_compatible_hypo.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml) | 推 PR 定 手 | 选择旧客户端、元数据和存储，准备二进制与工具，运行 testVersionCompatible.py 并保存命令及日志，注意超时分支。 |
| [40 Windows 挂载](./juicefs-ci-steps.md#ci-40) | [wintest.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml) | 推 PR 手 定 | 准备 WinFsp 及编译环境，运行单元测试、格式化和挂载，再跑 WinFsp、winfstest、FSX 和子命令。 |
| [41 扩展属性](./juicefs-ci-steps.md#ci-41) | [xattr.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml) | 推 PR 定 手 | 选择后端并挂载，检出与已安装 pyxattr 匹配的测试版本，指定 TEST_DIR 跑 pytest。TiKV 和 Badger 分支排除空值测试。 |

## 核心场景如何执行和判定

### 1. 挂载集成与系统调用

[集成工作流](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml) 在 push 与 PR 下选 Redis、MySQL、TiKV。定时和手动增加 SQLite3、TiDB、PostgreSQL、Badger、MariaDB、FoundationDB，合计 9 种。定时表达式为 UTC 每天 19 点，对应北京时间次日 03 点。

1. 每个后端独立构建、建库、格式化并挂载 /jfs，执行 stat /jfs/.accesslog。
2. 在 /jfs 下检出固定版本 gofslock，执行 go test。另一组 flock 将 TMPDIR 指向 /jfs/tmp，使临时文件落到被测卷。
3. 构建 secfs.test 的 fsx 和 fsracer。将 /tmp/fsx.out 链接到 /jfs/fsx.out，确保随机 I/O 落在挂载点。fsx 的时长参数在 PR 与 push 为 300 秒，定时和手动为 900 秒。fsracer 的运行步骤为 if: false。
4. 结合测试命令退出码与日志判断。多种后端各自执行独立测试，这无法单独证明多主机间一致性。

[pjdfstest](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml) 在挂载目录构建套件并执行 `sudo prove -rv tests/`。[权限模式](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml) 额外将 attr-cache、entry-cache、dir-entry-cache 置零并启用 non-default-permission。两条 LTP 工作流先复制测试清单，再用 [过滤脚本](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/bash/rm_list.sh) 排除指定项，使用 kirk 执行选中集合，提取失败与跳过日志。应把跳过项与通过项分列。

### 2. 三种随机测试的区别

| 场景 | 输入与执行 | 如何判断 |
|---|---|---|
| [随机单测](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml) | make unit-random-test 传随机种子、后端 URL 和 steps=200，默认 checks=10000，TiKV 为 1500 | Make 目标状态，失败后打印失败文件 |
| [状态机差分](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml) | Redis、MySQL、TiKV 各一组，启用 ACL，回收站天数设为零，挂载时启用 xattr。先跑 fs_test.py、fs_acl_test.py，再跑 fs.py | 对比参考树与被测树逐步操作结果，日志检查 AssertionError 和 FATAL |
| [随机目录负载](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml) | 调整目录结构、Zipf 热点和删除操作。PR 用 600 秒，其他默认 1800 秒，可手动指定 | 负载后分别用选定删除方式清理，检查目录残留、file-op.log 和客户端日志 |

[fs.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/fs.py) 默认比较 /tmp/fsrand 与 /tmp/jfs/fsrand，通过两组 FsOperation 对同一操作断言。该工作流匹配特定测试文件变更，也可以手动或每周日 UTC 17 点触发。样例库下载和上传都设为 if: false。随机执行步骤允许出错，而且使用 tee 管道，后续关键字检查可能漏掉没有 AssertionError 的异常。Job 总时限为 60 分钟，单步配置的 120 分钟无法延长它。

### 3. Linux CLI 与崩溃恢复

[command.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml) 的 push 分支默认选 Redis，PR、计划任务及手动运行选 MySQL、Redis、TiKV。三个任务组分别展开，所以三后端时有 9 个命令测试 Job 实例，另有矩阵生成和汇总。组内步骤按顺序执行。

| 任务 | 测试范围 | 条件 |
|---|---|---|
| command_test1 | changelog、分层存储、挂载、GC、配置、ACL、克隆、fsck、崩溃恢复、网关、调试、信息与格式化 | 外部 fork PR 跳过使用特定凭据的分层存储步骤 |
| command_test2 | quota.sh 检查容量、inode、嵌套目录、恢复及修复 | 按后端执行 |
| command_test3 | 平滑升级及接口 | 平滑升级仅 Redis 分支执行 |

[run_test.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/common/run_test.sh) 支持按参数选择函数，无参数时扫描 test_ 开头的函数，在子 Shell 中逐项执行并记录时间，非零退出时停止。没有发现用例时只打印提示，不能仅凭最后的成功文字判断实际执行量。

**崩溃测试的关键是建立独立的持久性证据。** [crash_consistency.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/crash_consistency.sh) 通过以下步骤验证正常挂载和写回两种模式。

1. 配置最多 10 万个 4 KiB 文件。[写入器](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/crash_writer.py) 同步文件与目录后，再把文件名、SHA-256、长度记录到宿主机清单，并同步清单。
2. 写入约 15 秒后定位确实服务 /jfs 的挂载进程并强制终止，避免误杀覆盖率挂载。卸载残留挂载，确认清单至少有一条已同步记录。
3. 默认模式重新挂载，检查 .accesslog，用[校验器](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/crash_verify.py) 验证清单，递归 fsck，再清空专用缓存重挂复验。
4. 写回模式先加 `--writeback --upload-delay 1h` 制造待上传数据。故障前暂存数为零就判失败。保留缓存目录、去掉上传延迟后重挂，验证清单并等待暂存排空，再 fsck 和冷读复核。

该场景验证客户端挂载进程崩溃且本地暂存盘保留时的恢复能力。主机掉电、暂存盘丢失和元数据主节点切换需要另外设计实验。

### 4. 缓存与元数据迁移

- [cache.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh) 包含后台与批量预热、内核写回、大小阈值、内存缓存、过期、LRU、校验、空间和 inode 耗尽、缓存盘故障、同名覆盖等函数。例如 rename 场景在回收站开启时覆盖目标文件并核对 MD5，验证旧缓存没有污染新内容。
- [跨引擎导入导出](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_cross_meta.sh) 从源卷生成测试树，再经 dump/load 在目标端恢复。脚本用 diff --no-dereference、stat、ACL 和 xattr 对比，并在删除场景检查泄漏对象数量。具体检查随子用例变化。
- [变更回放](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/changelog_replay/run.py) 由 Redis、MySQL、TiKV 三种源与三种目标组成 9 组。每组按 JSON、二进制分别运行 unittest，写 results.json 记录用例数、失败、错误和跳过。找不到匹配用例报错，任一格式测试未通过则退出 1。

### 5. Kubernetes 混沌测试

[chaos.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml) 按 13 个实际矩阵值分别执行。模板中的 redis-bandwidth 没有被该矩阵选中。

| 目标 | 矩阵故障 | 组合数 |
|---|---|---:|
| MinIO | 延迟、I/O 延迟、内存、CPU、限带宽 | 5 |
| Redis | I/O 延迟、网络延迟、内存、CPU | 4 |
| JuiceFS | 限带宽、内存、CPU、网络延迟 | 4 |

1. 创建 kind 集群，安装 CSI，部署 Redis、MinIO、StorageClass 和 PVC。
2. 启动 [dynamic 工作负载](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/dynamic.yaml)。minio-delay 分支还调整超时、重试、预读及缓存配置，并部署[专用校验任务](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/verifier.yaml)。
3. 安装 Chaos Mesh 2.5.1，等待组件就绪。在[模板](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/workflow.yaml)中启用当前矩阵指定的故障并提交。
4. 等待业务完成并检查挂载 Pod。minio-delay 等待专用 Job，超时上限 1200 秒。minio-io 和 minio-delay 跳过挂载 Pod 升级，其他分支检查升级成功标志。
5. 收集 CSI、挂载、业务及依赖日志。专用校验任务要求出现 PASS 标志。按分支检查数据不匹配、校验损坏及错误块计数。收集日志的步骤并不一定对其中所有错误做断言。

### 6. 新旧版本性能对照

[perf-test.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml) 的后端标签为 redis、redis-nocache、mysql、tikv。cases 只选 mdtest_fio。支持指定当前和历史提交，默认路径构建当前代码并安装旧版。先在 /tmp/jfs 执行当前版本，清理后在 /tmp/jfs_old 执行旧版，分目录保存结果。

| [脚本场景](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/perf/mdtest_fio.sh) | 实际负载 | 每版本次数 |
|---|---|---:|
| 1、2 | MPI 四进程 mdtest，分别为树形目录和带 102400 字节写入的文件测试 | 每项 3 次取平均 |
| 3 | 内置 juicefs mdtest，10 线程、3 目录、深度 3、100 文件参数 | 1 |
| 4、5 | fio 64 KiB 顺序写、随机写，8 个 Job，结束时同步 | 每项 1 |
| 6、7 | fio 4 KiB 顺序读、随机读，8 个 Job | 每项 1 |
| 8、9 | fio 1 MiB 多文件顺序写、读，8 个 Job，nrfiles=8 | 每项 1 |

[比较脚本](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/perf/compare_mdtest_fio.sh) 以旧版为基准设置 20% 容差，检查 mdtest 指标和 fio IOPS，发现回退可退出 1。工作流调用末尾带有 `|| true`，所以比较失败本身不会让这个步骤失败。判断性能回退要读取比较输出。

## 移植到其他文件系统时的实现建议

先复用组织方式，替换产品命令与数据契约。以下是建议，不属于已核实的 JuiceFS 配置。

1. 把后端启动、挂载检查、测试执行、清理拆成独立脚本。CI 负责事件过滤、矩阵、超时、权限和结果归档。每个实例创建独立命名空间，清理脚本只处理本次测试资源。
2. 在 PR 运行短矩阵，在计划任务扩大后端与时长。源码变更路径也要覆盖对应场景。只匹配测试脚本会遗漏产品改动触发的回归。
3. 用独立报告记录计划数、实际执行数、跳过数、退出码和故障命中证据。将超时、空样本、缺少报告标为未完成。注意 [兼容性工作流](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L130) 对捕获到的 124 设有成功退出分支。
4. 使用 Bash 的 pipefail 保留 tee 上游失败，归档步骤用 always()，最终聚合检查所有必需任务。性能报告与发布阻断分开配置。
5. 为分布式语义补充独立主机 A/B/C、外部同步屏障及冷读校验。矩阵在不同后端独立执行，与多个客户端同时修改同一个卷验证的问题不同。

[返回分布式文件系统测试总报告](./dfs-analysis.md)
