# 客户端身份与拓扑

Group 从 `client1` 开始连续编号，每个编号对应环境中的同名客户端实例。写入、读取或观察由用例步骤分配，同一客户端可承担多项操作。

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
version: 4
environment_profiles:
  pair:
    clients:
      client1: {}
      client2: {}
suites:
  integration:
    coverage_rules:
      - profiles: all
        cases: [data.overwrite_visibility]
```

Attached 实例引用已有挂载；Managed 实例描述框架要创建和回收的客户端，并从 `clients.settings` 继承程序、工作目录、端口范围和生命周期配置。

## 拓扑表达

- 跨主机双客户端：`client1` 和 `client2` 指向不同 host。
- 同主机双客户端：二者指向同一 host，但仍是两个独立客户端挂载。
- 单客户端读写：Group 只声明 `client1`，同一客户端完成用例中的读写。
- 一写多读：例如 `data.multi_reader_visibility` 至少使用 `client1`、`client2`、`client3`，可继续声明 `client4` 等独立读端。

主机关系属于 Environment。同一 Suite 若既包含同主机要求又包含跨主机要求，应拆分入口并分别选择拓扑环境。当前 `mount_subdir` 使用 `40-dingostore-same-host.yaml`；40 集群常规跨节点场景使用 `40-dingostore.yaml`。

16 TiKV Attached 的 `single-client` 环境组合在 node16 上运行，`cross-client` 使用 node16、node17 两台主机。`integration` 串行执行该配置的完整清单。[Suite 配置](../configs/suites/attached/16-tikv.yaml) · [环境实例](../configs/environments/16-tikv.yaml) · [Suite 成员与实例数](generated/suite-coverage.md)

## 执行校验

常规多客户端用例核对 DingoFS 的文件系统来源和挂载根，并要求每个实例拥有独立挂载。同一主机上的实例须使用不同的挂载 ID、设备和挂载点；不同主机可以使用相同的路径或数值挂载 ID。显式设置 `cross_host_permissions` 时，框架还检查实际主机标识，至少须有两台不同主机。

Managed 的子目录挂载专项通过 `subdir_source_role` 和 `subdir` 声明映射。例如 `subdir-nested` 先由 `client1` 准备 `nested/scope` 子树，再由 `client2` 将该子树作为自己的挂载入口。[子目录专项配置](../configs/suites/managed/filesystem-management.yaml)

Managed 远端客户端由 SSH helper 管理启动、就绪检查、停止和清理。资源状态不明时保留并隔离，不把 SSH、启动或挂载错误降级为 SKIP。

完整示例见 [环境清单](../examples/topology/environment.yaml) 和 [Suite](../examples/topology/suite.yaml)。
