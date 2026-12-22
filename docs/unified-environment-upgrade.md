# 已有环境、统一升级与客户端挂载

40 集群可选用 [v4 服务端版本核验与 MDS 升级](server-preparation.md)。普通回归默认复用现有服务端。

框架面向已经部署的 DingoFS 环境。环境包含服务端、分布式缓存和客户端；升级时统一管理这些组件的目标版本组合。Attached / Managed 仅决定测试阶段客户端的所有权。框架不创建、销毁、降级或回收集群。

## 不升级：开发自测与日常回归

```bash
dingofs-test-runner run --mount /mnt/dingofs --case data.overwrite

env_file=configs/environments/40-dingofs-DingoStore.yaml
dingofs-test-runner validate --environment "$env_file"
dingofs-test-runner suites list --config configs/suites/filesystem/existing-mounts.yaml
dingofs-test-runner plan --summary --environment "$env_file" --case data.overwrite --profile single-client
dingofs-test-runner plan --summary --environment "$env_file" --case data.overwrite --profile single.no-cache.stage-off
```

先修改环境示例里的路径和集群信息。`--mount --case` 仅支持已有单客户端能够执行的用例；双端或生命周期用例需要配置 Group。省略 --case 保持 fs.smoke。validate 只检查配置，不运行 helper、不连接 MDS、不调用升级工具；groups/suites list 只解析结构和成员关系，不要求环境绑定完整。

`--environment FILE` 支持仓库外个人文件，相对路径以当前工作目录解析。它在加载旧 environment_file 之前替换环境和 cache_groups，所以旧引用不存在也不会阻止切换。新通用套件可以不内联环境，但执行和 validate 必须提供 --environment。已有配置及旧引用规则不变。

本页的升级示例沿用版本 1 的环境文件。日常集群使用 [v4 公共清单](../configs/environments/README.md)，服务端升级见上方 v4 文档。下方 `preparation` 仅适用于旧版清单。版本 1 的 `clients.instances` 保存具体端点；Group 使用相同的 `client1/client2/client3` 名称选择客户端，不接受 `binding`。Attached 的 mount/host/helper/SSH 字段来自环境，Profile 由 Group 为各客户端指定。Group.mode 覆盖环境默认 mode，每个 Group 只采用一种模式。有 preparation 时，同一客户端对应的 running/prepared 状态必须满足所选模式；升级示例因此单独使用 Attached Suite。

当前 Managed 支持本机与 SSH 远端生命周期管理，远端需要与控制端协议一致的 helper；Attached 继续用于已有挂载。环境绑定的 dummy_server_port 可由顺序执行的多个 Group 复用，同组不能冲突；组清理失败或隔离后不继续后续组。旧 Group 内直接声明端口的全局唯一要求保持不变。

## 可选统一升级

```bash
# env_file 需指向声明了 preparation 的私有清单，挂载和组件标识必须与现场相符
env_file=/path/to/upgrade-environment.yaml
# 离线检查，包括升级清单与客户端位置绑定
dingofs-test-runner validate --config configs/suites/filesystem/existing-mounts.yaml --environment "$env_file"

# 只读 inspect；不会升级，挂载检查标记为 PENDING_UPGRADE
dingofs-test-runner plan --config configs/suites/filesystem/existing-mounts.yaml --environment "$env_file" --suite smoke --upgrade

# 显式执行升级并运行测试
dingofs-test-runner run --config configs/suites/filesystem/existing-mounts.yaml --environment "$env_file" --suite smoke --upgrade
```

upgrade-environment.yaml 是接口示例，适配器程序不会由框架自动安装；可使用仓库内 `tools/dingofs_environment_adapter.py` 包装已有探测和升级命令，也可自行实现下述协议。不能直接将不支持 JSON 协议的 dingo 命令作为 adapter。没有 preparation 的旧环境不探测组件版本，也不能使用 --upgrade。

有 preparation 但没有 --upgrade 时，只 inspect 并要求清单完整、组件健康。当前版本不必等于目标版本，因此配置升级目标不会隐式触发升级。`run --upgrade` 执行 inspect → upgrade → inspect，全部目标版本符合后才进入客户端准备。目标应填写不可变的精确版本，不应使用 main/latest 作为版本证明。

升级作用于 preparation.components 的完整清单，不因选择某个测试 Group 而缩小范围。每个节点上的服务端、缓存成员和已有客户端都应逐项列举；框架不自动发现或重启共享集群上的其他客户端。动态客户端只需要列举程序准备项。适配器负责服务端/缓存/已有客户端的升级顺序、缓存数据处理、必要的卸载和重新挂载，不自动回滚。

使用 preparation 时，所有 Group 客户端都必须通过 component_id 关联一个 client 项。Attached 对应 running，清单 mount/host 必须与测试端点相同；Managed 对应 prepared，清单 binary 必须与最终执行的 client_binary 相同，禁止通过 Group 覆盖运行另一路径。component_id 是清单身份，不是自动资源发现。

`preparation.timeout` 为每次工具调用预算，默认 10m，最大 1h；`run.timeout`/--timeout 是环境准备完成后的测试预算。plan 的 inspect 使用 plan 总超时约束。不升级的已有挂载仍不会被测试生命周期卸载或重启；选择升级时，由显式升级适配器处理清单里的已有客户端，随后框架重新探测挂载。

## 适配器协议 version 1

adapter 为可执行程序绝对路径及参数的数组，直接 exec，不做 shell 插值。每次调用 stdin 接收一个 JSON 文档，stdout 只能返回一个 JSON 文档，日志写 stderr。请求、stdout、stderr 分别最多 1 MiB。超时/取消及主进程结束后，框架终止本地进程组的残留子进程；远端动作的取消、同步完成、分布式互斥由适配器负责。适配器不得将升级任务放到脱离进程组的后台然后提前返回。

请求示例：

```json
{
  "version": 1,
  "action": "inspect",
  "cluster_id": "my-existing-cluster",
  "components": [
    {"id": "mds-1", "kind": "server", "target_version": "server-exact-commit"},
    {"id": "cache-1", "kind": "cache", "target_version": "cache-exact-commit"},
    {"id": "existing-client", "kind": "client", "target_version": "client-exact-commit", "client_state": "running", "mount": "/mnt/dingofs"},
    {"id": "client-package", "kind": "client", "target_version": "client-exact-commit", "client_state": "prepared", "binary": "/opt/dingofs/dingo-client"}
  ]
}
```

`action` 为 inspect 或 upgrade。inspect 必须只读且返回实际观测，不能直接回显目标版本；upgrade 按清单升级并同步等待，成功后返回相同结构的观测，框架随后会独立再调用 inspect。非零退出表示失败，框架仍尝试 inspect 保存部分升级状态；用户取消时不启动后续调用。

响应示例：

```json
{
  "version": 1,
  "cluster_id": "my-existing-cluster",
  "components": [
    {"id": "mds-1", "version": "server-exact-commit", "healthy": true},
    {"id": "cache-1", "version": "cache-exact-commit", "healthy": true},
    {"id": "existing-client", "version": "client-exact-commit", "healthy": true, "state": "running", "mount": "/mnt/dingofs", "runtime_id": "host-boot-id:pid:start-token:mount-id"},
    {"id": "client-package", "version": "client-exact-commit", "healthy": true, "state": "prepared", "binary": "/opt/dingofs/dingo-client"}
  ]
}
```

host、binary、mount 必须与请求中的客户端位置一致（未指定为本机/空值），版本和健康状态必须来自实际对象。running 必须检查当前运行的进程，runtime_id 不得只使用可复用的 PID；版本改变而运行身份不变会被拒绝。prepared 只证明对应路径的程序已准备好，不能替代已有挂载进程升级成功。框架验证适配器的证据一致性，但不具备对任意外部工具证明真实性的能力；包装器需要现场验收。

## 仓库内命令适配器

`tools/dingofs_environment_adapter.py` 使用 Python 3 标准库，将明确的命令清单接入上述协议：

```yaml
environment:
  preparation:
    cluster_id: my-existing-cluster
    adapter: [/usr/bin/python3, /opt/dingofs-test/dingofs_environment_adapter.py, --inventory, /etc/dingofs-test/inventory.json]
    timeout: 20m
    components: # 与 inventory.json 中各项 spec 完全一致
```

inventory 的结构如下（命令和版本均为占位值）：

```json
{
  "version": 1,
  "cluster_id": "my-existing-cluster",
  "timeout_seconds": 900,
  "lock_file": "/var/lock/my-cluster-upgrade.lock",
  "journal_file": "/var/log/dingofs-test/my-cluster-upgrade.jsonl",
  "components": [
    {
      "spec": {"id": "mds-1", "kind": "server", "target_version": "abcdef0"},
      "inspect_argv": ["/opt/cluster-tools/inspect-mds", "mds-1"]
    }
  ],
  "upgrade_steps": [
    {"name": "upgrade-mds", "argv": ["/opt/cluster-tools/upgrade-mds", "abcdef0"]}
  ]
}
```

inspect_argv 每次返回一个 ComponentState JSON；upgrade_steps 的 stdout 不作为版本证明，全部步骤结束后重新逐项探测。适配器要求请求与 inventory 完全一致，拒绝缩减清单、改变位置或目标版本；失败立即停止，并将命令意图、结果、stderr 和最终观测写入 journal，逐条 fsync。journal 可能含现场路径和命令诊断，应按环境配置管理访问权限，勿把密码直接放入 argv。

inspect 和 upgrade 使用同一 flock。所有调用必须通过同一控制节点和锁文件；这不是跨控制节点的分布式锁。适配器总超时应短于 preparation.timeout。正常取消通过 SIGTERM 清理其本地命令进程组；远端 SSH 中断不能证明远端操作已撤销，重试前必须重新探测现场。

`tools/dingofs_node_tool.py` 是当前 DingoFS 部署布局的节点工具，提供 inspect、restart、server-upgrade 三个动作，第二个参数为经过核对的资源 JSON。它不是通用自动发现器：服务端需要明确容器名、运行用户和端口；缓存/已有客户端需要程序白名单、配置和启动脚本路径、MDS/缓存组或挂载信息。客户端版本从 `/proc/PID/exe --version` 读取，身份由 boot ID、PID、启动时刻及挂载 ID 组成。缓存重启保留成员 UUID、原配置和数据目录；已有客户端只普通卸载，繁忙时停止。更新独立的新程序路径，并备份启动脚本。

服务端动作校验当前选中集群、拓扑内容哈希以及已提交拓扑的一致性，只改 DingoFS 镜像字段；使用 `dingo config commit ... -f` 和 `dingo cluster upgrade --role mds --local -f`。执行前需准备所有目标镜像和程序，核实资源清单与启动脚本。节点工具需要读取进程身份和卸载权限，容器操作以明确的部署用户执行。不同版本布局、启动参数或配置格式应先补适配和现场只读验证，不能套用示例路径。

## 报告与边界

report.json 的 preparation 独立记录 keep/upgrade、完整清单、before/after、工具调用时间/耗时/stderr、错误。配置或选择错误在调用适配器前阻断。升级失败和客户端准备失败属于执行错误（退出码 2），不是用例断言 FAIL；失败后仍输出 report.json/junit.xml 路径。升级成功后才重新探测 Attached 或启动 Managed。

有效 Group（含 Attached 绑定）及环境来源哈希写入报告。命令退出码为 0 不代表 `plan --upgrade` 已准备好挂载；此时 PENDING_UPGRADE 明确表示升级后条件尚未检查。原普通 Managed plan 的 READY 仍仅表示二进制/模板等已有探测通过，不保证 MDS、文件系统存在或实际挂载成功。

这套流程验证升级后的环境。升级期间持续读写、混合版本兼容性、失败回滚仍需专门用例，不能由升级后回归代替。测试完成只清理本次数据和自有动态客户端，保留集群与升级后的组件版本。
