# 16-tikv 严格 CTO 基线与缓存对照

2026-12-28 在 `16-tikv` 使用客户端 `main-b563f6b [ci/cd]` 实测。**无缓存基线 9/9，严格 CTO 矩阵 22/28，独立缓存过期专项 3/3。** 跨客户端启用本地读缓存后，6 项未满足首次打开立即可见的断言。无缓存首轮的两个句柄对照均通过。

## 实测范围

单客户端使用 node16 上同一个 DingoFS 挂载的两个进程。跨客户端使用 node16 写端和 node17 读端，两个客户端独立挂载同一个文件系统。每组都复用相同的 7 项操作，写端关闭成功后读端首次打开，不等待 TTL，不提前在读端查询属性，不重试。关闭旧句柄再重开的用例先关闭原有读句柄。

| 场景 | 直接 I/O，8 项参数生效 | 本地读缓存，默认 FUSE 与 VFS 参数 |
| --- | ---: | ---: |
| 同客户端 | 7/7 | 7/7 |
| 跨客户端 | 7/7 | 1/7 |

### 轮次与原始记录

| 轮次 | 通过数 / 执行数 | 执行范围 |
| --- | ---: | --- |
| [baseline](../output/runs/c83d0bd68b2ed5fbbf3917755b325310/report.html) | 9/9 | 双端直接 I/O，7 个 CTO 和 2 个句柄用例 |
| [matrix](../output/runs/a0df0e3e2f1131d75371b12a2086a182/report.html) | 22/28 | 首次完成全部四组 |
| [expiry](../output/runs/93fc8fe96b3c69ca4f2d91d556f077c6/report.html) | 3/3 | 同机器的独立挂载，按启动参数验证三种缓存的过期边界 |
| [repeat](../output/runs/1455f7a070adfeaee0f2dd53699bce80/report.html) | 1/7 | 单独复跑跨客户端缓存组 |
| [final](../output/runs/0fdd2972c61d644d04b02dcaec42dc9d/report.html) | 22/28 | 最终构建复跑全部四组 |

各轮按不同目的独立计数。首轮基线中额外两项为 `data.truncate_open_fd_visibility` 和 `data.write_during_read_consistency`。矩阵中的 `data.overwrite_reopen_visibility` 按关闭旧句柄后新打开的内容判定，归入 CTO。[逐项记录](validation-16-tikv-cto-20261228.csv) 保留每次执行的场景、判定契约、检查发起时间和失败检查。HTML 链接指向工作区保留的原始报告。

## 核验实际配置

对每轮 CTO 客户端逐一核对进程 PID、启动记录与运行时 `/flags`。读写双方使用相同配置。两类配置均保留 stage 开关，关闭写回，不接入远程缓存组。

| 参数 | 直接 I/O 基线 | 默认缓存对照 |
| --- | ---: | ---: |
| `fuse_enable_direct_io` | true | false |
| `fuse_enable_keep_cache` | false | true |
| `fuse_attr_cache_timeout_s` | 0 | 1 |
| `fuse_entry_cache_timeout_s` | 0 | 1 |
| `vfs_meta_inode_attr_ttl_s` | 0 | 10 |
| `vfs_meta_dentry_cache_ttl_s` | 0 | 10 |
| `vfs_meta_chunk_fresh_time_s` | 0 | 10 |
| `vfs_meta_warmup_small_file_enable` | false | true |
| `enable_cache` / `cache_store` | false / none | true / disk |

Chunk 新鲜期在临时客户端启动时设置，未动态修改。TTL 为 0 表示参数值已生效，单凭本次读回结果无法证明客户端内部完全没有缓存命中。

## 6 项失败的证据

以下现象只出现在跨机带缓存组。简单创建、fsync 后关闭再打开的 `data.close_to_open_visibility` 通过。其余场景均涉及读端先读过 V1，写端更新同一路径后再读。

| 用例 | V2 预期字节数 | 首次读回字节数 | 读回内容 |
| --- | ---: | ---: | --- |
| `data.close_to_open_overwrite_visibility` | 1048576 | 1048576 | V1 |
| `data.close_to_open_shrink_visibility` | 262144 | 1048576 | V1 |
| `data.close_to_open_extend_visibility` | 1048576 | 262144 | V1 |
| `data.close_to_open_append_visibility` | 98304 | 65536 | V1 |
| `data.close_to_open_chunk_visibility` | 67174400 | 67174400 | V1 |
| `data.overwrite_reopen_visibility` | 4194304 | 4194304 | V1 和 V2 混合 |

前五项的 V2 读回摘要与预热时的 V1 一致。第六项长度正确，首字节读到旧值 `0x35`，预期为 `0xca`。将前 128 KiB 的旧数据与剩余新数据组成 4 MiB 后计算 SHA-256，结果与新句柄的读回摘要 `b0b9e0631639c9746a5f26bae328634517547b5c47500b14100ceb1bd68246fe` 一致。

这组对照将排查范围缩小到跨客户端带缓存、已预热路径的更新可见性。多项参数同时变化，无法确定单一缓存层或参数为根因。同客户端与跨客户端同时存在机器放置差异。是否认定产品缺陷还需核对对应配置的产品保证。严格失败记录保留，未调整既有回归准入范围。

后续[两轮缓存过期对照](validation-16-tikv-cto-expiry-20261228.md)中，前五项首次打开仍读到完整 V1。原文件重读和独立文件延迟首读共 20 次，均在 11 秒采样时读到完整 V2。

## 缓存过期专项

| 缓存 | 启动值 | 判定边界 | 发起检查的实测时间 |
| --- | ---: | ---: | --- |
| Inode | 10 s | 10 s | 基线 10.00063 s，chmod 后 10.00007 s |
| Dentry | 10 s | 11 s | 改名后 11.00008 s，删除后重新计时 11.00019 s |
| Chunk | 10 s | 11 s | 末次截断后热端 11.00056 s，冷端 11.69230 s |

Chunk 双读端共用操作完成时间，先后执行检查。过期专项仅验证到达边界后的内容及元数据，不据此推断首次打开结果。

## 框架修复与复现入口

首次尝试同挂载时，执行器在写入 FD 未关闭时拒绝了属性查询，首个用例报执行错误，其余被阻断。核对进程、挂载和端口已释放后恢复环境，按运行 ID、实例 ID、文件所有者及摘要核实并清除了该次临时文件。这次未完成的探测未计入 28 项。

修复后，fsync 基线在写端同步成功后、关闭前通过文件描述符读取属性。单挂载覆盖、追加、伸缩和跨块操作均先读再查询属性。已核对事件顺序，关闭到重新打开之间无路径属性查询。初轮报告沿用原有跨端用例名称，单挂载以 `same-mount-cto` 和实际客户端数识别。最终构建为单挂载报告单独标明同客户端。

见[运行命令和配置说明](environment-yaml-configuration.md#严格-cto-基线和缓存对照)、[CTO 配置矩阵](../configs/suites/consistency/cto-matrix.yaml)和[缓存过期专项](../configs/suites/consistency/cache-expiry.yaml)。
