# 环境 YAML 配置指南

每套集群维护一份公共环境文件，再用 Suite 指定客户端的归属和要运行的用例。已有挂载选 Attached，需要框架启动客户端、切换缓存参数或重挂载时选 Managed。[仓库环境清单](../configs/environments/README.md)

| 要配置什么 | 写在哪里 | 示例 |
| --- | --- | --- |
| 实际资源和访问方式 | 环境文件的 `environment` 下，包含环境 ID、主机、客户端实例、文件系统及缓存资源 | [16-tikv 双模式](../configs/environments/16-tikv.yaml) · [40 Managed](../configs/environments/40-dingofs.yaml) |
| 客户端启动参数 | Managed Profile，内联于 `profiles` 或由 `profile_files` 导入 | [Profile 使用说明](../configs/profiles/README.md) |
| 哪些角色执行哪些用例 | Suite 的 `matrix` 用 `cases` 和 `profiles` 指定用例及环境组合，角色绑定在 `environment_profiles` 中 | [跨客户端一致性套件](../configs/suites/consistency/namespace.yaml) |

## 选择环境文件

正式套件通常用 `--environment` 指定环境，可使用仓库外文件。该选项完整替换配置中的环境及缓存绑定。省略时，Suite 需内联 `environment` 或以 `environment_file` 引用环境。后者相对 Suite 文件解析，目标须在项目的 `configs/environments/` 下。当前公共环境使用 `version: 4`，通过 `environment.deployment_ref` 引用[同名部署](../configs/deployments/)。按[部署清单与测试环境](../configs/environments/README.md#部署清单与测试环境)选择目标。下文的 v2、v3 独立清单用于兼容旧配置。Suite 版本单独声明。省略环境版本或使用版本 1 时继续按旧式实例清单解析。

[公共环境维护说明](../configs/environments/README.md)列出了新版字段和专项入口。`validate --environment FILE` 独立检查环境清单，包含未选中的主机、已有挂载、缓存池和绑定。指定 `--config` 后还会核对套件角色和资源需求。

在线任务根据稳定的环境 ID 选取固定协调节点。详见[环境使用状态与恢复](environment-lock.md)。

## 本机 Attached 开发自测

此示例使用旧版未登记的个人环境，需指定锁目录。16 和 40 可直接引用公共清单。将以下内容保存为个人环境文件，例如 `/home/your-user/dingofs-dev.yaml`。将挂载根、环境 ID 和锁目录改为现场值，确保执行账号能在挂载中创建测试目录。

```yaml
environment:
  id: dev-cluster
  lock: {directory: /srv/dingofs-test-locks}
  mode: attached
  driver: dingofs
  clients:
    instances:
      client1:
        mount: /mnt/my-dingofs
```

在项目根目录使用仓库提供的 `smoke` 套件。Runner 通过已有挂载读写，结束后保留客户端和挂载。[已有挂载套件](../configs/suites/filesystem/existing-mounts.yaml)

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/filesystem/existing-mounts.yaml
env_file=/home/your-user/dingofs-dev.yaml

"$runner" validate --config "$config" --environment "$env_file"
"$runner" run --config "$config" --environment "$env_file" --suite smoke
```

## 远端 Attached 客户端

在 `environment.hosts` 中声明 SSH 主机，在 v3 的 `attached.clients.client1`、`client2` 中分别填写 `host` 和该主机上的 `mount`。在 `attached.expected_mount` 指定经确认的来源和根目录。Group 使用 `mode: attached` 和同名客户端，保留挂载的实际参数。远端可使用 SSH 密钥或密码文件，端口默认 22，连接超时默认 8 秒。省略 `remote_helper` 时 Runner 自动分发本次构建；使用预装程序时，查找顺序为客户端实例、命名主机、环境客户端默认设置。[双主机环境示例](../configs/environments/16-tikv.yaml) · [远端 Helper 配置](remote-helper-deployment.md)

跨主机读写时，两个挂载要指向同一文件系统，两个执行账号都要能访问用例目录。需要显式指定目录和文件权限时，在 Group 中设置 `cross_host_permissions`。Runner 会在执行前验证实际访问能力。[客户端拓扑](client-topology.md)

## Managed 客户端

在环境中声明控制端使用的 `dingo_binary`、单个 MDS 地址、文件系统策略，以及客户端节点上的程序、基础配置和工作根目录。以下为 v3 公共环境片段。角色按 `managed.hosts` 顺序分配。在线运行时请确保能通过 SSH 访问协调节点。

```yaml
version: 3
environment:
  id: example
  hosts:
    node-a: {address: tester@node-a}
    node-b: {address: tester@node-b}
  driver: dingofs
  filesystem: {mode: existing, name: dingofs-main-auto}
  dingo_binary: /home/dingofs/.dingo/bin/dingo
  mds: ["10.220.32.42:26900"]
  cleanup_timeout: 5m
  managed:
    hosts: [node-a, node-b]
    binary: /absolute/path/to/dingo-client
    base_config: templates/client.conf
    work_root: /absolute/local/work
    port_range: [12000, 12100]
    lifecycle: {health_timeout: 60s}
```

- **文件系统**。用 `existing` 借用已有文件系统，或用 `create` 为每组创建测试文件系统。涉及文件系统管理操作的 Group 还需要显式传入 `--allow-filesystem-control`。[文件系统生命周期](filesystem-lifecycle.md) · [管理权限](filesystem-admin.md)
- **端口**。公共清单使用 `managed.port_range` 分配动态端口。同机并行实例使用不同端口。旧版实例仍可指定 `dummy_server_port`。[运行时端口](client-runtime-ports.md)
- **超时**。`managed.lifecycle` 分别限制健康检查、卸载和进程退出。`environment.cleanup_timeout` 控制组清理时间，两种模式共用。各值为 1 秒至 10 分钟，`cleanup_timeout` 至少覆盖 `unmount_timeout` 与 `stop_timeout` 之和。环境升级和准备适配器另有超时。[环境准备与升级](unified-environment-upgrade.md)

## 远程缓存

普通读写可以借用已有缓存组。Profile 使用逻辑名（如 `cache_group_ref: shared`），环境把它绑定到实际组，并声明预期成员。

```yaml
environment:
  remote_cache:
    borrowed:
      group: client-gn-auto
      members:
        - "10.220.32.40:50020"
        - "10.220.32.41:50020"
        - "10.220.32.42:50022"
```

v3 中 `borrowed` 自动绑定逻辑名 `shared`，管理命令默认使用 `environment.dingo_binary`。在线计划和执行会核对已有组的端点、状态和权重。多组或独立成员配置可使用高级字段 `bindings` 与 `borrowed_groups`。

临时缓存使用 `remote_cache.isolated`，填写主机、监听 IP、工作根和按用途预留的端口。只声明需要的 `members`、`joint`、`capacity`。客户端的 `environment.managed` 单独控制客户端生命周期。参阅[配置示例及模板命令](../configs/environments/README.md#新环境如何配置专用缓存)和[缓存资源生命周期](cache-resource-lifecycle.md)。

## 组件配置文件

| 模式 | 配置字段 | 用途 |
| --- | --- | --- |
| Managed 客户端 | `base_config` | 主机设置优先于环境默认值，旧版还支持实例级设置。Runner 读取选中的一个基础文件，依次应用 Profile 和框架分配的运行参数，生成私有 `client.conf`。 |
| Attached 客户端 | `attached.clients.<角色>.config_file`（旧版为 `clients.instances`） | 只读采集现有配置。采集失败时记录 `unknown` 和原因，保留挂载。 |
| 借用缓存成员 | `remote_cache.borrowed_groups.<组>.member_configs` | 按预期成员端点指定配置文件。已声明的文件探测失败会阻断相应准备步骤。 |

托管客户端与隔离缓存可使用内置配置引用或所属节点上的绝对路径。已有挂载与借用缓存仅使用节点绝对路径。`validate` 检查字段和路径格式，`plan` 只读探测，`run` 重新读取。快照记录路径、摘要和脱敏参数；判断参数是否实际生效还需查看运行时证据。

40 环境的客户端和隔离缓存使用随程序编译的公共配置。[配置与版本选择](../configs/environments/README.md#客户端与隔离缓存配置)

已启动的 Managed 客户端在 `report.json` 的 `client_configs[]` 中各有一条记录。组内多次启动同一角色会按启动顺序各留一条。`base_config` 是本次读取的基础文件快照，`snapshot` 是生成文件快照，两者均含来源标识或节点路径、文件原始字节的 SHA-256 和脱敏参数。`config_overrides` 列出与 Profile 或运行参数重名的基础键。`status: generated` 记录配置已生成，客户端就绪结果另见组报告。

```bash
jq '.client_configs[]? | select(.status == "generated") |
  {group_id, role, host, base: .base_config.path, base_sha256: .base_config.sha256,
   client_conf: .snapshot.path, log_dir: .snapshot.flags.log_dir}' /path/to/run/report.json
```

### 覆盖基础文件中的参数

公共清单在 `managed` 和 `hosts.<主机>` 下使用 `base_config_overrides`。节点本地任务禁止转发此字段。版本 1 另支持 `clients.instances.<角色>`。每个键独立合并，优先级从低到高为基础文件、环境默认、主机、实例、角色 Profile、运行参数。可以添加目标二进制模板支持的新参数，基础文件可省略。

```yaml
# 版本 1 的 environment.clients 片段
settings:
  base_config: templates/client.conf
  base_config_overrides: {log_v: 2}
instances:
  client1: {host: node40}
  client2:
    host: node41
    base_config_overrides:
      log_v: {from_env: DINGOFS_CLIENT2_LOG_V}
```

键名使用省略 `--` 的参数名。值支持字符串、布尔值和数字，包括空字符串、false 和 0。使用 `{from_env: NAME}` 时，在线 plan/run 从控制端读取变量，缺失时报错。运行器使用目标节点二进制的 `--tmpl` 校验参数名。客户端的缓存和日志目录、前台模式、资源身份和监控端口由环境拓扑及运行时分配控制。

专用缓存节点在 `remote_cache.isolated_pools.<池>.nodes.<节点>` 下使用同一字段。如下片段使端口探测、资源锁、成员地址和生成的 cache.conf 共用同一端口。

```yaml
base_config_overrides:
  listen_port: {from_env: DINGOFS_CACHE_PORT}
  log_v: 2
```

`listen_ip` 和 `listen_port` 也可直接写在节点上，两处显式取值须一致。成员 ID、组名、MDS、会话目录和前台模式由缓存会话提供。借用组只读取 `member_configs` 快照。

## 统一运行配置

角色组合可以直接写入 `environment_profiles`，或由 `environment_profiles_file` 引入独立矩阵。下面的 Suite 片段可放在 `configs/suites/consistency/`。

```yaml
version: 4
profile_files: [../../profiles/clients/local.yaml, ../../profiles/clients/remote-shared.yaml]
environment_profiles_file: ../../profiles/topologies/single-client.yaml
suites:
  integration:
    cases:
      - fs.smoke
      - data.overwrite
      - cache.local_disk_read
    matrix:
      - cases: all
        profiles: all
run:
  timeout: 5m
  jobs: 1
  group_jobs: 1
```

基础读写用例在所有选中配置中运行。专项用例还须满足自己的路径及观测要求，离线计划列出逐项差异。每个批次按角色从 `client1` 起绑定独立客户端。借用缓存组和专用缓存服务均由环境 Profile 的 `resources` 明确指定。普通任务复用相同环境，但各自拥有独立目录、操作上下文与清理记录。`run.jobs` 控制批内并发，`run.group_jobs` 控制并发批次数。[调度和隔离](group-parallel-execution.md)

## 一致性契约

Group 将使用同一套配置的用例编到一起，共用挂载和资源。判定规则来自用例和具体步骤。同一组内可以先验证关闭后首次打开，再验证缓存过期，不需要重新挂载或更换组。旧文件中的 `consistency_contract: final-consistency` 和 `consistency_window: 10s` 仅兼容读取，不传给用例。

| 用例契约 | 判定时机与通过条件 |
| --- | --- |
| `close-to-open` | 每次写端成功关闭后，读端立即首次打开目标文件。读取前不做读端 stat，不等待 TTL，不重试。首次内容、长度或同轮元数据不符即失败。 |
| `cache-expiry` | 写端完成对应操作后开始计时，读端按下表等待并发起一轮检查。 |
| `atomicity` | 按操作逐次判定。以并发 rename 覆盖为例，每次读取必须是已开始发布的完整版本，缺失、短读、混合内容或未知版本都会失败。循环结束后，严格改名立即核验，普通改名按读端缓存边界核验。 |
| `file-handle` | 操作返回后立即核验原句柄的语义，另行判断重新打开的结果。`data.unlink_open_fd` 立即读旧句柄，原路径按 Dentry 边界检查 ENOENT。 |
| `final-consistency` | 普通最终可见性用例默认等待 10 秒，可在用例 YAML 顶层写 `consistency_window: 5s` 等大于零且不超过 60 秒的时长。该设置只适用于普通最终一致性。 |

| 读端缓存 | 判定时间 | TTL 为 0 / 5 / 10 / 30 秒时的等待秒数 |
| --- | --- | --- |
| Inode 属性 | `vfs_meta_inode_attr_ttl_s` | 0 / 5 / 10 / 30 |
| Dentry | `vfs_meta_dentry_cache_ttl_s + 1s` | 1 / 6 / 11 / 31 |
| Chunk | `vfs_meta_chunk_fresh_time_s + 1s` | 1 / 6 / 11 / 31 |

Inode 在等于 TTL 时已过期。Dentry 和 Chunk 在整秒等于 TTL 时仍可能有效，需要跨过下一秒。Chunk 参数在客户端启动时确定，测试过程不修改它。默认值为 10 秒时，检查时间固定为 11 秒。`data.chunk_cache_matrix` 分别使用热读端和冷读端的配置，验证跨块读回结果。该结果本身不能证明指定缓存层发生过命中。

### 并发和句柄用例的跨端终态

每个实例从参与端的启动记录或已核验挂载的运行参数取值，缺少证据时不能判为通过。FUSE 等待时间取 `fuse_attr_cache_timeout_s` 和 `fuse_entry_cache_timeout_s` 的较大值。下表的路径等待时间取 FUSE 等待时间和 Dentry 边界的较大值。相关缓存同时计时。等待期间不探测跨端目标，到点只检查一轮。报告的 `cache_boundaries` 记录角色、参数、时长和来源，`observations` 中的 `*/final-boundary` 记录实际等待。

| 场景 | 立即检查 | 跨端终态 |
|---|---|---|
| `data.shrink_read_race` | 并发读只能返回完整原文或准确的截短前缀。第三端在竞争结束后立即读取 | 第二端等待 FUSE 超时后重开并检查全文和大小 |
| `data.writeback_rename_held_fd` | 第三端通过原句柄读取旧文件 | 第二端按路径等待时间首次打开新版 |
| 普通及远程缓存 Rename 覆盖 | 并发读取的合法版本、长度和重叠证据 | 第二端按路径等待时间核验最终版本。远程场景继续核验缓存命中 |
| `meta.rename_overwrite_strict` | 读端的 FUSE 属性、目录项和 VFS inode、dentry 四个超时必须为 0 | 不等待，首次读取必须是最终版本 |
| 并发创建与删除、并发改名、改名与删除竞争 | 每轮核验操作返回值和各自成功变更的路径，第三端立即核验终态。对同一源名的改名和删除只能有一方成功 | 第一端和第二端均预热过，按两端路径等待时间的较大值检查完整视图 |
| `meta.unlink_open_race` | 每轮核验打开和删除的合法结果，写端立即核验删除终态 | 预热读端按路径等待时间核验目录、stat 和打开结果 |

`meta.remote_metadata_matrix` 创建后使用 Inode 边界，覆盖和截断取 Inode 边界与 FUSE 等待时间的较大值，改名使用路径等待时间。要单独验证 inode TTL，可在 [metadata-cache](../configs/suites/consistency/metadata.yaml) 选择相同数据缓存模式下的 `reader-fuse-off` 和 `reader-fuse-inode-off`。两者都关闭读端 FUSE 属性、目录项和 readdir 缓存，后者将 inode TTL 设为 0，覆盖和截断后立即检查。保留 FUSE 缓存的组合用于端到端验证。

### 其他改名流程

下表中的改名流程按指定步骤使用 Dentry 边界，其余步骤保留用例的普通窗口。预先查找不存在路径的 negative dentry 场景可能涉及 FUSE 负缓存，保留普通最终可见性判定。

| 用例 | 计时起点 | 检查阶段 |
| --- | --- | --- |
| `meta.batch_namespace_visibility` | 写端完成整批改名和删除 | `mutate` |
| `meta.directory_tree_rename_visibility` | 写端完成目录树改名 | `rename` |
| `meta.rename_recreate_old_visibility` | 写端完成改名，尚未重建旧路径 | `rename` |
| `meta.rename_visibility` | 写端将 old 改为 new，随后删除已被读端查过的 new | 改名和删除两次分别计时 |

已有挂载配置了 `cache_metrics_port` 时，先核对挂载点和文件系统身份，再读取运行时参数。端点无法验证、必需参数缺失或无效时返回 ERROR。未配置端口时读取配置快照。托管客户端优先使用就绪时从进程读取的生效参数（`launch`），核对 PID 和启动标识后取值。缺少该证据时依次使用最终配置快照、读端 Profile、环境覆盖项。没有配置证据时采用默认值 10 秒。显式 0 保留原意。

报告中的 `consistency_contract` 标明用例规则，`publication_window` 标明普通步骤的窗口，`cache_boundaries` 记录每个读端的参数、来源、TTL 和判定时间。改名用例保留 `rename_boundary`。实际发起与完成时刻见 `observations` 中的 `round_started_elapsed` 和 `elapsed`。可通过[用例定义与检查项](../internal/cases/README.md)查看步骤。

### 严格 CTO 基线和缓存对照

使用[严格 CTO 矩阵](../configs/suites/consistency/cto-matrix.yaml)复用[同一份 7 个用例清单](../configs/profiles/cases/cto.yaml)。先用 `cto-baseline` 检查双端直接 I/O 和两个句柄场景，再用 `cto-matrix` 比较四组结果。两个命令都会执行跨客户端直接 I/O 的 7 项，汇总时分开计数。

```bash
runner=./bin/dingofs-test-runner
env_file=configs/environments/16-tikv.yaml
matrix=configs/suites/consistency/cto-matrix.yaml
"$runner" run --environment "$env_file" --config "$matrix" --suite cto-baseline
"$runner" run --environment "$env_file" --config "$matrix" --suite cto-matrix
"$runner" run --environment "$env_file" --config configs/suites/consistency/cache-expiry.yaml
```

| 环境配置 | DingoFS 挂载数 | 读写端设置 | CTO 项数 |
| --- | ---: | --- | ---: |
| `single.cto.direct` | 1 | 直接 I/O 基线 | 7 |
| `dual.cto.direct` | 2 | 直接 I/O 基线 | 7 |
| `single.cto.cached` | 1 | 本地读缓存，保留客户端默认元数据及页缓存设置 | 7 |
| `dual.cto.cached` | 2 | 本地读缓存，保留客户端默认元数据及页缓存设置 | 7 |

[客户端配置](../configs/profiles/clients/cto.yaml)在每个基线客户端启动时设置 `fuse_enable_direct_io=true`、`fuse_enable_keep_cache=false`、`fuse_attr_cache_timeout_s=0`、`fuse_entry_cache_timeout_s=0`、`vfs_meta_inode_attr_ttl_s=0`、`vfs_meta_dentry_cache_ttl_s=0`、`vfs_meta_chunk_fresh_time_s=0` 和 `vfs_meta_warmup_small_file_enable=false`。就绪检查核对启动参数，缺失或不匹配会阻止执行。可按 `report.json` 的 `client_configs[].launch.observed_flags` 核对每个进程，Chunk 在运行期间保持启动值。缓存对照使用 `local-read-cache`。两组均关闭写回、保留 stage 开关，不使用远程缓存组。

[单挂载拓扑](../configs/profiles/topologies/cto.yaml)显式指定 `same_client_cto: true`。仅限一个托管挂载和严格 CTO 用例，报告模式为 `same-mount-cto`。事件里的 client1、client2 分别是写、读执行进程，共用同一个 DingoFS 客户端。首次打开前没有等待或重试。单挂载的 fsync 基线在关闭前通过写入 FD 采集属性，覆盖及变更用例在首次读回后检查写端属性，防止路径查询提前刷新缓存。双挂载仍校验客户端挂载独立性。单独复测某一组可在矩阵命令后加 `--environment-profile dual.cto.cached` 等选项。

单独运行严格矩阵时，两种缓存配置使用相同断言，读到旧版或混合内容都记录为失败。判断缓存开启时的产品行为要结合对应挂载的一致性承诺。[缓存过期专项](../configs/suites/consistency/cache-expiry.yaml)在同一主机创建独立挂载，分别检查 Inode、Dentry 和双读端 Chunk 的实际到期边界。

#### 复用同一套用例按配置判断

`cto-matrix` 的两个执行模式共用 [7 个用例](../configs/profiles/cases/cto.yaml)和 [4 组配置](../configs/profiles/topologies/cto.yaml)。不指定模式时保持 `strict_cto`，用于检查首次打开立即可见。需要按缓存配置运行时选择 `auto`。[全量清单](../configs/runs/full.yaml)仅为该矩阵指定 `cto_mode: auto`，发布必测继承这一选择。独立的 `cache-expiry` 使用同机多挂载，分别检查三个缓存层。

```bash
./bin/dingofs-test-runner run --environment configs/environments/16-tikv.yaml \
  --config configs/suites/consistency/cto-matrix.yaml --suite cto-matrix \
  --cto-mode auto
```

| 测试场景 | `strict_cto` | `auto` |
|---|---|---|
| 同一挂载，任意缓存配置 | 立即 | 立即 |
| 跨挂载，无缓存基线 | 立即 | 立即 |
| 跨挂载，默认缓存，首次创建或 V1 预热 | 立即 | 立即 |
| 跨挂载，默认缓存，更新已预热文件 | 立即 | 每次关闭后 11 秒 |

用例的 `publication` 声明需要关注的缓存层和更新阶段。例如覆盖、追加、伸缩和跨块定位写均使用以下声明。

```yaml
publication:
  cache_layers: [inode, dentry, chunk]
  updates: [v2, v3]
```

`auto` 使用读端已核验的启动参数或挂载运行时参数。仅对声明的更新阶段取启用层边界的最大值。Inode 取 TTL，Dentry 和 Chunk 各加 1 秒，零值层跳过。所有相关 TTL 均为零时立即检查。缺少有效参数、数值非法或 FUSE 属性和目录项超时超出当前 VFS 判断窗口时，框架报告配置错误。Group 没有统一等待时间。

每次更新都从写端成功关闭计时，读端到点前不访问文件。到点只做一次校验，不轮询。旧句柄重开用例在 `held-rewrite` 阶段等待，旧句柄在此期间保持打开，到点后关闭并立即重新打开，再校验完整内容。首次创建用例没有更新阶段。并发原子性、其他文件句柄语义和独立缓存过期专项沿用原判断。

报告中的 `cto_policy` 记录模式、原因、更新阶段和等待秒数，`consistency_contract` 表示该实例的实际判断契约。边界参数及来源见 `cache_boundaries`，实际发起时间见 `observations[].round_started_elapsed`，单位为纳秒。延迟首读通过只能说明该次采样符合过期一致性要求。`--cto-expiry-control` 用于严格模式失败后的额外诊断，不能与 `--cto-mode auto` 同用。

#### 跨客户端首次打开失败后的缓存过期对照

```bash
./bin/dingofs-test-runner run --environment configs/environments/16-tikv.yaml \
  --config configs/suites/consistency/cto-matrix.yaml --suite cto-matrix \
  --environment-profile dual.cto.cached --cto-expiry-control
```

`--cto-expiry-control` 默认关闭。开启后，覆盖、缩短、扩展、追加和跨 Chunk 覆盖这五项在跨客户端 V2 或 V3 首次打开校验失败且已有观测时追加诊断。只读一次原文件，再在独立文件预热上一版并重做同一变更，后者到达对照点才首次打开新版。两次分别从各自写端成功关闭计时，按读端 `max(Inode TTL, Dentry TTL + 1s, Chunk 新鲜期 + 1s)` 发起读取。默认缓存组每项约增加 22 秒和文件读写开销。缺少 TTL 依据时记录诊断错误，严格 CTO 结果独立保留。

报告中 `observations` 保留原观测，`cto_expiry_controls` 单列对照。内容按长度和 SHA-256 区分目标版、上一版和其他内容。对照通过还要求文件大小和 mtime 与写端一致。详情见[两轮实测](validation-16-tikv-cto-expiry-20261228.md)。

## 选择与执行

以下命令在项目根目录运行。40 环境按环境 ID 自动使用 node40 协调，无需配置锁目录。

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/consistency/namespace.yaml
env_file=configs/environments/40-dingofs.yaml

"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --config "$config" --environment "$env_file" --suite integration --describe
"$runner" run --config "$config" --environment "$env_file" --suite integration
```

`validate` 离线检查配置，`plan` 在线探测前提，`run` 执行并记录结果。使用 `--config` 时，后两者须显式选择一个 Suite。跨文件运行时，run-file v1 为所有选择指定同一环境，v2 按清单逐批选择环境，v3 支持共享环境的控制端和 Worker 路由。[多文件运行](multi-suite-runs.md)

## 报告与退出码

默认在 `output/runs/<RunID>/` 保存 `report.json`、`report.md` 和 `junit.xml`。显式指定的 `run.output` 会替换 `output/runs`，Suite 级别的 `suites.<名称>.output` 优先。批次运行会分别输出报告路径。[查看结果](../README.md#查看结果)

| 退出码 | 含义 |
| --- | --- |
| 0 | 适用项全部通过且执行、清理成功。验收完整套件还应检查 `suite_complete`，存在 SKIP 时该字段为 false。 |
| 1 | 用例断言失败。 |
| 2 | 配置、执行或清理出错。 |
| 3 | 覆盖不足、全部跳过、结果为 INCONCLUSIVE 或仅观测（OBSERVED）。 |
| 130 | 运行取消。 |
