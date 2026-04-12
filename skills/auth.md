---
name: ikuai-auth
description: iKuai CLI 认证 — 设置 URL、设置 Token、检查状态
---

# Auth — 认证

## 基本认证

```bash
ikuai-cli auth set-url https://192.168.9.1
ikuai-cli auth set-token <TOKEN>
ikuai-cli auth status
```

## 环境变量方式（不写入磁盘）

```bash
export IKUAI_CLI_BASE_URL=https://192.168.9.1
export IKUAI_CLI_TOKEN=<TOKEN>
```

## 优先级

Session 文件 > 环境变量 > 无

## 配置文件位置

默认：`~/.ikuai-cli/config.json`

可通过环境变量覆盖：
```bash
export IKUAI_CLI_CONFIG_FILE=/path/to/config.json
```
