# 【一致性测试】【Client】跨父目录 rename 后，枚举目标目录使已返回 ENOENT 的旧路径再次可读

**判定为客户端元数据缓存一致性缺陷，建议 P1。** 用例 [meta.cross_parent_subtree](../internal/cases/definitions/metadata/cross_parent_subtree.yaml)，检查项 `publish.hot`。

**暂关联 [YFXM31-45440](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45440)** 【功能测试】【MDS】跨客户端批量改名并删除文件后，读端等待 10 秒仍可通过 stat 查询改名前的旧路径，边界和iNode不一致

两个场景均出现读端在改名后仍能查询旧路径的现象。本用例还观察到旧路径先返回 ENOENT，枚举新父目录后又恢复可读。两者是否同一根因待确认，保留独立回归用例和失败证据。

决定性证据来自 16-tikv 的追加诊断。改名成功且没有重建时，同一预热端对旧路径先得到 ENOENT，枚举目标目录后却能重新打开旧文件并读出 4096 字节，随后又得到 ENOENT。该结论不依赖产品是否承诺 10 秒内收敛。详见[逐事件记录](scenario-design/metadata-cross-parent-order-20261230.csv)。

## 【版本信息】

| 环境 | 客户端与本地匹配的源码提交 | MDS 指标采样 |
|---|---|---|
| 16-tikv | `main-b563f6b [ci/cd]`，`b563f6bea38038bb63e696ecf39e0792b4fb9e16` | 10.220.32.16:6910，`main-b563f6b` |
| 40-dingofs | `main-1c98d6ee1 [local]`，`1c98d6ee131561901ba4de2cc8ee54f6fcb49ca0` | 10.220.32.42:26900，`main-1c98d6e` |

自动化工程 main，基线 `f505de78667ae0e29a5b9eeb171f4058c6fd79a0`，含工作区测试增强。MDS 未逐台核验完整提交，未采集 TiKV、DingoStore、MinIO 的运行版本。

## 【测试环境】

| 环境 | client1 移动端 | client2 预热端 | client3 冷端 | 后端、卷和 MDS 配置 |
|---|---|---|---|---|
| 16-tikv | 10.220.32.16 | 10.220.32.17 | 10.220.32.18 | TiKV + MinIO，`dingofs-devtest16-minio-bj`，三节点各 6910–6912 |
| 40-dingofs | 10.220.32.40 | 10.220.32.41 | 10.220.32.42 | DingoStore + MinIO，`dingofs-devtest40-minio-bj`，三节点各 26900 |

三端独立挂载，`triple.no-cache.stage-off`，种子 1，数据读缓存与 Stage 关闭。默认元数据缓存参数为 dentry 与 inode 各 10 秒，FUSE entry 与 attr 各 1 秒，来自对应版本默认值和同配置专项采集。原用例未逐项记录运行时 TTL。对照组仅在 17 的本次临时挂载显式覆盖 `vfs_meta_dentry_cache_ttl_s=0`，已核对 client2 配置快照。

## 【问题描述】

目录已跨父目录移动，预热端仍可用旧路径重新打开并读取后代文件。同时新路径可用，冷端只认可新路径。依赖目录改名发布、归档或扫描的任务可能重复处理同一文件。此次观察没有证明后端存在两个持久化副本，也未验证旧路径写入。

## 【复现步骤】

1. 三端挂载同一文件系统。client1 创建 `left`、`right` 和 `left/tree/item`，写入 4096 字节，记录目录和文件 inode。等待 10 秒。
2. client2 枚举两个父目录，核对源子树并按路径读取文件，确认目标目录及文件不存在。client3 不访问测试对象。
3. client1 将 `left/tree` 改名为 `right/tree`。成功返回后静默等待 10 秒，期间不轮询。
4. client2 依次枚举两个父目录，查询旧目录、旧文件，重新打开并读取旧文件，再核验新树。client3 执行相同检查。保留此顺序，目录枚举本身可能影响缓存。
5. 16 环境按[复跑指引](scenario-design/metadata-atomic-20261230.md)先跑 subtree，再加 `--dentry-zero`，最后恢复默认重跑。每次使用新挂载和独立目录。

6. 追加诊断。保留同一预热流程和 10 秒静默期。在枚举任何父目录前、只枚举 left 后、再枚举 right 后，分别对同一个旧目录和旧文件执行 stat，并重新打开旧文件读取。验证新树和冷端后再静默 1.4 秒，重复检查。全过程中写端只做一次 rename。

## 【预期结果】

**核心判据**　若客户端已查明旧名称不存在，且没有任何重建或移回，后续对目标目录的只读枚举应保持该结论。目标 inode 的有效性不能证明旧父目录仍有指向它的名称。测试每次均通过路径重新打开，已持有的文件描述符不在此判据内。


当前自动化 [moveSubtree](../internal/cases/namespace_mutations.go) 按 10 秒最终一致性窗口验收。两读端均应看到 left 为空、right 仅有 tree，旧目录和旧文件 stat 及旧文件读取均返回 ENOENT。新树应保持目录和文件身份、完整清单及内容。该窗口是当前测试判据，产品对整秒 TTL 边界的承诺仍需确认。

## 【实际结果】

| 检查 | 预热端 | 冷端 |
|---|---|---|
| 枚举 left | 4 次默认失败中 2 次仍列出 tree，2 次为空 | 均为空 |
| stat 旧目录、旧文件 | 两项均返回 0 | ENOENT(2) |
| 重新打开旧文件并读取 | errno 0，4096 字节 | ENOENT(2)，0 字节 |
| 新子树 | 可访问，内容和身份检查通过 | 可访问，内容和身份检查通过 |

### 决定性复现，先查旧路径再读目标目录

16-tikv 默认配置诊断 RunID `2fa442ef327d6d89de6df5e31a8db4d8`，实例 `081cd7ed304d536fcf216ae5d4d228fb`。下面按控制端的事件完成时间排序。

| 时间 | 角色、序号 | 操作和返回 |
|---|---|---|
| 15:09:57.274023 | 16 #8 | rename(left/tree, right/tree) 成功。此后无写入 |
| 15:10:07.285290–.293727 | 17 #13–15 | 旧目录 stat、旧文件 stat 和 read 均 ENOENT |
| 15:10:07.297646–.309360 | 17 #16–19 | left 为空，再查旧目录和文件，仍全部 ENOENT |
| 15:10:07.313976 | 17 #20 | 枚举 right，只有 tree |
| 15:10:07.318846–.330704 | 17 #21–23 | 旧目录、旧文件 stat 均成功，打开旧路径并读出 4096 字节 |
| 15:10:07.347298 | 17 #29 | 新路径也能读出 4096 字节 |
| 15:10:07.370647–.385688 | 18 #6、#11 | 旧路径 ENOENT，新路径读出 4096 字节 |
| 15:10:08.802193 | 17 #33 | 旧路径再次 ENOENT |

枚举 right 完成后约 4.87 ms 旧目录 stat 成功，约 16.73 ms 旧文件读取成功。上述差值表示两次操作完成时间的间隔，不能用来估计错误可见的完整持续时间。

**客户端日志交叉核对**　17 节点 `access_2808934_2026-12-30.log` 的 173–210 行多次记录 `lookup(1132321074748905141/tree): NotExist`。第 217 行枚举新父目录 1132329870841927351。第 226、256 行分别以旧、新父目录查询 tree，均得到目录 inode 1130676205353685823。第 141、244、293 行分别是预热、旧路径重开和新路径打开，文件 inode 均为 1130685001446708032，fh 分别为 53、92 和 112。18 节点 `access_3885061_2026-12-30.log` 第 78、83、88 行始终对旧名返回 NotExist。

### 缓存失效机制和 TTL 边界

已核对两个产品提交的对应实现。下列路径相对产品仓库 `src/client/vfs/metasystem/mds/`，源码行号取 b563f6b。

1. **旧名称留在读端。** `dentry_cache.h:50–69` 的键是父 inode 与名称，值含子 inode 和刷新秒。预热时 `metasystem.cc:1242–1245` 可能把 `(left, tree) → T` 放入读端缓存。改名成功后 `metasystem.cc:1671–1682` 在移动端删除新旧名称并更新目录迭代器。该函数没有直接清除其他进程的副本。
2. **两个 TTL 在等号处得出相反结论。** `src/utils/time.h:53–57` 用整秒时间。`dentry_cache.cc:46–61` 在 `now <= last_fresh_s + TTL` 时允许命中，`inode_cache.cc:147–150` 则要求 `now < last_refresh_s + TTL`。若均在 15:09:57 缓存，第 10 秒 15:10:07 仍可选中旧名称，而原 inode 属性已过期。17 的预热枚举为 15:09:57.207，旧名错误命中为 15:10:07.320，实际相隔约 10.113 秒。整秒差仍为 10。dentry 有效期可能比配置多出接近一秒，设置为 0 也仍可能在同一秒内命中。
3. **查无此名后未清掉旧映射。** [Lookup 第 539–564 行](https://github.com/dingodb/dingofs/blob/b563f6bea38038bb63e696ecf39e0792b4fb9e16/src/client/vfs/metasystem/mds/metasystem.cc#L539-L564) 先取 dentry 再取 inode。属性过期则按父目录和名称回源。ENOT_FOUND 分支直接返回 NotExist，未删除旧 dentry。枚举到空的 left 也没有对应的逐项清除。
4. **读取新目录刷新了同一个 T。** [DirIterator::Fetch 第 127–146 行](https://github.com/dingodb/dingofs/blob/b563f6bea38038bb63e696ecf39e0792b4fb9e16/src/client/vfs/metasystem/mds/dir_iterator.cc#L127-L146) 将 MDS 返回的每个 inode 写入缓存。`inode_cache.cc:152–156、34–46` 调用 PutIf，并在版本检查前刷新时间。right 只需返回已移动的 T，就能让 T 的属性重新有效。
5. **旧绑定与新属性组合被误用。** 再查 left/tree，旧 dentry 仍指向 T，T 的属性已刷新，Lookup 可以跳过名称回源。后代 item 一直存在于 T 下，可以正常打开。跨过等号后旧 dentry 失效，查询再次得到 ENOENT。该机制能解释先失败、再成功、又失败的完整序列。

本次定位针对旧路径重新可读。原始四次失败中另有两次 left 枚举也返回旧名称。部分热端访问日志里没有相应的二次 FUSE readdir，可能存在内核目录列表复用。该现象需要单独跟踪，无法据此判断 MDS 保留了两份目录项或 rename 事务失效。

## 【复现情况】

默认配置 16 环境 2/2，40 环境 2/2，合计 4/4 次失败，单次用例约 22.9–24.0 秒。16 环境只调整预热端 dentry TTL 后通过 1/1，单独统计。另用临时诊断构建保留默认缓存，仅将 `meta.cross_parent_subtree` 的 publish 静默期从 10 秒调整到 11 秒，预热等待仍为 10 秒。该组通过 1/1，报告中的 `publish/final-boundary.elapsed` 为 11.000665 秒。原用例仍保留 10 秒判据。

**验收边界**　未在所查的对应版本资料中找到跨端 rename 必须在精确 10 秒内收敛的产品承诺。测试工程 [NewCacheBoundary](../internal/cases/observation_contract.go#L118-L123) 对显式 dentry 边界加 1 秒，原用例的 publish 使用通用 10 秒窗口。建议保留顺序回归，另做过期后的最终一致性检查。单纯延长等待会掩盖已经观察到 ENOENT 后的可见性倒退。

## 【现场证据】

2026-12-30 北京时间，以下为控制端记录的操作完成时刻。执行机目录 `output/runs/<RunID>/` 中可直接对照 `report.json`、`<InstanceID>-clientN-events.json` 和步骤日志。下表原始流程中，client1 #8 是 rename，client2 #15–17 是旧路径 stat、stat 和 read，client3 #6 是旧文件 read。追加诊断的事件编号另见 CSV。

| 批次 | RunID | 关键时间和结果 |
|---|---|---|
| 16 默认 | `d45f493ed6b2266ee2956490e9a8e705` | 14:29:14.418 移动，14:29:24.447 热端读 4096 字节，14:29:24.495 冷端 ENOENT。热端 left 仍有 tree |
| 16 热端 dentry TTL 置零 | `a405f33a542495977748fea1fcd921e5` | 14:30:38.141 移动，14:30:48.165 热端 ENOENT，14:30:48.211 冷端 ENOENT |
| 16 恢复默认 | `37d7887d4edbc49e85f940d7b8857609` | 14:32:56.387 移动，14:33:06.419 热端读 4096 字节，14:33:06.464 冷端 ENOENT。热端 left 已为空 |
| 16 默认缓存，11 秒诊断 | `0584dbc3d29d1d1089140d267c989df7` | 14:34:20.854 移动，14:34:31.882 热端 ENOENT，14:34:31.926 冷端 ENOENT |
| 40 独立复测 | `4eb8acad6825ae933a1f0682749c0997` | 12:10:41.360 移动，12:10:51.369 热端读 4096 字节，12:10:51.384 冷端 ENOENT。热端 left 仍有 tree |
| 40 日常 | `f24575027294fac585f4acf4aac50549` | 实例 `b3a9630e616c95c1032138849fe164c9`，热端 left 已为空，旧路径仍可读 |

### 追加诊断与对照结果

下列四次为 16-tikv 的临时诊断构建，单独统计。访问顺序相同。只调整 client2 的临时挂载，关闭 FUSE 缓存指 `fuse_enable_readdir_cache=false`、`fuse_entry_cache_timeout_s=0`、`fuse_attr_cache_timeout_s=0`。四组冷端均查不到旧文件，新路径校验均通过。四份报告均经 Runner 审计，12/12 个挂载已释放。每次检查都重新按路径打开文件，表中 4096 为成功读取的字节数。

| 组别与 RunID | client2 设置 | 枚举前 | 只列 left 后 | 再列 right 后 | 再等 1.4 秒 |
|---|---|---|---|---|---|
| default `2fa442ef327d6d89de6df5e31a8db4d8` | 默认 | ENOENT | ENOENT | **4096** | ENOENT |
| fuse `a7f19be584d982534f6955067fd5997d` | 关闭上述 FUSE 缓存 | ENOENT | ENOENT | **4096** | ENOENT |
| dentry `2eecd3de5a436a82bedaf5c4ca99b341` | 同上，开启耗时跟踪，dentry TTL=0 | ENOENT | ENOENT | ENOENT | ENOENT |
| trace `ed8e974d670f1a669c69baeca9fc09ae` | 同上，恢复默认 dentry TTL | ENOENT | ENOENT | **4096** | ENOENT |

**跟踪日志**　17 节点 `access_2816001_2026-12-30.log`，摘取关键字段。前两列为行号与本地时间，其余为操作和耗时阶段。

```text
491  15:14:14.328  lookup  1132479404423304921/tree  NotExist
503  15:14:14.331  lookup  .../right                 OK  get:1;fetch:279;corr:2;meta:282;vfs:283;
506  15:14:14.332  readdir 1132488200516327131       OK  (0 3)
525  15:14:14.335  lookup  1132479404423304921/tree  OK  get:1;corr:1;meta:3;vfs:4;
548  15:14:14.341  lookup  1130755370190885713/item  OK  get:2;fetch:3286;corr:8;meta:3297;vfs:3301;
599  15:14:14.355  lookup  1132488200516327131/tree  OK  get:2;corr:1;meta:4;vfs:5;
```

第 525 和 599 行的返回目录 inode 均为 1130755370190885713。成功 Lookup 在回源分支记录 `fetch`，第 525 行没有该阶段，证明旧父目录下的 tree 由客户端缓存返回。第 548 行有 `fetch`，说明客户端拿到 T 后，仍可向 MDS 查到其真实子项。两次查询验证的对象不同。失败日志按 `client_session.cc:615–624` 不打印阶段信息，不能按失败行是否带 fetch 判断回源。这里未采集 MDS 端逐请求报文。

### 不同 TTL 下的验证

16-tikv 单独诊断 1 次，RunID `17cf9eefd3d1298543f4b67190e0ce52`。Client2 使用原版 `main-b563f6b`，临时挂载设置 `vfs_meta_dentry_cache_ttl_s=30`、`vfs_meta_inode_attr_ttl_s=5`，FUSE entry、attr 超时均设为 0，关闭 FUSE readdir 缓存。Client1 在 15:46:46.272 将 left/tree 移至 right/tree，之后没有修改目录树。各行是同一次移动后的连续观测。详见 [publish 阶段事件记录](scenario-design/metadata-cross-parent-gap-20261230.csv)。

| 距移动成功 | Client2 枚举 right 前读 left/tree/item | 枚举后再读同一路径 |
|---|---|---|
| 约 10 秒 | ENOENT，枚举 left 后仍为 ENOENT | 读到 4096 字节 |
| 约 17 秒 | ENOENT | 读到 4096 字节 |
| 约 32 秒 | ENOENT | ENOENT |

Client2 访问日志中，15:47:03.333 旧名 lookup 返回 NotExist，03.339 枚举 right，03.344 旧名 lookup 返回 OK，命中 inode 1130781758469952343。15:47:18.388 再枚举 right 后，旧名仍返回 NotExist。已确认诊断资源清理完成。

两项缓存同时预热时，5 秒与 30 秒之间存在 inode 属性过期、旧 dentry 仍有效的窗口。第 10 秒的首次探测落在窗口内部，即使两处有效性判断都用严格小于，判断结果也相同。这是按源码推导，未改动产品比较符。实际窗口取决于各自的最后刷新时间。仅凭 TTL 配置无法断定必现，复现还依赖旧映射残留和同一 inode 的属性被重新刷新。

### 修复与回归验收

1. 读端从 MDS 收到明确的 ENOT_FOUND 时，失效对应的旧 (parent, name) 映射。使用代际或版本校验，避免迟到的响应删除并发重建的新项。不要把超时等临时错误当作名称缺失。
2. 将目录项有效性与 inode 属性新鲜度分开。对父目录版本变化、旧目录枚举晚到和同名重建做保护。可按父目录版本验证缓存或主动失效。统一 TTL 边界和零值语义，单改等号不足以防止其他刷新时序再次触发。
3. 复测默认配置和关闭 FUSE 缓存两组，覆盖先查旧名、先枚举目标、同名重建。旧名一旦返回 ENOENT，重建前后续查询必须保持 ENOENT。重建后只能看到新对象。新树必须保持原身份和内容。保留 10 秒边界观测，另验 TTL 过后终态。

### 复现追加诊断

[诊断补丁](scenario-design/metadata-cross-parent-order-20261230.patch)只改变探测时序。以下命令在临时目录编译，用默认配置复现第一组。补丁把预热安排在整秒开始后约 200 ms，降低观察跨过下一秒的概率。命令中的最后一步会实际占用 16-tikv 独占锁，结果按诊断 RunID 留存，勿并入正式验收统计。

```bash
set -e
tmp=$(mktemp -d)
src=internal/cases/namespace_mutations.go
mkdir -p "$tmp/internal/cases"
cp "$src" "$tmp/$src"
(cd "$tmp" && git apply --no-index "$OLDPWD/docs/scenario-design/metadata-cross-parent-order-20261230.patch")
printf '{"Replace":{"%s":"%s"}}\n' "$PWD/$src" "$tmp/$src" > "$tmp/overlay.json"
go build -buildvcs=false -overlay "$tmp/overlay.json" -o "$tmp/runner" ./cmd/dingofs-test-runner
python3 tools/metadata_atomic_16.py subtree --runner "$tmp/runner"
python3 tools/metadata_atomic_16.py subtree --runner "$tmp/runner" --run
```
