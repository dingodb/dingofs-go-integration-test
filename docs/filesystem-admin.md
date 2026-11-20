# 文件系统管理测试直接使用 dingo

环境只需声明原生程序：

```yaml
environment:
  dingo_binary: /home/dingofs/.dingo/bin/dingo
```

不再准备 `dingofs-test-control`，不再实现额外的 JSON 适配协议。旧 `control_tool` 字段会报迁移错误。此字段不替代缓存与文件系统生命周期各自已有的 dingo_binary 设置。

目录统计专项直接执行：

```text
dingo fs dirstats info --path /.dingofs-test/<run>/<case>/scope --fsname <fs> --mdsaddr <mds> --format json
dingo fs dirstats syncdir --path /.dingofs-test/<run>/<case>/scope --repair --fsname <fs> --mdsaddr <mds> --format json
```

修复后重新查询维护计数，再用 `info --recursive --strict` 扫描真实目录树校验。路径限定为本次 Case 的独立命名空间，不使用本机挂载路径作为卷内路径。管理专项要求完整文件系统挂载，不支持子目录挂载。每条真实命令、退出状态和输出写入 `<case>-control.json`。JSON 中的 RPC 错误即使退出码为 0 也会导致失败，缺失或无效计数不会当作零。

`plan` / `run` 管理专项继续要求 `--allow-filesystem-control`，并在准备资源前检查工具路径与已支持的测试能力。普通读写测试不需要此参数或工具。`validate` 仅证明配置可解析；运行节点还须具备支持上述参数及 JSON 格式的 dingo，实际命令不兼容时明确失败。

## 当前支持边界

| 专项 | 状态 |
| --- | --- |
| 目录统计 | 已接入原生 CLI；尚未进行真实集群验收 |
| 现有配额边界测试 | 启动前拒绝：测试需要 4–8 KiB/1 MiB，CLI capacity 参数只接受整数 GiB |
| 预热矩阵 | 启动前拒绝：CLI 未提供测试要求的结构化任务及文件/字节完成计数 |
| 单条回收站恢复 | 启动前拒绝：CLI 提供小时批次恢复，不能扩大为整批恢复来替代单条测试 |

保留这些 Case 的定义和原断言，不将不支持项静默跳过或标为通过。选择包含不支持项的聚合 Suite 会整体在准备阶段报错，应选择已支持的 Group。

接口依据为 [dingodb/dingocli](https://github.com/dingodb/dingocli/tree/b216c94aaf0aa96ccaf43163ea9b355af04c92f8) 的 `cli/command/fs/dirstats`、`fs/config`、`fs/quota`、`fs/warmup`、`fs/trash` 及 `internal/utils/quota_utils.go`。核实使用的源码版本记录于实施计划。并未在集群部署、变更配额或执行恢复。
