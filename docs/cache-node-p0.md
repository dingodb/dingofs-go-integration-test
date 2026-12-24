# 缓存节点启动边界与成员退出专项

[Go 集成测试](../internal/cachegroup/startup_boundary_linux_test.go)直接运行本机的 `dingo-cache` 和 `dingo`。它需要构造故意无效的配置，因此独立于正常的受管启动流程，默认跳过。它不会放宽正常 inventory 的配置检查，也不会加入日常或发布计划。

## 准备独立环境

在专用测试节点以普通用户执行，使用可从本机访问的测试 MDS。准备三个连续且尚未注册的空闲端口，用于隔离两个冲突候选进程和三成员测试。执行用户必须无法写入权限为 000 的目录。工作目录须为当前用户私有的绝对路径。这里的 IP 为文档示例，执行前替换为本机实际 IPv4 和测试 MDS 的地址。

```json
{
  "CacheBinary": "/opt/dingofs/bin/dingo-cache",
  "DingoBinary": "/opt/dingofs/bin/dingo",
  "WorkRoot": "/var/tmp/dingofs-cache-p0",
  "ListenIP": "192.0.2.10",
  "FirstPort": 51390,
  "MDS": ["192.0.2.11:6900"]
}
```

将配置保存在版本库外，例如 `/tmp/cache-p0.json`。在项目根目录执行以下命令。使用 `-count=1` 以便每次都真实创建会话。

```bash
DINGO_CACHE_P0_CONFIG=/tmp/cache-p0.json go test ./internal/cachegroup \
  -run '^TestCacheNodeP0$' -count=1 -timeout 40m -v
```

仅运行一个子项可使用 `-run '^TestCacheNodeP0$/^duplicate_member_id$'`。未设置环境变量时主测试显示 SKIP，不应计为产品验证通过。

## 验收标准

| 子测试 | 对应旧编号 | 必须观察到的行为 |
|---|---|---|
| missing_required_params | NEG-001 | 缺少 id，自行失败退出，有参数校验诊断，无新注册 |
| duplicate_member_id | NEG-002 | 保留唯一在线的原成员，第二进程换端口复用 ID 后被拒绝 |
| listen_port_conflict | NEG-003 | 第二进程复用监听端口后被拒绝，原成员身份和状态不变 |
| group_name_empty | NEG-004 | 显式传空字符串被拒绝，区别于不传组名 |
| cache_dir_permission_denied | NEG-005 | 私有数据目录权限为 000，有权限诊断，无新注册，进程允许存活到清理时 |
| listen_ip_trailing_space | NEG-006 | 原样写入尾空格，启动成功，按规范 IP 和端口在线注册 |
| listen_ip_whitespace_only | NEG-007 | 纯空白 IP 被拒绝，自行退出且无注册 |
| listen_ip_internal_space | NEG-008 | 内部空格 IP 被拒绝，自行退出且无注册 |
| group_list_and_graceful_stop | GROUP-001、MEMBER-006 | 组列表精确出现一次。三成员全部在线后依次让第三、第二成员先 leave 再停止，验证离组、离线和剩余在线集合 3 → 2 → 1 |

失败场景同时检查退出状态、该会话的日志和两次 MDS 全局列表。查询失败、解析失败、原成员被替换或重复注册均不能算成功。列表采样不能证明两次查询之间从未发生短暂注册。该专项使用前台进程，每次运行由 Session 创建随机组名、成员 ID 和私有目录。测试结束时回收候选进程并恢复权限，然后执行会话清理。清理失败时保留会话日志，按打印的 journal 路径核对，禁止按进程名批量清理。

## 无集群时检查判据

```bash
go test ./internal/cachegroup -run 'TestCacheBoundary|TestCacheGroupList' -count=1
```

这些单测检查原始配置字节、全局列表、原成员身份、组名精确匹配及错误响应。它们不启动 DingoFS，也不能用来宣称真实节点通过了专项。
