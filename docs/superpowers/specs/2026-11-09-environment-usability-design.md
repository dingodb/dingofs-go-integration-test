# 开发与测试环境易用性改造

状态：已被用户后续确认的 `2026-11-09-unified-environment-design.md` 取代。本文保留早期讨论，不能作为当前实现接口说明。

## 目标与约束

开发者填一次已有挂载和个人集群信息，之后直接选择用例；测试人员对已部署或新部署完成的集群使用同一套测试定义。保留现有 version 3、Case → Group → Suite、所有权校验和失败证据策略。普通测试不访问真实集群。

本次分两阶段：第一阶段实现环境选择、客户端绑定、快捷用例、离线校验和预检证据；第二阶段实现远端 Managed 与部署产物衔接。第二阶段纳入改造方向，但需在第一阶段完成后独立细化远端生命周期协议，不能把尚未支持的能力写成已可用。

## 方案比较

- 增量扩展现有配置与 CLI：兼容现有用法，新增环境绑定与独立校验，迁移成本最低，推荐采用。
- 发布新配置版本并整体迁移：分层更彻底，但会再次改动现有套件与历史使用方式。
- 仅提供更多模板：成本最低，仍需复制和修改机器信息，无法完成环境解耦。

用户已确认复核建议的处理方向；推荐方案的具体接口在本文件确认后实施。

## 第一阶段接口

新增 `--environment FILE`，用于 run、plan、validate，显式环境文件可位于个人目录，以调用时工作目录解析 CLI 相对路径。它完整替换运行配置中的 environment 和 cache_groups，不做隐式字段混合。现有 environment_file 引用规则保持兼容。环境文件记录真实路径和内容 SHA256。

环境文件继续 version 1，可增加顶层 `clients` 角色映射，允许 client、writer、reader。Attached 绑定 mount、host、remote_helper、ssh_port、ssh_connect_timeout；Managed 绑定 dummy_server_port，第一阶段不开放远端 Managed。environment 继续保存 filesystem、mds、client_binary、work_root。Group 保存 Profile、用例、契约，可省略由环境提供的连接字段。

合并顺序：Group 提供用例角色集合；同角色环境绑定覆盖 Group 的连接字段，环境未提供的字段保留原值；Profile 始终来自 Group。显式空值与省略不同，使用指针或节点存在性追踪，禁止以零值错误回退。所选角色缺少必要字段时明确报错。环境中额外未使用的角色允许存在，支持同一环境跑单端和双端套件。跨模式切换不自动转换 Profile 或跳过不兼容用例；第一阶段提供分别适用于 Attached 与 Managed 的通用套件。

新增 `--case ID` 快捷入口，支持 `run|plan --mount PATH --case ID`，省略仍为 fs.smoke；第一阶段只允许单端且适用于 Attached 的用例。还支持 `run|plan --environment FILE --case ID`，按用例声明的角色需求从环境构造单组；Managed 环境快捷运行需要显式 Profile，因此第一阶段环境快捷入口限定 Attached。与 --config/--group/--suite 冲突时报具体错误，不悄悄缩减套件。

新增 `groups list --config FILE`、`suites list --config FILE`，只读取配置，列出名称与成员，不运行 helper、不访问集群。

新增 `validate --config FILE [--environment FILE]`，离线校验整个配置及绑定，不要求选择 Group/Suite，不运行二进制或连接远端；错误包括文件、字段和组名。现有全文件校验策略继续保留。

## 预检语义

plan 保持现有在线探测行为，增加结构化 checks：名称、范围、状态、原因。状态为 PASS、FAIL、NOT_CHECKED；原 Items 与退出码保持兼容，文档明确 Applicability READY 仅表示现有探测条件满足，不承诺可以挂载。

Managed 增加工作目录最近存在父目录可用性检查、卸载工具存在性检查、MDS TCP 连通性检查。TCP 通不表示 MDS 协议健康或文件系统存在。文件系统存在性、实际挂载均输出 NOT_CHECKED，不假造成功；在线缓存组检查保留。端口配置合法性与实际占用分开报告，实际占用检测不保留端口，也不保证之后无竞争。plan 不创建客户端挂载。

Attached 报告现有 helper、挂载和双端身份检查。可选 MDS 信息只作为环境来源记录；不把相同挂载 source 当作全局唯一集群身份。普通已有挂载测试不强制 MDS 可用。

报告保留最终环境来源哈希和有效客户端绑定，用于复现。CLI 输出新增内容需同步 Go API，并维持旧字段的行为。

## 第二阶段边界

远端 Managed 需要独立设计启动、退出、日志取回、断连和所有权恢复协议，复用现有身份与隔离规则，不能通过裸 PID 或无所有权的 SSH 清理命令实现。

集群部署工具输出第一阶段可接受的环境文件；框架验证输入再挂载，不在用例内隐式部署或销毁集群。待部署集群只有在部署完成、文件系统和客户端程序准备好后才进入 Managed。第一阶段文档提供这一交接契约与示例，不声称实现集群部署器。多 MDS 连接支持留待验证客户端能力后单独实现。

## 验收

1. 全部现有配置测试兼容；旧命令无需修改。
2. 同一通用套件仅切换 --environment 即切换客户端绑定，无需复制用例。
3. 仓库外个人环境文件可用；路径、哈希与有效绑定可追溯。
4. 开发单用例快捷入口支持普通单端用例，拒绝角色不足和不兼容能力。
5. validate 和列表命令通过 fake helper/不可达地址证明不访问真实环境。
6. plan 在 MDS 不通时阻断，并明确文件系统和挂载未验证；覆盖连接超时、工具缺失与路径错误。
7. 更新 README、配置说明和中性示例；不修改历史验收快照，不操作真实集群。

## 实现可行性检查补充

独立检查指出以下事项，按现有执行约束确定规则：

- 环境绑定的 Managed 端口允许顺序 Group 复用；同组仍必须不同。复用前必须确认上一组客户端成功停止，清理失败则阻断使用该端口的后续组。不得仅删除全局重复检查而忽略残留资源。
- 显式 --environment 在读取旧 environment_file 前生效；仍校验运行文档语法与未知字段，但不读取被替换的文件。使用显式环境时，运行文件可省略 environment/environment_file。未指定外部环境的执行或完整校验仍要求有效环境。
- groups/suites list 只校验结构、名称和成员关系，不要求机器绑定完整，不加载环境、不探测主机，因此可列举尚未绑定环境的通用套件。
- 双端单用例快捷入口根据用例 Requirements.ConsistencyContracts 推导：只有一个允许契约则使用该契约；多个契约且包含 bounded-convergence 时使用它。不能唯一决定且没有该默认契约时明确报错，要求通过配置选择，不猜测。报告记录最终契约。

实施时使用现有 Go、标准库和 YAML 依赖，不引入新部署框架。当前工作区 .git 不是可用仓库，不能提交。已找到本地依赖缓存，使用 `GOCACHE=/tmp/go-auto-review-cache GOMODCACHE=/tmp/dingofs-test-gopath/pkg/mod GOPROXY=off /usr/local/go/bin/go test ./internal/config ./internal/cli ./internal/environment ./internal/runner` 验证四个包基线通过。
