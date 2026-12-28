# 16-tikv 双客户端回归复用验证

2026-12-28，在 `16-tikv` 实机执行。代码基于 `7b220c1`，包含工作区的双端清单复用改动。

**三个入口均可复用同一份用例，默认快速检查均为 6/6 通过。** 同机开发自测与跨机已有挂载均通过预检，完整回归各执行 52 项，48 项通过，4 项失败，没有跳过。按顺序逐项比对，用例 ID、定义摘要、断言契约摘要和首轮结果全部一致。**完整回归未通过**，两个命令均返回 1。复测和诊断单独计数，不覆盖首轮结果。

[逐项结果 CSV](validation-16-tikv-dual-regression-20261228.csv) 按[回归清单](../configs/profiles/cases/dual-regression.yaml)排序，列中“—”表示该轮未选中。[快速清单](../configs/profiles/cases/dual-quick.yaml)的 6 项已包含在完整回归内，另用默认入口独立执行。报告链接指向本次控制机的本地运行产物。

[后续排查与修复验证](validation-16-tikv-rename-reopen-20261228.md)记录原生文件操作复现、报告修复和临时读端缓存对照。

## 实测范围

| 方式 | 写端 → 读端 | 资源与配置 |
|---|---|---|
| 开发自测 `--dev` | node16 → node16 | Runner 在临时卷上启动两个独立客户端，首轮端口 52000、52001，挂载 ID 3307、3603 |
| 已有挂载 `--attached` | node16 → node17 | 两机的 `/home/sunjj/dingofs-minio-bj` 均挂载 `DingoFS:dingofs-devtest16-minio-bj`，挂载 ID 分别为 2076、5096 |
| 同机已有挂载 `--mount` 两次 | node16 → node16 | 写端 `/home/sunjj/dingofs-minio-bj`，读端 `/home/sunjj/dingofs-tikv-minio`，同一测试卷，挂载 ID 分别为 2076、1818 |

开发自测使用控制机缓存的 cluster16 构建，本次未重新编译客户端。首轮实测两种方式均关闭 `enable_cache`、`enable_stage` 和 `vfs_data_writeback`，FUSE attr、entry 缓存均为 1 秒，VFS dentry 缓存为 10 秒。两组客户端构建、卷和拓扑不同，无法单独归因于是否跨机。同机已有挂载另外实跑默认 6 项及回归中的 4 个失败项，未在该组合上重复运行全部 52 项。

| 程序 | SHA-256 |
|---|---|
| Runner | `56fad2e24c213d253944bf32e4a9986c8de3415d8548091500a535f296571f7a` |
| 同机开发客户端 | `6e865e1102a93f25132e7e790899272f3556006ebcfd020d65a965d870b7dc2b` |
| 三个常驻客户端 | `e255f56a92b52bd95febc8b0d8e2d3fccd709980310d4ee9b2c7410bc6cb63e7` |

## 执行结果

| 方式 | 通过 / 执行 | 失败编号 | 本机报告（Run ID） |
|---|---|---|---|
| 开发自测 quick | 6 / 6 | 无 | [`1d305d1d40c0873e9f37f7a381f0a4f1`](../output/runs/1d305d1d40c0873e9f37f7a381f0a4f1/report.html) |
| 同机已有挂载 quick | 6 / 6 | 无 | [`d218556b504b8b093da59af3a3f55863`](../output/runs/d218556b504b8b093da59af3a3f55863/report.html) |
| 跨机已有挂载 quick | 6 / 6 | 无 | [`11537ac14414b23cb077e567be287518`](../output/runs/11537ac14414b23cb077e567be287518/report.html) |
| 开发自测 regression | 48 / 52 | 19、21、25、49 | [`8d2d64ae1c64a73ccbba141d81ab8553`](../output/runs/8d2d64ae1c64a73ccbba141d81ab8553/report.html) |
| 跨机已有挂载 regression | 48 / 52 | 19、21、25、49 | [`b9a6098b325e300a9623503895526f7b`](../output/runs/b9a6098b325e300a9623503895526f7b/report.html) |
| 开发自测 4 项复测 | 0 / 4 | 19、21、25、49 | [`01f2bc805d88e2cfca4a1458692dcf8c`](../output/runs/01f2bc805d88e2cfca4a1458692dcf8c/report.html) |
| 跨机已有挂载 4 项复测 | 1 / 4 | 21、25、49 | [`414b80873ced021686a3cb1e0dba80e8`](../output/runs/414b80873ced021686a3cb1e0dba80e8/report.html) |
| 同机已有挂载 4 项选测 | 0 / 4 | 19、21、25、49 | [`7db4fe58342b182b51d7796eed300f39`](../output/runs/7db4fe58342b182b51d7796eed300f39/report.html) |

同机已有挂载使用与跨机已有挂载相同的写端，读端换为 node16 的另一个常驻客户端。两端挂载的设备号分别为 `0:156` 和 `0:150`。同机选测复现了首轮全部 4 项失败，可以直接用这对挂载排查。

14 份报告经 `dingofs-test-runner audit` 核验均确认清理完成。测试结束后再次预检，三处常驻挂载的源和挂载 ID 均未变，未发现本轮遗留的临时挂载。12:20（北京时间）检查 `16-tikv` 环境锁为空闲。

## 首轮失败项

下表编号对应 CSV。两种方式均在发布满 10 秒后核验，读端对目录和路径的调用有先后顺序。开发复测使用新的临时卷，跨机已有挂载复测沿用原挂载。

| 序号及用例 | 两轮完整回归中的现象 | 开发复测 | 跨机已有挂载复测 |
|---|---|---|---|
| 19 · `meta.batch_namespace_visibility` | 16 个文件改名、另 16 个删除后，目录只列出新名，但 16 个改名前的旧路径仍可 stat，inode 与对应新名一致 | 失败 | 通过 |
| 21 · `meta.directory_tree_rename_visibility` | 父目录只列出 new-tree，仍可按 old-tree 访问旧树及其子项 | 失败 | 失败 |
| 25 · `meta.rename_recreate_old_visibility` | 目录只列出 new，stat old 仍成功。失败发生在改名核验阶段，尚未重建旧名 | 失败 | 失败 |
| 49 · `data.write_during_read_consistency` | 写端覆盖 4 MiB 后，读端关闭旧句柄并重新打开，仍读到完整 V1。首字节期望 0xca，实得 0x35。旧句柄读到的内容仅作诊断 | 失败 | 失败 |

## 读端缓存对照

[诊断套件](../configs/suites/consistency/metadata.yaml)在 node16、node17 上为每轮另起受控客户端，使用原测试卷的隔离目录。改名组开启 stage，覆盖写组关闭 stage。仅在各组内对照[读端参数](../configs/profiles/clients/reader-metadata.yaml)，每个组合执行一次。

| 方式 | 通过 / 执行 | 失败编号 | 本机报告（Run ID） |
|---|---|---|---|
| `stage-on` · 改名基线 | 0 / 3 | 25、19、21 | [`7dbb363b73287396a62a6c0ff3e9da79`](../output/runs/7dbb363b73287396a62a6c0ff3e9da79/report.html) |
| `on-entry-zero` · `fuse_entry_cache_timeout_s=0` | 0 / 3 | 25、19、21 | [`442943f7de8fcfbd605cfa0da0cd6422`](../output/runs/442943f7de8fcfbd605cfa0da0cd6422/report.html) |
| `on-dentry-zero` · `vfs_meta_dentry_cache_ttl_s=0` | 3 / 3 | 无 | [`445ad999478d9324c42eb698a9608141`](../output/runs/445ad999478d9324c42eb698a9608141/report.html) |
| `stage-off` · 覆盖写基线 | 0 / 1 | 49 | [`7fa1b1d9604b6777e99173448c8af74f`](../output/runs/7fa1b1d9604b6777e99173448c8af74f/report.html) |
| `off-attr-zero` · `fuse_attr_cache_timeout_s=0` | 0 / 1 | 49 | [`38eb80398027c1f15e566cdd939d5693`](../output/runs/38eb80398027c1f15e566cdd939d5693/report.html) |
| `off-inode-zero` · `vfs_meta_inode_attr_ttl_s=0` | 0 / 1 | 49 | [`4ad2d7f500d75e7ff24cf6c95f96a86a`](../output/runs/4ad2d7f500d75e7ff24cf6c95f96a86a/report.html) |

从运行中的客户端核验了参数。改名组仅在读端 VFS 目录项缓存 TTL 从 10 秒降为 0 时全部通过，可优先排查旧路径的缓存失效。仅关闭 FUSE entry 缓存未消除失败。覆盖写组在三种配置下均通过新句柄读到完整 V1，单独关闭 FUSE 属性缓存或 VFS inode 属性缓存均未解决。样本有限，尚不能确定根因。没有更改常驻客户端参数或放宽断言。

## 复现

在控制机仓库根目录执行。其他机器使用可用的本地客户端路径。前两个入口去掉 `--suite regression` 即可单独运行默认快速检查。先用 `preflight` 替换 `run` 可预检。

```bash
client="$HOME/.local/share/dingofs-test/builds/cluster16/6e865e1102a93f25/dingo-client"
./devtest run --target 16-tikv --dev --client-binary "$client" --suite regression
./devtest run --target 16-tikv --attached --suite regression

# 在 node16 明确指定同一测试卷的两个独立挂载
pair=(--target 16-tikv --worker node16 --mount /home/sunjj/dingofs-minio-bj --mount /home/sunjj/dingofs-tikv-minio)
./devtest preflight "${pair[@]}" --suite regression
./devtest run "${pair[@]}"
./devtest run "${pair[@]}" --suite regression \
  --case meta.batch_namespace_visibility --case meta.directory_tree_rename_visibility \
  --case meta.rename_recreate_old_visibility --case data.write_during_read_consistency

# 本次已有挂载复测，依赖控制机保留的执行记录
./devtest rerun d66766390b338fa2c9e0c4add6feaad2 --lock-wait 3m

# 开发自测按 ID 复测
./devtest run --target 16-tikv --dev --client-binary "$client" --suite regression \
  --case meta.batch_namespace_visibility --case meta.directory_tree_rename_visibility \
  --case meta.rename_recreate_old_visibility --case data.write_during_read_consistency
```

诊断命令使用表中的 Profile 后缀。以下各组分别选取 3 项改名检查和 1 项覆盖写检查。

```bash
for profile in stage-on on-entry-zero on-dentry-zero; do
  ./devtest run --target 16-tikv --suite consistency/metadata#diagnostics \
    --environment-profile "dual.no-cache.$profile"
done
for profile in stage-off off-attr-zero off-inode-zero; do
  ./devtest run --target 16-tikv --suite consistency/metadata#diagnostics \
    --environment-profile "dual.no-cache.$profile" --case data.write_during_read_consistency
done
```
