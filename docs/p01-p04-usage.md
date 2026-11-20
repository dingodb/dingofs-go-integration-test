# DingoFSTest P01-P04 使用说明

## 当前交付范围

本页保留 P01–P04 阶段的使用说明和历史范围。当前用例清单、40 集群配置及最新验收状态以项目 [README](../README.md)、[用例说明](../internal/cases/README.md)和[首批一致性扩展验收](40-first-consistency-expansion-validation.md)为准。

| 能力 | 本批状态 |
| --- | --- |
| Attached 已有挂载点 | CLI/API、受监督 helper、专属实例目录 |
| Managed 本机客户端 | 配置校验、前台启动、身份检查、普通卸载、资源日志 |
| 公共生命周期 | 每个显式配置组 Prepare 一次，组内用例执行后 Close 一次 |
| 场景 | `fs.smoke`、`data.overwrite`、`data.overwrite_visibility`；写入关闭后重新打开校验 |
| 两种配置 | `test:local-read-off`、`test:local-read-on` |
| 报告 | JSON、JUnit、操作事件、生命周期日志 |
| 调度 | 配置组和实例串行；并发参数大于 1 明确拒绝 |
| 真实 DingoFS 验收 | 16-tikv Attached 与 40 集群 Managed 已执行；结果和验证边界见下文及对应记录 |
| 更多跨端一致性、分布式缓存路径、MDS 测试 | 尚未实现 |

两个 Profile 的读写通过，只说明相应客户端参数组合下的这些单端场景通过。
不证明远程缓存命中、持久性或全部 POSIX 功能正确。跨客户端可见性需由独立的双客户端场景判断。

## 构建与本地验证

要求 Go 1.24 或以上，本次使用 Go 1.24.2。正式仓库地址未定，模块名暂为 `dingofs-test`。

```bash
cd /mnt/disk3/sun-ai/go-auto
env GOCACHE=/tmp/dingofs-test-gocache GOPATH=/tmp/dingofs-test-gopath /usr/local/go/bin/go test ./...
env GOCACHE=/tmp/dingofs-test-gocache GOPATH=/tmp/dingofs-test-gopath /usr/local/go/bin/go test -race ./...
env GOCACHE=/tmp/dingofs-test-gocache GOPATH=/tmp/dingofs-test-gopath /usr/local/go/bin/go vet ./...
env GOCACHE=/tmp/dingofs-test-gocache GOPATH=/tmp/dingofs-test-gopath /usr/local/go/bin/go build -buildvcs=false -o bin/dingofs-test-runner ./cmd/dingofs-test-runner
./bin/dingofs-test-runner --help
```

普通 `go test ./...` 不连接集群。helper 集成测试使用真实子进程和临时文件，只在测试二进制内替换挂载身份探测。
当前工作区不建立 Git 仓库，构建使用 `-buildvcs=false`，不写入 VCS 版本戳。
双配置集成测试在 `internal/executor/group_session_integration_test.go`，报告明确标注 `fixture`。
Managed 子进程测试覆盖启动、提前退出、就绪超时回滚、进程身份不匹配及较慢的正常退出。40 集群真实 FUSE 挂载与卸载已验收，见 [记录](40-managed-profile-validation.md)。

## 开发自测：已有挂载点

以下是使用示例，不表示已执行对应目标。

```bash
./bin/dingofs-test-runner plan --mount /mnt/my-dingofs --output /tmp/dingofs-test-results
./bin/dingofs-test-runner run --mount /mnt/my-dingofs --output /tmp/dingofs-test-results --seed 1 --timeout 30s
```

`--mount` 必须是明确的挂载根，不接受挂载内部普通目录或符号链接别名。
报告必须位于被测文件系统之外；同设备的 bind 别名也会被拒绝。
该简写仅运行 `fs.smoke`。Attached 模式不会卸载、停止或修改提供挂载点的客户端。

用配置选择更多已实现场景：

```yaml
version: 1
environment:
  mode: attached
  driver: dingofs
groups:
  - name: my-client
    clients:
      primary: {mount: /mnt/my-dingofs}
    cases: [fs.smoke, data.overwrite]
run:
  output: /tmp/dingofs-test-results
  seed: 1
```

Attached 配置不能指定 Profile 来更改已有客户端参数。

## 测试回归：Managed 配置组

参考 [local-managed.yaml](../examples/local-managed.yaml)。修改已有文件系统名、MDS 地址、实际客户端二进制和本地工作目录后执行：

```bash
./bin/dingofs-test-runner plan --config examples/local-managed.yaml
./bin/dingofs-test-runner run --config examples/local-managed.yaml --timeout 5m
```

`plan` 只读取配置并有界执行 version/help/template 或 Attached 探测，不启动客户端、不创建测试目录；READY 表示静态前提通过，不保证后续挂载一定成功。
示例二进制不存在时，应返回 BLOCKED 和退出码 2。
`--mount` 与 `--config` 互斥。使用 `--config` 时 seed/output 在 YAML 中配置，不接受含糊的命令行覆盖。
`run.timeout` 可在 YAML 中设置总超时；显式传入 `--timeout` 时命令行覆盖它。两者均未设置时默认 `30s`。

P01–P04 阶段的 Managed 组只支持单个 MDS 地址、一个 primary、本机 owned client、已有文件系统。当前版本已支持同机两个 Managed 客户端；40 集群的可运行配置见 [40-dingostore.yaml](../configs/.legacy/40-dingostore.yaml)，后续实际验收见 [记录](40-managed-cache-visibility-validation.md)。
Managed 生命周期的健康、卸载、退出与清理时限可在 YAML 中设置；远端 Attached 客户端可分别设置 helper 路径、SSH 端口和连接超时，跨主机测试目录权限也可配置。字段、默认值及限制见 [环境 YAML 说明](environment-yaml-configuration.md)。
Attached 组还支持一个 writer 和一个 reader，且只能选择 `data.overwrite_visibility`。
Managed 模式要求在 YAML 顶层 `profiles` 显式定义客户端参数，组内的 `profile` 引用其名称；参数示例见 [local-managed.yaml](../examples/local-managed.yaml)。Attached 模式不使用 Profile，也不会更改已有客户端配置。
不部署 MDS、不创建文件系统、不需要对象存储密钥；不部署或回收 cache 服务。
`suites`、任意 flag 覆盖、base conf、YAML alias/merge 等暂不支持，会明确报错。

Managed 在 work_root 下排他创建 `<session-id>-<role>/mount|cache|log`，不复用旧挂载目录。
work_root 和报告目录须在本地非 FUSE 文件系统；每个角色的缓存目录独占。
关闭组时仅按已记录 PID/启动标识和 MountID 操作本次客户端，普通卸载失败不会自动改用 force/lazy。
遇到身份不明、helper 残留或卸载失败会保留资源并报告 Quarantined，不能视为清理完成。

## 两个已有客户端的覆盖写可见性

Attached 模式可以借用同一主机上两个指向同一文件系统、但挂载设备不同的客户端：

```yaml
groups:
  - name: same-node-normal-rdma-visibility
    expected_mount: {source: "DingoFS:dingofs-main-auto", root: /}
    consistency_window: 10s
    clients:
      writer: {mount: /home/sunjj/dingofs-tikv}
      reader: {mount: /home/sunjj/dingofs-rdma-tikv}
    cases: [data.overwrite_visibility]
```

用例让 writer 写入 64 KiB 版本 1、覆盖为版本 2，再删除文件；reader 在每一步通过自己的挂载重复重新打开并检查内容或文件不存在。每次写入关闭或删除返回后，各有独立的收敛窗口，默认 `10s`，YAML 可设置 `consistency_window`，但最大为 `10s`。窗口内允许暂时读到旧版、其他内容或文件不存在；超过窗口仍不一致则 FAIL。报告的 `reader-converged/v1`、`reader-converged/v2` 和 `reader-delete-converged` 检查记录最大时长和实际收敛时长。整次运行的 `run.timeout` 应大于三段窗口及准备时间，例如 `60s`。框架只借用这两个挂载，不启动或停止其客户端。`plan` 检查两者的挂载来源和根相同、挂载设备不同，并按 `expected_mount` 校验预期集群；它不写测试数据。运行时使用随机专属目录，reader 只读，writer 负责删除本次文件和目录。通过表示这两个客户端在此次顺序操作中于设定窗口内收敛，不证明远程缓存命中、并发竞争或重启持久性。

2026-09-23 早期立即可见性版本在 16-tikv 普通客户端 writer 与 RDMA 客户端 reader 上运行两次，均在第 2 版首次读取时发现完整第 1 版；单客户端两项均通过。这些历史 FAIL 只说明当时首次读取尚未收敛，不能据此判断是否满足现行 10 秒要求。失败实例保留测试文件，报告分别位于 `40d01446f5ef023306d53a9e0b51c6a1` 和 `c18bbb72388ea7a420a2f699c3d9ff15` 运行目录。

跨节点配对在每个角色下增加 SSH 目标 `host`，并在 `environment.remote_helper` 指定两端已有的同版本 helper：

```yaml
environment:
  mode: attached
  driver: dingofs
  remote_helper: /home/sunjj/dingofs-test/bin/dingofs-test-runner
groups:
  - name: node17-writer-node18-reader
    expected_mount: {source: "DingoFS:dingofs-stability-main16-3clients-4291", root: /}
    test_subdir: dingofs-test-qa
    consistency_window: 10s
    clients:
      writer: {host: sunjj@10.220.32.17, mount: /home/sunjj/dingofs-tikv}
      reader: {host: sunjj@10.220.32.18, mount: /home/sunjj/dingofs-tikv}
    cases: [data.overwrite_visibility]
```

控制端用无交互 SSH 启动对应节点的 helper，报告仍保存在控制端。`host` 为空时沿用本机执行。`plan` 会分别读取两端挂载身份，同一文件系统名称和根是执行前提；跨节点挂载设备号不直接比较。[16-tikv-cross-node.yaml](../configs/.legacy/16-tikv-cross-node.yaml) 配置 17 写、18 读，当前 `plan` 为 `READY`。16/17 挂载的文件系统名称不同，若改为 16 写、17 读，应被 `plan` 阻止。

可选 `groups[].test_subdir` 指定挂载点下已存在的相对目录，例如 `qa/test`。`plan` 检查各节点上该目录存在且路径中没有符号链接；用例只在其内部建立随机测试目录。留空则仍使用挂载根目录。跨节点时两个客户端必须能访问同一相对目录。`expected_mount` 的 `source` 和 `root` 在预检与准备阶段都与实际挂载身份比较。

跨节点用例使用独立的 `.dingofs-test-cross-host` 随机目录。由于不同节点的同名用户可能有不同 UID，Go 的 `os.OpenRoot` 需要目录可读，因此目录权限为 `0755`，生成的测试文件为 `0644`；其他本地用户可以读取生成的测试字节。同机用例继续使用私有的 `0700` 目录和 `0600` 文件。测试数据不应包含真实业务内容。

## Profile 与证据

| 参数 | local-read-off | local-read-on |
| --- | --- | --- |
| cache_store | disk | disk |
| enable_cache | false | true |
| enable_stage | false | false |
| cache_group | 空 | 空 |
| vfs_data_writeback | false | false |
| daemonize | false | false |

实际二进制必须提供兼容命令行及所需 flag 的 template；启动日志中的实际参数还须与渲染值一致。
requested、rendered、binary-evidence、observed 分别保存。
observed 仅为本次进程启动时观察，不是运行期间持续配置审计。
尚无真实版本验收清单，不能仅凭参数名存在断言所有 DingoFS 版本语义兼容。

## 结果与清理

产物目录是 `<output>/<run-id>/`，包含 `report.json`、`junit.xml`、实例操作事件及 session 资源日志。
被测数据位于挂载根目录或 `test_subdir` 下的 `.dingofs-test/<run-id>/<instance-id>/`；跨节点使用 `.dingofs-test-cross-host`。
成功时回收实例已记录的文件及空实例目录；失败默认保留数据，未知文件、被替换对象和历史 `.fstest` 不接管。
空 run 目录保留。Managed 本地工作目录、日志、配置及可能的缓存文件也保留，便于排查；持续回归需按资源日志确认进程/挂载已关闭后另行管理保留期。

| 退出码 | 含义 |
| --- | --- |
| 0 | 所选必要场景全部通过，产物及清理无错误 |
| 1 | 断言失败 |
| 2 | 配置、执行、产物或清理错误 |
| 3 | 缺必要覆盖、必测跳过、空集合或 INCONCLUSIVE |
| 130 | 用户取消；原始错误仍保留 |

组合结果优先级为取消、基础设施错误、断言失败、覆盖不足、通过。
缺检查、重复/未知检查、失联和 unknown 写入不会被伪装为 PASS。
高层 ReadFile 首批限制 1 MiB，协议按 64 KiB 分块；当前场景各代数据为 64 KiB。

## Go API

```go
package example

import (
    "context"
    "fmt"
    "time"
    dingofstest "dingofs-test"
)

func SelfTest() error {
    result, err := dingofstest.Run(context.Background(), dingofstest.Options{
        Mount: "/mnt/my-dingofs",
        OutputDir: "/tmp/dingofs-test-results",
        HelperPath: "/absolute/path/to/dingofs-test",
        Seed: 1,
        Timeout: 30 * time.Second,
    })
    if err != nil { return err }
    if !result.Passed() { return fmt.Errorf("test exit code: %d", result.ExitCode()) }
    return nil
}
```

API 与 CLI 使用同一 Runner。API 必须提供 helper 二进制路径，或将 `dingofs-test` 放入 PATH；nil error 不等于测试通过。
公共 API 的 ConfigPath 指定时，seed/output 以配置为准。`Plan` 返回每个已选实例的适用性和阻塞原因。

## 显式真实验收

确认目标和操作权限后可使用独立入口：

```bash
env DINGOFS_TEST_CONFIG=/absolute/path/regression.yaml DINGOFS_TEST_HELPER=/absolute/path/dingofs-test /usr/local/go/bin/go test -tags=realenv ./tests -run TestExplicitEnvironment -v
```

未提供显式配置/helper 时该入口失败，不自动扫描环境。
验收还需核对 borrowed 服务与 sentinel 未变化、同组一次挂载/卸载、参数证据、失败回滚和残留记录。
本次 40 集群 Managed 验收使用 CLI；这个独立的 `go test` 入口尚未执行。
