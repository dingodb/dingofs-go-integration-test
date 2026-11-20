# Write-during-read close-to-open 用例修正设计

## 目标

修正 `data.write_during_read_consistency` 的契约，使正式 PASS 只验证 DingoFS 已承诺的 close-to-open 行为，不要求跨节点旧 FD 自动失效。禁止修改 `/mnt/disk3/sun-ai/dingofs`。

## 行为

- writer 发布 v1；reader 打开旧 FD 并预读；writer 完整覆盖并关闭发布 v2。
- final-consistency 边界后，用旧 FD 完整读取一次作为非门禁诊断，分类为 `FULL_V1`、`FULL_V2`、`MIXED_V1_V2` 或 `OTHER`。
- 诊断写入 observation，包含实际长度、SHA-256、分类及首个既不等于对应 v1/v2 字节的位置；诊断本身不改变 PASS/FAIL。
- reader 随后关闭旧 FD、重新打开同一路径，从新 FD 完整读取；正式必要检查要求长度和内容均等于 v2。
- 非 final-consistency 的历史分支保持原语义。

## 非目标

- 不改变 DingoFS 客户端、FUSE、VFS 或 MDS 代码。
- 不通过延长等待时间模拟失效。
- 不把旧 FD 读到 v1 或混合内容声明为产品缺陷。

## 方案取舍

- 采用“保留原 case ID，修正 final-consistency 分支并附加诊断”，避免覆盖账本出现重复场景。
- 不另建门禁 case；旧 FD 结果属于本用例的观察证据，不是独立产品契约。
- 必要检查改为 `reopen-length` 和 `reopen-content`，定义 SHA 随 YAML 更新自然变化。
