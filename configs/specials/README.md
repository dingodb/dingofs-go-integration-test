# 独立测试专项

`specials list` 列出各专项的名称和状态。每个专项使用 `index.yaml` 声明用途，用 `suites/` 保存按顺序选取的用例 ID。性能和稳定性专项目前只预留目录。

## 故障套件

[env79 环境清单](../environments/dedicated/79-dingostore.yaml)由 `fault` 命令单独解析。普通回归和开发自测不会自动选取这个环境。用例步骤统一维护在 [YAML 用例库](../../internal/cases/definitions/fault/)。

| 套件 | 条数 | 选取范围 |
| --- | ---: | --- |
| [native](fault/suites/native.yaml) | 6 | 原六条 Go 用例，保留原顺序 |
| [smoke](fault/suites/smoke.yaml) | 1 | 单缓存节点恢复，仍需高风险授权 |
| [regression](fault/suites/regression.yaml) | 28 | 全部标记为 `regression` 的故障用例 |
| [cache](fault/suites/cache.yaml) | 23 | 远程缓存、客户端缓存、Stage 和本地缓存盘 |
| [mds](fault/suites/mds.yaml) | 27 | MDS 进程、故障转移、辅助 IP 和元数据一致性 |
| [coordinator](fault/suites/coordinator.yaml) | 3 | Coordinator 单实例中断和滚动恢复 |
| [store](fault/suites/store.yaml) | 5 | Store 中断、滚动恢复、持久性及 MDS 到 Store 的网络分区 |
| [network](fault/suites/network.yaml) | 19 | 延迟、丢包、分区、辅助 IP 和 S3 网络故障 |
| [s3](fault/suites/s3.yaml) | 20 | env79 隔离卷与代理上的 S3 故障，排除禁跑的 DNS 用例 |
| [all](fault/suites/all.yaml) | 96 | 完整目录，用于离线核对和批次脚本筛选 |

套件之间有交集。例如 035 同时涉及 MDS、Store 和网络分区。按主题选择时直接用 `--suite`，追加 `--category` 会按用例原始标签进一步过滤。

在项目根目录离线查看 MDS 套件和回归子集。

```bash
runner=./bin/dingofs-test-runner
suites=configs/specials/fault/suites
"$runner" specials list
"$runner" fault list --suite "$suites/mds.yaml"
"$runner" fault list --suite "$suites/mds.yaml" --run-level regression
```

**禁止执行整机重启。** `all.yaml` 保留整机重启、4 条 TiKV 和 1 条禁跑的 S3 用例，直接整批实跑会被拒绝。其他套件也需要按[故障操作说明](../../docs/fault-testing.md)核对环境、授权范围和恢复条件。

## 维护方式

- `native.yaml` 和六份主题套件由人工维护。新增场景时显式核对故障范围及顺序。
- [同步脚本](../../tools/sync_fault_cases.py)按原六条优先、其余按 ID 排序生成 `all.yaml`，再按用例的 `run_level` 生成 `smoke.yaml` 和 `regression.yaml`。默认只校验，传入 `--write` 才更新文件。
- [批次脚本](../../tools/env79_campaign.py)校验总清单摘要。调整总清单时需复核排除项和执行范围。
