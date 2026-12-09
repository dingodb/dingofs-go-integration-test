# 环境 YAML 配置指南

先按客户端的归属选择环境文件，再用 Suite 指定要运行的用例。已有挂载选 Attached，需要框架启动客户端、切换缓存参数或重挂载时选 Managed。[仓库环境清单](../configs/environments/README.md)

| 要配置什么 | 写在哪里 | 示例 |
| --- | --- | --- |
| 实际资源和访问方式 | 环境文件的 `environment` 下，包含环境 ID、锁目录、主机、客户端实例、文件系统及缓存资源 | [16 TiKV Attached](../configs/environments/16-tikv.yaml) · [40 Managed](../configs/environments/40-dingostore.yaml) |
| 客户端启动参数 | Managed Profile，内联于 `profiles` 或由 `profile_files` 导入 | [Profile 使用说明](../profiles/README.md) |
| 哪些角色执行哪些用例 | Suite 配置中的 `groups`、`case_sets` 和 `suites`，用 `run` 设置输出目录、超时和并发 | [跨客户端一致性套件](../configs/suites/managed/cross-client-consistency.yaml) |

## 选择环境文件

正式套件通常用 `--environment` 指定环境，可使用仓库外文件。该选项完整替换配置中的环境及缓存绑定。省略时，Suite 需内联 `environment` 或以 `environment_file` 引用环境。后者相对 Suite 文件解析，目标须在项目的 `configs/environments/` 下。独立环境文件可省略版本或使用 `version: 1`，Suite 配置使用 `version: 3`。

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

在项目根目录使用仓库提供的 `developer` 组。Runner 通过已有挂载读写，结束后保留客户端和挂载。[本机 Attached 示例](../examples/local-attached.yaml)

```bash
runner=./bin/dingofs-test-runner
config=examples/local-attached.yaml
env_file=/home/your-user/dingofs-dev.yaml

"$runner" validate --config "$config" --environment "$env_file"
"$runner" run --config "$config" --environment "$env_file" --group developer
```

## 远端 Attached 客户端

在 `environment.hosts` 中声明 SSH 主机，在 `clients.instances.client1`、`client2` 中分别填写 `host` 和该主机上的 `mount`。Group 引用同名客户端，使用已有挂载的实际参数。远端可使用 SSH 密钥或密码文件，端口默认 22，连接超时默认 8 秒。省略 `remote_helper` 时 Runner 自动分发本次构建；使用预装程序时，查找顺序为客户端实例、命名主机、环境客户端默认设置。[双主机环境示例](../configs/environments/16-tikv.yaml) · [远端 Helper 配置](remote-helper-deployment.md)

跨主机读写时，两个挂载要指向同一文件系统，两个执行账号都要能访问用例目录。需要显式指定目录和文件权限时，在 Group 中设置 `cross_host_permissions`。Runner 会在执行前验证实际访问能力。[客户端拓扑](client-topology.md)

## Managed 客户端

在环境中声明控制端使用的 `dingo_binary`、单个 MDS 地址、文件系统策略，以及客户端节点上的程序和工作根目录。以下是环境片段，在线运行还需按上文配置环境锁。

```yaml
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: dingofs-main-auto}
  dingo_binary: /home/dingofs/.dingo/bin/dingo
  mds: ["10.220.32.42:26900"]
  clients:
    settings:
      binary: /absolute/path/to/dingo-client
      work_root: /absolute/local/work
      lifecycle: {health_timeout: 15s, unmount_timeout: 2s, stop_timeout: 10s, cleanup_timeout: 15s}
    instances: {client1: {}, client2: {}, client3: {}}
```

- **文件系统**。用 `existing` 借用已有文件系统，或用 `create` 为每组创建测试文件系统。涉及文件系统管理操作的 Group 还需要显式传入 `--allow-filesystem-control`。[文件系统生命周期](filesystem-lifecycle.md) · [管理权限](filesystem-admin.md)
- **端口**。在实例中指定 `dummy_server_port`，或用 `clients.settings.runtime.ports.range` 分配动态端口。实例固定端口优先，同机并行实例使用不同端口。[运行时端口](client-runtime-ports.md)
- **超时**。`lifecycle` 分别限制健康检查、卸载、进程退出和组清理。各值为 1 秒至 10 分钟，`cleanup_timeout` 至少覆盖 `unmount_timeout` 与 `stop_timeout` 之和。环境升级和准备适配器另有超时。[环境准备与升级](unified-environment-upgrade.md)

## 远程缓存

普通读写可以借用已有缓存组。Profile 使用逻辑名（如 `cache_group_ref: shared`），环境把它绑定到实际组，并声明预期成员。

```yaml
environment:
  remote_cache:
    bindings: {shared: client-gn-auto}
    borrowed_groups:
      client-gn-auto:
        dingo_binary: /home/dingofs/.dingo/bin/dingo
        expected_members:
          - "10.220.32.40:50020"
          - "10.220.32.41:50020"
          - "10.220.32.42:50022"
```

`plan` 和 `run` 核对借用组的成员端点、在线状态和权重。Profile 也可直接指定 `cache_group`，空字符串表示不用远程缓存。测试缓存成员启停、容量或恢复时，在环境的 `remote_cache.isolated_pools` 中声明测试节点，在 Group 的 `resources.cache` 中引用资源池。框架仅管理本次分配的专用实例。[缓存资源生命周期](cache-resource-lifecycle.md)

## 组件配置文件

| 模式 | 配置字段 | 用途 |
| --- | --- | --- |
| Managed 客户端 | `base_config` | 实例设置优先于命名主机，再到环境默认值。Runner 读取选中的一个基础文件，依次应用 Profile 和框架分配的运行参数，生成私有 `client.conf`。 |
| Attached 客户端 | `clients.instances.<角色>.config_file` | 只读采集现有配置。采集失败时记录 `unknown` 和原因，保留挂载。 |
| 借用缓存成员 | `remote_cache.borrowed_groups.<组>.member_configs` | 按预期成员端点指定配置文件。已声明的文件探测失败会阻断相应准备步骤。 |

这些文件均使用所属节点上的绝对路径。`validate` 检查字段和路径格式，`plan` 只读探测，`run` 重新读取。快照记录路径、摘要和脱敏参数；判断参数是否实际生效还需查看运行时证据。

## 统一运行配置

以下 Suite 示例假设文件位于 `configs/suites/managed/`。Group 引用环境中同名的客户端实例，指定各角色的 Profile 和用例。

```yaml
version: 3
environment_file: ../../environments/40-dingostore.yaml
profile_files: [../../../profiles/client-cache-modes.yaml]
case_sets:
  append: [data.append_visibility]
groups:
  append-baseline:
    clients:
      client1: {profile: cache-mode-no-cache}
      client2: {profile: cache-mode-no-cache}
    case_sets: [append]
suites:
  append-visibility:
    groups: [append-baseline]
    output: /tmp/append-results
run:
  output: /tmp/dingofs-test-results
  timeout: 5m
  seed: 1
  jobs: 1
  group_jobs: 1
```

组内角色从 `client1` 起连续编号。先展开 `case_sets`，再追加 `cases`，重复 ID 会报错。加载器校验整份配置中的 Group，选择其中一组执行时也要满足其余组的配置引用。`run.jobs` 控制组内用例并发，`group_jobs` 控制组间并发，两者均默认 1，最大 4。[调度和隔离](group-parallel-execution.md)

## 一致性契约

多客户端 Group 使用 `final-consistency`，观察窗口固定为 10 秒。写端完成发布后，读端在 10 秒边界发起最终检查，按用例核对内容、长度或元数据。基础可见性检查在边界前静默等待，持续读取用例可在窗口内采样。报告中的 `observations` 记录实际观察时间。[用例定义与检查项](../internal/cases/README.md)

## 选择与执行

以下命令在项目根目录运行。40 环境文件已提供环境 ID，请将锁目录替换为现场值。

```bash
runner=./bin/dingofs-test-runner
config=configs/suites/managed/cross-client-consistency.yaml
env_file=configs/environments/40-dingostore.yaml
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks

"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --config "$config" --environment "$env_file" --group writer-reader-baseline --describe
"$runner" run --config "$config" --environment "$env_file" --group writer-reader-baseline
```

`validate` 离线检查配置，`plan` 在线探测前提，`run` 执行并记录结果。使用 `--config` 时，后两者须显式选择一个 Group 或 Suite。要运行完整套件，将上例的 `--group writer-reader-baseline` 换成 `--suite cross-client-regular-all`。跨文件运行时，run-file v1 为所有选择指定同一环境，v2 按清单逐批选择环境。[多文件运行](multi-suite-runs.md)

## 报告与退出码

单次 Run 在 `<output>/<RunID>/` 保存 `report.json`、`report.md` 和 `junit.xml`。Group 使用 `run.output`，Suite 优先使用 `suites.<名称>.output`。批次运行会分别输出报告路径。[查看结果](../README.md#查看结果)

| 退出码 | 含义 |
| --- | --- |
| 0 | 适用项全部通过且执行、清理成功。验收完整套件还应检查 `suite_complete`，存在 SKIP 时该字段为 false。 |
| 1 | 用例断言失败。 |
| 2 | 配置、执行或清理出错。 |
| 3 | 覆盖不足、全部跳过、结果为 INCONCLUSIVE 或仅观测（OBSERVED）。 |
| 130 | 运行取消。 |
