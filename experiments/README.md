# 专项试验

此目录保存尚未纳入正式回归的验证方案、专用配置、执行脚本和结果证据。正式环境与套件位于 configs，通用配置示例位于 examples。

- [group-parallel-pilot](group-parallel-pilot/README.md)：40-dingofs 上两个 Group、每组三例的串并行对照，包含原始失败和独立对照的实测记录。

从项目根目录检查本试验配置：

```bash
./bin/dingofs-test validate \
  --config experiments/group-parallel-pilot/suite.yaml \
  --environment experiments/group-parallel-pilot/environment.yaml
```

运行脚本以自身所在目录定位环境与套件文件，不依赖当前工作目录。真实执行的目标、前提和参数见试验 README。结果中的远端绝对路径属于历史证据，不随本地目录迁移改写。

原 configs/experiments/group-parallel-pilot 已迁移到此处；使用旧路径的本地命令应同步更新。正式回归不会自动包含这里的试验。
