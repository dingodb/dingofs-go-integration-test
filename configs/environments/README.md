# 集群公共环境清单

[配置指南](../README.md) · [入口与 MDS](#三种入口如何选集群) · [认证](#控制端凭据) · [新建环境](#新建和查看环境) · [离线检查](#离线检查) · [专用缓存](#新环境如何配置专用缓存) · [资源回收](#动态客户端目录和保留策略)

## 选择已有环境

先在仓库根目录[构建 Runner](../../README.md#构建与查看用例)。以下命令离线核对环境 ID、入口、部署和资源声明。核对开发 MDS 与集成 MDS 时，请分别查看对应分区。

```bash
./devtest environments list
./devtest environments inspect 40-dingofs --offline
```

每套公共环境维护一份 `version: 4` YAML。其中 `16-tikv` 和 `40-dingofs` 支持三种入口，其他环境可查[完整对应表](../../docs/server-preparation.md#选择集群和环境)。角色数量、缓存策略、同机要求由套件或 Profile 决定。需要在指定机器上启动 Runner 的任务由 Run 路由调度。

| 集群清单 | 公共资源 | 入口 |
| --- | --- | --- |
| [40-dingofs](40-dingofs.yaml) | node40、41 共用北京 MinIO 测试卷 `dingofs-devtest40-minio-bj`，node40、41、42 可启动客户端。node40 可运行节点任务。共享组和三个测试专用池 | [日常](../runs/regular.yaml) · [全量](../runs/full.yaml) · [发布](../runs/release.yaml) |
| [16-tikv](16-tikv.yaml) | node16、17 共用 MinIO 测试卷 `dingofs-devtest16-minio-bj`。两台都能启动客户端，node16 提供两个专用缓存池 | [已有挂载](../suites/filesystem/existing-mounts.yaml) · [动态客户端](../runs/client/integration.yaml) · [串行回归](../runs/client/integration.yaml) |

### 部署清单与测试环境

- 在 [deployments](../deployments/) 维护部署名、节点、登录用户、部署账号、拓扑、MDS 端点和已有卷。测试环境用 `environment.deployment_ref` 引用部署名，环境 ID 和集群 ID 都取部署名。修改部署后重新执行 plan 即可。复制环境到其他工作区时请保留同级的 `deployments/` 和所引用的 `storage.yaml`。
- `hosts.node16: {node: 1}` 使用部署的第一个节点和默认登录用户。可用 `user` 指定另一登录账号。`integration.mds_entry` 也从 1 开始，默认选第一个端点。调整部署节点或端点顺序后请重新核对映射。挂载、程序路径、端口和缓存策略保留在测试环境中。
- 文件名、`deployment_ref` 和部署名使用同一 ID。以 `40-dingofs` 为例，本目录的 `40-dingofs.yaml` 中保留 `deployment_ref: 40-dingofs`，引用 `../deployments/40-dingofs.yaml`。环境负责分配测试资源，部署负责定义服务端和节点。
- 新增部署时，在两个目录各添加一份同名清单并核对站点锁。新 ID 可直接作为 `--target`，无需添加名称映射。同一站点的新部署必须加入对应的物理锁分组。新站点须先确定协调节点。
- `./devtest environments list` 离线列出已配置模式及资源数量。`shared` 表示可借用的缓存组数，`pools` 表示独占池数，`workers` 表示工作节点数。在线可用性由预检确认。`./devtest environments inspect 40-dingofs --offline --format json` 可查看部署端点和开发 MDS。
- Runner 接受迁移前的完整名称和原有 YAML 路径，包括 `managed/79-rocky-TiKV.yaml`。原路径仍存在时读取原文件。重跑时校验清单指纹及原有路由、挂载和场景证据。外部脚本若直接读文件，需改用[新路径](../../docs/server-preparation.md#选择集群和环境)。私有清单仍可内联配置。
- 同一物理站点上的部署继续共用环境锁。部署清单中的程序路径不会覆盖测试控制机使用的 `dingo_binary`。

### 40-dingofs 的身份

[测试清单](40-dingofs.yaml)与[部署清单](../deployments/40-dingofs.yaml)指向同一套 `v5.1` 服务。测试环境 ID、部署名、部署环境 ID、服务端绑定和缓存集群 ID 均为 `40-dingofs`。开发模式按 `dev.mds_ref` 选择后端，仍连接 16 的开发 MDS。

推荐 `--target 40-dingofs`，兼容 `40-dingofs-DingoStore` 和 `cluster40`。另一个部署 `40` 接受旧名 `40-DingoStore`。历史小写别名 `40-dingostore` 仅在查阅旧报告时归入 `40-dingofs`，执行或规划时必须明确选择 `40-dingofs` 或 `40`。SSH 账号认证见[控制机登录配置](../credentials/README.md)。其他 40 部署仍与本环境共用原物理锁，不要新建锁或复制一份公共环境文件。

## 三种入口如何选集群

`--target NAME` 只查找本目录顶层的环境，旧个人别名不参与搜索。16-tikv 和 40-dingofs 都支持三种模式，默认 Integration。已有挂载用 `./devtest plan --target 16-tikv --attached --smoke --summary`。16 没有常驻共享缓存组，`--integration --run smoke` 会列出不适用的场景。需要完整覆盖时追加 `--strict-coverage`，缺项即阻止执行。16 专项集成使用 [16 串行回归](../runs/client/integration.yaml)。

| 入口 | 客户端 | MDS 与文件系统 | 分布式缓存 |
| --- | --- | --- | --- |
| `attached` | 借用 `attached.clients` | 由现有挂载决定 | 沿用各挂载的实际配置，挂载身份核验不能证明已开启缓存 |
| `dev` | 提交客户端二进制，使用 `dev.client` | `dev.mds_ref` 选择开发部署的首个 MDS 端点，每批新建并回收临时卷 | 默认关闭。提交缓存二进制后在 `dev.remote_cache.host` 部署同机单成员临时组，注册到本次开发 MDS |
| `integration` | `integration.client` 的程序或显式替换版本 | 部署清单中的 MDS 和已有卷 | 由公共测试场景选择关闭、借用或临时部署。替换二进制只作用于临时服务 |

以下示例均为离线预览。涉及本地程序时，先把 `./dingo-client` 和 `./dingo-cache` 换成存在且可执行的待测文件。使用现有挂载的第一条命令无需本地程序。

```bash
./devtest attached --target 40-dingofs --dry-run --summary
./devtest dev ./dingo-client --target 40-dingofs --dry-run
./devtest dev ./dingo-client --target 40-dingofs --cache-binary ./dingo-cache --module distributed-cache --dry-run
./devtest integration --target 40-dingofs --module distributed-cache --cache-binary ./dingo-cache --dry-run --summary
```

40 的 `dev.mds_ref: 16-tikv` 解析为 `10.220.32.16:6910`，集成入口用 `mds_entry: 3` 选择 `10.220.32.42:26900`。16 的两种模式都指向 `10.220.32.16:6910`，开发自测仍然新建卷。开发入口按地址精确匹配同目录公共清单中的集群，从唯一匹配项取得管理程序、建卷存储和协调身份。找不到或有重复时停止。旧命令行 `--mds-target NAME` 仍可显式覆盖开发地址。

开发工作根、端口为独立预算。16 使用 52000–52050 和缓存端口 52051，40 使用 13000–13050 和缓存端口 13051。首次上线前核实目录权限、端口和目标 MDS 的网络连通性。已有集群独占规则继续生效。

所有公共环境通过 `environment.integration.storage: minio_bj` 选择同目录 [storage.yaml](storage.yaml) 中的 `minio_bj`。新增 S3 存储时，在该文件中增加一个顶层名称及其 `s3` 配置，再在目标环境选择该名称。复制环境到其他目录时请同时复制 `storage.yaml`。此文件在运行时读取，修改后无需重新编译。密钥继续保存在凭据文件中。

开发客户端的等待时间由执行环境的 `dev.client.lifecycle` 控制。可独立设置 `health_timeout`、`unmount_timeout`、`stop_timeout`，默认依次为 15 秒、2 秒、10 秒。单项范围为 1 秒至 10 分钟，环境的 `cleanup_timeout` 须覆盖卸载和退出时间之和。以 40 为例，node40 上的开发二进制访问 16 的 MDS，使用 40 清单中的 60 秒、10 秒、30 秒。切换 MDS 不会继承其他环境的客户端参数。集成客户端继续使用 `integration.client.lifecycle`。

从 v3 迁移时，将 `mds`、`filesystem`、`dingo_binary`、`minio` 移到 `integration` 下，`managed` 改为 `integration.client`，`remote_cache` 改为 `integration.remote_cache`。已有挂载、主机和 workers 保持原位。需要开发自测时单独添加 `dev`。v3 文件仍可读取。

运行前可用 `./devtest environment status` 查看公共环境占用，或用 `./devtest environment status --target 16-tikv` 查询指定环境。共享资格由 Runner 判定，详见[环境使用状态与异常恢复](../../docs/environment-lock.md)。

## 查看已有挂载的分布式缓存

以下命令会在线查询目标环境。只查看配置时请加 `--offline`。

```bash
./devtest environments inspect 16-tikv
./devtest environments inspect 40-dingofs --format json
```

两套环境的常驻客户端都使用 `~/.local/share/dingofs-devtest/minio-bj/run.sh` 启动。16、17 使用 `sunjj`，40、41 使用 `dingofs`，挂载目录均为对应用户的 `~/dingofs-minio-bj`。16、17 的旧路径 `~/dingofs-tikv-minio` 与新路径共用同一测试卷。主客户端分别使用 `dingofs-main-16-bj` 和 `dingofs-main-40-bj`，40 的 Python 集成测试使用 `dingofs-minio-bj-40-auto`。

在每个 `attached.clients` 角色上登记客户端实际监听的 `cache_metrics_port`。16、17、40、41 均使用 10863。控制端需要能访问该主机端口。在线检查核对挂载身份后，通过 `/ClientStatService` 核对挂载点和文件系统名，再从 `/flags` 读取生效的 `cache_group` 和 `mds_addrs`。不会修改客户端参数或启停服务。

| 输出 | 判读方式 |
| --- | --- |
| `remote_cache=enabled` | 客户端绑定了指定组。是否命中需另看指标或用例证据 |
| `remote_cache=disabled` | 客户端的缓存组为空，本地缓存可以独立启用 |
| `remote_cache=unknown` | 离线、端口未登记、服务不可达、身份不符或参数缺失。在线时查看 `note` |
| 客户端行的 `mds` | 当前连接的 MDS 节点，可能与集群管理入口不同 |
| 缓存组行的 `mds` 和 `clients` | 查询成员的清单入口和确认绑定该集群、该组的客户端。无法匹配 MDS 时不关联同名组 |
| `READY` / `DEGRADED` / `UNKNOWN` | 成员在线且权重为正、存在成员异常或与清单不符、无法查询。成员行展示端点、原始状态码和权重 |

`--offline` 仅显示登记的组和预期成员，标记为 `declared`。JSON 的 `mounts` 记录各客户端状态，`cache_groups` 按组汇总在线成员和缺失成员。挂载身份检查和缓存诊断分别判断，缓存未知或降级不会单独改变退出码。自动化需要检查对应字段。

## 控制端凭据

登录远端主机和创建临时卷使用不同的凭据。复用已有卷时先确认 SSH 账号与资源归属。

### 集群 SSH 认证

按[SSH 登录配置](../credentials/README.md)维护本机 `ssh.yaml`。运行 `./devtest credentials check --target 40-dingofs` 离线核对主机别名和协调节点的认证来源。请勿把凭据写入公共环境或部署清单。

MinIO 建卷只读取 `s3_ak` 和 `s3_sk`，凭据文件必须由当前用户持有，权限为 `0600`。公共存储目录使用默认凭据路径时，显式设置的 `DINGOFS_CREDENTIALS_DIR/minio.yaml` 优先。未设置时先查用户配置目录下的 `dingofs-test/credentials/<环境 ID>/minio.yaml`，没有该文件才使用 `/run/secrets/minio.yaml`。Linux 上用户配置目录由 `XDG_CONFIG_HOME` 指定，默认是 `~/.config`。16-tikv 优先读取 `~/.config/dingofs-test/credentials/16-tikv/minio.yaml`，缺失时兼容旧目录 `cluster16`，再回退到公共路径。已有卷无需建卷凭据。

### 同一台机器使用不同 SSH 账号

40 环境的 `node40` 和 `node40-sunjj` 指向同一地址。登录账号由各角色引用的主机别名决定，与集群服务的部署账号独立。端口和挂载点仍按同一台机器检查。

| 主机别名 | SSH 登录 | `ssh.yaml` 中该 IP 的账号 |
| --- | --- | --- |
| `node40` | `dingofs@10.220.32.40` | `users.dingofs` |
| `node40-sunjj` | `sunjj@10.220.32.40` | `users.sunjj` |

两个账号分别匹配各自的凭据。即使服务由 root 部署，也可以用有查询权限的普通用户访问。Runner 不会切换用户或执行 sudo。

单次查询可用 `--query-host`，只接受清单中已登记的别名。第一条命令离线核对角色，第二条预览 sunjj 的挂载计划，最后一条在线查询 MDS 状态并检查挂载和缓存成员，请将示例路径换成该用户的实际挂载点。

```bash
./devtest environments inspect 40-dingofs --query-host node40-sunjj --offline
./devtest plan --target 40-dingofs --mount node40-sunjj:/home/sunjj/mnt --smoke --summary
```

以下查询会访问远端。

```bash
./devtest environments inspect 40-dingofs --query-host node40-sunjj
```

长期使用时，按需修改以下 v4 字段。

- 在 `environment.integration` 设置 `dingo_query_host: node40-sunjj`，控制端发起的 `mds status`、`fs list`、`fs query` 和 `cache member list` 将通过该账号执行。查询机需要能执行 `integration.dingo_binary` 指定的绝对路径，并能访问 MDS。不设置时保留本地查询。查询失败不会改用其他账号。
- 在 `environment.attached.clients.client1` 将 `host` 设为 `node40-sunjj` 并填写实际 `mount`，即可更改该已有挂载的默认登录。独立的客户端启动账号由 `integration.client.hosts` 选择，也要确保该账号可访问对应的程序和工作目录。
- 查询账号不改变锁协调节点、已有挂载登录或管理写操作。建卷、删卷和修改缓存成员仍走原来的执行路径。独立 worker 使用本地配置，不分发控制端私有凭据。

## 日常维护

16 集群的工作目录位于 `/mnt/disk3/go-auto`，40 集群的公共环境使用 `/mnt/cache1/go-auto`（`40-dingofs` 的集成测试和 worker 继续使用 `/home/dingofs/dingofs-test` 下的已有目录），79 集群的公共环境使用 `/mnt/disk1/go-auto`。根目录下按 `<环境 ID>/<dev 或 integration>/<组件>` 分开，例如 `/mnt/disk3/go-auto/16-tikv/integration/client`。16-tikv 的隔离缓存按用途分到 `integration/cache/joint` 和 `integration/cache/members`。

新增或重建节点时，先用 `findmnt -T /mnt/disk3`（40 使用 `/mnt/cache1`，79 使用 `/mnt/disk1`）确认数据盘实际挂载在目标路径，再为运行账号创建可写的 `go-auto` 目录。切换工作目录只影响新任务。旧任务按原输入快照恢复，确认旧挂载、进程和未写回数据均已处理后再清理旧目录。

| 要修改的内容 | YAML 路径及作用 |
| --- | --- |
| 集群 | `id`、`integration.mds`、`integration.filesystem`。同一集群共用主控锁和 `cleanup_timeout` 清理预算 |
| 动态创建文件系统 | `integration.storage: minio_bj` 引用 [storage.yaml](storage.yaml) 的同名条目。仅在 `filesystem.mode: create` 且省略 `filesystem.s3` 时使用。[MinIO 配置](../../docs/filesystem-lifecycle.md#在-v3-环境中使用-minio) |
| 主机连接 | `hosts.<名称>` 提供 SSH 地址、端口、连接超时和可选凭据引用 |
| 已有挂载 | `attached.clients.<角色>` 提供主机、路径、实际配置和指标端口。`attached.expected_mount` 统一声明预期来源及根目录 |
| 动态客户端 | `integration.client` 提供程序、工作根、`port_range` 和启动、卸载、停止超时。`integration.client.hosts` 依次对应 client1、client2 等。缺少所需主机会报错 |
| 同机双端或多端 | 在套件文件顶层设置 `client_placement: same-host`，动态角色都使用第一个可用节点，各自分配端口和目录 |
| 缓存资源 | `integration.remote_cache.borrowed` 借用现有服务，`integration.remote_cache.isolated` 指定临时实例的主机、目录和端口。[生成与检查](#新环境如何配置专用缓存) |
| 节点本地执行 | `workers.<主机名>` 登记该节点的 Runner 工作根及管理程序。路由只能选取它拥有的资源 |

Attached 组合明确写 `mode: attached`，使用已有挂载，不获取动态客户端或专用池的管理权。默认 Managed 组合按需创建客户端。套件的 `clients` 只写角色、Profile 和子目录关系。环境 v4 与 Suite v4、Run v1/v2/v3/v4 的版本号独立。公共 v2 清单继续可读，升级时按[字段迁移表](../../docs/environment-yaml-final-design.md#三从-v2-迁移到-v3)整体切换。旧式 `clients.instances` 仍用于省略版本或版本 1 的个人环境、示例和独立 CI 模板。


## 新建和查看环境

先选择资源类型生成一份模板。模板中的主机、程序、目录和文件系统名是示例值，运行前改为现场值，并核对协调节点的 SSH 登录权限。新文件权限为 0600，生成命令拒绝覆盖现有文件。已有集群新增能力时直接在原清单增加分区。

```bash
runner=./bin/dingofs-test-runner
"$runner" environment init --mode both --id lab01 --output /tmp/lab01.yaml
"$runner" environment inspect --environment configs/environments/16-tikv.yaml
"$runner" environment diff --environment configs/environments/16-tikv.yaml --other /tmp/lab01.yaml
```

- `--mode attached|managed|both|cache` 只决定模板包含哪些资源。环境清单不写 `mode`，实际模式由套件选择。
- `inspect` 显示已登记的角色、主机顺序、端口范围、MinIO 端点和桶、缓存池规模、展开后的节点 ID、端点和目录、Worker 和锁来源，实际可用性由在线预检确认。
- `diff` 对比两份已通过校验的原始清单，按字段列出新增 `+`、删除 `-` 和改动 `~`。保留列表顺序，忽略注释和映射顺序，不显示字段值。跨版本比较会列出改名的字段，计划等价性需另外核对。
- `plan --summary` 显示选中资源的角色、挂载点、工作根、静态端口预算及回收范围。`plan --dry-run` 的 JSON 中对应 `resource_preview`，专用缓存的实际成员绑定见 `bindings[].cache_members`。两者都无需 SSH。

## 新环境如何配置专用缓存

先看测试是否需要远程缓存。没有这类测试时省略整个 `integration.remote_cache`。只访问已经部署的缓存组时填 `borrowed`。由框架启动和回收临时实例时填 `isolated`。两项可同时配置，客户端是否使用已有挂载由 `environment.attached` 和 `environment.managed` 独立决定。

### 按回归清单生成模板

```bash
runner=./bin/dingofs-test-runner
run=configs/runs/full.yaml
file=/tmp/lab50.yaml
"$runner" environment init --id lab50 --run-file "$run" --output "$file"
"$runner" environment inspect --summary --environment "$file" --run-file "$run"
"$runner" plan --summary --run-file "$run" --environment "$file"
```

生成器读取所选的 Suite、Profile 和 Worker 路由。相同用途按单个组合所需的最大成员数准备端口。发布清单先解析全量来源并验证发布矩阵。示例共享组使用三个占位成员，匹配当前发布基线。真实部署的成员数若不同，需要核对发布矩阵，不能用占位端点凑数。

全量清单的本地任务通过 `worker` 引用逻辑角色。v4 环境在 `environment.worker_bindings` 下将 `client-control` 和 `disk-control` 分别映射到已登记的 Worker。模板默认使用 `node1`，可用 `--cache-host` 指定占位主机名。40 环境两者都绑定 `node40`。更换主机只需更新环境及资源归属。未绑定的角色会列入资源缺口，绑定到未登记的 Worker 属于配置错误。旧 Run 仍可写显式 `controller`，同一路由只能选一种写法。

可选的 `environment.report_context` 指向相对当前环境文件的已知问题清单。全量和引用全量的发布计划默认读取该清单，Run 自身的 `report_context` 优先。

生成器不读取旧环境的凭据。Run v2 内嵌的环境路径保持原样，生成新环境后先确认 Run 指向目标清单。

`inspect --summary` 给出中文资源说明。加上 `--run-file` 或 `--config` 和 `--suite` 后，还会列出缺少的挂载、主机、借用组、测试端口和 Worker。自动化可以省略 `--summary`，读取 JSON 中的 `cache_capabilities` 和 `resource_check.missing`。清单有效但资源不足时，inspect 仍会返回报告。执行前用 validate 和离线计划确认选定范围。端口是否空闲、挂载身份、二进制、权限和服务健康需在现场预检。

### 只填写需要的资源

以下是 v4 清单里 `environment.integration` 下的片段。假设 `hosts.node50`、`mds` 和 `dingo_binary` 已配置。地址和路径为示例。

```yaml
remote_cache:
  borrowed:
    group: demo-shared
    members: ["192.0.2.50:50020", "192.0.2.51:50020"]
  binary: /opt/dingofs/bin/dingo-cache
  cluster_id: lab50
  isolated:
    host: node50
    listen_ip: 192.0.2.50
    paths:
      work_root: /data/test-cache
    conf: {}
    ports:
      members: [52001, 52002, 52003]  # 缓存成员测试
      joint: [52004]                  # 客户端与缓存联合测试
      capacity: [52005]               # 容量和多目录测试
```

| 要运行的测试 | 需要配置的内容 |
|---|---|
| 借用已有缓存服务 | `borrowed.group` 填真实组名，`borrowed.members` 登记全部真实端点，自动绑定 `shared`。只借用时可省略缓存程序、集群 ID 和临时实例区 |
| 成员启停、权重、离组 | `isolated.ports.members`。当前成员套件需要 3 个专用端口 |
| 客户端与临时缓存联合读写 | `isolated.ports.joint`。当前组合需要 1 个专用端口 |
| 容量、多目录、空间阈值 | `isolated.ports.capacity`。当前组合需要 1 个专用端口。空间阈值用例额外需要本地 Worker、磁盘夹具和执行时显式授权 |

`host` 引用已登记的主机，`listen_ip` 使用实际存储网络地址。`cluster_id` 省略时，简写的专用缓存默认使用环境 ID。各用途只填已预留的测试端口，范围 1024 到 65535。工作根必须是可清理的测试目录，禁止使用已有挂载或常驻缓存数据目录。

以成员测试为例，第二项端口 52002 对应 `members-02`，工作根为 `/data/test-cache/members/02`。框架在其下为会话和角色分配目录。修改原位置的端口不会改变实例 ID 和目录。扩容优先在末尾追加，删除或重排前查看 `environment diff` 的 `!` 提示和 `plan --summary` 的绑定结果。

### 只生成单个套件需要的模板

```bash
runner=./bin/dingofs-test-runner
suite=configs/suites/cache/member.yaml
file=/tmp/lab-cache.yaml
"$runner" environment init --id lab-cache --config "$suite" --suite integration \
  --cache-host node50 --cache-ip 192.0.2.50 --cache-ports 52001,52002,52003 \
  --cache-work-root /data/test-cache --output "$file"
"$runner" environment inspect --summary --config "$suite" --suite integration --environment "$file"
"$runner" plan --summary --config "$suite" --suite integration --environment "$file"
```

- `--mode cache` 默认生成三成员测试模板。使用 `--mode both` 时可以同时登记已有挂载和动态客户端。
- `--config` 与 `--suite` 配对使用，不能同时指定 `--run-file`。省略 `--mode` 时按所选范围推导客户端资源。
- 多种用途按 `members`、`joint`、`capacity` 的顺序使用 `--cache-ports`，跳过未申请的用途。要求总数匹配，单一用途允许预留额外端口。未填写时从 51381 开始生成示例值。

### 迁移和特殊部署

旧版 v3 清单仍可使用 `remote_cache.managed`。迁移时只将 `remote_cache` 下的 `managed` 改名为 `isolated`，保留子字段及顶层客户端 `environment.managed`。两个缓存字段不能同时出现。新模板统一生成 `integration.remote_cache.isolated`。

新集群无需填写 `existing`。[16-tikv](16-tikv.yaml) 和 [40-dingofs](40-dingofs.yaml) 的 `isolated.existing` 登记组名前缀、节点 ID 和实际目录。目录末级与 ID 一致时可使用父目录 `work_root` 和有序 `node_ids`。路径不规则时用 `nodes` 登记 ID 到完整路径的映射，原来按 ID 字典序绑定的端口顺序保持不变。迁移段中的节点数量必须与对应用途的端口数量一致。已有环境改变这些字段前先核对旧任务与资源恢复记录。

多共享组或逐成员基础配置仍使用 `bindings`、`borrowed_groups`。多主机、单实例换盘或自定义资源池仍支持 `isolated_defaults`、`isolated_pools`。同一个共享绑定、借用组或专用用途只能声明一次。以下高级配置可以替代简写中的成员测试，其他用途仍可保留简写。

```yaml
isolated_pools:
  member-tests:
    group_prefix: lab-members
    host: node50
    listen_ip: 192.0.2.50
    work_root: /data/test-cache/members
    ports: [52001, 52002, 52003]
    overrides:
      "02":
        work_root: /mnt/disk2/cache-test
```

高级池中，公共工作根追加池名和编号，池级工作根只追加编号，覆盖项使用完整节点工作根。编号从 `"01"` 开始，切换主机时必须一并指定监听 IP。每池可选择 `ports` 或逐节点 `nodes`。Worker 只接收白名单内归属本机的节点。

## 离线检查

在项目根目录执行以下命令。独立检查覆盖公共清单的资源定义。配合套件或运行清单可进一步检查实际角色绑定、场景选择和资源权限要求。

```bash
runner=./bin/dingofs-test-runner
env40=configs/environments/40-dingofs.yaml
env16=configs/environments/16-tikv.yaml
"$runner" validate --environment "$env40"
"$runner" validate --environment "$env16"
"$runner" validate --config configs/suites/management/dirstat.yaml --environment "$env40"
"$runner" plan --dry-run --summary --run-file configs/runs/full.yaml --environment "$env40"
"$runner" plan --dry-run --run-file configs/runs/client/integration.yaml
```

同一主机上的 Managed 工作根、Worker 工作根及专用缓存工作根必须位于已有挂载之外。动态端口范围允许与固定端点交叉。校验时扣除已知预留端口，按组核算同机角色数。执行时在目标主机再次核验目录、挂载关系和端口租约。配置中使用不同登录账号指向同一地址也会触发隔离检查。

## 专项选择

[本机写端故障环境模板](templates/local-fault.yaml)供 [fault/process-fault](../runs/fault/process-fault.yaml) 离线索引和专用环境接入使用。文件中的回环地址、程序路径和卷名是占位值。实际运行前复制到私有位置，填入真实环境 ID、MDS、本机写端及独占缓存池，核对环境锁。40 集群使用 [fault/worker-process-fault](../runs/fault/worker-process-fault.yaml) 的节点本地路由。

16、40、79 和 DB 集群可选用 [v4 服务端版本核验与 MDS 升级](../../docs/server-preparation.md)。普通回归默认复用现有服务端。

[集成测试环境评审与执行方案](../../docs/integration-environment-review.md) · 按测试目标选入口，核对资源、执行条件与回收范围。

[env79 独立环境](dedicated/79-dingostore.yaml)由[故障专项](../specials/README.md)单独解析，沿用 `dingostore_external_chaos_v1` 格式。独立清单放在 `dedicated/` 下，开发自测只发现本目录顶层的公共清单。

| 需求 | 使用同一份 40 环境文件的入口 |
| --- | --- |
| 同机子目录、目录统计 | [子目录](../suites/management/subdir.yaml)和[目录统计](../suites/management/dirstat.yaml)，管理操作需核实授权 |
| 缓存进程中断与客户端崩溃恢复 | [进程故障清单](../runs/fault/worker-process-fault.yaml)，执行时需 `--allow-process-fault` |
| 本地客户端崩溃诊断 | [诊断清单](../runs/fault/diagnostics.yaml)，执行时需 `--allow-process-fault` |
| 磁盘水位夹具 | [容量清单](../runs/cache/capacity.yaml)，执行时需 `--allow-disk-fixture` |

本地路由按 `resources` 白名单生成运行时快照，只发送选定客户端、借用绑定或隔离池。主机清单、SSH 凭据、控制端锁目录留在控制端。节点使用 `workers.<主机名>.work_root` 下的独立锁。只转发白名单内的调优数值和日志级别。含 `from_env`、其他私有覆盖值或借用组 `member_configs` 的输入在投递前会被拒绝。普通远程套件仍支持这些字段。

迁移旧命令时，40 三个专项环境路径统一换为 `40-dingofs.yaml`，本地执行专项改用上表的 `--run-file`。16 两种模式统一选择 `16-tikv.yaml`。运行中的旧任务应保留原程序与输入快照，新计划的输入摘要已变化。

## 客户端与隔离缓存配置

在 `integration.dingo_binary` 设置统一的 CLI 绝对路径。执行节点可用 `hosts.<节点>.dingo_binary` 覆盖。初始化时自动查找控制机 PATH，远端路径需要按登录账户核对。`integration.client.startup` 和 `integration.remote_cache.isolated.startup` 只需指定启动器和参数模式。16、40 默认通过 dingo 前台启动。旧清单省略启动配置时按原有二进制路径执行。详见[启动兼容性专项](../../docs/dingo-cli-startup-compatibility.md)。

[40 环境](40-dingofs.yaml) 引用 [client.conf](templates/client.conf) 和 [remote-cache.conf](templates/remote-cache.conf)。[16 环境](16-tikv.yaml) 沿用二进制默认值。以下是 `environment.integration` 的局部示例，磁盘路径和容量仅供说明。

```yaml
client:
  hosts: [node40, node41]
  binary: /opt/dingofs/bin/dingo-client
  base_config: templates/client.conf
  paths:
    work_root: /var/tmp/dingofs-test/client
    mount_root: /mnt/dingofs-test
    cache_root: /data/dingofs-test/client
    log_root: /var/log/dingofs-test/client
  conf:
    cache_size_mb: 51200
    free_space_ratio: 0.1
  overrides:
    node41:
      paths: {cache_root: /ssd/dingofs-test/client}
      conf: {cache_size_mb: 20480}
  port_range: [12000, 12100]
remote_cache:
  binary: /opt/dingofs/bin/dingo-cache
  isolated:
    host: node40
    listen_ip: 10.220.32.40
    base_config: templates/remote-cache.conf
    paths:
      work_root: /var/tmp/dingofs-test/remote-cache
      cache_root: /data/dingofs-test/remote-cache
      log_root: /var/log/dingofs-test/remote-cache
    conf: {log_v: 1}
    ports: {members: [51231, 51232, 51233]}
```

- **目录**。只填 `paths.work_root` 即可。其他根目录按需填写，必须是互不重叠的本地绝对路径，不能位于已有挂载内。框架在根目录下创建任务专属子目录。客户端配置文件留在工作目录。隔离缓存支持独立数据盘和日志盘，结束时保留外置日志。使用环回设备的磁盘夹具要求数据位于工作目录下，请省略隔离缓存的 `cache_root`。
- **参数**。在 `conf` 写原生参数名，省略前导 `--`。合并顺序为模板、环境、节点、测试 Profile、运行时。示例中 node41 使用 20480 MiB 并继承 0.1 的预留比例。显式指定缓存容量或独立缓存盘时，启动前会在执行节点检查容量与预留空间。目录、端口、MDS、文件系统和会话身份由框架管理。
- **主机**。`overrides` 的键必须在 `client.hosts` 中。相同 IP 的不同 SSH 账号使用不同别名。挂载冲突检查按机器地址执行。配置只用于受管实例，常驻挂载和借用组不变。
- **兼容**。环境 v4 和 v5 都支持上述字段。旧的同层 `work_root` 与 `base_config_overrides` 仍可读取，同一组件不能同时填写新旧两种写法。已登记的 `isolated.existing` 路径保持原格式。模板编译进 Runner，修改后需重新构建并同步执行节点。

### 离线查看和对比

```bash
./devtest config show --target 40-dingofs --host node40 --profile no-cache
./devtest config show --target 40-dingofs --component remote-cache --pool members --node slot1
./devtest config diff --left 16-tikv --right 40-dingofs --component client
```

省略主机时选第一个受管主机，隔离缓存按池名排序后选择首个匹配节点。省略 Profile 时仅预览环境层和运行时占位符。预览不连接集群，不读取节点绝对路径模板，也不解析环境变量。动态端口、任务目录、组名在运行时分配，多目录布局由测试用例决定。对比只显示可见值或来源的差异，无法判断两个脱敏值是否相同。

本地 Worker 仅接收 `cache_size_mb`、`free_space_ratio`、`cache_expire_s`、`log_v`、`shards`、`upload_stage_max_inflights`、`io_bandwidth_write_mb` 的数值和允许的 `log_level`。实际生成配置的 JSON 快照包含 SHA-256、脱敏参数和 `sources` 来源分类。

## 从用例定位客户端

受管客户端就绪时，终端会输出主机、PID、Profile、端口、配置、挂载点、缓存、日志目录和控制台路径。每个用例开始时会输出会话和用例实例 ID。用执行编号可以查询所有批次。只看一个批次时加 `--run` 和子任务编号。

```bash
# 按执行和用例查询，编号换成本次执行的唯一前缀
./devtest clients 17eecc81 --case cache.remote_read --conf

# 每个会话、每个角色的最后一次启动
./devtest clients --last

# 查看指定用例期间的所有启动实例和脱敏配置
./devtest clients --run 541f54fc --case data.writeback_stale_stage_no_replay --conf

# 只看 client2 历次启动的日志位置
./devtest clients --run 541f54fc --role client2 --history --logs

# 自定义输出目录，供自动化处理
./devtest clients --output output/runs --last --history --format json
```

- 默认和 `--last` 都按当前系统账号最近结束的执行查询，可用 `--target 16-tikv` 限定环境。用 `--run` 查询运行中的批次，或用 `--output` 指向含有 `report.json` 的批次目录。显式指定运行父目录或没有可用索引时，旧查询按进度或报告的文件修改时间排序。重名前缀会报错。
- `--case` 接受用例 ID 和用例实例 ID。同一个用例跨多个环境组合时，使用实例 ID 精确定位。用例开始前已启动并持续运行的客户端和用例期间新启动的客户端都会列出。共享会话中的记录表示该实例在该时间段内存在，不能据此判断每次 I/O 经过哪个进程。
- `--conf` 展示生成时的配置快照。对常驻挂载仅展示已登记且可读取的配置。未记录的参数来源留空。日志路径在对应 SSH 主机上，`--logs` 不连接主机读取日志内容。重启可能沿用旧缓存，始终以记录的 `cache_dir` 为准。
- 运行中可读取 `progress.json` 和同目录下的 `<SessionID>-resources.json`。结束后在子报告「测试场景 → 用例 → 客户端运行环境」展开角色，复制路径或查看参数。在开发选测统一报告中也可展开对应的用例。旧报告缺少时间时只能关联到整个会话。
- 历史 PID 和路径用于定位现场。查询不会验证进程当前是否存活，也不会检查远端目录是否仍保留。

## 文件系统管理操作

`dingo_binary` 指向本机已有的 dingo 程序，框架直接调用，不再需要额外的 dingofs-test-control。目录统计专项已对接原生命令；plan/run 仍需 `--allow-filesystem-control`。普通读写测试不调用管理命令。

现有 quota 用例需要 KiB 级配额，而已核实的 dingo 仅接受整数 GiB；warmup 缺少测试所需的结构化完成结果；trash 仅支持按小时批次恢复。这些专项目前会在创建资源前明确报错，不能以整个 filesystem 套件可解析作为可运行证明。详见[原生管理接口](../../docs/filesystem-admin.md)。

下列预检会连接现场并调用管理工具。只想查看离线计划时使用 `plan --summary`。

```bash
./bin/dingofs-test-runner plan --environment configs/environments/40-dingofs.yaml \
  --config configs/suites/management/dirstat.yaml \
  --suite accounting --allow-filesystem-control
```

确认目标是允许修改的测试文件系统后，`run` 同样显式传入该参数；一次 plan 的授权不延续到下一次命令。旧 YAML 的 `mutable_test_filesystem: true` 继续可解析，但不能替代每次执行的显式参数。CLI 报告记录 filesystem_control_requested；Go API 使用 `runner.Options.AllowFilesystemControl`。

`validate` 只检查配置结构，不要求授权，也不证明管理工具已部署。运行前检查工具是可执行的普通文件。本次没有在真实集群验证 dingo 版本和管理操作。

## 锁、并发与现场准备

`40-dingofs` 使用 node40 协调任务，`16-tikv` 使用 node16。缓存节点启停、成员变更、容量与恢复仍使用测试专用池；借用组不会因合并配置变成可清理资源。Group 并发仍受已有资源冲突与独占规则保护。

本次统一使用普通环境的 work_root 和原联合测试的生命周期参数：health 60s、unmount 10s、stop 30s、cleanup 5m，避免缩短联合测试已有的退出预算。用例超时、断言与并发默认值不变。专用缓存池的物理地址和端口保持原样；本次未重新进行现场负载验收。

省略 `remote_helper` 时，运行器通过 SSH 将当前程序按 SHA-256 缓存在远端用户的 `~/.cache/dingofs-test-runner/helpers/` 下，相同版本复用，无需单独构建或部署。要求控制端与节点均为相同架构的 Linux，且远端可运行该二进制。`validate` 不连接节点；`plan` 不写测试数据，但会准备远端程序缓存。显式设置 `remote_helper` 仍可使用预装程序；历史版本缓存不会自动删除。

## CI 与历史配置

CI 的实际环境是每次运行生成并归档的产物，不是日常环境入口。生成模板移至 `configs/ci/environment.template.yaml`；使用 `tools/render_ci_environment.py` 填入已有测试文件系统和专用工作根，详见 [CI 说明](../../docs/client-cache-integration-ci.md)。

原来的 cache、filesystem-admin 入口已合并至 `40-dingofs.yaml`；`16-tikv-attached.yaml` 改名为 `16-tikv.yaml`。迁移前配置保存在[快照](https://github.com/dingodb/dingofs-go-integration-test/tree/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/single-environment-20261112/previous-environments)。更早的十份配置仍保存在上一轮归档中。历史机器报告保持原样。

环境中的 `integration.remote_cache` 登记远程缓存服务；`bindings.shared` 将 Profile 的 `cache_group_ref: shared` 映射到实际组名。v4 清单仍接受 `dev.cache`、`integration.cache` 和 `templates/cache.conf`。同一分区不能同时声明 `cache` 和 `remote_cache`。测试套件中的 `resources.cache` 和每次运行生成的 `cache.conf` 保持原名。

## 动态客户端目录和保留策略

40 环境的动态客户端在各自的 SSH 主机上使用以下目录。时间为本次运行开始时间（UTC+8），场景名取自测试组。完整的运行 ID 和会话 ID 用于区分同秒启动的并发任务。

```text
/home/dingofs/dingofs-test/work/
  runs/<YYYYMMDD-HHMMSS>-<run_id>/
    sessions/<场景>-<session_id>/
      client1/
        start-01/
          client.conf
          mount/
          cache/
          log/console.log
        start-02/
      client2/
        start-01/
```

共享会话中的用例共用客户端。重启和重复启动子目录客户端会分配新目录，启动序号由会话统一分配，单个角色的编号可能跳号。指定独立的 `cache_root`、`mount_root` 或 `log_root` 后，对应目录在指定磁盘下使用相同的相对路径。复用缓存时，以启动配置中的 `cache_dir` 为准。

带客户端记录的子报告会生成 `client-diagnostics.json.gz`。其中 `cases[].client_indexes` 是 `clients` 数组的下标，从 0 开始。文件包含脱敏配置、路径和已采集的失败控制台片段（最多 8 KiB、40 行）。完整日志只保留在执行节点上。可离线查询单个用例实例。

```bash
gzip -dc client-diagnostics.json.gz | jq --arg id '<实例ID>' '. as $r | .cases[] | select(.instance_id == $id) | .client_indexes[] as $i | $r.clients[$i]'
```

40 和 16 环境在 `environment.integration` 下启用了以下策略。其他环境省略 `retention` 即不参与自动清理。

```yaml
retention:
  success_days: 3
  failure_days: 7
  clear_success_cache: true
  automatic: true
```

- 任务确认释放资源后，在对应根目录的 `.go-auto-retention` 登记受管资源。保留时间从登记时算起。每次有新登记时检查同一根目录的到期项，没有后台定时任务。设置 `automatic: false` 后只登记，手动执行清理。
- 成功时客户端配置、空挂载目录、客户端日志和隔离缓存节点日志保留 3 天。成功任务的客户端缓存立即尝试清理，关闭 `clear_success_cache` 后按成功保留期清理。缓存中存在待写回的 stage 文件或符号链接时跳过。
- 本次运行有失败时，配置和日志保留 7 天，客户端缓存留给人工排查。未确认释放、隔离待查、旧版未登记目录、借用资源和开发工作区不纳入清理。节点文件过期后，报告中的历史路径仍可查。
- 节点上的清理结果记录在 `report.json` 的 `Environment` 下以 `retention.` 开头的条目。清理异常会提示，排查时先核对主机、目录和提示原因。

以下命令会连接指定主机。默认预览，仅加 `--apply` 时清理已登记且到期的资源。省略 `--host` 会检查该环境全部受管主机。手动检查使用当前环境配置的保留天数。

```bash
./devtest cleanup --target 40-dingofs --host node40
```

确认预览中的资源归属、保留期和释放状态后，以下命令会实际删除到期资源。

```bash
./devtest cleanup --target 40-dingofs --host node40 --apply
```
