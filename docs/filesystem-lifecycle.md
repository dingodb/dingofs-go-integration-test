# 测试文件系统生命周期

客户端模式决定谁负责挂载，文件系统策略决定谁负责创建和回收文件系统。有客户端的 Managed 组用 `existing` 借用已有文件系统，或用 `create` 为每组创建测试文件系统。Attached 直接使用已有挂载，纯缓存组也无需客户端文件系统生命周期策略。

使用已有文件系统时，在环境清单中填写下列字段。

```yaml
environment:
  mode: managed
  filesystem:
    mode: existing
    name: testfs
    timeout: 60s
  dingo_binary: /opt/dingofs/dingo
  mds: [127.0.0.1:6700]
```

`existing` 在 plan 和 run 中查询文件系统，不存在或查询失败会阻断；不会自动创建、删除已有文件系统。统一使用 `environment.dingo_binary`，它在框架控制端执行并且必须能访问指定 MDS；`filesystem` 对象内不接受重复的 `dingo_binary`。远程客户端的网络和实际读写能力仍由挂载后的健康检查验证。

## 在 v3 环境中使用 MinIO

新建文件系统可选填 `filesystem.enable_uid_gid_map`。省略时保留 dingo 自身默认值，显式布尔值传给 `--enable-uidgid-map=true|false`，请求值写入本组建卷记录。已有卷拒绝该选项。[跨账号权限验证](scenario-design/metadata-p0.md)需核对读端看到的文件属主。

[16-TiKV](../configs/environments/16-TiKV.yaml) 和 [40-dingofs-DingoStore](../configs/environments/40-dingofs-DingoStore.yaml) 通过 `environment.integration.storage: minio` 共用 [storage.yaml](../configs/environments/storage.yaml) 的 `minio.s3`。16 默认借用 `dingofs-devtest16-minio`，40 默认借用 `dingofs-main-auto`。修改 `minio.s3` 只影响后续建卷，已有文件系统的存储地址由 MDS 中的卷信息决定。v4 环境动态建卷时，保留 `integration.storage`，将 `integration.filesystem` 改为 `{mode: create, name_prefix: go-auto-minio}`。私有副本需要同目录的 `storage.yaml`，也可改用原有的 `integration.minio` 内联配置，两者互斥。以下为兼容的 v3 内联示例。

```yaml
environment:
  filesystem:
    mode: create
    name_prefix: go-auto-minio
  minio:
    s3:
      s3_endpoint: 'http://172.30.14.126:9198'
      s3_bucketname: 'dingofs'
      credentials_file: minio.yaml
```

`credentials_file` 可用绝对路径，相对路径以环境清单所在目录为准。公共清单的默认建卷凭据按[集群凭据查找顺序](../configs/environments/README.md)读取，支持 `DINGOFS_CREDENTIALS_DIR`、用户配置目录和 `/run/secrets/minio.yaml`。文件应由运行 Runner 的用户持有，权限设为 `0600`。文件内容只有两个顶层字段。

```yaml
s3_ak: '<MinIO Access Key>'
s3_sk: '<MinIO Secret Key>'
```

私有清单也可把 `s3_ak` 和 `s3_sk` 直接写在 `minio.s3` 下，此时省略 `credentials_file`。不要提交凭据或私有清单。`environment inspect --summary` 展示登记的端点和桶名，离线检查不验证 MinIO 连通性或读写权限。

Managed 组使用 `create` 时读取上述凭据。若已提供 `filesystem.s3`，Runner 使用该段的完整配置，不从 MinIO 补齐缺少的字段。借用已有文件系统、已有挂载和单独运行缓存成员套件时均无需读取 MinIO 凭据文件。

## 直接指定 S3 配置

[40 环境](../configs/environments/40-dingofs-DingoStore.yaml)提供动态建卷配置。要单独验证无缓存客户端的创建、读写和清理流程，可先离线查看计划。

```bash
./bin/dingofs-test-runner plan --dry-run --environment configs/environments/40-dingofs-DingoStore.yaml --case fs.smoke --profile single.no-cache.stage-off
```

实际执行前将示例复制到私有目录，替换站点信息与以下占位凭据。

```yaml
  filesystem:
    mode: create
    name_prefix: ci-test
    timeout: 60s
    s3:
      endpoint: http://127.0.0.1:9000
      bucket: dingofs-test
      access_key: replace-with-s3-access-key
      secret_key: replace-with-s3-secret-key
  dingo_binary: /opt/dingofs/dingo
```

`filesystem.s3` 使用 `access_key` 和 `secret_key`。这两个字段在源 YAML 中是明文，必须限制读取权限，不得将原文件归档到报告或提交到版本库。

## 动态创建与回收

两种配置都通过原生 CLI 参数传递凭据。Runner 对计划、报告和归档配置中的密钥脱敏，不记录创建命令的原始输出。

- `plan` 检查查询能力及凭据是否存在，记录 `planned-create`，不会创建文件系统；这不代表已经验证创建权限、S3 可用性或客户端网络。
- `run` 为每个实际执行的组根据 `filesystem.name_prefix` 生成 `<prefix>-<随机 session ID>`，组内客户端与用例共享该文件系统。create 模式使用 `name_prefix`，existing 模式使用 `name`，两者不能混用。
- 创建前查询同名资源；存在时拒绝采用。创建返回必须包含匹配的文件系统名称，随后轮询列表确认可见。错误 JSON、未知返回格式、超时均阻断。
- 框架仅删除本组确认创建的文件系统。删除要求组状态为 `Closed`、用例结果均为 PASS 或 SKIP，且资源清理无错误。失败、取消、创建结果不确定或客户端清理异常时保留现场。
- 报告的 `Environment["<group>.filesystem"]` 保存名称、MDS、归属与状态，`effective_groups` 保存执行时绑定的文件系统名称。输出目录中的 `filesystem-<session>.json` 在创建、删除前保存意图，使用文件及目录 fsync。
- 失败保留的文件系统需要运维按 journal 的名称和 MDS 核查后回收。当前不提供自动扫描重试清理；删除文件系统也不等于对象存储数据立即回收。

兼容性：旧的字符串 `filesystem` 和 `filesystem_lifecycle` 不再支持；managed 配置必须使用统一的 `filesystem` 对象。动态文件系统隔离命名空间，并不隔离共享 MDS、缓存服务和进程级计数器。

实现使用 `dingo fs list/create/delete --mdsaddr ... --format json`，删除加 `--noconfirm`。支持 JSON 数组及 result/data/fs_infos 等结构中的 fs_name/fsName/fsname。已在 40-dingofs 集群完成 managed/create 与 existing 验收，见 [现场验收记录](https://github.com/dingodb/dingofs-go-integration-test/blob/6dc709c7c9c362ebb7e10743dceafd88a0ff9288/docs/40-filesystem-lifecycle-20261111-validation.md)。成功响应支持 error.code=0 envelope；不支持的响应格式会阻断并保留现场，不会被视为空列表。

## Attached：自动识别已有挂载

Attached 不需要 `filesystem`、`mds` 或 S3 配置。最小示例见 [已有挂载配置](environment-yaml-configuration.md)。框架从实际挂载读取身份，配置文件中的 attached 组要求 `fuse.dingofs` 类型与非空的 `DingoFS:<名称>` Source。切换实际环境时更新挂载路径、远程访问参数以及对应的[环境锁](environment-lock.md)。

需要限定测试目标时，在 group 中配置可选约束：

```yaml
expected_mount:
  source: DingoFS:expected-fs
  root: /
```

不设置时接受实际识别的 DingoFS；设置后严格比对 Source 和 Root。多客户端仍校验可观测的文件系统身份一致和独立挂载；挂载 Source 中的同名信息不能独立证明不同集群属于同一个后端，因此跨集群部署仍需正确配置客户端。

plan JSON 和运行报告 JSON 的 `attached_mounts` 按 group、slot、role 记录挂载路径、实际文件系统名称及完整 Identity（Source、Root、FSType、Device、HostID、MountID）。Markdown 报告展示实际目标。报告使用采集结果，不将 YAML 中的期望值当作观测值，也不从名称推断 MDS。

框架只管理本次测试目录，不卸载或重启借用客户端，不创建或删除借用文件系统。能力不足的用例按已有能力检查跳过。CI 可以自行完成创建、挂载，再通过 attached 运行测试，最终由 CI 负责回收。

直接 `--mount` 是通用 POSIX 自测入口，继续允许非 DingoFS 挂载；它也记录实际身份，但不为非 DingoFS Source 虚构文件系统名称。此例外不开放为配置文件字段。
