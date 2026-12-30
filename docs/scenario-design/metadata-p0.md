# 元数据 P0 验证

[模块索引](../generated/module-index.html) · [权限和基础操作](../../configs/suites/filesystem/permission.yaml) · [日常基础回归与缺陷复测](../../configs/suites/filesystem/file.yaml) · [全部场景](coverage.csv)

[P0 判据与试跑入口](metadata/metadata-p0-plan.md)涵盖两轮补强，包括单端操作、失败完整性、冷热端目录重建、并发遍历及故障恢复。[七项离线预演](metadata/metadata-p0-followup.yaml)可单独选取本轮正式场景。

以下记录首批建设时的十三项用例，第三批包含 M10 和三个 P1 边界场景，均已进入 full 和 release，后续日常选测见[元数据回归实测](metadata-rollout-20261230.md)。业务模块仍为 namespace、meta-cache、attr。原先预留的四个标识可作为用例查询标签。

| 方向与标签 | 模块与用例 | 检查内容 |
|---|---|---|
| 基础操作 `meta-basic` | namespace · [fs.cross_parent_lifecycle](../../internal/cases/definitions/fs/cross_parent_lifecycle.yaml) | 创建两个父目录，跨目录移动文件，核对旧名 ENOENT、两侧精确集合、inode、权限、链接数、大小、mtime 和完整载荷，删除后确认空目录可以移除 |
| 并发一致性 `meta-concurrency` | meta-cache · [meta.unlink_open_race](../../internal/cases/definitions/metadata/unlink_open_race.yaml) | 双端预热八个文件，每轮同步放行 unlink 与新开读取。仅允许完整原文或 ENOENT 且无数据。终态两端均需目录为空，stat 和再次打开均返回 ENOENT |
| 真实权限 `meta-permissions` | attr · [metadata.access_revocation](../../internal/cases/definitions/metadata/access_revocation.yaml) | 记录执行身份和属主，依次设置 0644、0600、0644。每次等待一致性窗口后非属主重新打开。依次要求完整读取、EACCES 且零数据、完整读取。拒绝期间属主仍可读 |
| 异常完整性 `meta-integrity` | namespace · [fs.directory_failure_integrity](../../internal/cases/definitions/fs/directory_failure_integrity.yaml) | 重复 mkdir 返回 EEXIST，非空 rmdir 返回 ENOTEMPTY。每次失败与最初快照对照，核对父子 inode、UID/GID、mode、链接数、大小、mtime、ctime、两级目录及内容 |
| 并发一致性 `meta-concurrency` | meta-cache · [meta.exclusive_create_race](../../internal/cases/definitions/metadata/exclusive_create_race.yaml) | 两端以不同数据排他创建，只有一个成功，另一端 EEXIST 且零字节，三端查集合、inode、链接数和胜者内容 |
| 并发一致性 `meta-concurrency` | namespace · [meta.rename_unlink_race](../../internal/cases/definitions/metadata/rename_unlink_race.yaml) | 同源改名与删除只允许一方成功，另一方 ENOENT。三端复查所有源名消失，仅改名胜出的目标存在且保持原身份和内容。与 [MC-01 双端删除](metadata-atomic-20261230.md) 的双成功问题共同关联 [YFXM31-45444](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45444) |
| 基础操作 `meta-basic` | namespace · [meta.cross_parent_subtree](../../internal/cases/definitions/metadata/cross_parent_subtree.yaml) | 第二端预读源树及目标负项，第三端不预读。跨父目录改名后分别核对两侧目录集合、源路径失效、目标子树和叶文件。暂关联 [YFXM31-45440](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45440)，同根因待确认 |
| 真实权限 `meta-permissions` | attr · [metadata.denied_mutations](../../internal/cases/definitions/metadata/denied_mutations.yaml) | 非属主在 0755 目录下对 0644 文件尝试写、改名、删除，要求逐项 EACCES，双端身份、内容和目录不变 |
| 异常完整性 `meta-integrity` | namespace · [fs.rename_nonempty_integrity](../../internal/cases/definitions/fs/rename_nonempty_integrity.yaml) | 真实 rename 覆盖非空目录应返回 ENOTEMPTY 或 EEXIST，源和目标必须保留各自的目录和同名文件 |
| 基础操作与异常完整性 `meta-basic` | namespace · [fs.name_byte_boundary](../../internal/cases/definitions/fs/name_byte_boundary.yaml) | 取挂载端报告的名称上限，按字节构造上限减一、含中文和空格的上限名称及超长名称。超长返回 ENAMETOOLONG，已有条目不变 |
| 异常完整性 `meta-integrity` | namespace · [fs.symlink_failure_lifecycle](../../internal/cases/definitions/fs/symlink_failure_lifecycle.yaml) | 删除相对链接目标，验证链接本身仍在、跟随返回 ENOENT。互指链接返回 ELOOP，清理后核对旁路文件 |
| 并发一致性 `meta-concurrency` | namespace · [meta.replace_open_snapshot](../../internal/cases/definitions/metadata/replace_open_snapshot.yaml) | 八组独立路径分别竞争覆盖与重开，每次读取须为完整旧版或新版。窗口后双端检查新对象身份、内容与目录 |
| 真实权限 `meta-permissions` | attr · [metadata.directory_access_cycle](../../internal/cases/definitions/metadata/directory_access_cycle.yaml) | 目录 0755 → 0700 → 0755，非属主列目录及读子文件应先允许、再拒绝、再恢复。属主始终可访问 |

## 运行

从项目根目录构建 Runner。使用三台可独立挂载的节点，沿用站点锁目录。下面的私有配置路径为 40 集群示例。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
"$runner" cases list --tag meta-permissions
env40=.local/40-metadata-p0.yaml
suite=configs/suites/filesystem/permission.yaml
"$runner" plan --dry-run --environment "$env40" --config "$suite" --suite metadata-p0
"$runner" run --environment "$env40" --config "$suite" --suite metadata-p0 --keep-report
```

单项复测可在最后一行追加 `--case metadata.access_revocation`。并发和异常用例也分别进入 `--tag concurrency` 和 `--tag exception`。执行完成后打开终端给出的 report.html，在步骤中核对操作返回值和断言。使用 `audit --report <report.json>` 复核执行与回收，动态卷另外检查同目录下的 filesystem-*.json。

第三批使用非属主环境，可单独运行以下命令。

~~~bash
"$runner" run --environment "$env40" --config configs/suites/filesystem/attribute.yaml --suite metadata-boundaries --keep-report
~~~

### 第二批的两组执行

40 集群同名账号的两份私有清单均使用动态卷。非属主组在 `40-metadata-p0.yaml` 指定 `enable_uid_gid_map: false`。双写组在 `40-metadata-writers.yaml` 指定 `enable_uid_gid_map: true`，第二端必须通过跨主机写入预检。双方共享同一目录，第三端只读。两个配置只影响本次新建卷。

```bash
"$runner" run --environment .local/40-metadata-writers.yaml --config configs/suites/filesystem/namespace.yaml --suite namespace-races --keep-report
"$runner" run --environment "$env40" --config configs/suites/filesystem/namespace.yaml --suite namespace-integrity --keep-report
```

单独复核冷热端差异可在第二条命令追加 `--case meta.cross_parent_subtree`。检查 publish 步骤下的 hot、cold 结果，再对照 client2 和 client3 的 readdir_at、stat、read。仅凭目录集合正确无法确认旧路径失效。

上述两个身份条件在 40 当前同名账号配置下无法通过一个全局映射开关同时满足。按模块、标签或 full、release 组合选测时，须核对实际身份和写入能力。本页分组实测不等同于整份发布计划通过。

## 身份与环境

两端都应为非 root，UID、主 GID 各自不同。写端须持有文件，读端在自己的挂载视图下必须属于其他用户，不能是文件属主或所属组成员。40 集群两个节点的 dingofs 账号数字 ID 不同，在启用名称映射的共享卷上仍可能指向同一属主。此时 users 检查会失败，不能证明拒绝生效。该前提同样适用于包含该用例的 attr、filesystem 及回归计划。

可以使用真正不同的测试账号，或使用允许动态建卷的环境。在 [v3 私有环境副本](../filesystem-lifecycle.md)中保留站点 MDS、MinIO、客户端和锁配置，替换整个 filesystem 段。以下配置仅用于本次创建的隔离卷。运行前确认站点 dingo 支持 `--enable-uidgid-map`。

```yaml
environment:
  filesystem:
    mode: create
    name_prefix: metadata-p0
    enable_uid_gid_map: false
```

每组独立建卷，成功且客户端回收完成后删除，失败卷按台账保留待核查。不要修改共享卷的身份映射。普通读取权限验证不覆盖 ACL、同组授权、写权限或已打开句柄的撤权语义。

并发用例要求控制机单调时钟下至少一轮请求区间重叠。它检查客户端可观察到的合法读结果和最终状态，不推断服务端同时执行。每个竞争用例都检查八轮结果，未要求两端胜出次数相同。

## 第三批在 40 集群的执行记录

2026-12-17，`metadata-boundaries` 的四个场景和十个步骤全部通过，用时 2 分 3 秒。[本地 HTML 报告](../../output/runs/2ac008f19f310e641dabbab17dd65cd2/report.html)保留逐项断言。审计确认 4 项通过、0 项失败、资源已回收，两份动态卷台账均为 `deleted`。本次只验证第三批，未复测此前失败的用例。
