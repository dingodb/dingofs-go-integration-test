# 40 集群截断重写后追加可见性验收（2026-10-10）

最终 v2 用例在 40 集群发现可复现的配置差异：默认组连续两次 FAIL，读端元数据缓存关闭组连续两次 PASS。默认组通过了截断至零和 32 KiB 重写，却在追加后持续读到大小正确、尾部内容错误的 48 KiB 文件，超过 10 秒窗口。不能将此场景记为整体通过，也不能仅凭当前证据确定文件系统内部根因。

## 场景与边界

[用例 YAML](../internal/cases/definitions/data/truncate_append_visibility.yaml)描述 baseline、truncate、rewrite、append、cleanup 五阶段。writer 创建并关闭 64 KiB 文件；截断至零后，独立 reader 在重写前验证 `stat` 为零且读取为空；writer 重写 32 KiB，再以真实 `O_APPEND` 追加 16 KiB；reader 在各数据阶段同轮核对大小和完整内容，全部通过后才验证删除可见性。仅 writer 修改文件，不覆盖参考项目中两个客户端轮流修改同一文件的语义；本环境也不等同于参考项目的无缓存/direct-I/O 挂载。

使用[专用配置](../configs/.legacy/40-truncate-append-visibility.yaml)：40 节点、`dingofs-main-auto` 文件系统、两个独立 Managed 客户端、10 秒 bounded-convergence。两个组的 `plan` 均为 READY。最终程序和配置安装在 `/home/dingofs/dingofs-test/truncate-append-20261010-v2/`，未覆盖旧验收产物。二进制 SHA-256 为 `a07520565fe04f66df414e62b198e0ed36c795db19796451a4f4b6e091430c8f`，配置为 `432521048489ffcb6f70797b04650cb9f31998303171b12258578c1cab6840d0`；本地与远端摘要一致。

## v2 实测结果

| 运行 | 组 | 截断空文件 | 重写 32 KiB | 追加 48 KiB | 结果 |
| --- | --- | --- | --- | --- | --- |
| 首轮 | 默认 | 第 3 轮，216 ms | 第 8 轮，751 ms | 第 94 轮、10.008 秒仍为错误尾部 | FAIL |
| 首轮 | 读端元数据缓存关闭 | 第 1 轮，16 ms | 第 1 轮，18 ms | 第 1 轮，22 ms | PASS，25 项检查、147,456 字节 |
| 复验 | 默认 | 第 3 轮，218 ms | 第 8 轮，754 ms | 第 94 轮、10.008 秒仍为错误尾部 | FAIL |
| 复验 | 读端元数据缓存关闭 | 第 1 轮，9 ms | 第 1 轮，19 ms | 第 1 轮，22 ms | PASS，25 项检查、147,456 字节 |

两次默认组最终都报告 49,152 字节和相符的文件大小，但尾部与期望不一致，最终读取 SHA-256 均为 `ad8dd0b55cd122eb16edc8e8f3b05ea7e116c61cae92392c2b9b7eb6228fd3fc`。默认组在追加检查失败后未进入用例的显式删除步骤；两次验收组都已 Closed，PrepareCount/CloseCount 均为 1，报告没有运行器或清理错误。这些是顺序 `stat`/`read` 观测，不是原子快照。元数据缓存设置与结果相关，但具体缓存失效或写入机制尚未定位。

原始报告：[首轮双组](40-truncate-append-visibility-v2-report.json)（RunID `e55afecb4db201af9634e33d4a1304c4`，SHA-256 `cf4e342d8d3e3a41f24019cda2fdafc5903b7423cbb295132711ee9388013b9e`）、[默认组复验](40-truncate-append-visibility-v2-baseline-repeat-report.json)（`2bf4b2d1f76fdf561f0fbf190246c719`，`68264323f706e6e65ea0dfca38a6995b4cd1b5c60bd6ab4dba8bf3c7f3555d7c`）、[缓存关闭组复验](40-truncate-append-visibility-v2-metadata-off-repeat-report.json)（`baebf300d93752fc6aca659e18d86552`，`60aa46969a4045176e5c16b9d9c6fc7dbd7064ed91df0869ae56ebdec268a7f0`）。首轮报告已核对远端摘要。

## 旧版结果与本地验证

[v1 报告](40-truncate-append-visibility-report.json)曾显示两组 PASS，但其检查只验证 `Truncate(0)` 的返回码；随后 `WriteFile` 自身也会截断文件，可能掩盖无效的显式截断。审查后增加重写前零长度观测，v2 才是本次最终验收依据。故障注入测试已证明旧实现会错误 PASS，v2 会正确 FAIL。

最终代码的 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...` 和生成目录 `--check` 均通过。当前工作区没有可用 Git 元数据，未提交或推送。后续应诊断默认组追加后错误尾部的来源；在此之前不能把该配置标为通过，也不应放宽完整内容断言。
