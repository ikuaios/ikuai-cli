# 安装指南

## 一键安装（推荐新手）

### macOS / Linux

```bash
curl -fsSL https://raw.githubusercontent.com/ikuaios/ikuai-cli/main/scripts/install.sh | sh
```

> 脚本会自动完成以下操作：
> 1. 检测你的系统架构（amd64 / arm64）
> 2. 下载最新版本的预编译二进制文件
> 3. 安装到 `~/.local/bin/`（无需 sudo）
> 4. 自动添加到 PATH
>
> 如果 `~/.local/bin` 不在你的 PATH 中，手动执行：
> ```bash
> export PATH="$HOME/.local/bin:$PATH"
> echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc  # 或 ~/.bashrc
> ```

### Windows

从 [Releases 页面](https://github.com/ikuaios/ikuai-cli/releases) 下载最新的 `ikuai-cli_windows_amd64.zip`，
解压后把 `ikuai-cli.exe` 放到任意在 PATH 中的目录即可。

---

## Go install（需要 Go 1.21+）

```bash
go install github.com/ikuaios/ikuai-cli/cmd/ikuai-cli@latest
```

---

## 从源码编译

```bash
git clone https://github.com/ikuaios/ikuai-cli.git
cd ikuai-cli
make build
# 编译产物：./ikuai-cli
./ikuai-cli version   # 验证安装成功
```

---

## 从 Releases 手动下载

```bash
# 替换 VERSION 和 ARCH 为你需要的值
VERSION=0.1.0        # 版本号
ARCH=linux_amd64     # 架构: linux_amd64 / linux_arm64 / darwin_amd64 / darwin_arm64

# 下载二进制包
curl -fsSL "https://github.com/ikuaios/ikuai-cli/releases/download/v${VERSION}/ikuai-cli_${ARCH}.tar.gz" \
  -o ikuai-cli.tar.gz

# 验证校验和（可选但推荐）
curl -fsSL "https://github.com/ikuaios/ikuai-cli/releases/download/v${VERSION}/checksums.txt" \
  -o checksums.txt
sha256sum --check --ignore-missing checksums.txt    # Linux
# shasum -a 256 --check --ignore-missing checksums.txt  # macOS

# 解压并安装
tar -xzf ikuai-cli.tar.gz
mv ikuai-cli ~/.local/bin/
ikuai-cli version
```

---

## 获取路由器 Token（必读！）

iKuai 使用 Token 认证机制。以下是详细步骤：

### 方法一：通过 Web 界面获取（推荐）

![Token 获取步骤](../docs/images/token-step1.png)

1. 浏览器打开 `https://<你的路由器IP>`（默认 `192.168.9.1`）
2. 用管理员账号登录
3. 进入 **高级设置 → 系统设置 → API Token**
4. 点击 **新建 Token**
5. 填写名称（如 "CLI-Tools"），选择权限范围
6. 点击生成，**立即复制 Token**（只显示一次！）

### 方法二：使用命令行获取

```bash
# 先用用户名密码登录一次，获取 session cookie
ikuai-cli auth login --username admin --password 你的密码

# 然后创建 token
ikuai-cli auth create-token --name "CLI" --scope full
```

> ⚠️ **安全提醒**：
> - Token 相当于路由器的完整管理权限，请妥善保管
> - 不要将 Token 提交到 Git 仓库或公开分享
> - 如有泄露嫌疑，立即在路由器上删除并重新生成

---

## Shell 命令补全

安装后可以开启 Tab 补全，大幅提升使用效率：

### Bash

```bash
mkdir -p ~/.local/share/bash-completion/completions
ikuai-cli completion bash > ~/.local/share/bash-completion/completions/ikuai-cli
source ~/.local/share/bash-completion/completions/ikuai-cli   # 当前会话生效
```

### Zsh（macOS 默认 Shell）

```bash
mkdir -p ~/.zsh/completions
ikuai-cli completion zsh > ~/.zsh/completions/_ikuai-cli
# 确保 ~/.zsh/completions 在 $fpath 中（通常已包含）
compinit  # 重新加载补全
```

### Fish

```bash
mkdir -p ~/.config/fish/completions
ikuai-cli completion fish > ~/.config/fish/completions/ikuai-cli.fish
```

### PowerShell

```powershell
ikuai-cli completion powershell > ikuai-cli.ps1
. .\ikuai-cli.ps1
```

---

## 连接验证

安装完成后，按以下步骤验证：

```bash
# 1. 设置连接信息
ikuai-cli auth set-url https://192.168.9.1
ikuai-cli auth set-token 你的Token

# 2. 验证是否连通
ikuai-cli auth status

# 3. 试试第一个命令
ikuai-cli monitor system
```

看到系统状态表格输出就说明一切正常 🎉

---

## 常见问题

### Q: 提示 "command not found: ikuai-cli"

确保 `~/.local/bin` 在你的 PATH 中：

```bash
echo $PATH | grep local/bin
# 如果没有输出，添加到 shell 配置文件
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

### Q: 提示 SSL/TLS 证书错误

如果你用的是自签证书或默认证书：

```bash
# 方式一：环境变量跳过验证（不推荐生产环境）
export IKUAI_CLI_SKIP_TLS_VERIFY=true

# 方式二：设置信任证书路径
export IKUAI_CLI_CA_CERT=/path/to/ca.pem
```

### Q: 提示 "3007 Token 无效"

Token 过期了或输入错误。重新获取 Token 并设置：

```bash
ikuai-cli auth set-token 新的Token
ikuai-cli auth status  # 再次验证
```
