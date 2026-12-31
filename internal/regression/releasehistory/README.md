# 旧版发布范围

[回归计划](../../../configs/runs/README.md) · [发布验收规则](../../../docs/regression-quality.md)

本目录只用于旧报告复核。新执行以正式清单为准。

导入历史 Full 报告时，先用当前 [release.yaml](../../../configs/runs/release.yaml) 校验。若不匹配，再按全量矩阵 SHA-256 查找编译进 Runner 的历史清单，重新计算场景摘要并核对例外项。结果目录中的副本仅供审计。

更新发布范围前，将需要继续支持的旧版已评审清单原样保存为 `<matrix_sha256>.yaml`，运行 `go test ./internal/regression` 并重新构建 Runner。请保留已有清单。这里的文件不参与新回归的选取。
