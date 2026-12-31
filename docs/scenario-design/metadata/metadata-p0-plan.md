# 元数据 P0 建设及复测计划

当前状态见 [12 月 31 日专项评审](final-review-20261231.md)。下文保留前期计划与执行时的历史口径。

[53 个 P0 单元](metadata-coverage-matrix.csv)中，首轮补齐 5 个缺失单元，本轮为 18 个部分覆盖单元中的 17 个补足核心断言。剩余 1 个为大目录长稳。下面分开列出复测、离线检查和专用环境验收。覆盖状态只描述检错能力。

**[40 集群本轮验收](../metadata-acceptance-40-20261230.md)已完成常规执行和独立身份验证。** 本轮 7 个失败中有 6 个已知问题复现。优先排查 meta.swap_layered 的预热流量，已知问题保留回归验证。下一轮从[最近失败和缺证入口](metadata-retest.csv)开始，另加 meta.cross_parent_replace_read 的原序 node40、node41、node42。meta.rename_unlink_race 必须跑交换序 node41、node40、node42。下表保留本轮执行前的分组。

## 第一步，先复测有证据的失败

[验收前 37 项清单](../metadata-acceptance-40-targets-20261230.csv)每行保留原套件、Case 和 Profile，可复制末列作为 Runner 的离线计划参数。6 个最近失败、31 个缺证，已逐一离线核对场景 ID。本轮新增的三个场景均进入 full 和 release，日常调度不变。按环境分开安排如下。

| 批次 | 范围 | 前提及验收 |
|---|---|---|
| 双写角色，3 项 | rename_unlink_race、cross_parent_replace_read、rmdir_create_race | 双端同目录可写，第三端独立。按[角色互换步骤](../metadata-rollout-20261230.md)同时跑原序和交换序，分别保留每轮请求区间、真实 errno、服务端请求关联和冷热终态 |
| 基础与工具，6 项 | 硬链接失败、跨父子树、条件 xattr、tar、ctime、随机截断 | 保留原生效挂载参数和种子。复核预热端旧树、条件写失败后原值与键集、硬链接固定 mtime，另补 ctime 和截断两个指定配置 |
| 非属主，3 项 | access_revocation、denied_mutations、directory_access_cycle | 独立非特权身份，保存 UID、主组、附加组及映射。允许、拒绝、再允许均需真实调用 |
| 缓存，10 项 | 9 组 remote_metadata_matrix、1 组 swap_layered | 独占组、共享组和本地写回按原套件分别准备，核对实际层级、预热及流量归属。预热失败不用于推断发布后内容 |
| 单端与目录，3 项 | metadata_single、metadata_errno、directory_reuse_visibility | 单端检查严格纳秒设时，三端确认同卷独立挂载。冷端不提前查询 |
| 并发遍历，4 项 | readdir_mutation | 无缓存、本地读、共享远端和写回分别验证真实重叠，保留静止后集合 |
| 竞争，8 项 | M30–M37 | 按每条用例核对共同写入、独立观察及权限身份。chmod 访问端必须为非属主且不能绕过权限 |

先完成以下命令，使用当前源码和临时二进制。最后一条命令逐项检查复测计划，每次只允许命中预期场景。

```bash
work=$(mktemp -d)
go build -buildvcs=false -o "$work/runner" ./cmd/dingofs-test-runner
python3 tools/review_test_matrix.py --runner "$work/runner" --verify-retests
```

这组命令不会挂载或执行集群测试。真实集群的现有试跑命令、环境前提和故障限制见[落地记录](../metadata-rollout-20261230.md)。复测必须保留最早失败及对应构建，修复有效需要在同配置、同角色顺序下复现失败并对照候选版本。性能和耗时另计。

## 第二步，验证首轮补齐的五个单元

[硬链接失败与目录竞争](../../../internal/cases/metadata_failure_race.go)各自独立注册，[非属主权限](../../../internal/cases/namespace_mutations.go)扩展原用例。[空目录创建与删除](../../../internal/fault/external/workflow_io.py)共用 TC-FAULT-DUR-DIR-01 的一次单 MDS 重启，控制端保存故障前的名称、inode 和属性摘要，恢复后由 fs2 只读复核。旧版文件恢复报告不能证明本轮新增断言已通过。

以下命令接上方构建步骤，仅生成离线计划。第一条选中单端及双写加独立观察端场景，第二条单独选中非属主场景。40 环境供预演，真实执行前需分别核对写权限和 UID 映射。第三条仅展开 79 环境的[独立故障专项](../../fault-testing.md)，需要已检出的 chaos-tool 仓库。必须指定 `--workflow-go` 才会使用本轮扩展的检查。

```bash
"$work/runner" plan --dry-run --run-file docs/scenario-design/metadata/metadata-p0-new.yaml
"$work/runner" plan --dry-run --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/filesystem/namespace.yaml --suite namespace-integrity \
  --case metadata.denied_mutations --environment-profile dual.no-cache.stage-off
"$work/runner" fault plan --workflow-go --environment configs/environments/dedicated/79-dingostore.yaml \
  --case TC-FAULT-DUR-DIR-01 --chaos-tool-path "$(realpath ../dingofs-chaos-tool)"
```

本地回归可在仓库根目录运行以下命令，检查合法结果、错误注入、助手分派和清理。独立助手使用同一个临时文件系统，权限拒绝由测试夹具模拟。故障测试在本地修改恢复样本，不会重启 MDS。

```bash
go test -buildvcs=false ./internal/cases ./internal/drivers/posix ./internal/executor ./internal/fault/external \
  -run 'Test(MetadataP0Extensions|NamespaceMutationOracles|NoOverlapDoesNotClaimProductFailure|PinnedChildProbe|ChildProbePreservesReplacement|LinkAndChmodProbeGuards|MetadataProbeHelpers|MetadataP0WithHelpers|DirectoryBoundaryRejectsIncompleteRecovery|DirectoryEvidenceRequiresOriginalIdentity)$'
```

| 单元 | 最小实施与控制条件 | 必须检出的反例 |
|---|---|---|
| hardlink L2 | 固定测试目录内准备两个不同对象并保存两侧快照。分别对已存在目标和不存在的源发起真实 link，要求 EEXIST、ENOENT。复核 inode、nlink、名称与内容 | 失败后增加引用、目标被替换、助手本地拦截被当成 syscall |
| chmod L2 | 非属主无特权，父目录可搜索，先确认目标和属主。尝试放宽 mode 要求 EPERM，属主回读，非属主再次验证访问限制 | 错误码正确却放宽权限，或测试实际以属主执行 |
| rmdir L4 | 已知空目录，A 删目录，B 在目录内独占新建文件。检查控制端请求区间重叠，停写后第三端验树 | 双成功、成功创建但文件消失、无重叠被当成竞争通过 |
| mkdir L5 | 同步父目录基线，建立空子目录，按支持范围同步子目录及父目录，定向重启后由冷端核对父集合、类型、属性与空集合 | 仅能恢复非空目录，空目录消失或变成文件 |
| rmdir L5 | 先建立并同步待删空目录和保留目录，删除后同步父目录并记录保留目录身份。与上一行共用故障及验证步骤，分别检查新目录、保留目录和已删目录 | 旧名复活、兄弟目录误删、EIO 当成 ENOENT |

**竞争判据**。在无其他干扰、承诺原子目录操作且两端均获授权时，允许删除成功、创建 ENOENT、最终父目录中无该名称，或创建成功、删除 ENOTEMPTY、最终目录仅有预期文件。其他错误按产品契约单独评审。无实际重叠只能提供顺序验证。区分父路径解析失败、打开父目录后子项创建失败和预检失败。

**探针边界**。[Link](../../../internal/drivers/posix/link_xattr_linux.go)在系统调用前检查源归属与目标是否存在，[Chmod](../../../internal/drivers/posix/metadata_mutation_linux.go)拒绝未跟踪对象，[Rmdir](../../../internal/drivers/posix/directory_linux.go)检查目录身份。新增调用通过[现有受限探针](../../../internal/drivers/posix/metadata_probe_linux.go)，绑定本次实例、固定路径、父目录及预期对象，保留通用驱动保护。报告分别标出检查前提失败、实际返回码、调用后状态。

## 第三步，验证本轮补强的 17 个单元

| 层级 | 入口 | 必须检出的反例 |
|---|---|---|
| L1 基础，6 项 | [fs.metadata_single](../../../internal/cases/metadata_single.go) | 空目录权限和集合错误，硬链接计数漂移，相对软链接移到新父目录后仍指向旧对象，chmod 误改属主，显式设时丢失纳秒或修改省略字段，缩至零再扩展读出旧数据 |
| L2 异常，4 项 | [fs.metadata_errno](../../../internal/cases/definitions/fs/metadata_errno.yaml) | stat 子路径、列举文件和缺失目录、首次与重复删除、负长度和目录截断共七个失败。要求真实 errno，拒绝部分结果和失败后旁路对象损坏 |
| L3 多端，2 项 | [meta.directory_reuse_visibility](../../../internal/cases/metadata_directory_reuse.go) | 负项未失效、已删除空目录仍可见、原名重建仍返回旧空目录。以新标记区分代次，独立记录冷端首查和预热端到期结果 |
| L4 遍历，1 项 | [meta.readdir_mutation](../../../internal/cases/readdir_mutation.go) | 扫描与变更请求没有交集时不能通过。判定控制端请求区间，避免推断服务端执行顺序。停写后核对精确集合和逐项内容 |
| L5 恢复，4 项 | [目录同步工作流](../../../internal/fault/external/workflow_io.py) | 属性漂移，跨父覆盖后旧名残留，硬链接拆成独立副本，截短数据恢复后再扩展读到旧尾 |

以下命令先展开[七项预演](metadata-p0-followup.yaml)，再选取单 MDS 定向强杀流程的离线计划，最后在本地验证反例、真实 Linux 系统调用和恢复顺序。

```bash
"$work/runner" plan --dry-run --run-file docs/scenario-design/metadata/metadata-p0-followup.yaml
"$work/runner" fault plan --workflow-go --environment configs/environments/dedicated/79-dingostore.yaml \
  --case TC-FAULT-DUR-DIR-01-EXT --chaos-tool-path "$(realpath ../dingofs-chaos-tool)"
go test -buildvcs=false -race ./internal/cases ./internal/drivers/posix ./internal/executor ./internal/fault/external ./tests \
  -run '^Test(SingleMetadataOracles|SingleMetadataProbeGuards|ReaddirRequiresOverlappingCalls|MetadataP0WithHelpers|DirectoryBoundaryRejectsIncompleteRecovery|DirectoryEvidenceRequiresOriginalIdentity|ScaleResourceChecks|ScalePagesRejectBadResults|MetadataScaleLocal)$'
```

**执行条件**。单端设时场景按 1 ns 精度比较显式 atime 和 mtime，交替使用 UTIME_OMIT，不依赖自动更新 atime。若产品声明其他精度，需独立评审适用范围。四种遍历配置分别准备对应缓存，不能混用结果。

**故障顺序**。两个工作流均使用 `--workflow-go`。先明确独占环境、目标 MDS 和恢复办法。准备时同步文件和两个父目录，控制端在卷外保存逐路径属性摘要。故障命中后 fs2 只读复核名称、类型、内容、硬链接、inode、mode、UID、GID、大小、nlink、mtime 和 ctime。控制端比对成功后才单独发起再扩展，复核原基线、前缀和补零。定向强杀必须单独核实目标与故障命中证据。历史重启结果不能代替本轮专项。

## 第四步，验收剩余的 MD04-L6 大目录长稳

[规模测试](../../../tests/metadata_scale_real_linux_test.go)要求同机、同卷、同根的两个独立 DingoFS 挂载。先核实客户端 PID 与两个挂载的对应关系，并根据对应构建和规格确定停压后的增长上限。程序核对进程启动时间，无法自动证明挂载归属。以下命令会在指定的专用卷上创建并清理本轮目录。分次选择 10000、100000、1000000，单轮验证后再独立安排 24h 长稳。留足最后一轮及清理时间。

```bash
export DINGOFS_SCALE_A="${MOUNT_A:?}" DINGOFS_SCALE_B="${MOUNT_B:?}"
export DINGOFS_SCALE_PID_A="${CLIENT_A_PID:?}" DINGOFS_SCALE_PID_B="${CLIENT_B_PID:?}"
export DINGOFS_SCALE_MAX_FD_GROWTH="${FD_BUDGET:?}"
export DINGOFS_SCALE_MAX_RSS_KIB_GROWTH="${RSS_BUDGET_KIB:?}"
DINGOFS_SCALE_FILES=10000 DINGOFS_SCALE_DURATION=24h DINGOFS_SCALE_SETTLE=10s \
  go test -buildvcs=false -tags realenv ./tests -run '^TestMetadataScale$' -count=1 -v -timeout 36h
```

每页 257 项，清点名称并抽验身份，保存每轮耗时、FD 和 RSS 的基线、清理后与停压后数据。停压后重新检查两个挂载与残留，逐客户端比较相对起点的增长。两项预算均为非负整数，RSS 单位为 KiB。未提供完整预算只能报告功能结果。缺少双挂载时的跳过不能作通过证据。验收时分别保留每档命令与输出、实际轮数和时长、采样趋势及资源回收记录。

## 交付验收

每条补测都需提交合法样本和至少一个能击中目标检查的反例。先在受控环境验证原始现象，再走 Profile、Suite、Run 评审。核对新增与原有场景 ID、清理及耗时。需要改动正式矩阵时单独评审 release 摘要。未命中故障、缺身份、缺真实调用或清理失败都要保留证据，不能标为通过。
