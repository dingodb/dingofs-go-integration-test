# Run 编排配置

Run 文件引用已有的 Suite 或 Group。通用清单可在满足专项要求的环境中复用，集群专用清单面向指定集群。环境的传入方式由 Run 文件版本决定。

| 适用范围 | Run 文件 | 用途 | 环境指定方式 |
| --- | --- | --- | --- |
| 通用 | `regular.yaml`（version 1） | 日常回归，需三个客户端执行一写两读检查，最多并发执行两个资源互不冲突的 Group | 命令行传入 `--environment`，所有 selection 共用 |
| 通用 | `process-fault.yaml`（version 1） | 串行执行客户端崩溃恢复和缓存成员停机场景 | 命令行传入 `--environment`，指定独立的故障测试环境 |
| 16 TiKV 专用 | `16-tikv-regression.yaml`（version 2） | 顺序执行 16 集群的 Attached 和 Managed 回归 | 每条 selection 在 YAML 中指定自己的 `environment`，命令行只传 `--run-file` |

## 通用日常回归示例（40 集群）

在仓库根目录执行以下命令。第一条离线校验配置，第二条执行测试。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml
./bin/dingofs-test-runner run --run-file configs/runs/regular.yaml --environment configs/environments/40-dingostore.yaml
```

运行 `process-fault.yaml` 时，故障环境需要实际隔离机器、客户端、缓存进程和故障影响范围。仅更换 environment ID 无法实现隔离。

## 16 TiKV 专用回归

在 version 2 的每条 selection 中，`config` 和 `environment` 的相对路径都以 Run YAML 所在目录为基准。例如，16 集群的 Managed 批次使用以下配置。

```yaml
  - config: ../suites/managed/16-tikv.yaml
    environment: ../environments/16-tikv-managed.yaml
    suite: managed-regression
```

完整清单包含 Attached 和 Managed 两个批次。在仓库根目录执行以下命令即可校验或运行整份清单。

```bash
./bin/dingofs-test-runner validate --run-file configs/runs/16-tikv-regression.yaml
./bin/dingofs-test-runner run --run-file configs/runs/16-tikv-regression.yaml
```
