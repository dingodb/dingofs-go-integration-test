# 40 集群批量目录集合一致性验收（2026-10-10）

新增 `meta.batch_namespace_visibility` 已实现并完成本地验证。40 集群关闭读端元数据缓存组两次 PASS；默认组在批量变更后旧路径检查 FAIL，未进入用例清理阶段。本轮不是所有 Profile 通过。

## 用例与环境

[用例 YAML](../internal/cases/definitions/metadata/batch_namespace_visibility.yaml)描述三个阶段：创建 32 个各含不同 4 KiB 数据的 original 文件；将前 16 个改名为 new、删除后 16 个；删除剩余 16 个文件。reader 核对精确目录集合（含重复、遗漏、多余项）、所有旧路径消失，并逐文件核对属性、长度与完整内容。共 24 项聚合检查、最低内容校验量 196,608 字节（192 KiB）。报告增加可选 `path_mismatches` 字段，保留具体不一致路径。

采用[专用配置](../configs/.legacy/40-batch-namespace.yaml)，主机 `10.220.32.40`，用户 `dingofs`，文件系统 `dingofs-main-auto`，MDS `10.220.32.42:26900`。两个独立 Managed main 客户端，10 秒 bounded-convergence 契约，配置版本 `40-batch-namespace-v1`。远端验收目录 `/home/dingofs/dingofs-test/batch-namespace-6ef14efd/`。程序 SHA-256 `6ef14efd05904859bb9dadcf14080cb22e3ddec74b556556134a2c67539f7886`，本地与远端一致，两个组预检均 READY。

## 结果

| 组 | 创建基线 | 批量变更 | 清理 | 结果 |
| --- | ---: | ---: | ---: | --- |
| 默认元数据缓存 | 355.535 ms | 10.007741 s，24 个旧路径仍存在 | 用例阶段未执行；资源回收成功 | FAIL |
| 关闭读端元数据缓存 | 431.353 ms | 256.396 ms | 166.776 ms | PASS |
| 关闭读端元数据缓存重复 | 574.670 ms | 366.390 ms | 234.650 ms | PASS |

默认组批量变更观察 38 次，最后目录清单已精确包含 16 个 new 文件，逐文件属性、长度与完整内容检查通过，但 24 个 original 路径的 stat 仍返回存在：original-00 至 original-22，以及 original-31。失败检查为 `mutate/converged`、`mutate/paths`。本组执行 20 项检查、校验 192 KiB，不能推断未执行的用例清理阶段表现。按用户要求，仅保留证据，不排查缓存问题、不放宽窗口。

关闭读端元数据缓存组两次均首次观察正确，通过全部 24 项检查和 192 KiB 内容校验。批量变更后所有 32 个旧路径不存在，精确目录集合为 16 个新名；清理后 48 个曾使用的路径均不存在，目录为空。

首轮 RunID `6dafb7543af9a6c9c7819689f20fc1a3`：[完整报告](40-batch-namespace-report.json)。重复 RunID `c55ceae15282bc0a36c2f8a85a936de7`：[完整报告](40-batch-namespace-repeat-report.json)。远端原件位于 `/home/dingofs/dingofs-test/results/<RunID>/report.json`。

## 参数、资源与验证边界

[实际启动参数与资源证据](40-batch-namespace-evidence.json)来自本次客户端观察及资源日志。默认读端及所有写端为 FUSE attr/entry TTL `1/1`、readdir=true、VFS dentry/inode TTL `10/10`；通过组读端为 FUSE `0/0/false`、VFS `0/0`。数据缓存配置均为 disk、enable_cache=false、enable_stage=false、cache_group 为空、vfs_data_writeback=false。参数仅代表启动观测，不证明缓存命中。

三个组均 Closed，PrepareCount/CloseCount 各为 1，无基础设施执行或清理错误；默认组的断言失败完整保留。六个测试客户端 PID（688875、689251、689851、690234、691051、691659）均已不存在，系统挂载表没有三个 Session 的残留。

本地无缓存全量单测、全量 Race、Vet、构建、13 个 YAML 定义校验、生成文档检查均通过。故障回归覆盖重复/遗漏/旧目录项、已删除路径的陈旧 stat、错误大小、同长度文件内容串读，以及延迟收敛与首次观察拒绝。两个独立 helper 进程的执行链路通过。

本例只观察顺序批量变更结束后的稳定状态，同轮路径检查不是原子快照；不覆盖并发扫描、目录分页、目录树、故障恢复或完整 close-to-open 实机验收。参考项目采用 128 个初始文件与 300 轮并发混合变更，本例为 32 个文件的一轮顺序变更，不宣称与参考场景等价。
