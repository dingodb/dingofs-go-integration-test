# 开发自测

[全部 Run](../README.md) · [开发自测操作指南](../../../docs/dev-selftest.md) · [环境选择](../../environments/README.md#三种入口如何选集群)

本目录定义开发快速验证的范围。命令中的 `--dev` 指定使用本地二进制和开发 MDS。请先将 `./build/dingo-client` 换成本机现有的待测程序。选择范围时可按以下方式区分。

| 需求 | 离线命令 |
| --- | --- |
| 本地构建做基础冒烟，选中 2 个 Case | `./devtest plan --target 16-tikv --dev --client-binary ./build/dingo-client --suite smoke --summary` |
| 本地构建验证正式冒烟中同机支持的 Case | `./devtest plan --target 16-tikv --dev --client-binary ./build/dingo-client --run smoke --summary` |
| 已有双端挂载验证正式冒烟中适用的 Case | `./devtest plan --target 16-tikv --attached --run smoke --summary` |
| 使用 40 集成环境执行正式冒烟预演 | `./devtest plan --target 40-dingofs --integration --run smoke --summary` |

`--dev --run` 从 [extended.yaml](extended.yaml) 选取自测场景。已有双挂载可用 `--attached` 或两个 `--mount`。两边要运行相同的双端用例时，使用 [`--suite regression`](../../../docs/dev-selftest.md#双端回归复用)。两种自测模式都保留各自的 Profile 和场景身份，缺口可通过 `--require-all` 阻止执行。详见[按回归范围自测](../../../docs/dev-selftest.md#按回归范围自测)。

两份组合与下方同机档位分别维护。两份 v2 组合默认使用 40 环境，传入 `--target` 时按指定环境逐批检查资源。

- [分布式缓存冒烟](smoke-distributed-cache.yaml)覆盖 20 个场景。
- [缓存与一致性冒烟](smoke-cache-consistency.yaml)在前一份基础上扩展到 29 个场景。

```bash
./bin/dingofs-test-runner plan --dry-run --run-file configs/runs/selftest/smoke-cache-consistency.yaml
```

## 同机客户端自测

在仓库根目录运行 `./devtest CLIENT --suite quick --dry-run`。将 CLIENT 替换为待测客户端二进制。实际执行时，框架为每个批次创建独立测试卷。选择时按目标确定范围。用本次预览核对 Case、分组和初始挂载次数，主动重挂另计。

| 范围 | 适用场景 |
|---|---|
| [smoke](smoke.yaml) · [quick](quick.yaml) | 单端基础读写或默认的双端可见性 |
| [standard](standard.yaml) · [full](full.yaml) | 扩展到链接、稀疏写、三端及缓存，或执行同机合集 |
| [recovery](recovery.yaml) | 重挂后持久性 |
| [regression](regression.yaml) | 与已有双挂载共用双端清单 |
| [extended](extended.yaml) | 开发模式按模块、Case 或 Run 选测的扩展范围 |

确认目标程序和临时卷资源后，按[自测指南](../../../docs/dev-selftest.md#查模块预检和执行)实际运行。核对报告中的客户端版本、未匹配 Case 和回收状态。

## 维护入口

- 双端共用的用例 ID 及顺序维护在[快速清单](../../profiles/cases/dual-quick.yaml)和[回归清单](../../profiles/cases/dual-regression.yaml)。快速清单应为回归清单的子集。
- 增加其他用例或调整适用配置，修改[基础读写](../../suites/data/overwrite.yaml)、[多端可见性](../../suites/consistency/links-and-attributes.yaml)、[重挂恢复](../../suites/recovery/remount.yaml)或[缓存读路径](../../suites/cache/local-hit.yaml)的 `matrix`。
- 调整客户端角色或缓存参数，修改[源 Suite 所选拓扑](../../profiles/README.md#选择环境组合)引用的 Profile。
- 调整某档运行范围，修改对应 Run 的 `selections`。正式全量回归使用[上一级的 full.yaml](../full.yaml)。
