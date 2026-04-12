package advanced

import (
	"encoding/json"

	"github.com/ikuaios/ikuai-cli/internal/cliapp"
	"github.com/spf13/cobra"
)

// ---------- field maps ----------

var ftpFieldMap = map[string]string{
	"name":       "tagname",
	"username":   "username",
	"password":   "passwd",
	"permission": "permission",
	"home-dir":   "home_dir",
	"upload":     "upload",
	"download":   "download",
	"enabled":    "enabled",
}

var httpFieldMap = map[string]string{
	"name":        "tagname",
	"port":        "http_port",
	"server-name": "server_name",
	"ssl":         "ssl_on",
	"autoindex":   "autoindex",
	"download":    "download",
	"home-dir":    "home_dir",
	"enabled":     "enabled",
}

var sambaFieldMap = map[string]string{
	"name":       "tagname",
	"username":   "username",
	"password":   "passwd",
	"permission": "perm",
	"guest":      "guest",
	"enabled":    "enabled",
}

// Config fieldMaps for service config-set commands.
var ftpConfigFieldMap = map[string]string{
	"open-ftp":   "open_ftp",
	"ftp-port":   "ftp_port",
	"ftp-access": "ftp_access",
}

var sambaConfigFieldMap = map[string]string{
	"enabled":   "enabled",
	"workgroup": "workgroup",
	"wsdd2":     "wsdd2",
	"access":    "access",
}

var snmpdFieldMap = map[string]string{
	"listen-port": "listen_port",
	"version":     "version",
	"community":   "community",
	"username":    "username",
	"enabled":     "enabled",
}

// ---------- flag adders ----------

func addFTPFlags(cmd *cobra.Command) {
	cmd.Flags().String("name", "", "账号名称 (tagname)")
	cmd.Flags().String("username", "", "FTP 用户名")
	cmd.Flags().String("password", "", "FTP 密码")
	cmd.Flags().String("permission", "", "权限级别")
	cmd.Flags().String("home-dir", "", "主目录")
	cmd.Flags().String("upload", "", "上传带宽限制")
	cmd.Flags().String("download", "", "下载带宽限制")
	cliapp.AddEnabledFlag(cmd)
}

func addHTTPFlags(cmd *cobra.Command) {
	cmd.Flags().String("name", "", "账号名称 (tagname)")
	cmd.Flags().String("port", "", "HTTP 监听端口")
	cmd.Flags().String("server-name", "", "服务器名称")
	cmd.Flags().String("ssl", "", "SSL 开关 (on/off)")
	cmd.Flags().String("autoindex", "", "启用目录列表")
	cmd.Flags().String("download", "", "下载带宽限制")
	cmd.Flags().String("home-dir", "", "主目录")
	cliapp.AddEnabledFlag(cmd)
}

func addSambaFlags(cmd *cobra.Command) {
	cmd.Flags().String("name", "", "账号名称 (tagname)")
	cmd.Flags().String("username", "", "Samba 用户名")
	cmd.Flags().String("password", "", "Samba 密码")
	cmd.Flags().String("permission", "", "权限级别")
	cmd.Flags().String("guest", "", "匿名访问 (yes/no)")
	cliapp.AddEnabledFlag(cmd)
}

func addFTPConfigFlags(cmd *cobra.Command) {
	cmd.Flags().String("open-ftp", "", "FTP 服务开关 (0=关闭, 1=开启)")
	cmd.Flags().String("ftp-port", "", "FTP 端口 (1-65535)")
	cmd.Flags().String("ftp-access", "", "广域网访问 (0=禁止, 1=允许)")
}

func addSambaConfigFlags(cmd *cobra.Command) {
	cmd.Flags().String("enabled", "", "是否启用服务 (yes/no)")
	cmd.Flags().String("workgroup", "", "工作组名称")
	cmd.Flags().String("wsdd2", "", "网络发现功能 (0=关闭, 1=开启)")
	cmd.Flags().String("access", "", "广域网访问 (0=禁止, 1=允许)")
}

func addSNMPDFlags(cmd *cobra.Command) {
	cmd.Flags().String("listen-port", "", "SNMPD listen port")
	cmd.Flags().String("version", "", "SNMP version")
	cmd.Flags().String("community", "", "SNMP community string")
	cmd.Flags().String("username", "", "SNMP username")
	cliapp.AddEnabledFlag(cmd)
}

// ---------- top-level command ----------

func New(app *cliapp.Runtime) *cobra.Command {
	advancedCmd := &cobra.Command{
		Use:   "advanced",
		Short: "高级服务",
	}

	advancedCmd.AddCommand(userGroup(app, "http", "HTTP 服务用户管理", "advanced-service/http-users", "", "", addHTTPFlags, httpFieldMap))
	advancedCmd.AddCommand(serviceGroup(app, "ftp", "FTP 服务器管理", "advanced-service/ftp-config", "advanced-service/ftp-users", addFTPFlags, ftpFieldMap, addFTPConfigFlags, ftpConfigFieldMap))
	advancedCmd.AddCommand(serviceGroup(app, "samba", "Samba 共享管理", "advanced-service/samba-config", "advanced-service/samba-users", addSambaFlags, sambaFieldMap, addSambaConfigFlags, sambaConfigFieldMap))
	advancedCmd.AddCommand(snmpdGroup(app))
	return advancedCmd
}

func userGroup(app *cliapp.Runtime, use, short, userAPIPath, configGetPath, configSetPath string, addFlags func(*cobra.Command), fieldMap map[string]string) *cobra.Command {
	return userGroupWithConfig(app, use, short, userAPIPath, configGetPath, configSetPath, addFlags, fieldMap, nil, nil)
}

func userGroupWithConfig(app *cliapp.Runtime, use, short, userAPIPath, configGetPath, configSetPath string, addFlags func(*cobra.Command), fieldMap map[string]string, cfgAddFlags func(*cobra.Command), cfgFieldMap map[string]string) *cobra.Command {
	group := &cobra.Command{Use: use, Short: short}

	if configGetPath != "" && configSetPath != "" {
		group.AddCommand(
			&cobra.Command{
				Use:   "config-get",
				Short: "获取" + use + "服务器配置",
				RunE: func(cmd *cobra.Command, args []string) error {
					if err := app.RequireAuth(); err != nil {
						return err
					}
					raw, err := app.APIClient.Get(cliapp.APIBase+"/"+configGetPath, nil)
					if err != nil {
						return err
					}
					app.PrintRaw(raw)
					return nil
				},
			},
			dataCmd(app, "config-set", "更新"+use+"服务器配置", cfgAddFlags, cfgFieldMap, func(body interface{}, id string) (json.RawMessage, error) {
				return app.APIClient.Put(cliapp.APIBase+"/"+configSetPath, body)
			}),
		)
	}

	listCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "列出 " + use + " 用户",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/"+userAPIPath,
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	cliapp.AddListFlags(listCmd)

	group.AddCommand(
		listCmd,
		getByIDCmd(app, "get ID", "查询"+use+"用户", "/"+userAPIPath+"/"),
		dataCmd(app, "create", "创建"+use+"用户", addFlags, fieldMap, func(body interface{}, id string) (json.RawMessage, error) {
			return app.APIClient.Post(cliapp.APIBase+"/"+userAPIPath, body)
		}),
		dataCmdWithID(app, "update ID", "更新"+use+"用户", addFlags, fieldMap, func(body interface{}, id string) (json.RawMessage, error) {
			return app.APIClient.Put(cliapp.APIBase+"/"+userAPIPath+"/"+id, body)
		}),
		dataCmdWithID(app, "toggle ID", "启用/禁用"+use+"用户", cliapp.AddEnabledFlag, map[string]string{"enabled": "enabled"}, func(body interface{}, id string) (json.RawMessage, error) {
			return app.APIClient.Patch(cliapp.APIBase+"/"+userAPIPath+"/"+id, body)
		}),
		deleteByIDCmd(app, "delete ID", "删除"+use+"用户", "/"+userAPIPath+"/"),
	)

	return group
}

func serviceGroup(app *cliapp.Runtime, use, short, configAPIPath, userAPIPath string, addFlags func(*cobra.Command), fieldMap map[string]string, configAddFlags func(*cobra.Command), configFieldMap map[string]string) *cobra.Command {
	return userGroupWithConfig(app, use, short, userAPIPath, configAPIPath, configAPIPath, addFlags, fieldMap, configAddFlags, configFieldMap)
}

func snmpdGroup(app *cliapp.Runtime) *cobra.Command {
	group := &cobra.Command{Use: "snmpd", Short: "SNMPD config"}
	group.AddCommand(
		&cobra.Command{
			Use:   "get",
			Short: "获取 SNMPD 配置",
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := app.RequireAuth(); err != nil {
					return err
				}
				raw, err := app.APIClient.Get(cliapp.APIBase+"/advanced-service/snmpd-config", nil)
				if err != nil {
					return err
				}
				app.PrintRaw(raw)
				return nil
			},
		},
		dataCmd(app, "set", "Update SNMPD configuration", addSNMPDFlags, snmpdFieldMap, func(body interface{}, id string) (json.RawMessage, error) {
			return app.APIClient.Put(cliapp.APIBase+"/advanced-service/snmpd-config", body)
		}),
	)
	return group
}

func getByIDCmd(app *cliapp.Runtime, use, short, apiPath string) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+apiPath+args[0], nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
}

func deleteByIDCmd(app *cliapp.Runtime, use, short, apiPath string) *cobra.Command {
	c := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			yes, _ := cmd.Flags().GetBool("yes")
			resource := cmd.Parent().Use
			if err := cliapp.ConfirmDelete(app.Stdout, app.Stderr, resource, args[0], yes); err != nil {
				return err
			}
			raw, err := app.APIClient.Delete(cliapp.APIBase + apiPath + args[0])
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	if use == "delete ID" {
		c.Aliases = []string{"rm"}
	}
	c.Flags().BoolP("yes", "y", false, "跳过确认提示")
	return c
}

type callWithBody func(body interface{}, id string) (json.RawMessage, error)

func dataCmd(app *cliapp.Runtime, use, short string, addFlags func(*cobra.Command), fieldMap map[string]string, fn callWithBody) *cobra.Command {
	return dataCmdImpl(app, use, short, false, addFlags, fieldMap, fn)
}

func dataCmdWithID(app *cliapp.Runtime, use, short string, addFlags func(*cobra.Command), fieldMap map[string]string, fn callWithBody) *cobra.Command {
	return dataCmdImpl(app, use, short, true, addFlags, fieldMap, fn)
}

func dataCmdImpl(app *cliapp.Runtime, use, short string, withID bool, addFlags func(*cobra.Command), fieldMap map[string]string, fn callWithBody) *cobra.Command {
	c := &cobra.Command{Use: use, Short: short}
	if use == "create" {
		c.Aliases = []string{"new"}
	}
	if withID {
		c.Args = cobra.ExactArgs(1)
	}
	c.RunE = func(cmd *cobra.Command, args []string) error {
		if err := app.RequireAuth(); err != nil {
			return err
		}
		data, _ := cmd.Flags().GetString("data")
		body, err := cliapp.MergeDataWithFlags(data, cmd, fieldMap)
		if err != nil {
			return err
		}
		id := ""
		if withID {
			id = args[0]
		}
		raw, err := fn(body, id)
		if err != nil {
			return err
		}
		app.PrintRaw(raw)
		return nil
	}
	c.Flags().String("data", "{}", "JSON 数据体 (escape hatch)")
	if addFlags != nil {
		addFlags(c)
	}
	return c
}
