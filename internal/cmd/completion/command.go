package completion

import (
	"fmt"

	"github.com/ikuaios/ikuai-cli/internal/cliapp"
	"github.com/spf13/cobra"
)

func New(app *cliapp.Runtime) *cobra.Command {
	completionCmd := &cobra.Command{
		Use:   "completion",
		Short: "生成自动补全脚本",
		Long: `生成 Shell 自动补全脚本.

支持的 Shell：
  bash
  zsh
  fish
  powershell`,
	}

	completionCmd.AddCommand(
		shellCmd(app, "bash", "生成 Bash 补全脚本", func(cmd *cobra.Command) error {
			return cmd.Root().GenBashCompletionV2(app.Stdout, true)
		}),
		shellCmd(app, "zsh", "生成 Zsh 补全脚本", func(cmd *cobra.Command) error {
			return cmd.Root().GenZshCompletion(app.Stdout)
		}),
		shellCmd(app, "fish", "生成 Fish 补全脚本", func(cmd *cobra.Command) error {
			return cmd.Root().GenFishCompletion(app.Stdout, true)
		}),
		shellCmd(app, "powershell", "生成 PowerShell 补全脚本", func(cmd *cobra.Command) error {
			return cmd.Root().GenPowerShellCompletionWithDesc(app.Stdout)
		}),
	)

	return completionCmd
}

func shellCmd(app *cliapp.Runtime, use, short string, run func(cmd *cobra.Command) error) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if app.Stdout == nil {
				return fmt.Errorf("输出流未配置")
			}
			return run(cmd)
		},
	}
}
