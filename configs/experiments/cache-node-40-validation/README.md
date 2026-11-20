# 40-dingofs cache_node 用例验证（2026-11-09）

结果：8/8 PASS，suite_complete=true，无运行/清理错误，8 个会话均正常关闭。

## 环境与范围

- 目标：40-dingofs，使用 `10.220.32.42:26900` MDS。
- 执行：`10.220.32.40` 的 dingofs 用户，三槽位均在该节点，端口 51231–51233。
- 使用已部署的 dingo-cache `main, ci/cd build-main:f018b8dc2 + relwithdebinfo`；未部署或升级共享服务。
- 每例独立缓存组/会话；没有客户端挂载，不将本结果解释为跨主机客户端读写验收。
- 远端目录：`/home/dingofs/dingofs-test/cache-node-validation-20261109`。

| 用例 | 结果 |
|---|---|
| cache_node.start_conf | PASS |
| cache_node.member_list | PASS |
| cache_node.member_weight | PASS |
| cache_node.member_unlock | PASS |
| cache_node.member_leave | PASS |
| cache_node.member_delete | PASS |
| cache_node.sigterm_restart | PASS |
| cache_node.sigkill_restart | PASS |

## 验证中修正的框架兼容性问题

1. 实际 `dingo-cache --tmpl` 将空值参数输出为 `# --listen_ip=`。预检现在识别此声明，基础配置解析不受影响。
2. MDS 要求 member_id 为 UUID。测试成员 ID 改为按会话和角色生成稳定 UUIDv5，同一成员重启身份不变，不同会话/角色隔离。
3. dingo CLI 的 protobuf JSON 会省略 false、空字符串和数值零。仅在该 CLI 查询边界恢复 `locked=false`、`group_name=""`、`state=0`、`weight=0`，通用快照解析仍严格。显式 null 和错误类型不被修复；state=0 仍不满足 online=1，会继续等待。MDS 源码确认新注册成员在首个心跳前为 Unknown。

回归测试先复现失败再验证修正；cachegroup 测试和完整 `go test ./... -count=1` 通过，改动经独立审查。最初模板预检失败、成员格式注册失败及锁字段缺失导致的清理隔离均保留证据；隔离会话通过 cache recover 成功回收，随后重新运行完整八例。旧版非 UUID 的未关闭台账不能被新算法自动接管；本次旧台账均已关闭。

## 清理与证据

结束后测试成员全部删除，测试端口无监听、无测试缓存进程。运行前后原有六个缓存成员的 ID、地址、端口、组名、权重、锁状态和状态逐项一致（心跳时间/版本不作静态比较）。

- [验证摘要](evidence/validation-summary.json)
- [最终完整报告](evidence/results/5f8327f5b64369968467f595cbf850d2/report.json)
- [完整 Go 测试日志](evidence/go-test-all.log)
- [运行前成员列表](evidence/members-before.json)、[运行后成员列表](evidence/members-after.json)
- [环境配置](environment.yaml)、[Suite](suite.yaml)

组件进程/服务日志保留在远端工作目录的私有 artifacts 下，路径见各会话 Resource.ArtifactDir；本地归档完整报告、会话台账及控制端日志，未复制敏感原始组件配置。

验证二进制 SHA256：`48033b993457a797658df5af6edbb485eaff7abfc1db3e89c4758f7ea8138641`。
当前工作区 Git 元数据不可用，未创建提交。
