# 环境与客户端拓扑

共享配置使用 SSH 密钥登录。若站点使用密码认证，在受控的私有环境副本中为对应的 `environment.hosts.<节点名>` 设置 `ssh_password_file`，值为控制机上由当前用户持有、权限为 0600 的普通文件绝对路径。需要安装 `sshpass` 并核对 SSH 主机密钥。不要将密码文件或私有清单提交或打包。v3 的 `same-host` 路由有独立的环境文件，需一并配置。历史上曾明文分发的密码应由环境管理员轮换。

当前保留 5 份环境 YAML 和 40 集群的客户端基础配置。相同集群的不同文件分别描述可用资源和拓扑。选择时先看测试需要哪些客户端、缓存组和操作权限。[整理前版本](.archive/README.md)

| 文件 | 对应实际环境 |
| --- | --- |
| `40-dingostore.yaml` | 40 集群：动态客户端、已有共享缓存、测试专用缓存池 |
| `40-dingostore-same-host.yaml` | 40 集群：node40 同主机双客户端，供子目录挂载专项使用 |
| `40-dingostore-capacity-local.yaml` | 在 node40 控制机本地运行缓存容量、目录和水位夹具专项 |
| `16-tikv.yaml` | 16 TiKV 集群：node16/node17 已有普通挂载 |
| `16-tikv-managed.yaml` | 16 TiKV Managed 客户端和隔离缓存池 |

40 环境登记客户端程序、工作根目录和动态端口范围，以及共享缓存、专用缓存池和管理工具路径。Suite/Group 使用与 environment.clients.instances 相同的 client1/client2/client3 名称，每个客户端单独指定 Profile；运行时为每个 Group 创建独立客户端、端口和工作目录。16 的已有挂载也使用相同身份格式。同一集群的不同拓扑使用同一个环境锁 ID。客户端 binding 和 client_slots 已删除；缓存的 cache_group_ref 和 pool 不受此变更影响。

```bash
# 普通回归
./bin/dingofs-test-runner run --environment configs/environments/40-dingostore.yaml \
  --config configs/suites/managed/consistency.yaml --suite integration

# 缓存专项：仍然使用同一份环境
./bin/dingofs-test-runner run --environment configs/environments/40-dingostore.yaml \
  --config configs/suites/managed/cache-integration.yaml --suite integration
```

16 TiKV Attached 的单客户端与跨节点入口共用一个环境：

```bash
./bin/dingofs-test-runner plan --environment configs/environments/16-tikv.yaml \
  --config configs/suites/attached/16-tikv.yaml --suite integration --environment-profile cross-client
./bin/dingofs-test-runner plan --environment configs/environments/16-tikv.yaml \
  --config configs/suites/attached/16-tikv.yaml --suite integration --environment-profile single-client
```

Attached 的 `integration` 覆盖 58 项，分 2 批，复用两个已有挂载。现有主机数不会授予停机或重启权限。要复现重挂，选择 `16-tikv-managed.yaml` 和 [跨客户端套件](../suites/managed/consistency.yaml)，在已有文件系统上单独启动受控客户端。

## 故障环境

执行缓存成员停机或客户端崩溃需要明确传入 `run --allow-process-fault`。16 全量清单包含缓存成员停止步骤。共享组只能借用。40 常规环境的写端通过 SSH 连接，可以单独规划缓存 `fault` 专项，缺少完整崩溃恢复需要的本地写端。完整故障清单可用[本地双端示例](../../examples/joint-cache/environment.yaml)离线检查，执行前需替换占位值并准备独立资源。[故障运行说明](../runs/README.md)

## 40 客户端基础配置

普通拓扑的 client1、client2、client3 分别在 node40、node41、node42 读取 `/home/dingofs/dingofs-test/config/client-base.conf`。同机拓扑的两个角色都读取 node40 上的同一份文件。两份环境 YAML 在 `environment.clients.settings.base_config` 声明该路径。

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
./bin/dingofs-test-runner plan --environment configs/environments/40-dingostore-same-host.yaml \
  --config configs/suites/managed/filesystem-management.yaml \
  --suite accounting --allow-filesystem-control
```

确认目标是允许修改的测试文件系统后，`run` 同样显式传入该参数；一次 plan 的授权不延续到下一次命令。旧 YAML 的 `mutable_test_filesystem: true` 继续可解析，但不能替代每次执行的显式参数。CLI 报告记录 filesystem_control_requested；Go API 使用 `runner.Options.AllowFilesystemControl`。

`validate` 只检查配置结构，不要求授权，也不证明管理工具已部署。运行前检查工具是可执行的普通文件。本次没有在真实集群验证 dingo 版本和管理操作。

## 锁、并发与现场准备

40 集群统一使用 `cluster40` 和同一个共享 `DINGOFS_ENV_LOCK_DIR`，例如 `/home/dingofs/dingofs-test/environment-locks`。缓存节点启停、成员变更、容量与恢复仍使用测试专用池；借用组不会因合并配置变成可清理资源。Group 并发仍受已有资源冲突与独占规则保护。

本次统一使用普通环境的 work_root 和原联合测试的生命周期参数：health 60s、unmount 10s、stop 30s、cleanup 5m，避免缩短联合测试已有的退出预算。用例超时、断言与并发默认值不变。专用缓存池各自的物理地址、端口和目录保持原样；本次未重新进行现场负载验收。

省略 `remote_helper` 时，运行器通过 SSH 将当前程序按 SHA-256 缓存在远端用户的 `~/.cache/dingofs-test-runner/helpers/` 下，相同版本复用，无需单独构建或部署。要求控制端与节点均为相同架构的 Linux，且远端可运行该二进制。`validate` 不连接节点；`plan` 不写测试数据，但会准备远端程序缓存。显式设置 `remote_helper` 仍可使用预装程序；历史版本缓存不会自动删除。

## CI 与历史配置

CI 的实际环境是每次运行生成并归档的产物，不是日常环境入口。生成模板移至 `configs/ci/environment.template.yaml`；使用 `tools/render_ci_environment.py` 填入已有测试文件系统和专用工作根，详见 [CI 说明](../../docs/client-cache-integration-ci.md)。

原来的 cache、filesystem-admin 入口已合并至 `40-dingostore.yaml`；`16-tikv-attached.yaml` 改名为 `16-tikv.yaml`。迁移前配置保存在[快照](https://github.com/dingodb/dingofs-go-integration-test/tree/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/single-environment-20261112/previous-environments)。更早的十份配置仍保存在上一轮归档中。历史机器报告保持原样。

环境中的 `remote_cache` 登记远程缓存服务；`bindings.shared` 将 Profile 的 `cache_group_ref: shared` 映射到实际组名。旧字段 `cache` 仍可读取，但不能与 `remote_cache` 同时使用。
