package version

import (
	"github.com/ikuaios/ikuai-cli/internal/buildinfo"
	"github.com/ikuaios/ikuai-cli/internal/cliapp"
	"github.com/spf13/cobra"
)

func New(app *cliapp.Runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "显示版本信息",
		RunE: func(cmd *cobra.Command, args []string) error {
			app.PrintJSON(map[string]string{
				"name":    "ikuai-cli",
				"version": buildinfo.Version,
				"commit":  buildinfo.Commit,
				"date":    buildinfo.Date,
			})
			return nil
		},
	}
}
