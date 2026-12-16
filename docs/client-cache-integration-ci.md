# 客户端与分布式缓存集成测试的 CI 入口

本套件验证 DingoFS 客户端访问分布式缓存时的读写正确性、缓存命中和故障处理行为；“集成测试”表示客户端与缓存服务共同参与，并非一种新的缓存类型。

入口为 `tools/run_client_cache_integration_ci.sh`，运行配置为 `configs/ci/client-cache-integration.yaml`。需要 Bash、Python 3 + PyYAML、sha256sum 和支持 v4 `coverage_rules` 的 Runner。升级配置时同步[构建 Runner](../README.md#构建与查看用例)，并更新 CI 使用的程序及校验摘要。

- `integration`：十个 joint_remote 用例中除 writeback_flush 外的九个，加单客户端故障和双客户端覆盖写，共 11 个；任何 FAIL、INCONCLUSIVE、准备或清理失败均使任务非零退出。
- `recovery` 仅执行单端中断读取和双端中断覆盖写，共 2 项。
- `diagnostics`：writeback_flush。当前只能证明远程 stage 可读，缺少服务端上传完成指标，不能证明后端 flush；预期可能 INCONCLUSIVE，不能算通过。
- `full`：全部 12 个，用于完整验收；诊断项 INCONCLUSIVE 也会使整个命令非零退出。

脚本对 plan 和 run 均启用 `--strict-coverage`。`integration`、`full` 和 `recovery` 包含故障注入，确认具备独立缓存池后，仅对此次调用设置 `DINGOFS_ALLOW_PROCESS_FAULT=1`。缺少该授权时 Runner 拒绝执行。仅做普通读写回归时，可直接使用 [Managed 联合缓存套件](../configs/suites/managed/distributed-cache/integration.yaml) 的 `smoke`。

脚本仅接受自包含配置，不接受 profile_files/environment_file 导入；环境通过独立参数指定。不要在 YAML 中嵌入凭据。原始环境快照可能含现场信息，上传 CI artifacts 前需按访问权限处理。

```bash
# CI_FILESYSTEM 必须是预先准备的测试专用文件系统；生成器不创建文件系统。
python3 tools/render_ci_environment.py \
  --filesystem "$CI_FILESYSTEM" \
  --work-root "/home/dingofs/dingofs-test/ci-${CI_JOB_ID}" \
  --output /absolute/path/ci-environment.yaml
export DINGOFS_ENV_LOCK_DIR=/home/dingofs/dingofs-test/environment-locks
# BINARY_SHA256 从经审核的构建产物清单获取，不应在执行时临时信任任意程序。
DINGOFS_ALLOW_PROCESS_FAULT=1 tools/run_client_cache_integration_ci.sh \
  /absolute/path/dingofs-test "$BINARY_SHA256" \
  configs/ci/client-cache-integration.yaml \
  /absolute/path/ci-environment.yaml \
  /absolute/path/new-ci-output "ci-${CI_JOB_ID}" integration
```

模板位于 `configs/ci/environment.template.yaml`，含占位值，必须先生成实际配置。生成器拒绝覆盖输出文件，以 0600 权限保存，保留 cluster40 锁身份。40 示例必须在 40 节点以 dingofs 用户执行；使用显式提供的已有测试文件系统、两个客户端端口和一个专用缓存节点。其他环境应复制并替换真实资源，设置对应 environment.id；同一物理环境的任务必须使用相同 ID 和可共享的锁目录。不同环境只有在真实资源独立时才能并行。

脚本创建新的私有输出目录，复制程序并核对 SHA-256，复制输入并先做原始 YAML 校验，再把输出目录写入有效配置，依次 validate、plan、run。原始输入保存在 suite.input.yaml，有效配置为 suite.yaml。实际执行始终使用输出目录中的固定程序；环境锁等待为 0，环境占用立即返回失败。不会自动重试用例、恢复锁或清理其他任务的资源。

输出包括程序哈希、输入快照、各阶段 stdout/stderr/退出码，以及 results 下的报告和资源日志。CI 无论成功失败都应保存这些文件；不得只上传成功报告。输出目录必须不存在，防止覆盖上一轮失败证据。

发现环境被隔离或清理失败时，先核查 report 与资源 journal，确认归属和残留，按恢复流程处理。environment recover 本身不能替代清理客户端、缓存和挂载。

2026-11-11：冻结版本的 11 个 baseline 用例已在 40 集群完整执行中全部通过，writeback flush 诊断项为 INCONCLUSIVE。源码、程序哈希、原始失败和最终结果见[验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-joint-ci-baseline-20261111-validation.md)。

命名迁移：原 `configs/ci/joint-cache.yaml` 和 `tools/run_joint_cache_ci.sh` 分别改名为 `configs/ci/client-cache-integration.yaml` 和 `tools/run_client_cache_integration_ci.sh`。已有 `cache.joint_remote_*` 用例 ID、Group 名、标签和历史验收归档保持不变，便于关联历史结果。

本 CI 包独立分发，在各 Profile 中显式声明缓存资源。CI 的 `integration` 含成员中断，CI 脚本根据 `DINGOFS_ALLOW_PROCESS_FAULT=1` 传入 `--allow-process-fault`。正式 [distributed-cache/integration.yaml](../configs/suites/managed/distributed-cache/integration.yaml) 将中断单列到 `fault`，并在顶层复用默认资源。两者的用例差集见[独立 CI 包](generated/suite-index.md#独立-ci-包)，作用域见[资源使用策略](resource-usage.md#同一套件复用默认资源)。
