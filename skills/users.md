---
name: ikuai-users
description: iKuai 用户管理 — 认证账号 CRUD、在线会话管理、踢出用户、套餐 CRUD
---

# Users — 用户

## 在线用户

```bash
ikuai-cli users online
ikuai-cli users kick <SESSION_ID>
```

## 认证账号

```bash
ikuai-cli users accounts list
ikuai-cli users accounts get <ID>
ikuai-cli users accounts create --username "guest1" --password "123456" --enabled yes
# 默认值：ppptype=any, upload=0, download=0, share=1, expires=0
ikuai-cli users accounts delete <ID>
```

**可选 flags**：`--ppptype`、`--upload`、`--download`、`--share`

## 套餐管理

```bash
ikuai-cli users packages list
ikuai-cli users packages get <ID>
ikuai-cli users packages create --name "月卡" --time "1m" --price 100 \
    --up-speed 500 --down-speed 1000
ikuai-cli users packages delete <ID>
```

**时间格式**：`30d`(天)、`1m`(月)、`24h`(小时)
