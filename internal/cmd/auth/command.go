package auth

import (
	"github.com/ikuaios/ikuai-cli/internal/cliapp"
	"github.com/ikuaios/ikuai-cli/internal/session"
	"github.com/spf13/cobra"
)

func New(app *cliapp.Runtime) *cobra.Command {
	authCmd := &cobra.Command{
		Use:   "auth",
		Short: "身份认证",
		Long:  `管理 iKuai 路由器 API 的身份认证凭据。`,
		Example: `  ikuai-cli auth set-url https://192.168.9.1
  ikuai-cli auth set-token MGFjYzg1ZjMt...
  ikuai-cli auth status
  ikuai-cli auth clear`,
	}

	authSetURLCmd := &cobra.Command{
		Use:   "set-url [URL]",
		Short: "设置路由器地址",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			urlVal, _ := cmd.Flags().GetString("url")
			if len(args) > 0 && urlVal == "" {
				urlVal = args[0]
			}
			if urlVal == "" {
				return &cliapp.ValidationError{Message: "必须指定 URL: 使用 --url 参数或作为位置参数传入"}
			}
			if err := session.SaveBaseURL(urlVal); err != nil {
				return err
			}
			app.PrintJSON(map[string]string{
				"message":  "地址已保存",
				"base_url": urlVal,
			})
			return nil
		},
	}
	authSetURLCmd.Flags().String("url", "", "路由器地址（如 https://192.168.9.1）")

	authSetTokenCmd := &cobra.Command{
		Use:   "set-token [TOKEN]",
		Short: "设置 API 令牌",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tokenVal, _ := cmd.Flags().GetString("token")
			if len(args) > 0 && tokenVal == "" {
				tokenVal = args[0]
			}
			if tokenVal == "" {
				return &cliapp.ValidationError{Message: "必须指定 TOKEN: 使用 --token 参数或作为位置参数传入"}
			}
			if err := session.SaveToken(tokenVal); err != nil {
				return err
			}
			app.PrintJSON(map[string]string{
				"message": "令牌已保存",
			})
			return nil
		},
	}
	authSetTokenCmd.Flags().String("token", "", "API 令牌")

	authClearCmd := &cobra.Command{
		Use:   "clear",
		Short: "清除已保存的地址和令牌（SSH 凭据保留）",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := session.Clear(); err != nil {
				return err
			}
			app.PrintJSON(map[string]string{
				"message": "已清除",
			})
			return nil
		},
	}

	authStatusCmd := &cobra.Command{
		Use:   "status",
		Short: "显示会话信息",
		RunE: func(cmd *cobra.Command, args []string) error {
			app.PrintJSON(map[string]string{
				"base_url": app.Session.BaseURL,
				"source":   app.CredSource,
			})
			return nil
		},
	}

	authCmd.AddCommand(authSetURLCmd, authSetTokenCmd, authClearCmd, authStatusCmd)
	return authCmd
}
