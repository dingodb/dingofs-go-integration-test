# go-auto 六维初步对照（暂停分析时的记录）

[返回目录](README.md) · [六维设计说明](dingofs-design.md)

以下仅整理已查看的配置、代码和已有计划表。分析已暂停，尚未运行 Runner、重新生成计划或核验执行结果。本文不作最终架构结论。

| 维度 | 已定位的项目入口 | 已观察到的组织方式 |
|---|---|---|
| Suite | [受控客户端套件](../../configs/suites/managed/README.md) | filesystem、client、distributed-cache 等目录下通过 YAML 组织测试，coverage_rules 配对 Case 和 Profile |
| Case | [用例定义](../../internal/cases/definitions) | Case 有稳定 ID、操作、步骤、边界与检查项 |
| Environment | [站点清单](../../configs/environments/README.md)、[客户端配置](../../configs/profiles/clients/README.md)、[多客户端拓扑](../../configs/profiles/topologies/multi-client.yaml) | Attached 复用已有挂载，Managed 由 Runner 管理生命周期。拓扑将角色与客户端参数配对 |
| Data | [fsync 用例](../../internal/cases/definitions/data/fsync_visibility.yaml) | parameters 指定 filename 与 version_size，示例为 4 MiB |
| Expectation | [分层缓存改名覆盖](../../internal/cases/definitions/cache/refresh_layered_replace.yaml) | checks 记录检查 ID 和预期，包含内容与缓存路径验证 |
| Plan | [日常计划](../../configs/runs/regular.yaml)、[全量计划](../../configs/runs/full.yaml)、[发布计划](../../configs/runs/release.yaml) | 日常与全量选择套件，发布引用 full 并声明观察项和不支持项 |

## 已追踪的示例

- [双端通用矩阵](../../configs/suites/managed/client/core-matrix.yaml) 将覆盖、截断、删除重建、改名、fsync 五个用例与五个 Profile 配对，另给覆盖写增加一个非对称组合。
- data.fsync_visibility 的写端 fsync 后仍持有句柄，读端在 10 秒边界打开并核对长度和内容。这个场景与关闭后重新打开的 CTO 验证有不同的时间边界。
- [缓存专项](../../configs/suites/managed/client/cache.yaml) 中的 cache-refresh 包含分层、远程、本地、写回等组合。cache.refresh_layered_replace 使用 64 KiB 载荷，改名前后均检查首次远端命中与复读本地命中。通用矩阵和专项都使用 dual.layered-cache 这一拓扑名称。
- [适用性检查](../../internal/applicability/match.go) 根据运行方式、角色、客户端能力等判断用例需求。

## 现有计划表的观察

查看时，[项目已有 Case × Profile 表](../generated/case-profile-matrix.csv)中 fs.smoke 对应 11 个 Profile。[basic-operations.yaml](../../configs/suites/managed/filesystem/basic-operations.yaml) 的 integration 选择 26 条用例，分别使用单端、双端或三端 no-cache.stage-off。表中这 26 条用例各只有一个非空 Profile 列。

上述数字来自已有表和配置，不代表运行次数或通过率。core-matrix 中列出的组合也不自动等于发布必测范围。现有表是否与最新配置同步、各组合实际执行和命中情况均未核验。
