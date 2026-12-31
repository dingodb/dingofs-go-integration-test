# 客户端回归

[全部 Run](../README.md) · [启动兼容性](../../../docs/dingo-cli-startup-compatibility.md) · [P1、P2 专项工具](../../../tools/client_matrix/README.md)

## 选择计划

| 计划 | 适用范围 | 执行前核对 |
|---|---|---|
| [client/integration](integration.yaml) | 依次验证已有挂载、缓存成员生命周期、三端一致性和子目录映射 | 默认 `16-tikv`，可用 `--target` 切换。受管部分含成员停机，需隔离池和进程故障授权 |
| [client/p0](p0.yaml) | 目录发布、并发改名、写回旧句柄、清单首读、目录时间和并发定位写 | 参考 `40-dingofs`，需要三个受管客户端、共享缓存组、rsync 以及匹配版本的 Runner 和 Helper |
| [client/baseline](baseline.yaml) | 独立验证可见性、数据完整性、写回恢复和分层缓存 | 单独执行完整基线时无需再选 supplement |
| [client/supplement](supplement.yaml) | 在 baseline 中扣除 [regular](../regular.yaml) 已选的场景 | 只运行差集。合并结论前核对同一构建、同一环境的 regular 结果 |

## 离线预览

以下命令分别检查组合回归、P0 专项和日常补测。对比选中项、资源缺口及预计挂载成本。

```bash
./devtest plan --target 16-tikv --run client/integration --summary
./devtest plan --target 40-dingofs --run client/p0 --summary
./devtest plan --target 40-dingofs --run client/supplement --summary
```

## 执行与验收

组合回归的 v2 清单按项检查资源。缺少资源时可能整批列入缺口。只需已有挂载时选 [Attached 套件](../../suites/filesystem/existing-mounts.md)。

**以下命令会实际运行组合回归并中断本次创建的缓存成员。** 仅在核实 16 环境已有挂载、专用池、测试卷及授权后使用。授权在首批开始前检查。

```bash
./bin/dingofs-test-runner run --strict-coverage --allow-process-fault --run-file configs/runs/client/integration.yaml
```

按[执行编号](../../../docs/reporting.md#按执行查看测试结果)检查各批次结果、成员恢复和资源回收。修改差集覆盖时维护 baseline 和源 Suite，再重新预览 supplement。
