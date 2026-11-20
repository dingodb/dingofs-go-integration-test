# 改名可见性：阶段与检查展示样例

这是基于既有 JSON 报告生成的静态展示样例，不改变执行结果，也没有重新运行集群测试。定义中的检查 ID 保留用于关联证据，可读名称在此用于验证展示效果，尚未增加到 YAML schema。

## 定义的含义

- `parameters` 是 handler 的输入，默认将 `old` 改名为 `new`，数据大小为 64 KiB。
- Go 注册项声明 writer 和独立挂载的 reader；阶段上的单一 `actor` 已省略。
- `steps` 表达业务阶段，`expected` 列出全部必需检查 ID；不是多个可选答案。
- Go checker 在同一轮重新采集旧路径、新路径、目录和内容，联合判断收敛；各项检查分别保留，便于定位失败。
- 验收意图写在用例和步骤的 `description` 中；原 `verification` 块已移除。实际结果由 checker 的断言和 Ledger 的必需检查项完整性判断，已验证字节数仅作统计。

## 实际报告对照

### 原 reader（10 秒元数据 TTL）

用例结果：**FAIL**。[原始报告](../output/attached/16-tikv/70dc961d46b29890106e6158ba25c06c/report.json)。

#### baseline：创建 old，并由两端确认类型、内容、大小、权限和目录项。

| 检查 | 结果 | 预期与实际（报告原文） |
|---|---|---|
| 写入字节数 (`write-complete`) | PASS | expected=65536 actual=65536 |
| 写端源文件类型 (`writer-source-regular`) | PASS | expected=true actual=true |
| 读端基线联合收敛 (`reader-baseline-converged`) | PASS | max=10s actual=19.945651ms |
| 读端基线长度 (`reader-baseline-length`) | PASS | expected=65536 actual=65536 |
| 读端基线内容 (`reader-baseline-content`) | PASS | content expected=65536 actual=65536 |
| 读端基线文件大小 (`reader-baseline-size`) | PASS | expected=65536 actual=65536 |
| 读端基线权限 (`reader-baseline-mode`) | PASS | expected=true actual=true |
| 读端基线目录集合 (`reader-baseline-directory`) | PASS | expected=true actual=true |

#### rename：将 old 改名为 new，reader 验证旧名消失和新对象完整。

| 检查 | 结果 | 预期与实际（报告原文） |
|---|---|---|
| 改名调用返回值 (`rename-complete`) | PASS | expected errno=0 actual=0 |
| 读端改名联合收敛 (`reader-rename-converged`) | FAIL | max=10s actual=10.022276609s |
| 读端旧路径消失 (`reader-old-absent`) | FAIL | expected=false actual=true |
| 读端新路径大小 (`reader-new-size`) | PASS | expected=65536 actual=65536 |
| 读端新路径权限 (`reader-new-mode`) | PASS | expected=true actual=true |
| 读端新路径目录集合 (`reader-new-directory`) | PASS | expected=true actual=true |
| 读端新路径内容 (`reader-new-content`) | PASS | content expected=65536 actual=65536 |

#### cleanup：删除 new 并由 reader 确认不可见。

| 检查 | 结果 | 预期与实际（报告原文） |
|---|---|---|
| 删除后收敛 (`reader-delete-converged`) | 未记录 | 前序阶段失败，handler 提前返回；不能计为通过。 |
| 删除后路径消失 (`reader-deleted`) | 未记录 | 前序阶段失败，handler 提前返回；不能计为通过。 |

说明：`content expected=… actual=…` 的数字只展示长度；对应 Passed 来自完整内容比较，不是仅比较长度。

最后一轮证据：旧路径存在 `True`，新路径存在 `True`，目录列表 `['new']`，新路径内容长度 `65536` 字节。说明联合条件失败在旧路径未消失，其他已通过的条件不能替代它。

### 独立 reader 对照（1 秒元数据 TTL）

用例结果：**PASS**。[原始报告](../output/attached/16-tikv/b9c405299aa064987917a8ba0ef684b3/report.json)。

#### baseline：创建 old，并由两端确认类型、内容、大小、权限和目录项。

| 检查 | 结果 | 预期与实际（报告原文） |
|---|---|---|
| 写入字节数 (`write-complete`) | PASS | expected=65536 actual=65536 |
| 写端源文件类型 (`writer-source-regular`) | PASS | expected=true actual=true |
| 读端基线联合收敛 (`reader-baseline-converged`) | PASS | max=10s actual=25.346926ms |
| 读端基线长度 (`reader-baseline-length`) | PASS | expected=65536 actual=65536 |
| 读端基线内容 (`reader-baseline-content`) | PASS | content expected=65536 actual=65536 |
| 读端基线文件大小 (`reader-baseline-size`) | PASS | expected=65536 actual=65536 |
| 读端基线权限 (`reader-baseline-mode`) | PASS | expected=true actual=true |
| 读端基线目录集合 (`reader-baseline-directory`) | PASS | expected=true actual=true |

#### rename：将 old 改名为 new，reader 验证旧名消失和新对象完整。

| 检查 | 结果 | 预期与实际（报告原文） |
|---|---|---|
| 改名调用返回值 (`rename-complete`) | PASS | expected errno=0 actual=0 |
| 读端改名联合收敛 (`reader-rename-converged`) | PASS | max=10s actual=2.09695548s |
| 读端旧路径消失 (`reader-old-absent`) | PASS | expected=false actual=false |
| 读端新路径大小 (`reader-new-size`) | PASS | expected=65536 actual=65536 |
| 读端新路径权限 (`reader-new-mode`) | PASS | expected=true actual=true |
| 读端新路径目录集合 (`reader-new-directory`) | PASS | expected=true actual=true |
| 读端新路径内容 (`reader-new-content`) | PASS | content expected=65536 actual=65536 |

#### cleanup：删除 new 并由 reader 确认不可见。

| 检查 | 结果 | 预期与实际（报告原文） |
|---|---|---|
| 删除后收敛 (`reader-delete-converged`) | PASS | max=10s actual=1.045199202s |
| 删除后路径消失 (`reader-deleted`) | PASS | expected=false actual=false |

说明：`content expected=… actual=…` 的数字只展示长度；对应 Passed 来自完整内容比较，不是仅比较长度。

## 本轮迁移范围

保留现有 `steps` / `expected` 字段。样例验证后，阶段 actor 的省略已推广到全部 53 个内置用例，其余参数与检查契约保持一致。本文仍为静态报告展示样例。正式报告若采用该展示，应持久化本次运行使用的阶段与检查描述，不能用后来修改过的 YAML 重新解释旧结果；展示名称也应有统一来源。正式运行现已自动输出基于定义快照的 report.md，详见 internal/cases/README.md。本文仍是最初的人工展示样例；其可读检查名称尚未作为正式报告字段。
