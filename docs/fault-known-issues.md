# env79 故障测试已知问题

[异常测试汇总脚本](../tools/jenkins/env79.py)仅在实际失败符合下列两个缺陷的特征、清理和恢复基线均通过时，将结果单列为 `KNOWN_BUG`。历史上出现过相同现象、用例描述提到缺陷单、测试步骤相同，都不足以单独认定为已知缺陷。

用例编号省略 `TC-FAULT-`。归类依据来自旧项目 dingofs-integration-test 的用例和缺陷说明。未查询缺陷系统当前修复状态。

| 已知缺陷 | 用例 | 需匹配的失败 |
|---|---|---|
| [YFXM31-45258](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45258) | BACKEND-FAULT-01、INTEGRITY-005 至 009 | 等长损坏注入期间成功读取 16 MiB 错误内容，恢复后数据正确。旧项目直接关联 BACKEND，五种定点篡改依据相同的注入与校验结果归类 |
| [YFXM31-45250](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45250) | EXTERNAL-CHAOS-011、012 | Coordinator 或 Store 滚动重启期间有客户端 RPC 超时，发布 rename 返回 ENOENT。旧项目提交 `76e9c4d` |
| YFXM31-45250 | EXTERNAL-CHAOS-042 | Store 滚动重启期间有客户端 RPC 超时，解包目录独占创建返回 EEXIST。旧项目提交 `68d50fb` |
| YFXM31-45250 | EXTERNAL-CHAOS-011、041 | Coordinator 滚动重启时，fs1 同一次取证中有 RPC 超时和 create Exist (10004)。011 打开 current.bin.pending 且原目标仍为 64 KiB，或 041 独占创建 restored/small-N 返回 EEXIST，现场为单链接空文件，父目录可查 |

env79 #124 中，011 的发布临时文件与 041 的解包文件均出现同一请求 ID 多次执行 BatchCreate，父目录和文件名与失败现场一致。表中规则识别该缺陷的表现，不能单凭 EEXIST 推断首次请求已提交。010、CONSISTENCY-013 的查询或读取 EIO 仍保留 FAIL。

原始退出码、失败检查、fault.json 和失败门禁不变。归类保留单号及原因。多项失败、清理保护、恢复未确认和额外的业务错误不能按上述单一现象归类。常规 PASS 不受影响。

[env79 其他失败的逐项定位](fault-analysis-env79-20261228.md)
