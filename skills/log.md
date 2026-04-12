---
name: ikuai-log
description: iKuai 系统日志 — 查看和清除 9 种日志（系统、ARP、认证、DHCP、PPPoE、Web、DDNS、通知、无线）
---

# Log — 日志

支持 9 种日志，每种都有 list 和 clear 命令：

## 查看日志（支持 --page, --page-size, --filter, --human-time）

```bash
ikuai-cli log system list --human-time    # 系统日志
ikuai-cli log arp list                    # ARP 日志
ikuai-cli log auth list                   # 认证日志
ikuai-cli log dhcp list                   # DHCP 日志
ikuai-cli log pppoe list                  # PPPoE 日志
ikuai-cli log web list                    # Web 访问日志
ikuai-cli log ddns list                   # DDNS 日志
ikuai-cli log notice list                 # 通知日志
ikuai-cli log wireless list               # 无线日志
```

## 清除日志（破坏性操作）

```bash
ikuai-cli log system-clear
ikuai-cli log dhcp-clear
ikuai-cli log auth-clear
# ... 其他同理：<type>-clear
```

## 使用技巧

- `--human-time` 将时间戳转换为本地可读时间
- `--format json` 输出结构化数据便于分析
- 清除操作不可逆，请谨慎使用
