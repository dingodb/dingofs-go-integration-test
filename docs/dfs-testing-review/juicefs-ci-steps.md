# JuiceFS CI 逐项执行清单

[返回场景分析](./juicefs-ci.md) · 固定提交 4d73f9c3。点击步骤跳至该版本对应 YAML 行。事件配置按原字段列出，cron 为 UTC。每个 job 内按序执行，不同 job 的依赖见 needs。条件、容错和禁用均按声明标出，脚本内部的分支请查看链接。动态矩阵展开逻辑见对应 build-matrix 步骤。


<a id="ci-01"></a>

## 01 缓存 · [cache.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml)

cache.sh 逐项执行预热、写回、淘汰、校验与故障场景，检查客户端及临时日志。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**/cache.yml", "**/cache.sh"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/cache.yml", "**/cache.sh"]}`
- `schedule` · `[{"cron": "30 20 * * *"}]`
- `workflow_dispatch`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `cache`

- runs-on `ubuntu-22.04`
- timeout-minutes `60`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L31) · `actions/checkout@v3`
2. [Remove unused software](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L36) · continue-on-error `true` · timeout-minutes `3`
3. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L48) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L57) · timeout-minutes `10` · `./.github/actions/build`
5. [Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L61) · [cache.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/cache.sh)
6. [Check juicefs log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L65) · if `always()` · [check_juicefs_log.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_juicefs_log.sh)
7. [Check /tmp/juicefs.log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L70) · if `always()`
8. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L75) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
9. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L82) · if `failure()` · `juicedata/slack-notify-action@main`
10. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/cache.yml#L90) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

<a id="ci-02"></a>

## 02 变更日志回放 · [changelog_replay.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml)

组合源与目标引擎，建立独立数据库，changelog_replay.sh 调用 Python 测试套件，覆盖全部指定 dump 格式并归档结果。

- `push` · `{"branches": ["main", "release-**"], "paths": ["pkg/meta/**", "cmd/changelog.go", ".github/actions/build/action.yml", ".github/scripts/apt_install.sh", ".github/scripts/start_meta_engine.sh", ".github/scripts/command/changelog_replay.sh", ".github/scripts/command/changelog_replay/**", ".github/workflows/changelog_replay.yml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["pkg/meta/**", "cmd/changelog.go", ".github/actions/build/action.yml", ".github/scripts/apt_install.sh", ".github/scripts/start_meta_engine.sh", ".github/scripts/command/changelog_replay.sh", ".github/scripts/command/changelog_replay/**", ".github/workflows/changelog_replay.yml"]}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `changelog_replay`

- runs-on `ubuntu-22.04`
- strategy `{"fail-fast": false, "matrix": {"source": ["redis", "mysql", "tikv"], "destination": ["redis", "mysql", "tikv"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml#L43) · `actions/checkout@v3`
2. [Install test tools](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml#L47) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml#L49) · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml#L51) · if `matrix.source == 'tikv' || matrix.destination == 'tikv'` · `./.github/actions/cache-tiup`
5. [Test Changelog Replay](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml#L56) · timeout-minutes `30` · [changelog_replay.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/changelog_replay.sh)
6. [Prepare replay results for upload](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml#L72) · if `always() && env.REPLAY_DIR != ''`
7. [Upload replay results](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml#L75) · if `always() && env.REPLAY_DIR != ''` · `actions/upload-artifact@v4`
8. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/changelog_replay.yml#L87) · if `failure() && github.run_attempt != 1` · timeout-minutes `60` · `lhotari/action-upterm@v1`

<a id="ci-03"></a>

## 03 故障注入 · [chaos.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml)

在 kind 中部署 CSI 与依赖，启动 PVC 负载，按矩阵注入单项故障，检查完成状态、挂载与业务日志。

- `push` · `{"branches": ["release-**", "main"], "paths": ["**/chaos.yml", ".github/scripts/chaos/**"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/chaos.yml", ".github/scripts/chaos/**"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- `schedule` · `[{"cron": "0 20 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `chaos-test`

- runs-on `ubuntu-22.04`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"chaos": ["minio-delay", "minio-io", "minio-memory", "minio-cpu", "minio-bandwidth", "redis-io", "redis-delay", "redis-memory", "redis-cpu", "juicefs-bandwidth", "juicefs-memory", "juicefs-cpu", "juicefs-delay"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L43) · `actions/checkout@v3`
2. [Configure fast APT mirror](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L48) · `vegardit/fast-apt-mirror.sh@1.4.5`
3. [actions/setup-go@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L51)
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L56) · timeout-minutes `10` · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
5. [Creating kind cluster](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L63) · `helm/kind-action@v1.5.0`
6. [Print cluster information](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L66)
7. [Build And Load CSI Docker Image](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L86)
8. [Install JuiceFS CSI Driver](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L94)
9. [Deploy redis](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L101) · [redis.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/redis.yaml)
10. [Deploy minio](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L105) · [minio.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/minio.yaml)
11. [Mount Juicefs](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L110) · [sc.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/sc.yaml) · [pvc.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/pvc.yaml)
12. [Start workload](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L124) · [dynamic.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/dynamic.yaml) · [verifier.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/verifier.yaml)
13. [Install Chaos Mesh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L131)
14. [Run chaos mesh action](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L155) · [workflow.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/workflow.yaml)
15. [Verify](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L162)
16. [Check mount pod](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L196) · if `always()`
17. [Mount pod upgrade](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L208) · timeout-minutes `5` · [workflow.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/chaos/workflow.yaml)
18. [Check csi controller log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L228) · if `always()`
19. [Check csi node log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L235) · if `always()`
20. [Check mount point pod](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L245) · if `always()`
21. [Check workload logs](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L257) · if `always()`
22. [Check Redis log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L281) · if `always()`
23. [Check Minio log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L291) · if `always()`
24. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L301) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["chaos-test"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L312)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L313)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L315) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L319) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/chaos.yml#L327) · if `success()`

<a id="ci-04"></a>

## 04 文档 · [check-doc.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/check-doc.yaml)

准备 Node.js，依次检查 Markdown 格式、文本规范、断链与锚点。

- `push` · `{"branches": ["main"], "paths": ["README*.md", "docs/**", "package.json", ".autocorrectrc", ".markdownlint-cli2.jsonc", ".github/workflows/check-doc.yaml"]}`
- `pull_request` · `{"branches": ["main"], "paths": ["README*.md", "docs/**", "package.json", ".autocorrectrc", ".markdownlint-cli2.jsonc", ".github/workflows/check-doc.yaml"]}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `check-doc`

- runs-on `ubuntu-latest`

1. [Checkout repository](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/check-doc.yaml#L32) · `actions/checkout@v4`
2. [Use Node.js](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/check-doc.yaml#L34) · `actions/setup-node@v4`
3. [Install dependencies](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/check-doc.yaml#L39)
4. [Lint Markdown files (markdownlint)](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/check-doc.yaml#L42)
5. [Lint Markdown files (autocorrect)](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/check-doc.yaml#L45) · `huacnlee/autocorrect-action@main`
6. [Check broken link (including broken anchor)](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/check-doc.yaml#L49)

<a id="ci-05"></a>

## 05 CodeQL · [codeql-analysis.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml)

按语言初始化并分析，过滤排除路径，上传 SARIF。分析任务完成与告警处置须分开看。

- `push` · `{"branches": ["main", "ci/**"], "paths-ignore": ["docs/**", "**.md", ".github/scripts/**"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths-ignore": ["docs/**", "**.md", ".github/scripts/**"]}`
- `schedule` · `[{"cron": "28 20 * * 0"}]`
- `workflow_dispatch`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `analyze`

- runs-on `ubuntu-24.04`
- timeout-minutes `30`
- strategy `{"fail-fast": false, "matrix": {"language": ["go", "java", "python"]}}`

1. [Checkout repository](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L44) · `actions/checkout@v4`
2. [Set up Go](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L47) · if `matrix.language == 'go'` · `actions/setup-go@v5`
3. [Set up Java](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L54) · if `matrix.language == 'java'` · `actions/setup-java@v4`
4. [Initialize CodeQL](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L62) · `github/codeql-action/init@v3`
5. [Autobuild Go](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L72) · if `matrix.language == 'go'` · `github/codeql-action/autobuild@v3`
6. [Build Java SDK](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L76) · if `matrix.language == 'java'`
7. [Perform CodeQL Analysis](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L81) · `github/codeql-action/analyze@v3`
8. [Filter excluded paths from SARIF](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L88)
9. [Upload CodeQL SARIF](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L95) · `github/codeql-action/upload-sarif@v3`
10. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/codeql-analysis.yml#L101) · if `failure() && (github.event_name == 'schedule' || (github.event_name == 'push' && !startsWith(github.ref_name, 'ci/')))` · `juicedata/slack-notify-action@main`

<a id="ci-06"></a>

## 06 Windows 命令 · [command-win.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml)

安装 WinFsp、winsw、MinGW 和 Redis，构建后执行 Windows 文件操作、GC、备份恢复、克隆、配额等（ACL 步骤已禁用），归档日志。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**/command-win.yml", ".github/scripts/command-win/**"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/command-win.yml", ".github/scripts/command-win/**"]}`
- `workflow_dispatch` · `{"inputs": {"debug_enabled": {"type": "boolean", "description": "Run the build with tmate debugging enabled (https://github.com/marketplace/actions/debugging-with-tmate)", "required": false, "default": false}}}`
- `schedule` · `[{"cron": "0 17 * * 0"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `command-win`

- runs-on `windows-2022`

1. [Set up Go](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L38) · `actions/setup-go@v3`
2. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L43) · `actions/checkout@v3`
3. [Setup MSBuild.exe](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L48) · **禁用** · `microsoft/setup-msbuild@v1.0.3`
4. [Change Winsdk Version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L52) · **禁用** · `GuillaumeFalourd/setup-windows10-sdk-action@v1`
5. [Download WinFsp](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L58)
6. [Install WinFsp](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L66)
7. [Set up Include Headers](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L73)
8. [Install Scoop](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L83)
9. [Download winsw](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L106)
10. [Start Redis](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L111)
11. [Download MinGW](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L135)
12. [Install Git](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L141)
13. [Build Juicefs](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L153)
14. [Install Python3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L159)
15. [Wins_fs_test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L163) · [wins_fs_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/wins_fs_test.py)
16. [Test Gc](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L171) · timeout-minutes `10` · [gc.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command-win/gc.sh)
17. [Test Debug](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L180) · timeout-minutes `10` · [debug.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command-win/debug.sh)
18. [Test dump load](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L189) · timeout-minutes `10` · [dump_load.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command-win/dump_load.sh)
19. [Test acl](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L198) · **禁用** · timeout-minutes `10` · [acl.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command-win/acl.sh)
20. [Test clone](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L208) · timeout-minutes `10` · [clone.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command-win/clone.sh)
21. [Test fsck](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L218) · timeout-minutes `10` · [fsck.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command-win/fsck.sh)
22. [Test profile](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L227) · timeout-minutes `10` · [profile.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command-win/profile.sh)
23. [Test gateway](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L236) · timeout-minutes `10` · [gateway.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command-win/gateway.sh)
24. [Test quota](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L245) · timeout-minutes `10` · [quota.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command-win/quota.sh)
25. [Upload runtime logs](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L254) · if `always()` · `actions/upload-artifact@v4`
26. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command-win.yml#L266) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `mxschmitt/action-tmate@v3`

<a id="ci-07"></a>

## 07 Linux 命令 · [command.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml)

按事件生成后端列表，三个并行任务组依次调用命令脚本，分别覆盖通用命令、配额及升级与接口，最后汇总。

- `push` · `{"branches": ["main", "release-**"], "paths": [".github/actions/build/action.yml", ".github/scripts/command/*.sh", "**/command.yml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": [".github/actions/build/action.yml", ".github/scripts/command/*.sh", "**/command.yml"]}`
- `schedule` · `[{"cron": "30 20 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L39)

### `command_test1`

- needs `["build-matrix"]`
- runs-on `ubuntu-24.04-4-cores`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Remove unused software](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L68)
2. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L79) · `actions/checkout@v3`
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L84) · timeout-minutes `10` · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L88) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
5. [Download Random Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L94)
6. [Test Changelog](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L99) · timeout-minutes `25` · [changelog.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/changelog.sh)
7. [Test Tier](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L104) · if `github.event_name != 'pull_request' || github.event.pull_request.head.repo.full_name == github.repository` · timeout-minutes `40` · [tier.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/tier.sh)
8. [Delete Tier Bucket](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L116) · if `always() && (github.event_name != 'pull_request' || github.event.pull_request.head.repo.full_name == github.repository)` · timeout-minutes `10`
9. [Test Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L132) · timeout-minutes `10` · [mount.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/mount.sh)
10. [Test Gc](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L137) · timeout-minutes `10` · [gc.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gc.sh)
11. [Test Config](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L142) · timeout-minutes `10` · [config.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/config.sh)
12. [Test acl](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L147) · timeout-minutes `10` · [acl.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/acl.sh)
13. [Test Clone](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L152) · timeout-minutes `10` · [clone.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/clone.sh)
14. [Test fsck](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L157) · timeout-minutes `10` · [fsck.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/fsck.sh)
15. [Test Crash Consistency](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L162) · timeout-minutes `20` · [crash_consistency.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/crash_consistency.sh)
16. [Test Gateway](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L167) · timeout-minutes `10` · [gateway.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway.sh)
17. [Test Debug](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L172) · timeout-minutes `10` · [debug.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/debug.sh)
18. [Test Info](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L177) · timeout-minutes `10` · [info.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/info.sh)
19. [Test Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L186) · timeout-minutes `10` · [format.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/format.sh)
20. [Log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L191) · if `always()`
21. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L198) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `command_test2`

- needs `["build-matrix"]`
- runs-on `ubuntu-22.04`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L212) · `actions/checkout@v3`
2. [Remove unused software](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L217)
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L227) · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L230) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
5. [Test Quota](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L236) · timeout-minutes `30` · [quota.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/quota.sh)
6. [Log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L241) · if `always()`
7. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L248) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `command_test3`

- needs `["build-matrix"]`
- runs-on `ubuntu-22.04`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L262) · `actions/checkout@v3`
2. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L267) · `./.github/actions/build`
3. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L270) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
4. [Test Graceful upgrade](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L276) · timeout-minutes `30` · [graceful_upgrade.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/graceful_upgrade.sh)
5. [Test Interface](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L283) · timeout-minutes `20` · [interface.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/interface.sh)
6. [Log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L288) · if `always()`
7. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L297) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["command_test1", "command_test2", "command_test3"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L308)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L309)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L311) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L315) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command.yml#L323) · if `success()`

<a id="ci-08"></a>

## 08 命令差分 · [command2.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml)

以 Redis 为一端、矩阵后端为另一端，random.sh 先跑固定示例再跑随机命令，检查断言及客户端日志。

- `push` · `{"branches": ["main", "release-**"], "paths": [".github/scripts/command/random.sh", ".github/scripts/hypo/command*.py", "**/command2.yml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": [".github/scripts/command/random.sh", ".github/scripts/hypo/command*.py", "**/command2.yml"]}`
- `schedule` · `[{"cron": "30 20 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L39)

### `test`

- needs `["build-matrix"]`
- runs-on `ubuntu-22.04`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L63) · `actions/checkout@v3`
2. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L68)
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L77) · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L82) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
5. [Run Example](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L88) · timeout-minutes `60` · [random.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/random.sh)
6. [Remove unused software](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L93)
7. [Download example database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L105) · **禁用** · timeout-minutes `5` · `dawidd6/action-download-artifact@v9`
8. [Run All](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L116) · continue-on-error `true` · timeout-minutes `60` · [random.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/random.sh)
9. [check fsrand.log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L122) · if `always()`
10. [chmod example directory](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L128) · if `always()` · timeout-minutes `5`
11. [Upload example database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L136) · **禁用** · `actions/upload-artifact@v4`
12. [Check client log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L144) · if `always()`
13. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L151) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["test"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L162)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L163)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L165) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L169) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/command2.yml#L177) · if `success()`

<a id="ci-09"></a>

## 09 内核编译负载 · [compile.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml)

格式化并挂载，在文件系统上并行编译 Linux 源码，检查构建结果与客户端致命错误。

- `push` · `{"branches": ["main", "release**"], "paths": ["**/compile.yml"]}`
- `pull_request` · `{"branches": ["main", "release**"], "paths": ["**/compile.yml"]}`
- `schedule` · `[{"cron": "0 20 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L34)

### `compile`

- needs `build-matrix`
- runs-on `ubuntu-24.04-4-cores`
- timeout-minutes `120`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L58) · `actions/checkout@v3`
2. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L63)
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L72) · timeout-minutes `10` · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L78) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
5. [Remove unused software](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L84) · timeout-minutes `10`
6. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L95) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
7. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L102) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L108) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Build Redis](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L115) · timeout-minutes `10`
10. [Install Depenency for Kernel](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L124)
11. [Build Kernel](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L128) · timeout-minutes `90`
12. [Build Spack](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L138) · **禁用**
13. [Log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L152) · if `always()`
14. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L159) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["compile"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L169)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L170)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L172) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L176) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/compile.yml#L184) · if `success()`

<a id="ci-10"></a>

## 10 覆盖率汇总 · [coverage-report.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml)

清理旧数据，挂载覆盖率目录，按分支与测试类型选择日期，汇总并上传。部分无数据分支会成功退出。

- `push` · `{"branches": ["main", "release**"], "paths": ["**/coverage-report.yml"]}`
- `pull_request` · `{"branches": ["main", "release**"], "paths": ["**/coverage-report.yml"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}, "last_date": {"type": "string", "description": "last date of coverage data", "required": false, "default": ""}}}`
- `schedule` · `[{"cron": "0 23 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `coverage-report`

- runs-on `ubuntu-22.04`
- timeout-minutes `120`
- strategy `{"fail-fast": false, "matrix": {"branch": ["main"], "test": ["ut", "it", "all"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml#L47) · timeout-minutes `1` · `actions/checkout@v3`
2. [mount coverage dir for cleanup](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml#L53) · if `${{ matrix.test == 'all' }}` · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [clean up old coverage data](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml#L64) · if `${{ matrix.test == 'all' }}` · continue-on-error `true` · timeout-minutes `10`
4. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml#L72) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
5. [Determine lastdate dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml#L82) · timeout-minutes `120`
6. [Generate today's coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml#L94) · timeout-minutes `90`
7. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml#L131) · timeout-minutes `10`
8. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/coverage-report.yml#L150) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `30` · `lhotari/action-upterm@v1`

<a id="ci-11"></a>

## 11 依赖审查 · [dependency-review.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dependency-review.yml)

PR 中使用 dependency-review-action 审查依赖变化，判定由 Action 配置控制。

- `pull_request`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `dependency-review`

- runs-on `ubuntu-22.04`

1. [Checkout Repository](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dependency-review.yml#L21) · `actions/checkout@v3`
2. [Dependency Review](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dependency-review.yml#L23) · `actions/dependency-review-action@v2`

<a id="ci-12"></a>

## 12 同引擎备份恢复 · [dump_load.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml)

准备元数据与测试数据，分别运行二进制、快速 JSON、普通 JSON 模式的导出导入测试，检查日志。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**/start_meta_engine.sh", "**/dump_load.yml", "**/dump_load.sh"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/start_meta_engine.sh", "**/dump_load.yml", "**/dump_load.sh"]}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L37)

### `dump_load`

- needs `["build-matrix"]`
- runs-on `ubuntu-24.04-4-cores`
- timeout-minutes `90`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L60) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L65) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L74)
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L83) · timeout-minutes `10` · `./.github/actions/build`
5. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L89) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
6. [Set up Node.js](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L95) · `actions/setup-node@v6`
7. [Download Random Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L100)
8. [Test Load & Dump with Binary](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L105) · continue-on-error `true` · timeout-minutes `30` · [dump_load.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh)
9. [Test Load & Dump with Json Fast Mode](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L111) · timeout-minutes `30` · [dump_load.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh)
10. [Test Load & Dump with Json](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L116) · timeout-minutes `30` · [dump_load.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load.sh)
11. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L121) · if `always()`
12. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L127) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
13. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L134) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["dump_load"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L145)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L146)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L148) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L152) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
5. [upload total coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L161) · continue-on-error `true` · timeout-minutes `30` · `./.github/actions/upload-total-coverage`
6. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L168) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
7. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load.yml#L176) · if `success()`

<a id="ci-13"></a>

## 13 备份恢复基准 · [dump_load_bench.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml)

清理环境并准备后端，分格式执行 dump/load 基准，记录耗时及日志。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**/dump_load_bench.yml", "**/dump_load_bench.sh"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/dump_load_bench.yml", "**/dump_load_bench.sh"]}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L35)

### `dump_load_bench`

- needs `["build-matrix"]`
- runs-on `ubuntu-24.04-4-cores`
- timeout-minutes `90`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L58) · `actions/checkout@v3`
2. [Clean up](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L63)
3. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L69) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
4. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L78)
5. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L87) · timeout-minutes `10` · `./.github/actions/build`
6. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L93) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
7. [Set up Node.js](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L99) · `actions/setup-node@v4`
8. [Benchmark dump load in binary format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L104) · timeout-minutes `60` · [dump_load_bench.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_bench.sh)
9. [Benchmark dump load fast](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L115) · timeout-minutes `60` · [dump_load_bench.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_bench.sh)
10. [Benchmark dump load](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L126) · timeout-minutes `60` · [dump_load_bench.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_bench.sh)
11. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L137) · if `always()`
12. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L143) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
13. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L150) · if `failure()` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["dump_load_bench"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L161)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L162)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L164) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L168) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
5. [upload total coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L177) · continue-on-error `true` · timeout-minutes `30` · `./.github/actions/upload-total-coverage`
6. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L184) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
7. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_bench.yml#L192) · if `success()`

<a id="ci-14"></a>

## 14 跨引擎迁移 · [dump_load_cross_meta.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml)

选源和目标组合，分格式运行导入导出脚本，对比文件树、属性和泄漏检查结果，归档 dump。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**/start_meta_engine.sh", "**/dump_load_cross_meta.yml", "**/dump_load_cross_meta.sh"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/start_meta_engine.sh", "**/dump_load_cross_meta.yml", "**/dump_load_cross_meta.sh"]}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `dump_load_cross_meta`

- runs-on `ubuntu-22.04`
- timeout-minutes `90`
- strategy `{"fail-fast": false, "matrix": {"meta1": ["redis"], "meta2": ["sqlite3"], "include": [{"meta1": "mysql", "meta2": "redis"}, {"meta1": "mysql", "meta2": "tikv"}]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L56) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L61) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L70)
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L79) · timeout-minutes `10` · `./.github/actions/build`
5. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L85) · if `matrix.meta1 == 'tikv' || matrix.meta2 == 'tikv' || matrix.meta1 == 'tidb' || matrix.meta2 == 'tidb'` · `./.github/actions/cache-tiup`
6. [Test Load & Dump with Json Fast Mode](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L91) · timeout-minutes `30` · [dump_load_cross_meta.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_cross_meta.sh)
7. [Test Load & Dump with Binary](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L96) · timeout-minutes `30` · [dump_load_cross_meta.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_cross_meta.sh)
8. [Test Load & Dump with Json](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L101) · timeout-minutes `30` · [dump_load_cross_meta.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/dump_load_cross_meta.sh)
9. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L106) · if `always()`
10. [Upload dumpfiies](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L112) · if `failure()` · timeout-minutes `5` · `actions/upload-artifact@v4`
11. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L123) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
12. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L130) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["dump_load_cross_meta"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L141)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L142)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L144) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L148) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
5. [upload total coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L157) · continue-on-error `true` · timeout-minutes `30` · `./.github/actions/upload-total-coverage`
6. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L164) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
7. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/dump_load_cross_meta.yml#L172) · if `success()`

<a id="ci-15"></a>

## 15 文件系统差分 · [fsrand.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml)

启用 ACL 与 xattr，先跑两个固定示例集，再由 Hypothesis 对两棵树执行相同操作，检查断言和致命日志。

- `push` · `{"branches": ["main", "release**"], "paths": ["**/fsrand.yml", "**/fs.py", "**/fs_test.py", "**/fs_acl_test.py"]}`
- `pull_request` · `{"branches": ["main", "release**"], "paths": ["**/fsrand.yml", "**/fs.py", "**/fs_test.py", "**/fs_acl_test.py"]}`
- `schedule` · `[{"cron": "0 17 * * 0"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `fsrand`

- runs-on `ubuntu-latest`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"meta": ["redis", "mysql", "tikv"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L46) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L51) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L60)
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L69) · timeout-minutes `10` · `./.github/actions/build`
5. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L75) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
6. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L81) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
7. [Install tool](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L89) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
8. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L95) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L101) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
10. [Run Examples](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L111) · timeout-minutes `10` · [fs_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/fs_test.py) · [fs_acl_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/fs_acl_test.py)
11. [Download example database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L117) · **禁用** · timeout-minutes `5` · `dawidd6/action-download-artifact@v9`
12. [Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L128) · continue-on-error `true` · timeout-minutes `120` · [fs.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/fs.py)
13. [check fsrand.log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L134) · if `always()`
14. [chmod example directory](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L140) · if `always()` · timeout-minutes `5`
15. [Upload example database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L148) · **禁用** · `actions/upload-artifact@v4`
16. [check juicefs.log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L156) · if `always()`
17. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L168) · timeout-minutes `5` · `./.github/actions/upload-coverage`
18. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L174) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["fsrand"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L185)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L186)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L188) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L192) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsrand.yml#L200) · if `success()`

<a id="ci-16"></a>

## 16 Python fsspec · [fsspec.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml)

建虚拟环境、编译 libjfs、格式化卷，设置 JUICEFS_META 并执行 pytest。

- `push` · `{"branches": ["main", "release**"], "paths": ["**/fsspec.yml"]}`
- `pull_request` · `{"branches": ["main", "release**"], "paths": ["**/fsspec.yml"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- `schedule` · `[{"cron": "0 16 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `fsspec`

- runs-on `ubuntu-22.04`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"meta": ["redis", "mysql", "tikv"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L40) · timeout-minutes `1` · `actions/checkout@v3`
2. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L44)
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L53) · timeout-minutes `10` · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L59) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
5. [Create venv](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L65)
6. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L70) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
7. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L78) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Build and install SDK](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L84) · timeout-minutes `5`
9. [Build and install juicefs spec](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L90) · timeout-minutes `10`
10. [Run Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L99) · timeout-minutes `10` · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
11. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L109) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `30` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["fsspec"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L120)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L121)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L123) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L127) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/fsspec.yml#L135) · if `success()`

<a id="ci-17"></a>

## 17 S3 随机测试 · [gateway-random.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml)

准备网关和后端，先执行示例再执行随机 S3 操作，检查断言日志。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**/gateway-random.yml", "**/gateway-random.sh", ".github/scripts/hypo/s3**.py"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/gateway-random.yml", "**/gateway-random.sh", ".github/scripts/hypo/s3**.py"]}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L38)

### `gateway-random`

- needs `build-matrix`
- runs-on `ubuntu-22.04`
- timeout-minutes `90`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L60) · `actions/checkout@v3`
2. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L65)
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L74) · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L79) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
5. [Test with example](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L85) · [gateway-random.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway-random.sh)
6. [Download example database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L94) · **禁用** · timeout-minutes `5` · `dawidd6/action-download-artifact@v9`
7. [Test randomly](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L105) · continue-on-error `true` · timeout-minutes `60` · [gateway-random.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/command/gateway-random.sh)
8. [check fsrand.log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L116) · if `always()`
9. [chmod example directory](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L122) · if `always()` · timeout-minutes `5`
10. [Upload example database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L130) · **禁用** · `actions/upload-artifact@v4`
11. [check log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L138) · if `always()`
12. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L146) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["gateway-random"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L156)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L157)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L159) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L163) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway-random.yml#L171) · if `success()`

<a id="ci-18"></a>

## 18 网关同步 · [gateway.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml)

按文件大小、隔离级别及后端启动网关，多进程同步后递归 diff，另测空目录行为。

- `push` · `{"branches": ["release-**"], "paths-ignore": ["docs/**", "**.md"]}`
- `pull_request` · `{"branches": ["release-**"], "paths-ignore": ["docs/**", "**.md"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `gateway`

- runs-on `ubuntu-24.04-4-cores`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"meta": ["sqlite3", "redis", "tikv", "badger", "etcd", "fdb"], "file_size": ["100M"], "isolation_level": [""], "include": [{"meta": "mariadb", "file_size": "100M", "isolation_level": "read committed"}, {"meta": "mysql", "file_size": "100M", "isolation_level": "read committed"}, {"meta": "mysql", "file_size": "100M", "isolation_level": "repeatable read"}, {"meta": "mysql", "file_size": "100M", "isolation_level": "serializable"}, {"meta": "postgres", "file_size": "100M", "isolation_level": "read committed"}, {"meta": "postgres", "file_size": "100M", "isolation_level": "repeatable read"}, {"meta": "postgres", "file_size": "100M", "isolation_level": "serializable"}, {"meta": "tidb", "file_size": "100M", "isolation_level": "read committed"}, {"meta": "tidb", "file_size": "100M", "isolation_level": "repeatable read"}]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L75) · `actions/checkout@v3`
2. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L80)
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L89) · timeout-minutes `10` · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L95) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
5. [Start meta](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L102) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
6. [Install tools](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L108) · [download_mc.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/download_mc.sh)
7. [start gateway](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L114) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Sync with multiple process](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L128) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Sync with empty dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L171) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
10. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L199) · if `always()`
11. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L208) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `1` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["gateway"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L218)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L219)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L221) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L225) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/gateway.yml#L233) · if `success()`

<a id="ci-19"></a>

## 19 挂载集成 · [integrationtests.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml)

运行 gofslock 和 flock，编译 secfs.test 工具，运行 fsx 随机 I/O（fsracer 已编译，运行步骤禁用），检查日志。

- `push` · `{"branches": ["main", "release-*"], "paths": ["**.c", "**.go", "Makefile", "**/integrationtests.yml"]}`
- `pull_request` · `{"branches": ["main", "release-*"], "paths": ["**.c", "**.go", "Makefile", "**/integrationtests.yml"]}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L40)

### `integrationtests`

- needs `build-matrix`
- runs-on `ubuntu-22.04`
- timeout-minutes `120`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L63) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L68) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L77)
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L86) · `./.github/actions/build`
5. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L91) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
6. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L97) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
7. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L105) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L111) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Fslock Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L118) · timeout-minutes `5`
10. [flock test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L127) · timeout-minutes `5`
11. [make secfs.test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L134) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
12. [Fsx Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L141) · timeout-minutes `16`
13. [Fsracer Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L154) · **禁用** · timeout-minutes `16`
14. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L166) · if `always()`
15. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L172) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
16. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L179) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["integrationtests"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L189)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L190)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L192) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L196) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/integrationtests.yml#L204) · if `success()`

<a id="ci-20"></a>

## 20 Lance 测试样本 · [lance-resolver-fixture-drift.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml)

准备 Go 和 Python，检查测试样本漂移、预热范围是否充分，再运行黄金样本比对。

- `push` · `{"branches": ["main", "release-**"], "paths": ["tools/lance-resolver/**", "**/lance-resolver-fixture-drift.yml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["tools/lance-resolver/**", "**/lance-resolver-fixture-drift.yml"]}`
- `workflow_dispatch`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `fixture-drift`

- runs-on `ubuntu-22.04`
- timeout-minutes `15`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml#L29) · `actions/checkout@v4`
2. [Set up Go](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml#L31) · `actions/setup-go@v4`
3. [Set up Python](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml#L35) · `actions/setup-python@v5`
4. [Install pinned Lance writer](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml#L39)
5. [Check fixture drift](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml#L41)
6. [Build resolver for range verification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml#L43)
7. [Verify warmup range sufficiency (adversarial)](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml#L45)
8. [Golden tests](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/lance-resolver-fixture-drift.yml#L54)

<a id="ci-21"></a>

## 21 LTP 文件系统 · [ltpfs.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml)

启动 Redis 并挂载，构建 LTP，用 rm_fs 过滤列表，执行 fs-jfs 并检查 TCONF 与失败日志。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**/ltpfs.yml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/ltpfs.yml"]}`
- `schedule` · `[{"cron": "30 20 * * *"}]`
- `workflow_dispatch`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `ltpfs`

- runs-on `ubuntu-24.04`
- timeout-minutes `60`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L29) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L34) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L43) · timeout-minutes `10` · `./.github/actions/build`
4. [Copy](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L47) · [rm_list.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/bash/rm_list.sh)
5. [Run Redis](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L52)
6. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L57)
7. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L61)
8. [LTP FS](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L65) · timeout-minutes `50` · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
9. [tconf Log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L88) · if `always()`
10. [check ltpsyscall failed log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L93) · if `always()`
11. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L98) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
12. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpfs.yml#L105) · if `failure()` · `juicedata/slack-notify-action@main`

<a id="ci-22"></a>

## 22 LTP 系统调用 · [ltpsyscalls.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml)

选择后端与测试类型，挂载后构建 LTP，按 rm_syscalls 过滤并执行 syscalls-jfs，检查失败日志。

- `push` · `{"branches": ["release-**"], "paths-ignore": ["docs/**"]}`
- `pull_request` · `{"branches": ["release-**"], "paths-ignore": ["docs/**"]}`
- `schedule` · `[{"cron": "30 20 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `ltpsyscalls`

- runs-on `ubuntu-24.04`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"meta": ["redis"], "type": ["head", "middle", "tail"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L41) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L46) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L55)
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L64) · timeout-minutes `10` · `./.github/actions/build`
5. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L70) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
6. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L76) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
7. [Copy](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L84) · [rm_list.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/bash/rm_list.sh)
8. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L89) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L95) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
10. [Install LTP Syscalls](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L101) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
11. [Run LTP Syscalls](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L113) · timeout-minutes `60`
12. [tconf Log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L151) · if `always()`
13. [check ltpsyscall failed log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L156) · if `always()`
14. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L161) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
15. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L168) · if `failure()` · `juicedata/slack-notify-action@main`
16. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/ltpsyscalls.yml#L176) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

<a id="ci-23"></a>

## 23 变异测试 · [mutate-test.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml)

生成测试文件矩阵，准备数据库，执行变异测试，汇总报告并按条件写入 PR 评论。

- `pull_request` · `{"branches": ["main"], "paths": ["**/*_test.go"]}`
- `workflow_dispatch` · `{"inputs": {"test_file": {"type": "string", "description": "the go test file relative path you want to mutate, eg cmd/meta/xattr_test.go", "required": true, "default": ""}, "job_total": {"type": "string", "description": "number of job to run mutation test", "required": true, "default": "1"}, "debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L36)
2. [Configure fast APT mirror](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L40) · `vegardit/fast-apt-mirror.sh@1.4.5`
3. [Set up Go](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L43) · `actions/setup-go@v3`
4. [install go-mutesting](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L48)
5. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L52) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh) · [parse_black_list.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/mutate/parse_black_list.py) · [parse_job_total.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/mutate/parse_job_total.py)

### `mutate-test`

- needs `build-matrix`
- if `!github.event.pull_request.draft`
- runs-on `ubuntu-22.04`
- timeout-minutes `120`
- strategy `{"fail-fast": false, "matrix": {"test_file": "${{ fromJson(needs.build-matrix.outputs.matrix) }}"}}`

1. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L127)
2. [Get Current Job Log URL](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L129) · `Tiryoh/gha-jobid-action@v0`
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L136) · timeout-minutes `10` · `./.github/actions/build`
4. [Remove problem matcher for go](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L140)
5. [Install Packages](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L145) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
6. [Prepare Database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L152) · timeout-minutes `10`
7. [run mutate test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L161) · [parse_test_cases.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/mutate/parse_test_cases.py) · [parse_black_list.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/mutate/parse_black_list.py) · [mutesting.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/mutate/mutesting.py) · [save_report.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/mutate/save_report.py)
8. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L210) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["build-matrix", "mutate-test"]`
- if `always() && !github.event.pull_request.draft`
- runs-on `ubuntu-22.04`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L220)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L221)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L223) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Install tools](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L227)
5. [Generate mutate report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L231) · [query_report.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/mutate/query_report.py)
6. [mshick/add-pr-comment@v2](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L246)
7. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L255) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
8. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/mutate-test.yml#L263) · if `success()`

<a id="ci-24"></a>

## 24 版本性能对照 · [perf-test.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml)

按配置跑当前版本，清理后切换旧版本并重跑相同负载，比较结果。比较命令容许失败。

- `push` · `{"branches": ["main", "release-*"], "paths": ["**/perf-test.yml", "**/perf/**"]}`
- `pull_request` · `{"branches": ["main", "release-*"], "paths": ["**/perf-test.yml", "**/perf/**"]}`
- `schedule` · `[{"cron": "0 20 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}, "current_version_commit": {"type": "string", "description": "Commit hash for current version to test (default: HEAD)", "required": false, "default": ""}, "old_version_commit": {"type": "string", "description": "Commit hash for old version to compare (default: latest release)", "required": false, "default": ""}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `mdtest-perf-test`

- runs-on `ubuntu-24.04-4-cores`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"meta": ["redis", "redis-nocache", "mysql", "tikv"], "cases": ["mdtest_fio"]}}`

1. [Clean up](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L53)
2. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L59) · `actions/checkout@v3`
3. [Configure fast APT mirror](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L64) · `vegardit/fast-apt-mirror.sh@1.4.5`
4. [Install dependencies](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L67)
5. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L73)
6. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L82) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
7. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L88) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Install mdtest & fio](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L100)
9. [Checkout and build current version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L109) · if `${{ inputs.current_version_commit != '' }}`
10. [Build current version (default)](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L120) · if `${{ inputs.current_version_commit == '' }}` · timeout-minutes `10` · `./.github/actions/build`
11. [Run benckmark with current version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L127) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
12. [Cleanup current version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L150) · [common.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/common/common.sh) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
13. [Checkout and build old version from commit](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L173) · if `${{ inputs.old_version_commit != '' }}` · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
14. [Install old JuiceFS version (default)](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L196) · if `${{ inputs.old_version_commit == '' }}` · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
15. [Run benchmark with old version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L215) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
16. [Compare results](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L228)
17. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L232) · if `failure()` · `juicedata/slack-notify-action@main`
18. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/perf-test.yml#L240) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

<a id="ci-25"></a>

## 25 权限模式 · [permission-check.yaml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml)

禁用属性及目录项缓存并启用 non-default-permission，运行 pjdfstest 的 Perl 用例。

- `push` · `{"branches": ["main", "release-**"], "paths-ignore": [".autocorrectrc", ".markdownlint-cli2.jsonc", "package*.json", "docs/**", "**.md", "**.java", "**/pom.xml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths-ignore": [".autocorrectrc", ".markdownlint-cli2.jsonc", "package*.json", "docs/**", "**.md", ".github/**", "**.java", "**/pom.xml"]}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `pjdfstest`

- runs-on `ubuntu-22.04`
- timeout-minutes `30`
- strategy `{"fail-fast": false, "matrix": {"meta": ["sqlite3", "redis", "badger"]}}`

1. [shogo82148/actions-setup-perl@v1](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L54)
2. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L58) · `actions/checkout@v3`
3. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L63)
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L67) · timeout-minutes `10` · `./.github/actions/build`
5. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L73) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
6. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L81) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
7. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L87) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Pjdfstest](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L100) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
9. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L111) · if `always()`
10. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L124) · if `failure()` · `juicedata/slack-notify-action@main`
11. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L131) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["pjdfstest"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L141)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L142)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L144) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L148) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/permission-check.yaml#L155) · if `success()`

<a id="ci-26"></a>

## 26 POSIX 接口 · [pjdfstest.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml)

动态选择后端，格式化并挂载，构建 pjdfstest，使用 prove -rv tests/ 汇总断言。

- `push` · `{"branches": ["main", "release-**"], "paths-ignore": [".autocorrectrc", ".markdownlint-cli2.jsonc", "package*.json", "docs/**", "**.md", ".github/**", "**.java", "**/pom.xml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths-ignore": [".autocorrectrc", ".markdownlint-cli2.jsonc", "package*.json", "docs/**", "**.md", ".github/**", "**.java", "**/pom.xml"]}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-24.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L49)

### `pjdfstest`

- needs `build-matrix`
- runs-on `ubuntu-24.04`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [shogo82148/actions-setup-perl@v1](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L72)
2. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L76) · `actions/checkout@v3`
3. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L81) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
4. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L90)
5. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L99) · `./.github/actions/build`
6. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L104) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
7. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L110) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L118) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L124) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
10. [Pjdfstest](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L133) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
11. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L144) · if `always()`
12. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L157) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
13. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L164) · if `failure()` · `juicedata/slack-notify-action@main`
14. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L172) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["pjdfstest"]`
- if `always()`
- runs-on `ubuntu-24.04`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L182)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L183)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L185) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L189) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pjdfstest.yml#L197) · if `success()`

<a id="ci-27"></a>

## 27 Python SDK · [pysdk.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml)

独立运行流式回归，矩阵任务准备 SDK 与卷（挂载步骤禁用），执行基础、文件读写、SDK 示例与随机测试。

- `push` · `{"branches": ["main", "release**"], "paths": ["**/hypo/fs_op.py", "**/hypo/fs.py", "**/hypo/fs_sdk_test.py", "**/pysdk_test.py", "**/juicefs.py", "sdk/python/juicefs/tests/**", "**/pysdk.yml"]}`
- `pull_request` · `{"branches": ["main", "release**"], "paths": ["**/hypo/fs_op.py", "**/hypo/fs.py", "**/hypo/fs_sdk_test.py", "**/pysdk_test.py", "**/juicefs.py", "sdk/python/juicefs/tests/**", "**/pysdk.yml"]}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}, "seed": {"type": "string", "description": "Seed for random test", "required": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `stream-regressions`

- runs-on `ubuntu-22.04`

1. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L50)
2. [actions/setup-python@v5](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L51)
3. [Run Python stream regressions](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L54)

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L64)

### `pysdk`

- needs `build-matrix`
- runs-on `ubuntu-22.04`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L88) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L93) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Download example database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L102) · **禁用** · timeout-minutes `5` · `dawidd6/action-download-artifact@v9`
4. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L113)
5. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L122) · `./.github/actions/build`
6. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L127) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
7. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L133) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L141) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L147) · **禁用** · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
10. [Build and install SDK](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L155) · timeout-minutes `5`
11. [Run juicefs.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L162) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
12. [Run pysdk_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L169) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh) · [pysdk_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/pysdk/pysdk_test.py)
13. [Run file_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L176) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh) · [file_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/file_test.py)
14. [Run file.py without read](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L183) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh) · [file.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/file.py)
15. [Run file.py without write](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L190) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh) · [file.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/file.py)
16. [Run fs_sdk_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L197) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh) · [fs_sdk_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/fs_sdk_test.py)
17. [Run fs.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L204) · timeout-minutes `60` · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh) · [fs.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/fs.py)
18. [check fsrand.log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L221) · if `always()`
19. [chmod example directory](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L226) · if `always()` · timeout-minutes `5`
20. [Upload example database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L234) · **禁用** · `actions/upload-artifact@v4`
21. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L243) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
22. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L250) · if `failure()` · `juicedata/slack-notify-action@main`
23. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L258) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["pysdk", "stream-regressions"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L268)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L269)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L271) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L275) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/pysdk.yml#L283) · if `success()`

<a id="ci-28"></a>

## 28 随机目录负载 · [random-test.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml)

按目录布局、热点和删除方式运行 random-test runOp，删除目录并检查残留与操作日志。

- `pull_request` · `{"types": ["opened", "synchronize", "reopened", "ready_for_review"], "branches": ["main", "release**"], "paths": ["**/workflows/random-test.yml"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}, "duration": {"type": "string", "description": "duration in seconds", "required": false, "default": "1800"}}}`
- `schedule` · `[{"cron": "0 16 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `random-test`

- if `!github.event.pull_request.draft`
- runs-on `ubuntu-24.04-4-cores`
- strategy `{"fail-fast": false, "matrix": {"meta": ["redis"], "basedir": ["random-test"], "subdir": ["true"], "removeOp": ["rm"], "zipf": [""], "include": [{"basedir": "random-test", "meta": "mysql", "subdir": "false", "removeOp": "rmr", "zipf": "1.02"}, {"basedir": "", "meta": "tikv", "subdir": "false", "removeOp": "noOp", "zipf": "1.04"}, {"basedir": "random-test", "meta": "postgres", "subdir": "false", "removeOp": "rm", "zipf": "1.06"}]}}`

1. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L61)
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L63) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L72)
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L81) · `./.github/actions/build`
5. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L86) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
6. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L92) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
7. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L100) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L106) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L114) · timeout-minutes `125`
10. [Remove test dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L133) · timeout-minutes `60`
11. [Check file-op.log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L150) · if `always() && !github.event.pull_request.draft` · timeout-minutes `5`
12. [Check log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L158) · if `always()`
13. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L167) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
14. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L174) · if `failure() && github.event.inputs.debug == 'true'` · timeout-minutes `30` · `owenthereal/action-upterm@v1`

### `success-all-test`

- needs `["random-test"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L187)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L188)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L190) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L194) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/random-test.yml#L202) · if `success()`

<a id="ci-29"></a>

## 29 发布渠道核对 · [release-distribution-check.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml)

确定目标版本，检查分发元数据及超期不一致，分任务验证安装器、Homebrew、PPA、Scoop、Docker 和 Maven Central。

- `release` · `{"types": ["published"]}`
- `schedule` · `[{"cron": "17 */6 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"target_tag": {"description": "Stable release tag to check, for example v1.3.3. Leave empty for GitHub latest release.", "required": false, "type": "string"}}}`

### `latest-release`

- if `${{ github.event_name != 'release' || (github.event.release.draft == false && github.event.release.prerelease == false) }}`
- runs-on `ubuntu-latest`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L28)
2. [Test release distribution checker](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L33) · [check_release_distributions_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_release_distributions_test.py)
3. [Resolve target release](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L36) · [check_release_distributions.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_release_distributions.py)

### `metadata`

- needs `latest-release`
- runs-on `ubuntu-latest`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L60)
2. [Check distribution metadata](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L65) · continue-on-error `true` · [check_release_distributions.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_release_distributions.py)
3. [Fail on overdue metadata mismatch](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L83) · if `${{ steps.check.outcome == 'failure' }}`

### `cdn-installer`

- needs `["latest-release", "metadata"]`
- if `${{ always() && needs.metadata.outputs.target_version != '' && needs.metadata.outputs.check_mode != 'target' }}`
- runs-on `ubuntu-latest`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L95)
2. [Install from the official CDN](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L99)
3. [Verify installed CDN version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L122) · [check_release_distributions.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_release_distributions.py)

### `homebrew`

- needs `["latest-release", "metadata"]`
- if `${{ always() && needs.metadata.outputs.target_version != '' && needs.metadata.outputs.check_mode != 'target' }}`
- runs-on `macos-latest`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L140)
2. [Install with Homebrew](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L144)
3. [Verify Homebrew version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L158) · [check_release_distributions.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_release_distributions.py)

### `ubuntu-ppa`

- needs `["latest-release", "metadata"]`
- if `${{ always() && needs.metadata.outputs.target_version != '' && needs.metadata.outputs.check_mode != 'target' }}`
- runs-on `ubuntu-latest`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L176)
2. [Install from the x86 PPA](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L180)
3. [Verify PPA version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L196) · [check_release_distributions.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_release_distributions.py)

### `scoop`

- needs `["latest-release", "metadata"]`
- if `${{ always() && needs.metadata.outputs.target_version != '' && needs.metadata.outputs.check_mode != 'target' }}`
- runs-on `windows-latest`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L214)
2. [Install with Scoop](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L218)
3. [Verify Scoop version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L239) · [check_release_distributions.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_release_distributions.py)

### `docker`

- needs `["latest-release", "metadata"]`
- if `${{ always() && needs.metadata.outputs.target_version != '' && needs.metadata.outputs.check_mode != 'target' }}`
- runs-on `ubuntu-latest`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L258)
2. [Run the versioned and latest community images](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L262)
3. [Verify Docker image versions](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L285) · [check_release_distributions.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_release_distributions.py)

### `maven-central`

- needs `["latest-release", "metadata"]`
- if `${{ always() && needs.metadata.outputs.target_version != '' && needs.metadata.outputs.check_mode != 'target' }}`
- runs-on `ubuntu-latest`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L314)
2. [actions/setup-java@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L318)
3. [Resolve the Java SDK from Maven Central](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L322)
4. [Verify Maven Central version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release-distribution-check.yml#L339) · [check_release_distributions.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/check_release_distributions.py)

<a id="ci-30"></a>

## 30 制品发布 · [release.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml)

匹配发布标签后准备 Go 和 Java，运行 GoReleaser 并上传和发布 SDK。此流程会产生外部发布动作。

- `push` · `{"tags": ["v*"]}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `releaser`

- runs-on `ubuntu-22.04`

1. [Clean up](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L16)
2. [Set up Go](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L22) · `actions/setup-go@v3`
3. [Set up Java](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L27) · `actions/setup-java@v3`
4. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L38) · `actions/checkout@v3`
5. [setup release environment](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L43)
6. [goreleaser release](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L47)
7. [Cache local Maven repository](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L50) · `actions/cache@v3`
8. [Chown go module cache](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L59)
9. [Build SDK](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L62)
10. [Upload SDK](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L71) · `softprops/action-gh-release@v1`
11. [Publish package](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L79)
12. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/release.yml#L86) · if `failure()` · timeout-minutes `60` · `lhotari/action-upterm@v1`

<a id="ci-31"></a>

## 31 递归删除 · [rmfiles.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml)

生成测试树，分别执行单次删除和三个并发 rmr，最终确认目标目录消失。并发单次返回码被容忍。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**/rmfiles.yml", ".github/actions/build/action.yml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/rmfiles.yml", ".github/actions/build/action.yml"]}`
- `schedule` · `[{"cron": "0 20 * * *"}]`
- `workflow_dispatch`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `rmr-test`

- runs-on `ubuntu-22.04`
- timeout-minutes `30`
- strategy `{"fail-fast": false, "matrix": {"meta": ["sqlite3", "redis", "mysql", "postgres", "tikv", "fdb", "badger", "etcd"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L37) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L42) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L51)
4. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L60) · timeout-minutes `10` · `./.github/actions/build`
5. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L66) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
6. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L72) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
7. [Rmr](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L78) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Clear](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L98) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Rmr Parallel](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L116) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
10. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L144) · if `always()`
11. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L151) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
12. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L158) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["rmr-test"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L168)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L169)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L171) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L175) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/rmfiles.yml#L183) · if `success()`

<a id="ci-32"></a>

## 32 Java SDK · [sdktest.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml)

准备 Java、Redis、挂载及 Kerberos，编译 libjfs，分组运行 Maven、Flink、Ranger、Kerberos 测试并打包。

- `push` · `{"branches": ["main", "release-*"], "paths-ignore": [".autocorrectrc", ".markdownlint-cli2.jsonc", "package*.json", "docs/**", "**.md"]}`
- `pull_request` · `{"branches": ["main", "release-*"], "paths-ignore": [".autocorrectrc", ".markdownlint-cli2.jsonc", "package*.json", "docs/**", "**.md", ".github/**"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- `schedule` · `[{"cron": "0 17 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `sdktest`

- runs-on `ubuntu-22.04`
- timeout-minutes `50`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml#L45) · `actions/checkout@v3`
2. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml#L50) · timeout-minutes `10` · `./.github/actions/build`
3. [Set up Java](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml#L54) · `actions/setup-java@v3`
4. [Run Redis](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml#L60)
5. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml#L65)
6. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml#L69)
7. [Sdk Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml#L84)
8. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml#L104) · if `failure()` · `juicedata/slack-notify-action@main`
9. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sdktest.yml#L112) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

<a id="ci-33"></a>

## 33 安全回归 · [security.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml)

分别执行 govulncheck、gosec、回归测试和模糊测试，按条件保存报告和失败输入。

- `push` · `{"branches": ["main", "release-**", "ci/**"], "paths": ["**.go", "go.mod", "go.sum", "**/testdata/fuzz/**", ".github/workflows/security.yml", ".github/scripts/security/**"]}`
- `pull_request` · `{"types": ["opened", "synchronize", "reopened", "ready_for_review"], "branches": ["main", "release-**"], "paths": ["**.go", "go.mod", "go.sum", "**/testdata/fuzz/**", ".github/workflows/security.yml", ".github/scripts/security/**"]}`
- `schedule` · `[{"cron": "0 18 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"fuzztime": {"description": "Fuzzing time per target", "required": false, "default": "15m"}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `govulncheck`

- if `github.event_name == 'schedule'`
- runs-on `ubuntu-24.04-4-cores`
- timeout-minutes `30`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L65)
2. [actions/setup-go@v5](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L66)
3. [govulncheck](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L70) · [check_baseline.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/security/check_baseline.py)
4. [actions/upload-artifact@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L75) · if `always()`
5. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L80) · if `failure() && (github.event_name == 'schedule' || (github.event_name == 'push' && !startsWith(github.ref_name, 'ci/')))` · `juicedata/slack-notify-action@main`

### `gosec`

- if `!github.event.pull_request.draft`
- runs-on `ubuntu-24.04`
- timeout-minutes `30`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L93)
2. [actions/setup-go@v5](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L94)
3. [Test baseline checker](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L98)
4. [gosec](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L100) · [check_baseline.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/security/check_baseline.py)
5. [actions/upload-artifact@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L105) · if `always()`
6. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L110) · if `failure() && (github.event_name == 'schedule' || (github.event_name == 'push' && !startsWith(github.ref_name, 'ci/')))` · `juicedata/slack-notify-action@main`

### `regression`

- if `!github.event.pull_request.draft`
- runs-on `ubuntu-24.04`
- timeout-minutes `30`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L126)
2. [actions/setup-go@v5](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L129)
3. [List security tests and fuzz targets](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L133)
4. [Run security regression tests](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L177)
5. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L184) · if `failure() && (github.event_name == 'schedule' || (github.event_name == 'push' && !startsWith(github.ref_name, 'ci/')))` · `juicedata/slack-notify-action@main`

### `fuzz`

- needs `regression`
- if `(github.event_name == 'pull_request' || github.event_name == 'schedule' || github.event_name == 'workflow_dispatch') && needs.regression.outputs.targets != '[]'`
- runs-on `ubuntu-24.04`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"include": "${{ fromJSON(needs.regression.outputs.targets) }}"}}`

1. [actions/checkout@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L203)
2. [actions/setup-go@v5](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L204)
3. [Restore fuzz corpus](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L208) · `actions/cache@v4`
4. [Fuzz](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L214)
5. [Upload failing input](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L218) · if `failure()` · `actions/upload-artifact@v4`
6. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/security.yml#L224) · if `failure() && (github.event_name == 'schedule' || (github.event_name == 'push' && !startsWith(github.ref_name, 'ci/')))` · `juicedata/slack-notify-action@main`

<a id="ci-34"></a>

## 34 数据同步 · [sync.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml)

按普通、加密、随机文件树、MinIO、集群、排除规则六类分派脚本，按条件收集检查点日志。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**.go", "Makefile", "**/sync.yml", ".github/scripts/sync/**", ".github/scripts/hypo/sync.py", ".github/scripts/hypo/sync_test.py", ".github/actions/upload-coverage/action.yml", ".github/actions/mount-coverage-dir/action.yml", ".github/actions/upload-total-coverage/action.yml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**.go", "Makefile", "**/sync.yml", ".github/scripts/sync/**", ".github/scripts/hypo/sync.py", ".github/scripts/hypo/sync_test.py", ".github/actions/upload-coverage/action.yml", ".github/actions/mount-coverage-dir/action.yml", ".github/actions/upload-total-coverage/action.yml"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}, "seed": {"type": "string", "description": "Seed for random test", "required": false}}}`
- `schedule` · `[{"cron": "0 17 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `sync`

- runs-on `ubuntu-24.04-4-cores`
- strategy `{"fail-fast": false, "matrix": {"type": ["sync", "sync_encrypt", "sync_fsrand", "sync_minio", "sync_cluster", "sync_exclude"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L59) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L64) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L73) · `./.github/actions/build`
4. [Clean up](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L76)
5. [Test Sync](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L82) · timeout-minutes `30` · [sync.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/sync/sync.sh) · [sync_fsrand.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/sync/sync_fsrand.sh) · [sync_minio.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/sync/sync_minio.sh) · [sync_cluster.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/sync/sync_cluster.sh) · [sync_test.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/sync_test.py) · [sync.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/hypo/sync.py)
6. [Upload MinIO checkpoint logs](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L115) · if `failure() && matrix.type == 'sync_minio'` · `actions/upload-artifact@v4`
7. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L123) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
8. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L130) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["sync"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L141)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L142)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L144) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L148) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
5. [upload total coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L157) · continue-on-error `true` · timeout-minutes `30` · `./.github/actions/upload-total-coverage`
6. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L164) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
7. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/sync.yml#L172) · if `success()`

<a id="ci-35"></a>

## 35 随机单测 · [unit-random-tests.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml)

将随机种子、检查次数、步数及后端地址传给 make unit-random-test，失败时打印复现信息。

- `push` · `{"branches": ["main", "release-*"], "paths": ["pkg/meta/random_test.go", "**/unit-random-tests.yml"]}`
- `pull_request` · `{"branches": ["main", "release-*"], "paths": ["pkg/meta/random_test.go", "**/unit-random-tests.yml"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- `schedule` · `[{"cron": "0 17 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `unit-random-tests`

- runs-on `ubuntu-22.04`
- timeout-minutes `120`
- strategy `{"fail-fast": false, "matrix": {"meta": ["redis", "sqlite3", "tikv"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L41) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L46) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L55) · timeout-minutes `10` · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L59) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
5. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L65) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
6. [Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L73) · timeout-minutes `60` · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
7. [print failfile content](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L84) · if `failure()` · continue-on-error `true`
8. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L91) · if `always()` · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
9. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L99) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["unit-random-tests"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L109)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L110)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L112) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L117) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
5. [upload total coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L126) · continue-on-error `true` · timeout-minutes `30` · `./.github/actions/upload-total-coverage`
6. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L133) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
7. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unit-random-tests.yml#L141) · if `success()`

<a id="ci-36"></a>

## 36 Go 单元测试 · [unittests.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml)

按六个 Make 目标拆分，准备对应数据库及所需外部服务，再执行目标并采集覆盖率。

- `push` · `{"branches": ["main", "release-*"], "paths-ignore": [".autocorrectrc", ".markdownlint-cli2.jsonc", "package*.json", "docs/**", "**.md", "**.java", "**/pom.xml"]}`
- `pull_request` · `{"branches": ["main", "release-*"], "paths": ["**", "!.autocorrectrc", "!.markdownlint-cli2.jsonc", "!package*.json", "!docs/**", "!**.md", "!.github/**", ".github/actions/build/action.yml", ".github/workflows/unittests.yml", "!**.java", "!**/pom.xml"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- `schedule` · `[{"cron": "0 17 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `unittests`

- runs-on `ubuntu-22.04`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"test": ["test.meta.core", "test.meta.non-core", "test.pkg", "test.cmd", "test.fdb", "test.sdk.go"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L77) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L82) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L91) · timeout-minutes `10` · `./.github/actions/build`
4. [Install Packages](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L95) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
5. [Set up nfs-server](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L99) · if `matrix.test == 'test.pkg'`
6. [Install redis-cluster](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L109) · if `matrix.test == 'test.meta.non-core'` · `vishnudxb/redis-cluster@1.0.5`
7. [Cache Hadoop](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L120) · if `matrix.test == 'test.pkg'` · `actions/cache@v5`
8. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L127) · if `matrix.test == 'test.meta.core' || matrix.test == 'test.pkg'` · `./.github/actions/cache-tiup`
9. [Prepare Database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L133) · [prepare_db.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/prepare_db.sh)
10. [Clean up](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L137)
11. [Unit Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L143) · timeout-minutes `30`
12. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L149) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
13. [Code Coverage](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L156) · `codecov/codecov-action@v3`
14. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L161) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `120` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["unittests"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L172)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L173)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L175) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L179) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/unittests.yml#L187) · if `success()`

<a id="ci-37"></a>

## 37 Vdbench 长负载 · [vdbench.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml)

选择元数据与存储组合，执行 Vdbench，上传结果，检查 RuntimeException、成功结束标志和客户端日志。

- `push` · `{"branches": ["main", "release-*"], "paths": ["**/vdbench.yml"]}`
- `pull_request` · `{"branches": ["main", "release-*"], "paths": ["**/vdbench.yml"]}`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- `schedule` · `[{"cron": "0 17 * * *"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `vdbench`

- runs-on `ubuntu-22.04`
- timeout-minutes `60`
- strategy `{"fail-fast": false, "matrix": {"meta": ["redis", "mysql", "fdb", "tikv"], "storage": ["cifs"]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L42) · `actions/checkout@v3`
2. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L47) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
3. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L56)
4. [Remove unused software](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L65) · timeout-minutes `10`
5. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L76) · timeout-minutes `10` · `./.github/actions/build`
6. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L82) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
7. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L88) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Install tools](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L96) · [download_mc.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/download_mc.sh)
9. [vdbench-long-run](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L104) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
10. [actions/upload-artifact@v4](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L148) · if `always()`
11. [check vdbench log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L154) · if `always()`
12. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L163) · if `always()`
13. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L169) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
14. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L176) · if `failure()` · `juicedata/slack-notify-action@main`
15. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/vdbench.yml#L184) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

<a id="ci-38"></a>

## 38 代码与构建验证 · [verify.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml)

并行运行 lint 和 Go 版本矩阵，检查模块、Linux、精简版、Windows、动态库及可选存储构建。

- `push` · `{"branches": ["main", "release-**"], "paths-ignore": [".autocorrectrc", ".markdownlint-cli2.jsonc", "package*.json", "docs/**", "**.md", ".github/**", "!.github/workflows/verify.yml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths-ignore": [".autocorrectrc", ".markdownlint-cli2.jsonc", "package*.json", "docs/**", "**.md", ".github/**", "!.github/workflows/verify.yml"]}`
- `workflow_dispatch`
- `schedule` · `[{"cron": "0 17 * * 0"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `lint`

- runs-on `ubuntu-22.04`

1. [actions/setup-go@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L40)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L44)
3. [golangci-lint](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L45) · `golangci/golangci-lint-action@v7`
4. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L50) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `build`

- runs-on `ubuntu-22.04`
- strategy `{"fail-fast": false, "matrix": {"version": ["1.25", "1.26"]}}`

1. [Check out code](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L62) · `actions/checkout@v3`
2. [Configure fast APT mirror](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L65) · `vegardit/fast-apt-mirror.sh@1.4.5`
3. [Set up Go](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L68) · `actions/setup-go@v3`
4. [Install dependencies](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L75) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
5. [Go mod tidy](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L79)
6. [Build linux target](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L83) · timeout-minutes `10`
7. [build lite](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L89) · timeout-minutes `10`
8. [vet nosftp](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L95) · timeout-minutes `10`
9. [build windows](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L99) · timeout-minutes `10`
10. [build libjfs.dll](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L103) · timeout-minutes `10`
11. [build ceph](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L107) · timeout-minutes `10` · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
12. [build fdb](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L114) · timeout-minutes `10`
13. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/verify.yml#L122) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

<a id="ci-39"></a>

## 39 版本兼容 · [version_compatible_hypo.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml)

选择旧客户端、元数据和存储，准备二进制与工具，运行 testVersionCompatible.py 并保存命令及日志，注意超时分支。

- `push` · `{"branches": ["main"], "paths": ["**/testVersionCompatible.py", "**/version_compatible_hypo.yml"]}`
- `pull_request` · `{"branches": ["main"], "paths": ["**/testVersionCompatible.py", "**/version_compatible_hypo.yml"]}`
- `schedule` · `[{"cron": "0 19 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `vc-hypo`

- runs-on `ubuntu-22.04`
- timeout-minutes `120`
- continue-on-error `false`
- strategy `{"fail-fast": false, "matrix": {"old_juicefs_version": ["main", "release-1.0"], "meta": ["redis", "mysql", "tikv"], "storage": ["minio"], "include": [{"old_juicefs_version": "main", "meta": "fdb", "storage": "minio"}, {"old_juicefs_version": "release-1.0", "meta": "postgres", "storage": "minio"}]}}`

1. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L51) · `actions/checkout@v3`
2. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L56)
3. [Build new version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L65) · timeout-minutes `10` · `./.github/actions/build`
4. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L71) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
5. [Checkout old version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L77) · `actions/checkout@v3`
6. [Make old build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L83) · timeout-minutes `10`
7. [Prepare meta database](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L99) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Install tools](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L107) · [download_mc.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/download_mc.sh) · [apt_install.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/apt_install.sh)
9. [Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L117) · timeout-minutes `90` · [testVersionCompatible.py](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/testVersionCompatible.py)
10. [Display result log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L132) · if `always()`
11. [Upload command log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L139) · if `always()` · `actions/upload-artifact@v4`
12. [Display log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L146) · if `always()`
13. [Display command](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L155) · if `always()`
14. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L163) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["vc-hypo"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L174)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L175)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L177) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L181) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/version_compatible_hypo.yml#L189) · if `success()`

<a id="ci-40"></a>

## 40 Windows 挂载 · [wintest.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml)

准备 WinFsp 及编译环境，运行单元测试、格式化和挂载，再跑 WinFsp、winfstest、FSX 和子命令。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**/wintest.yml", "pkg/winfsp/*.go", "**/*_windows.go"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**/wintest.yml", "pkg/winfsp/*.go", "**/*_windows.go"]}`
- `workflow_dispatch` · `{"inputs": {"debug_enabled": {"type": "boolean", "description": "Run the build with tmate debugging enabled (https://github.com/marketplace/actions/debugging-with-tmate)", "required": false, "default": false}}}`
- `schedule` · `[{"cron": "0 17 * * 0"}]`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `wintest`

- runs-on `windows-2022`

1. [Set up Go](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L40) · `actions/setup-go@v3`
2. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L45) · `actions/checkout@v3`
3. [Setup MSBuild.exe](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L50) · **禁用** · `microsoft/setup-msbuild@v1.0.3`
4. [Change Winsdk Version](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L54) · **禁用** · `GuillaumeFalourd/setup-windows10-sdk-action@v1`
5. [Download WinFsp](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L60)
6. [Install WinFsp](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L68)
7. [Set up Include Headers](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L75)
8. [Install Scoop](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L85)
9. [Download winsw](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L107)
10. [Start Redis](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L112)
11. [Download MinGW](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L134)
12. [Build Juicefs](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L141)
13. [Run winfsp unit tests](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L147)
14. [Install Python2](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L154)
15. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L158)
16. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L162)
17. [Run Winfsp Tests](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L167)
18. [Run winfstest](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L174)
19. [Run FSX Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L184)
20. [Run basic subcommand tests](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L191)
21. [Setup tmate session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/wintest.yml#L203) · if `${{ failure() && github.event_name == 'workflow_dispatch' && inputs.debug_enabled }}` · `mxschmitt/action-tmate@v3`

<a id="ci-41"></a>

## 41 扩展属性 · [xattr.yml](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml)

选择后端并挂载，检出与已安装 pyxattr 匹配的测试版本，指定 TEST_DIR 跑 pytest。TiKV 和 Badger 分支排除空值测试。

- `push` · `{"branches": ["main", "release-**"], "paths": ["**.go", "**.c", "**/xattr.yml"]}`
- `pull_request` · `{"branches": ["main", "release-**"], "paths": ["**.go", "**.c", "**/xattr.yml"]}`
- `schedule` · `[{"cron": "0 17 * * *"}]`
- `workflow_dispatch` · `{"inputs": {"debug": {"type": "boolean", "description": "Run the build with tmate debugging enabled", "required": false, "default": false}}}`
- 并发控制 `{"group": "${{ github.workflow }}-pr-${{ github.event.pull_request.number || github.run_id }}", "cancel-in-progress": "${{ github.event_name == 'pull_request' }}"}`

### `build-matrix`

- runs-on `ubuntu-22.04`

1. [set-matrix](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L38)

### `xattr`

- needs `build-matrix`
- runs-on `ubuntu-22.04`
- strategy `{"fail-fast": false, "matrix": {"meta": "${{ fromJson(needs.build-matrix.outputs.meta_matrix) }}"}}`

1. [shogo82148/actions-setup-perl@v1](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L60)
2. [Checkout](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L64) · `actions/checkout@v3`
3. [mount coverage dir](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L69) · timeout-minutes `5` · `./.github/actions/mount-coverage-dir`
4. [Set Variable](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L78)
5. [Build](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L87) · `./.github/actions/build`
6. [Cache TiUP](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L92) · if `matrix.meta == 'tikv' || matrix.meta == 'tidb'` · `./.github/actions/cache-tiup`
7. [Prepare meta db](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L98) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
8. [Juicefs Format](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L106) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
9. [Juicefs Mount](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L112) · [start_meta_engine.sh](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/scripts/start_meta_engine.sh)
10. [Test](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L121)
11. [log](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L135) · if `always()`
12. [upload coverage report](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L143) · continue-on-error `true` · timeout-minutes `5` · `./.github/actions/upload-coverage`
13. [Setup upterm session](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L150) · if `failure() && (github.event.inputs.debug == 'true' || github.run_attempt != 1)` · timeout-minutes `60` · `lhotari/action-upterm@v1`

### `success-all-test`

- needs `["xattr"]`
- if `always()`
- runs-on `ubuntu-latest`

1. [technote-space/workflow-conclusion-action@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L160)
2. [actions/checkout@v3](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L161)
3. [Check Failure](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L163) · if `env.WORKFLOW_CONCLUSION == 'failure'`
4. [Send Slack Notification](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L167) · if `failure() && github.event_name != 'workflow_dispatch'` · `juicedata/slack-notify-action@main`
5. [Success](https://github.com/juicedata/juicefs/blob/4d73f9c3df40d4950fabff27e201156915e4ebf3/.github/workflows/xattr.yml#L175) · if `success()`
