# 资源使用策略

环境登记实际资源，套件声明测试条件，框架校验明确的绑定；不自动把已有资源换成新建资源。现有 YAML、能力限制、资源锁和回收逻辑保持兼容。

`plan` JSON 的 `group_resources[].resource_policies` 与运行报告 `Groups[].resource_policies` 展示配置解析后的资源来源、目标、作用域和回收责任。Markdown 报告展示同一份策略。

这些字段是配置意图，不是运行状态证据。SKIP、准备失败的 Group 仍可能有策略记录；不能据此判断进程已经启动或资源已经回收。实际挂载见 attached_mounts，创建后的资源身份、残留和清理结果见资源日志及 Group 状态。旧报告没有策略字段时不会补造。

- 已有客户端由外部维护，框架不卸载。
- 托管客户端按 Group 准备，框架负责回收；状态不明时保留并隔离。
- 已有缓存不由框架回收；专用缓存按配置的 case/group 作用域管理。
- 已有文件系统不删除；动态文件系统只在用例成功且客户端正常关闭后删除，失败或不确定时保留。
- 新建不代表机器、磁盘、MDS 或后端存储完全独占。策略也不授予文件系统管理权限。

不改变默认资源选择，不删除角色绑定，不缩减参数矩阵。以下可选默认声明仅减少文本重复，不通过隐式资源选择改变测试目标；新 YAML 格式迁移尚未启用。

## 同一套件复用默认资源

version 3 可选 `group_defaults.resources`，用于省去各 Group 重复的缓存声明：

```yaml
group_defaults:
  resources:
    cache:
      subject:
        mode: isolated
        pool: lifecycle-tests
        scope: group
        members: [member1]
        initial_online: [member1]
groups:
  fill-read:
    clients:
      client: {profile: joint-fill}
    cases: [cache.joint_remote_fill_write_read]
```

此片段需与环境、Profile 和 run 配置组合使用，完整示例见 `configs/suites/managed/cache-client-lifecycle.yaml`。

规则只有一层：

- Group 省略 `resources` 时使用默认资源。
- Group 显式填写 `resources` 时整块替换，不按缓存名或字段深度合并。
- `resources: {}` 表示本组不采用默认资源；`resources: {cache: null}` 同样是显式替换为空，不会继承。后续仍须满足所选用例的能力要求。
- 存在 `group_defaults` 时，`resources: null` 不合法，避免将“取消”误读为“继承”。
- `group_defaults` 目前只接受 `resources`。客户端、Profile、角色和 mode 不自动填充。

默认资源在环境绑定前展开，各组得到独立副本。缓存池、成员、作用域和客户端配置继续经过原有验证。默认声明并不意味着各组共用一个动态缓存组，也不改变创建或回收次数。原始套件快照保存默认声明，EffectiveGroups 和资源使用策略保存展开后的配置。

没有 `group_defaults` 的旧配置行为保持不变。YAML 锚点、合并、未知字段和重复键仍然不受支持。
