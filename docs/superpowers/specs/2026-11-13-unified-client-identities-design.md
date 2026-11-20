# 统一客户端身份设计

## 目标

Environment、Suite 和 Case 只使用一套客户端名称：`client1`、`client2`、`client3`。名称表示独立客户端身份，不表示读写权限；每个客户端都可以执行读、写、重启和校验操作。

## 公开格式

Environment 在 `environment.clients.instances` 定义实例及主机或已有挂载。Group 在 `clients` 下以同名键选择实例并配置 Profile：

```yaml
environment:
  clients:
    instances:
      client1: {host: node40}
      client2: {host: node41}

groups:
  visibility:
    clients:
      client1: {profile: baseline}
      client2: {profile: baseline}
```

不接受公开的 `binding`、`writer`、`reader`、`reader2` 或固定 `client_slots` 映射。Group 客户端名必须存在于所选 Environment；缺失时直接报错，不进行同名角色回退或本机回落。

## 用例语义

旧用例 `fs1/fs2/fs3` 分别映射为 `client1/client2/client3`。仅使用 `fs1` 的用例要求 `client1`；跨客户端用例要求 `client1/client2`；三客户端用例要求 `client1/client2/client3`。Case 定义和报告使用这些逻辑名称。内部 handler 可暂时通过现有 `CaseContext.Client`、`Reader` 字段适配 client1/client2，但公开契约不得继续暴露 writer/reader。

## 拓扑

客户端主机关系由 Environment 决定。同一 Suite 可在不同 Environment 上复用：跨机环境把 client1/client2 放在不同主机，同机环境把它们放在同一主机的两个独立实例。一个 Group 执行期间拓扑固定，不自动调度或重映射。

Attached 和 Managed 使用相同客户端选择格式。Attached 实例带已有 mount；Managed 实例描述待创建客户端。现有 `client_slots` 收敛为直接客户端选择，不保留旧格式兼容。

## 校验

- Case 所需客户端必须全部出现在 Group。
- Group 中每个客户端必须存在于 Environment。
- Group 不得声明多余客户端，三客户端 Group 应只容纳确实需要三个客户端的 Case。
- 同机或跨机要求由 Case 能力校验，环境不满足时拒绝。
- YAML 顺序不参与身份推断。

