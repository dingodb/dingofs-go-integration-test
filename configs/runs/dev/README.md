# 开发自测

替换待测客户端时选下方的同机档位。使用 40 环境已有部署时，可直接选择两份 v2 组合之一，环境已写入清单。

- [分布式缓存冒烟](smoke-distributed-cache.yaml)覆盖 18 个场景。
- [缓存与一致性冒烟](smoke-cache-consistency.yaml)在前一份基础上扩展到 27 个场景。

```bash
./bin/dingofs-test-runner plan --dry-run --run-file configs/runs/dev/smoke-cache-consistency.yaml
```

## 同机客户端自测

在仓库根目录运行 `./devtest CLIENT --suite quick --dry-run`。将 CLIENT 替换为待测客户端二进制。实际执行时，框架为每个批次创建独立测试卷。下表按该方式统计，初始挂载次数不含用例中的主动重挂。

| Run | 验证范围 | 用例 | 批次 | 初始挂载 |
|---|---|---:|---:|---:|
| [smoke](smoke.yaml) | 单端创建与覆盖写 | 2 | 1 | 1 |
| [quick](quick.yaml) | 双端可见性，默认运行 | 6 | 1 | 2 |
| [standard](standard.yaml) | quick、链接与稀疏写、元数据、三端收敛、本地缓存 | 16 | 5 | 10 |
| [recovery](recovery.yaml) | 重挂后持久性 | 1 | 1 | 2 |
| [full](full.yaml) | 上述同机用例的并集 | 19 | 7 | 13 |

- 增加用例或调整适用配置，修改[基础读写](../../suites/data/overwrite.yaml)、[多端可见性](../../suites/consistency/links-and-attributes.yaml)、[重挂恢复](../../suites/recovery/remount.yaml)或[缓存读路径](../../suites/cache/local-hit.yaml)的 `matrix`。
- 调整客户端角色或缓存参数，修改[源 Suite 所选拓扑](../../profiles/README.md#选择环境组合)引用的 Profile。
- 调整某档运行范围，修改对应 Run 的 `selections`。正式全量回归使用[上一级的 full.yaml](../full.yaml)。
