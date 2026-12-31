# 40-dingofs 客户端专项

[工具索引](../README.md) · [常规客户端回归](../../configs/runs/client/README.md) · [参数预览与执行](#控制机入口) · [结果判据](#判据和限制)

本目录补充[旧用例清单](legacy.csv)的 98 个 P1 和 23 个 P2 入口。每行给出原脚本相对路径、对应配置、断言函数和缩量说明。多条旧用例可以共用一个工作流，一个工作流也可以在多个配置下执行。按配置及工作流组合统计结果。[本次实测](../../docs/client-matrix-40.md)单列了失败和未验证的语义。

## 范围及准备

这套专项使用 Python 标准库从控制机通过 SSH 启动三个独立的前台客户端。另有三项使用 Go 的缓存组 Session 管理隔离成员。两种入口都独立于 full、release 和默认的 Go 测试。它们不会取得常规 Runner 的环境锁，执行前需确认集群允许测试流量。

- 仅用于 [40-dingofs](../../configs/deployments/40-dingofs.yaml) 的 26900 MDS 和现有测试卷 `dingofs-main-auto`。同名卷也存在于 6940，不能互换。三台主机须能用 SSH 非交互登录，有 `~/.dingo/components/dingo-client/main/dingo-client`、Python 3.9 以上、FUSE 3、rsync、GNU cp 和 tar。
- 通过 `--hosts` 按顺序指定 40、41、42 的地址或 SSH 别名。默认沿用本次控制机的别名。账号须能在卷根创建临时目录。测试在随机名 `gap40_<uuid>` 内写文件，部分用例需要其他身份读写该目录。运行结束核对目录 inode 和属主再删除，检查三端路径消失。仅对自己的进程和挂载做退出操作。
- `identity*` 依赖三个同名账号在各主机映射到不同 UID，FUSE 允许 allow_other。借助非交互 sudo 以 nobody、daemon 及 nobody 加 sunjj 组执行读写和删除。不会新建用户。普通组合不需要 sudo。
- `pressure` 单独在第三端通过 sudo、unshare、mkfs.ext4 和 mount 创建私有挂载命名空间，使用全新的 256 MiB 稀疏镜像和自动分配的回环设备。填充前检查挂载、大小和文件系统类型。挂载命名空间结束后自动解绑。如果 stage 仍有文件，保留镜像并将清理标为失败。不要对共享盘做填满实验。
- `lifecycle` 对本轮启动的一个前台进程发送 SIGTERM，另验四种无效配置。客户端可能以 0 退出，拒绝启动须同时满足指定错误诊断、未就绪、进程退出且无挂载。保留原始退出码。`invalid-byte` 单独测试非法 UTF-8 字节，可能引发长时间重试。
- `remote`、`layered`、`joint` 及 `identity-remote` 借用 `client-gn-auto`，不修改组配置，不停成员。测试数据可能在缓存中保留至正常淘汰。

## 控制机入口

在项目根目录执行。默认只列计划。不要以 Python 优化模式运行，断言必须启用。

```bash
python3 tools/client_matrix/test_matrix.py
python3 tools/client_matrix/run.py --profiles none local wb remote layered joint suffix expiry \
  identity identity-local identity-remote identity-wb pressure lifecycle invalid-byte
```

以下命令会实际执行，标准输出为 JSON Lines，标准错误保留 SSH 及工具诊断。出现用例失败、连接问题或清理失败时返回非零退出码。

```bash
mkdir -p output
python3 tools/client_matrix/run.py --run-40-dingofs \
  --hosts 10.220.32.40 dingofs-41 10.220.32.42 \
  --profiles none local wb remote layered joint suffix expiry \
    identity identity-local identity-remote identity-wb pressure lifecycle invalid-byte \
  >output/client-matrix.jsonl 2>output/client-matrix.stderr
```

用 `--repeat N` 在每种配置下重复所选工作流 N 轮，默认一轮。每次用例使用新目录，同一配置复用三个挂载。针对同名竞争，可按[问题记录](../../docs/same-name-race-40.md)运行以下命令。

```bash
python3 tools/client_matrix/run.py --profiles none --cases same_name_race unlink_single_winner --repeat 100 --run-40-dingofs
```

`same_name_race` 分别报告内容及操作完整性（`integrity_ok`）和创建删除计数（`accounting_ok`）。`unlink_single_winner` 只创建一次，检查并发删除是否仅一端成功。任一断言失败仍报 FAIL。查看 JSONL 的 `details.violations` 及操作明细，`unlink` 和 `open` 三元组依次为节点本地起止时间（纳秒）与 errno，0 表示成功。`rpc_windows_ns` 使用控制机单调时钟，仅表示请求窗口，跨节点不能直接用本地时间推断执行顺序。

用 `--cases` 选择工作流。以下两条分别复现并发写回读和低空间恢复问题。

```bash
python3 tools/client_matrix/run.py --run-40-dingofs --profiles wb --cases file_history
python3 tools/client_matrix/run.py --run-40-dingofs --profiles pressure \
  --cases stage_low_start stage_low_runtime stage_drain_control
```

[控制器](run.py)记录每项 START、结果、工作目录以及挂载的 PID、端口和卷标。日志中 PASS 表示该断言和用例目录清理通过。配置结束另查 CLOSED 或 CLEANUP_ERROR。进程退出超时、未完成的 START、缺少 CLOSED 都需要核对具体主机，不能把整轮判通过。

## 判据和限制

- [工作节点](worker.py)对每个挂载设置独立目录和端口，核验 fuse.dingofs 与卷标。关闭 keep_cache，内核属性及目录项缓存和 VFS 属性 TTL 设为 0。无缓存、磁盘读缓存、写回、远端、分层和联合写回组合使用相同数据断言。后缀模式关闭全局写回，只配置 `.txt:.yaml`。
- [用例](scenarios.py)校验每代完整字节、长度和对象身份。publication 区分热端首读、另一端首读及复读，首次错误即使重试成功也保留为失败。记录的耗时含两次远程读取及复读，不能当作单次客户端延迟。
- 历史检查在控制机同一单调时钟下记录 RPC 起止，枚举满足不重叠先后关系的串行顺序，同时核对返回值与终态。窗口包含 SSH 开销，可能放宽对重叠的判断。单文件读取用一次 pread。同名竞争另验成功创建数与删除数守恒。80 步状态机种子为 20261223。
- 每个客户端使用自己的指标端口。只对实际采样的阶段判定命中或写回路径。共享组使用客户端传输量，无法据此断言共享组磁盘净增长。压力扫描采用 384 项和 12 次扫描。文件树与构建缓存是小型工作负载，未跑长稳压测。
- 系统调用级验证包括 O_DIRECT、打洞、预分配、MAP_SHARED、并发截断和 SIGBUS。`mapped_truncate` 在原 `none` 配置下先做同端对照，再观察跨端截短。子进程关闭 core dump，先校验保留前缀，再访问原 32 KiB 映射的 24 KiB 位置。同端截至 16 KiB 后必须触发 SIGBUS。跨端触发 SIGBUS 或返回一个字节时记 OBSERVED，详情中的 `active_mmap_invalidation_supported` 分别为 true 或 false。新开读取错误、异常信号、控制或清理失败均记 FAIL。旧报告中该专项的 PASS 沿用历史判据。
- `local_hot` 保留原先的 A、B、A 复读顺序。改名后重建原路径，再分别读取 saved 和 move，核对前者的旧 inode 和内容、后者的新 inode 和内容。

## 隔离缓存组

将 [Go 专项](../../internal/cachegroup/client_matrix_linux_test.go) 编译为 Linux 测试程序。在 42 上使用私有目录，将程序、`worker.py`、`isolated.py` 放在同一目录。沿用[缓存节点配置格式](../../docs/cache-node-p0.md)，为本次运行指定空闲的连续端口、独立 WorkRoot、本机 ListenIP、实际二进制及三个 26900 MDS，禁止借用其他任务的目录或组。

```bash
go test -c -o /tmp/cachematrix.test ./internal/cachegroup
# 在 42 的私有目录执行以下命令
DINGO_MATRIX_CACHE_CONFIG="$PWD/cfg" DINGO_MATRIX_SCRIPT="$PWD/isolated.py" \
  ./cachematrix.test -test.run '^TestClientCacheMatrix$' -test.v -test.timeout=40m
```

ratio 用 96 个 4 MiB 文件验证两个缓存目录的增量，比值允许相对目标 2 偏差 30%。expiry 观察单个块落盘、过期消失、读后重新落盘及再次命中。offline 先等待唯一成员注册且离线，再挂载和读回。组回收由 Session 负责，失败时依据日志提供的 journal 检查归属。
