# 16-tikv 一致性判定实测

2026-12-28，node16 和 node17 的已有挂载完成双端回归。**45 项通过，7 项失败，未跳过。** 五项失败出现在关闭后首次打开，两项出现在持有文件句柄的场景。三项原有改名失败都在新边界通过。没有修改 DingoFS 源码或常驻挂载参数。

## 复测范围

| 环境和选测范围 | 通过数 / 执行数 | 结果说明 |
| --- | --- | --- |
| 已有挂载，跨机双端 | [45/52](../output/runs/54ba373e5303a2bf00e18614a430cd22/report.html) | 首轮 52 项，保留原结果 |
| 已有挂载，跨机复测 | [9/16](../output/runs/6f6d302b2667bf5e387c393a68196d3f/report.html) | 重跑首轮失败项及运行期间更新描述的用例，失败集合与首轮一致 |
| 同机开发环境，两个独立客户端 | [4/10](../output/runs/61539b4657c3faab88501b93dac3906e/report.html) | append、chunk、extend、overwrite、shrink、meta.rename_overwrite_atomicity |

所有已列报告均按执行时的用例定义审计并确认资源释放。[逐项结果和采样时间](validation-16-tikv-consistency-contracts-20261228.csv) 中的时间是从操作完成到检查发起的秒数，按阶段保留样本，不包含读完全部文件的耗时。路线、版本和配置不同的轮次单独统计。表中的链接指向本次运行保留的本地报告。

## 读端缓存过期

临时挂载使用 `dual.no-cache.stage-off`。仅在读端设置 Inode 和 Dentry 的 TTL，同时将 FUSE 属性、目录项超时设为 0，并关闭 readdir 缓存。每轮跑 `metadata.ctime_cross_client` 和 `meta.rename_visibility`。两轮 Inode 观察分别对应基线和 chmod。

| TTL 秒数 | Inode 实测秒数 | Dentry 改名 / 删除后实测秒数 | 原始双用例 | 修正后单独复测改名和删除 |
| --- | --- | --- | --- | --- |
| 0 | 0.000001/0.000192 | 1.000730 / 1.000670 | [2/2](../output/runs/366395df70102ce4636996ab38a4fe24/report.html) | [1/1](../output/runs/cbc25d43194373b6c717760dde99fe5c/report.html) |
| 5 | 5.000013/5.000710 | 6.000784 / 6.000966 | [2/2](../output/runs/270355964e3b9c56b014e44501bc1218/report.html) | [1/1](../output/runs/5b19b2b1239704907e8daf48246a61c7/report.html) |
| 10 | 10.000543/10.000978 | 11.000007 / 11.000440 | [2/2](../output/runs/b34c4ced1af69fa14670ded4a2c52939/report.html) | [1/1](../output/runs/5ba75a5611bd1e8883feea01e87f6aa0/report.html) |
| 30 | 30.000893/30.000897 | 31.000891 / 31.000880 | [1/2](../output/runs/88502d1ccfbdfd4749b577eef72279bb/report.html) | [1/1](../output/runs/44441e88ac0b4e42cae8754e0cd2f750/report.html) |

TTL 为 30 秒的首次对照中，改名后等待 31 秒通过，读端在校验中查询了新路径。删除后仅等待 10 秒便判断路径仍存在，早于目录项缓存过期时间。修正后从删除成功时重新计时，等待读端 Dentry TTL 加 1 秒。表中保留原失败结果。

默认挂载的 `meta.remote_metadata_matrix` 在创建、覆盖、截断和改名后分别等待 10.000425、10.000738、10.000605 和 11.000185 秒。前三步按 Inode TTL 检查，改名按 Dentry TTL 加 1 秒检查。

| 原改名用例 | 首次发起检查的秒数 |
| --- | --- |
| `meta.batch_namespace_visibility` | 11.000960 |
| `meta.directory_tree_rename_visibility` | 11.000783 |
| `meta.rename_recreate_old_visibility` | 11.000963 |

托管客户端优先采用 PID 和启动标识匹配的生效参数。5 秒组两项重新执行，结果为 [2/2](../output/runs/a08402e7e7d630b8b4e2086c40a29975/report.html)。同机三客户端的 `data.chunk_cache_matrix` 首次结果为 [1/1](../output/runs/446754b7366e1fdd56282f92cc9ab076/report.html)，改用启动记录后复测为 [1/1](../output/runs/af7265cd641b437bb1c4ebb8940a62be/report.html)。热、冷读端启动时的 Chunk 新鲜期均为 10 秒，本次没有动态修改。末次截断后热端在 11.000139 秒、冷端在 11.650535 秒发起读取。两端顺序执行，共用同一个截断完成时间。结果证明端到端读回是否正确，不能单凭内容推断内部缓存命中。

## 并发原子性

`meta.rename_overwrite_atomicity` 执行 200 次覆盖，记录 376 次并发读取。逐一比对 SHA-256，每次都返回完整的合法版本，最后一次覆盖完成后立即读到第 200 版。

同机开发自测中，467 个并发样本均为合法版本，覆盖结束后首次读到第 197 版，因此 `final-visible` 失败。[同机双挂载对照](../output/runs/1601328d18741213588e5e73ff8d505c/report.html) 使用相同的 200 次写入。默认配置下 449 个并发样本均完整，最终读到第 196 版。仅将读端 `fuse_entry_cache_timeout_s` 从 1 改为 0 后，465 个并发样本均完整，最终读到第 200 版。两组都没有发现内容撕裂。差异指向路径重新查找时的可见性，单次对照不足以确定唯一原因。

## 关闭后首次打开和句柄对照

临时挂载均为 `dual.no-cache.stage-on`，写端不变。读端按下表调整。FUSE 元数据关闭表示属性和目录项超时为 0，同时关闭 readdir 缓存。

| 读端设置 | CTO 通过数 / 执行数 | 未通过的 CTO 操作 |
| --- | --- | --- |
| 默认 | [1/7](../output/runs/34fad8096445d213a575415e996b928c/report.html) | append、chunk、extend、overwrite、shrink、overwrite_reopen |
| 仅关闭页缓存保留 | [4/7](../output/runs/4e14f2be7d0b5103e8121320511bdb64/report.html) | append、extend、shrink |
| 仅将 Inode TTL 设为 0 | [2/7](../output/runs/db248f837ee666828ebc322019750d8b/report.html) | append、chunk、extend、overwrite、shrink |
| 关闭页缓存保留，Inode TTL 为 0 | [5/7](../output/runs/00f5821842cd00119568a022161a30d5/report.html) | append、extend |
| 关闭页缓存保留，Inode TTL 为 0，关闭 FUSE 元数据缓存 | [7/7](../output/runs/b9a1cc73d77f5fe0b85eff73cd8584ca/report.html) | 无 |

跨机首轮以下五项在 V1 预热后发布 V2。首次读取的摘要均与 V1 相同。每个版本只有一次验收机会，V2 失败后不再发布 V3。

| 操作 | V2 期望字节数 | 首次实际字节数 | 首次读取发起时间（毫秒） |
| --- | --- | --- | --- |
| append | 98304 | 65536 | 3.442 |
| chunk | 67174400 | 67174400 | 3.867 |
| extend | 1048576 | 262144 | 3.050 |
| overwrite | 1048576 | 1048576 | 3.194 |
| shrink | 262144 | 1048576 | 3.104 |

保留旧句柄的对照另跑三项，分别是截断后读原句柄、读取旧句柄再重开、直接关闭旧句柄再重开。只关闭页缓存保留时 [2/3](../output/runs/3d38f72f7767c1b171687a44292eba3e/report.html) 通过，截断后原句柄仍读到 8 字节，fstat 也返回 8，预期都是 3。再将 Inode TTL 设为 0 并关闭 FUSE 元数据缓存时 [3/3](../output/runs/fa96dda4d1de3136e87b11e33d80300c/report.html) 通过。该对照同时改变了多个参数，不能单独确定截断异常由哪项引起。重开用例按新句柄读到的版本判定，旧句柄读到的版本仅作诊断。

## 绕过 Go 测试框架的独立复现

在 node16 上使用同一卷的两个常驻挂载，直接通过 Python 文件接口调用 open、read、write、ftruncate、pwrite 和 pread。每项执行两轮。读端在写端关闭文件后立即检查，没有额外的路径查询、等待或重试。读端采样后，写端读回并核对新内容。

- 追加、扩展、缩短、覆盖和跨 Chunk 写入共 10 次。读端先预热 V1，写端更新至 V2，读端重新打开后 10 次均读到 V1。
- 写端将文件从 8 字节截断至 3 字节。两轮中，读端原句柄都返回完整的 `abcdefgh`，fstat 仍报告 8 字节。
- 覆盖后先读取旧句柄，再关闭并重新打开文件。两轮重开均返回 V1。

[原生操作记录](../output/consistency-lcKyl8/native.log) 显示两轮均已清理测试目录。独立复现说明这七种旧值现象在框架外也存在。结合读端缓存对照，排查方向是客户端缓存可见性。是否属于产品缺陷仍取决于该挂载配置承诺的一致性语义。保留严格判定的失败结果。

## 验证范围与限制

修正删除计时和优化启动参数来源后做了定向复测，未再次执行整套 52 项。关闭缓存的结果仅用于定位，未计入常驻挂载通过数。CTO 和句柄对照均包含 `data.overwrite_reopen_visibility`，两组通过数不能直接相加。

Go 测试分批通过。一次并行执行中 `TestNormalOwnerTransferToSecondMountPreservesNewVersion` 写入 `.owner` 超时，随后该用例和相关用例分别连续复跑 20 次通过。改名操作计时专项、Go vet、报告页面 JavaScript 语法和回归质量检查通过。

## 判定依据

本机 DingoFS 源码中的 `src/client/vfs/metasystem/mds/inode_cache.cc` 以严格大于当前秒判断 Inode 新鲜度。`dentry_cache.cc` 与 `chunk.cc` 在等于过期秒时仍可使用缓存。`metasystem.cc` 的 `MDSMetaSystem::Open` 在已有 inode 且非 O_TRUNC 的分支中会提交异步 Open，并根据本地 mtime 与内核记录决定是否关闭页缓存保留。该路径可解释为什么需要区分数据缓存、内核页缓存与属性有效期。未确认线上二进制和本机源码逐行对应，不能据此确定具体缺陷提交。
