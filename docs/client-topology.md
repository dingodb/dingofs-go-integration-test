# 客户端身份与拓扑

环境、Suite 和用例统一使用 `client1/client2/client3`。名称表示同一个客户端身份，不表示只读或只写职责；具体操作由用例步骤决定。

不再支持 `binding`、`writer/reader/reader2` 客户端键或 `client_slots`。Group 中声明的每个客户端必须在所选 Environment 的 `environment.clients.instances` 中存在。

```yaml
# environment
environment:
  mode: attached
  driver: dingofs
  hosts:
    node-a: {address: tester@node-a}
    node-b: {address: tester@node-b}
  clients:
    instances:
      client1: {host: node-a, mount: /mnt/testfs}
      client2: {host: node-b, mount: /mnt/testfs}
```

```yaml
# suite
groups:
  visibility:
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
```

Attached 实例引用已有挂载；Managed 实例描述框架要创建和回收的客户端，并从 `clients.settings` 继承程序、工作目录、端口范围和生命周期配置。

## 拓扑表达

- 跨主机双客户端：`client1` 和 `client2` 指向不同 host。
- 同主机双客户端：二者指向同一 host，但仍是两个独立客户端挂载。
- 单客户端读写：Group 只声明 `client1`，同一客户端完成用例中的读写。
- 三客户端：连续声明 `client1/client2/client3`。

主机关系属于 Environment。同一 Suite 若既包含同主机要求又包含跨主机要求，应拆分入口并分别选择拓扑环境。当前 `mount_subdir` 使用 `40-dingostore-same-host.yaml`；40 集群常规跨节点场景使用 `40-dingostore.yaml`。

16 TiKV Attached 共用 attached/16-tikv.yaml 和环境 16-tikv.yaml。tikv-local 使用 node16，tikv-cross-node 和 cross-node-recheck 使用 node16/node17，attached-regression 顺序执行完整清单。[Suite 成员与实例数](generated/suite-coverage.md)

## 执行校验

多客户端必须挂载同一 DingoFS 文件系统和 root。同一主机上的客户端不能共享挂载 ID、设备或挂载点；不同主机允许路径和数值挂载 ID 相同。`cross_host_permissions` 只允许用于实际跨主机的 Group。

Managed 远端客户端由 SSH helper 管理启动、就绪检查、停止和清理。资源状态不明时保留并隔离，不把 SSH、启动或挂载错误降级为 SKIP。

完整示例见 [环境清单](../examples/topology/environment.yaml) 和 [Suite](../examples/topology/suite.yaml)。
