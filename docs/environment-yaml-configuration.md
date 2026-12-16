# 环境 YAML 配置指南

每套集群维护一份公共环境文件，再用 Suite 指定客户端的归属和要运行的用例。已有挂载选 Attached，需要框架启动客户端、切换缓存参数或重挂载时选 Managed。[仓库环境清单](../configs/environments/README.md)

| 要配置什么 | 写在哪里 | 示例 |
| --- | --- | --- |
| 实际资源和访问方式 | 环境文件的 `environment` 下，包含环境 ID、锁目录、主机、客户端实例、文件系统及缓存资源 | [16 TiKV 双模式](../configs/environments/16-tikv.yaml) · [40 Managed](../configs/environments/40-dingostore.yaml) |
| 客户端启动参数 | Managed Profile，内联于 `profiles` 或由 `profile_files` 导入 | [Profile 使用说明](../configs/profiles/README.md) |
| 哪些角色执行哪些用例 | Suite 的 `coverage_rules` 用 `cases` 和 `profiles` 指定用例及环境组合，角色绑定在 `environment_profiles` 中 | [跨客户端一致性套件](../configs/suites/managed/client/consistency.yaml) |

## 选择环境文件

正式套件通常用 `--environment` 指定环境，可使用仓库外文件。该选项完整替换配置中的环境及缓存绑定。省略时，Suite 需内联 `environment` 或以 `environment_file` 引用环境。后者相对 Suite 文件解析，目标须在项目的 `configs/environments/` 下。公共资源清单使用 `version: 3`，仍支持独立的 v2 清单，Suite 使用 `version: 4`。省略环境版本或使用版本 1 时继续按旧式实例清单解析。

[公共环境维护说明](../configs/environments/README.md)列出了新版字段和专项入口。`validate --environment FILE` 独立检查 v2 和 v3 公共清单，包含未选中的主机、已有挂载、缓存池和绑定。指定 `--config` 后还会核对套件角色和资源需求。

在线 `plan` 和 `run` 需要稳定的 `environment.id` 和 `environment.lock.directory`，缺省项分别取自 `DINGOFS_ENVIRONMENT_ID` 和 `DINGOFS_ENV_LOCK_DIR`。同一集群的 Attached、Managed 和不同拓扑共用环境锁。单控制机可使用固定本地目录，多控制机须共享支持跨主机 `flock` 的目录。[环境锁配置](environment-lock.md)

## 本机 Attached 开发自测

将以下内容保存为个人环境文件，例如 `/home/your-user/dingofs-dev.yaml`。将挂载根、环境 ID 和锁目录改为现场值，确保执行账号能在挂载中创建测试目录。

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

在项目根目录使用仓库提供的 `smoke` 套件。Runner 通过已有挂载读写，结束后保留客户端和挂载。[本机 Attached 示例](../examples/local-attached.yaml)

```bash
runner=./bin/dingofs-test-runner
config=examples/local-attached.yaml
env_file=/home/your-user/dingofs-dev.yaml

"$runner" validate --config "$config" --environment "$env_file"
"$runner" run --config "$config" --environment "$env_file" --suite smoke
```

## 远端 Attached 客户端

在 `environment.hosts` 中声明 SSH 主机，在 v3 的 `attached.clients.client1`、`client2` 中分别填写 `host` 和该主机上的 `mount`。在 `attached.expected_mount` 指定经确认的来源和根目录。Group 使用 `mode: attached` 和同名客户端，保留挂载的实际参数。远端可使用 SSH 密钥或密码文件，端口默认 22，连接超时默认 8 秒。省略 `remote_helper` 时 Runner 自动分发本次构建；使用预装程序时，查找顺序为客户端实例、命名主机、环境客户端默认设置。[双主机环境示例](../configs/environments/16-tikv.yaml) · [远端 Helper 配置](remote-helper-deployment.md)

跨主机读写时，两个挂载要指向同一文件系统，两个执行账号都要能访问用例目录。需要显式指定目录和文件权限时，在 Group 中设置 `cross_host_permissions`。Runner 会在执行前验证实际访问能力。[客户端拓扑](client-topology.md)

## Managed 客户端

在环境中声明控制端使用的 `dingo_binary`、单个 MDS 地址、文件系统策略，以及客户端节点上的程序、基础配置和工作根目录。以下为 v3 公共环境片段。角色按 `managed.hosts` 顺序分配。在线运行还需按上文配置环境锁。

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
    base_config: /home/dingofs/dingofs-test/config/client-base.conf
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

这些文件均使用所属节点上的绝对路径。`validate` 检查字段和路径格式，`plan` 只读探测，`run` 重新读取。快照记录路径、摘要和脱敏参数；判断参数是否实际生效还需查看运行时证据。

40 的基础文件保留 node40 原挂载客户端的完整显式参数。安装到节点后，Runner 合并环境 YAML 的 `base_config_overrides` 和选中角色的 Profile，再将本次 `log_dir`、`cache_dir` 和已分配端口写入该角色的 `client.conf`。[40 环境安装命令](../configs/environments/README.md#40-客户端基础配置)

已启动的 Managed 客户端在 `report.json` 的 `client_configs[]` 中各有一条记录。组内多次启动同一角色会按启动顺序各留一条。`base_config` 是本次读取的基础文件快照，`snapshot` 是生成文件快照，两者均含节点上的路径、文件原始字节的 SHA-256 和脱敏参数。`config_overrides` 列出与 Profile 或运行参数重名的基础键。`status: generated` 记录配置已生成，客户端就绪结果另见组报告。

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
  base_config: /home/dingofs/dingofs-test/config/client-base.conf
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

角色组合可以直接写入 `environment_profiles`，或由 `environment_profiles_file` 引入独立矩阵。下面的 Suite 片段可放在 `configs/suites/managed/client/`。

```yaml
version: 4
profile_files: [../../../profiles/clients/local.yaml, ../../../profiles/clients/remote-shared.yaml]
environment_profiles_file: ../../../profiles/topologies/single-client.yaml
suites:
  integration:
    coverage_rules:
      - profiles: all
        cases:
          - fs.smoke
          - data.overwrite
          - cache.local_disk_read
run:
  timeout: 5m
  jobs: 1
  group_jobs: 1
```

基础读写用例在所有选中配置中运行。专项用例还须满足自己的路径及观测要求，离线计划列出逐项差异。每个批次按角色从 `client1` 起绑定独立客户端。借用缓存组和专用缓存服务均由环境 Profile 的 `resources` 明确指定。普通任务复用相同环境，但各自拥有独立目录、操作上下文与清理记录。`run.jobs` 控制批内并发，`run.group_jobs` 控制并发批次数。[调度和隔离](group-parallel-execution.md)

## 一致性契约

多客户端 Group 使用 `final-consistency`，观察窗口固定为 10 秒。写端完成发布后，读端在 10 秒边界发起最终检查，按用例核对内容、长度或元数据。基础可见性检查在边界前静默等待，持续读取用例可在窗口内采样。报告中的 `observations` 记录实际观察时间。[用例定义与检查项](../internal/cases/README.md)

## 选择与执行

以下命令在项目根目录运行。40 环境文件已提供环境 ID，请将锁目录替换为现场值。

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/managed/client/consistency.yaml
env_file=configs/environments/40-dingostore.yaml
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks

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
