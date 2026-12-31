# 文件数据与 I/O · 覆盖与实测

[执行入口](../../../configs/runs/io/) · [判据与反例](io-coverage-matrix.csv) · [场景与 RunID](io-case-mapping.csv) · [复测参数](io-retest.csv)

## 常规场景

按场景 ID 去重。最近匹配记录可能来自不同构建和角色顺序，仅用于定位复测范围，不能据此判定版本通过。

| 计划 | Case | 场景 | 最近通过 | 最近失败 | 缺证 |
|---|---:|---:|---:|---:|---:|
| [p0](../../../configs/runs/io/p0.yaml) | 74 | 123 | 117 | 3 | 3 |
| [full](../../../configs/runs/io/full.yaml) | 86 | 140 | 132 | 5 | 3 |

## 操作与验证层级

每格依次为优先级、核心判据实现状态、直接关联的常规场景数。已表示已覆盖，部表示部分覆盖，缺表示缺失。“专项”需另查独立入口。一个场景可关联多格，场景失败需按实际失败检查归因。

| 操作 | L1 基础 | L2 边界 | L3 多端 | L4 并发 | L5 恢复 | L6 规模 |
|---|---|---|---|---|---|---|
| 顺序与随机读写 | P0·已·31 | P0·已·4 | P0·已·28 | P0·已·9 | P0·已·4+专项 | P1·部·4 |
| 偏移写与跨块覆盖 | P0·部·3 | P0·部·8 | P0·已·38 | P0·已·12 | P0·已·3 | P1·缺·0 |
| 单写端追加与轮流写 | P0·已·5+专项 | P0·已·专项 | P0·已·15 | P1·缺·0 | P0·缺·0 | P1·缺·0 |
| 稀疏、预分配与打洞 | P0·部·9 | P1·缺·0 | P1·部·18 | P1·缺·0 | P1·缺·0 | P1·缺·0 |
| 写入返回值、短写与延迟报错 | P0·已·专项 | P0·部·专项 | P0·已·专项 | P1·缺·0 | P0·部·专项 | P1·缺·0 |
| 文件同步与目录同步 | P0·部·专项 | P0·部·专项 | P0·已·12 | P0·部·1 | P0·已·4+专项 | P1·缺·0 |

## 需复核的场景

最近通过但有过失败的场景单独保留。复验时核对原始构建、主机顺序和实际挂载参数。已知问题保留 FAIL。

| Case | Profile | 最近结果 | 历史失败 Run 数 |
|---|---|---|---|
| `data.overwrite_read_race` | `triple.no-cache.stage-off` | FAIL | 10 |
| `data.held_alias_rename` | `triple.writeback-plain-layered` | FAIL | 2 |
| `data.truncate_append_handoff` | `dual.cto.direct` | 无匹配记录 | 0 |
| `data.held_reopen_first` | `dual.no-cache.stage-off` | FAIL | 1 |
| `data.fsync_open_sample` | `dual.local-writeback.all-suffixes` | 无匹配记录 | 0 |
| `data.random_overwrite_remount` | `dual.no-cache.stage-off` | 无匹配记录 | 0 |
| `data.replace_held_updates` | `triple.no-cache.stage-off` | FAIL | 7 |
| `data.recreate_held_updates` | `triple.no-cache.stage-off` | FAIL | 8 |

## 独立专项

| 入口 | 关联单元 | 专项证据 |
|---|---|---|
| [data.fsync_crash_recovery](../../../internal/cases/definitions/data/fsync_crash_recovery.yaml) | io-01-L5 io-06-L5 | 无匹配记录 |
| [data.fdatasync_open_crash_recovery](../../../internal/cases/definitions/data/fdatasync_open_crash_recovery.yaml) | io-01-L5 io-06-L5 | 无匹配记录 |
| [quota.fs_capacity_boundary](../../../internal/cases/definitions/quota/fs_capacity_boundary.yaml) | io-05-L2 | 无匹配记录 |
| [TC-FAULT-DUR-DISK-01](../../../internal/cases/definitions/fault/tc-fault-dur-disk-01.yaml) | io-05-L2 io-05-L5 io-06-L2 | 无匹配记录 |
| [TC-FAULT-DUR-DISK-01-EIO](../../../internal/cases/definitions/fault/tc-fault-dur-disk-01-eio.yaml) | io-05-L2 io-05-L5 io-06-L2 | 无匹配记录 |
| [TC-FAULT-DUR-DISK-01-RO](../../../internal/cases/definitions/fault/tc-fault-dur-disk-01-ro.yaml) | io-05-L2 io-05-L5 io-06-L2 | 无匹配记录 |
| [TC-FAULT-DUR-DIR-01](../../../internal/cases/definitions/fault/tc-fault-dur-dir-01.yaml) | io-06-L1 io-06-L5 | 无匹配记录 |
| [TC-FAULT-DUR-DIR-01-EXT](../../../internal/cases/definitions/fault/tc-fault-dur-dir-01-ext.yaml) | io-06-L1 io-06-L5 | 无匹配记录 |
| [TestIOWriteResults](../../../tests/io_boundaries_real_linux_test.go) | io-05-L1 io-05-L2 | 无匹配记录 |
| [TestIOAppendBoundaries](../../../tests/io_boundaries_real_linux_test.go) | io-03-L1 io-03-L2 | 无匹配记录 |
| [TestIOShortWriteVisibility](../../../tests/io_boundaries_real_linux_test.go) | io-05-L3 | 无匹配记录 |
| [TestPublicationPartialWriteErrors](../../../internal/drivers/posix/publication_linux_test.go) | io-05-L2 | 无匹配记录 |
