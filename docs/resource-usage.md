# 资源使用策略

环境登记实际资源，套件声明测试条件，框架校验明确的绑定；不自动把已有资源换成新建资源。现有 YAML、能力限制、资源锁和回收逻辑保持兼容。

`plan` JSON 的 `group_resources[].resource_policies` 与运行报告 `Groups[].resource_policies` 展示配置解析后的资源来源、目标、作用域和回收责任。Markdown 报告展示同一份策略。

这些字段是配置意图，不是运行状态证据。SKIP、准备失败的 Group 仍可能有策略记录；不能据此判断进程已经启动或资源已经回收。实际挂载见 attached_mounts，创建后的资源身份、残留和清理结果见资源日志及 Group 状态。旧报告没有策略字段时不会补造。

- 已有客户端由外部维护，框架不卸载。
- 托管客户端按 Group 准备，框架负责回收；状态不明时保留并隔离。
- 已有缓存不由框架回收；专用缓存按配置的 case/group 作用域管理。
- 已有文件系统不删除；动态文件系统只在用例成功且客户端正常关闭后删除，失败或不确定时保留。
- 新建不代表机器、磁盘、MDS 或后端存储完全独占。策略也不授予文件系统管理权限。

## 环境 Profile 的缓存作用域

```yaml
version: 1
environment_profiles:
  fill:
    clients:
      client1: {profile: remote-fill-on-write}
    resources:
      cache:
        subject:
          mode: isolated
          pool: lifecycle-tests
          scope: group
          members: [member1]
          initial_online: [member1]
```

这段配置定义了一个环境 Profile。`scope: group` 表示专用缓存随执行批次回收，`scope: case` 表示每个用例单独准备和回收缓存资源。Suite 通过覆盖规则中的 `profiles: [fill]` 选择该组合，客户端使用写时填充预设 `remote-fill-on-write`。实际启动、验证和清理都记录在资源日志中。[环境 Profile 矩阵](../configs/profiles/topologies/distributed-cache.yaml) · [套件选择](../configs/suites/managed/distributed-cache/integration.yaml)

## 同一套件复用默认资源

[缓存联测](../configs/suites/managed/distributed-cache/integration.yaml)引用[分布式缓存矩阵](../configs/profiles/topologies/distributed-cache.yaml)。矩阵维护客户端角色和一致性约定。所有组合都绑定同一规格的 `subject`，因此在消费方的 v4 文件顶层声明一次。以下是资源片段。

```yaml
environment_profiles_file: ../../../profiles/topologies/distributed-cache.yaml
group_defaults:
  resources:
    cache:
      subject:
        mode: isolated
        pool: lifecycle-tests
        scope: group
        members: [member1]
        initial_online: [member1]
```

只有省略整个 `resources` 的组合才继承默认块。组合显式写 `resources` 时整块替换，`resources: {}` 关闭继承。使用 `cache_group_ref: subject` 的预设仍需有效的 `subject` 绑定。各批次分别创建和回收成员，默认值不改变缓存生命周期。其他项目直接复用该矩阵时也要提供上面的资源块。
