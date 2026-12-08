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

## 运行测试

`plan` 和 `run` 使用环境 ID 和共享锁，确保同一环境同时只有一个任务。以下以 40 集群为例，锁目录应指向所有控制端共用且支持跨主机 `flock` 的位置。[环境锁配置](docs/environment-lock.md)

```bash
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks
```

### 在已有挂载上自测

将 `/mnt/dingofs` 换成可写的实际挂载根，报告目录放在被测文件系统之外。直接使用 `--mount` 时需指定该挂载所属环境的 ID。

```bash
DINGOFS_ENVIRONMENT_ID=cluster40 "$runner" run \
  --mount /mnt/dingofs --case fs.smoke --output /tmp/dingofs-results
```

### 按配置运行回归套件

运行配置使用 `version: 3`。Group 指定客户端和测试用例（Case），Suite 组合多个 Group。下面的 Managed 示例从环境文件读取集群 ID、客户端程序和工作目录，运行前请核对这些配置。[配置与执行说明](docs/environment-yaml-configuration.md)

```bash
config=configs/suites/managed/cross-client-consistency.yaml
env_file=configs/environments/40-dingostore.yaml
suite=cross-client-regular-all

"$runner" suites list --config "$config"
"$runner" validate --config "$config" --environment "$env_file"
"$runner" plan --config "$config" --environment "$env_file" --suite "$suite" --describe
"$runner" run  --config "$config" --environment "$env_file" --suite "$suite"
```

`validate` 离线检查配置，`plan` 探测目标环境，`run` 执行测试。只运行一个配置组时，将 `--suite "$suite"` 替换为 `--group writer-reader-baseline`。

## 查看结果

`run` 会打印报告路径。同一目录下的 `report.md` 可查看用例和检查结果，`report.json` 保存详细证据，`junit.xml` 供 CI 读取。验收整个 Suite 时，同时检查进程退出码为 `0` 和 `report.json` 中的 `suite_complete` 为 `true`。

本机执行记录与中间数据的索引位于 `docs/.archive/README.md`。其他工作区可查阅[历次计划与执行记录](https://github.com/dingodb/dingofs-go-integration-test/tree/9710c58926f587b73f38e98fcff19849c7efcf1b/docs)和[早期验证报告](https://github.com/dingodb/dingofs-go-integration-test/tree/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs)。
