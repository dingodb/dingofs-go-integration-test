# 客户端参数预设

## 当前目录的作用

Managed 运行配置可在顶层 `profiles` 内联定义 Profile，也可通过 `profile_files` 引入本目录的版本 1 YAML 文件。`environment_profiles.NAME.clients.ROLE.profile` 按名称引用预设。重复名称报错，不允许覆盖；路径相对引用文件解析，目标必须在 `profiles/` 内，不支持递归引用。

当前通用预设分为：

- [client-cache-modes.yaml](client-cache-modes.yaml)：11 种缓存模式及 3 个数据一致性基线/变体，共 14 项。
- [client-metadata-cache.yaml](client-metadata-cache.yaml)：3 项元数据缓存隔离预设。

环境 Profile 矩阵也存放在此目录。Suite 用 `environment_profiles_file` 引入矩阵，矩阵内的 `environment_profiles` 将各角色绑定到对应的参数预设。历史预设已移入 [.legacy](.legacy/README.md)，不再作为活动入口维护。旧路径 `profiles/40-dingostore.yaml` 和 `profiles/metadata-cache-off.yaml` 已退役，不提供自动重定向；个人配置如仍引用旧路径，需要迁移。

`cache-mode-local-disk-cache-off-stage-off-cto` 暂未被正式 Suite 使用，保留为关闭读缓存和 stage 的诊断基线。参数相近的预设不自动合并，例如默认 writeback suffix 与显式空字符串具有不同语义。

## 环境绑定

通用 Profile 不写实际远程缓存组名，使用逻辑引用：

```yaml
# profiles/client-cache-modes.yaml 中的一个预设
profiles:
  cache-mode-remote-only-fill-true-cto:
    cache_store: none
    enable_cache: false
    enable_stage: true
    cache_group_ref: shared
    fill_group_cache: true
    vfs_data_writeback: false
```

环境文件负责映射到实际资源：

```yaml
# version: 1 环境文件中的缓存资源
cache:
  bindings:
    shared: client-gn-auto
  borrowed_groups:
    client-gn-auto:
      dingo_binary: /home/dingofs/.dingo/bin/dingo
      expected_members:
      - 10.220.32.40:50020
      - 10.220.32.41:50020
      - 10.220.32.42:50022
```

换集群时，在通过 `--environment` 选择的环境文件中把 `shared` 映射到该集群的实际组，并配置成员和工具路径。Suite 和 Profile 无需修改；外部环境完整替换绑定，不与旧环境合并。引用 `environment_file` 时，缓存绑定和借用组都在环境文件的 `cache` 下；内联 environment 的单文件配置仍使用原有顶层字段。

每个 Profile 必须在 `cache_group` 与 `cache_group_ref` 中选一个：`cache_group: ''` 表示不使用远程组；直接填写实际组名继续兼容；逻辑引用和映射目标不能为空，且映射目标必须在环境文件的 `cache.borrowed_groups`（或内联配置的 `cache_groups`）中声明。不要把 `cache_group_ref` 当作客户端参数，它在加载时解析成实际组名再写入 client.conf。

所有导入预设仍做字段与参数检查，重复名称仍报错。未被任何 Group 引用的预设无需绑定环境资源，也不会进入运行时 Profile 集合。因此只定义本地测试 Group 的配置，可以导入包含远程预设的通用库而不声明缓存组。**整份运行配置先校验，再应用 `--suite` 选择**；如果同文件其他 Group 使用远程预设，仍需提供它们的绑定。CLI 选择不会隐藏其他组的配置错误。

报告保留 Profile 来源路径及 SHA256，环境来源路径及 SHA256，以及解析后的实际 Profile 参数。Attached 复用已有客户端，不应用 Profile，也不根据这些预设修改运行参数。

迁移后文件来源哈希会变化；运行时集合不再包含完全未使用的预设，因此 `effective_profiles` / `effective_groups` 哈希也可能变化。这不表示所选客户端参数变化，比较历史报告时应对照实际使用的 Profile 字段。

通用缓存模式对应旧项目 `verify_client/cache/mode/` 的参数组合，验收边界见[缓存模式配置覆盖](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/40-cache-mode-config-coverage.md)。名称中的 CTO 不替代 Group 的一致性契约。

## 名称与关键参数

下表中的 `store/cache/stage` 对应 `cache_store`、`enable_cache`、`enable_stage`；`—` 表示空的 `cache_group`。未列出的元数据缓存字段由客户端默认值决定。完整字段以两个通用 Profile 文件为准。

前 11 个 `cache-mode-*` Profile 按以下模式命名。名称中的 `cto` 对应 `vfs_data_writeback=false`，`writeback` 对应 `true`；`fill-false` 和 `fill-true` 对应 `fill_group_cache`。这些名称沿用旧项目缓存模式用例，不代表双客户端配置组 的一致性契约。

| 名称模式 | store/cache/stage | 远程组 |
| --- | --- | --- |
| `cache-mode-local-disk-cache-{cto,writeback}` | disk/true/true | —，fill=false |
| `cache-mode-local-stage-remote-fill-{false,true}-{cto,writeback}` | disk/false/true | 逻辑引用 `shared`，fill 取名称中的值 |
| `cache-mode-no-cache` | none/false/true | —，fill=false |
| `cache-mode-remote-only-fill-{false,true}-{cto,writeback}` | none/false/true | 逻辑引用 `shared`，fill 取名称中的值 |

其余 6 个 Profile 仍保留独立参数。尤其 `cache-mode-local-disk-cache-writeback-default-suffix` 未设置 `vfs_data_writeback_suffix`，与 `cache-mode-local-disk-cache-writeback` 显式设置空字符串不同。

| Profile | store/cache/stage | 远程组 | writeback | 元数据缓存覆盖 |
| --- | --- | --- | --- | --- |
| `cache-mode-local-disk-cache-off-stage-off-cto` | disk/false/false | — | false | 默认 |
| `cache-mode-local-disk-cache-on-stage-off-cto` | disk/true/false | — | false | 默认 |
| `cache-mode-local-disk-cache-writeback-default-suffix` | disk/true/true | — | true | 默认 |
| `metadata-cache-vfs-dentry-ttl-zero` | disk/false/false | — | false | VFS dentry TTL 为 0 |
| `metadata-cache-vfs-inode-attr-ttl-zero` | disk/false/false | — | false | VFS inode 属性 TTL 为 0 |
| `metadata-cache-fuse-attr-entry-ttl-zero-readdir-off` | disk/false/false | — | false | FUSE 属性、目录项 TTL 为 0，readdir 缓存关闭 |

[`single-client-cache-modes.yaml`](../configs/suites/managed/single-client-cache-modes.yaml) 的 `integration` 在 11 种单客户端配置上各执行两个基础用例和一个缓存路径专项。缓存专项由实际生效的 Profile 字段判定适用性。同一个 Case 在名单中只登记一次。对 `cache.remote_read`，当前计划显式选择远程填充 CTO 配置，保持原验证范围。

每个 Profile 必须写出 `cache_store`（当前支持 `disk` 或 `none`）、`enable_cache`、`enable_stage`、`vfs_data_writeback`，并在 `cache_group` / `cache_group_ref` 中选一个。[独立 Managed 示例](../examples/local-managed.yaml) 仍内联定义 `test:local-read-off` 与 `test:local-read-on`；它不引用通用 Profile 文件。

`cache_dir`、`log_dir` 和前台运行方式由框架生成，不能从 YAML 覆盖。Attached 模式借用已挂载的客户端，不通过 Profile 改变它的运行参数。

这些是窄范围测试参数组合，不表示所有缓存关闭，也不证明分布式缓存命中。
启动前保存实际二进制 version/help/template，缺少必需参数则拒绝挂载。
requested、rendered 不作为 observed；启动时实际参数证据单独保存。

执行 `run` 时，框架将 YAML 中的参数写入环境 YAML 的 `work_root` 下的
`<session-id>-<role>/client.conf`，再通过 `--conf` 传给新启动的客户端。
执行 `plan` 不生成该文件。默认不读取现有部署的 `client.conf`；可通过环境 `client_base_config` 或客户端绑定 `base_config` 显式指定基础文件。基础参数低于 Profile，运行目录、前台模式等由框架覆盖。详见[组件配置文件](../docs/environment-yaml-configuration.md#组件配置文件)。
