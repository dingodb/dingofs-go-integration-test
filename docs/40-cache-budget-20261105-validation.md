# 缓存有效期跨层修补验证（2026-11-05）

固定工具链完整构建、独立复审和本轮29个现场实例均已完成：**元数据12 PASS、截断9 PASS、严格CTO8 PASS，运行和清理错误均为零**。元数据同配置前版为3 PASS/9 FAIL；本轮保留默认元数据/FUSE缓存参数与10秒判定。

后续[48例边界重复与并行验证](40-metadata-boundary-20261105-validation.md)得到42 PASS/6 FAIL，均为首次完整正确观测超过10秒；因此默认配置下的10秒观测契约尚未稳定达标。下文29例通过保留为原始批次结果。

结论限于本轮配置和样本。元数据最慢观测收敛为 **9.981726475秒**，距10秒仅约18毫秒，仍需长稳、负载和更多时间相位覆盖；不能据此给出故障或高负载下的硬时限保证。

## 改动与来源

本轮在隔离源码 `/tmp/dingofs-cache-budget-20261105-mbq_38ka/worktree` 实现属性和名字绑定两个独立绝对到期证明。Inode属性与Dentry命中分别保留源期限，沿用原秒级到期边界；CorrectAttr刷新inode不能延长名字绑定。Lookup、ReadDirPlus、GetAttr的FUSE回包仅授予配置值与源剩余有效期的较小值；过期证明返回零，未提供来源约束的其他后端维持原配置。

审查发现逐项提前组包仍会被后续目录RPC延迟放大。现改为先收集有容量限制的结构化目录项，待ReadDir完成后再裁剪和编码；真实libfuse协议测试检查后续500毫秒延迟后的最终wire值：名字超时零，独立属性剩余600毫秒。没有加入tombstone或重定义过期目录流内容语义。

父候选SHA256：`8c413e54bf1b9a3bd329fc0a03bc7bce0b4aea1a3214b5d237e0b3a2ede2f80b`。

最终候选SHA256：`d7cd21cf7979ec726e2de1c618a26d228424dd71b57765a59bff406abf15b201`。

本轮增量补丁为[stage-c.patch](40-cache-budget-20261105-reports/stage-c.patch)，11个源文件。另提供[完整产品补丁](40-cache-budget-20261105-reports/combined-product.patch)，合并TTL、同步Open、截断属性失效、目录源时间与本轮有效期修补，覆盖18个文件，基于记录的 `fe4384a0b4898fd1085d4f5cf110785e9d243586` 源文件前态。完整补丁已在临时目录实际应用，重建内容与最终18文件哈希完全一致；远端18文件也已核验。用户原有17个修改文件不在该补丁内，哈希未变。

## 实际验证

| 验证 | 结果 |
| --- | --- |
| 原行为确定性边界回归 | 1 PASS / 4 FAIL，预期断言失败 |
| 原行为真实RPC回归 | 4 FAIL，预期断言失败 |
| 本地真实libfuse回归 | 6 PASS |
| 固定镜像完整客户端测试 | 546 PASS |
| 固定镜像FUSE协议与边界测试 | 9 PASS |
| 固定镜像既有升级测试 | 16 PASS |
| 独立复审 | Critical 0 / Important 0 |
| 现场元数据，两轮 | 12 PASS；前版3 PASS / 9 FAIL |
| 现场截断，三轮 | 9 PASS；前版9 PASS |
| 严格CTO，四种数据缓存模式 | 8 PASS；前版8 PASS |

现场suite分别为metadata-budget、truncate-budget、cto-budget，对应run ID `142b1b7eecff568d0c35b31346e9b821`、`c461fce27bdfc80ffb23bdffdbc14a17`、`80e0936d8ac4d6b9f6529379d231e662`。29项均READY后执行，全部完整结束，9个组Closed，Errors/CleanupErrors均为空。逐例结果见[CSV](40-cache-budget-20261105-results.csv)，原始报告和JUnit见[证据目录](40-cache-budget-20261105-reports/)。

现场只读抓取18个专用客户端端口的8项参数，全部符合：inode/dentry TTL=10秒，FUSE attr/entry TTL=1秒，readdir/keep_cache/auto_inval_data=true，direct_io=false。仅归档这些选定参数，不保存完整运行时flag转储。严格CTO覆盖无数据缓存、本地读缓存、共享远程缓存和writeback四种模式。

## 构建及环境记录

构建沿用固定Eureka镜像摘要 `sha256:cf27bec42a172c5a9ea6f693c57b3435c43200a57057b1b9bcc8b6a9f7321efd`、Debug `-g1 -O0`、真实SDK `1d6c98788531ab7fb1112b39d6447d0b221fa6cb`，源码只读挂入容器，禁用容器网络。版本字符串为 `detached-unknown [local]`，不伪造Git版本；来源以文件清单、补丁、工具链与候选哈希为准。`--version`返回1与既有基线一致，单独记录，不作为单测结果。

此前文件传输曾返回 `socket: Operation not permitted`。本轮标准非交互SCP成功，未修改执行权限；此前拒绝根因未确定。MDS41只读HTTP健康检查返回200，没有操作共享MDS服务。

原行为首次RPC测试构建误用私有方法，修正测试后已重新构建并取得4项实际断言失败。首次GREEN链接又发现归档保留的头文件mtime早于旧目标，增量构建没有重编译双参DentryCache.Get调用。保留失败日志后，验证源内容并刷新11个输入mtime，重新编译完整依赖；最终546项包含新增5项来源证明测试。此修正仅影响隔离构建依赖，产品补丁内容未变。

本地协议回归链接真实libfuse3.16.2/gtest、g++12.3.0，仅把测试会话custom_io适配为本机三参数API；固定镜像中的产品测试仍保留四参数API，两个结果分别记录。

## 清理与剩余验证

9个组均正常关闭，18个被跟踪客户端身份全部退出；最终自有客户端/helper进程、挂载、测试监听端口和活跃身份为空。三个既有DingoFS挂载与预检记录完全一致。共享客户端SHA256仍为 `eae964d831cca2aa75edbf3a894e33c8895dcd1e831eb9fdfa8f7c2fa1c8dab2`，本轮候选仅安装在独立测试目录。原产品17个修改文件哈希保持不变。

下一步优先增加元数据10秒边界的重复、并发、RPC延迟及长稳覆盖，评估约18毫秒余量是否能承受负载抖动。负缓存、删除后重建、rename并发与目录流内容语义仍需更广覆盖；本轮不宣称通用强一致性。非阻断覆盖缺口：目录空回复/容量恰好用尽，以及Open回调中通知先于回复、失败后释放句柄的独立编排测试。

前阶段初次MDS故障的9 INCONCLUSIVE及历史清理超时仍保留在[前阶段报告](40-invalidation-20261105-validation.md)，不计入本轮29例成功结果，也未改写为通过。
