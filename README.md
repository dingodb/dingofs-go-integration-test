# DingoFSTest

DingoFSTest 是用 Go 编写的 DingoFS 自动化测试运行器，用于验证文件读写、跨客户端一致性和缓存行为。它支持复用已有挂载（Attached），也支持按配置启动和回收测试客户端（Managed）。

## 构建与查看用例

在 Linux 上安装 Go 1.24 或更高版本，在项目根目录的同一终端执行以下命令。

```bash
runner=./bin/dingofs-test-runner
go build -buildvcs=false -o "$runner" ./cmd/dingofs-test-runner
"$runner" cases list
"$runner" cases show data.overwrite_visibility
```

`cases show` 可查看单个用例的客户端要求、执行步骤和检查项。[按分类浏览用例](docs/generated/case-catalog.md)

## 选择客户端模式

两种模式共用用例、检查项和报告格式。选择时看测试是否需要控制客户端的启动参数和生命周期。

| 模式 | 适合的测试 | 客户端由谁管理 |
| --- | --- | --- |
| Attached | 在已有挂载上验证读写，或检查两个现有客户端能否看到同一份数据 | 使用者提供挂载。Runner 通过挂载执行用例，结束后保留原客户端及挂载。 |
| Managed | 切换缓存 Profile，或验证重挂载、客户端重启和崩溃恢复 | 需要客户端的 Group 由 Runner 启动并挂载专用客户端，组内用例复用它们，组结束时卸载并回收。清理状态不确定时隔离并保留现场。 |

使用配置文件时，`environment.mode` 给出默认模式，Group 可用 `mode` 单独指定。Group 中的 `client1`、`client2` 等名称对应环境里的同名实例。Managed 的文件系统策略单独配置，可以复用已有文件系统，也可以为测试组创建临时文件系统。[客户端拓扑](docs/client-topology.md) · [文件系统生命周期](docs/filesystem-lifecycle.md)

## 运行测试

`plan` 和 `run` 按环境 ID 加锁。同一环境的 Attached 和 Managed 任务共用一把锁。锁目录应指向所有控制端共用且支持跨主机 `flock` 的位置。若环境文件已设置 `environment.lock.directory`，则优先使用该值。[环境锁配置](docs/environment-lock.md)

```bash
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks
```

### 方式一 · 复用已有挂载（Attached）

单客户端自测可直接传 `--mount`。将 `/mnt/dingofs` 换成可写的实际挂载根，`cluster40` 换成该挂载所属环境的 ID。报告目录放在被测文件系统之外。

```bash
DINGOFS_ENVIRONMENT_ID=cluster40 "$runner" run \
  --mount /mnt/dingofs --case fs.smoke --output /tmp/dingofs-results
```

跨客户端回归使用环境文件指定已有挂载。例如，16 TiKV 的 `tikv-cross-node` 套件使用 node16、node17 上同一文件系统的两个独立挂载。运行前核对环境中的主机、挂载路径和锁目录。[Attached 套件说明](configs/suites/attached/README.md)

```bash
config=configs/suites/attached/16-tikv.yaml
env_file=configs/environments/16-tikv.yaml
suite=tikv-cross-node

"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --config "$config" --environment "$env_file" --suite "$suite" --describe
"$runner" run  --config "$config" --environment "$env_file" --suite "$suite"
```

### 方式二 · 由 Runner 管理测试客户端（Managed）

下面的 40 集群示例使用已有文件系统（`filesystem.mode: existing`）。运行前核对环境文件中的文件系统名称、MDS 地址、客户端程序和工作目录。套件配置使用 `version: 3`，每个 Group 指定客户端 Profile 和用例，Suite 组合多个 Group。[Managed 客户端配置](docs/environment-yaml-configuration.md#managed-客户端)

```bash
config=configs/suites/managed/cross-client-consistency.yaml
env_file=configs/environments/40-dingostore.yaml
suite=cross-client-regular-all

"$runner" suites list --config "$config"
"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --config "$config" --environment "$env_file" --suite "$suite" --describe
"$runner" run  --config "$config" --environment "$env_file" --suite "$suite"
```

两种模式下，`validate` 都用于离线检查配置，`plan` 探测目标环境，`run` 执行测试。若只运行上述 Managed 套件中的双客户端基线组，可将 `--suite "$suite"` 替换为 `--group writer-reader-baseline`。

## 查看结果

`run` 创建报告目录后显示 RunID 和目录的绝对路径，普通运行结束时给出 `report.json` 的路径。v2 run-file 的每个批次都有自己的目录。

以一次 16 TiKV Attached 运行为例，报告相对仓库根目录的路径如下。

```text
output/attached/16-tikv/44a3bcc5b904fb1e18010d20441f8f11/report.json
```

| 文件 | 什么时候看 |
| --- | --- |
| `report.md` | 人工查看用例结果，定位失败步骤，对照预期值和实际值 |
| `report.json` | 验收整个 Suite，或查找某个用例的检查项、观察记录和清理错误 |
| `junit.xml` | 在 CI 中展示测试结果 |

### 判断是否通过

- **整个 Suite** 只有在进程退出码为 `0` 且 `report.json` 中的 `suite_complete` 为 `true` 时才算通过。例如，一项通过、另一项因缺少能力而跳过时，退出码可以为 `0`，但 `suite_complete` 为 `false`。
- **单挂载或单 Group** 按退出码和所选用例的实际结果验收。

### 排查失败

在 `report.md` 找到失败步骤，再用 Group 和用例 ID 定位 `report.json` 中对应的 `Cases` 条目。

- 查客户端读写等操作，用该条目的 `InstanceID` 在同目录匹配 `<InstanceID>*-events.json`。这些记录在组内用例调度结束时写入。
- 查挂载准备或资源清理，用 `SessionID` 打开 `<SessionID>-resources.json`。报告的 `Groups` 中也给出了对应组的 `ResourceJournal` 路径。

## 详细设计

- 了解 Case、Group、Suite 的分工，以及如何用读写、缓存和恢复证据判定测试结果。[自动化测试框架设计](docs/framework-design.md)
- 了解同一 Group 如何复用客户端、何时隔离资源，以及如何从报告追查一次会话。[Session 设计与生命周期](docs/session-design.md)
- 了解用例如何通过 Helper 操作本机或远端挂载，以及如何按角色追查一次读写。[Helper 设计与执行流程](docs/helper-design.md)
- 新增用例时，查看如何编写 YAML 步骤、注册 Go handler，并验证必需的检查项。[用例设计与接入约定](internal/cases/README.md#新增用例的接入约定)
- 按测试目标选择回归套件，确认每个 Suite 覆盖哪些 Group 和用例。[套件选择与覆盖边界](docs/suite-selection.md)
- 判断哪些 Group 可以并行、哪些必须串行，以及并发时如何隔离客户端资源。[并行调度与资源隔离](docs/group-parallel-execution.md)
