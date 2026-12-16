# 环境级任务互斥

Attached、Managed + existing、Managed + create 使用同一规则：一个环境同时允许一个任务。独立环境可并行；任务内部的 group_jobs、jobs 及资源互斥规则不变。创建独立文件系统并不意味着客户端端口、缓存服务和计数器也独立，因此 create 同样需要环境锁。

## 配置与迁移

在环境 YAML 的 environment 下设置稳定 ID：

```yaml
environment:
  id: cluster40
  mode: managed
  driver: dingofs
  # 其余客户端、文件系统配置沿用原配置
  lock:
    directory: /srv/dingofs-test-locks
    wait_timeout: 10m
```

directory 必须是所有控制端访问的同一共享存储目录，并支持跨主机 flock。仅在一台控制机执行全部任务时，可以使用该控制机的固定本地目录。多台 CI runner 各自创建同名本地目录不能实现互斥。目录及文件按同一服务 UID 使用，不能删除或替换永久 .lock 文件，不能按任务创建锁目录。共享存储失联或锁服务异常时应停止调度并核查资源，当前实现没有存储服务端 fencing 能力。

字段缺省时分别读取 DINGOFS_ENVIRONMENT_ID、DINGOFS_ENV_LOCK_DIR。配置文件字段优先。run、在线 plan（含直接 --mount）缺少 ID 或目录会报错；静态 validate 不需要锁。旧配置仍能静态解析，但运行前必须补齐两项。

仓库中的 40 系列环境使用 `cluster40`，锁目录取自 `DINGOFS_ENV_LOCK_DIR`。16 的公共环境文件使用 `cluster16`，并在 YAML 中指定 `/mnt/disk3/sun-ai/go-auto/output/environment-locks`。不同 YAML、suite 或 attached/managed 模式只要共享实际资源，就必须使用同一 ID。不能通过改 ID 绕过占用。只有实际资源独立的环境才可以采用不同 ID；框架不能自动识别配置别名、共享后端或人工集群操作。

## 使用

```bash
# 该目录应事先由运维挂载并验证跨控制端 flock 互斥
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks

./bin/dingofs-test-runner run \
  --config configs/suites/managed/client/consistency.yaml \
  --environment configs/environments/40-dingostore.yaml \
  --suite integration --task-id ci-123 --lock-wait 10m

# 已有挂载：ID 必须与其他使用同一环境的配置一致
export DINGOFS_ENVIRONMENT_ID=cluster40
./bin/dingofs-test-runner plan --mount /mnt/dingofs --lock-wait 0s

./bin/dingofs-test-runner environment status --id cluster40
```

默认最多等待 10 分钟，--lock-wait 0s 表示立即失败。等待期间显示占用者的任务名、RunID、控制机、PID 和启动时间；任务标签默认使用 RunID。等待可被上下文取消。等待锁使用单独的等待预算。

锁在在线预检、升级准备、创建文件系统和挂载之前获取，覆盖整个执行与资源清理阶段。JSON 报告包含 environment_lock。普通断言失败但资源已安全清理，可以释放；独立保留的测试数据本身不导致环境封锁。资源清理失败、组被隔离、文件系统生命周期不确定、探测进程退出不确定，则保留待恢复状态。

## 异常恢复

进程正常安全结束后状态为 ready。异常退出后即使 flock 自动释放，running 状态仍保留；不安全清理标记 quarantined。新任务不会根据时间过期自动接管。

`environment status` 和 `environment recover` 从 `--id`、`--lock-dir` 或对应环境变量取值。检查或恢复时请指定任务实际使用的目录。例如，查询仓库 16 环境使用 `environment status --id cluster16 --lock-dir /mnt/disk3/sun-ai/go-auto/output/environment-locks`。

先查看状态，确认旧任务已结束，并核查客户端与辅助进程、挂载、缓存组、文件系统和共享配置。以下命令沿用上文设置的 40 环境锁目录。

```bash
./bin/dingofs-test-runner environment recover --id cluster40 \
  --expected-run PREVIOUS_RUN_ID \
  --reason '已确认旧进程退出、测试挂载卸载、缓存成员及配置恢复'
```

recover 不会自动清理集群；reason 是操作人员核验记录。命令必须拿到同一把 flock，不能抢占仍运行的任务；旧 RunID 必须匹配，恢复理由写入追加审计文件。不要删除锁文件、按 PID 猜测远端任务已死，或只因超时就恢复。

## 受管客户端自动恢复

`run --auto-recover` 默认关闭。首次运行和以后每次重跑都要显式启用。以下示例复用同一个可信 Runner、站点文件和锁目录。先按上文设置 `DINGOFS_ENV_LOCK_DIR`，再将 `runner` 和 `env40` 指向本次实际使用的文件。

```bash
"$runner" run --auto-recover --strict-coverage \
  --run-file configs/runs/regular.yaml --environment "$env40"

"$runner" environment status --id cluster40
```

若上次执行意外中断，重新执行相同的 `run` 命令。可以调整命令行的 `--timeout`、`--lock-wait` 和任务名。恢复成功会创建新 RunID 并重新执行所选任务。原报告、测试目录和失败证据保留。新报告的 `environment_lock.recovered_run` 指向被接管的 RunID。中断轮不会补记通过，重跑结果也不会覆盖原始失败。

### 适用范围

- 普通 Managed 套件或单环境运行清单，文件系统策略为 `existing`，每个客户端使用动态端口和完整挂载。允许观察借用的缓存组。自动恢复不会停止共享缓存、回收共享目录、删除文件系统或变更集群配置。
- 不支持 Attached、临时创建的文件系统、子目录挂载、静态端口、隔离缓存、升级、故障注入、专用磁盘、文件系统控制、失败筛选复跑、多环境序列及 v3 回归协调任务。不要将该选项传给 `plan`、`resume` 或 `environment recover`。
- 控制端需使用可信的共享锁目录。其写权限只能授予受信任的控制端。旧锁状态文件须为当前运行用户持有的私有普通文件。锁清单摘要用于检测损坏，无法防止具有同一写权限的进程伪造记录。远端助手需要支持客户端恢复和带文件身份的端口租约协议。

### 恢复顺序

1. 调度前将版本、RunID、Runner SHA-256、解析后的选择摘要和组清单原子写入环境锁状态。每组在创建客户端或重挂载之前写入 `preparing`。全部角色通过健康检查后写入 `ready`。正常关闭会移除对应组。超时或取消导致的隔离只有在资源计数闭合且无清理错误时才保留可供复查的凭据。
2. 下一次执行取得同一把独占锁后核对旧清单和当前输入。恢复和新任务登记之间没有释放锁的窗口。只从当前解析出的配置取得目标主机、客户端二进制、工作根目录和端口范围。报告、日志和进度文件均不用于授权清理。
3. 先检查所有角色的主机启动标识、进程身份、配置摘要、挂载身份和端口租约。仍在运行的客户端还须匹配命令行、可执行文件和监听端口。所有角色检查通过后才允许使用普通 `fusermount -u` 或 `fusermount3 -u`，并等待客户端正常退出。不会强制卸载、延迟卸载或按 PID 发终止信号。
4. 确认所有客户端和挂载已经退出后，再按文件设备号、inode、所有者、会话、角色、原租约进程和端口内容核对。只有能独占绑定端口时才删除匹配的租约。上次已删除的租约可在客户端和挂载均已消失、端口空闲时重复核验。恢复操作的总预算为 2 分钟，独立于锁等待和测试运行预算。
5. 锁目录的 `*.json.recovery.jsonl` 记录检查、拒绝或核验成功的事件。若跨主机操作中途失败，已完成的回收不会回滚，旧锁仍然阻止调度。相同输入可再次核验。缺少清单、处于准备阶段、发生不确定的清理、机器重启、进程身份不明、文件替换或输入变化时，保留现场并按上文人工核查。不要为了通过检查而删除锁或修改清单。

## 验证范围

2026-11-11：全项目 go test -buildvcs=false ./... 通过；envlock、runner、cli 三个包的 -race 和 go vet 通过。新增测试覆盖本机跨进程互斥、强制终止后拒绝接管、显式恢复、等待取消、不同环境并行和命令入口。此轮未连接真实集群，也未验收跨主机共享存储锁语义。
