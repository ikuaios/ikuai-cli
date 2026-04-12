package authserver

import (
	"github.com/ikuaios/ikuai-cli/internal/cliapp"
	"github.com/spf13/cobra"
)

var authServerFieldMap = map[string]string{
	"enabled":         "enabled",
	"max-time":        "max_time",
	"idle-time":       "idle_time",
	"user-auth":       "user_auth",
	"coupon-auth":     "coupon_auth",
	"phone-auth":      "phone_auth",
	"static-pwd":      "static_pwd",
	"nopasswd":        "nopasswd",
	"weixin":          "weixin",
	"interface":       "interface",
	"passwd":          "passwd",
	"whitelist":       "whitelist",
	"whitelist-https": "whitelist_https",
	"whiteip":         "whiteip",
	"noauth-mac":      "noauth_mac",
	"radius-ip":       "radius_ip",
	"radius-key":      "radius_key",
	"https-redirect":  "https_redirect",
}

func New(app *cliapp.Runtime) *cobra.Command {
	authServerCmd := &cobra.Command{
		Use:   "auth-server",
		Short: "Web 认证服务器",
	}

	authServerGetCmd := &cobra.Command{
		Use:   "get",
		Short: "获取 Web 认证配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/auth/web/services", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	authServerSetCmd := &cobra.Command{
		Use:   "set",
		Short: "更新 Web 认证配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, authServerFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/auth/web/services", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	authServerSetCmd.Flags().String("data", "{}", "JSON 数据体")
	authServerSetCmd.Flags().String("enabled", "", "是否启用服务 (yes/no)")
	authServerSetCmd.Flags().String("max-time", "", "重新认证超时（分钟，0=不限）")
	authServerSetCmd.Flags().String("idle-time", "", "空闲超时（秒，0=不限）")
	authServerSetCmd.Flags().String("user-auth", "", "用户名/密码认证 (0/1)")
	authServerSetCmd.Flags().String("coupon-auth", "", "优惠券认证 (0/1)")
	authServerSetCmd.Flags().String("phone-auth", "", "手机认证 (0/1)")
	authServerSetCmd.Flags().String("static-pwd", "", "静态密码认证 (0/1)")
	authServerSetCmd.Flags().String("nopasswd", "", "一键免密认证 (0/1)")
	authServerSetCmd.Flags().String("weixin", "", "微信认证 (0/1)")
	authServerSetCmd.Flags().String("interface", "", "认证接口")
	authServerSetCmd.Flags().String("passwd", "", "静态密码（MD5）")
	authServerSetCmd.Flags().String("whitelist", "", "HTTP 白名单域名（逗号分隔）")
	authServerSetCmd.Flags().String("whitelist-https", "", "HTTPS 白名单域名（逗号分隔）")
	authServerSetCmd.Flags().String("whiteip", "", "白名单 IP（逗号分隔）")
	authServerSetCmd.Flags().String("noauth-mac", "", "免认证 MAC 地址（逗号分隔）")
	authServerSetCmd.Flags().String("radius-ip", "", "RADIUS 服务器 IP")
	authServerSetCmd.Flags().String("radius-key", "", "RADIUS 共享密钥")
	authServerSetCmd.Flags().String("https-redirect", "", "HTTPS redirect to portal (0/1)")

	authServerCmd.AddCommand(authServerGetCmd, authServerSetCmd)
	return authServerCmd
}
