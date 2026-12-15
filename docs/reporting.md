# DingoFS 测试报告与失败定位

开发自测先打开本次的 `report.html`。集成回归从结果根目录的 `index.html` 查最近整套执行和失败变化，再进入单次报告。CI 保留 Runner 原始退出码和每个 RunID 的整个目录。生成首页和发送日报的结果应在独立步骤记录。

## 交互报告中心

直接双击 `output/index.html` 可以离线查看已索引的历史。打开本次运行的 `report.html` 可以查看当前任务。单次报告用“完整证据”进入配置快照、版本、检查项和日志。查看历史首页时，右上角可以切换全量复核和原始执行，“历史明细”保留归档、日报、基线对比和长期保留筛选。

### 从浏览器访问

在项目根目录完成[构建](#生成历史首页)后启动只读服务。

```bash
./bin/dingofs-test-runner-report --history output --serve 127.0.0.1:8890
```

打开[报告中心](http://127.0.0.1:8890/)。启动时扫描结果目录，之后每 30 秒检查报告、清单和 UTC 日期变化，有变动时在后台更新内存索引。刷新网页查看更新。服务以前台进程运行，按 Ctrl+C 停止。生成磁盘版首页需要另行执行 `--history output`。

`--serve` 只接受回环地址。浏览器与工作机不在同一台机器时，可在本机建立 SSH 隧道，将 `USER@HOST` 替换为工作机账号和地址。

```bash
ssh -N -L 8890:127.0.0.1:8890 USER@HOST
```

服务按已收录的 RunID 提供报告和指定类型的附件，不列目录。历史单次 HTML 从对应的 JSON 重新渲染，原文件保持不变。服务不提供归档目录、环境锁、`state.json` 或任意文件下载。报告含主机、参数、操作路径和日志，需要团队访问时可在本机前置有认证的 HTTPS 反向代理，转发到上述地址，并将上游 Host 设为 `127.0.0.1:8890`。避免直接公开整个结果目录。离线首页同样包含任务级信息，应与报告原件同等保管。

### 内网临时预览

浏览器能通过可信内网或 VPN 直接访问工作机时，可在工作机上运行以下命令。将示例 IP 换成工作机实际的内网地址。

```bash
./bin/dingofs-test-runner-report --history output --preview 10.220.32.16:8890
```

复制终端输出的完整链接到浏览器，保留 `/view/<随机凭证>/` 和末尾的斜杠。查看故障套件时，在完整链接末尾加上 `#suites/fault`。只打开 IP 和端口会收到 404。浏览器和 SSH 可以使用不同的内网出口。

预览服务只接受内网或本机来源，使用明文 HTTP。能连到服务并持有链接的人可以读取报告及允许查看的附件。请勿转发链接或将它写入工单、日志和代码。按 Ctrl+C 停止预览，重启时会生成新链接，旧链接随即失效。需要加密传输时使用上面的 SSH 隧道。

### 使用套件树和任务链接

1. 选择一份全量复核或原始执行。在[测试套件](http://127.0.0.1:8890/#suites)左侧展开套件并选择环境组合。`#suites/fault` 指向当前默认范围内的故障套件。
2. 中间列表支持按状态、环境、用例 ID、步骤和错误搜索。右侧查看复核轨迹、预期与实际值、缓存证据、会话、执行步骤及原始附件。点击“复制链接”保留所选范围和任务。远程打开时需能访问同一个服务地址。
3. “覆盖矩阵”按环境组合和套件交叉显示通过数与已列任务数。横线表示没有记录，不推断为通过或必测缺口。多个来源共享同一个任务时，总数按任务统计，各单元格按实际来源配对。排除和必测缺口单列。
4. “失败分析”区分断言失败、受阻、超时、执行错误和证据不足。缓存路径取自实测数据。客户端生命周期按来源报告的完整批次统计，执行时间轴显示首个至最后一个计时步骤的跨度。缺少采样时不补造数据。
5. “执行记录”保留每个有效 RunID。“历史趋势”按照下方[统计口径](#如何解释趋势)比较整套运行。单个任务的历史列表仅用于定位，版本和配置仍需核对。

### 全量回归和多轮复核

- [v3 全量回归](full-regression.md)的 `report.json` 保留控制器判定、最近尝试、清理异常和退出码。索引通过执行 ID、批次、用例、组和环境组合匹配子报告。即使补测成功也保持控制器保留的失败。节点返回的 `regression-<32 位十六进制 ID>.json` 可作为来源报告。留在远端的日志需在原节点核对。
- 已有多轮复核目录同时包含 `tasks.csv` 和 `case-summary.csv` 时，按前者的 `source / id / profile` 唯一组合显示最终判定。使用 `run_id`、用例和环境组合关联执行证据。仅预检受阻的任务可没有子报告。关联不唯一或清单格式损坏时，首页提示异常，保留各次原始执行。
- 两类汇总都独立于原始执行的历史计数。全量复核中的生命周期统计只包含复核任务实际关联的来源报告，不能直接代替全部尝试的资源回收统计。页面中的任务通过占比不代表整套验收通过。

## 识别一次执行

例如 `20261214-093015_cluster40_smoke_a0b4c523` 表示北京时间 12 月 14 日 09:30:15 在 cluster40 开始的 smoke 运行，短 ID 为 `a0b4c523`。启动时间来自运行记录，完整 RunID 仍用于资源标识、运行目录和复测校验。

| 使用场景 | 建议用法 |
|---|---|
| 阅读报告和检索归档 | 使用自动生成的 `run_name` 或短 ID。前 8 位与同一输出目录的其他 ID 冲突时自动延长 |
| 给专项验证命名 | 在原命令增加 `--run-name issue-1234`，只替换名称中的任务部分。允许中英文字母、数字、点、下划线和连字符，以字母或数字开头，最长 64 个字符且不超过 96 字节 |
| 标注 CI 作业 | 通过 `--task-id build-208` 记录外部任务号。它仍用于环境锁提示，可与执行名称同时使用 |
| 运行多环境清单 | 每一批有独立 RunID，默认任务名使用清单名和批次号，如 `16-tikv-regression-b01`。各批的 `execution_id` 相同，首页可筛出同次执行。保存标准输出 JSON 以核对 `selected_batches` 和实际执行批次 |
| 关联普通运行 | 单环境执行的 `execution_id` 直接复用 RunID。一个运行内的客户端会话和用例仍由 SessionID、InstanceID 区分 |

分类优先使用 `--run-type`，可选 `dev`、`smoke`、`integration` 和 `fault`。Suite 或单环境清单可显式配置 `run.type`。未指定分类时，单挂载归入 dev，标准同名 Suite 采用自己的类型，其他任务默认归入 integration。类型和标签不授予故障、重挂或文件系统控制权限。通过 CLI 调整分类、名称与保留标记不改变复测摘要，直接编辑配置文件会改变源文件摘要。

### 版本验收与长期保留

版本验收可在日常集成回归命令后追加 `--run-type integration --run-name release-5.0-acceptance --keep-report`。名称用于检索，`--keep-report` 让自动归档跳过本次结果。每种测试都能长期保留。首页可组合使用“集成”和“长期保留”筛选。

也可在 Suite 或单环境 Run 清单的 `run` 下添加 `keep_report: true`。任一选中 Suite 要求保留时，合并报告整体保留。复测继承父运行的保留标记。多环境清单使用命令行标记时，每批都保留。新运行的 `manifest.json`、`report.json` 和 `summary.json` 均记录启用的标记。

旧版 `acceptance`、`custom` 报告在索引中归入集成并保持长期保留。新命令或配置中的旧类型需改为四种有效类型之一。需要延续旧保留策略时，同时启用保留标记。

### 查找和复测

在原有回归命令上增加命名选项即可。下面以集成冒烟的离线核对为例。实际执行时使用原有环境锁与资源授权流程。

```bash
runner=./bin/dingofs-test-runner
render=./bin/dingofs-test-runner-report
"$runner" plan --dry-run --environment configs/environments/40-dingostore.yaml \
  --run-file configs/runs/smoke.yaml --run-name issue-1234
"$render" --history output
"$render" --history output --lookup issue-1234
```

`--lookup` 只读查询，输出单个 `report.json` 路径。可使用完整运行名称、唯一标签、完整 RunID，或至少 8 位十六进制前缀。找到多个运行时会拒绝选择。查询直接扫描实际报告，即使首页还未刷新也可用。

假设本次短 ID 为 `a0b4c523`，先按相同的环境与原选择核对复测计划。

```bash
"$runner" plan --dry-run --environment configs/environments/40-dingostore.yaml \
  --run-file configs/runs/smoke.yaml --failed-from a0b4c523 --history-root output
```

`--failed-from` 仍接受原始报告路径。省略 `--history-root` 时默认在该运行配置的输出根目录搜索。连续复测默认继承原标签和类型，追加 `-retry1`、`-retry2` 等，按父子关系计算复测深度。对同一父运行分别发起的复测可通过不同短 ID 区分。使用 `parent_run` 查直接上一次，`root_run` 查首次运行。原始判定保持不变。多环境清单按对应批次的 Suite 和环境单独复测。

### 执行目录

- 默认创建 `output/runs/<完整 RunID>/` 后写入 `manifest.json`。其中记录名称、执行关联、环境、类型、开始和结束时间、耗时、结果、版本及快照文件清单。结束前状态为 `UNFINISHED`，进程异常退出时需结合环境锁及日志核查。仅执行 `plan`、`validate` 或在创建目录前校验失败不会产生运行归档。
- CLI 的 `command.txt` 保存经处理的调用参数。命令行参数和标签不要放入凭据。请勿把历史命令当作自动重放脚本。
- `configs/` 保存实际读取的运行清单、外部环境、Suite、Profile、报告上下文和生效配置。内联环境随 Suite 保存。单挂载直接运行时没有 Suite 或环境 YAML。用例快照来自当前 Runner 的编译结果，保存在 `configs/cases/`。原始文件和脱敏归档有独立 SHA256，注释、密码、连接凭据、任意覆盖值和适配器命令会被过滤。归档用于核对和排障，复测仍需原配置、原程序及有效凭据。
- 默认布局在运行写入首份报告后就会创建 `output/by-name/<类型>/<北京时间日期>/<执行名称>` 相对符号链接。`--history output` 可补建缺失链接。无需复制日志。首页按北京时间筛选开始日期，趋势和日报仍按 UTC 完成日期计算。

旧验收数据迁移时保留原报告。补充的 `manifest.json` 记录旧路径和原报告 SHA-256。首页仅在摘要和环境锁持有者的 RunID 均吻合时采用补充名称。迁移记录按环境锁开始时间索引，缺失的结束时间保持为空。

### 历史归档与恢复

首页的“历史归档”按批次链接到已移出的记录，可通过原路径、套件名或 RunID 找到报告。`--lookup` 和首页趋势只搜索当前记录。执行 `python3 tools/archive_reports.py` 可预览待归档内容。[查看保留策略、验收核对与日志恢复方法](report-archiving.md)


## 生成历史首页

默认将 `--history` 指向 `output`。首页、名称索引、日报与 `runs/` 同级。单挂载的 `--output DIR` 或配置的 `run.output` 可以覆盖默认存放位置，运行直接写入 `DIR/<RunID>/`。自定义目录单独汇总时可将 `results` 设为 `DIR`。

```bash
go build -buildvcs=false -o ./bin/dingofs-test-runner ./cmd/dingofs-test-runner
go build -buildvcs=false -o ./bin/dingofs-test-runner-report ./cmd/dingofs-test-runner-report
results="$PWD/output"
render=./bin/dingofs-test-runner-report
"$render" --history "$results"
```

在每次 CI 归档完成后，对同一结果根目录串行执行一次 `--history`。命令递归读取 `report.json`，跳过隐藏目录和符号链接。相同 RunID 的相同副本只算一次，内容冲突时排除该 ID 并在首页告警。首次生成时如果发现同名文件且没有本工具的历史标记，命令会退出。后续生成会更新下面五个文件。原有运行目录保持不变。

| 文件 | 使用方式 |
|---|---|
| `index.html` | 离线筛选最近整套运行、验证失败或新增失败。可搜索异常用例、步骤、检查项、分支和 RunID。历史记录依次链接到已有 HTML、Markdown 或 JSON |
| `history.json` | 读取归档分布、时间窗口、比较基线、按任务统计的失败频次和告警 |
| `daily/daily.md` | 内部日报，含当日各整套运行的环境、Suite、版本和 RunID |
| `daily/daily.eml`、`daily/wecom.json` | 邮件草稿和企业微信文本载荷，仅含汇总数字和日期 |

### 如何解释趋势

- **当前记录**包含仍在活动目录内的局部自测、复测和历史记录。缺少完成时间时显示时间未知，不采用文件修改时间推测。移入 `.archive` 的运行仍可从归档页读取，不参与当前统计。
- **最近 7 天和 30 天**按 UTC 自然日统计，包含当天。只计入有完成时间、环境锁 ID、选择摘要，且无复测来源的 `suite` 和 `run-file` 整套执行。多环境清单按实际生成的每个 RunID 分别统计。整套运行发生错误、阻塞、取消或覆盖不完整时归入其他未通过。
- **新增、持续和恢复**只比较同分支、环境、套件、范围、选择摘要、种子及严格覆盖设置下的相邻运行。每个任务还须匹配批次、用例、环境组合、客户端模式和用例定义及契约摘要。两个状态都属于 `PASS` 或 `FAIL` 时才比较。前一次是 `BLOCKED` 或没有同一任务时，后一次通过不能证明恢复。
- **失败频次**统计近 30 天同一任务的有效样本和失败次数。两次及以上通过与失败间的切换标记为波动待查。需要结合提交版本、机器负载、缓存命中和故障时间线进一步归因。
- **日报**累计当天发生的各次状态转换，同一任务一天内可能先失败再恢复。没有合格整套结果时显示零次，不能据此判断回归通过。

## 给本次运行添加版本与已知缺陷

按 [报告上下文样例](../examples/report-context.yaml) 在 CI 工作目录生成一份 YAML，删除未知字段和示例值。这个文件可以跨 Suite 共用。无需为每套测试新建 Profile。以下命令离线验证示例与冒烟计划。

```bash
./bin/dingofs-test-runner plan --dry-run --strict-coverage \
  --environment configs/environments/40-dingostore.yaml \
  --run-file configs/runs/smoke.yaml \
  --report-context examples/report-context.yaml
```

正式运行时在原有 `run` 命令上增加 `--report-context /path/to/report-context.yaml`。只支持单个 version 1 文档，最大 1 MiB。省略参数仍可运行。上下文会进入归档，禁止填写密码、密钥和带签名的 URL。页面分别标记 CI 声明、准备前后探测、客户端启动程序和运行指标。没有采集到的版本保持未知。

`known_issues` 精确匹配用例、环境组合、首个失败步骤，可进一步指定首个失败检查项。建议填入 `check` 以区分同一步骤的长度与内容失败。缺少命名组合的单挂载自测不会匹配该规则。已知问题保留 `FAIL`、JUnit 失败和原始退出码。命中条件的用例和步骤通过时标记待复核，缺陷状态由维护者确认。配置错误、阻塞或未执行的步骤不会触发误报。

## 从失败任务查到现场

1. 先看 `summary.json` 的 `verdict`、`errors`、`gaps` 和 `issues`。有 `UNFINISHED` 时先检查步骤日志和环境锁，初始快照不能作为最终结论。
2. 打开 `report.html`，筛选未通过任务。对照用例参数、角色、路径、代次、验收条件、预期值、实际值和 Helper 操作。重挂时核对挂载身份变化，成员故障时核对清理前状态与清理结果。
3. 已定稿的异常或整套覆盖不完整时，打开 `diagnostics.json`。按任务查看异常分类、步骤时间线、首条偏差、最近 8 条可见性观察、缓存读写路径、暂存和刷盘、重挂证据及关联日志名。完整证据仍保存在 `report.json` 和事件日志。
4. 用 `resources.json` 复核环境锁属主、槽位、资源策略和回收记录。普通报告可通过 `audit --report` [重核判定证据](regression-quality.md)。
5. 普通报告的 `replay_plan_args` 给出离线预览参数。复测沿用原 Runner 二进制、选择、环境和种子，按[复测步骤](functional-test-workflow.md)使用 `--failed-from`。保留构建产物及其 SHA256，升级后的二进制可能无法对旧结果直接复测。

Managed 批次有异常时，在关闭本次受管会话前尝试读取本次生成配置对应的 `log/console.log`。每批最多等待 2 秒，最多 8 份，每份最多读取末尾 8 KiB 和 40 行。拒绝符号链接、多硬链接及文件所有者不匹配的日志。常见敏感行会被隐藏，脱敏无法覆盖所有业务信息。远端客户端要求组、会话、角色和主机匹配，远端助手核对配置摘要后在源端脱敏，控制机再次过滤。身份未确认或不支持采集时保留目录线索。已有挂载不采集外部控制台日志。缓存成员状态取自清理前控制器最后记录，采集时间不能证明节点已恢复。请将原始报告和导出文件保存在受控目录。

## 离线导出和通知

将 `dir` 设为一次运行的目录。Allure 输出目录必须尚未创建。以下命令只读取已保存的报告，不连接集群。旧报告缺失的测量值不能补采。

```bash
dir="$results/$RUN_ID"
"$render" --input "$dir/report.json" --format diagnostics --output "$dir/diagnostics.json"
"$render" --input "$dir/report.json" --format allure --output "$dir/allure-results"
python3 tools/send_report_daily.py --history "$results"
```

已有 Allure 的 CI 可以直接消费 `allure-results`。导出保留步骤层级、操作、预期、实际输出、结果和环境属性。长附件取首尾预览。通过、失败、跳过分别映射为 `passed`、`failed`、`skipped`，其他异常映射为 `broken`。仅有运行或覆盖异常时也会生成检查项，避免报表出现全部通过。

通知工具默认预览汇总。CI 仅在明确传入 `--send --channel wecom` 或 `--send --channel email` 时向指定渠道发送。建议每日汇总任务在 UTC 当天结束前刷新首页后发送一次。凭据通过 CI 的受保护变量提供，不写入报告或命令参数。

| 渠道 | 环境变量 |
|---|---|
| 企业微信 | `DINGOFS_WECOM_KEY` 为群机器人 Webhook 的 key 部分 |
| SMTP over TLS | `DINGOFS_SMTP_HOST`、`DINGOFS_SMTP_USER`、`DINGOFS_SMTP_PASSWORD`、`DINGOFS_MAIL_FROM`、`DINGOFS_MAIL_TO`。可选 `DINGOFS_SMTP_PORT` 默认 465 |

发送工具从 `daily/wecom.json` 提取同一段摘要构造两种通知。旧版目录没有 `daily/` 时回退到根目录的 `wecom.json`。只使用受信任的 CI 生成目录，避免转发外部修改过的内容。
