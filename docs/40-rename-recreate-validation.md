# 40 集群改名后旧路径重建验收（2026-10-10）

新增用例 `meta.rename_recreate_old_visibility` 已实现并完成本地验证。40 集群关闭读端元数据缓存组两次 PASS；默认组在改名后旧路径可见性检查 FAIL，未进入重建阶段。不能将本轮结论表述为所有 Profile 通过。

## 用例与环境

[用例 YAML](../internal/cases/definitions/metadata/rename_recreate_old_visibility.yaml)描述四阶段：old=v1 基线、rename old→new、old=v2 重建、两路径清理。v1 为 64 KiB，v2 为 96 KiB，内容由 seed 确定。在重建阶段同一轮顺序检查 old=v2、new=v1 的属性、长度、完整内容和目录清单，不是并发原子快照。40 项检查、最低完整内容校验量 288 KiB。

使用 [专用配置](../configs/.legacy/40-rename-recreate.yaml)，主机 `10.220.32.40`，用户 `dingofs`，文件系统 `dingofs-main-auto`，MDS `10.220.32.42:26900`。两个独立 Managed main 客户端，10 秒 `bounded-convergence` 契约，不借用远程缓存组。配置版本 `40-rename-recreate-v1`。程序 SHA-256 为 `ec532113f86caa45ab7a10cbdcb965dd8fd431153a9624a9bb8dd1f5dd887722`，本地/远端一致。远端验收目录 `/home/dingofs/dingofs-test/rename-recreate-ec532113/`，两个组预检均 READY。

## 结果

| 组 | 基线 | 改名 | 重建 | 清理 | 结果 |
| --- | ---: | ---: | ---: | ---: | --- |
| 默认元数据缓存 | 29.534 ms | 10.014607 s，旧名仍存在 | 未执行 | 用例阶段未执行；资源回收成功 | FAIL |
| 关闭读端元数据缓存 | 36.700 ms | 20.041 ms | 42.749 ms | 9.946 ms | PASS |
| 关闭读端元数据缓存重复 | 35.199 ms | 21.752 ms | 41.546 ms | 19.348 ms | PASS |

默认组通过基线后，改名阶段共观察 89 次，最后目录清单仅含 new、新路径内容正确，但旧名 stat 仍返回存在。失败检查为 `rename/converged` 和 `rename/old/absent`。本组只有 20 项检查被执行，累计校验 128 KiB；不能推断它的重建阶段表现。按照用户要求，本次只记录结果，未继续追查缓存失效原因，也未放宽窗口。

关闭读端元数据缓存组两次均通过全部 40 项检查，累计校验 294,912 字节。四阶段均首次观察正确：重建阶段 new 仍是原 65,536 字节 v1，old 为新 98,304 字节 v2，完整摘要与预期匹配；清理后两个路径不存在、目录清单为空。

首次 RunID `e130493f0d9701e98c8476cd346ed18d`：[完整报告](40-rename-recreate-report.json)。重复 RunID `f1ce89609a7e63c81c1a2c7333e9bb94`：[报告](40-rename-recreate-repeat-report.json)。远端原件位于 `/home/dingofs/dingofs-test/results/<RunID>/report.json`。

## 参数、验证与资源

[实际启动参数及资源证据](40-rename-recreate-evidence.json)来自本次 writer/reader 的启动观察和资源日志。默认读端与所有写端均为 FUSE attr/entry TTL `1/1`、readdir=true、VFS dentry/inode TTL `10/10`；通过组读端为 FUSE `0/0/false`、VFS `0/0`。数据缓存均为 disk、enable_cache=false、enable_stage=false、cache_group 为空、vfs_data_writeback=false。实际参数仅代表启动日志观测。

三个组均 Closed，PrepareCount/CloseCount 各为 1，报告没有基础设施执行或清理错误；默认组的用例断言失败保留在 CaseResult 中。六个测试客户端 PID（681146、681550、682166、682579、683513、683929）均已不存在，系统挂载表无三个 Session 残留。失败组也完成了资源回收。

本地全量单测、Race、Vet、构建、12 个 YAML 定义校验和生成文档检查均通过。测试覆盖正常流程、old 陈旧内容、new 串读 v2、陈旧目录清单、延迟收敛与首次观察失败、已有目标保护。两个独立 helper 进程的完整链路通过。

本轮验证的是特定 Profile 下的限时收敛，未完整验收 close-to-open；不证明缓存实际命中、不验证 inode 身份或持有文件描述符，也不覆盖并发 rename/create、目录树或故障恢复。参考项目的场景是单客户端 6/4 MiB，本用例双客户端 64/96 KiB，二者不等价。
