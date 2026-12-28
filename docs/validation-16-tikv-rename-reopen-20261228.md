# 16-tikv 改名与覆盖写失败排查

2026-12-28，在[双端回归首轮](validation-16-tikv-dual-regression-20261228.md)结束后复测。**4 项失败指向两类客户端可见性问题。** 不经过 Go Runner，在同机两个独立挂载上用 Python 调用文件系统接口，两轮均复现。验收仍按发布满 10 秒后第一轮的实际结果判定。临时读端调整两项缓存参数后，[完整回归对照](#完整回归对照)通过 52/52，原配置仍有失败。

## 修复范围

- 三个改名用例收到最终状态不匹配错误时直接返回，导致运行报告显示失败，但检查明细里只有通过项。现在对同一轮已采集的数据完成分项检查，保留原始一致性错误。最终一致性下的 `*/converged` 记录该轮是否符合预期，实际耗时保留在 `observations`。传输错误仍立即返回。
- 旧句柄和重开句柄的诊断原来只有版本、长度和摘要。现在还记录覆盖写完成时间、读取旧句柄及发起重开的相对时间、两次读完的相对时间。旧句柄的版本仅用于诊断，新句柄必须完整读到 V2。
- [改名负例](../internal/cases/rename_boundary_test.go)验证目录清单正确但旧名仍可查询时的错误类型、失败项及观察次数。[句柄时序测试](../internal/cases/direct_final_consistency_test.go)验证两个观察区间相对同一次发布有序。没有延长窗口、重读至成功、跳过旧句柄读取或更改产品和常驻挂载。

## 原配置复测

使用新版 Runner（SHA-256 `59329d2ad89f0dd57edcc340372c1c3105d551e6d040b1b86e2e50e502f5a59b`）。[跨机已有挂载](../output/runs/76608f90efc09f2eef4e7d63934acecc/report.html)通过 0/4，[同机开发自测](../output/runs/06ca50165ff350cd05ea9040e2244826/report.html)通过 2/4。两组仍使用首轮各自的客户端构建。以下为原配置的一次复测，改名结果有时序波动。

| 用例 | 跨机已有挂载的实际结果 | 同机开发自测 | 跨机失败的具体检查 |
|---|---|---|---|
| `meta.batch_namespace_visibility` | 16 个已改名的旧路径仍存在，另 16 个已删除路径均消失 | 通过 | `mutate/paths` |
| `meta.directory_tree_rename_visibility` | 旧树 stat、打开、列目录共 12 项差异 | 通过 | `rename/old-absent`、`rename/old-open`、`rename/old-directories` |
| `meta.rename_recreate_old_visibility` | 旧名尚未重建，已能同时查到新旧名 | 失败 | `rename/old/absent` |
| `data.write_during_read_consistency` | 发布后 10.333 秒发起重开，读到完整 4 MiB V1 | 失败 | `reopen-content` |

## 独立复现及归因

在环境锁内使用 node16 的两个常驻挂载（ID 2076、1818）。每轮单独创建临时目录，只从写端清理本轮新建的内容。下列两组实验各重复两轮，使用原生文件操作，不依赖框架的缓存、检查器或远程文件句柄。

**改名**　写端建立普通文件、子树和 32 个小文件。读端按下表访问基线。随后写端改名单文件和目录树，批量改名前 16 个小文件，删除其余 16 个。各组用独立路径，按最后一次变更完成时间等待。各组读端最后列目录均无旧名。

| 改名前的读端操作 | 变更后首次采样 | 旧文件和旧树下的子文件 | 批量改名后新旧名指向同一 inode |
|---|---:|---|---:|
| 只查属性和读文件 | 10 秒 | 均消失 | 0/16 |
| 查属性、读文件、列目录 | 10 秒 | 均可查 | 16/16 |
| 只列目录 | 10 秒 | 均可查 | 16/16 |
| 无访问 | 10 秒 | 均消失 | 0/16 |
| 查属性、读文件、列目录 | 12 秒，独立诊断 | 均消失 | 0/16 |

[原生观察记录](../output/diag16-at2wVP/names.log)与首轮只将读端 `vfs_meta_dentry_cache_ttl_s` 改为 0 后三个改名用例均通过的结果吻合。12 秒组只用于定位。基线列目录是正常业务操作，删除它会漏掉这个场景。

本机 DingoFS 源码 `4fb25d693` 提供了可供产品排查的线索。`MDSMetaSystem::ReadDir` 会将小文件目录项放入缓存，`DentryCache::Get` 使用整数秒并允许 `now <= last_fresh_s + ttl_s`。TTL 为 10 时整秒边界仍可能命中，符合时序波动。尚未核实运行二进制与该源码逐行对应，不能据此锁定具体提交。

**覆盖写**　写端对同一文件截断、写入、fsync 并关闭。读端保留已读取 64 KiB 的旧句柄。覆盖完成满 10 秒后，直接关闭重开读到 V2，先读取旧句柄再关闭重开读到 V1。省去重开前的 lstat 仍读到 V1。两轮写端均读回完整 V2。见[原生读取摘要](../output/diag16-at2wVP/native.log)。

在 node16 和 node17 启动临时客户端，固定 `dual.no-cache.stage-off`。两组写端不变，仅切换读端 `fuse_enable_keep_cache`。从运行进程核对参数和二进制，均与常驻客户端构建一致。两次旧句柄诊断均为 V1。

| 读端保留页缓存 | 直接关闭重开 | 先读旧句柄再关闭重开 | 运行报告 |
|---|---|---|---|
| 开启 | V2，通过 | V1，失败 | [1/2](../output/runs/fa15300b576cf2b6ccdd01d5907b3f40/report.html) |
| 关闭 | V2，通过 | V2，通过 | [2/2](../output/runs/e88363d7d269d7136f8003e48e715377/report.html) |

这一结果指向旧句柄读取后重开时的页缓存失效路径。底层数据缓存关闭时，FUSE 仍可保留内核页缓存。产品修复后应在默认配置重跑两种操作顺序和三个包含基线列目录的改名场景。

## 完整回归对照

2026-12-28 12:37 至 13:07（北京时间），[受控双客户端完整回归](../output/runs/96b6009d53dd69635140a89b80cec30b/report.html)通过 **52/52**，631 个必查项全部通过。与跨机已有挂载首轮逐项核对，52 个用例的 ID、顺序、定义与契约摘要相同。覆盖写后，旧句柄读到 V1，10.330 秒开始重开并读到 V2。

本轮在 node16、node17 上新建临时挂载，使用原测试卷，只有 node17 读端设置下面两项。已在线核对[写端](../output/diag16-at2wVP/combined-client1.txt)和[读端](../output/diag16-at2wVP/combined-client2.txt)参数。这个结果只适用于该对照配置，默认配置仍有失败。

```yaml
# 临时环境文件的 environment.integration.client 下
overrides:
  node17:
    conf: {fuse_enable_keep_cache: false, vfs_meta_dentry_cache_ttl_s: 0}
```

[五轮审计记录](../output/diag16-at2wVP/audited.log)均确认资源已清理。常驻挂载 ID 2076、1818、5096 未变，跨机原挂载 52 项预检通过。13:07 确认环境空闲。当前控制机的 `./devtest` 已使用本次实测的 Runner。

## 复验命令

按原配置验证时，运行以下命令。两条命令分别复测已有挂载和开发自测，只选取首轮失败的 4 个用例。受控对照使用独立的[临时套件](../output/diag16-at2wVP/control.yaml)，不更改仓库默认值。

```bash
cases=(--case meta.batch_namespace_visibility --case meta.directory_tree_rename_visibility
       --case meta.rename_recreate_old_visibility --case data.write_during_read_consistency)
./devtest run --target 16-tikv --attached --suite regression "${cases[@]}"
./devtest run --target 16-tikv --dev --suite regression "${cases[@]}" \
  --client-binary "$HOME/.local/share/dingofs-test/builds/cluster16/6e865e1102a93f25/dingo-client"
```

本地源码验证使用 `go test -timeout 45m . ./cmd/... ./configs/... ./internal/... ./tests/... ./tools/...`，32 个含测试的包通过，以上范围的 `go vet` 通过。根目录直接使用 `./...` 时，Go 还会编译 `output/fault` 中不完整的历史代码片段，导致构建失败。历史产物未改动。
