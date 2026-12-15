# GoSSH

[![Language](https://img.shields.io/badge/Language-Go-blue.svg)](https://go.dev)
[![Github Workflow Status](https://img.shields.io/github/actions/workflow/status/windvalley/gossh/gosshci.yaml?branch=main)](https://github.com/windvalley/gossh/actions/workflows/gosshci.yaml)
[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=windvalley_gossh&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=windvalley_gossh)
[![Version](https://img.shields.io/github/v/release/windvalley/gossh?include_prereleases)](https://github.com/windvalley/gossh/releases)
![Supports](https://img.shields.io/badge/Supports-macOS,%20Linux-orange)
![Page Views](https://views.whatilearened.today/views/github/windvalley/gossh.svg)
[![Release Download Total](https://img.shields.io/github/downloads/windvalley/gossh/total)](https://github.com/windvalley/gossh/releases)
[![LICENSE](https://img.shields.io/github/license/windvalley/gossh)](LICENSE)

Gossh 是一个用 Go 编写的高性能、高并发 ssh 工具。
它可以高效地管理数以万计的 Linux 服务器集群。
它比 `Ansible` 快 10 倍。
如果你需要更高的性能和更好的易用性,你一定会喜欢上 `gossh`。

如果你对本项目有任何问题、疑问或建议,欢迎随时提交 issue。

## 💝 功能特性

- 四种 ssh 任务类型:
  `command`: 在目标主机上执行命令。
  `script`: 在目标主机上执行本地 shell 脚本。
  `push`: 将本地文件和目录复制到目标主机。
  `fetch`: 将文件和目录从目标主机复制到本地。

- 自动检测登录用户(默认为 `$USER`)的以下认证方式:
  `密码认证`: 来自 inventory 文件,或来自参数 `-k/--auth.ask-pass`、`-p/--auth.password`、`-a/--auth.pass-file`,或来自配置文件。
  `公钥认证`: 通过 identity 文件(默认为 `~/.ssh/id_rsa`),也包括带 passphrase 的情况。
  `SSH-Agent 认证`: 通过系统环境变量 `$SSH_AUTH_SOCK`。
  如果以上三种认证方式同时有效,优先级顺序为: `SSH-Agent` > `Pubkey` > `Password`。

- 通过以下方式提供目标主机:
  以空格分隔的主机/主机模式/主机组名作为位置参数。
  通过参数 `-i/--hosts.inventory` 指定 inventory 文件,或从配置文件中读取。

- 通过参数 `-E/--hosts.excludes`(或配置文件中的 `hosts.excludes`)排除目标主机,支持 IP、主机名、别名、主机模式或主机组,例如: `-E 192.168.3.165,192.168.3.[166-168],webserver`。

- 将来自位置参数或 inventory 文件的主机模式展开为主机列表。
  支持的主机模式示例:

  ```text
  10.16.0.[1-10]
  foo[01-03].bar.com
  foo[01-03,06,12-16].idc[1-3].[beijing,wuhan].bar.com
  ```

- 允许在 inventory 文件中添加变量。
  可用变量: `host`、`port`、`user`、`password`、`keys`、`passphrase`。例如:

  ```text
  alias_name_node1 host=node1.sre.im
  alias_name_node2 host=192.168.33.12 port=8022 user=vagrant password=123456 keys=~/.ssh/id_rsa passphrase=xxx
  node3.sre.im user=vagrant password=GOSSH-AES256:9cfe499133b69a6c7fc62b5b6ba72d3d8dfb4d0e7987170a40c5d50bb5d71e19
  ```

- 在 inventory 文件中对主机进行分组。例如:

  ```text
  # 无分组主机
  node1.sre.im

  # 分组主机
  [webserver]
  node2.sre.im port=6022
  node3.sre.im

  # webserver 组的主机变量
  [webserver:vars]
  port=8022
  user=zhangsan
  password=plaintextOrCiphertextByVault

  [dbserver]
  db[1-3].sre.im

  # project1 组包含 webserver 组和 dbserver 组的主机
  [project1:children]
  webserver
  dbserver
  ```

- 使用 `sudo` 以其他用户(默认为 `root`)身份执行命令/shell 脚本或拉取文件/目录。

- 在执行命令或 shell 脚本时指定 i18n 环境变量值,以帮助保持输出语言的一致性。例如: `zh_CN.UTF-8`、`en_US.UTF-8`。

- 三种超时时间(单位:秒):
  连接每个目标主机的超时(默认为 `10`)。
  子命令 `command`、`script`、`push`、`fetch` 针对每个目标主机的超时。
  整个 `gossh` 任务的超时。

- 输出到文件、屏幕,或同时输出到文件和屏幕。
  支持彩色输出、json 格式输出、verbose(调试)输出和静默输出。

- 高性能、高并发。可自定义并发连接数(默认为 `1`)。

- 可指定 SSH 代理来连接目标主机。

- 提供子命令 `vault` 用于加密/解密密码或 passphrase 等机密信息,且不损害安全性。

- 支持检测将在目标主机上执行的危险命令,并允许用户自定义命令黑名单。

- 为了便于使用,支持配置文件。你可以将不常改动的参数写入配置文件,这样就不需要在命令行上费力地指定这些参数。如果命令行和配置文件中都存在同一参数,命令行中的参数优先。
  默认配置文件为 `$PWD/.gossh.yaml` 或 `$HOME/.gossh.yaml`,其中 `$PWD/.gossh.yaml` 优先级更高。注意配置文件是可选的,即可以没有配置文件。

- 提供子命令 `config` 以便捷地生成配置文件。

## 🛠 安装

macOS 和 Linux 的预编译二进制文件可以从 [GitHub releases 页面](https://github.com/windvalley/gossh/releases) 下载。

你也可以通过编译源码的方式安装 `gossh`:

```sh
$ git clone --depth 1 https://github.com/windvalley/gossh

$ cd gossh

# 注意: 需要先安装 Go 环境。
$ make && make install
```

## 📜 使用方法

```text
$ gossh -h

Gossh is a high-performance and high-concurrency ssh tool.
It can efficiently manage tens of thousands of Linux server clusters.

Find more information at: https://github.com/windvalley/gossh

Usage:
  gossh [command]

Available Commands:
  command     Execute commands on target hosts
  script      Execute a local shell script on target hosts
  push        Copy local files and dirs to target hosts
  fetch       Copy files and dirs from target hosts to local
  vault       Encryption and decryption utility
  config      Generate gossh configuration file
  version     Show gossh version information
  help        Help about any command
  completion  Generate the autocompletion script for the specified shell

Flags:
  -u, --auth.user string                login user (default $USER)
  -p, --auth.password string            password of login user
  -k, --auth.ask-pass                   ask for the password of login user
  -a, --auth.pass-file string           file that holds the password of login user
  -I, --auth.identity-files strings     identity files (default [~/.ssh/id_rsa])
  -K, --auth.passphrase string          passphrase of the identity files
  -V, --auth.vault-pass-file string     text file or executable file that holds the vault password
                                        for encryption and decryption
  -i, --hosts.inventory string          file that holds the target hosts
  -P, --hosts.port int                  port of the target hosts (default 22)
  -l, --hosts.list                      outputs a list of target hosts, and does not do anything else
  -E, --hosts.excludes strings          hosts (IP, hostname, alias, host pattern or host group) to exclude from target hosts
                                        (e.g. -E 192.168.3.165,host1,192.168.3.[166-168],webserver)
  -s, --run.sudo                        use sudo to execute commands/script or fetch files/dirs
  -U, --run.as-user string              run via sudo as this user (default "root")
  -L, --run.lang string                 specify i18n while executing command
                                        (e.g. zh_CN.UTF-8|en_US.UTF-8)
  -c, --run.concurrency int             number of concurrent connections (default 1)
  -B, --run.command-blacklist strings   commands that are prohibited from execution on target hosts
                                        (default: [rm,reboot,halt,shutdown,init,mkfs,mkfs.*,umount,dd])
  -o, --output.file string              file to which messages are output
  -j, --output.json                     output messages in json format
  -C, --output.condense                 condense output and disable color
  -q, --output.quiet                    do not output messages to screen
  -v, --output.verbose                  show debug messages
  -X, --proxy.server string             proxy server address
      --proxy.port int                  proxy server port (default 22)
      --proxy.user string               login user for proxy (default same as 'auth.user')
      --proxy.password string           password for proxy (default same as 'auth.password')
      --proxy.identity-files strings    identity files for proxy (default same as 'auth.identity-files')
      --proxy.passphrase string         passphrase of the identity files for proxy
                                        (default same as 'auth.passphrase')
  -t, --timeout.command int             timeout seconds for handling each target host
      --timeout.task int                timeout seconds for the entire gossh task
      --timeout.conn int                timeout seconds for connecting each target host (default 10)
      --config string                   config file (default {$PWD,$HOME}/.gossh.yaml)
  -h, --help                            help for gossh

Use "gossh [command] --help" for more information about a command.
```

## 🚀 性能对比

客户端服务器: `4vCPUs` 和 `8GiB` 内存

目标服务器: `hosts.list` 包含分布在全国 `86` 个不同 IDC 机房的 `936` 台服务器。

**Ansible:**

```sh
time ansible all -i hosts.list -m command -a "uptime" -f 100 -k
```

输出:

```text
...

real    1m18.858s
user    3m18.566s
sys     1m24.263s
```

**Gossh:**

```sh
time gossh command -i hosts.list -e "uptime" -c 100 -k
```

输出:

```text
...

[INFO] 2021-12-22 23:06:50.837228 success count: 936, failed count: 0, elapsed: 6.30s

real    0m6.316s
user    0m13.529s
sys     0m0.592s
```

## 📄 文档

- [配置文件](docs/config.md)
- [Inventory](docs/inventory.md)
- [认证](docs/authentication.md)
- [Command](docs/command.md)
- [Script](docs/script.md)
- [Push](docs/push.md)
- [Fetch](docs/fetch.md)
- [Vault](docs/vault.md)

## 📝 更新日志

[CHANGELOG](CHANGELOG.md)

## ✨ 贡献

我积极欢迎你的 pull request,请按照以下步骤操作:

1. 在 [gossh/issues](https://github.com/windvalley/gossh/issues) 提交一个新的 issue。

2. Fork 本仓库,并从 `main` 分支创建你自己的分支。

3. 在你的 fork 中进行修改。

4. 提交 pull request。

> 注意: 你所做的任何贡献都将遵循 [MIT](LICENSE) 软件许可证。

## ⚖️ 许可证

本项目采用 MIT 许可证。
完整的许可证文本请参见 [LICENSE](LICENSE) 文件。
