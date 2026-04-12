---
name: ikuai-batch
description: iKuai 批量操作 — 路由器初始化、批量 DHCP 绑定、配置导出、多步骤工作流
---

# Batch — 批量操作

使用 `--format json` 输出和 Shell 脚本实现多命令工作流。

## 路由器初始化脚本

```bash
#!/bin/bash
set -e

ROUTER="https://192.168.9.1"
TOKEN="<your-token>"

# 1. 认证
ikuai-cli auth set-url "$ROUTER"
ikuai-cli auth set-token "$TOKEN"
ikuai-cli auth status --format json

# 2. 设置主机名
ikuai-cli system set --hostname "office-gw"

# 3. 配置 DNS
ikuai-cli network dns set --dns1 223.5.5.5 --dns2 119.29.29.29

# 4. 验证
ikuai-cli system get --format json
ikuai-cli network dns get --format json
```

## 批量 DHCP 静态绑定

```bash
#!/bin/bash
# 从 CSV 读取: ip,mac,comment
while IFS=',' read -r ip mac comment; do
  ikuai-cli network dhcp static create \
    --name "$comment" --ip "$ip" --mac "$mac"
  echo "Bound $ip -> $mac"
done < bindings.csv
```

## 配置快照（导出备份）

```bash
#!/bin/bash
DATE=$(date +%Y%m%d)
DIR="backup-$DATE"
mkdir -p "$DIR"

ikuai-cli system get --format json              > "$DIR/system.json"
ikuai-cli network dns get --format json         > "$DIR/dns.json"
ikuai-cli network dhcp list --format json       > "$DIR/dhcp.json"
ikuai-cli network dhcp static list --format json > "$DIR/dhcp-static.json"
ikuai-cli network nat list --format json        > "$DIR/nat.json"
ikuai-cli network vlan list --format json       > "$DIR/vlan.json"
ikuai-cli security acl list --format json       > "$DIR/acl.json"
ikuai-cli vpn wireguard list --format json      > "$DIR/wireguard.json"
ikuai-cli system schedules list --format json   > "$DIR/schedules.json"

echo "快照已保存到 $DIR/"
```

## 健康检查脚本

```bash
#!/bin/bash
echo "=== 系统 ==="
ikuai-cli monitor system --format json | jq '{cpu,mem_used,mem_total,uptime}'

echo "=== 接口 ==="
ikuai-cli monitor interfaces --format json | jq '.'

echo "=== 在线客户端 ==="
ikuai-cli monitor clients-online --format json | jq 'length'

echo "=== 连接数 ==="
ikuai-cli monitor connections --format json | jq '.'
```
