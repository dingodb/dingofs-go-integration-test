# 统一环境配置结构

## 意图与范围

Attached 和 Managed 使用相同资源层级，模式仅决定字段约束和资源生命周期。用户已选择统一结构，并明确不保留旧格式。

所有环境资源归入 environment。运行配置内联 environment 和外部环境文件使用相同结构；groups、suites、profiles、run 继续描述测试与执行。

```yaml
environment:
  id: example
  mode: attached
  driver: dingofs
  hosts:
    node1: {address: tester@node1}
  clients:
    settings:
      lifecycle: {cleanup_timeout: 5m}
    instances:
      client1: {host: node1, mount: /mnt/dingofs}
  client_slots:
    single:
      clients: {client: client1}
  remote_cache:
    bindings: {}
    borrowed_groups: {}
    isolated_pools: {}
```

Managed 使用同一 clients.settings 和 clients.instances；公共程序、工作目录、runtime、base_config、remote_helper 和 lifecycle 放在 settings，具体实例放在 instances。filesystem、mds、dingo_binary、id、lock 等环境属性保持在 environment 内。preparation 也归入 environment，保持原执行语义。

## 方案比较

1. 资源统一收进 environment：用户选择的方向，环境边界清楚，内联与外部文件一致。
2. 资源全部放顶层，environment 仅保留元信息：可统一，但割裂环境整体。
3. 仅整理文档：不能消除结构差异。

## 格式与迁移

只接受新格式，不提供兼容别名或静默转换。拒绝顶层 hosts、clients、client_slots、remote_cache 及旧缓存声明；拒绝 environment.clients.mounts、clients 下直接声明默认参数及旧 environment 客户端参数。错误应指明新位置。

## 客户端公共配置命名修订

`environment.clients.defaults` 改为 `environment.clients.settings`。`defaults` 会暗示所有字段都支持实例级覆盖，但当前只有部分客户端字段可覆盖，`runtime` 和 `lifecycle` 是客户端集合的公共设置，因此 `settings` 更准确。

考虑过 `common`、把字段直接平铺在 `clients` 下，以及 `settings`。`common` 仍容易暗示统一继承，平铺会把设置与 `instances` 混在一起；采用 `settings`，保留清晰分组且不承诺覆盖规则。不保留 `defaults` 兼容，错误明确提示迁移到 `environment.clients.settings`。本修订只改变公开 YAML 名称，不改变解析后的运行配置和执行行为。

## 40 Managed 远端客户端拓扑

40 环境从控制机通过 SSH 启动 Managed 客户端，不再隐含运行器位于 node40。`environment.hosts` 声明 `node40`、`node41`、`node42`，地址分别为 `dingofs@10.220.32.40`、`dingofs@10.220.32.41`、`dingofs@10.220.32.42`；`environment.clients.instances` 使用同名角色自动绑定：`client` 和 `writer` 位于 node40，`reader` 位于 node41，`reader2` 位于 node42。公共程序、工作目录、runtime 和 lifecycle 继续来自 `clients.settings`。

考虑过在每个 Group 显式写 `binding`、使用 `client_slots` 候选池，以及环境中声明同名实例。逐组 binding 重复且容易遗漏；slots 适合调度候选而不是固定角色拓扑；采用同名实例能让现有 Suite 无改动地自动绑定。此次只改变 Managed 客户端位置，不迁移 remote-cache 节点。

缓存公开格式统一为 environment.remote_cache 的 bindings、borrowed_groups、isolated_pools。旧 cache、cache_groups、cache_group_bindings、cache_nodes、cache_pools 等入口迁移到该结构；内部运行时模型可复用。

迁移当前可执行 configs、examples、测试夹具、配置生成工具与相关文档。历史报告、证据快照及明确废弃的 legacy 文件保留原文，不视为当前输入。运行配置版本保持 3；独立环境文件版本规则不借本次调整扩大变更。

## 验证

覆盖 Attached/Managed、内联/外部环境四种组合，以及主机绑定、客户端槽位、缓存绑定和 preparation。负例验证旧格式被拒绝、未知字段不被吞掉。运行相关 Go/Python 测试和仓库现有配置校验；不连接真实集群或启停服务。

## 实施边界

资源启停、绑定优先级、权限与环境锁行为保持现有语义。本次更改公开配置层级，不引入新部署能力。实现时检查所有加载入口，避免仅迁移外部环境文件。
