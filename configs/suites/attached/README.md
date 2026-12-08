# 16 TiKV 已有挂载测试（Attached）

`client1` 使用 node16 的已有挂载，`client2` 使用 node17 的已有挂载。单端套件只用 node16，跨机套件通过两个独立挂载验证同一文件系统。[环境配置](../../environments/16-tikv.yaml) · [套件配置](16-tikv.yaml)

## 1. 选择套件

| 要验证什么 | `--suite` | 用例实例数 |
| --- | --- | ---: |
| 单端基本读写和扩展属性 | `tikv-local` | 6 |
| 日常跨机回归，包括读写可见性、文件操作、目录和元数据 | `tikv-cross-node` | 35 |
| 补充跨机场景，包括文件大小变化、打开的文件句柄和目录清单 | `cross-node-recheck` | 17 |
| 完整回归，依次执行以上三部分 | `attached-regression` | 58 |
| 只复测跨机文件操作、截断和 fsync | `cross-node-file-operations` | 13 |
| 只复测跨机 inode、时间戳、目录权限和扩展属性 | `cross-node-inode-xattr` | 10 |

最后两个专项都包含在 `tikv-cross-node` 中。`--suite cross-node-file-operations` 运行文件操作和文件系统语义两个组，共 13 项。改用同名的 `--group cross-node-file-operations`，只运行文件操作组的 6 项。[各组用例清单](../../../docs/generated/suite-coverage.md#attached16-tikvyaml)

单独排查双端写入或远端缓存命中时，可沿用 16 环境，分别选用[双端写入配置](../../experiments/16-tikv-disjoint-pwrite.yaml)的 `--group disjoint-pwrite` 或[缓存观测配置](../../experiments/16-tikv-remote-cache-observation.yaml)的 `--suite remote-cache-observation`。

## 2. 预检并运行

跨机测试前，核对两台主机上的 `/home/sunjj/dingofs-tikv` 都是 `DingoFS:dingofs-main-auto` 的可写挂载，挂载根为 `/`。16 环境已配置 `cluster16` 锁，多台控制机须访问环境文件指定的同一锁目录。[环境锁说明](../../../docs/environment-lock.md)

以下以 inode 和扩展属性专项为例。在仓库根目录执行，切换套件只需修改 `suite`。[构建 runner](../../../README.md#构建与查看用例)

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/attached/16-tikv.yaml
env_file=configs/environments/16-tikv.yaml
suite=cross-node-inode-xattr

"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --config "$config" --environment "$env_file" --suite "$suite" --describe
```

预检中，`SKIP` 会列出缺少的能力或角色，`BLOCKED` 会给出阻塞原因。本例应看到 10 项 `READY`，随后在同一终端执行测试。

```bash
"$runner" run --config "$config" --environment "$env_file" --suite "$suite"
```

## 3. 验收结果

启动提示中的 `output` 指向 `output/attached/16-tikv/<RunID>/` 的绝对路径。验收整个 Suite 时，同时确认退出码为 `0`、`report.json` 中的 `suite_complete` 为 `true`。只运行一个 Group 时，查看该组用例结果和清理状态。[报告与退出码](../../../docs/environment-yaml-configuration.md#报告与退出码)

跨机用例失败时，先在 `report.md` 找到对应的 Instance，再查看同目录中该实例已写出的客户端记录。例如，本专项的 `<InstanceID>-client1-events.json`、`<InstanceID>-client2-events.json` 分别记录 node16、node17 的操作。资源准备或清理失败时，按组查会话记录。[用例与资源记录的定位方法](../../../README.md#查看结果)
