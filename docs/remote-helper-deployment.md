# 远端 helper 发布与预检

默认流程已改为自动分发：省略 `remote_helper`，直接运行 `plan` / `run`。运行器将当前二进制按 SHA-256 缓存在远端用户的 `~/.cache/dingofs-test-runner/helpers/<SHA-256>/dingofs-test-runner`，校验后复用；缺失时上传唯一临时文件、校验、试运行并原子发布。不同版本独立保存，不自动删除。控制端与远端须为相同架构的 Linux（amd64 或 arm64），并满足二进制运行依赖；节点需要 shell、sha256sum 和可执行的用户缓存目录。无需远端 Go 或运行时编译。

`validate` 不连接远端。`plan` 会写工具缓存并探测环境，但不写测试数据。读写、配置读取、客户端管理、缓存管理及端口分配共用自动准备入口。

以下手工发布说明仅适用于显式指定 `remote_helper` 的预装环境；默认 16 环境已经移除该字段，日常不需要部署脚本。

远端 Attached 测试通过 SSH 启动 `dingofs-test-runner --internal-helper`。控制端与远端必须使用同一次源码构建的程序；文件名中的历史后缀不能代表当前协议版本。`plan` 会连接远端并探测挂载，但不会执行用例读写。

在控制端构建并记录校验和（以下以 Linux amd64 为例）：

```sh
GOCACHE=/tmp/dingofs-test-build-cache go build -buildvcs=false -o /tmp/dingofs-test-helper ./cmd/dingofs-test-runner
sha256sum /tmp/dingofs-test-helper
```

将**同一个二进制文件**复制到每个环境文件引用的节点。先复制到临时文件，校验 SHA-256 与控制端一致，再在节点上原子改名到一个新的、带发布标识的绝对路径。保留旧文件供正在运行的测试使用。更新环境文件中相应 `hosts.*.remote_helper` 后运行 `plan`。不要只把旧文件改名为新版本，也不要在某个节点单独重编译。

手动发布可使用 `tools/install_remote_runner.py --environment <显式配置路径的环境文件> --apply`。旧版本程序可能在解码新请求时直接退出；自动分发通过使用同一产物避免此类协议不匹配。
