# 16-tikv 元数据并发原子性专项

2026-12-30，北京时间。按 MC-01 至 MC-12 补齐第二优先级并发场景，新增 8 条，复用 4 条。**两轮各通过 11/12，唯一失败是 MC-01 同一文件双端删除。** 独立复测再次失败，未把复测结果覆盖到原轮次。详见[逐轮请求、errno、时间和实例](metadata-atomic-20261230.csv)。

另行执行的两个缺陷用例单独计数，详见 [CREATE 和 REPLACE 条件写失效](../cluster40-16-xattr-20261230.md)（已关联 [YFXM31-45446](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45446)）及[跨父目录移动后热端旧路径可读](../cluster40-16-cross-parent-20261230.md)（暂关联 [YFXM31-45440](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45440)，同根因待确认）。两个缺陷均有 16 和 40 的证据。

## 执行范围

- [namespace-atomic](../../configs/suites/filesystem/namespace.yaml) 是 12 项独立子集。新增 8 项同时进入 namespace-races，纳入 full 和 release，未重复计入全量清单。未添加到 regular、smoke 或故障批次，未修改 Jenkins。正式场景和来源见 [coverage.csv](coverage.csv)。
- 客户端 `main-b563f6b [ci/cd]`，MDS 指标 `main-b563f6b`。16、17、18 指 10.220.32.16、17、18。三台主机使用各自独立的 Runner 托管挂载，访问 TiKV + MinIO 卷 `dingofs-devtest16-minio-bj`，运行种子 1。
- 原序 client1 / client2 为 16 / 17，交换序为 17 / 16，client3 始终为 18。使用 `triple.no-cache.stage-off`。关闭数据缓存及 Stage，元数据缓存仍存在。新增 8 项的缓存边界记录为 dentry 10 秒、inode 10 秒、FUSE entry 和 attr 各 1 秒。
- 两参与端每轮同步发起调用，先检查合法的返回组合，再核对对象身份、清单和内容。新增场景以 8 个独立对象执行，遇到非法组合立即判失败。正常分支由第三端独立核对，再在 11 秒边界核对两参与端。请求区间重叠只说明控制端观察到两个请求同时在途，不能据此推断服务端事务次序。

## 结果和判定

表中次数合并原序和交换序。MC-01 的第三次取证单列。未命中的合法顺序仍需后续覆盖。

| 编号 | Case | 核心验收与观察 | 原序 / 交换 |
|---|---|---|---|
| MC-01 | `meta.unlink_unlink_race` | 只允许一端成功、另一端 ENOENT。两次均首轮双成功 | 失败 / 失败 |
| MC-02 | `meta.rename_rename_race` | 同源改到不同空目标，只有胜出目标保留原对象。两端分别胜 7、9 次 | 通过 / 通过 |
| MC-03 复用 | `meta.rename_unlink_race` | 同源改名与删除只允许一端成功。16 次均删除成功、改名 ENOENT | 通过 / 通过 |
| MC-04 复用 | `meta.mkdir_race` | 同名建目录一端成功、另一端 EEXIST，最终单一目录 | 通过 / 通过 |
| MC-05 | `meta.rmdir_rmdir_race` | 双端删空目录，一端成功、另一端 ENOENT，目录消失 | 通过 / 通过 |
| MC-06 复用 | `meta.rmdir_create_race` | 删除成功时子项创建 ENOENT，创建成功时删除 ENOTEMPTY。两种结果各 1、15 次 | 通过 / 通过 |
| MC-07 复用 | `meta.exclusive_create_race` | 同名独占创建仅一端成功，保留胜出方内容 | 通过 / 通过 |
| MC-08 | `meta.rename_create_race` | 普通 rename 可覆盖先创建的目标。16 次均双成功，最终保留源身份和内容。未命中创建 EEXIST | 通过 / 通过 |
| MC-09 | `meta.unlink_recreate_race` | 原 inode 保持打开。16 次均创建 EEXIST 后路径消失，未命中先删除再创建新 inode | 通过 / 通过 |
| MC-10 | `meta.link_unlink_race` | 原名删除。6 次保留原对象的硬链接，10 次 link 返回 ENOENT 且无别名 | 通过 / 通过 |
| MC-11 | `meta.chmod_access_race` | 16 次竞争读均获得完整原文，未命中竞争读 EACCES。撤权后三端均拒绝读取，恢复权限后原文完整 | 通过 / 通过 |
| MC-12 | `meta.xattr_update_race` | 同一已存在键由两端 REPLACE，三端最终均为同一完整 256 字节值。缺失键的 REPLACE 由单独用例检验 | 通过 / 通过 |

### MC-01 与 MC-03 共用缺陷 YFXM31-45444

同一轮两端已核验同一个单链接文件。两次 `unlinkat` 均返回 0，期间无重建，不存在可以解释这组返回值的串行执行。应用可能重复确认清理、错误归属删除操作。

已确认 MC-01（双端删除）和 [MC-03（改名与删除）](../cluster40-rename-unlink-20261230.md) 属于同一缺陷 [YFXM31-45444](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45444)。MC-01 在 16 环境复现 3/3。MC-03 在 16 环境的 16 轮竞争中均为删除先成功，尚未覆盖改名先成功的顺序。两个场景分别回归，缺陷计数为一项。

| 批次 | RunID | MC-01 inode | 审计 |
|---|---|---|---|
| 原序 14:20:23 | `b7d10e3dca34f550f478408f59c93938` | 1132382647400060354 | 11 通过，1 失败，3/3 释放 |
| 交换 14:24:30 | `054f47890a9ed92224f331132866a391` | 1130781758469952086 | 11 通过，1 失败，3/3 释放 |
| 独立取证 14:31:26 | `106b3a03cc5da5c3ba5888a3e1b0e023` | 1132109968516372100 | 1 失败，3/3 释放 |

前两次在非法组合处退出，未执行终态步骤。增加失败现场取证后，第三次在 14:31:47.744 和 14:31:47.753 收到两次成功，控制端请求重叠约 7.56 ms。第三端随后对 `mc-0` 执行 stat 和 read 均返回 ENOENT，读取 0 字节。证据保存在 `race.legal` 失败信息及第三端事件，未把后续 final 步骤标为通过。

客户端源码 `b563f6b:src/client/vfs/metasystem/mds/metasystem.cc:1287–1307` 显示 `MDSMetaSystem::Unlink` 遇到 `IsNotExist()` 直接返回 OK。该分支能解释双成功。此次未获得与这三个 inode 精确对应的失败 RPC，需补齐 MDS 请求 ID 再确认实际分支。修复验收应区分同一请求的幂等重试与不同客户端的独立删除，并同时覆盖 MC-01、MC-03 的两种胜出顺序。

## 复跑

从项目根目录执行。默认只预演，显式给出 `--run` 才启动托管挂载。脚本从 16-tikv 清单临时补入部署清单中的第三台主机，仅改变本次集成测试的客户端绑定，仍用 `ssh:node16` 独占锁。公共双端清单、常驻挂载、服务和全局参数不变。

```bash
go build -buildvcs=false -o output/metadata-runner ./cmd/dingofs-test-runner
python3 tools/metadata_atomic_16.py atomic --runner output/metadata-runner
python3 tools/metadata_atomic_16.py atomic --runner output/metadata-runner --run
python3 tools/metadata_atomic_16.py atomic --runner output/metadata-runner --swapped --run
python3 tools/metadata_atomic_16.py atomic --runner output/metadata-runner --case meta.unlink_unlink_race --run
python3 tools/metadata_atomic_16.py xattr --runner output/metadata-runner --run
python3 tools/metadata_atomic_16.py subtree --runner output/metadata-runner --run
python3 tools/metadata_atomic_16.py subtree --runner output/metadata-runner --dentry-zero --run
```

每条实测命令单独执行。用 `output/metadata-runner audit --report output/runs/<RunID>/report.json` 复核，失败用例返回非零。挂载回收看 `cleanup_confirmed`。逐轮 CSV 的序号对应同目录的 `<InstanceID>-clientN-events.json`。原序和交换序使用不同构建，已逐项核对，12 项定义摘要、执行契约摘要和工作负载种子均相同。
