# 40 集群读端元数据缓存隔离验证

目标：对照 `consistency-baseline`，保持写端、用例、文件大小和 10 秒收敛契约相同，仅更改独立读端的元数据缓存参数，复测 `meta.rename_visibility`。先关闭 FUSE 层，再同时关闭 FUSE 与 VFS 层。

## 实施

- [x] 为 Managed Profile 增加可选的 FUSE 与 VFS 元数据缓存字段；保留现有 Profile 的默认行为。配置加载校验秒数范围，渲染到隔离客户端的 flagfile。
- [x] 先写解析与渲染测试，验证数值 0、布尔 false 正确保留、非法数值拒绝，再实现字段。
- [x] 在 40 YAML 新增只供读端使用的 Profile 和独立组，更新严格覆盖清单版本；先 `plan --group` 再实跑该组。
- [x] 保留 JSON、客户端实际启动参数与资源清理证据；对比旧组 `stat(old)`、`readdir`、`stat(new)` 的逐次观察。
- [x] 运行普通测试、race、vet、构建，更新使用与验收说明。只依据观察给出结论，不提前归因。

## 结果

FUSE 层元数据缓存关闭、VFS 内部 TTL 保持 10 秒时，rename 仍 FAIL；FUSE 与 VFS 两层均关闭时，两次独立运行均 PASS。具体报告、参数与边界见[验收记录](../../40-metadata-cache-isolation-validation.md)。
