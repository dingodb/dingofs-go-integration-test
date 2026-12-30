# 第五批元数据并发与三端一致性

[模块索引](../generated/module-index.html) · [Suite 配置](../../configs/suites/filesystem/namespace.yaml) · [覆盖清单](coverage.csv)

本批七项用例归入 `namespace` 和 `meta-cache`。三个客户端独立挂载同一文件系统，使用 `triple.no-cache.stage-off`。A、B 在每项用例开始时列目录、读取已有文件，并对预期缺失的路径检查 stat 和打开返回 ENOENT。C 不参加预热或变更。并发新增与删除、并发改名两项中，A、B 立即验证各自的变更，C 在竞争结束后立即核验终态。A、B 按[跨端路径等待时间](../environment-yaml-configuration.md#并发和句柄用例的跨端终态)核对完整视图。

## 七项用例

| 设计组 | 用例定义 | 并发操作和判据 |
|---|---|---|
| M15 | [meta.warm_exclusive_create](../../internal/cases/definitions/metadata/warm_exclusive_create.yaml) | 双端先确认名称缺失，再用不同载荷排他创建同一个文件。只有一方写满，另一方返回 EEXIST 且写入零字节。与不预热的 M28 形成对照 |
| M15 | [meta.mkdir_race](../../internal/cases/definitions/metadata/mkdir_race.yaml) | 双端同时 mkdir，只有一个成功，另一端返回 EEXIST。三端看到同一个空目录 |
| M15 | [meta.file_directory_race](../../internal/cases/definitions/metadata/file_directory_race.yaml) | A 创建文件，B 创建同名目录。只允许一方成功，另一方返回 EEXIST。核对胜者类型、身份及内容 |
| M11 | [meta.parallel_create_unlink](../../internal/cases/definitions/metadata/parallel_create_unlink.yaml) | 同一目录下 A 删除旧文件，B 新增另一文件。核对所有删除路径消失，新文件全部存在 |
| M11 | [meta.parallel_rename](../../internal/cases/definitions/metadata/parallel_rename.yaml) | 双端分别改名自己创建的文件。旧名全部消失，目标文件各自保留原 inode 和内容 |
| M03 | [meta.cross_parent_replace_read](../../internal/cases/definitions/metadata/cross_parent_replace_read.yaml) | A 跨目录覆盖已存在的目标，B 同时重新打开。每次只能读取完整原目标或完整源文件。目标缺失、短读、混代均失败 |
| M02 | [meta.cross_parent_reuse](../../internal/cases/definitions/metadata/cross_parent_reuse.yaml) | A 跨目录移动后立即以新版内容复用源名。B 并发打开目标时只允许 ENOENT 且零字节或完整源内容。最终两个名字指向不同对象 |

每项使用八组独立路径。每轮检查两个请求的返回结果，至少一轮须在控制端观察到请求时间重叠。两端均成功或均失败对同名创建属于错误。并发增删和独立改名要求双方均成功。

三端分别按操作结果推导的清单，精确比较目录集合、类型、inode、文件链接数、大小和完整内容。应消失的名字同时验证 stat 与按名打开。跨目录改名还检查两个父目录的身份和完整子项。检查只覆盖实际取样和终态，不证明服务端调用同时执行，也不证明任意时刻两个目录可组成同一快照。预热表示执行过相应查询，未计量缓存是否命中。

## 运行和查证

40 集群使用允许同一测试身份双端写入的私有动态卷清单。前五项在隔离目录中允许 B 创建对象，并且只能变更自己创建的对象。后两项仅 A 写入。C 始终只读。不需要故障注入权限。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
suite=configs/suites/filesystem/namespace.yaml
env40=.local/40-metadata-writers.yaml
"$runner" cases list --tag namespace-parallel
"$runner" plan --dry-run --environment "$env40" --config "$suite" --suite namespace-parallel
"$runner" run --environment "$env40" --config "$suite" --suite namespace-parallel --keep-report
```

单项复测可在最后一行追加 `--case meta.mkdir_race`。报告中 `baseline` 为双端基线，`results` 为逐轮操作检查，`overlap` 为请求重叠，`owner`、`peer`、`cold` 分别对应三端终态。用 `audit --report <report.json>` 核对判定与回收，另查同目录的动态卷台账。

## 2026-12-17 在 40-dingofs 的执行记录

[本地 HTML 报告](../../output/runs/8a52c36679c1eb437e0e9f83fb212a36/report.html)记录 7 项用例、21 个步骤全部通过，共 56 轮竞争，用时 3 分 46.723 秒。审计确认已回收，动态卷 `metadata-p0-ff18532511824c9336e4cfe6258ec97a`（ID 10046）已删除。控制端启用身份映射，使用站点双写配置。实测 Runner 的 SHA-256 为 `95a462ab8e8a5e19bc987f3b29f17cb98b0635e56e1fe69af88c24317e3ff004`。工作区并行开发期间另行构建了 bin 版本，已对照两者发布清单的 36 个批次一致。

| 同名竞争 | A 胜出 | B 胜出 | 失败方结果 |
|---|---:|---:|---|
| 文件与文件 | 1 | 7 | 8 次 EEXIST |
| 目录与目录 | 0 | 8 | 8 次 EEXIST |
| 文件与目录 | 0 | 8 | 8 次 EEXIST |

文件与目录竞争的实测只观察到目录胜出。[本地反例和双向胜出测试](../../internal/cases/namespace_parallel_test.go)另用固定顺序验证文件胜出和目录胜出两个分支。胜出次数不作为公平性判断。
