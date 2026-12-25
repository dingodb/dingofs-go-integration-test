# 公共已有挂载测试（Attached）

16 与 40 共用 [filesystem.yaml](existing-mounts.yaml)。40 使用 node40、node41 的 `/home/dingofs/dingofs-minio-bj`。以下以 16 为例。

`client1` 使用 node16 的已有挂载，`client2` 使用 node17 的已有挂载。单端组合只用 node16，跨机组合通过两个独立挂载验证同一文件系统。[环境配置](../../environments/16-tikv.yaml) · [套件配置](existing-mounts.yaml)

## 1. 选择套件

| 要验证什么 | 命令参数 | 用例实例数 |
| --- | --- | ---: |
| 单端冒烟读写 | `--suite smoke` | 2 |
| 双端快速可见性 | `--suite quick` | 6 |
| 完整回归 | `--suite integration` | 58 |
| 只测单端基本读写和扩展属性 | `--suite integration --environment-profile single-client` | 6 |
| 只测跨机读写、目录和元数据 | `--suite integration --environment-profile cross-client` | 52 |
| 只测跨机扩展属性可见性 | `--suite integration --case xattr.cross_client_visibility` | 1 |

原 `cross-client` 的 35 项和 `supplemental` 的 17 项都使用双端挂载。新的 `cross-client` 环境组合选择两者共 52 项。原 `file-operations` 和 `inode-xattr` 中的用例可以按 Case ID 或标签筛选。[完整清单](../../../docs/generated/suite-coverage.md#attachedfilesystemyaml)

单独复测双端写入用 `--suite integration --case data.disjoint_pwrite`。截断后追加的可见性检查可分别用 `--case data.truncate_append_visibility` 和 `--case data.truncate_append_continuous_visibility`，复用 `integration` 的双端挂载。只查扩展属性用 `--suite integration --tag xattr`。需要完整验收时，使用 `--suite integration --strict-coverage`，去掉筛选参数。

远程缓存读写由 [Managed 16-tikv](../../runs/client/integration.yaml) 的 `integration` 覆盖，使用 [Managed 环境](../../environments/16-tikv.yaml)。可分别按 `--case cache.remote_read` 和 `--case data.remote_cache_overwrite_visibility` 复测。已有挂载的指标端口和用例适用性由[缓存观测测试夹具](../../../internal/config/testdata/16-tikv-remote-cache-observation.yaml)离线验证。

## 2. 预检并运行

跨机测试前，核对两台主机上的 `/home/sunjj/dingofs-minio-bj` 都是 `DingoFS:dingofs-devtest16-minio-bj` 的可写挂载，挂载根为 `/`，两端的 `dingofs-test-qa` 指向同一测试目录。此卷使用 MinIO，客户端指标端口为 `10863`。16 环境已配置 `cluster16` 锁，控制端需能访问协调节点 node16。[环境锁说明](../../../docs/environment-lock.md)

以下示例在仓库根目录执行，选择跨机扩展属性可见性用例。[构建 runner](../../../README.md#构建与查看用例)

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/filesystem/existing-mounts.yaml
env_file=configs/environments/16-tikv.yaml
case_id=xattr.cross_client_visibility

"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --config "$config" --environment "$env_file" --suite integration --case "$case_id" --describe
```

预检中，`SKIP` 会列出缺少的能力或角色，`BLOCKED` 会给出阻塞原因。本例应看到 1 项 `READY`，随后在同一终端执行测试。

```bash
"$runner" run --config "$config" --environment "$env_file" --suite integration --case "$case_id"
```

## 3. 验收结果

启动提示中的 `output` 指向 `output/runs/<RunID>/` 的绝对路径。验收整个 Suite 时，同时确认退出码为 `0`、`report.json` 中的 `suite_complete` 为 `true`。单项排查可使用 `--suite integration --case <Case ID>`，按实例和步骤查看操作证据。[报告与退出码](../../../docs/environment-yaml-configuration.md#报告与退出码)

跨机用例失败时，先在 `report.md` 找到对应的 Instance，再查看同目录中该实例已写出的客户端记录。例如，本专项的 `<InstanceID>-client1-events.json`、`<InstanceID>-client2-events.json` 分别记录 node16、node17 的操作。资源准备或清理失败时，按组查会话记录。[用例与资源记录的定位方法](../../../README.md#查看结果)
