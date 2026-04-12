package monitor

import (
	"fmt"

	"github.com/ikuaios/ikuai-cli/internal/cliapp"
	"github.com/spf13/cobra"
)

func New(app *cliapp.Runtime) *cobra.Command {
	monitorCmd := &cobra.Command{
		Use:   "monitor",
		Short: "系统监控",
		Long:  `实时系统监控：CPU、内存、接口、在线客户端、协议和流量统计。`,
		Example: `  ikuai-cli monitor system
  ikuai-cli monitor cpu
  ikuai-cli monitor memory
  ikuai-cli monitor clients-online`,
	}

	monitorCmd.AddCommand(simpleGetCmd(app, "system", "系统概览", "/monitoring/system"))
	monitorCmd.AddCommand(loadCmd(app, "cpu", "CPU 负载历史", "/monitoring/cpu"))
	monitorCmd.AddCommand(loadCmd(app, "memory", "内存使用历史", "/monitoring/memory"))
	monitorCmd.AddCommand(loadCmd(app, "disk", "磁盘使用历史", "/monitoring/disk"))
	monitorCmd.AddCommand(loadCmd(app, "temp", "CPU 温度历史", "/monitoring/cputemp"))
	monitorCmd.AddCommand(loadCmd(app, "terminals", "终端数量历史", "/monitoring/terminals"))
	monitorCmd.AddCommand(loadCmd(app, "connections", "连接数历史", "/monitoring/connections"))
	monitorCmd.AddCommand(loadCmd(app, "network-load", "网络负载历史", "/monitoring/network"))
	monitorCmd.AddCommand(simpleGetCmd(app, "downstream", "下行流量", "/monitoring/downstream"))

	for _, c := range []*cobra.Command{
		pagedCmd(app, "clients-online", "在线 IPv4 客户端", "/monitoring/clients-online"),
		pagedCmd(app, "clients-offline", "离线 IPv4 客户端", "/monitoring/clients-offline"),
		pagedCmd(app, "clients-ip6-online", "在线 IPv6 客户端", "/monitoring/clients-ip6-online"),
		pagedCmd(app, "clients-ip6-offline", "离线 IPv6 客户端", "/monitoring/clients-ip6-offline"),
		pagedCmd(app, "traffic-summary", "客户端流量汇总", "/monitoring/clients-traffic-summary"),
		monitorTrafficLoadCmd(app),
		monitorClientProtocolsCmd(app),
		monitorClientProtocolsHistoryCmd(app),
		monitorClientAppProtocolsCmd(app),
		monitorAppTrafficSummaryCmd(app),
		simpleGetCmd(app, "protocols", "协议分布", "/monitoring/protocols"),
		simpleGetCmd(app, "protocols-history", "协议历史", "/monitoring/protocols/history-load"),
		monitorAppProtocolsLoadCmd(app),
		monitorAppProtocolsHistoryCmd(app),
		monitorAppProtocolsTerminalsCmd(app),
		simpleGetCmd(app, "interfaces", "WAN 接口状态", "/monitoring/interfaces-status"),
		simpleGetCmd(app, "interfaces-traffic", "各接口流量", "/monitoring/interfaces-traffic"),
		simpleGetCmd(app, "interfaces-config", "接口配置", "/monitoring/interfaces-config"),
		simpleGetCmd(app, "interfaces-physical", "物理网卡信息", "/monitoring/interfaces-physical"),
		simpleGetCmd(app, "interfaces-traffic-v6", "IPv6 接口流量", "/monitoring/interfaces-traffic-v6"),
		simpleGetCmd(app, "wireless-stats", "无线统计", "/monitoring/wireless-statistics"),
		simpleGetCmd(app, "wireless-score", "无线质量评分", "/monitoring/wireless-score"),
		simpleGetCmd(app, "wireless-traffic", "各 AP 流量", "/monitoring/wireless-traffic"),
		simpleGetCmd(app, "ssid-clients", "SSID 客户端分布", "/monitoring/ssid-clients"),
		simpleGetCmd(app, "channel-clients", "信道客户端分布", "/monitoring/channel-clients"),
		simpleGetCmd(app, "cameras", "IP 摄像头列表", "/monitoring/cameras"),
		simpleGetCmd(app, "flow-shunting", "流量分流", "/monitoring/flow-shunting"),
		simpleGetCmd(app, "switch", "交换机端口监控", "/monitoring/switch"),
	} {
		monitorCmd.AddCommand(c)
	}

	return monitorCmd
}

// loadCmd creates a monitor command for load-type endpoints that support
// --time-range and --aggregate query parameters.
// All flags are optional; the router uses server-side defaults when omitted.
func loadCmd(app *cliapp.Runtime, use, short, apiPath string) *cobra.Command {
	c := &cobra.Command{
		Use:   use,
		Short: short,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			p := map[string]string{}
			if timeRange, _ := cmd.Flags().GetString("time-range"); timeRange != "" {
				switch timeRange {
				case "hour", "day", "week", "month":
					p["datetype"] = timeRange // API param name unchanged
				default:
					return fmt.Errorf("--time-range 必须是以下值之一: hour, day, week, month")
				}
			}
			if agg, _ := cmd.Flags().GetString("aggregate"); agg != "" {
				if agg != "avg" && agg != "max" {
					return fmt.Errorf("--aggregate 必须是以下值之一: avg, max")
				}
				p["math"] = agg // API param name unchanged
			}
			if len(p) == 0 {
				p = nil
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+apiPath, p)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	c.Flags().String("time-range", "", "时间范围: hour(小时), day(天), week(周), month(月)")
	c.Flags().String("aggregate", "", "聚合方式: avg(平均), max(最大)")
	return c
}

func simpleGetCmd(app *cliapp.Runtime, use, short, apiPath string) *cobra.Command {
	return simpleGetWithParamsCmd(app, use, short, apiPath, nil)
}

func simpleGetWithParamsCmd(app *cliapp.Runtime, use, short, apiPath string, params map[string]string) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+apiPath, params)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
}

func pagedCmd(app *cliapp.Runtime, use, short, apiPath string) *cobra.Command {
	c := &cobra.Command{
		Use:   use,
		Short: short,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+apiPath,
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	cliapp.AddListFlags(c)
	return c
}

func monitorTrafficLoadCmd(app *cliapp.Runtime) *cobra.Command {
	c := &cobra.Command{
		Use:   "traffic-load",
		Short: "单客户端 5 分钟流量负载（需指定 IP 和 MAC）",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			ip, _ := cmd.Flags().GetString("ip")
			mac, _ := cmd.Flags().GetString("mac")
			if ip == "" || mac == "" {
				return fmt.Errorf("必须同时指定 --ip 和 --mac")
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/monitoring/clients-traffic-load", map[string]string{
				"ip": ip, "mac": mac,
			})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	c.Flags().String("ip", "", "Client IP 地址 (required)")
	c.Flags().String("mac", "", "Client MAC 地址 (required)")
	_ = c.MarkFlagRequired("ip")
	_ = c.MarkFlagRequired("mac")
	return c
}

func monitorClientProtocolsCmd(app *cliapp.Runtime) *cobra.Command {
	c := &cobra.Command{
		Use:   "client-protocols",
		Short: "单客户端协议分析（需指定 IP 和 MAC）",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			ip, _ := cmd.Flags().GetString("ip")
			mac, _ := cmd.Flags().GetString("mac")
			if ip == "" || mac == "" {
				return fmt.Errorf("必须同时指定 --ip 和 --mac")
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/monitoring/clients/protocols", map[string]string{
				"ip": ip, "mac": mac,
			})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	c.Flags().String("ip", "", "Client IP 地址 (required)")
	c.Flags().String("mac", "", "Client MAC 地址 (required)")
	_ = c.MarkFlagRequired("ip")
	_ = c.MarkFlagRequired("mac")
	return c
}

func monitorClientProtocolsHistoryCmd(app *cliapp.Runtime) *cobra.Command {
	c := &cobra.Command{
		Use:   "client-protocols-history",
		Short: "单客户端协议速率历史（需指定 IP 和 MAC）",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			ip, _ := cmd.Flags().GetString("ip")
			mac, _ := cmd.Flags().GetString("mac")
			if ip == "" || mac == "" {
				return fmt.Errorf("必须同时指定 --ip 和 --mac")
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/monitoring/clients/protocols/history-load", map[string]string{
				"ip": ip, "mac": mac,
			})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	c.Flags().String("ip", "", "Client IP 地址 (required)")
	c.Flags().String("mac", "", "Client MAC 地址 (required)")
	_ = c.MarkFlagRequired("ip")
	_ = c.MarkFlagRequired("mac")
	return c
}

func monitorClientAppProtocolsCmd(app *cliapp.Runtime) *cobra.Command {
	c := &cobra.Command{
		Use:   "client-app-protocols",
		Short: "单客户端应用协议速率（需指定 IP 和 MAC）",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			ip, _ := cmd.Flags().GetString("ip")
			mac, _ := cmd.Flags().GetString("mac")
			if ip == "" || mac == "" {
				return fmt.Errorf("必须同时指定 --ip 和 --mac")
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/monitoring/clients/app-protocols/load", map[string]string{
				"ip": ip, "mac": mac,
			})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	c.Flags().String("ip", "", "Client IP 地址 (required)")
	c.Flags().String("mac", "", "Client MAC 地址 (required)")
	_ = c.MarkFlagRequired("ip")
	_ = c.MarkFlagRequired("mac")
	return c
}

func monitorAppTrafficSummaryCmd(app *cliapp.Runtime) *cobra.Command {
	c := &cobra.Command{
		Use:   "app-traffic-summary",
		Short: "应用流量汇总",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/monitoring/app-traffic-summary",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	cliapp.AddListFlags(c)
	return c
}

func monitorAppProtocolsLoadCmd(app *cliapp.Runtime) *cobra.Command {
	c := &cobra.Command{
		Use:   "app-protocols-load",
		Short: "应用协议负载",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, _, order, orderBy := cliapp.GetListParams(cmd)
			p := map[string]string{"page": intStr(page), "page_size": intStr(pageSize)}
			if order != "" {
				p["order"] = order
			}
			if orderBy != "" {
				p["order_by"] = orderBy
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/monitoring/app-protocols/load", p)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	cliapp.AddListFlags(c)
	return c
}

func monitorAppProtocolsHistoryCmd(app *cliapp.Runtime) *cobra.Command {
	c := &cobra.Command{
		Use:   "app-protocols-history",
		Short: "应用协议速率历史（需指定 appids）",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			appids, _ := cmd.Flags().GetString("appids")
			raw, err := app.APIClient.Get(cliapp.APIBase+"/monitoring/app-protocols/history-load", map[string]string{
				"appids": appids,
			})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	c.Flags().String("appids", "", "应用协议 ID，逗号分隔（必填，如 2580003,2580004）")
	_ = c.MarkFlagRequired("appids")
	return c
}

func monitorAppProtocolsTerminalsCmd(app *cliapp.Runtime) *cobra.Command {
	c := &cobra.Command{
		Use:   "app-protocols-terminals",
		Short: "访问某应用协议的终端（需指定 appid）",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			appid, _ := cmd.Flags().GetString("appid")
			raw, err := app.APIClient.Get(cliapp.APIBase+"/monitoring/app-protocols/terminal-load", map[string]string{
				"appid": appid,
			})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	c.Flags().String("appid", "", "应用协议 ID（必填，如 2580003）")
	_ = c.MarkFlagRequired("appid")
	return c
}

func intStr(n int) string {
	return fmt.Sprint(n)
}
