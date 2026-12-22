# 旧版发布范围

导入历史 Full 报告时，先用当前 [release.yaml](../../../configs/runs/release.yaml) 校验。若不匹配，再按全量矩阵 SHA-256 查找编译进 Runner 的历史清单，重新计算场景摘要并核对例外项。结果目录中的副本仅供审计。

更新发布范围前，将需要继续支持的旧版已评审清单原样保存为 `<matrix_sha256>.yaml`，运行 `go test ./internal/regression` 并重新构建 Runner。请保留已有清单。这里的文件不参与新回归的选取。
