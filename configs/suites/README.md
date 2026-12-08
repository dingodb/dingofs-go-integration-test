# Suite 配置

执行模式说明测试使用哪些资源，以及由谁管理这些资源。

- **Attached（复用已有挂载）**：用例通过环境中已经挂载的客户端执行。目录名和 YAML 模式值均为 `attached`。
- **Managed（由框架管理测试资源）**：框架按 Group 配置创建或控制测试客户端、挂载或隔离缓存成员。目录名和 YAML 模式值均为 `managed`。

通用 Managed 专项按测试目标选取，可配对满足其资源要求的环境。

## 16 TiKV 专用入口

各 Suite 的用例实例数见[生成的覆盖清单](../../docs/generated/suite-coverage.md)。

| 模式 | Suite 文件 | 环境文件 | 全量 Suite | 专项 Suite |
| --- | --- | --- | --- | --- |
| Attached | [attached/16-tikv.yaml](attached/16-tikv.yaml) | [16-tikv.yaml](../environments/16-tikv.yaml) | `attached-regression` | `tikv-local` 覆盖单客户端场景，仅使用 node16 上 `client1` 的已有挂载，`tikv-cross-node` 和 `cross-node-recheck` 使用 node16/node17 |
| Managed | [managed/16-tikv.yaml](managed/16-tikv.yaml) | [16-tikv-managed.yaml](../environments/16-tikv-managed.yaml) | `managed-regression` | `remote-only`、`cache-modes`、`cache-members`、`topology` |

直接执行某个 Suite 时，用 `--config` 和 `--environment` 指定上表中的一对文件，再用 `--suite` 选择全量或专项。连跑两种模式时，使用已按批次配好环境的 [16 TiKV 回归清单](../runs/16-tikv-regression.yaml)。

### 16 集群的归类规则

16 集群优先使用 Attached。只要已有挂载、缓存节点和观测接口足以完成全部步骤并验证全部断言，就复用这些资源。只有场景需要框架按指定配置启动客户端、创建额外挂载或控制隔离缓存成员等资源时，才选用 Managed。同一场景在 16 集群全量入口中只执行一次。

2026-11-18 复核时，node16 和 node17 的客户端 bRPC `/flags` 均显示 `cache_store=disk`、`enable_cache=true`、`fill_group_cache=true`，并已绑定远程缓存组。Attached 环境登记了两个普通根挂载。以下是按当前前置条件保留在 Managed 的场景。

| Managed 专项 | 项数 | 现有环境缺少的条件 |
| --- | ---: | --- |
| remote-only | 2 | 读端要求 `cache_store=none`。两个读端的观测接口均可用，但已有挂载启用了本地磁盘缓存。 |
| cache-modes | 6 | 纯本地磁盘模式（2 项）要求不绑定远程组；本地暂存加远程缓存（2 项）要求关闭本地读缓存；无缓存和纯远程懒填充（各 1 项）要求 `cache_store=none`。 |
| cache-modes | 8 | 联合缓存读写、命中和可见性场景使用 joint-fill 或 joint-lazy 配置，均要求 `cache_store=none`。 |
| cache-members | 8 | 需要能控制初始在线状态、按步骤启动或变更成员的隔离缓存池。例如成员列表用例先启动两个成员，再加入第三个并核对列表。 |
| topology | 3 | 多客户端可见性、权限和收敛检查需要第三个已挂载客户端；登记第三台主机还需绑定相应的客户端实例。 |
| topology | 3 | 子目录可见性、嵌套映射和改名边界检查需要客户端挂载到指定子目录。 |
| topology | 2 | 共享远程缓存的覆盖写和改名场景要求两个客户端均使用 remote-only 配置。 |

已有挂载、缓存配置或可控资源变化后，按用例所需能力重新核对归属。缓存观测可用性和缓存路径是否符合断言应分别检查。

## 通用 Managed 专项

`cache-member-lifecycle.yaml` 是纯缓存服务生命周期 Suite，覆盖成员创建、成员关系、权重、解锁、离组、删除和信号重启；它不启动文件系统客户端，必须配对测试专用 `member-tests` isolated pool。用户自建环境模板见 `examples/cache-members/environment.yaml`。

`cache-capacity-topology.yaml` 按资源布局划分 Group：`cache-topology-directories` 使用两个默认目录，`cache-topology-capacity` 使用 10240/20480 两个配置容量，两个磁盘水位 Group 因夹具阈值不同保持独立。每个缓存资源仍为 `scope: case`，同 Group 内的 Case 不共享缓存进程或目录状态。

`inode-metadata-io.yaml` 统一保存 inode、基础 I/O、文件属性、目录清单、链接和 xattr 测试。`filesystem-features.yaml` 保存子目录挂载及 quota、dirstat、warmup、trash 专项。原 `cross-client-core`、`xattr-local`、`xattr-cross-client` 已迁入前者，Group 名保持不变；原 `inode-subdir-nested`、`inode-subdir-rename` 与后者的 `subdir-nested` 使用相同 Profile、挂载拓扑和契约，现统一通过 `subdir-nested` 执行。两个文件的既有 Suite 名暂时保留，但选择范围按上述职责调整；完整覆盖需要同时选择两份文件。

`cross-client-consistency.yaml` 保存无数据缓存的跨客户端基线、元数据缓存参数和基线重挂载；`cache-consistency.yaml` 保存 local-read、remote、writeback、layered 数据缓存专项。原跨客户端文件的 9 个数据缓存 Group 已移入缓存文件，Group 名保持不变。原 Suite 中迁出的部分使用 `cache-` 前缀，例如 `cache-cross-client-regular-all`；混合 Suite 现在只选择仍属于该文件的 Group。普通 `configs/runs/regular.yaml` 同时选择两个文件，保留原普通回归覆盖。

同名 Case 在不同 Profile、客户端拓扑或一致性契约下属于不同覆盖，不能仅按 Case ID 去重。历史覆盖测试逐组核对迁移后的有效配置。

通用日常回归清单 `regular.yaml` 和进程故障清单 `process-fault.yaml` 在命令行接收环境参数。40 集群的日常回归示例和故障环境要求见 [Run 编排配置](../runs/README.md)。

## 直接使用 Suite 文件

目录用于分类；常规 Managed Group 继承环境的 `environment.mode: managed`，不逐组重复声明。已有 Attached 套件和混合模式 Group 仍可显式设置 `mode`，其优先级高于环境默认。Managed 套件应配对 Managed 环境，目录名本身不强制模式。使用 `--config` 直接校验、预检或执行正式 Suite 时，须传入 `--environment`。环境需提供所选配置要求的客户端及缓存组绑定。

```bash
./bin/dingofs-test-runner validate --config configs/suites/managed/cross-client-consistency.yaml --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner plan --config configs/suites/managed/cross-client-consistency.yaml --environment configs/environments/40-dingostore.yaml --group writer-reader-baseline
./bin/dingofs-test-runner validate --config configs/suites/attached/16-tikv.yaml --environment configs/environments/16-tikv.yaml
```

`--environment` 的相对路径基于命令执行目录；`profile_files` 的相对路径基于 Suite 文件所在目录。覆盖清单生成器使用仓库内代表环境离线展开配置，仅用于文档，不提供执行时的默认环境。历史验收记录和输入快照保留原路径。

两组独立资源的试点、配置职责和配对验收入口见[资源配置与并发](../../docs/resource-concurrency.md)。正式环境的默认并发不变。

## 40 集群验收账本

先构建固定程序，再离线扫描历史报告并为当前注册用例生成账本及第一批含 10～20 个 Group 的补验 Suite。

```bash
go build -buildvcs=false -o /tmp/dingofs-test-acceptance ./cmd/dingofs-test-runner
go run ./cmd/dingofs-test-runner-acceptance-ledger \
  --root . \
  --output docs/.archive/40-acceptance-ledger \
  --groups 15 \
  --program /tmp/dingofs-test-acceptance
```

生成物包含 `ledger.json`、`ledger.md`、`batch-01.yaml` 和 `provenance.json`。执行 `batch-01` 时必须使用 `provenance.json` 指定的 40 集群环境、共享 environment lock，并使用哈希一致的程序；任一失败后停止该批，保存报告与资源清理审计。

环境选择见[环境入口与迁移说明](../environments/README.md)：同一集群可提供不同主机拓扑的环境文件，并使用相同环境锁 ID。`filesystem-features.yaml` 中的子目录挂载要求 `40-dingostore-same-host.yaml`；普通跨节点场景使用 `40-dingostore.yaml`。管理操作每次显式授权；CI 使用运行时生成的环境。

跨客户端套件使用 `cross-client`，具体 writer/reader Group 使用 `writer-reader`；旧 `dual` 名称的对应关系见[跨客户端命名迁移记录](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/cross-client-naming-migration.md)。

活动 Suite 文件按“测试对象—测试目标”命名，不在文件名中携带用例数量或 P0/P1/P2 阶段；旧文件名的对应关系见[Suite 文件名迁移](https://github.com/dingodb/dingofs-go-integration-test/blob/9710c58926f587b73f38e98fcff19849c7efcf1b/docs/suite-file-naming-migration.md)。
