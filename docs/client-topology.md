# 客户端身份与拓扑

Group 从 `client1` 开始连续编号，已有挂载按同名角色绑定，动态客户端按套件需求分配。写入、读取或观察由用例步骤分配，同一客户端可承担多项操作。

不再支持 `binding`、`writer/reader/reader2` 客户端键或 `client_slots`。公共清单在 `attached.clients` 登记挂载，在 `managed.hosts` 登记动态客户端主机。旧版环境使用 `clients.instances`。

```yaml
version: 3
environment:
  id: example
  driver: dingofs
  hosts:
    node-a: {address: tester@node-a}
    node-b: {address: tester@node-b}
  attached:
    expected_mount: {source: "DingoFS:testfs", root: /}
    clients:
      client1: {host: node-a, mount: /mnt/testfs}
      client2: {host: node-b, mount: /mnt/testfs}
```

```yaml
# suite
version: 4
environment_profiles:
  pair:
    mode: attached
    clients:
      client1: {}
      client2: {}
suites:
  integration:
    matrix:
      - profiles: all
        cases: [data.overwrite_visibility]
```

Attached 实例引用已有挂载。Managed 实例从 `managed` 继承程序、工作根、端口范围和生命周期配置，由框架创建和回收。两者共用 `environment.cleanup_timeout`。

## 拓扑表达

- 跨主机双客户端：`client1` 和 `client2` 指向不同 host。
- 同主机双客户端：二者指向同一 host，但仍是两个独立客户端挂载。
- 单客户端读写：Group 只声明 `client1`，同一客户端完成用例中的读写。
- 一写多读：例如 `data.multi_reader_visibility` 至少使用 `client1`、`client2`、`client3`，可继续声明 `client4` 等独立读端。

默认由 clientN 使用 `managed.hosts` 的第 N 个主机。需要同机时，在套件顶层指定 `client_placement: same-host`，各角色都落在第一个节点。普通跨机、同机子目录和节点本地专项共用 [40 公共清单](../configs/environments/40-dingofs-DingoStore.yaml)。节点本地执行还需要 [Run 路由](full-regression.md)。

16-TiKV Attached 的 `single-client` 环境组合在 node16 上运行，`cross-client` 使用 node16、node17 两台主机。`integration` 串行执行该配置的完整清单。[Suite 配置](../configs/suites/filesystem/existing-mounts.yaml) · [环境实例](../configs/environments/16-TiKV.yaml) · [Suite 成员与实例数](generated/suite-coverage.md)

## 执行校验

常规多客户端用例核对 DingoFS 的文件系统来源和挂载根，并要求每个实例拥有独立挂载。同一主机上的实例须使用不同的挂载 ID、设备和挂载点；不同主机可以使用相同的路径或数值挂载 ID。显式设置 `cross_host_permissions` 时，框架还检查实际主机标识，至少须有两台不同主机。

Managed 的子目录挂载专项通过 `subdir_source_role` 和 `subdir` 声明映射。例如 `subdir-nested` 先由 `client1` 准备 `nested/scope` 子树，再由 `client2` 将该子树作为自己的挂载入口。[子目录专项配置](../configs/suites/management/subdir.yaml)

Managed 远端客户端由 SSH helper 管理启动、就绪检查、停止和清理。资源状态不明时保留并隔离，不把 SSH、启动或挂载错误降级为 SKIP。

完整示例见 [环境清单](../configs/environments/40-dingofs-DingoStore.yaml) 和 [Suite](../configs/suites/consistency/multi-reader.yaml)。
