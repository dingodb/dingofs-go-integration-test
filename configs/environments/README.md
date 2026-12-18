# 集群公共环境清单

[集成测试环境评审与执行方案](../../docs/integration-environment-review.md) · 按测试目标选入口，核对资源、执行条件与回收范围。

每套物理环境在本目录维护一份 `version: 4` YAML。主机、挂载、服务端入口、程序路径、端口预算和可用缓存资源归环境管理。角色数量、缓存策略、同机要求由套件或 Profile 决定。需要在指定机器上启动 Runner 的任务由 Run 路由调度。

| 集群清单 | 公共资源 | 入口 |
| --- | --- | --- |
| [40 DingoStore](40-dingostore.yaml) | node40、41 可复用常驻挂载，node40、41、42 可启动客户端。node40 可运行节点任务。共享组和三个测试专用池 | [日常](../runs/regular.yaml) · [全量](../runs/full.yaml) · [发布](../runs/release.yaml) |
| [16 TiKV](16-tikv.yaml) | node16、17 共用 MinIO 测试卷 `dingofs-devtest16-minio`。两台都能启动客户端，node16 提供两个专用缓存池 | [已有挂载](../suites/attached/filesystem.yaml) · [动态客户端](../suites/managed/cluster-specific/16-tikv.yaml) · [串行回归](../runs/16-tikv-regression.yaml) |

## 三种入口如何选集群

| 入口 | 客户端 | MDS 与文件系统 | 分布式缓存 |
| --- | --- | --- | --- |
| `attached` | 借用 `attached.clients` | 由现有挂载决定 | 沿用各挂载的实际配置，挂载身份核验不能证明已开启缓存 |
| `dev` | 提交客户端二进制，使用 `dev.client` | `dev.mds` 直接填地址，每批新建并回收临时卷 | 默认关闭。提交缓存二进制后在 `dev.cache.host` 部署同机单成员临时组，注册到本次开发 MDS |
| `integration` | `integration.client` 的程序或显式替换版本 | `integration.mds` 和 `integration.filesystem` | 由公共测试场景选择关闭、借用或临时部署。替换二进制只作用于临时服务 |

```bash
./devtest environments inspect 40-dingostore --offline
./devtest attached --target 40-dingostore --dry-run --summary
./devtest dev ./dingo-client --target 40-dingostore --dry-run
./devtest dev ./dingo-client --target 40-dingostore --cache-binary ./dingo-cache --module distributed-cache --dry-run
./devtest integration --target 40-dingostore --module distributed-cache --cache-binary ./dingo-cache --dry-run --summary
```

40 的 `dev.mds` 填 `"10.220.32.16:6910"`，`integration.mds` 填 `["10.220.32.42:26900"]`。16 的两种模式都指向 `10.220.32.16:6910`，开发自测仍然新建卷。开发入口按地址精确匹配同目录公共清单中的集群，从唯一匹配项取得管理程序、建卷存储和协调身份。找不到或有重复时停止。旧命令行 `--mds-target NAME` 仍可显式覆盖开发地址。

开发工作根、端口为独立预算。16 使用 52000–52050 和缓存端口 52051，40 使用 13000–13050 和缓存端口 13051。首次上线前核实目录权限、端口和目标 MDS 的网络连通性。已有集群独占规则继续生效。

从 v3 迁移时，将 `mds`、`filesystem`、`dingo_binary`、`minio` 移到 `integration` 下，`managed` 改为 `integration.client`，`remote_cache` 改为 `integration.cache`。已有挂载、主机和 workers 保持原位。需要开发自测时单独添加 `dev`。v3 文件仍可读取。

运行前可用 `./devtest environment status` 查看公共环境占用，或用 `./devtest environment status --target 16-tikv` 查询指定环境。共享资格由 Runner 判定，详见[环境使用状态与异常恢复](../../docs/environment-lock.md)。

## 控制端凭据

`--target NAME` 直接读取本目录的 `NAME.yaml`，旧个人别名不参与搜索。16 和 40 都支持两种模式，默认 Managed。已有挂载用 `./devtest plan --target 16-tikv --attached --smoke --summary`。16 没有常驻共享缓存组，包含该组的通用 Managed 冒烟会明确失败。16 专项集成使用 [16 串行回归](../runs/16-tikv-regression.yaml)。

默认使用 SSH 密钥。需要密码时，在控制机的 `/run/secrets` 下提供按登录地址和端口命名的文件，如 `dingofs@10.220.32.40-22.password`，其他节点按实际账号分别设置。建卷使用同目录的 `minio.yaml`，仅包含 `s3_ak` 和 `s3_sk`。文件由运行账号持有，权限 0600。可将 `DINGOFS_CREDENTIALS_DIR` 指向仓库外的绝对目录，已有挂载和已有卷无需建卷凭据。不要提交密码或密钥。

从旧控制机切换时，保留原有历史文件。在受控凭据目录中将原 `cluster40-node40.password` 对应到 `dingofs@10.220.32.40-22.password`，node41、node42 按相同规则处理。`minio.yaml` 保持原名。Runner 不会自动查找仓库内的旧密码文件。使用 `./devtest environments inspect 40-dingostore` 验证认证和挂载身份。

## 日常维护

| 要修改的内容 | YAML 路径及作用 |
| --- | --- |
| 集群 | `id`、`integration.mds`、`integration.filesystem`。同一集群共用主控锁和 `cleanup_timeout` 清理预算 |
| 动态创建文件系统 | `integration.minio.s3` 登记对象存储地址、桶和凭据来源。仅在 `filesystem.mode: create` 且省略 `filesystem.s3` 时使用。[MinIO 配置](../../docs/filesystem-lifecycle.md#在-v3-环境中使用-minio) |
| 主机连接 | `hosts.<名称>` 提供 SSH 地址、端口、连接超时和可选凭据引用 |
| 已有挂载 | `attached.clients.<角色>` 提供主机、路径、实际配置和指标端口。`attached.expected_mount` 统一声明预期来源及根目录 |
| 动态客户端 | `integration.client` 提供程序、工作根、`port_range` 和启动、卸载、停止超时。`integration.client.hosts` 依次对应 client1、client2 等。缺少所需主机会报错 |
| 同机双端或多端 | 在套件文件顶层设置 `client_placement: same-host`，动态角色都使用第一个可用节点，各自分配端口和目录 |
| 缓存资源 | `integration.cache.borrowed` 借用现有服务，`integration.cache.isolated` 指定临时实例的主机、目录和端口。[生成与检查](#新环境如何配置专用缓存) |
| 节点本地执行 | `workers.<主机名>` 登记该节点的 Runner 工作根及管理程序。路由只能选取它拥有的资源 |

Attached 组合明确写 `mode: attached`，使用已有挂载，不获取动态客户端或专用池的管理权。默认 Managed 组合按需创建客户端。套件的 `clients` 只写角色、Profile 和子目录关系。环境 v4 与 Suite v4、Run v1/v2/v3 的版本号独立。公共 v2 清单继续可读，升级时按[字段迁移表](../../docs/environment-yaml-final-design.md#三从-v2-迁移到-v3)整体切换。旧式 `clients.instances` 仍用于省略版本或版本 1 的个人环境、示例和独立 CI 模板。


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

先看测试是否需要远程缓存。没有这类测试时省略整个 `integration.cache`。只访问已经部署的缓存组时填 `borrowed`。由框架启动和回收临时实例时填 `isolated`。两项可同时配置，客户端是否使用已有挂载由 `environment.attached` 和 `environment.managed` 独立决定。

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

全量清单的本地任务指定了 `node40`。模板沿用这个主机别名并生成 Worker。为新集群填入实际地址时保留路由引用的别名。需要改名时也要调整 Run 中的 `controller`。生成器不读取旧环境的凭据。Run v2 内嵌的环境路径保持原样，生成新环境后先确认 Run 指向目标清单。

`inspect --summary` 给出中文资源说明。加上 `--run-file` 或 `--config` 和 `--suite` 后，还会列出缺少的挂载、主机、借用组、测试端口和 Worker。自动化可以省略 `--summary`，读取 JSON 中的 `cache_capabilities` 和 `resource_check.missing`。清单有效但资源不足时，inspect 仍会返回报告。执行前用 validate 和离线计划确认选定范围。端口是否空闲、挂载身份、二进制、权限和服务健康需在现场预检。

### 只填写需要的资源

以下是 v4 清单里 `environment.integration` 下的片段。假设 `hosts.node50`、`mds` 和 `dingo_binary` 已配置。地址和路径为示例。

```yaml
cache:
  borrowed:
    group: demo-shared
    members: ["192.0.2.50:50020", "192.0.2.51:50020"]
  binary: /opt/dingofs/bin/dingo-cache
  cluster_id: lab50
  isolated:
    host: node50
    listen_ip: 192.0.2.50
    work_root: /data/test-cache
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
suite=configs/suites/managed/distributed-cache/member.yaml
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

旧版 v3 清单仍可使用 `remote_cache.managed`。迁移时只将 `remote_cache` 下的 `managed` 改名为 `isolated`，保留子字段及顶层客户端 `environment.managed`。两个缓存字段不能同时出现。新模板统一生成 `integration.cache.isolated`。

新集群无需填写 `existing`。[16 TiKV](16-tikv.yaml) 和 [40 DingoStore](40-dingostore.yaml) 的 `isolated.existing` 保留原组名前缀、节点 ID 和实际目录。目录末级与 ID 一致时可使用父目录 `work_root` 和有序 `node_ids`。路径不规则时用 `nodes` 登记 ID 到完整路径的映射，原来按 ID 字典序绑定的端口顺序保持不变。迁移段中的节点数量必须与对应用途的端口数量一致。已有环境改变这些字段前先核对旧任务与资源恢复记录。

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
env40=configs/environments/40-dingostore.yaml
env16=configs/environments/16-tikv.yaml
"$runner" validate --environment "$env40"
"$runner" validate --environment "$env16"
"$runner" validate --config configs/suites/managed/filesystem/management.yaml --environment "$env40"
"$runner" plan --dry-run --summary --run-file configs/runs/full.yaml --environment "$env40"
"$runner" plan --dry-run --run-file configs/runs/16-tikv-regression.yaml
```

同一主机上的 Managed 工作根、Worker 工作根及专用缓存工作根必须位于已有挂载之外。动态端口范围允许与固定端点交叉。校验时扣除已知预留端口，按组核算同机角色数。执行时在目标主机再次核验目录、挂载关系和端口租约。配置中使用不同登录账号指向同一地址也会触发隔离检查。

## 专项选择

| 需求 | 使用同一份 40 环境文件的入口 |
| --- | --- |
| 同机子目录、目录统计 | [文件系统管理套件](../suites/managed/filesystem/management.yaml) 已声明同机要求 |
| 缓存进程中断与客户端崩溃恢复 | [进程故障清单](../runs/cluster40-process-fault.yaml)，执行时需 `--allow-process-fault` |
| 本地客户端崩溃诊断 | [诊断清单](../runs/cluster40-diagnostics.yaml)，执行时需 `--allow-process-fault` |
| 磁盘水位夹具 | [容量清单](../runs/cluster40-capacity.yaml)，执行时需 `--allow-disk-fixture` |

本地路由按 `resources` 白名单生成运行时快照，只发送选定客户端、借用绑定或隔离池。主机清单、SSH 凭据、控制端锁目录留在控制端。节点使用 `workers.<主机名>.work_root` 下的独立锁。带有 `base_config_overrides` 的客户端或缓存节点以及含 `member_configs` 的借用组无法直接发送给节点，预检会明确拒绝。普通远程套件仍支持这些字段。

迁移旧命令时，40 三个专项环境路径统一换为 `40-dingostore.yaml`，本地执行专项改用上表的 `--run-file`。16 两种模式统一选择 `16-tikv.yaml`。运行中的旧任务应保留原程序与输入快照，新计划的输入摘要已变化。历史配置见[整理前版本](.archive/README.md)。

## 40 客户端基础配置

普通拓扑的 client1、client2、client3 分别在 node40、node41、node42 读取 `/home/dingofs/dingofs-test/config/client-base.conf`。同机拓扑的两个角色都读取 node40 上的同一份文件。公共清单只在 `environment.managed.base_config` 声明一次，节点本地客户端也使用这份配置。

仓库基础文件以 node40 原挂载客户端 `/home/dingofs/pkg/v52/client1/client.conf` 为完整起点。Runner 依次应用环境 YAML 的 `base_config_overrides`、Group 选择的 Profile，以及本次分配的日志目录、缓存目录和端口。[查看基础文件](40-dingostore/client-base.conf)

首次使用或更新基础文件后，从仓库根目录执行以下 Bash 命令。每台节点先校验收到的文件与仓库文件的 SHA-256，再替换目标文件。

```bash
(
  set -e
  base=configs/environments/40-dingostore/client-base.conf
  expected=$(sha256sum "$base" | cut -d' ' -f1)
  for node in 10.220.32.{40,41,42}; do
    ssh "dingofs@$node" "expected=$expected;" '
      set -e
      dir=/home/dingofs/dingofs-test/config
      mkdir -p "$dir"
      cd "$dir"
      tmp=$(mktemp .client-base.XXXXXX)
      trap "rm -f -- $tmp" EXIT
      cat > "$tmp"
      echo "$expected  $tmp" | sha256sum -c - >/dev/null
      mv -T -- "$tmp" client-base.conf
      sha256sum client-base.conf
    ' < "$base"
  done
)
```

`validate` 可在安装前执行。在线 `plan` 和 `run` 会在对应客户端节点读取基础文件并用客户端的 `--tmpl` 核对参数名。运行后可在 `report.md` 的“客户端配置证据”按角色查看基础配置与本次生成的 `client.conf`。[报告字段与查询示例](../../docs/environment-yaml-configuration.md#组件配置文件)

## 文件系统管理操作

`dingo_binary` 指向本机已有的 dingo 程序，框架直接调用，不再需要额外的 dingofs-test-control。目录统计专项已对接原生命令；plan/run 仍需 `--allow-filesystem-control`。普通读写测试不调用管理命令。

现有 quota 用例需要 KiB 级配额，而已核实的 dingo 仅接受整数 GiB；warmup 缺少测试所需的结构化完成结果；trash 仅支持按小时批次恢复。这些专项目前会在创建资源前明确报错，不能以整个 filesystem 套件可解析作为可运行证明。详见[原生管理接口](../../docs/filesystem-admin.md)。

```bash
./bin/dingofs-test-runner plan --environment configs/environments/40-dingostore.yaml \
  --config configs/suites/managed/filesystem/management.yaml \
  --suite accounting --allow-filesystem-control
```

确认目标是允许修改的测试文件系统后，`run` 同样显式传入该参数；一次 plan 的授权不延续到下一次命令。旧 YAML 的 `mutable_test_filesystem: true` 继续可解析，但不能替代每次执行的显式参数。CLI 报告记录 filesystem_control_requested；Go API 使用 `runner.Options.AllowFilesystemControl`。

`validate` 只检查配置结构，不要求授权，也不证明管理工具已部署。运行前检查工具是可执行的普通文件。本次没有在真实集群验证 dingo 版本和管理操作。

## 锁、并发与现场准备

40 集群使用 `cluster40` 连接 node40 协调任务，16 集群使用 `cluster16` 连接 node16。缓存节点启停、成员变更、容量与恢复仍使用测试专用池；借用组不会因合并配置变成可清理资源。Group 并发仍受已有资源冲突与独占规则保护。

本次统一使用普通环境的 work_root 和原联合测试的生命周期参数：health 60s、unmount 10s、stop 30s、cleanup 5m，避免缩短联合测试已有的退出预算。用例超时、断言与并发默认值不变。专用缓存池各自的物理地址、端口和目录保持原样；本次未重新进行现场负载验收。

省略 `remote_helper` 时，运行器通过 SSH 将当前程序按 SHA-256 缓存在远端用户的 `~/.cache/dingofs-test-runner/helpers/` 下，相同版本复用，无需单独构建或部署。要求控制端与节点均为相同架构的 Linux，且远端可运行该二进制。`validate` 不连接节点；`plan` 不写测试数据，但会准备远端程序缓存。显式设置 `remote_helper` 仍可使用预装程序；历史版本缓存不会自动删除。

## CI 与历史配置

CI 的实际环境是每次运行生成并归档的产物，不是日常环境入口。生成模板移至 `configs/ci/environment.template.yaml`；使用 `tools/render_ci_environment.py` 填入已有测试文件系统和专用工作根，详见 [CI 说明](../../docs/client-cache-integration-ci.md)。

原来的 cache、filesystem-admin 入口已合并至 `40-dingostore.yaml`；`16-tikv-attached.yaml` 改名为 `16-tikv.yaml`。迁移前配置保存在[快照](https://github.com/dingodb/dingofs-go-integration-test/tree/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/single-environment-20261112/previous-environments)。更早的十份配置仍保存在上一轮归档中。历史机器报告保持原样。

环境中的 `integration.cache` 登记远程缓存服务；`bindings.shared` 将 Profile 的 `cache_group_ref: shared` 映射到实际组名。旧字段 `cache` 仍可读取，但不能与 `remote_cache` 同时使用。
