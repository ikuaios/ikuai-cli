---
name: ikuai-monitor
description: iKuai 路由器监控 — 系统状态、CPU、内存、磁盘、温度、在线客户端、接口流量、无线统计
---

# Monitor — 监控

## 系统概览

```bash
ikuai-cli monitor system --format json       # 运行时间、负载、固件版本、WAN IP
ikuai-cli monitor cpu --format json          # CPU 负载（默认：最近 1 小时，平均值）
ikuai-cli monitor cpu --format json --time-range day --aggregate max   # 最近一天，最大值
ikuai-cli monitor memory --format json       # 内存使用历史
ikuai-cli monitor disk --format json         # 磁盘使用历史
ikuai-cli monitor temp --format json         # CPU 温度历史
ikuai-cli monitor connections --format json  # 连接数历史
ikuai-cli monitor terminals --format json    # 终端数历史
ikuai-cli monitor network-load --format json # 网络负载历史
```

**时间范围和聚合方式**（适用于 cpu, memory, disk, temp, terminals, connections, network-load）：
- `--time-range hour|day|week|month` — 时间范围
- `--aggregate avg|max` — 计算方法

## 流量与网络

```bash
ikuai-cli monitor network-load --format json         # 总体网络负载 + 速率历史
ikuai-cli monitor downstream --format json           # 下行流量详情
ikuai-cli monitor interfaces --format json           # WAN 接口状态（IP、网关）
ikuai-cli monitor interfaces-traffic --format json   # 按接口 Bytes/s
ikuai-cli monitor interfaces-config --format json    # 接口配置详情
ikuai-cli monitor interfaces-physical --format json  # 物理 NIC 信息
ikuai-cli monitor interfaces-traffic-v6 --format json # IPv6 流量
ikuai-cli monitor flow-shunting --format json        # 流量分流数据
ikuai-cli monitor switch --format json               # 交换机端口监控
```

## 客户端

```bash
ikuai-cli monitor clients-online --format json --page 1 --page-size 100    # 在线 IPv4 客户端
ikuai-cli monitor clients-offline --format json                             # 历史离线客户端
ikuai-cli monitor clients-ip6-online --format json                          # 在线 IPv6 客户端
ikuai-cli monitor clients-ip6-offline --format json                         # 历史离线 IPv6 客户端
ikuai-cli monitor traffic-summary --format json                             # 每客户端流量汇总
```

**单客户命令**（需要 `--ip` 和 `--mac`）：

```bash
ikuai-cli monitor traffic-load --format json --ip 192.168.9.100 --mac AA:BB:CC:DD:EE:FF
ikuai-cli monitor client-protocols --format json --ip 192.168.9.100 --mac AA:BB:CC:DD:EE:FF
ikuai-cli monitor client-protocols-history --format json --ip 192.168.9.100 --mac AA:BB:CC:DD:EE:FF
ikuai-cli monitor client-app-protocols --format json --ip 192.168.9.100 --mac AA:BB:CC:DD:EE:FF
```

## 应用与协议

```bash
ikuai-cli monitor protocols --format json            # 协议分布
ikuai-cli monitor protocols-history --format json    # 协议历史
ikuai-cli monitor app-traffic-summary --format json  # 应用层流量汇总（24h）
ikuai-cli monitor app-protocols-load --format json   # 当前应用协议负载
ikuai-cli monitor app-protocols-history --format json --appids 2580003,2580004  # 应用协议速率历史
ikuai-cli monitor app-protocols-terminals --format json --appid 2580003         # 使用某应用的终端
```

## 无线

```bash
ikuai-cli monitor wireless-stats --format json    # 无线站点统计
ikuai-cli monitor wireless-score --format json    # 质量评分
ikuai-cli monitor wireless-traffic --format json  # 按 AP 流量
ikuai-cli monitor ssid-clients --format json      # SSID 客户端分布
ikuai-cli monitor channel-clients --format json   # 频道客户端分布
ikuai-cli monitor cameras --format json           # IP 摄像头列表
```

## 常用工作流

### 健康检查

```bash
ikuai-cli monitor system --format json
ikuai-cli monitor cpu --format json
ikuai-cli monitor memory --format json
ikuai-cli monitor disk --format json
ikuai-cli monitor connections --format json
```

### 流量排查

```bash
# 第一步：找出流量最大的客户端
ikuai-cli monitor clients-online --format json --page-size 200

# 第二步：深入分析特定客户端
ikuai-cli monitor traffic-load --format json --ip 192.168.9.100 --mac AA:BB:CC:DD:EE:FF
ikuai-cli monitor client-protocols --format json --ip 192.168.9.100 --mac AA:BB:CC:DD:EE:FF
ikuai-cli monitor client-app-protocols --format json --ip 192.168.9.100 --mac AA:BB:CC:DD:EE:FF

# 第三步：查看应用级流量
ikuai-cli monitor app-traffic-summary --format json
ikuai-cli monitor app-protocols-terminals --format json --appid 2580003
```
