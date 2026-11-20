# 40 集群目录树改名与子路径可见性验收（2026-10-10）

新增 `meta.directory_tree_rename_visibility` 已实现并完成本地验证及独立代码审查。40 集群关闭读端元数据缓存组两次 PASS；默认组在目录改名后的旧路径消失检查 FAIL，未执行用例清理阶段。本轮不能表述为所有 Profile 通过。

## 设计、实现与环境

[用例 YAML](../internal/cases/definitions/metadata/directory_tree_rename_visibility.yaml)直观展示三个阶段：创建并预热 old-tree（root.bin 4 KiB、left/data.bin 8 KiB、right/data.bin 12 KiB）；改名为 new-tree；删除文件并由深到浅删除空目录。reader 核对六个新路径属性、三个文件长度及完整内容、四个精确目录清单，以及旧 stat/open/readdir 返回 ENOENT；最终检查十二个新旧路径消失。共 31 项检查、最低完整内容校验量 49,152 字节（48 KiB）。

本次扩展了安全子路径与目录操作：逐分量 no-follow 描述符解析，writer 目录/文件所有权和身份检查，renameat2 no-replace，改名后迁移所有后代索引，文件优先/目录深度逆序清理。无 RemoveAll；外来对象不递归删除，身份不确定时保留现场。原单层文件场景保留，helper 协议升为 8/r6，混合旧版本拒绝握手。报告新增可选 `directory_entries` 保存实际清单，空目录为 []，不存在的目录不冒充空清单。

使用[专用配置](../configs/.legacy/40-directory-tree-rename.yaml)，主机 `10.220.32.40`，用户 `dingofs`，文件系统 `dingofs-main-auto`，MDS `10.220.32.42:26900`。两个独立 Managed main 客户端，10 秒 bounded-convergence，配置版本 `40-directory-tree-rename-v1`，专用端口 11053–11056 在运行前检查为空闲。二进制 SHA-256 `9781db044afa5d966b14ce1053ad3ba82a8f3f91312a294e3d758679ae77f73b`，本地与远端一致；最终远端目录 `/home/dingofs/dingofs-test/directory-tree-rename-9781db04/`，两个组预检均 READY。先前 3b47afc7 版本仅安装/预检，未执行实机用例；实测使用审查修复后的最终版本，不覆盖旧版本目录。

## 实测结果

| 组 | 创建基线 | 改名 | 清理 | 结果 |
| --- | ---: | ---: | ---: | --- |
| 默认元数据缓存 | 65.223 ms | 10.068 s，旧树仍可访问 | 用例阶段未执行；客户端回收成功 | FAIL |
| 关闭读端元数据缓存 | 122.729 ms | 139.186 ms | 76.688 ms | PASS |
| 关闭读端元数据缓存重复 | 131.340 ms | 169.933 ms | 65.548 ms | PASS |

表中时间取最终 phase observation，计时始于对应阶段最后一次写端变更返回。默认组改名后观察 60 次：实例根清单仅为 new-tree，新树目录、属性和完整内容正确，但六个旧路径 stat 仍返回存在，三个旧文件仍可读取，三个旧目录仍可列举原清单。失败键为 `rename/converged`、`rename/old-absent`、`rename/old-open`、`rename/old-directories`。本组执行 25 项检查，校验 48 KiB，不能推断未执行的清理阶段表现。按用户要求未追查产品缓存原因、未放宽窗口。

关闭读端元数据缓存组两次均首次观察正确，全部 31 项检查通过：新树文件完整摘要与基线一致，全部旧访问方式返回 ENOENT；清理后十二个新旧路径消失、六个文件不能打开、实例根实际目录清单为 []。

首轮 RunID `bf92b1a3e485d8126d4f0091d670efe7`：[完整报告](40-directory-tree-rename-report.json)。重复 RunID `fe777799524c7a30815806427ceab602`：[完整报告](40-directory-tree-rename-repeat-report.json)。远端原件 `/home/dingofs/dingofs-test/results/<RunID>/report.json`；本地与远端原报告 SHA-256 分别一致为 `35beace594a15bb48093f28d963c2b8de8a69ffa51991994dd8746e191a5aea8`、`fef18a0c0c1168687422e022fccc483af3fae607943fb2b2848ae706d53e9d30`。

## 参数与资源

[实际启动参数及资源证据](40-directory-tree-rename-evidence.json)来自客户端启动观察和资源日志。默认读端及所有写端为 FUSE attr/entry TTL 1/1、readdir=true、VFS dentry/inode TTL 10/10；通过组读端为 FUSE 0/0/false、VFS 0/0。数据配置均为 disk、enable_cache=false、enable_stage=false、cache_group 为空、vfs_data_writeback=false。只代表启动观测，不证明内部缓存命中。

三个组均 Closed，PrepareCount/CloseCount 各为 1，无基础设施执行或清理错误；用例断言失败完整保留。六个测试客户端 PID（701588、701975、702487、702874、703686、704338）均不存在，系统挂载表无三个 Session 残留。

资源回收不等于失败数据已清理。默认组在 rename 失败后，runner 请求 Retain 保留失败实例，未执行场景 cleanup，也未为检查残留数据额外挂载文件系统。通过组成功执行显式删除并移除自有实例。本轮不清理其他历史测试数据或用户对象。

## 本地验证、审查与边界

全量无缓存单测、全量 Race、Vet、构建、14 个 YAML 定义校验、生成目录检查和 CLI 用例展示通过。POSIX 测试覆盖非规范路径、链接父目录、固定父描述符、只读操作、外来对象、被替换目录、自身子树目标、原子目标保护、后代索引迁移与逆序清理。两个独立 helper 的完整目录树链路通过，旧协议拒绝，丢失变更响应标 Unknown 且不重试。

场景回归覆盖旧目录/文件残留、旧文件可读、缺新文件、多余目录项、错误类型/权限/大小/内容、旧目录可列举、延迟收敛和首次观察拒绝。独立审查无 Critical/Minor，发现 1 项 Important：非预期 errno/传输错误提前退出会丢失当前轮证据。已用六个读取边界 × EIO/transport 的 12 项 RED→GREEN 回归修复，保留部分观测、操作/路径/errno、attempt 和时间，不伪造未执行清单、不重试、不改变错误分类；修复后全量检查再次通过。

本用例是顺序观察，不证明原子快照、并发目录改名、持有旧目录 FD、分页、跨文件系统改名、故障恢复或对所有恶意并发替换的防护。实机只验收 bounded-convergence，close-to-open 有本地回归而非完整实机验收。无可用 Git 元数据，未提交、未推送；计划和检查点保留在当前工作区。
