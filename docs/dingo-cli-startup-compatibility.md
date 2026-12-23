# 客户端和分布式缓存启动兼容性

16、40 的受管客户端使用 `dingo fs mount`，隔离缓存节点使用 `dingo cache start`。普通回归使用前台进程和配置文件。借用挂载、借用缓存组保持原状。开发版本可直接执行指定的二进制。

## 运行专项

在仓库根目录构建并预演，确认执行节点和隔离资源符合预期后执行。

```bash
go build -o bin/dingofs-test-runner ./cmd/dingofs-test-runner
runner=./bin/dingofs-test-runner
env_file=configs/environments/16-tikv.yaml
plan=configs/runs/startup/smoke.yaml
"$runner" plan --dry-run --strict-coverage --environment "$env_file" --run-file "$plan"
"$runner" run --environment "$env_file" --run-file "$plan"
```

同一组 Run 也适用于 `configs/environments/40-dingofs.yaml`。每个 Run 独立选择场景，避免普通回归基线抵扣启动专项。

| [Run](../configs/runs/startup/) | 场景数 | 覆盖 |
|---|---:|---|
| smoke.yaml | 6 | 客户端与缓存各两种入口参数，联合复读命中对照 |
| regression.yaml | 16 | conf 和 args 的读写、单成员、三成员及四种联合组合 |
| full.yaml | 24 | 增加 mixed 覆盖以及两种单侧混合配置 |
| recovery.yaml | 3 | 同组三种模式，args 成员 SIGTERM、SIGKILL 后重启 |

恢复专项只对任务创建的隔离成员发信号。单独运行二进制对照组可定位 CLI 和组件之间的行为差异。

```bash
"$runner" run --environment "$env_file" --run-file configs/runs/startup/recovery.yaml --allow-process-fault
"$runner" run --environment "$env_file" --config configs/suites/management/client-startup-binary.yaml --suite client-startup-binary
```

全量回归 `configs/runs/full.yaml` 新增 args 和 mixed 各两个成员场景。发布清单的矩阵摘要同步更新，原清单保存在 `internal/regression/releasehistory/`。独立信号恢复专项不随普通冒烟运行。

## 环境和启动方式

在环境清单中配置 Dingo 的绝对路径。客户端和隔离缓存按执行节点读取 `environment.hosts.<节点>.dingo_binary`，未配置时继承 `environment.integration.dingo_binary`。Worker 可在 `environment.workers.<节点>.dingo_binary` 单独指定本机路径，省略时按相同规则继承。控制机管理查询沿用 `integration.dingo_binary`。预期组件路径仍用于校验实际进程。

```yaml
environment:
  hosts:
    node16: {node: 1, dingo_binary: /home/sunjj/pkg/dingofs_main/dingo}
    node17: {node: 2, dingo_binary: /home/sunjj/pkg/dingofs_main/dingo}
  integration:
    dingo_binary: /home/dingofs/bin/dingo
    client:
      binary: /home/sunjj/.dingo/components/dingo-client/main/dingo-client
      startup: {launcher: dingo, mode: conf}
    remote_cache:
      binary: /home/sunjj/.dingo/components/dingo-cache/main/dingo-cache
      isolated:
        startup: {launcher: dingo, mode: conf}
```

`environment init` 在控制机按 PATH 查找 dingo，找到绝对路径时写入环境默认值。找不到时模板使用占位路径 `/opt/dingofs/bin/dingo`。初始化不会登录执行节点。使用实际执行账户运行 `which dingo` 核对路径，节点不同或 PATH 中找不到时显式填写可用的绝对路径。运行测试时不会搜索 PATH。

- 旧环境没有 `startup` 时继续直接执行组件并传入 conf。显式指定 `launcher: binary` 可作为对照。运行时不自动切换入口或配置模式。
- [启动拓扑](../configs/profiles/topologies/startup.yaml) 的 `startup.client` 和 `startup.remote_cache` 覆盖环境默认值。可按逻辑角色用 `startup.members.member2.mode` 覆盖组内单个成员。用例不能指定新的可执行文件路径。
- `pool: joint` 从环境已声明的联合缓存池中选择唯一的 `lifecycle-tests` 或 `remote-only-test`。若两个池同时存在，应写明实际池名。
- `conf` 使用实例目录内的配置文件。前台进程控制使用 `--daemonize=false`。
- `args` 在模板、环境、节点、功能 Profile 和运行时参数全部合并后，按键排序生成独立 argv，保留零值、布尔值和空字符串。仅允许已审核配置项，拒绝来自环境变量的私有覆盖和间接加载配置的选项。配置快照仍用于核验和恢复。
- `mixed` 是明确的优先级测试。文件内设 `log_v=1`，CLI 传 `--log_v=2`，检查运行日志中的实际值为 2。它会覆盖该实例原有的日志详细级别。
- 受管生命周期要求前台运行。默认目录、后台化和预期启动失败由下文的隔离测试执行。

## 组件和进程证据

升级是独立的环境维护操作。16、17 的执行账户为 sunjj，使用 `/home/sunjj/pkg/dingofs_main/dingo`。40 环境的控制机和 40、41、42 执行节点统一使用 `/home/dingofs/pkg/dingo`。测试不会自动升级。

在维护窗口内，从 YAML 确定对应账户的目标路径。下面以 40 环境为例。当前版本的 `-u` 可能将新程序写入 `$HOME/.dingo/bin/dingo`。使用临时 HOME 下载，先验证版本和摘要，再将同一份程序部署到各节点的目标路径。若提示已是最新版本且未下载文件，只需核对现有程序。

```bash
cli=/home/dingofs/pkg/dingo
stage=$(mktemp -d)
HOME="$stage" http_proxy=http://10.220.69.222:1088 https_proxy=http://10.220.69.222:1088 "$cli" -u
candidate="$stage/.dingo/bin/dingo"
if test -x "$candidate"; then
  "$candidate" --version
  sha256sum "$candidate"
fi
```

安装前备份原文件，保持原文件的属主和执行权限。安装后在每个执行节点核验 YAML 指向的文件，并执行上面的 smoke 专项。

```bash
"$cli" --version
sha256sum "$cli"
"$cli" fs mount --help
"$cli" cache start --help
```

当前适配的 CLI 依据 `~/.dingo/components/installed.json` 选择活动组件。启动前检查唯一活动路径与清单二进制指向同一个文件，并检查 CLI 版本和命令帮助。前台 CLI 启动子进程并等待。框架在独立进程组中核验直接子进程、可执行文件身份和完整参数。不同的转发协议需要独立适配。启动阶段无法确认身份时拒绝接管进程。

在 `report.json` 的客户端 `launch` 和缓存会话 `launches` 中检查启动方式、CLI 版本、启动器 PID、组件 PID、实际可执行路径、参数摘要和运行参数。退出码来自框架直接等待的进程。异常恢复同时校验配置摘要、挂载身份和端口归属。CLI 帮助或版本正确只代表入口可用，挂载探测、MDS 注册和缓存数据路径仍需各自通过。

79 专用外部故障清单可以显式设置顶层 `launcher: dingo`，使用该清单已有的 `dingo` 路径以及配置文件。未完成独立环境验证前保留原有入口。外部故障脚本按实际组件 PID 执行停止和重启。

## 默认启动、后台进程和异常输入

在有 Linux 用户、PID、挂载命名空间以及 FUSE 权限的节点执行 [check_cli_startup.py](../tools/check_cli_startup.py)。使用私有 HOME、工作目录和临时 /var，避免默认缓存和日志目录互相污染。网络仍与节点共享，客户端默认端口 10000 必须可用。脚本不停止已有服务。每次调用返回单条用例的退出状态和 JSON 结果，独立于上面的 Run。

```bash
cli=/home/sunjj/pkg/dingofs_main/dingo  # 17 节点
probe=(python3 tools/check_cli_startup.py --dingo "$cli"
       --client "$HOME/.dingo/components/dingo-client/main/dingo-client"
       --cache "$HOME/.dingo/components/dingo-cache/main/dingo-cache")
for case_id in client-basic client-default client-daemon \
               client-unknown client-invalid client-missing \
               cache-unknown cache-invalid cache-missing; do
  "${probe[@]}" --case "$case_id" || exit 1
done
```

`client-basic` 仅额外设置前台运行，`client-default` 不传额外选项，`client-daemon` 显式后台运行。默认使用唯一的 local:// 文件系统，可用 `--meta mds://地址:端口/测试卷` 指定测试卷。正向场景写入、fsync、读回、删除随机文件并卸载。负向场景检查非零退出码、错误关键字及无残留进程和挂载。

缓存后台测试需要真实测试 MDS 和本机可绑定的监听地址。以下示例在 17 节点运行。每次创建随机成员，验证在线后停止，等待离线并核验归属，再解锁、离组和删除。清理失败时保留输出的成员 ID 和组名以便复核。

```bash
for case_id in cache-daemon-conf cache-daemon-args; do
  "${probe[@]}" --case "$case_id" --mds 10.220.32.16:6910 --listen-ip 10.220.32.17 || exit 1
done
```
