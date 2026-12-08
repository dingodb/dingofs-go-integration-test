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

仓库中的 40 系列环境使用 `cluster40`，锁目录取自 `DINGOFS_ENV_LOCK_DIR`。16 系列的两份环境文件使用 `cluster16`，并在 YAML 中指定 `/mnt/disk3/sun-ai/go-auto/output/environment-locks`。不同 YAML、suite 或 attached/managed 模式只要共享实际资源，就必须使用同一 ID。不能通过改 ID 绕过占用。只有实际资源独立的环境才可以采用不同 ID；框架不能自动识别配置别名、共享后端或人工集群操作。

## 使用

```bash
# 该目录应事先由运维挂载并验证跨控制端 flock 互斥
export DINGOFS_ENV_LOCK_DIR=/srv/dingofs-test-locks

./bin/dingofs-test-runner run \
  --config configs/suites/managed/cross-client-consistency.yaml \
  --environment configs/environments/40-dingostore.yaml \
  --group writer-reader-baseline --task-id ci-123 --lock-wait 10m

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

## 验证范围

2026-11-11：全项目 go test -buildvcs=false ./... 通过；envlock、runner、cli 三个包的 -race 和 go vet 通过。新增测试覆盖本机跨进程互斥、强制终止后拒绝接管、显式恢复、等待取消、不同环境并行和命令入口。此轮未连接真实集群，也未验收跨主机共享存储锁语义。
