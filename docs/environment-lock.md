# 环境使用状态与异常恢复

## 开发自测和集成测试能否同时跑

先看计划中的「共享使用」或「独占使用」。同一环境中，只有双方都符合共享条件才可同时运行。已有挂载自测的单端 smoke 和双端 quick 按最终用例选择判断。集成回归、受控客户端、缓存管理及未评审场景保持独占。不同环境仍需确认底层资源真正独立。

```bash
./devtest environment status
./devtest environment status --target 16-tikv
./devtest plan --attached --environment configs/environments/16-tikv.yaml --smoke --summary
./bin/dingofs-test-runner environment status --environment configs/environments/16-tikv.yaml --summary
```

| 状态 | 下一步 |
|---|---|
| 空闲 | 可以发起任务，实际准入以申请时为准 |
| 共享使用中 | 兼容自测可以加入。等待中的独占任务取得入口后暂停接收新自测 |
| 独占使用中 | 稍后重试或选其他独立环境 |
| 待恢复 | 留存报告和运行 ID，核验残留后逐项恢复 |
| 状态未知 | 协调目录缺失或不可访问，检查控制端配置 |

开发自测默认遇忙立即返回，可用 `--lock-wait 30s` 指定每次申请的等待时间。常规集成入口默认等待 10 分钟，沿用 YAML 和命令行覆盖。离线预览不占用环境。在线预检和正式执行各自申请，预检通过不预留后续执行权。

## 共享范围与保护机制

仅复用已有 DingoFS 挂载的开发入口可以共享。当前允许版本 2 的 fs.smoke、data.overwrite、data.overwrite_visibility、data.fsync_visibility、data.truncate_visibility、data.unlink_recreate_visibility、meta.rename_visibility、data.close_to_open_visibility。还要满足批次并发策略、无特殊管理授权和无准备或缓存管理操作。按实际执行批次判定，含未评审用例的批次整体独占。只使用各自 RunID 下的测试目录，禁止手工重挂或清空共享目录。

共享任务持有原环境文件的共享 flock，独占任务继续使用同一文件的独占 flock。入口文件用于独占排队，名册更新单独串行化。每个共享任务持有独立槽位，进程意外退出后，名册中的未回收槽位会阻止新任务进入。状态查询的 readers 列出活动或待核验的记录。单次报告中的 ready 只证明该任务释放成功，整个环境的占用以 status 为准。

活动共享名册使用状态版本 2，避免旧恢复工具仅核验一个任务就清空其他记录。恢复完成和独占状态沿用版本 1。所有控制端应使用更新后的 Runner 查询与恢复。多个共享任务中断时，等待存活任务结束，按 status 提示的运行 ID 逐个核验和恢复，每次重新查询。共享任务不使用 Managed 自动接管。

## 跨环境开发自测

`./devtest ./dingo-client --target 40-dingofs --mds-target 16-tikv` 借用 40 的主机，在 16 建临时卷。在线预检和执行分别按 ID 顺序取得两端独占权，同一 ID 只申请一次。第二端忙时释放第一端。执行期间任一协调连接丢失会取消任务，恢复前核对两个环境的占用状态、运行 ID、客户端和临时卷。

## 固定节点协调

正式集群不需要填写 `environment.lock` 或导出 `DINGOFS_ENV_LOCK_DIR`。控制机使用 SSH 连接固定账号，在该账号的 `~/.local/state/dingofs-test/locks/` 持有共享或独占锁。状态、检查点、恢复和共享任务名册都保存在协调节点。已有挂载、动态客户端、开发自测和回归路由使用同一个环境 ID。节点内执行仍持有独立的 Worker 资源锁。

| 环境 | 协调节点 | SSH 账号与地址 |
| --- | --- | --- |
| 16-tikv | node16 | sunjj@10.220.32.16 |
| 40-dingofs | node40 | dingofs@10.220.32.40 |
| 79-rocky、79-rocky-tikv、79 故障专项 | node36 | rocky@10.220.70.36 |

`40-dingofs-DingoStore` 的逻辑 ID 为 `40-dingofs`，与部署清单一致。node40 上的物理锁继续使用 `cluster40`，与其他 40 部署以及旧 Runner 共享占用、隔离和恢复记录。跨站点按物理锁 ID 排序，改名无需迁移锁。

`79-rocky`、`79-rocky-tikv` 和 Runner 的 79 故障专项共用 `cluster79`。协调节点固定为原先已承担 SSH 协调的 node36，不更换锁目录。切换版本前应先排空所有旧任务，确认旧的故障日志已清理。详见[故障专项](fault-testing.md#与普通回归互斥)。

固定映射见 [coordinators.json](../internal/config/coordinators.json)，随 Runner 编译。旧清单中的锁目录及控制机环境变量无法覆盖这些固定映射。协调节点优先使用同地址、同端口的清单认证信息。省略时使用[控制端凭据](../configs/environments/README.md#控制端凭据)或 SSH 密钥。需要预先核实 SSH 主机密钥。部署工具通过 SSH 按当前 Runner 摘要准备远端助手。

没有站点映射的 v3 清单在角色筛选前按主机别名排序，使用首个节点。完整主机列表和服务账号必须保持一致。只有一个本机挂载且没有远端主机时使用本机用户状态目录。未登记的旧环境仍兼容显式目录或目录环境变量。多个别名可能指向不同主机集合时，先统一登记站点映射，禁止仅靠排序判断物理集群身份。

运行中控制端每 10 秒发送心跳，连接断开会取消关联任务，远端在 EOF 或 60 秒无心跳后隔离尚未确认回收的任务。协调节点故障时禁止自动切换到其他节点或控制机本地目录。中断可能留下远端工作进程，恢复前仍需核验。该机制不能强制阻止未接入协调协议的外部进程。

### 维护者迁移一次

当前两套正式环境已经完成迁移，无需重复操作。已登记的迁移目标在远端状态缺失时拒绝执行。维护者应先停调，核查所有控制端此前确实共用同一目录，再从持有原状态的控制机运行下列命令。旧目录必须是本次实际使用的路径。

```bash
./bin/dingofs-test-runner environment migrate \
  --environment configs/environments/16-tikv.yaml --lock-dir "$PWD/output/environment-locks"
```

迁移在旧环境独占保护下检查 ready 和远端连通性。原目录写入 migrated 标记并保留审计历史，随后在固定节点激活新状态。活动任务或待恢复记录会阻止迁移。激活响应中断时可使用相同参数重试，不覆盖已存在的远端状态。旧版本控制端全部退出使用前，禁止删除原状态目录。切换到不同协调节点须独立停调和迁移，不能只改映射。

## 使用

```bash
./bin/dingofs-test-runner run \
  --config configs/suites/consistency/namespace.yaml \
  --environment configs/environments/40-dingofs.yaml \
  --suite integration --task-id ci-123 --lock-wait 10m

# 已有挂载：ID 必须与其他使用同一环境的配置一致
export DINGOFS_ENVIRONMENT_ID=40-dingofs
./bin/dingofs-test-runner plan --mount /mnt/dingofs --lock-wait 0s

./bin/dingofs-test-runner environment status --id 40-dingofs
```

默认最多等待 10 分钟，--lock-wait 0s 表示立即失败。等待期间显示占用者的任务名、RunID、控制机、PID 和启动时间；任务标签默认使用 RunID。等待可被上下文取消。等待锁使用单独的等待预算。

锁在在线预检、升级准备、创建文件系统和挂载之前获取，覆盖整个执行与资源清理阶段。JSON 报告包含 environment_lock。普通断言失败但资源已安全清理，可以释放；独立保留的测试数据本身不导致环境封锁。资源清理失败、组被隔离、文件系统生命周期不确定、探测进程退出不确定，则保留待恢复状态。

## 异常恢复

进程正常安全结束后状态为 ready。异常退出后即使 flock 自动释放，running 状态仍保留；不安全清理标记 quarantined。新任务不会根据时间过期自动接管。

`environment status` 和 `environment recover` 通过 `--id` 查找固定节点。也可以直接传入 `--environment configs/environments/16-tikv.yaml` 读取与执行任务相同的配置。

先查看状态，确认旧任务已结束，并核查客户端与辅助进程、挂载、缓存组、文件系统和共享配置。以下命令向 node40 查询和提交核验记录。

```bash
./bin/dingofs-test-runner environment recover --id 40-dingofs \
  --expected-run PREVIOUS_RUN_ID \
  --reason '已确认旧进程退出、测试挂载卸载、缓存成员及配置恢复'
```

recover 不会自动清理集群；reason 是操作人员核验记录。命令必须拿到同一把 flock，不能抢占仍运行的任务；旧 RunID 必须匹配，恢复理由写入追加审计文件。不要删除锁文件、按 PID 猜测远端任务已死，或只因超时就恢复。

## 受管客户端自动恢复

`run --auto-recover` 默认关闭。首次运行和以后每次重跑都要显式启用。以下示例复用同一个可信 Runner、站点文件和锁目录。将 `runner` 和 `env40` 指向本次实际使用的文件。

```bash
"$runner" run --auto-recover --strict-coverage \
  --run-file configs/runs/regular.yaml --environment "$env40"

"$runner" environment status --id 40-dingofs
```

若上次执行意外中断，重新执行相同的 `run` 命令。可以调整命令行的 `--timeout`、`--lock-wait` 和任务名。恢复成功会创建新 RunID 并重新执行所选任务。原报告、测试目录和失败证据保留。新报告的 `environment_lock.recovered_run` 指向被接管的 RunID。中断轮不会补记通过，重跑结果也不会覆盖原始失败。

### 适用范围

- 普通 Managed 套件或单环境运行清单，文件系统策略为 `existing`，每个客户端使用动态端口和完整挂载。允许观察借用的缓存组。自动恢复不会停止共享缓存、回收共享目录、删除文件系统或变更集群配置。
- 不支持 Attached、临时创建的文件系统、子目录挂载、静态端口、隔离缓存、升级、故障注入、专用磁盘、文件系统控制、失败筛选复跑、多环境序列及 v3 回归协调任务。不要将该选项传给 `plan`、`resume` 或 `environment recover`。
- 协调节点的状态目录仅允许服务账号访问。旧锁状态文件须为当前运行用户持有的私有普通文件。锁清单摘要用于检测损坏，无法防止具有同一写权限的进程伪造记录。远端助手需要支持客户端恢复和带文件身份的端口租约协议。

### 恢复顺序

1. 调度前将版本、RunID、Runner SHA-256、解析后的选择摘要和组清单原子写入环境锁状态。每组在创建客户端或重挂载之前写入 `preparing`。全部角色通过健康检查后写入 `ready`。正常关闭会移除对应组。超时或取消导致的隔离只有在资源计数闭合且无清理错误时才保留可供复查的凭据。
2. 下一次执行取得同一把独占锁后核对旧清单和当前输入。恢复和新任务登记之间没有释放锁的窗口。只从当前解析出的配置取得目标主机、客户端二进制、工作根目录和端口范围。报告、日志和进度文件均不用于授权清理。
3. 先检查所有角色的主机启动标识、进程身份、配置摘要、挂载身份和端口租约。仍在运行的客户端还须匹配命令行、可执行文件和监听端口。所有角色检查通过后才允许使用普通 `fusermount -u` 或 `fusermount3 -u`，并等待客户端正常退出。不会强制卸载、延迟卸载或按 PID 发终止信号。
4. 确认所有客户端和挂载已经退出后，再按文件设备号、inode、所有者、会话、角色、原租约进程和端口内容核对。只有能独占绑定端口时才删除匹配的租约。上次已删除的租约可在客户端和挂载均已消失、端口空闲时重复核验。恢复操作的总预算为 2 分钟，独立于锁等待和测试运行预算。
5. 锁目录的 `*.json.recovery.jsonl` 记录检查、拒绝或核验成功的事件。若跨主机操作中途失败，已完成的回收不会回滚，旧锁仍然阻止调度。相同输入可再次核验。缺少清单、处于准备阶段、发生不确定的清理、机器重启、进程身份不明、文件替换或输入变化时，保留现场并按上文人工核查。不要为了通过检查而删除锁或修改清单。

## 验证范围

2026-11-11：全项目 go test -buildvcs=false ./... 通过；envlock、runner、cli 三个包的 -race 和 go vet 通过。新增测试覆盖本机跨进程互斥、强制终止后拒绝接管、显式恢复、等待取消、不同环境并行和命令入口。此轮未连接真实集群，也未验收跨主机共享存储锁语义。
