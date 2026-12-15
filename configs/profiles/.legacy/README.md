# 历史客户端预设

此目录用于查阅历史配置，不作为新套件的预设入口。两份 YAML 从 profiles 根目录原样迁入，参数和名称未修改。

| 历史文件 | 当前替代方式 |
|---|---|
| [40-dingostore.yaml](40-dingostore.yaml) | 按需选择 [local](../clients/local.yaml)、[remote-shared](../clients/remote-shared.yaml) 和 [metadata](../clients/metadata.yaml)。远程缓存通过环境的 `remote_cache.bindings.shared` 绑定 |
| [metadata-cache-off.yaml](metadata-cache-off.yaml) | `baseline` 的磁盘对照参数见[个人配置迁移说明](../README.md#客户端预设迁移)。`reader-metadata-off` 同时关闭多层元数据缓存，保留用于历史对照 |

`40-dingostore.yaml` 固定使用历史缓存组名 `client-gn-auto`。跨集群运行时请通过环境文件绑定共享组。

旧的 profiles/40-dingostore.yaml、profiles/metadata-cache-off.yaml 路径已退役。仓库 configs/.legacy 中的引用已更新为当前位置；历史配置本身仍可能使用旧格式或失效的环境相对路径，这次归档不将它们恢复为运行入口。

历史验收报告、输入快照和当时的设计/实施记录保持原样，其中的旧路径和来源哈希用于追溯当时的运行，不代表当前可执行配置。正式入口见 [Suite](../../suites/README.md) 和 [Profile](../README.md)。
