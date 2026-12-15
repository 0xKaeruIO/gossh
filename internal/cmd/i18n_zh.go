package cmd

type zhCommand struct {
	Short   string
	Long    string
	Example string
}

const zhHelpFlagUsage = "显示帮助信息 (使用 '-h en' 查看英文帮助)"

const zhUsageTemplate = `用法:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

别名:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

示例:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

可用命令:{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

参数:
{{.LocalFlags.FlagUsages | zhDefault | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

全局参数:
{{.InheritedFlags.FlagUsages | zhDefault | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

其他帮助主题:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

使用 "{{.CommandPath}} [command] --help" 查看命令的详细信息。{{end}}
`

const zhVaultMoreExamples = `

  更多示例: https://github.com/windvalley/gossh/blob/main/docs/vault.md`

// zhCommands holds the Chinese help messages of the commands, keyed by the
// command path.
var zhCommands = map[string]zhCommand{
	"gossh": {
		Short: "高性能、高并发的 ssh 工具",
		Long: `
Gossh 是一个高性能、高并发的 ssh 工具。
它可以高效地管理数以万计的 Linux 服务器集群。

Inventory 文件格式 (参数 '-i, --hosts.inventory'):

  # 无分组的主机
  alias_name_node1 host=node1.sre.im
  node100.sre.im

  # 主机分组
  [webserver]
  alias_name_node2 host=192.168.33.12 port=8022 user=vagrant password=123456 keys=~/.ssh/id_rsa passphrase=xxx
  node[06-07].sre.im port=9022 user=lisi password=654321
  node08.sre.im

  # webserver 组的组变量
  [webserver:vars]
  port=8033
  user=wangwu

  [dbserver]
  192.168.1.10

  # project1 组包含 dbserver 和 webserver 两个组的主机
  [project1:children]
  dbserver
  webserver

说明:
  - 可用的主机变量: host, port, user, password, keys, passphrase。
  - 变量优先级: 主机条目 > 组变量 > 命令行参数。
  - 未指定 inventory 时, 若当前目录存在 hosts.txt 则自动使用。
  - 主机模式会被自动展开, 例如:
      10.16.0.[1-10]
      foo[01-03].bar.com
      foo[01-03,06,12-16].idc[1-3].[beijing,wuhan].bar.com
  - 完整文档: https://github.com/windvalley/gossh/blob/main/docs/inventory.md

更多信息请访问: https://github.com/windvalley/gossh`,
	},
	"gossh command": {
		Short: "在目标主机上执行命令",
		Long: `
在目标主机上执行命令。`,
		Example: `
  在目标主机上执行命令 'uptime'。
  $ gossh command host1 host2 -e "uptime" -u zhangsan -k

  使用 sudo 以 root 身份在目标主机上执行命令。
  $ gossh command host[1-2] -e "uptime" -u zhangsan -s

  使用 sudo 以其他用户 'mysql' 身份在目标主机上执行命令。
  $ gossh command host[1-2] -e "uptime" -u zhangsan -s -U mysql

  更多示例: https://github.com/windvalley/gossh/blob/main/docs/command.md`,
	},
	"gossh script": {
		Short: "在目标主机上执行本地 shell 脚本",
		Long: `
在目标主机上执行本地 shell 脚本。`,
		Example: `
  在目标主机上执行 foo.sh。
  $ gossh script host[1-3] -e foo.sh -k

  执行完成后删除目标主机上复制过去的 'foo.sh'。
  $ gossh script host[1-3] -i hosts.txt -e foo.sh -k -r

  更多示例: https://github.com/windvalley/gossh/blob/main/docs/script.md`,
	},
	"gossh push": {
		Short: "将本地文件和目录复制到目标主机",
		Long: `
将本地文件和目录复制到目标主机。`,
		Example: `
  将本地文件或目录复制到目标主机的 /tmp/ (默认目录)。
  $ gossh push host[1-2] -f /path/foo -k

  将本地文件和目录复制到目标主机的 /home/user/。
  $ gossh push host[1-2] -f /path/foo.txt,/path/bar/ -d /home/user -k

  启用压缩功能 (先压缩, 再推送)。
  $ gossh push host[1-2] -f /path/foo.txt,/path/bar/ -d /home/user -k -z

  更多示例: https://github.com/windvalley/gossh/blob/main/docs/push.md`,
	},
	"gossh fetch": {
		Short: "将目标主机上的文件和目录复制到本地",
		Long: `
将目标主机上的文件和目录复制到本地。`,
		Example: `
  将 host1:/path/foo 复制到本地目录 /tmp/backup/。
  $ gossh fetch host1 -f /path/foo -d /tmp/backup -k

  将目标主机上的文件和目录复制到本地目录 /tmp/backup/。
  $ gossh fetch host[1-2] -f /path1/foo.txt,/path2/bar/ -d /tmp/backup -k

  启用压缩功能 (先压缩, 再拉取)。
  $ gossh fetch host[1-2] -f /path1/foo.txt,/path2/bar/ -d /tmp/backup -z -k

  更多示例: https://github.com/windvalley/gossh/blob/main/docs/fetch.md`,
	},
	"gossh vault": {
		Short: "加密和解密工具",
		Long: `
加密密码等敏感内容, 从而保护它们, 而不是以明文形式暴露在公共场所。
使用 vault 需要另一个密码 (vault-pass) 来加密和解密内容。`,
	},
	"gossh vault encrypt": {
		Short: "加密敏感内容",
		Long: `
加密敏感内容。`,
		Example: `
  通过交互输入 vault 密码来加密明文。
  $ gossh vault encrypt "your-sensitive-plaintext"

  通过 vault 密码文件或脚本来加密明文。
  $ gossh vault encrypt "your-sensitive-plaintext" -V /path/vault-password-file-or-script

  通过终端提示输入要加密的明文。
  $ gossh vault encrypt -V /path/vault-password-file` + zhVaultMoreExamples,
	},
	"gossh vault decrypt": {
		Short: "解密由 vault 加密的内容",
		Long: `
解密由 vault 加密的内容。`,
		Example: `
  通过交互输入 vault 密码来解密密文。
  $ gossh vault decrypt GOSSH-AES256:a5c1b3c0cdad4669f84

  通过 vault 密码文件或脚本来解密密文。
  $ gossh vault decrypt GOSSH-AES256:a5c1b3c0cdad4669f84 -V /path/vault-password-file-or-script` + zhVaultMoreExamples,
	},
	"gossh vault encrypt-file": {
		Short: "加密文件",
		Long: `
加密文件。`,
		Example: `
  通过交互输入 vault 密码来加密文件。
  $ gossh vault encrypt-file /path/auth.txt

  通过 vault 密码文件或脚本来加密文件。
  $ gossh vault encrypt-file /path/auth.txt -V /path/vault-password-file-or-script

  将加密内容输出到另一个文件。
  $ gossh vault encrypt-file /path/auth.txt -O /path/encryption.txt

  将加密内容输出到屏幕。
  $ gossh vault encrypt-file /path/auth.txt -O -` + zhVaultMoreExamples,
	},
	"gossh vault decrypt-file": {
		Short: "解密由 vault 加密的文件",
		Long: `
解密由 vault 加密的文件。`,
		Example: `
  通过交互输入 vault 密码来解密文件。
  $ gossh vault decrypt-file /path/auth.txt

  通过 vault 密码文件或脚本来解密文件。
  $ gossh vault decrypt-file /path/auth.txt -V /path/vault-password-file-or-script

  将解密内容输出到另一个文件。
  $ gossh vault decrypt-file /path/auth.txt -O /path/plaintxt.txt

  将解密内容输出到屏幕。
  $ gossh vault decrypt-file /path/auth.txt -O -` + zhVaultMoreExamples,
	},
	"gossh vault view": {
		Short: "查看由 vault 加密的文件",
		Long: `
查看由 vault 加密的文件。`,
		Example: `
  通过交互输入 vault 密码来查看加密文件。
  $ gossh vault view /path/auth.txt

  通过 vault 密码文件或脚本来查看加密文件。
  $ gossh vault view /path/auth.txt -V /path/vault-password-file-or-script` + zhVaultMoreExamples,
	},
	"gossh config": {
		Short: "生成 gossh 配置文件",
		Long: `
生成 gossh 配置文件。
默认配置文件路径: $PWD/.gossh.yaml 和 $HOME/.gossh.yaml,
其中 $PWD/.gossh.yaml 的优先级高于 $HOME/.gossh.yaml`,
		Example: `
  将默认配置内容输出到屏幕。
  $ gossh config

  生成默认配置文件。
  $ gossh config > ~/.gossh.yaml

  通过指定部分全局参数, 生成自定义字段值的配置文件。
  $ gossh config -u zhangsan -c 100 -j --timeout.command 20 > ./.gossh.yaml`,
	},
	"gossh version": {
		Short: "显示 gossh 版本信息",
		Long: `
显示 gossh 版本信息。`,
	},
	"gossh help": {
		Short: "查看任意命令的帮助信息",
		Long: `查看应用中任意命令的帮助信息。
输入 gossh help [命令路径] 查看完整详情。`,
	},
	"gossh completion": {
		Short: "为指定的 shell 生成自动补全脚本",
		Long: `为指定的 shell 生成 gossh 的自动补全脚本。
具体使用方法请查看各子命令的帮助信息。`,
	},
	"gossh completion bash":       {Short: "生成 bash 的自动补全脚本"},
	"gossh completion zsh":        {Short: "生成 zsh 的自动补全脚本"},
	"gossh completion fish":       {Short: "生成 fish 的自动补全脚本"},
	"gossh completion powershell": {Short: "生成 powershell 的自动补全脚本"},
}

const zhNoSafeCheckUsage = "忽略危险命令检查 (危险命令来自 '-B,--run.command-blacklist')"

const zhNoDescriptionsUsage = "禁用补全描述信息"

// zhFlags holds the Chinese usages of the flags, keyed by the command path
// that defines the flags, then by the flag name.
var zhFlags = map[string]map[string]string{
	"gossh": {
		"auth.user":            "登录用户 (默认 $USER)",
		"auth.password":        "登录用户的密码",
		"auth.ask-pass":        "交互式输入登录用户的密码",
		"auth.pass-file":       "保存登录用户密码的文件",
		"auth.identity-files":  "私钥文件",
		"auth.passphrase":      "私钥文件的 passphrase",
		"auth.vault-pass-file": "保存 vault 密码的文本文件或可执行文件\n用于加密和解密",
		"hosts.inventory":      "保存目标主机的 inventory 文件\n(未指定时若当前目录存在 hosts.txt 则自动使用)",
		"hosts.port":           "目标主机的端口",
		"hosts.list":           "仅输出目标主机列表, 不执行其他操作",
		"hosts.excludes": "从目标主机中排除的主机 (IP、主机名、别名、主机模式或主机组)\n" +
			"(例如: -E 192.168.3.165,host1,192.168.3.[166-168],webserver)",
		"run.sudo":              "使用 sudo 执行命令/脚本或拉取文件/目录",
		"run.as-user":           "通过 sudo 以该用户身份运行",
		"run.lang":              "执行命令时指定的 i18n 语言环境\n(例如: zh_CN.UTF-8|en_US.UTF-8)",
		"run.concurrency":       "并发连接数",
		"run.command-blacklist": "禁止在目标主机上执行的命令\n(默认: [rm,reboot,halt,shutdown,init,mkfs,mkfs.*,umount,dd])",
		"output.file":           "输出信息写入的文件",
		"output.json":           "以 json 格式输出信息",
		"output.condense":       "精简输出并禁用颜色",
		"output.quiet":          "不在屏幕上输出信息",
		"output.verbose":        "显示调试信息",
		"proxy.server":          "代理服务器地址",
		"proxy.port":            "代理服务器端口",
		"proxy.user":            "代理的登录用户 (默认与 'auth.user' 相同)",
		"proxy.password":        "代理的密码 (默认与 'auth.password' 相同)",
		"proxy.identity-files":  "代理的私钥文件 (默认与 'auth.identity-files' 相同)",
		"proxy.passphrase":      "代理私钥文件的 passphrase\n(默认与 'auth.passphrase' 相同)",
		"timeout.command":       "处理每个目标主机的超时时间 (秒)",
		"timeout.task":          "整个 gossh 任务的超时时间 (秒)",
		"timeout.conn":          "连接每个目标主机的超时时间 (秒)",
		"config":                "配置文件 (默认 {$PWD,$HOME}/.gossh.yaml)",
	},
	"gossh command": {
		"execute":       "要在目标主机上执行的命令",
		"no-safe-check": zhNoSafeCheckUsage,
	},
	"gossh script": {
		"execute":       "要在目标主机上执行的 shell 脚本",
		"dest-path":     "脚本复制到目标主机上的路径",
		"remove":        "执行完成后删除复制过去的脚本",
		"force":         "如果目标主机上已存在该脚本文件, 允许覆盖",
		"no-safe-check": zhNoSafeCheckUsage,
	},
	"gossh push": {
		"files":     "要复制到目标主机的本地文件/目录",
		"dest-path": "文件/目录复制到目标主机上的路径",
		"force":     "如果目标主机上已存在这些文件/目录, 允许覆盖",
		"zip":       "启用压缩 (目标主机上必须安装 'unzip')",
	},
	"gossh fetch": {
		"files":     "要复制的目标主机上的文件/目录",
		"dest-path": "目标主机上的文件/目录复制到的本地目录",
		"zip":       "启用压缩 (目标主机上必须安装 'zip')",
		"tmp-dir":   "目标主机上存放临时压缩文件的目录,\n仅在使用 -z 参数时有效",
	},
	"gossh vault encrypt-file": {
		"output-file": "加密内容写入的文件 (使用 - 表示输出到标准输出)",
	},
	"gossh vault decrypt-file": {
		"output-file": "解密内容写入的文件 (使用 - 表示输出到标准输出)",
	},
	"gossh completion bash":       {"no-descriptions": zhNoDescriptionsUsage},
	"gossh completion zsh":        {"no-descriptions": zhNoDescriptionsUsage},
	"gossh completion fish":       {"no-descriptions": zhNoDescriptionsUsage},
	"gossh completion powershell": {"no-descriptions": zhNoDescriptionsUsage},
}
