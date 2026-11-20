# 独立 Profile 文件设计

## 目标

将多个 Managed 环境 YAML 中重复、稳定的客户端参数组合提取到 `profiles/`，同时保留环境专属或临时实验的内联 Profile。环境 YAML 仍是测试入口，`clients.*.profile` 仍按名称引用 Profile。

## 配置格式

环境 YAML 新增可选的顶层 `profile_files` 字符串数组。每个路径相对于环境 YAML 所在目录解析，示例：

```yaml
profile_files:
  - ../../profiles/metadata-cache-off.yaml
profiles:
  experiment-only:
    cache_store: disk
    enable_cache: false
    enable_stage: false
    cache_group: ""
    vfs_data_writeback: false
```

被引用文件采用单文档 YAML，结构为 `version: 1` 和 `profiles:` 映射。其字段与现有内联 Profile 完全一致。第一批提取 `baseline`、`reader-metadata-off` 等在多个 40 集群配置中重复的组合。依赖特定缓存组的 `remote-cache-fill` 暂时保留内联。

## 加载与校验

CLI 使用带环境 YAML 路径的加载入口；现有 `Load(io.Reader)` 保持纯内容解析，只支持内联 Profile。外部文件先按声明顺序读取，再与内联 Profile 合并，最后进入现有的 Profile、缓存组及客户端引用校验。所有来源的 Profile 名称必须唯一；重名直接报错，不允许覆盖。

路径必须是相对路径，解析后的文件必须位于当前配置仓库的 `profiles/` 目录内；拒绝绝对路径、目录穿越和符号链接逃逸。拒绝缺失文件、多文档、重复键、未知字段、空 Profile 映射以及递归引用。每个外部文件和环境 YAML 都受现有的 1 MiB 文件大小限制。

`cache_group` 仍引用环境 YAML 的 `cache_groups`。文件只定义客户端参数，不包括 MDS、二进制路径、运行工作目录或缓存组成员。附加模式仍不支持 Profile。

## 运行和证据

解析后的 `environment.ProfileSpec` 和现有渲染流程保持不变。运行时继续生成每个客户端的 `client.conf`。报告和配置签名应依据最终有效参数；记录 Profile 文件相对路径与内容摘要，以便追溯来源。`plan` 不生成客户端配置文件。

## 迁移与验证

先迁移重复的 40 集群 `baseline` / `reader-metadata-off` 配置；其他 Profile 保持内联。更新示例和 `profiles/README.md`，说明引用规则。增加加载测试覆盖正常引用、内联混用、重名、缺失文件、越界路径、未知字段和缓存组引用；运行现有配置及 runner 测试，确认生成的有效参数与迁移前一致。
