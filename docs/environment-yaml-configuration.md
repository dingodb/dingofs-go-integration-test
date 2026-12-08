# 配置与执行说明

定义 Case 选择、Group 和 Suite 的配置文件使用 `version: 3`。`--run-file` 接受两种选择清单：`version: 1` 通过命令行 `--environment` 为所有选择指定同一环境，合并为一次 Run；`version: 2` 在每个 selection 中同时指定 `config` 和 `environment`，省略命令行 `--environment`，按清单顺序分批执行。[单环境示例](../configs/runs/regular.yaml) · [分批示例](../configs/runs/16-tikv-regression.yaml) · [多文件 Run](multi-suite-runs.md)

`configs/suites/` 和 `examples/` 是当前入口；`configs/.legacy/`、历史验收文档和报告输入快照保留原始证据，不再作为当前程序可执行的配置。

指定环境和客户端实例、配置升级清单及准备适配器的方式见[已有环境与统一升级](unified-environment-upgrade.md)。

## 选择与执行

以下示例从仓库根目录运行。先用 `validate` 离线检查配置。40 集群的在线 `plan`、`run` 还需要将 `DINGOFS_ENV_LOCK_DIR` 设为所有控制端共用的实际锁目录。[环境锁配置](environment-lock.md)

```bash
./bin/dingofs-test-runner validate --config configs/suites/managed/cross-client-consistency.yaml --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner cases list
./bin/dingofs-test-runner cases show data.overwrite_visibility
./bin/dingofs-test-runner plan --config configs/suites/managed/cross-client-consistency.yaml --environment configs/environments/40-dingostore.yaml --group writer-reader-baseline --describe
./bin/dingofs-test-runner run --config configs/suites/managed/cross-client-consistency.yaml --environment configs/environments/40-dingostore.yaml --group writer-reader-baseline
./bin/dingofs-test-runner run --config configs/suites/managed/cross-client-consistency.yaml --environment configs/environments/40-dingostore.yaml --suite cross-client-regular-all
```

`plan`、`run` 使用 `--config` 时必须指定一个非空的 `--group` 或 `--suite`，二者互斥，即使配置只有一个组也不隐式选择。`--group` 直接选择组，不要求该组属于某个套件。`--mount /实际挂载根 --output /本地报告目录` 保留为默认 `fs.smoke` 快捷入口，可用 `--case ID` 选择满足单端 Attached 能力的其他用例。`plan` 探测执行前提，`run` 实际创建测试数据并校验；READY 不代表用例通过。

## 统一运行配置

以下示例假设文件放在 `configs/suites/managed/`，其中的引用相对该文件解析。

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

`groups` 是按名称组织的映射。客户端统一放在 `clients` 下，使用连续编号 `client1`、`client2`、`client3`，并对应 `environment.clients.instances` 中的同名实例。组中声明 Profile 和用例关系；挂载、主机、程序、端口及配置文件放在环境实例中。Managed 使用 `profile`；Attached 使用已有挂载，不指定 Profile。旧角色名、客户端 `binding` 和 `client_slots` 均被拒绝。

正式 Suite 通常通过 `--environment` 选择环境，支持仓库外的文件。省略该选项时，配置必须内联 `environment` 或通过 `environment_file` 引用一个环境文件。`environment_file` 相对 Suite 配置文件解析，目标必须在项目的 `configs/environments/` 内。共享环境文件可省略版本或填写 `version: 1`。内联和外部环境使用相同资源树：`hosts`、`clients`、`remote_cache` 和 `preparation` 都属于 `environment`。旧的顶层资源字段及旧客户端字段会被严格拒绝，不做兼容转换。客户端 Profile 可以内联在 `profiles`，也可由 `profile_files` 导入，同名定义报错；Profile 文件仍使用自己的 `version: 1`。这些文档版本独立于运行配置版本。

通用 Profile 的 `cache_group_ref: shared` 是逻辑引用，由 `environment.remote_cache.bindings` 解析成实际缓存组。实际组在 `environment.remote_cache.borrowed_groups` 中声明。`cache_group_ref` 与 `cache_group` 必须二选一；`cache_group: ''` 表示不使用远程缓存。显式 `--environment` 完整替换原环境及绑定。配置示例及迁移说明见 [Profile 使用说明](../profiles/README.md)。

未被任何 Group 引用的库预设只校验参数，不要求绑定资源；但整份配置中的所有 Group 仍在 CLI 选择前校验。选择本地 Group 不会绕过同文件其他远程 Group 的资源要求。报告中的实际 Profile 参数使用解析后的组名，并保留预设和环境的来源哈希。

`suites` 可省略。一个组可被多个套件引用；套件内未知或重复组报错。套件按 `groups` 列表顺序选择组。`group_jobs: 1` 时串行执行；允许并发时，资源独立的组可以重叠执行。直接运行 Group 使用 `run.output`；运行 Suite 时优先使用 `suites.NAME.output`，否则使用 `run.output`，没有 Group 输出覆盖。

每组先按顺序展开 `case_sets`，再追加直接声明的 `cases`，重复用例报错。展开后的全部用例在执行前记录完整集合。缺少 Go 用例注册项所需能力或必需客户端角色的用例自动 SKIP，适用用例仍为必测项；适用项未执行或证据不足不能通过。旧的 `run.required`、`run.coverage`、`coverage_version` 均已删除。配置测试固定关键套件的覆盖基线，防止误删用例；框架不能从已经被删掉的配置推断原本期望的覆盖。

环境锁的等待单独计时。取得锁后，`plan` 的 `run.timeout` 覆盖准备探测与预检；`run` 在环境 `preparation` 完成后才开始计算执行预算，准备适配器每次调用受 `preparation.timeout` 限制。清理另有独立时限。命令行 `--timeout` 可覆盖 `run.timeout`，使用配置时 seed/output 在 YAML 中设置。`jobs` 控制组内经审核的用例并发，默认 1、最大 4；`group_jobs` 默认 1、最大 4，控制独立资源上的 Group 并发；重挂载、故障恢复、共享指标观测仍在组内独占。多 Group 的候选槽位、资源冲突和隔离规则见 [Group 并行执行](group-parallel-execution.md)。

## 一致性契约

多客户端 Group 的 `consistency_contract` 默认为 `final-consistency`，`consistency_window` 默认为 `10s`。套件可省略这两个字段。显式指定时，加载器只接受这一契约和等于 10 秒的时长。

写端完成发布后，读端在 10 秒边界启动最终检查，按用例核对内容、长度或元数据。基础可见性检查在边界前静默等待。专门验证活跃读端的用例按定义在窗口内持续读取，覆盖写等用例的初始基线也可轮询。写入、权限和传输错误按实际操作处理。报告的 `observations` 记录观察起止时间，边界后返回的 RPC 只说明该轮读到了什么。

例如，截断重写的持续读取用例允许第 2 秒看到旧内容；第 10 秒边界启动的读取若仍得到错误内容，该阶段失败。静默对照在同一边界前不读取文件。[两种读取时序的现场对照](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/cross-client-final-consistency-20261116.md)

Managed Profile 可选 `fuse_attr_cache_timeout_s`、`fuse_entry_cache_timeout_s`、`fuse_enable_readdir_cache`、`vfs_meta_dentry_cache_ttl_s` 和 `vfs_meta_inode_attr_ttl_s`，用于隔离读端元数据缓存行为。四个秒数字段接受 0–3600 的整数；省略时不覆盖客户端默认值。布尔字段省略时也不覆盖默认值。历史 40 集群配置的 `test:metadata-cache-off` 用于读端对照，显式设置四个秒数字段为 0、readdir 缓存为 false；该 Profile 只保留在 `configs/.legacy/40-dingostore.yaml`，现行双客户端 Suite 不包含该对照。历史结果见[40 集群元数据缓存隔离验证](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-metadata-cache-isolation-validation.md)。

`meta.rename_visibility` 为避免覆盖已存在的目标文件，要求测试主机及文件系统支持 Linux amd64 的 `renameat2(RENAME_NOREPLACE)`；不支持时安全拒绝改名，用例报告操作错误。当前其他 Linux 架构也按不支持处理。

## 本机 Attached 开发自测

[local-attached.yaml](../examples/local-attached.yaml) 与 [local-managed.yaml](../examples/local-managed.yaml) 分别提供已有挂载和动态挂载入口。Attached 示例需将 `environment.clients.instances.client1.mount` 指向已有 DingoFS 挂载根目录，并赋予执行用户测试目录的写权限。在线执行前，还需为同一实际环境设置稳定的 `DINGOFS_ENVIRONMENT_ID` 和共享的 `DINGOFS_ENV_LOCK_DIR`，或在环境 YAML 填写 `id` 和 `lock.directory`。框架清理本次测试数据，保留已有客户端和挂载。

若希望保留共享示例不改，将个人环境保存为仓库外文件，例如 `/home/your-user/dingofs-dev.yaml`。以下环境使用示例 ID 和锁目录，请替换为现场值。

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

```bash
./bin/dingofs-test-runner validate --config examples/local-attached.yaml --environment /home/your-user/dingofs-dev.yaml
./bin/dingofs-test-runner run --config examples/local-attached.yaml --environment /home/your-user/dingofs-dev.yaml --group developer
```

这里的 `environment.clients.instances.client1` 按同名客户端身份匹配，替换示例中的挂载路径。`fs.smoke` 和 `data.overwrite` 只需要已有挂载。文件系统管理用例要求 Managed 组、控制端可执行的 `dingo_binary` 和显式 `--allow-filesystem-control`。[管理接口要求](filesystem-admin.md)

Attached 不会根据 Profile 修改已有客户端的缓存参数；要控制启动参数或执行重挂载类用例，应使用 Managed。

## 远端 Attached 客户端

```yaml
version: 3
environment:
  mode: attached
  driver: dingofs
  clients:
    settings:
      # 可选：禁止自动上传时，填写所有远端客户端共用的预装程序路径
      remote_helper: /opt/dingofs/bin/dingofs-test-runner
    instances:
      client1: {host: user@writer-host, mount: /mnt/dingofs, remote_helper: /opt/writer/dingofs-test-runner, ssh_port: 22, ssh_connect_timeout: 8s}
      client2: {host: user@reader-host, mount: /mnt/dingofs, remote_helper: /opt/reader/dingofs-test-runner, ssh_port: 2222, ssh_connect_timeout: 12s}
groups:
  writer-reader:
    consistency_window: 10s
    cross_host_permissions: {directory_mode: "0755", file_mode: "0644"}
    clients:
      client1: {}
      client2: {}
    cases: [data.overwrite_visibility]
```

- `host` 是 SSH 目标，可使用 `~/.ssh/config` 中的主机别名。默认使用已有的 SSH 免密登录；如果认证失败，错误会提示配置免密登录或 `ssh_password_file`。
- 密码登录可在 `hosts`、客户端、缓存节点或缓存成员配置中直接设置 `ssh_password: "..."`；控制机须安装 `sshpass`。密码不会写入命令参数或 JSON 报告，但会以环境变量传给 `sshpass`。YAML 本身包含明文密码，隔离缓存节点的恢复日志也会保存密码（权限 0600）；应限制文件权限并避免提交到仓库。也可使用 `ssh_password_file: /absolute/path/to/password-file` 引用控制机上的密码文件，文件须由运行用户拥有且仅所有者可读（例如 `chmod 600`）。两个字段只能选一个。首次连接应提前建立 `known_hosts` 信任。

  例如：`hosts: {test-node: {address: user@10.0.0.8, ssh_password: "your-password"}}`。同一主机下的客户端和缓存节点会继承该认证设置。
- 省略 `remote_helper` 时，运行器按 SHA-256 自动分发当前程序并复用远端缓存。显式配置仅用于禁止上传、已经预装程序的环境；查找顺序是客户端实例的 `remote_helper`、命名主机的 `remote_helper`、`environment.clients.settings.remote_helper`。
- `ssh_port` 缺省为 22，取值 1–65535；`ssh_connect_timeout` 缺省为 8 秒，只接受 1–60 秒的整秒值。两字段仅用于有 `host` 的客户端。
- Attached 和 Managed 的多客户端组都可声明 `cross_host_permissions`，要求客户端至少分布在两台实际主机上。缺省目录 `0755`、文件 `0644`；目录要求所有者可读写进入，禁止组和其他用户写；文件要求所有者可读写，禁止组和其他用户写。目录与文件权限会在创建时校正，非默认权限使用独立测试命名空间。挂载路径及 `test_subdir` 的父目录仍须允许 reader 进入。
- helper 回报内核启动标识，框架据此判断两个 SSH 目标是否实际在同一主机；同机必须是不同的客户端挂载。显式配置 `cross_host_permissions` 时，同机别名会被 `plan` 阻断。报告记录双方的 `host_id`。
- 自动分发保证控制端与远端使用同一程序。显式预装路径由使用者保证协议匹配；`plan` 会连接远端并核查挂载。`run` 在准备阶段再次比对完整主机与挂载身份，执行用例时由 helper 握手复核，避免 SSH 别名改指其他节点后误报跨节点覆盖。

### 16 TiKV Attached 缓存观测

在环境的 `clients.instances` 中为执行缓存读取的客户端配置 `cache_metrics_port`。端口与该实例的主机绑定。预检通过 `/ClientStatService` 核对文件系统和挂载路径，再从 `/vars` 校验版本与缓存计数器。随后从只读 `/flags` 读取生效配置，要求读端为 remote-only，且已绑定缓存组。读端启用本地缓存或运行时配置无法确认时，预检报告 BLOCKED，执行入口也会在运行用例前阻塞。用例执行期间仍通过挂载的 `.stats` 采样并判定缓存路径。

Attached Group 可以设置 `cache_metrics_servers`，填写缓存节点的 IP 和端口。runner 采集 `/vars/*disk_cache*` 作为辅助证据，记录采集失败。借用组如果另外声明为用例资源，仍按借用组规则检查成员健康。

```bash
./bin/dingofs-test-runner plan --config configs/experiments/16-tikv-remote-cache-observation.yaml --environment configs/environments/16-tikv.yaml --suite remote-cache-observation
./bin/dingofs-test-runner run --config configs/experiments/16-tikv-remote-cache-observation.yaml --environment configs/environments/16-tikv.yaml --suite remote-cache-observation
```

## Managed 客户端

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

`environment.clients.settings.lifecycle` 四个字段分别限制健康 helper 的单次请求、普通卸载命令、客户端收到 SIGTERM 后的等待、组清理总时间；缺省值如示例。每个值须在 1 秒至 10 分钟之间，`cleanup_timeout` 至少覆盖 `unmount_timeout + stop_timeout`。`run.timeout` 也会限制组内客户端启动和用例执行。Managed 目前只接受一个 MDS 地址；组内从 `client1` 起连续编号，按用例要求配置一个或多个独立客户端，支持本机和 SSH 远端；主机清单与实例身份见[跨主机拓扑](client-topology.md)。多地址故障切换尚未实现。

Managed 客户端固定端口（1024–65535）定义在 `environment.clients.instances.client1.dummy_server_port` 等实例字段中。也可通过 `environment.clients.settings.runtime.ports.range: [12000, 12100]` 配置动态分配范围，固定实例端口优先。同机同时运行的不同实例端口必须不同；不同机器允许相同端口；同一实例可在串行 Group 间复用端口。端口由环境提供，组中不声明端口。该字段只用于 Managed，渲染为客户端的 `vfs_dummy_server_port`；`plan` 会核查目标二进制支持此参数。双客户端组沿用上述 10 秒一致性契约，可运行 `data.overwrite_visibility`、`meta.rename_visibility`、`data.truncate_visibility` 或 `data.truncate_extend_zero_fill`。当读端使用远程缓存填充 Profile 时，还可以运行 `data.remote_cache_overwrite_visibility`；当写端和读端都使用远程缓存填充 Profile 且引用同一缓存组时，可运行 `data.remote_shared_cache_overwrite_visibility`，分别测量 v1 基线和 v2 路径。40 集群的[原有验收](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-managed-cache-visibility-validation.md)、[共享缓存组验收](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-shared-remote-cache-overwrite-validation.md)、[首批一致性扩展验收](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-first-consistency-expansion-validation.md)和[扩展零填充验收](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-truncate-extend-zero-fill-validation.md)记录了这些配置的结果。

可在 `groups.NAME.client_binary` 覆盖环境默认客户端程序；未指定时沿用 `environment.clients.settings.binary`。Attached 模式不接受客户端程序覆盖。

Managed 的 `cache.remote_read` 所用 Profile 要求 `cache_group` 非空、`cache_store: none`、`enable_cache: false`、`enable_stage: true` 和 `fill_group_cache: true`。关闭填充的对照用例 `cache.remote_read_fill_false` 则要求 `fill_group_cache: false` 和 `vfs_data_writeback: false`。参见[远程缓存读取用例定义](../internal/cases/definitions/cache/remote_read.yaml)。

非空的 `profiles.*.cache_group` 必须引用有效环境中已声明的借用缓存组。内联和外部环境统一在 `environment.remote_cache` 下组织资源：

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

`environment.remote_cache.borrowed_groups` 隐含借用归属，无需再写 `ownership`。`dingo_binary` 是运行测试程序的主机上的绝对路径。`plan` 和 `run` 使用环境的单个 MDS 地址只读查询该组成员，要求实际端点与声明完全一致、成员在线且权重大于 0；不符合时不启动测试客户端。报告的 `cache_groups` 记录声明和实际观测。借用组不授权启动、变更或清理缓存成员，也不接受 `ownership: owned`；需要测试专用实例时使用 `environment.remote_cache.isolated_pools` 和 Group 的 isolated 请求。已有本地读取 profile 的 `cache_group` 为空，无需声明缓存组。

需要测试缓存成员生命周期时，环境文件使用 `environment.remote_cache.isolated_pools` 定义隔离资源池，并在池的 `nodes` 下列出测试槽位。用例通过 `resources.cache.*.pool` 引用池；框架只对这些槽位创建、控制和清理测试缓存组，不操作借用组。例如：

```yaml
environment:
  remote_cache:
    isolated_pools:
      member-tests:
        cluster_id: 40-dingofs
        dingo_binary: /opt/dingo
        group_prefix: go-auto-cache-node
        nodes:
          slot1:
            binary: /opt/dingo-cache
            work_root: /tmp/cache-slot1
            listen_ip: 10.220.32.40
            listen_port: 51231
```

旧环境文件中的顶层 `hosts`、`clients`、`remote_cache`、`preparation`，以及 `cache_group_bindings`、`borrowed_groups`、`isolated_pools`、`cache_groups`、`cache_pools`、`cache_nodes` 均不再接受。`environment.clients.mounts`、直接放在 `environment.clients` 下的默认参数，以及 `environment.client_binary` 等旧客户端字段也会报未知字段。两个隔离池不能重复声明同名节点。

报告的 `Environment` 字段记录生效的远端 helper、SSH 端口/超时、跨主机权限及 Managed 生命周期时限，便于与 YAML 核对。详细实测见 [17→18 验收](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/16-tikv-cross-node-validation.md)和 [40 集群验收](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-managed-profile-validation.md)。


## 报告与退出码

每次 Run 在 `<output>/<RunID>/` 写出 `report.json`、`report.md` 和 `junit.xml`，执行期间按需记录操作事件和资源日志。JSON 报告的 `SchemaVersion` 为 3。`selection_scope` 标识选择方式，直接选择 Group 时还会写入 `selected_group`。用例结果记录 `case_name`、`case_definition_version`、`case_definition_sha256`，plan 条目使用 `CaseID`。选择 Suite 或使用 v1 Run 文件时，全部选中用例均为 PASS，且执行、清理及产物写入成功，报告才设置 `suite_complete=true`。

CLI 创建运行目录后立即向标准错误（stderr）写入 `run_id=<RunID> output=<绝对目录>`。普通 `run` 结束时向标准输出（stdout）写入 `report: <绝对目录>/report.json` 和用例结果。v2 Run 文件为每批创建独立目录并向 stderr 打印提示，最终在 stdout 输出包含各批退出码和报告路径的 JSON 汇总。

退出码：0 为通过，1 为断言失败，2 为配置/执行/清理错误，3 为覆盖不足、INCONCLUSIVE 或仅作观测的 OBSERVED，130 为取消。能力或角色不匹配产生 SKIP，记录 environment_mode、missing_capabilities、skip_reason；适用项全通过且无错误时退出 0，但存在 SKIP 时 suite_complete=false。全部 SKIP 退出 3；其他未完成的必测项不算通过。成功清理本次已记录的数据；失败保留证据，身份不明或清理失败的组隔离。

Go API 与 CLI 使用同一选择规则：`Options{ConfigPath: path, GroupName: name}` 或 `Options{ConfigPath: path, SuiteName: name}`。显式 realenv 测试同时设置 `DINGOFS_TEST_CONFIG`、`DINGOFS_TEST_HELPER`，并二选一设置 `DINGOFS_TEST_GROUP` / `DINGOFS_TEST_SUITE`。

从 Go 程序运行单挂载自测时，传入已构建的 Runner 绝对路径和位于被测文件系统之外的报告目录。在线执行前需配置[环境 ID 和共享锁目录](environment-lock.md)。

```go
package example

import (
    "context"
    "fmt"

    dingofstest "dingofs-test"
)

func Smoke(ctx context.Context, mount, output, runnerPath string) error {
    result, err := dingofstest.Run(ctx, dingofstest.Options{
        Mount: mount, OutputDir: output, HelperPath: runnerPath,
    })
    if err != nil {
        return err
    }
    if !result.Passed() {
        return fmt.Errorf("fs.smoke exit code %d", result.ExitCode())
    }
    return nil
}
```

## 组件配置文件

所有路径都是**所属节点上的干净绝对路径**，不相对 Suite 文件解析，也不会把控制端文件自动复制到远端。Managed 的基础文件或声明采集的借用缓存成员文件无法使用时，会阻断相应准备步骤。Attached 客户端的 `config_file` 属于可选证据，无法采集时记录 `unknown` 和原因。`validate` 仅检查字段和路径格式，不读取现场文件；`plan` 做只读探测，`run` 重新读取。

### Managed 的基础配置

以下展示需要单独指定客户端基础文件时的显式绑定；普通本机套件直接声明角色即可，参见[动态端口配置](client-runtime-ports.md)。

```yaml
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: testfs}
  dingo_binary: /opt/dingofs/dingo
  mds: [127.0.0.1:6700]
  clients:
    settings:
      binary: /opt/dingofs/dingo-client
      base_config: /etc/dingofs/client-base.conf
      work_root: /var/tmp/dingofs-test-work
    instances:
      client1:
        base_config: /etc/dingofs/alpha-base.conf
        dummy_server_port: 11135
      client2:
        dummy_server_port: 11136
```

`environment.clients.instances.*.base_config` 替换环境默认文件，不把两个基础文件叠加。命名主机的 `hosts.NAME.base_config` 可提供该节点的默认值；优先级为客户端实例 → 命名主机 → 环境。主机基础配置只用于 Managed，不影响同主机上的 Attached 客户端。单文件运行配置也使用 `environment.clients.instances.client1.base_config`；组中不声明基础配置文件。

参数合并顺序：客户端内置默认值 → 基础文件 → Profile 明确设置的字段 → 框架分配的运行参数。未写入最终 flag file 的参数仍使用客户端默认值，框架不会把 `--tmpl` 的全部值写进配置。每次生成独立的 `client.conf`（权限 0600），不修改基础文件。Profile 中可选调优字段（例如元数据缓存 TTL）省略时可继承基础值，显式 `false`、`0`、空字符串仍有覆盖效果。缓存模式的必填字段及解析后的 `cache_group` 始终由 Profile 决定，避免基础文件隐式改变测试模式。

框架控制 cache_dir、log_dir、daemonize，以及明确分配的 dummy_server_port。基础文件若包含 `vfs_dummy_server_port`，环境必须显式分配 `dummy_server_port` 或启用 `environment.clients.settings.runtime.ports.range`，避免多个客户端继承同一端口。MDS、文件系统、挂载点来自环境和启动参数，基础文件不能另行覆盖这些身份信息。

基础文件支持空行、`#` 注释行以及每行一个 `--name=value`（也接受单横线）赋值，支持点分参数名和显式空值。最大 1 MiB，只读取普通文件；拒绝重复参数、控制字符、无等号赋值、嵌套 `conf/config/flagfile` 以及 `fromenv/tryfromenv/undefok` 等改变解析来源的指令。该入口不执行 shell，也不支持模板展开。

### Attached 与已有缓存的只读配置证据

```yaml
# 环境文件中的已有客户端实例
environment:
  clients:
    instances:
      client1:
        mount: /mnt/dingofs
        config_file: /etc/dingofs/client.conf
```

Attached 的 `config_file` 只读取磁盘文件，不应用它，也不重启或修改已有客户端。远端客户端沿用该实例的 host、remote_helper 和 SSH 参数。Attached 不接受 `base_config`；Managed 应使用 `base_config`，不接受借用模式的 `config_file`。

已有缓存组的配置必须按具体成员声明，而非给整个组填写一个文件：

```yaml
environment:
  remote_cache:
    borrowed_groups:
      client-gn-auto:
        dingo_binary: /opt/dingo
        expected_members: [10.220.32.40:50020, 10.220.32.41:50020]
        member_configs:
          '10.220.32.40:50020':
            host: tester@10.220.32.40
            remote_helper: /opt/dingofs-test-runner
            config_file: /etc/dingofs/cache.conf
          '10.220.32.41:50020':
            host: tester@10.220.32.41
            remote_helper: /opt/dingofs-test-runner
            config_file: /etc/dingofs/cache.conf
```

键必须属于 expected_members，可只采集部分成员；其余成员仍做原有健康检查。host 可引用环境 hosts 中的名称，继承 helper/SSH 信息；没有 hosts 清单时可直接写 SSH 地址。不写 host 表示执行框架所在本机。仅当使用该缓存组且成员健康查询成功后采集配置；显式要求的文件探测失败会 BLOCKED，不会清理或重启缓存。每次远端文件读取有 30 秒上限，仍受整体上下文取消约束。

### 证据与兼容边界

`plan.client_configs` 保存客户端计划或只读快照；实际运行的客户端资源记录 `BaseConfig`、`ConfigFile`、`ConfigOverrides`，缓存健康证据的 `member_configs` 保存成员快照。快照含路径、字节数、SHA256、采集时间、脱敏参数。未知字段值默认显示 `[REDACTED]`；原始值仅用于私有生成文件，JSON 配置证据和启动参数观测报告不输出这些值。客户端自身日志仍可能输出配置，应按现场敏感日志管理。

`file_snapshot` 仅证明该时刻磁盘文件的内容，不能证明进程已经加载，也不能替代运行时参数、缓存命中或一致性验证。`generated_config` 证明框架生成的文件内容；Managed 原有启动日志观测仍独立执行。plan 使用 `PLAN-ONLY-*` 目录描述计划，不生成配置或挂载。

远端预装 helper 应与控制端使用同一次构建。Managed supervisor 会校验协议版本，版本不匹配时返回错误。省略预装路径时，运行器会自动分发当前程序。[远端协议实现](../internal/drivers/dingofs/remote_linux.go)

已有组件的升级仍由 preparation 适配器清单决定，可以通过现有 component_id 关联。这里的 config_file 是只读采集入口，不新增升级或重启路径，也不会自动替换适配器中的配置路径。

## 同一集群的资源与管理权限

同一集群可按拓扑或运行模式提供多份环境文件，共用同一环境锁。例如 40 集群提供跨主机和同主机两份清单，16 集群提供 Attached 与 Managed 两份清单。各 Group 在所选环境中引用需要的客户端和缓存资源。[环境清单](../configs/environments/README.md)

`environment.dingo_binary` 是本机原生 dingo 程序的绝对路径。目录统计由框架直接调用 `dingo fs dirstats` 并解析 JSON。Group 选中要求 `control.*` 能力的用例时，`plan` 和 `run` 需要 `--allow-filesystem-control`。该授权仅针对用例中的管理操作。普通读写 Group 使用 Managed 客户端时，`existing` 策略仍会调用 `dingo fs list` 检查文件系统；`create` 策略会在运行中按需创建并在成功清理后删除本组文件系统。[文件系统生命周期](filesystem-lifecycle.md)

旧 `control_tool` 字段已移除，加载时提示迁移；不能将旧适配程序路径直接作为 dingo 使用。现有 quota/warmup/trash 用例与已核实 CLI 的能力不兼容，会在准备资源前报错，详见[原生管理接口](filesystem-admin.md)。

环境文件推荐使用 `remote_cache` 表示远程缓存服务，旧名 `cache` 仍兼容；两者不能同时出现（即使其中一个为 null）。套件中的 `resources.cache` 和 Profile 的 `cache_group_ref` 保持不变。
