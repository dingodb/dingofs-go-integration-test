# 元数据与命名空间 · 覆盖与实测

[执行入口](../../../configs/runs/metadata/) · [判据与反例](metadata-coverage-matrix.csv) · [场景与 RunID](metadata-case-mapping.csv) · [复测参数](metadata-retest.csv)

## 常规场景

按场景 ID 去重。最近匹配记录可能来自不同构建和角色顺序，仅用于定位复测范围，不能据此判定版本通过。

| 计划 | Case | 场景 | 最近通过 | 最近失败 | 缺证 |
|---|---:|---:|---:|---:|---:|
| [p0](../../../configs/runs/metadata/p0.yaml) | 97 | 141 | 130 | 8 | 3 |
| [full](../../../configs/runs/metadata/full.yaml) | 106 | 151 | 140 | 8 | 3 |

## 操作与验证层级

每格依次为优先级、核心判据实现状态、直接关联的常规场景数。已表示已覆盖，部表示部分覆盖，缺表示缺失。“专项”需另查独立入口。一个场景可关联多格，场景失败需按实际失败检查归因。

| 操作 | L1 基础 | L2 边界 | L3 多端 | L4 并发 | L5 恢复 | L6 规模 |
|---|---|---|---|---|---|---|
| create | P0·已·1 | P0·已·2 | P0·已·8 | P0·已·5 | P0·已·专项 | P1·部·1+专项 |
| mkdir | P0·已·4 | P0·已·1 | P0·已·4 | P0·已·2 | P0·已·专项 | P1·部·1 |
| stat / lookup | P0·已·1 | P0·已·2 | P0·已·36 | P1·缺·0 | P0·已·专项 | P1·部·2+专项 |
| readdir | P0·已·1 | P0·已·2 | P0·已·3 | P0·已·4 | P1·已·专项 | P0·部·2+专项 |
| unlink | P0·已·1 | P0·已·2 | P0·已·3 | P0·已·5 | P0·已·专项 | P1·部·5 |
| rmdir | P0·已·2 | P0·已·2 | P0·已·3 | P0·已·2 | P0·已·专项 | P1·部·1 |
| rename | P0·已·1 | P0·已·2 | P0·已·40 | P0·已·13 | P0·已·专项 | P1·部·3 |
| hardlink | P0·已·2 | P0·已·1 | P0·已·11 | P1·已·3 | P0·已·专项 | P2·缺·0 |
| symlink | P0·已·2 | P0·已·1 | P1·已·1 | P2·缺·0 | P1·缺·0 | P2·缺·0 |
| chmod | P0·已·3 | P0·已·1 | P0·已·8 | P1·部·1 | P1·缺·0 | P2·缺·0 |
| chown / chgrp | P1·缺·0 | P1·缺·0 | P1·缺·0 | P2·缺·0 | P1·缺·0 | P2·缺·0 |
| truncate | P0·已·4 | P0·已·2 | P0·已·4 | P0·已·1 | P0·已·专项 | P1·部·3 |
| xattr | P0·已·1 | P0·已·2 | P0·已·6 | P1·部·1 | P1·缺·0 | P2·缺·0 |
| 时间属性 | P0·已·2 | P1·缺·0 | P0·已·4 | P1·缺·0 | P1·缺·0 | P2·缺·0 |

## 需复核的场景

最近通过但有过失败的场景单独保留。复验时核对原始构建、主机顺序和实际挂载参数。已知问题保留 FAIL。

| Case | Profile | 最近结果 | 历史失败 Run 数 |
|---|---|---|---|
| `meta.cross_parent_replace_read` | `triple.no-cache.stage-off` | FAIL | 15 |
| `meta.cross_parent_subtree` | `triple.no-cache.stage-off` | FAIL | 18 |
| `meta.rename_overwrite_strict` | `dual.no-cache.strict-rename` | FAIL | 1 |
| `meta.rename_unlink_race` | `triple.no-cache.stage-off` | PASS | 2 |
| `meta.swap_layered` | `dual.layered-cache` | FAIL | 10 |
| `metadata.access_revocation` | `dual.no-cache.stage-off` | 无匹配记录 | 0 |
| `metadata.denied_mutations` | `dual.no-cache.stage-off` | 无匹配记录 | 0 |
| `metadata.directory_access_cycle` | `dual.no-cache.stage-off` | 无匹配记录 | 0 |
| `xattr.namespace_mutation_matrix` | `single.no-cache.stage-off` | FAIL | 4 |
| `data.held_alias_rename` | `triple.writeback-plain-layered` | FAIL | 2 |
| `metadata.tar_backup_restore` | `dual.no-cache.stage-off` | FAIL | 15 |
| `meta.unlink_unlink_race` | `triple.no-cache.stage-off` | FAIL | 2 |

## 独立专项

| 入口 | 关联单元 | 专项证据 |
|---|---|---|
| [TC-FAULT-DUR-DIR-01](../../../internal/cases/definitions/fault/tc-fault-dur-dir-01.yaml) | MD01-L5 MD02-L5 MD03-L5 MD04-L5 MD05-L5 MD06-L5 MD07-L5 MD08-L5 MD12-L5 | 无匹配记录 |
| [TC-FAULT-INTEGRITY-013](../../../internal/cases/definitions/fault/tc-fault-integrity-013.yaml) | MD08-L5 MD12-L5 | 无匹配记录 |
| [TestMetadataScale](../../../tests/metadata_scale_real_linux_test.go) | MD01-L6 MD03-L6 MD04-L6 | 无匹配记录 |
| [TC-FAULT-DUR-DIR-01-EXT](../../../internal/cases/definitions/fault/tc-fault-dur-dir-01-ext.yaml) | MD01-L5 MD02-L5 MD03-L5 MD04-L5 MD05-L5 MD06-L5 MD07-L5 MD08-L5 MD12-L5 | 无匹配记录 |
