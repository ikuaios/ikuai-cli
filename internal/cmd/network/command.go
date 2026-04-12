package network

import (
	"encoding/json"
	"strings"

	"github.com/ikuaios/ikuai-cli/internal/cliapp"
	"github.com/spf13/cobra"
)

func New(app *cliapp.Runtime) *cobra.Command {
	networkCmd := &cobra.Command{
		Use:   "network",
		Short: "网络配置",
		Long:  `管理网络配置：DNS、DHCP、WAN/LAN 接口、VLAN、NAT/DNAT、DMZ、PPPoE 和 DNS 代理。`,
		Example: `  ikuai-cli network dns get
  ikuai-cli network dhcp list
  ikuai-cli network vlan list
  ikuai-cli network nat list`,
	}

	networkWANCmd := &cobra.Command{
		Use:   "wan",
		Short: "WAN 广域网接口配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			app.DefaultColumns = []string{"id", "tagname", "internet", "ip_mask", "gateway", "mac", "mtu", "speed", "enabled"}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/interfaces/wan-config", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkWANVLANCmd := &cobra.Command{
		Use:   "wan-vlan",
		Short: "WAN VLAN 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/interfaces/wan-vlan-config", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkLANCmd := &cobra.Command{
		Use:   "lan",
		Short: "LAN 局域网接口配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			app.DefaultColumns = []string{"id", "tagname", "ip_mask", "bandeth", "dhcp_server", "vlan"}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/interfaces/lan-config", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkPhysicalCmd := &cobra.Command{
		Use:   "physical",
		Short: "物理网卡信息",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/interfaces/physical", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDNSCmd := &cobra.Command{Use: "dns", Short: "DNS 配置"}

	networkDNSGetCmd := &cobra.Command{
		Use:   "get",
		Short: "查看 DNS 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dns/config", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	dnsSetFieldMap := map[string]string{
		"dns1": "dns1",
		"dns2": "dns2",
	}

	networkDNSSetCmd := &cobra.Command{
		Use:   "set",
		Short: "设置 DNS 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dnsSetFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/network/dns/config", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDNSStatsCmd := &cobra.Command{
		Use:   "stats",
		Short: "DNS 查询统计",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dns/stats", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDNSProxyCmd := &cobra.Command{Use: "proxy", Short: "DNS 代理规则"}

	networkDNSProxyListCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "查看 DNS 代理规则",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dns/proxy/rules",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	dnsProxyFieldMap := map[string]string{
		"domain":     "domain",
		"dns-addr":   "dns_addr",
		"src-addr":   "src_addr",
		"parse-type": "parse_type",
		"comment":    "comment",
		"enabled":    "enabled",
	}
	dnsProxyCreateDefaults := map[string]interface{}{
		"is_ipv6":  0,
		"comment":  "",
		"src_addr": "",
	}

	networkDNSProxyCreateCmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"new"},
		Short:   "创建 DNS 代理规则",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dnsProxyFieldMap)
			if err != nil {
				return err
			}
			for k, v := range dnsProxyCreateDefaults {
				if _, exists := body[k]; !exists {
					body[k] = v
				}
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/network/dns/proxy/rules", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDNSProxyUpdateCmd := &cobra.Command{
		Use:   "update ID",
		Short: "更新 DNS 代理规则",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dnsProxyFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/network/dns/proxy/rules/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDNSProxyDeleteCmd := newDeleteCmd(app, "删除 DNS 代理规则", "/network/dns/proxy/rules/")

	networkDHCPCmd := &cobra.Command{Use: "dhcp", Short: "DHCP 服务管理"}

	networkDHCPListCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "列出 DHCP 服务",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			app.DefaultColumns = []string{"id", "interface", "addr_pool", "gateway", "netmask", "dns1", "lease", "enabled"}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dhcp/services",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPGetCmd := &cobra.Command{
		Use:   "get ID",
		Short: "获取 DHCP 服务详情",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dhcp/services/"+args[0], nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	dhcpFieldMap := map[string]string{
		"name":         "tagname",
		"interface":    "interface",
		"phy-ifnames":  "phy_ifnames",
		"addr-pool":    "addr_pool",
		"exclude-pool": "exclude_pool",
		"netmask":      "netmask",
		"gateway":      "gateway",
		"dns1":         "dns1",
		"dns2":         "dns2",
		"lease":        "lease",
		"enabled":      "enabled",
	}

	networkDHCPCreateCmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"new"},
		Short:   "创建 DHCP 服务",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dhcpFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/network/dhcp/services", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPUpdateCmd := &cobra.Command{
		Use:   "update ID",
		Short: "更新 DHCP 服务",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dhcpFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/network/dhcp/services/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	toggleFieldMap := map[string]string{"enabled": "enabled"}

	networkDHCPToggleCmd := &cobra.Command{
		Use:   "toggle ID",
		Short: "切换 DHCP 服务启用状态",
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
			raw, err := app.APIClient.Patch(cliapp.APIBase+"/network/dhcp/services/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPDeleteCmd := newDeleteCmd(app, "删除 DHCP 服务", "/network/dhcp/services/")

	networkDHCPClientsCmd := &cobra.Command{
		Use:   "clients",
		Short: "DHCP 租约客户端",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dhcp/clients",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPStaticCmd := &cobra.Command{Use: "static", Short: "DHCP 静态绑定"}

	networkDHCPStaticListCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "查看 DHCP 静态绑定",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			app.DefaultColumns = []string{"id", "tagname", "ip_addr", "mac", "interface", "gateway", "hostname", "enabled"}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dhcp/static",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	dhcpStaticFieldMap := map[string]string{
		"name":      "tagname",
		"ip":        "ip_addr",
		"mac":       "mac",
		"interface": "interface",
		"gateway":   "gateway",
		"hostname":  "hostname",
		"comment":   "comment",
		"enabled":   "enabled",
	}

	networkDHCPStaticCreateCmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"new"},
		Short:   "创建静态绑定",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dhcpStaticFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/network/dhcp/static", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPStaticUpdateCmd := &cobra.Command{
		Use:   "update ID",
		Short: "更新静态绑定",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dhcpStaticFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/network/dhcp/static/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPStaticToggleCmd := &cobra.Command{
		Use:   "toggle ID",
		Short: "切换静态绑定启用状态",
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
			raw, err := app.APIClient.Patch(cliapp.APIBase+"/network/dhcp/static/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPStaticDeleteCmd := newDeleteCmd(app, "删除静态绑定", "/network/dhcp/static/")

	networkDHCPAccessModeCmd := &cobra.Command{Use: "access-mode", Short: "DHCP 访问控制模式"}

	networkDHCPAccessModeGetCmd := &cobra.Command{
		Use:   "get",
		Short: "查看 DHCP 访问控制模式",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dhcp/access-control/mode", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	dhcpAccessModeFieldMap := map[string]string{"mode": "mode"}
	networkDHCPAccessModeSetCmd := &cobra.Command{
		Use:   "set",
		Short: "设置 DHCP 访问控制模式",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dhcpAccessModeFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/network/dhcp/access-control/mode", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPAccessRuleCmd := &cobra.Command{Use: "access-rule", Short: "DHCP 访问控制规则"}

	networkDHCPAccessRulesCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "查看 DHCP 访问控制规则",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dhcp/access-control/rules",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	dhcpAccessRuleFieldMap := map[string]string{
		"name":    "tagname",
		"mac":     "mac",
		"comment": "comment",
		"enabled": "enabled",
	}
	networkDHCPAccessRuleCreateCmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"new"},
		Short:   "创建 DHCP 访问规则",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dhcpAccessRuleFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/network/dhcp/access-control/rules", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPAccessRuleDeleteCmd := newDeleteCmd(app, "删除 DHCP 访问规则", "/network/dhcp/access-control/rules/")

	networkDHCPRestartCmd := &cobra.Command{
		Use:   "restart",
		Short: "重启 DHCP 服务",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/network/dhcp/services:restart", map[string]string{})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPStartCmd := &cobra.Command{
		Use:   "start",
		Short: "启动 DHCP 服务",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/network/dhcp/services:start", map[string]string{})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCPStopCmd := &cobra.Command{
		Use:   "stop",
		Short: "停止 DHCP 服务",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/network/dhcp/services:stop", map[string]string{})
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCP6Cmd := &cobra.Command{Use: "dhcp6", Short: "DHCPv6 管理"}

	networkDHCP6ClientsCmd := &cobra.Command{
		Use:   "clients",
		Short: "DHCPv6 租约客户端",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dhcp6/clients",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCP6AccessModeCmd := &cobra.Command{Use: "access-mode", Short: "DHCPv6 访问控制模式"}

	networkDHCP6AccessModeGetCmd := &cobra.Command{
		Use:   "get",
		Short: "查看 DHCPv6 访问控制模式",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dhcp6/access-control/mode", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	dhcp6AccessModeFieldMap := map[string]string{"mode": "mode"}
	networkDHCP6AccessModeSetCmd := &cobra.Command{
		Use:   "set",
		Short: "设置 DHCPv6 访问控制模式",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dhcp6AccessModeFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/network/dhcp6/access-control/mode", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCP6AccessRuleCmd := &cobra.Command{Use: "access-rule", Short: "DHCPv6 访问控制规则"}

	networkDHCP6AccessRulesCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "查看 DHCPv6 访问控制规则",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/dhcp6/access-control/rules",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	dhcp6AccessRuleFieldMap := map[string]string{
		"name":    "tagname",
		"mac":     "mac",
		"comment": "comment",
		"enabled": "enabled",
	}
	networkDHCP6AccessRuleCreateCmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"new"},
		Short:   "创建 DHCPv6 访问规则",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dhcp6AccessRuleFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/network/dhcp6/access-control/rules", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCP6AccessRuleUpdateCmd := &cobra.Command{
		Use:   "update ID",
		Short: "更新 DHCPv6 访问规则",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, dhcp6AccessRuleFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/network/dhcp6/access-control/rules/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCP6AccessRuleToggleCmd := &cobra.Command{
		Use:   "toggle ID",
		Short: "切换 DHCPv6 规则启用状态",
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
			raw, err := app.APIClient.Patch(cliapp.APIBase+"/network/dhcp6/access-control/rules/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkDHCP6AccessRuleDeleteCmd := newDeleteCmd(app, "删除 DHCPv6 访问规则", "/network/dhcp6/access-control/rules/")

	networkVLANCmd := &cobra.Command{Use: "vlan", Short: "VLAN 管理"}

	networkVLANListCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "列出 VLAN",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			app.DefaultColumns = []string{"id", "vlan_name", "vlan_id", "interface", "ip_addr", "netmask", "enabled"}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/vlan",
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	vlanFieldMap := map[string]string{
		"name":      "vlan_name",
		"vlan-id":   "vlan_id",
		"interface": "interface",
		"ip":        "ip_addr",
		"netmask":   "netmask",
		"mac":       "mac",
		"comment":   "comment",
		"enabled":   "enabled",
	}

	networkVLANCreateCmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"new"},
		Short:   "创建 VLAN",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, vlanFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Post(cliapp.APIBase+"/network/vlan", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkVLANUpdateCmd := &cobra.Command{
		Use:   "update ID",
		Short: "更新 VLAN",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, vlanFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/network/vlan/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkVLANToggleCmd := &cobra.Command{
		Use:   "toggle ID",
		Short: "切换 VLAN 启用状态",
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
			raw, err := app.APIClient.Patch(cliapp.APIBase+"/network/vlan/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkVLANDeleteCmd := newDeleteCmd(app, "删除 VLAN", "/network/vlan/")

	networkPPPoECmd := &cobra.Command{Use: "pppoe", Short: "PPPoE 服务器配置"}

	networkPPPoEGetCmd := &cobra.Command{
		Use:   "get",
		Short: "获取 PPPoE 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			raw, err := app.APIClient.Get(cliapp.APIBase+"/network/pppoe/services", nil)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	pppoeFieldMap := map[string]string{
		"enabled":     "enabled",
		"server-name": "server_name",
		"server-ip":   "server_ip",
		"dns1":        "dns1",
		"dns2":        "dns2",
		"addr-pool":   "addr_pool",
		"interface":   "interface",
		"authmode":    "authmode",
		"mtu":         "mtu",
		"mru":         "mru",
		"radius-ip":   "radius_ip",
		"secret":      "secret",
		"comment":     "comment",
	}
	networkPPPoESetCmd := &cobra.Command{
		Use:   "set",
		Short: "设置 PPPoE 配置",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, pppoeFieldMap)
			if err != nil {
				return err
			}
			raw, err := app.APIClient.Put(cliapp.APIBase+"/network/pppoe/services", body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}

	networkCmd.AddCommand(networkWANCmd, networkWANVLANCmd, networkLANCmd, networkPhysicalCmd)

	networkCmd.AddCommand(networkDNSCmd)
	networkDNSCmd.AddCommand(
		networkDNSGetCmd,
		networkDNSSetCmd,
		networkDNSStatsCmd,
		networkDNSProxyCmd,
	)
	networkDNSProxyCmd.AddCommand(
		networkDNSProxyListCmd,
		networkDNSProxyCreateCmd,
		networkDNSProxyUpdateCmd,
		networkDNSProxyDeleteCmd,
	)
	cliapp.AddListFlags(networkDNSProxyListCmd)
	for _, c := range []*cobra.Command{networkDNSSetCmd, networkDNSProxyCreateCmd, networkDNSProxyUpdateCmd} {
		c.Flags().String("data", "{}", "JSON 数据体")
	}
	networkDNSSetCmd.Flags().String("dns1", "", "首选 DNS 服务器")
	networkDNSSetCmd.Flags().String("dns2", "", "备选 DNS 服务器")
	// DNS proxy create/update semantic flags
	for _, c := range []*cobra.Command{networkDNSProxyCreateCmd, networkDNSProxyUpdateCmd} {
		c.Flags().String("domain", "", "域名")
		c.Flags().String("dns-addr", "", "DNS 解析 IP 地址")
		c.Flags().String("src-addr", "", "源 IP 范围（逗号分隔）")
		c.Flags().String("parse-type", "", "解析类型: ipv4, ipv6, proxy, proxy6")
		c.Flags().String("comment", "", "备注/注释")
		cliapp.AddEnabledFlag(c)
	}

	networkCmd.AddCommand(networkDHCPCmd)
	networkDHCPCmd.AddCommand(
		networkDHCPListCmd,
		networkDHCPGetCmd,
		networkDHCPCreateCmd,
		networkDHCPUpdateCmd,
		networkDHCPToggleCmd,
		networkDHCPDeleteCmd,
		networkDHCPClientsCmd,
		networkDHCPStaticCmd,
		networkDHCPAccessModeCmd,
		networkDHCPAccessRuleCmd,
		networkDHCPRestartCmd,
		networkDHCPStartCmd,
		networkDHCPStopCmd,
	)
	networkDHCPStaticCmd.AddCommand(
		networkDHCPStaticListCmd,
		networkDHCPStaticCreateCmd,
		networkDHCPStaticUpdateCmd,
		networkDHCPStaticToggleCmd,
		networkDHCPStaticDeleteCmd,
	)
	networkDHCPAccessModeCmd.AddCommand(
		networkDHCPAccessModeGetCmd,
		networkDHCPAccessModeSetCmd,
	)
	networkDHCPAccessRuleCmd.AddCommand(
		networkDHCPAccessRulesCmd,
		networkDHCPAccessRuleCreateCmd,
		networkDHCPAccessRuleDeleteCmd,
	)
	cliapp.AddListFlags(networkDHCPListCmd)
	cliapp.AddListFlags(networkDHCPClientsCmd)
	cliapp.AddListFlags(networkDHCPStaticListCmd)
	cliapp.AddListFlags(networkDHCPAccessRulesCmd)
	for _, c := range []*cobra.Command{
		networkDHCPCreateCmd, networkDHCPUpdateCmd, networkDHCPToggleCmd,
		networkDHCPStaticCreateCmd, networkDHCPStaticUpdateCmd, networkDHCPStaticToggleCmd,
		networkDHCPAccessModeSetCmd, networkDHCPAccessRuleCreateCmd,
	} {
		c.Flags().String("data", "{}", "JSON 数据体")
	}
	cliapp.AddEnabledFlag(networkDHCPToggleCmd)
	cliapp.AddEnabledFlag(networkDHCPStaticToggleCmd)
	// DHCP access-mode set semantic flags
	networkDHCPAccessModeSetCmd.Flags().String("mode", "", "访问模式 (0=黑名单, 1=白名单, 2=同步 MAC ACL)")
	// DHCP access-rule create semantic flags
	networkDHCPAccessRuleCreateCmd.Flags().String("name", "", "规则名称")
	networkDHCPAccessRuleCreateCmd.Flags().String("mac", "", "MAC 地址")
	networkDHCPAccessRuleCreateCmd.Flags().String("comment", "", "备注/注释")
	cliapp.AddEnabledFlag(networkDHCPAccessRuleCreateCmd)
	// DHCP create/update semantic flags
	for _, c := range []*cobra.Command{networkDHCPCreateCmd, networkDHCPUpdateCmd} {
		c.Flags().String("name", "", "服务名称")
		c.Flags().String("interface", "", "接口名称")
		c.Flags().String("phy-ifnames", "", "物理接口名称")
		c.Flags().String("addr-pool", "", "地址池范围")
		c.Flags().String("exclude-pool", "", "排除地址池")
		c.Flags().String("netmask", "", "子网掩码")
		c.Flags().String("gateway", "", "网关地址")
		c.Flags().String("dns1", "", "首选 DNS 服务器")
		c.Flags().String("dns2", "", "备选 DNS 服务器")
		c.Flags().String("lease", "", "租约时间")
		cliapp.AddEnabledFlag(c)
	}
	// DHCP static create/update semantic flags
	for _, c := range []*cobra.Command{networkDHCPStaticCreateCmd, networkDHCPStaticUpdateCmd} {
		c.Flags().String("name", "", "绑定名称")
		c.Flags().String("ip", "", "IP 地址")
		c.Flags().String("mac", "", "MAC 地址")
		c.Flags().String("interface", "", "接口名称")
		c.Flags().String("gateway", "", "网关地址")
		c.Flags().String("hostname", "", "主机名")
		c.Flags().String("comment", "", "备注/注释")
		cliapp.AddEnabledFlag(c)
	}

	networkCmd.AddCommand(networkDHCP6Cmd)
	networkDHCP6Cmd.AddCommand(
		networkDHCP6ClientsCmd,
		networkDHCP6AccessModeCmd,
		networkDHCP6AccessRuleCmd,
	)
	networkDHCP6AccessModeCmd.AddCommand(
		networkDHCP6AccessModeGetCmd,
		networkDHCP6AccessModeSetCmd,
	)
	networkDHCP6AccessRuleCmd.AddCommand(
		networkDHCP6AccessRulesCmd,
		networkDHCP6AccessRuleCreateCmd,
		networkDHCP6AccessRuleUpdateCmd,
		networkDHCP6AccessRuleToggleCmd,
		networkDHCP6AccessRuleDeleteCmd,
	)
	cliapp.AddListFlags(networkDHCP6ClientsCmd)
	cliapp.AddListFlags(networkDHCP6AccessRulesCmd)
	for _, c := range []*cobra.Command{
		networkDHCP6AccessModeSetCmd, networkDHCP6AccessRuleCreateCmd,
		networkDHCP6AccessRuleUpdateCmd, networkDHCP6AccessRuleToggleCmd,
	} {
		c.Flags().String("data", "{}", "JSON 数据体")
	}
	cliapp.AddEnabledFlag(networkDHCP6AccessRuleToggleCmd)
	// DHCPv6 access-mode set 语义化标志
	networkDHCP6AccessModeSetCmd.Flags().String("mode", "", "访问模式 (0=黑名单, 1=白名单, 2=同步 MAC ACL)")
	// DHCPv6 access-rule create/update 语义化标志
	networkDHCP6AccessRuleCreateCmd.Flags().String("name", "", "规则名称")
	networkDHCP6AccessRuleCreateCmd.Flags().String("mac", "", "MAC 地址")
	networkDHCP6AccessRuleCreateCmd.Flags().String("comment", "", "备注/注释")
	cliapp.AddEnabledFlag(networkDHCP6AccessRuleCreateCmd)

	networkCmd.AddCommand(networkVLANCmd)
	networkVLANCmd.AddCommand(
		networkVLANListCmd,
		networkVLANCreateCmd,
		networkVLANUpdateCmd,
		networkVLANToggleCmd,
		networkVLANDeleteCmd,
	)
	cliapp.AddListFlags(networkVLANListCmd)
	for _, c := range []*cobra.Command{networkVLANCreateCmd, networkVLANUpdateCmd, networkVLANToggleCmd} {
		c.Flags().String("data", "{}", "JSON 数据体")
	}
	cliapp.AddEnabledFlag(networkVLANToggleCmd)
	// VLAN create/update semantic flags
	for _, c := range []*cobra.Command{networkVLANCreateCmd, networkVLANUpdateCmd} {
		c.Flags().String("name", "", "VLAN 名称")
		c.Flags().String("vlan-id", "", "VLAN 编号")
		c.Flags().String("interface", "", "接口名称")
		c.Flags().String("ip", "", "IP 地址")
		c.Flags().String("netmask", "", "子网掩码")
		c.Flags().String("mac", "", "MAC 地址")
		c.Flags().String("comment", "", "备注/注释")
		cliapp.AddEnabledFlag(c)
	}

	natFieldMap := map[string]string{
		"name":          "tagname",
		"action":        "action",
		"in-interface":  "iinterface",
		"out-interface": "ointerface",
		"protocol":      "protocol",
		"nat-addr":      "nat_addr",
		"nat-port":      "nat_port",
		"comment":       "comment",
		"enabled":       "enabled",
	}
	natCreateDefaults := map[string]interface{}{
		"src_addr":     map[string]interface{}{"custom": []interface{}{}, "object": []interface{}{}},
		"dst_addr":     map[string]interface{}{"custom": []interface{}{}, "object": []interface{}{}},
		"src_port":     map[string]interface{}{"custom": []interface{}{}, "object": []interface{}{}},
		"dst_port":     map[string]interface{}{"custom": []interface{}{}, "object": []interface{}{}},
		"nat_addr":     "",
		"nat_port":     "",
		"protocol":     "",
		"comment":      "",
		"src_addr_inv": 0,
		"dst_addr_inv": 0,
	}
	natAddrFields := map[string]string{
		"src-addr": "src_addr",
		"dst-addr": "dst_addr",
		"src-port": "src_port",
		"dst-port": "dst_port",
	}
	dnatFieldMap := map[string]string{
		"name":      "tagname",
		"lan-addr":  "lan_addr",
		"lan-port":  "lan_port",
		"wan-port":  "wan_port",
		"protocol":  "protocol",
		"interface": "interface",
		"comment":   "comment",
		"enabled":   "enabled",
	}

	networkCmd.AddCommand(
		natGroup(app, "nat", "NAT 规则", "network/nat/rules", natFieldMap, natGroupOpts{
			createDefaults: natCreateDefaults,
			addrFields:     natAddrFields,
			defaultColumns: []string{"id", "tagname", "action", "src_addr", "dst_addr", "protocol", "iinterface", "ointerface", "enabled"},
		}),
		natGroup(app, "dnat", "DNAT（端口转发）规则", "network/dnat/rules", dnatFieldMap),
		natGroup(app, "dmz", "DMZ 规则", "network/dmz/rules", nil),
	)

	networkCmd.AddCommand(networkPPPoECmd)
	networkPPPoECmd.AddCommand(networkPPPoEGetCmd, networkPPPoESetCmd)
	networkPPPoESetCmd.Flags().String("data", "{}", "JSON 数据体")
	networkPPPoESetCmd.Flags().String("enabled", "", "是否启用服务 (yes/no)")
	networkPPPoESetCmd.Flags().String("server-name", "", "服务器名称")
	networkPPPoESetCmd.Flags().String("server-ip", "", "Server IP 地址")
	networkPPPoESetCmd.Flags().String("dns1", "", "首选 DNS")
	networkPPPoESetCmd.Flags().String("dns2", "", "备选 DNS")
	networkPPPoESetCmd.Flags().String("addr-pool", "", "地址池范围")
	networkPPPoESetCmd.Flags().String("interface", "", "接口名称")
	networkPPPoESetCmd.Flags().String("authmode", "", "认证模式 (0=本地, 1=RADIUS)")
	networkPPPoESetCmd.Flags().String("mtu", "", "MTU 值")
	networkPPPoESetCmd.Flags().String("mru", "", "MRU 值")
	networkPPPoESetCmd.Flags().String("radius-ip", "", "RADIUS 服务器 IP")
	networkPPPoESetCmd.Flags().String("secret", "", "RADIUS 共享密钥")
	networkPPPoESetCmd.Flags().String("comment", "", "备注/注释")

	return networkCmd
}

type natGroupOpts struct {
	createDefaults map[string]interface{}
	addrFields     map[string]string
	defaultColumns []string
}

func natGroup(app *cliapp.Runtime, use, short, apiPath string, fieldMap map[string]string, opts ...natGroupOpts) *cobra.Command {
	grp := &cobra.Command{Use: use, Short: short}
	var o natGroupOpts
	if len(opts) > 0 {
		o = opts[0]
	}

	listCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "列出 " + use + " 规则",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			if len(o.defaultColumns) > 0 {
				app.DefaultColumns = o.defaultColumns
			}
			page, pageSize, filter, order, orderBy := cliapp.GetListParams(cmd)
			raw, err := app.APIClient.Get(cliapp.APIBase+"/"+apiPath,
				cliapp.ListParams(page, pageSize, filter, order, orderBy))
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	cliapp.AddListFlags(listCmd)

	createCmd := natWriteCmd(app, "create", "Create a "+use+" rule", false, apiPath, fieldMap, o.createDefaults, o.addrFields,
		func(body interface{}, id string) (json.RawMessage, error) {
			return app.APIClient.Post(cliapp.APIBase+"/"+apiPath, body)
		})

	updateCmd := natWriteCmd(app, "update ID", "Update a "+use+" rule", true, apiPath, fieldMap, nil, o.addrFields,
		func(body interface{}, id string) (json.RawMessage, error) {
			return app.APIClient.Put(cliapp.APIBase+"/"+apiPath+"/"+id, body)
		})

	toggleFieldMap := map[string]string{"enabled": "enabled"}
	toggleCmd := &cobra.Command{
		Use:   "toggle ID",
		Short: "启用/禁用" + use + "规则",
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
			raw, err := app.APIClient.Patch(cliapp.APIBase+"/"+apiPath+"/"+args[0], body)
			if err != nil {
				return err
			}
			app.PrintRaw(raw)
			return nil
		},
	}
	toggleCmd.Flags().String("data", "{}", "JSON 数据体")
	cliapp.AddEnabledFlag(toggleCmd)

	deleteCmd := newDeleteCmd(app, "Delete a "+use+" rule", "/"+apiPath+"/")

	grp.AddCommand(listCmd, createCmd, updateCmd, toggleCmd, deleteCmd)
	return grp
}

// natWriteCmd builds a create or update command for natGroup.
// Supports fieldMap (semantic flags), createDefaults, and addrFields (nested objects).
func natWriteCmd(app *cliapp.Runtime, use, short string, withID bool, apiPath string, fieldMap map[string]string, defaults map[string]interface{}, addrFields map[string]string, fn func(body interface{}, id string) (json.RawMessage, error)) *cobra.Command {
	c := &cobra.Command{Use: use, Short: short}
	if use == "create" {
		c.Aliases = []string{"new"}
	}
	if withID {
		c.Args = cobra.ExactArgs(1)
	}
	c.Flags().String("data", "{}", "JSON 数据体")

	// Register address/port flags.
	for flagName := range addrFields {
		c.Flags().String(flagName, "", "逗号分隔的 +flagName+ 值")
	}

	if fieldMap != nil {
		for flagName := range fieldMap {
			if flagName == "enabled" {
				continue
			}
			c.Flags().String(flagName, "", flagName+" 值")
		}
		cliapp.AddEnabledFlag(c)

		c.RunE = func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.MergeDataWithFlags(data, cmd, fieldMap)
			if err != nil {
				return err
			}
			for k, v := range defaults {
				if _, exists := body[k]; !exists {
					body[k] = v
				}
			}
			for flagName, apiField := range addrFields {
				f := cmd.Flags().Lookup(flagName)
				if f == nil || !f.Changed {
					continue
				}
				parts := strings.Split(f.Value.String(), ",")
				custom := make([]interface{}, 0, len(parts))
				for _, v := range parts {
					v = strings.TrimSpace(v)
					if v != "" {
						custom = append(custom, v)
					}
				}
				body[apiField] = map[string]interface{}{
					"custom": custom,
					"object": []interface{}{},
				}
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
	} else {
		c.RunE = func(cmd *cobra.Command, args []string) error {
			if err := app.RequireAuth(); err != nil {
				return err
			}
			data, _ := cmd.Flags().GetString("data")
			body, err := cliapp.ParseJSON(data)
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
	}
	return c
}

func newDeleteCmd(app *cliapp.Runtime, short, apiPath string) *cobra.Command {
	c := &cobra.Command{
		Use:     "delete ID",
		Aliases: []string{"rm"},
		Short:   short,
		Args:    cobra.ExactArgs(1),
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
	c.Flags().BoolP("yes", "y", false, "跳过确认提示")
	return c
}
