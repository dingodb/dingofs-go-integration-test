# 多集群 MDS 版本核验与升级

Runner 可以在同一次环境独占期间检查指定集群的服务端、按需升级 MDS、运行 Smoke 并回收本次创建的客户端。**普通测试不传 `--server-inventory`，原有执行方式保持不变。** 本入口复用已有文件系统。不清库、不重建集群、不升级缓存或常驻客户端。

## 如何选入口

| 入口 | 行为 |
|---|---|
| `plan --summary` 或 `plan --dry-run` | 离线解析目标和测试组合，不申请环境锁，不启动适配器 |
| `plan --server-inventory FILE` | 加锁核验全部 MDS 实例，版本必须与清单一致，随后执行原有在线预检 |
| `plan --server-inventory FILE --upgrade` | 加锁只读核验现状，允许版本不同。用例标记为 PENDING_UPGRADE，不启动升级 |
| `run --server-inventory FILE` | 严格核验版本和健康状态，通过后才启动测试 |
| `run --server-inventory FILE --upgrade` | 需要含升级步骤的受信清单。版本全部一致时跳过升级，否则执行一次升级并复检，成功后开始测试 |

只支持显式传入环境、由一个 Runner 持有一份租约的 managed 场景。已验证的入口是单 Suite 与 v1 单环境 Run。多环境序列、发布编排、已有挂载、开发自测、自动恢复和失败重放不使用这条升级路径。16 的串行回归含已有挂载和动态客户端两次执行，仍按原方式使用。

## 选择集群和环境

部署清单的 `name` 同时作为环境 ID 和集群 ID。生成的服务端清单中，`binding.environment_id`、`binding.cluster_id` 和顶层 `cluster_id` 都使用该值。切换到新版本后请重新生成旧的服务端清单。同一站点的不同部署继续共用物理锁。

`--cluster` 选择[服务端预设](../configs/deployments/)，省略时沿用 `40-dingofs`。`--environment` 选择 Runner 的 v4 环境，下表路径相对 `configs/environments/`。两个参数必须配对。Runner 会校验物理环境、部署身份、拓扑、全部端点以及已有卷。

| --cluster | --environment 文件 | 受管集群 | 部署账号 | 每台 MDS 端口 | 已有卷 |
|---|---|---|---|---|---|
| `16` | [managed/16-DingoStore.yaml](../configs/environments/managed/16-DingoStore.yaml) | `mdsv2_cluster` | root | 6900 | dingofs-main-auto |
| `16-dingofs` | [managed/16-dingofs-DingoStore.yaml](../configs/environments/managed/16-dingofs-DingoStore.yaml) | `mdsv2_cluster_dingofs` | dingofs | 16900 | dingofs-main-auto |
| `16-tikv` | [16-TiKV.yaml](../configs/environments/16-TiKV.yaml) | `mds-tikv` | root | 6910, 6911, 6912 | dingofs-devtest16-minio |
| `40` | [managed/40-DingoStore.yaml](../configs/environments/managed/40-DingoStore.yaml) | `mdsv2-cluster` | root | 6940 | dingofs-main-auto |
| `40-tikv` | [managed/40-TiKV.yaml](../configs/environments/managed/40-TiKV.yaml) | `mds-tikv` | root | 16940 | dingofs-main-auto |
| `40-dingofs` | [40-dingofs-DingoStore.yaml](../configs/environments/40-dingofs-DingoStore.yaml) | `v5.1` | dingofs | 26900 | dingofs-main-auto |
| `40-dingofs-tikv` | [managed/40-dingofs-TiKV.yaml](../configs/environments/managed/40-dingofs-TiKV.yaml) | `mds-tikv` | dingofs | 26100 | dingofs-main-auto |
| `79-rocky` | [managed/79-rocky-DingoStore.yaml](../configs/environments/managed/79-rocky-DingoStore.yaml) | `rocky-main` | rocky | 6900 | dingofs-main-auto |
| `79-rocky-tikv` | [managed/79-rocky-TiKV.yaml](../configs/environments/managed/79-rocky-TiKV.yaml) | `rocky-tikv` | rocky | 26900 | dingofs-tikv-auto |
| `db-dingofs` | [managed/db-dingofs-DingoStore.yaml](../configs/environments/managed/db-dingofs-DingoStore.yaml) | `v5.1` | dingofs | 6900, 6901, 6902 | dingofs-main-auto |
| `db-dingofs-tikv` | [managed/db-dingofs-TiKV.yaml](../configs/environments/managed/db-dingofs-TiKV.yaml) | `mds-tikv` | dingofs | 6910, 6911, 6912 | dingofs-tikv-auto |

- `16-tikv-rdma` 是 `16-tikv` 的服务端别名，共用 9 个 MDS。选择别名不会启用客户端 RDMA。16-TiKV 的环境和缓存池标识均为 `16-tikv`。29 和 29 TiKV 均未接入。
- 同一物理集群的变体共用环境独占锁。将同一站点的清单放在同一目录，适配器也会共用文件锁。新建的 `managed/` 环境只配置动态客户端和已有卷，不包含常驻挂载与缓存池。
- 预设中的卷名是测试目标。在线核验须确认该卷存在，且部署账号当前选中的受管集群与表格一致。探测不自动切换或创建卷。若要改用其他测试卷，同步更新受信预设和 Runner 环境并重新生成清单。不要借用不明用途的业务卷。

## 控制端准备

- SSH 使用密钥或 agent，需要已知主机密钥。登录用户和部署用户不同的节点需要支持 `sudo -n -u <部署用户> -H`。79 通过登录网 SSH，在服务网验证 MDS 地址。预设里的 `ssh_identity` 用于部署与探测，Runner 的 SSH 连接还需在本地 OpenSSH 中配置对应密钥。
- 每台节点需要 Python 3 和对应的 Docker 或 Podman。多副本节点需要 `ss -lntp` 和容器 `top` 能看到主机 PID，端口与容器必须一一对应。控制节点还需 PyYAML、dingo 管理程序和卷查询工具。40-dingofs 额外核对固定的绑定目录和依赖镜像，其他环境从控制节点的拓扑解析目录、实例数与依赖。
- 16-TiKV 和 DB 需要部署工具支持 `replicas` 及 `service_replica_sequence` 展开，79 需要支持从 `@sha256` 镜像升级到指定提交标签。同步更新相邻项目的 `deployment/inventory.py` 和 `deployment/remote.py`。使用其他版本前核对这些能力。
- 控制端使用 Python 3.9+、PyYAML 和 /usr/bin/python3。复用相邻 Python 项目的完整 deployment 工具包，默认入口为 `../auto/dingofs-integration-test/deployment/deploy.py`。其他目录用 `--deploy-tool /absolute/path/deployment/deploy.py` 指定。只使用该工具的 MDS 升级模式和本项目的服务端预设，不载入旧 Python 客户端配置。
- **控制端清单包含可执行命令**，只从受保护的目录加载由可信代码生成的文件。不能接收未经审核的 PR 制品作为清单、适配器或部署工具。Runner 独占锁覆盖本次测试及回收。其他 Jenkins、人工部署或其他系统仍须遵守同一物理集群的排他调度。适配器的本地文件锁不能协调多台控制机。

### 服务端 READY 但 Runner 报 filesystem list command failed

适配器在 node40 查询卷，Runner 默认在控制端执行 `integration.dingo_binary`。两次查询的执行位置可以不同。控制端账号无权访问默认路径时，复制环境文件和同目录的 `storage.yaml`、`templates/` 到私有目录，保留原集群 ID、MDS、文件系统及锁设置，在副本的 `environment.integration` 中设置以下两项。后续用 `--environment` 指定副本。若依赖相对路径的凭据文件，按副本位置核对路径。

```yaml
dingo_query_host: node40
dingo_binary: /home/dingofs/pkg/dingo
```

这组设置用于 40 的已有卷只读查询。使用前确认 node40 的 dingofs 用户可执行该程序。修改探测脚本后，重新生成绑定了工具摘要的清单。

## 1. 生成并检查只读清单

在项目根目录使用 Bash。先把 DINGOFS_IMAGE 设成获准核验的完整镜像名。仅接受带 7 至 40 位十六进制提交号的固定标签，例如 `harbor.zetyun.cn/dingofs/dingofs:v5.1-4efd80d`。示例标签只演示格式，不代表线上版本。

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
r=./bin/dingofs-test-runner
cluster=40
environment=configs/environments/managed/40-DingoStore.yaml
state="$HOME/.local/state/dingofs-test/mds"
mkdir -p -m 700 "$state"
inventory="$state/$cluster-inspect-$(date +%s).json"
python3 tools/prepare_mds.py --cluster "$cluster" --image "${DINGOFS_IMAGE:?set exact image}" --output "$inventory"
smoke=(--environment "$environment"
       --config configs/suites/consistency/namespace.yaml --suite smoke)
"$r" plan --summary "${smoke[@]}" --server-inventory "$inventory"
```

生成器始终离线调用部署工具的 dry-run，输出中 WRITE 表示候选步骤。使用动态拓扑的预设先列出 resolve-inventory，执行时才读取远端拓扑并生成后续步骤。默认生成的 JSON 中 upgrade_steps 为空。文件已存在时拒绝覆盖。在线预检需去掉 --summary 和 --dry-run。

```bash
"$r" plan "${smoke[@]}" --server-inventory "$inventory"
```

## 2. 预览指定版本升级

下列生成命令写入独立的升级清单，两个 plan 均不会升级。线上 plan 会通过 SSH 执行只读检查。每次计划和运行分别取锁，真正执行时会重新核验。

```bash
upgrade="$state/$cluster-upgrade-$(date +%s).json"
python3 tools/prepare_mds.py --cluster "$cluster" --image "$DINGOFS_IMAGE" --output "$upgrade" --allow-upgrade
"$r" plan --summary "${smoke[@]}" --server-inventory "$upgrade" --upgrade
"$r" plan "${smoke[@]}" --server-inventory "$upgrade" --upgrade
```

确认环境独占、受管集群、三台节点、部署预设、共享卷影响和镜像版本并获得变更授权后，才执行下面的命令。

```bash
"$r" run "${smoke[@]}" --server-inventory "$upgrade" --upgrade
```

基础 Smoke 验证双端改名和 fsync 可见性。仅在 40-dingofs 环境需要缓存用例时，将 `--config ... --suite smoke` 替换为 `--run-file configs/runs/smoke.yaml`，先确认共享缓存组 client-gn-auto 可用。两个入口各有自己的租约，勿把多次独立命令视为持续独占。

## 3. 核验结果与恢复

- 报告的 preparation 中有目标、before、after、steps 和错误。已达目标时 policy 为 already-current，只有一次 inspect。未执行升级时没有 after。离线状态 NOT_PROBED 不能作为版本实测依据。
- 核对当前受管集群、拓扑推导的 MDS 节点与绑定目录、依赖镜像、已有卷、节点身份、端口及运行容器。运行容器的镜像 ID 必须与本机标签或摘要对应。按摘要启动的容器会报告实际摘要，不推断提交标签。部署工具还会检查升级后容器的重启稳定性。没有验证镜像仓库的签名或不可变性。
- 清单目录的 `<物理站点 ID>-mds.jsonl` 记录命令及失败信息。清单、预设和工具发生变更需重新生成清单并复核。单次适配器调用预算为 1700 秒，Runner 外层为 30 分钟，在线 plan 还受整体预检超时约束。
- 只读核验失败不会启动客户端。发起升级后遇到非零退出、超时或复检失败，Runner 阻止后续测试，保留证据并将环境置为待恢复。取消或网络中断不能证明远程命令已停止。先核实实际拓扑、镜像和任务状态，再按[环境恢复流程](environment-lock.md)处理。不会自动回滚或重试变更。

## 本地验证

```bash
go test ./internal/preparation ./internal/runner -run 'Test(ServerInventorySmoke|Upgrade|PlanNeverUpgrades|KeepNeverUpgrades)'
python3 -B tools/test_dingofs_environment_adapter.py
python3 -B tools/test_prepare_mds.py
```

测试使用临时目录、模拟探测和模拟升级。现场 SSH 权限、实际拓扑格式、容器绑定目录和版本仍需通过在线只读预检查验。
