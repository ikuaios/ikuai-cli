package system

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/ikuaios/ikuai-cli/internal/cliapp"
	"github.com/ikuaios/ikuai-cli/internal/session"
	ikuaissh "github.com/ikuaios/ikuai-cli/internal/ssh"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func New(app *cliapp.Runtime) *cobra.Command {
	systemCmd := &cobra.Command{
		Use:   "system",
		Short: "系统配置",
	}

	systemGetCmd := &cobra.Command{
		Use:   "get",
		Short: "获取系统配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			app.DefaultColumns = []string{"id", "hostname", "language", "time_zone", "ntp_sync_cycle", "switch_ntp", "fast_nat", "lan_nat"}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/system/basic/config", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemSetFieldMap := map[string]string{
		"hostname":  "hostname",
		"language":  "language",
		"time-zone": "time_zone",
	}
	systemSetCmd := &cobra.Command{
		Use:   "set",
		Short: "更新系统配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, systemSetFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/system/basic/config", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemNTPSyncCmd := &cobra.Command{
		Use:   "ntp-sync",
		Short: "同步 NTP 时间",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/system/basic/ntp:sync", map[string]string{})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemSchedulesCmd := &cobra.Command{Use: "schedules", Short: "重启计划任务"}

	systemSchedulesListCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "列出计划任务",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/system/reboot-schedules",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	schedulesFieldMap := map[string]string{
		"name":       "tagname",
		"event":      "event",
		"time":       "time",
		"strategy":   "strategy",
		"cycle-time": "cycle_time",
		"comment":    "comment",
		"enabled":    "enabled",
	}
	schedulesDefaults := map[string]interface{}{
		"event":   "reboot",
		"comment": "",
	}
	systemSchedulesCreateCmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"new"},
		Short:   "创建计划任务",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, schedulesFieldMap)
			if err != nil {
				return err
			}
			for k, v := range schedulesDefaults {
				if _, exists := body[k]; !exists {
					body[k] = v
				}
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/system/reboot-schedules", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemSchedulesUpdateCmd := &cobra.Command{
		Use:   "update ID",
		Short: "更新计划任务",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, schedulesFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/system/reboot-schedules/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	toggleFieldMap := map[string]string{"enabled": "enabled"}
	systemSchedulesToggleCmd := &cobra.Command{
		Use:   "toggle ID",
		Short: "切换计划任务启用状态",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, toggleFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Patch(cliapp.APIBase+"/system/reboot-schedules/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemSchedulesDeleteCmd := &cobra.Command{
		Use:     "delete ID",
		Aliases: []string{"rm"},
		Short:   "删除计划任务",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			if err := cliapp.ConfirmDelete(app.Stdout, app.Stderr, "schedule", args[0], yes); err != nil {
				return err
			}
			raw, err := app.APIClient.Delete(cliapp.APIBase + "/system/reboot-schedules/" + args[0])
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	systemSchedulesDeleteCmd.Flags().BoolP("yes", "y", false, "跳过确认提示")

	systemRemoteAccessCmd := &cobra.Command{Use: "remote-access", Short: "远程访问配置"}

	systemRemoteAccessGetCmd := &cobra.Command{
		Use:   "get",
		Short: "获取远程访问配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			app.DefaultColumns = []string{"id", "open_sshd", "sshd_port", "open_telnetd", "open_wanweb", "http_port", "https_port", "force_https"}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/system/remote-access", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	remoteAccessFieldMap := map[string]string{
		"telnet":      "open_telnetd",
		"wan-web":     "open_wanweb",
		"ssh":         "open_sshd",
		"ssh-port":    "sshd_port",
		"http-port":   "http_port",
		"https-port":  "https_port",
		"force-https": "force_https",
	}
	systemRemoteAccessSetCmd := &cobra.Command{
		Use:   "set",
		Short: "更新远程访问配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, remoteAccessFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/system/remote-access", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemVRRPCmd := &cobra.Command{Use: "vrrp", Short: "VRRP 配置"}

	systemVRRPGetCmd := &cobra.Command{
		Use:   "get",
		Short: "查看 VRRP 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			app.DefaultColumns = []string{"enabled", "type", "prio", "gateway", "remote_addr", "interfaces", "virtual_ips", "auto_sync"}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/system/vrrp/config", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	vrrpFieldMap := map[string]string{
		"type":        "type",
		"priority":    "prio",
		"gateway":     "gateway",
		"remote-addr": "remote_addr",
		"enabled":     "enabled",
	}
	systemVRRPSetCmd := &cobra.Command{
		Use:   "set",
		Short: "修改 VRRP 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, vrrpFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/system/vrrp/config", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemVRRPStartCmd := &cobra.Command{
		Use:   "start",
		Short: "启动 VRRP",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/system/vrrp:start", map[string]string{})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemVRRPStopCmd := &cobra.Command{
		Use:   "stop",
		Short: "停止 VRRP",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/system/vrrp:stop", map[string]string{})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemALGCmd := &cobra.Command{Use: "alg", Short: "ALG 配置"}

	systemALGGetCmd := &cobra.Command{
		Use:   "get",
		Short: "查看 ALG 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/system/alg", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	algFieldMap := map[string]string{
		"ftp":        "support_ftp",
		"tftp":       "support_tftp",
		"sip":        "support_sip",
		"ftp-ports":  "ftp_ports",
		"sip-ports":  "sip_ports",
		"tftp-ports": "tftp_ports",
	}
	systemALGSetCmd := &cobra.Command{
		Use:   "set",
		Short: "修改 ALG 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, algFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/system/alg", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemKernelCmd := &cobra.Command{Use: "kernel", Short: "内核参数"}

	systemKernelGetCmd := &cobra.Command{
		Use:   "get",
		Short: "获取内核参数",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			app.DefaultColumns = []string{"id", "bbr", "syn_recv_timeout", "established_timeout", "close_timeout", "fin_wait_timeout", "udp_timeout", "icmp_timeout"}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/system/kernel-params", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	kernelFieldMap := map[string]string{
		"bbr":                 "bbr",
		"syn-recv-timeout":    "syn_recv_timeout",
		"established-timeout": "established_timeout",
	}
	systemKernelSetCmd := &cobra.Command{
		Use:   "set",
		Short: "更新内核参数",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, kernelFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/system/kernel-params", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemCPUFreqCmd := &cobra.Command{Use: "cpufreq", Short: "CPU 频率配置"}

	systemCPUFreqGetCmd := &cobra.Command{
		Use:   "get",
		Short: "获取 CPU 频率配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/system/cpufreq", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	cpufreqFieldMap := map[string]string{
		"mode":  "mode",
		"turbo": "turbo",
	}
	systemCPUFreqSetCmd := &cobra.Command{
		Use:   "set",
		Short: "更新 CPU 频率",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, cpufreqFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/system/cpufreq", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemCPUFreqModeSetCmd := &cobra.Command{
		Use:   "mode-set",
		Short: "设置 CPU 频率模式",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, cpufreqFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/system/cpufreq/mode", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	systemWebPasswdCmd := &cobra.Command{Use: "web-passwd", Short: "Web 密码管理"}

	systemWebPasswdResetCmd := &cobra.Command{
		Use:   "reset",
		Short: "通过 SSH 重置 Web 密码",
		Long: `Connects to the router via SSH, selects option 7 (恢复WEB管理密码),
confirms, and returns the new credentials.

SSH credentials are resolved in order:
  1. --ssh-user / --ssh-password / --ssh-port flags
  2. Saved config (~/.ikuai-cli/config.json)
  3. Interactive prompt`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireURL(); err != nil {
				return err
			}

			skipConfirm, _ := cmd.Flags().GetBool("yes")
			saveFlag, _ := cmd.Flags().GetBool("save")

			host, err := hostFromURL(app.Session.BaseURL)
			if err != nil {
				return fmt.Errorf("无法从 URL 解析主机名 %q: %w", app.Session.BaseURL, err)
			}

			sshUser, _ := cmd.Flags().GetString("ssh-user")
			sshPassword, _ := cmd.Flags().GetString("ssh-password")
			sshPort, _ := cmd.Flags().GetInt("ssh-port")

			if sshUser == "" && app.Session.SSHUser != "" {
				sshUser = app.Session.SSHUser
			}
			if sshPassword == "" && app.Session.SSHPassword != "" {
				sshPassword = app.Session.SSHPassword
			}
			if sshPort == 22 && app.Session.SSHPort != 0 {
				sshPort = app.Session.SSHPort
			}

			if sshUser == "" || sshPassword == "" {
				if !term.IsTerminal(int(os.Stdin.Fd())) {
					return &cliapp.ValidationError{Message: "非交互模式下必须指定 --ssh-user 和 --ssh-password"}
				}
				if sshUser == "" {
					sshUser = prompt("SSH 用户名: ")
				}
				if sshPassword == "" {
					sshPassword = promptPassword("SSH 密码: ")
				}
			}

			if !skipConfirm {
				fmt.Printf("Reset Web admin password on %s via SSH as %s? [y/N] ", host, sshUser)
				reader := bufio.NewReader(os.Stdin)
				ans, _ := reader.ReadString('\n')
				if !strings.HasPrefix(strings.TrimSpace(strings.ToLower(ans)), "y") {
					fmt.Println("已取消。")
					return nil
				}
			}

			username, passwd, err := ikuaissh.ResetWebPasswd(host, sshUser, sshPassword, sshPort)
			if err != nil {
				return err
			}

			if saveFlag {
				if err := session.SaveSSHCreds(sshUser, sshPassword, sshPort); err != nil {
					fmt.Fprintln(os.Stderr, "警告：无法保存 SSH 凭据:", err)
				}
			}

			app.PrintJSON(map[string]interface{}{
				"code":    0,
				"message": "Web 管理密码重置成功",
				"results": map[string]string{
					"username": username,
					"password": passwd,
				},
			})
			return nil
		},
	}

	systemCmd.AddCommand(systemGetCmd, systemSetCmd, systemNTPSyncCmd)

	systemCmd.AddCommand(systemSchedulesCmd)
	systemSchedulesCmd.AddCommand(
		systemSchedulesListCmd,
		systemSchedulesCreateCmd,
		systemSchedulesUpdateCmd,
		systemSchedulesToggleCmd,
		systemSchedulesDeleteCmd,
	)
	cliapp.AddListFlags(systemSchedulesListCmd)
	for _, c := range []*cobra.Command{
		systemSchedulesCreateCmd, systemSchedulesUpdateCmd, systemSchedulesToggleCmd,
	} {
		c.Flags().String("data", "{}", "JSON 数据体")
	}
	cliapp.AddEnabledFlag(systemSchedulesToggleCmd)
	for _, c := range []*cobra.Command{systemSchedulesCreateCmd, systemSchedulesUpdateCmd} {
		c.Flags().String("name", "", "计划任务名称 (tagname)")
		c.Flags().String("event", "", "事件类型 (reboot=重启/poweroff=关机)")
		c.Flags().String("time", "", "计划时间 (HH:MM)")
		c.Flags().String("strategy", "", "计划策略 (week=周/month=月/day=天/once=单次)")
		c.Flags().String("cycle-time", "", "周期天数（如每周填 7）")
		c.Flags().String("comment", "", "备注/注释")
		cliapp.AddEnabledFlag(c)
	}

	systemCmd.AddCommand(
		systemRemoteAccessCmd,
		systemVRRPCmd,
		systemALGCmd,
		systemKernelCmd,
		systemCPUFreqCmd,
		systemWebPasswdCmd,
	)

	systemRemoteAccessCmd.AddCommand(systemRemoteAccessGetCmd, systemRemoteAccessSetCmd)
	systemVRRPCmd.AddCommand(systemVRRPGetCmd, systemVRRPSetCmd, systemVRRPStartCmd, systemVRRPStopCmd)
	systemALGCmd.AddCommand(systemALGGetCmd, systemALGSetCmd)
	systemKernelCmd.AddCommand(systemKernelGetCmd, systemKernelSetCmd)
	systemCPUFreqCmd.AddCommand(systemCPUFreqGetCmd, systemCPUFreqSetCmd, systemCPUFreqModeSetCmd)
	systemWebPasswdCmd.AddCommand(systemWebPasswdResetCmd)

	for _, c := range []*cobra.Command{
		systemSetCmd, systemRemoteAccessSetCmd, systemVRRPSetCmd,
		systemALGSetCmd, systemKernelSetCmd, systemCPUFreqSetCmd, systemCPUFreqModeSetCmd,
	} {
		c.Flags().String("data", "{}", "JSON 数据体")
	}

	// system set semantic flags
	systemSetCmd.Flags().String("hostname", "", "路由器主机名")
	systemSetCmd.Flags().String("language", "", "界面语言")
	systemSetCmd.Flags().String("time-zone", "", "时区")

	// remote-access set semantic flags
	systemRemoteAccessSetCmd.Flags().String("telnet", "", "开启 Telnet (yes/no)")
	systemRemoteAccessSetCmd.Flags().String("wan-web", "", "开启 WAN Web 访问 (yes/no)")
	systemRemoteAccessSetCmd.Flags().String("ssh", "", "开启 SSH (yes/no)")
	systemRemoteAccessSetCmd.Flags().String("ssh-port", "", "SSH 端口")
	systemRemoteAccessSetCmd.Flags().String("http-port", "", "HTTP 端口")
	systemRemoteAccessSetCmd.Flags().String("https-port", "", "HTTPS 端口")
	systemRemoteAccessSetCmd.Flags().String("force-https", "", "强制 HTTPS (yes/no)")

	// vrrp set semantic flags
	systemVRRPSetCmd.Flags().String("type", "", "VRRP 类型")
	systemVRRPSetCmd.Flags().String("priority", "", "VRRP 优先级")
	systemVRRPSetCmd.Flags().String("gateway", "", "网关地址")
	systemVRRPSetCmd.Flags().String("remote-addr", "", "远程地址")
	cliapp.AddEnabledFlag(systemVRRPSetCmd)

	// alg set semantic flags
	systemALGSetCmd.Flags().String("ftp", "", "FTP ALG 支持 (yes/no)")
	systemALGSetCmd.Flags().String("tftp", "", "TFTP ALG 支持 (yes/no)")
	systemALGSetCmd.Flags().String("sip", "", "SIP ALG 支持 (yes/no)")
	systemALGSetCmd.Flags().String("ftp-ports", "", "FTP 端口")
	systemALGSetCmd.Flags().String("sip-ports", "", "SIP 端口")
	systemALGSetCmd.Flags().String("tftp-ports", "", "TFTP 端口")

	// kernel set semantic flags
	systemKernelSetCmd.Flags().String("bbr", "", "启用 BBR (yes/no)")
	systemKernelSetCmd.Flags().String("syn-recv-timeout", "", "SYN 接收超时")
	systemKernelSetCmd.Flags().String("established-timeout", "", "已建立连接超时")

	// cpufreq set semantic flags
	systemCPUFreqSetCmd.Flags().String("mode", "", "CPU 频率模式")
	systemCPUFreqSetCmd.Flags().String("turbo", "", "睿频加速 (yes/no)")

	// cpufreq mode-set semantic flags
	systemCPUFreqModeSetCmd.Flags().String("mode", "", "CPU 频率模式")
	systemCPUFreqModeSetCmd.Flags().String("turbo", "", "睿频加速 (yes/no)")

	systemWebPasswdResetCmd.Flags().String("ssh-user", "", "SSH 用户名")
	systemWebPasswdResetCmd.Flags().String("ssh-password", "", "SSH 密码")
	systemWebPasswdResetCmd.Flags().Int("ssh-port", 22, "SSH 端口")
	systemWebPasswdResetCmd.Flags().Bool("save", false, "保存 SSH 凭据到会话文件")
	systemWebPasswdResetCmd.Flags().BoolP("yes", "y", false, "跳过确认提示")

	return systemCmd
}

func hostFromURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL, err
	}
	if u.Hostname() != "" {
		return u.Hostname(), nil
	}
	return rawURL, nil
}

func prompt(label string) string {
	fmt.Print(label)
	reader := bufio.NewReader(os.Stdin)
	s, _ := reader.ReadString('\n')
	return strings.TrimSpace(s)
}

func promptPassword(label string) string {
	fmt.Print(label)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return ""
	}
	return string(b)
}
