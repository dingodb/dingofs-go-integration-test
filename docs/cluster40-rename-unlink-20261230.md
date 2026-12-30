# 【P0 建议】跨客户端并发 rename 与 unlink 同一源文件，MDS 返回 ENOT_FOUND 后删除端仍报告成功

**已确认关联缺陷** [YFXM31-45444](https://ones.datacanvas.com/project/#/team/Aozd1Seg/issue/YFXM31-45444) 【功能测试】【mds】多客户端并发 rename 与 unlink 同一源文件，两个操作均返回成功

本报告记录 MC-03，对应自动化用例 [`meta.rename_unlink_race`](../internal/cases/definitions/metadata/rename_unlink_race.yaml) 的 `race.atomic` 检查，复现 RunID 为 `7b2c43c4b404e967f38a487b91f97060`。

同一缺陷还覆盖 MC-01 [`meta.unlink_unlink_race`](../internal/cases/definitions/metadata/unlink_unlink_race.yaml) 的 `race.legal` 检查。16-tikv 双端删除复现 3/3，详见 [MC-01 实测证据](scenario-design/metadata-atomic-20261230.md)。修复后两条用例分别验收，均要求仅一端成功，另一端返回 ENOENT。MC-03 需覆盖改名和删除分别先成功的两种顺序。

## 【版本信息】

| 组件 | 分支、版本及 Commit ID |
|---|---|
| DingoFS Client（三端） | `main-1c98d6ee1 [local]`，对应源码提交 `1c98d6ee131561901ba4de2cc8ee54f6fcb49ca0` |
| DingoFS MDS | `10.220.32.42:26900` 指标报告 `main-1c98d6e`。其余 MDS 未逐台核验 |
| DingoStore / MinIO | 部署清单列出 DingoStore 镜像标签 `232db17`。本次未采集实际运行的存储组件版本及完整提交号 |
| Go 自动化工程 | `main`，工作区基线 `f505de78667ae0e29a5b9eeb171f4058c6fd79a0`，包含未提交的测试增强。两次 Runner 构建不同，本用例的定义、执行契约摘要和工作负载种子一致 |

## 【测试环境】

- 集群 `40-dingofs`，三个独立客户端挂载同一已有文件系统 `dingofs-devtest40-minio-bj`，fs_id 为 `10078`。元数据后端为 DingoStore，数据后端为北京 MinIO。
- MDS 配置地址为 `10.220.32.40:26900`、`10.220.32.41:26900`、`10.220.32.42:26900`。本次 UnLink 请求发往第三台。
- 测试配置为 `triple.no-cache.stage-off`，关闭数据缓存和 Stage。目录项与 inode 属性缓存 TTL 均为 10 秒。运行种子为 1。

| 复现时角色 | 地址 | 操作 |
|---|---|---|
| Client1 / node41 | 10.220.32.41 | 创建文件并执行 rename |
| Client2 / node40 | 10.220.32.40 | 预热源文件并执行 unlink |
| Client3 / node42 | 10.220.32.42 | 竞争前不访问测试路径，冲突后独立取证 |

## 【问题描述】

两个客户端同时对同一源目录项执行改名和删除，两次系统调用均返回成功。删除端日志显示 MDS 对该次 UnLink 返回 ENOT_FOUND，应用看到的返回值却是 0。

应用可能据此错误确认自己已完成删除，进而触发清理、计费或任务状态流转。此次目标文件的 inode 和内容均保留，未观察到数据丢失。现有证据不能证明服务端成功提交了两次变更。

## 【复现步骤】

1. 三端挂载同一卷，确保两个写端均能修改同一测试目录。将 Client1、Client2、Client3 按 node41、node40、node42 的顺序绑定。测试期间无其他进程重建源文件。
2. Client1 创建 `src-0` 至 `src-7`，每个写入 4096 字节，保存 inode 和内容。两写端检查源文件身份、长度、链接数及内容，并通过 stat 和读取确认 `dst-0` 至 `dst-7` 均不存在。Client3 不预热。
3. 每轮用同步屏障同时放行两个请求。第一轮 Client1 执行 `rename("src-0", "dst-0")`，Client2 执行 `unlink("src-0")`。记录两端开始、结束时间及 errno。
4. 计划用独立文件执行 8 轮，任一轮双成功即停止并采集三端目录清单、stat 与读结果。若全部正常，第三端立即核验终态，两个预热端在相关缓存到期后复核。

**自动化复现入口**为 `meta.rename_unlink_race`。在项目根目录使用已构建的 Runner。以下命令仅修改临时清单中 integration 客户端的主机顺序，沿用原集群锁，先预演再执行。执行前应确认测试环境可用。

```bash
python3 - <<'PY'
from pathlib import Path
from tempfile import NamedTemporaryFile
from subprocess import run
p = Path("configs/environments/40-dingofs.yaml")
before, marker, integration = p.read_text().partition("\n  integration:")
old = "hosts: [node40, node41, node42]"
if not marker or integration.count(old) != 1:
    raise SystemExit("请核对 integration.client.hosts")
with NamedTemporaryFile(mode="w", dir=p.parent, suffix=".tmp") as f:
    f.write(before + marker + integration.replace(old, "hosts: [node41, node40, node42]"))
    f.flush()
    runner = "./bin/dingofs-test-runner"
    args = ["--environment", f.name, "--config", "configs/suites/filesystem/file.yaml",
            "--suite", "metadata-risk", "--case", "meta.rename_unlink_race"]
    run([runner, "plan", "--dry-run", *args], check=True)
    raise SystemExit(run([runner, "run", *args, "--keep-report"]).returncode)
PY
```

## 【预期结果】

源文件原本存在、目标缺失，且无第三方重建同名文件时，只允许以下两种结果。失败端系统调用应返回 -1，errno 为 ENOENT（2）。

| 改名端 | 删除端 | 最终状态 |
|---|---|---|
| 成功 | ENOENT | 源名消失，目标保留原 inode、链接数 1、长度及完整内容 |
| ENOENT | 成功 | 源名与目标名均不存在 |

三端最终视图应一致。至少一轮控制端请求区间重叠，否则并发覆盖记为无结论。

## 【实际结果】

- 第 1 轮两个系统调用均返回 0。控制端观测两次请求重叠 4.907536 毫秒。该值不能直接证明服务端事务执行区间重叠。
- 三端均查不到源名，均能列出并读取目标 `dst-0`，inode 为 `1130086867121405112`，4096 字节内容与原文件一致。
- `prepare` 通过，`race.atomic` 失败。框架立即采集三端冲突现场，未执行后 7 轮和常规 `final` 阶段。3 个挂载均已释放。

```text
check atomic failed: expected=true actual=false
src-0 inode=1130086867121405112 rename errno=0 unlink errno=0 request_overlap=true
```

## 【复现情况】

统计范围仅为 2026-12-30 这两次用例执行。用例级复现 1/2 次，实际完成的竞争轮次中复现 1/9 轮。交换角色后首轮即失败，样本不足以估计稳定复现概率。

| 改名端 / 删除端 | 实际竞争轮次 | 双成功 | 用例耗时 | RunID |
|---|---:|---:|---:|---|
| node40 / node41 | 8 | 0，均为删除成功、改名 ENOENT | 15.257 秒 | `128db2f0af27df1831a3b88e67fbc2be` |
| node41 / node40 | 1 | 1 | 3.854 秒 | `7b2c43c4b404e967f38a487b91f97060` |

第二次为单用例执行，包含准备、挂载和回收的总耗时约 43.4 秒。

## 【现场证据】

- 北京时间 2026-12-30 12:04:01.886–12:04:01.894，Client1 第 58 条事件和 Client2 第 42 条事件均返回成功。
- 12:04:01.889923，node40 客户端日志记录发往 `10.220.32.42:26900` 的 UnLink 请求耗时 452 微秒。以下为日志关键字段摘录。

```text
request_id = 1798603441889461962
fs_id = 10078
parent = 1129154481261027813
name = src-0
errcode = ENOT_FOUND
errmsg = not found dentry(1129154481261027813/src-0)
```

**定位线索**　DingoFS 提交 `1c98d6ee1` 的 `src/client/vfs/metasystem/mds/rpc.h:215–216` 将 ENOT_FOUND 转为 Status::NotExist。`mds_client.cc:945–950` 返回错误状态，同目录 `metasystem.cc:1292–1296` 的 MDSMetaSystem::Unlink 执行 `if (status.IsNotExist()) return Status::OK();`。该分支能解释应用收到成功。建议先核查此处对首次请求和重试请求的区分。本次未获得 rename 的 RPC ID，缺少认定 MDS 锁失效的证据。

[逐轮时间及 errno](scenario-design/metadata-race-20261230.csv) · [用例定义](../internal/cases/definitions/metadata/rename_unlink_race.yaml) · [测试实现](../internal/cases/namespace_mutations.go#L205-L281)

执行机原始证据目录为 `output/runs/7b2c43c4b404e967f38a487b91f97060/`。包含 `report.html`、`report.json`、`client-diagnostics.json.gz` 及实例 `36b06ba480c3d1d30cccca44682d2b52` 的三端事件文件。未附独立监控曲线或截图。
