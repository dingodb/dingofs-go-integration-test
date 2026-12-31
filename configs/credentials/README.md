# 控制机 SSH 登录配置

[配置指南](../README.md) · [环境与账号](../environments/README.md#同一台机器使用不同-ssh-账号) · [离线核对](#检查配置)

在项目根目录运行 `./devtest` 时，多个环境可共用本机的 `configs/credentials/ssh.yaml`。部署清单和环境清单决定连哪台机器、用哪个登录账号。Runner 按 **IP、SSH 端口、用户名** 精确匹配认证方式。同一个账号在多个环境中只维护一份。已能通过默认 SSH 登录的机器可以省略。

## 首次配置

从[示例文件](ssh.example.yaml)创建本机文件。以下命令保留已有配置。

```bash
if [ ! -e configs/credentials/ssh.yaml ] && [ ! -L configs/credentials/ssh.yaml ]; then
  install -m 600 configs/credentials/ssh.example.yaml configs/credentials/ssh.yaml
fi
```

编辑 `ssh.yaml`，将空的 `hosts: {}` 替换成所需的主机和账号。例如，同一台机器上的两个账号可以分别使用密钥和密码。

```yaml
version: 1
hosts:
  10.220.32.40:
    port: 22
    users:
      dingofs:
        identity_file: ~/.ssh/id_ed25519
      sunjj:
        password: "<本机填写>"
```

- 每个 IP 对应一个 SSH 端口，省略时默认 22。每个账号只填写 `identity_file` 或 `password` 中的一项。删除不用的示例账号，替换密码占位符。
- 优先引用已有私钥，路径支持绝对路径和 `~/`。私钥与本机 YAML 必须是当前运行用户持有的普通文件，权限为 `0600` 或 `0400`，不支持符号链接。
- 使用密码时请先核验目标主机密钥，并在控制机安装 `sshpass`。密码会以明文保存在本机 YAML 中。Runner 通过 `sshpass -e` 的进程环境传入密码，命令行参数不含密码。
- Git 忽略真实的 `ssh.yaml`，编辑器可能将它灰显。只提交说明和示例。复制、归档工作区时请排除私有文件。新控制机需单独配置。MinIO 凭据继续按[环境说明](../environments/README.md#集群-ssh-认证)维护。

## 检查配置

```bash
./devtest credentials check
./devtest credentials check --target 40-dingofs
```

第一条检查 YAML、引用的私钥文件及权限，显示机器数和账号数。第二条还列出指定环境的主机别名、协调节点和各自的认证来源。两条命令都只做离线检查，无法证明密钥或密码能登录。输出不会列出密码或私钥路径。

## 路径与兼容性

Runner 按以下顺序选定一份 YAML，多个文件不会合并。

1. 已设置 `DINGOFS_SSH_CREDENTIALS_FILE` 时使用指定的绝对路径，文件必须存在。从其他工作目录启动 Runner 时可使用此方式。
2. 否则，若设置了 `DINGOFS_CREDENTIALS_DIR`，则使用该绝对目录下的 `ssh.yaml`。这个变量也会影响 MinIO 等凭据查找。
3. 两者均未设置时使用当前工作目录下的 `configs/credentials/ssh.yaml`。

节点显式指定的认证优先，其次使用 YAML 中匹配的账号。可选 YAML 不存在或账号未命中时，兼容旧的 `用户名@IP-端口.password` 文件，最后沿用默认 SSH。已有 YAML 格式或权限不合法时会报错。匹配后登录失败不会改用其他账号重试。

旧密码文件查找仍尊重 `DINGOFS_CREDENTIALS_DIR`。未设置时先检查环境的 `ssh_credentials_dir`，再检查 `/run/secrets`。16-tikv 和 40-dingofs 保留该字段用于旧控制机。新环境无需创建旧目录。
