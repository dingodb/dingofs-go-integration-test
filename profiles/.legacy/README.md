# 历史客户端预设

此目录用于查阅历史配置，不作为新套件的预设入口。两份 YAML 从 profiles 根目录原样迁入，参数和名称未修改。

| 历史文件 | 当前替代方式 |
|---|---|
| [40-dingostore.yaml](40-dingostore.yaml) | 使用 ../client-cache-modes.yaml 和 ../client-metadata-cache.yaml；远程缓存通过环境的 cache_group_bindings.shared 绑定 |
| [metadata-cache-off.yaml](metadata-cache-off.yaml) | baseline 对应通用的 cache-mode-local-disk-cache-off-stage-off-cto；reader-metadata-off 是独有的多层元数据缓存全部关闭组合，保留用于历史对照 |

40-dingostore.yaml 的 17 项在 shared 绑定为 client-gn-auto 后，与两份通用文件的 17 项参数一致；它仍硬编码历史缓存组名，不能直接当作跨集群通用预设。

旧的 profiles/40-dingostore.yaml、profiles/metadata-cache-off.yaml 路径已退役。仓库 configs/.legacy 中的引用已更新为当前位置；历史配置本身仍可能使用旧格式或失效的环境相对路径，这次归档不将它们恢复为运行入口。

历史验收报告、输入快照和当时的设计/实施记录保持原样，其中的旧路径和来源哈希用于追溯当时的运行，不代表当前可执行配置。正式入口见 configs/suites 和 profiles/README.md。
