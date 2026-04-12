---
name: ikuai-objects
description: iKuai 网络对象 — IP、IPv6、MAC、端口、协议、域名、时间对象组（用于规则引用）
---

# Objects — 对象组

7 种对象组：ip, ip6, mac, port, proto, domain, time

每种支持 CRUD + 引用查询：

## 列表

```bash
ikuai-cli objects ip list
ikuai-cli objects mac list
ikuai-cli objects port list
ikuai-cli objects domain list
ikuai-cli objects ip6 list
ikuai-cli objects proto list
ikuai-cli objects time list
```

## 创建

`--value` 支持逗号分隔，自动转为 group_value 数组：

```bash
ikuai-cli objects ip create --name "servers" --value "192.168.9.10,192.168.9.11"
ikuai-cli objects mac create --name "printers" --value "AA:BB:CC:DD:EE:FF"
ikuai-cli objects port create --name "web_ports" --value "80,443,8080"
ikuai-cli objects domain create --name "blocked" --value "ads.example.com,track.example.com"
```

## 更新

```bash
ikuai-cli objects ip update <ID> --name "servers_v2" --value "192.168.9.10,192.168.9.12"
```

## 启用/禁用 / 删除

```bash
ikuai-cli objects ip toggle <ID> --enabled no
ikuai-cli objects ip delete <ID>
```

## 查看引用该对象的规则

```bash
ikuai-cli objects ip refs --group-name "servers"
```

> **注意**：time 对象较复杂，建议用 `--data` 创建。
